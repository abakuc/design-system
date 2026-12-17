const {test,expect}=require('@playwright/test');
test('fonts are local, roles render and financial strings survive fallback',async({page})=>{
 const fonts=[];page.on('request',r=>{if(r.resourceType()==='font')fonts.push(r.url())});
 await page.goto('/');await page.evaluate(()=>document.fonts.ready);
 expect(fonts.length).toBeGreaterThan(0);expect(fonts.every(u=>u.startsWith('http://127.0.0.1:8030/assets/fonts/'))).toBe(true);
 const amounts=await page.locator('.type-financial').allTextContents();await page.locator('#fallback').click();expect(await page.locator('.type-financial').allTextContents()).toEqual(amounts);
 await page.locator('#theme').click();await expect(page.locator('html')).toHaveAttribute('data-theme','light');
});
test('source operators and terminal geometry remain readable',async({page})=>{
 await page.goto('/');await page.evaluate(()=>document.fonts.ready);
 const widths=await page.locator('.type-terminal').evaluate(e=>{const s=getComputedStyle(e),c=document.createElement('canvas').getContext('2d');c.font=s.fontSize+' '+s.fontFamily;return [...'0Il1─│⠋█✓○'].map(x=>c.measureText(x).width)});
 expect(Math.max(...widths)-Math.min(...widths)).toBeLessThan(.01);
 await expect(page.locator('.type-code').first()).toContainText('a != b && input <= limit');
 expect(await page.locator('.type-code').first().evaluate(e=>getComputedStyle(e).fontVariantLigatures)).toBe('none');
});
test('failed fonts preserve controls and navigation',async({page})=>{
 const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.route('**/*.woff2',r=>r.abort());await page.goto('/');await page.evaluate(()=>document.fonts.ready);
 await page.locator('#theme').click();await expect(page.locator('html')).toHaveAttribute('data-theme','light');await page.locator('.sidebar a[href="#billing"]').click();await expect(page).toHaveURL(/#billing$/);expect(errors).toEqual([]);
});
test('narrow reflow, enlarged text, spacing and keyboard focus',async({page})=>{
 await page.goto('/');await page.evaluate(()=>document.fonts.ready);await page.setViewportSize({width:320,height:800});expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
 await page.setViewportSize({width:800,height:900});await page.evaluate(()=>{document.documentElement.style.fontSize='32px';for(const e of document.querySelectorAll('p,label,button,td,th')){e.style.lineHeight='1.5';e.style.letterSpacing='.12em';e.style.wordSpacing='.16em'}});
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);await page.locator('#theme').focus();await expect(page.locator('#theme')).toBeFocused();expect(await page.locator('#theme').evaluate(e=>getComputedStyle(e).outlineStyle)).not.toBe('none');
 await page.screenshot({path:test.info().outputPath('enlarged-text.png'),fullPage:true});
});
test('relative CSS works under a consumer prefix with demand loading',async({page})=>{
 await page.route('**/consumer',r=>r.fulfill({contentType:'text/html',body:'<!doctype html><link rel="stylesheet" href="/assets/abakuc.css"><p class="type-heading">Interface</p><p class="type-machine">0123456789 GBP 0.042816</p>'}));
 await page.goto('/consumer');await page.evaluate(()=>document.fonts.ready);
 const fonts=await page.evaluate(()=>performance.getEntriesByType('resource').filter(e=>e.name.includes('.woff2')).map(e=>({url:e.name,bytes:e.encodedBodySize})));
 expect(fonts.length).toBe(2);expect(fonts.every(e=>e.url.includes('-common.'))).toBe(true);expect(fonts.reduce((a,e)=>a+e.bytes,0)).toBeLessThanOrEqual(200*1024);
});

test('fallback faces match the fonts they stand in for',async({page})=>{
 await page.goto('/');
 const seen=await page.evaluate(async()=>{
  const text='Specify the behaviour, prove the finite model, and coordinate agents to build and verify the implementation. Review the evidence before a change moves forward. 2026 Products Pricing Engineering Resources';
  const box=(family,weight)=>{const e=document.createElement('span');e.style.cssText=`position:absolute;white-space:nowrap;font:${weight} 100px ${family}`;e.textContent=text;document.body.append(e);const r=e.getBoundingClientRect();e.remove();return [r.width,r.height]};
  const out=[];
  for(const role of ['Sans','Text'])for(const weight of [400,700]){
   await document.fonts.load(`${weight} 100px "Katagami ${role}"`,text);await document.fonts.load(`${weight} 100px "Abakuc ${role} Fallback"`,text);
   const real=box(`"Katagami ${role}"`,weight),stand=box(`"Abakuc ${role} Fallback",monospace`,weight),plain=box('"Liberation Sans",Arial',weight);
   out.push({role,weight,width:stand[0]/real[0],height:stand[1]/real[1],plain:plain[0]/real[0]});
  }
  return out;
 });
 for(const s of seen){expect(Math.abs(s.width-1),JSON.stringify(s)).toBeLessThan(.015);expect(Math.abs(s.height-1),JSON.stringify(s)).toBeLessThan(.015)}
 // Control: the same face without the adjustment is outside the limit, so the check can fail.
 expect(Math.abs(seen[0].plain-1)).toBeGreaterThan(.015);
});
