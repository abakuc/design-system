const {test,expect}=require('@playwright/test');
const fs=require('node:fs');
const base='preview-dist/assets/';
const bindings=JSON.parse(fs.readFileSync(base+'components/src/bindings.json')).components.sphere;
test('the engineering sphere has a native signature with or without artwork',async({page})=>{
 expect(bindings.scripts).toEqual([]);
 const template=fs.readFileSync(base+bindings.template,'utf8');
 expect(template.split('<!--capabilities-->')).toHaveLength(2);
 await page.route('**/sphere.webp',r=>r.abort());
 await page.goto('/');
 const globe=page.locator('ak-sphere');
 await expect(globe.locator('img')).toHaveAttribute('alt','');
 await expect(globe).toContainText('Verified Software Engineering System');
 await expect(globe.locator('strong')).toBeVisible();
});
test('forced colours keep the signature and remove the empty art area',async({page})=>{
 await page.emulateMedia({forcedColors:'active'});
 await page.goto('/');
 await expect(page.locator('ak-sphere img')).toBeHidden();
 await expect(page.locator('ak-sphere .ak-signature')).toBeVisible();
});
