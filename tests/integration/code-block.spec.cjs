const {test,expect}=require('@playwright/test');
const fs=require('node:fs');
const dir='preview-dist/assets/components/src/';
const binding=JSON.parse(fs.readFileSync(dir+'bindings.json')).components['code-block'];
const template=fs.readFileSync('preview-dist/assets/'+binding.template,'utf8');
const block=template.replace('<!--code-->','<pre class="sourceCode"><code><span class="kw">def</span> f():\n\treturn &lt;input&gt;</code></pre>');

for(const scripts of [true,false])test.describe('code block, scripts '+scripts,()=>{
 test.use({javaScriptEnabled:scripts,viewport:{width:320,height:600}});
 test('native colours, aligned toolbar and literal clipboard',async({page,context})=>{
  await page.route('**/example',route=>route.fulfill({contentType:'text/html',body:
   '<!doctype html><html data-theme="light"><link rel="stylesheet" href="/assets/'+binding.styles[0]+'">'+
   '<script defer src="/assets/'+binding.scripts[0]+'"></script><body>'+block+block+'</body></html>'}));
  await page.goto('/example');
  const boxes=page.locator('ak-code-block');
  const toggle=boxes.first().getByRole('checkbox',{name:'Syntax colours'});
  const copy=boxes.first().getByRole('button',{name:'Copy code'});
  const coloured=()=>boxes.first().evaluate(el=>getComputedStyle(el.querySelector('code')).color!==getComputedStyle(el.querySelector('.kw')).color);
  await expect(toggle).toBeChecked();
  expect(await coloured()).toBe(true);
  await toggle.focus();
  await page.keyboard.press('Space');
  expect(await coloured()).toBe(false);
  if(scripts){
   await expect(boxes.last().getByRole('checkbox')).not.toBeChecked();
   const a=await toggle.boundingBox(),b=await copy.boundingBox();
   expect(a.y).toBe(b.y);
   expect(a.width).toBe(44);
   expect(b.width).toBe(44);
   await context.grantPermissions(['clipboard-read','clipboard-write']);
   await copy.click();
   await expect(boxes.first().getByRole('status')).toHaveText('Copied');
   expect(await toggle.boundingBox()).toEqual(a);
   expect(await copy.boundingBox()).toEqual(b);
   expect(await page.evaluate(()=>navigator.clipboard.readText())).toBe('def f():\n\treturn <input>');
   await page.reload();
   await expect(toggle).not.toBeChecked();
  }else await expect(copy).toHaveCount(0);
  await toggle.check();
  await page.emulateMedia({forcedColors:'active'});
  await expect(toggle).toBeHidden();
  expect(await coloured()).toBe(false);
  await page.emulateMedia({forcedColors:'none',media:'print'});
  await expect(toggle).toBeHidden();
  expect(await coloured()).toBe(false);
 });
});
