// Infrastructure owns project creation; deployment must never create a project.
const account = process.env.CLOUDFLARE_ACCOUNT_ID;
const token = process.env.CLOUDFLARE_API_TOKEN;
if (account !== '4fc68effca16c49f63ec625b3a1bf5dd' || !token)
  throw new Error('Missing Abakuc credentials or wrong account');
const response = await fetch(`https://api.cloudflare.com/client/v4/accounts/${account}/pages/projects/abakuc-design-system`, {
  headers: {Authorization: `Bearer ${token}`},
});
if (!response.ok) throw new Error(`Provision project through abakuc/infra first (${response.status})`);
const data = await response.json();
const project = data.result;
if (!data.success || project?.name !== 'abakuc-design-system' ||
    project.production_branch !== 'main' || project.source)
  throw new Error('Pages project differs from the public Direct Upload contract');
// On first deployment the hostname is configured before certificate validation.
// The live smoke check, after upload, requires working HTTPS on both origins.
const domainResponse = await fetch(`https://api.cloudflare.com/client/v4/accounts/${account}/pages/projects/abakuc-design-system/domains/design.abakuc.com`, {
  headers: {Authorization: `Bearer ${token}`},
});
const domain = await domainResponse.json();
if (!domainResponse.ok || !domain.success || domain.result?.name !== 'design.abakuc.com')
  throw new Error('Custom domain must be provisioned through infra before deployment');
console.log('Infrastructure-owned public catalogue project verified');
