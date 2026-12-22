const {test, expect} = require('@playwright/test')
const crypto = require('node:crypto')

test('the gallery displays every indexed visual and offers the verified files', async ({page, context}) => {
  await context.grantPermissions(['clipboard-write', 'clipboard-read'])
  await page.goto('/#visuals')
  const gallery = page.locator('#visuals')
  await gallery.getByRole('button',{name:'Show all assets'}).click()
  const root = '/assets/components/src/visuals/'
  const {assets} = await (await page.request.get(root+'index.json')).json()
  expect(assets.length).toBeGreaterThanOrEqual(55)
  await expect(gallery.locator('article')).toHaveCount(assets.length)
  const dimensions = await gallery.locator('article img').evaluateAll(images =>
    Promise.all(images.map(async img => {
      img.loading='eager'
      await img.decode()
      return [img.naturalWidth,img.naturalHeight]
    })))
  for (const [i,asset] of assets.entries()) {
    if (asset.file.endsWith('.webp')) expect(dimensions[i]).toEqual([asset.width,asset.height])
    const response = await page.request.get(root+asset.file)
    expect(crypto.createHash('sha256').update(await response.body()).digest('hex')).toEqual(asset.sha256)
  }
  await gallery.getByRole('combobox',{name:'Collection', exact:true}).selectOption('Icons')
  await expect(gallery.locator('article')).toHaveCount(22)
  await gallery.getByLabel('Find an asset').fill('shield')
  await expect(gallery.locator('article')).toHaveCount(1)
  await gallery.getByRole('button',{name:'Copy path for Shield'}).click()
  await expect.poll(()=>page.evaluate(()=>navigator.clipboard.readText())).toBe('visuals/icon-shield.svg')
  const download = page.waitForEvent('download')
  await gallery.getByRole('link',{name:'Download Shield'}).click()
  expect((await download).suggestedFilename()).toBe('icon-shield.svg')
  await gallery.getByLabel('Find an asset').fill('none-matches')
  await expect(gallery.getByRole('status')).toContainText('No results')
})

test('media examples are responsive, accessible and play locally on demand', async ({page}) => {
  const external = []
  page.on('request', req => { if(new URL(req.url()).hostname !== '127.0.0.1') external.push(req.url()) })
  await page.goto('/#films')
  const video = page.locator('#films video')
  expect(await video.evaluate(el=>el.paused && el.controls && !el.autoplay)).toBe(true)
  await video.evaluate(el=>el.play())
  await expect.poll(()=>video.evaluate(el=>el.currentTime)).toBeGreaterThan(0)
  await video.evaluate(el=>el.pause())
  await page.addScriptTag({path:require.resolve('axe-core/axe.min.js')})
  for (const [width,theme] of [[390,'light'],[1360,'dark']]) {
    await page.setViewportSize({width,height:900})
    await page.evaluate(t=>document.documentElement.dataset.theme=t,theme)
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)
    const issues = await page.evaluate(async ()=>(await axe.run({include:['#visuals','#films']},
      {runOnly:['wcag2a','wcag2aa','wcag21a','wcag21aa']})).violations.map(v=>[v.id,v.nodes.map(n=>n.target)]))
    expect(issues).toEqual([])
    for(const id of ['visuals','films']) await page.locator('#'+id).screenshot({path:'test-results/'+id+'-'+width+'.png'})
  }
  expect(external).toEqual([])
})
