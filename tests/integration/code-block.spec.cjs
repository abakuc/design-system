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

test('local preview cancels, ignores a late answer and renders only text',async({page})=>{
 await page.goto('/');
 const ext=binding.extensions['local-run'];
 await page.addStyleTag({url:'/assets/'+ext.styles[0]});
 await page.evaluate(async({block,module})=>{
  const {attachRun}=await import('/assets/'+module);
  document.body.innerHTML=block;
  window.calls=[];
  window.dispose=attachRun(document.querySelector('ak-code-block'),signal=>new Promise((resolve,reject)=>{
   window.calls.push({signal,resolve,reject});
  }),'Local download');
 },{block,module:ext.module});
 const run=page.getByRole('button',{name:'Run locally'});
 expect(await page.evaluate(()=>calls.length)).toBe(0);
 await run.click();
 await page.getByRole('button',{name:'Cancel local run'}).click();
 await run.click();
 expect(await page.evaluate(()=>{calls[0].resolve('stale');return calls[0].signal.aborted})).toBe(true);
 await expect(page.locator('samp')).toBeHidden();
 await page.evaluate(()=>calls[1].resolve('<img src=x>'));
 await expect(page.locator('samp')).toHaveText('<img src=x>');
 await expect(page.locator('samp img')).toHaveCount(0);
 await expect(page.locator('.ak-result')).toContainText('Unverified');
 await page.getByRole('button',{name:'View code'}).click();
 await run.click();
 await page.evaluate(()=>calls[2].reject(new DOMException('expired','TimeoutError')));
 await expect(page.locator('.ak-result')).toContainText('Time limit reached');
 await page.getByRole('button',{name:'View code'}).click();
 await run.click();
 expect(await page.evaluate(()=>{dispose();return calls[3].signal.aborted})).toBe(true);
 await expect(run).toHaveCount(0);
});
