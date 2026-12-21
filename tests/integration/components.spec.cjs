const { test, expect } = require('@playwright/test')

test('inclusive calendar filters and paging preserve the selected register', async ({page}) => {
  await page.goto('/')
  const grid = page.locator('[data-grid=Reviews]')
  await expect(grid.getByText('18 records')).toBeVisible()
  if (process.env.CATALOGUE_SHOT) await page.screenshot({path:process.env.CATALOGUE_SHOT})
  await grid.getByText('Next').click()
  await expect(grid.getByText('Page 2 of 4')).toBeVisible()
  await grid.getByRole('button',{name:'1w'}).click()
  await expect(grid.getByText('Page 1 of 2')).toBeVisible()
  await grid.getByLabel('Rows').selectOption('10')
  await expect(grid.locator('tbody tr')).toHaveCount(7)
  await grid.getByRole('button',{name:'Custom'}).click()
  const picker = grid.getByRole('dialog')
  await picker.getByText('Absolute').click()
  const day = picker.getByRole('button',{name:'19 Dec 2026'})
  await day.click()
  await expect(picker.getByText('Apply range')).toBeDisabled()
  await expect(grid.locator('tbody tr')).toHaveCount(7)
  await day.click()
  await picker.getByText('Apply range').click()
  await expect(grid.locator('tbody tr')).toHaveCount(1)
  await grid.getByRole('button',{name:'Clear',exact:true}).click()
  await expect(grid.getByLabel('Rows')).toHaveValue('10')
  await grid.getByRole('searchbox').fill('SUPPLIER')
  await expect(grid.locator('tbody tr')).toHaveCount(3)
  await grid.getByLabel('Status').selectOption('Complete')
  await expect(grid.locator('tbody tr')).toHaveCount(3)
})

test('drawer retains the draft on resize, discards on dismissal and restores focus', async ({page}) => {
  await page.goto('/')
  const link = page.getByRole('button',{name:'REV-1049'})
  await link.focus()
  await page.keyboard.press('Enter')
  const dialog = page.getByRole('dialog')
  await expect(dialog).toHaveAccessibleName('REV-1049')
  await page.locator('#note').fill('temporary')
  await dialog.getByRole('button',{name:'Expand drawer'}).click()
  await dialog.getByText('Full width').click()
  await expect(page.locator('#note')).toHaveValue('temporary')
  await page.keyboard.press('Escape')
  await expect(link).toBeFocused()
  await page.locator('#sample').click()
  await expect(page.locator('#note')).toHaveValue('')
  await page.setViewportSize({width:320,height:680})
  await expect(dialog).toBeVisible()
  await dialog.getByText('Close',{exact:true}).click()
  await expect(page.locator('#sample')).toBeFocused()
})

test('component accessibility in both themes', async ({page}) => {
  await page.goto('/')
  await page.addScriptTag({path:require.resolve('axe-core/axe.min.js')})
  for (const selector of ['#colours','#components','#financial','#drawers','dialog']) {
    if (selector==='dialog') await page.locator('#sample').click()
    for (const theme of ['dark','light']) {
      const failures = await page.evaluate(async ({selector,theme})=>{
        document.documentElement.dataset.theme=theme
        const result=await axe.run(selector,{runOnly:['wcag2a','wcag2aa','wcag21a','wcag21aa']})
        return result.violations.map(v=>[v.id,v.nodes.map(n=>n.target)])
      },{selector,theme})
      expect(failures).toEqual([])
    }
  }
})

test('exact input, account scope and one-use review', async ({page}) => {
  await page.goto('/#financial')
  const amount = page.locator('#amount'), confirm = page.locator('#confirm')
  const review = page.getByRole('button',{name:'Review transfer'})
  for (const invalid of ['0','1e1','0.00000001','-1','01','1.','1,00']) {
    await amount.fill(invalid)
    await review.click()
    await expect(confirm).toBeDisabled()
  }
  await amount.fill('9007199254740993.0000001')
  await review.click()
  await expect(page.locator('#result')).toContainText('90071992547409930000001 units')
  await expect(confirm).toBeEnabled()
  await page.locator('#currency').selectOption('USD')
  await expect(confirm).toBeDisabled()
  await page.locator('#find').fill('absent')
  await review.click()
  await expect(confirm).toBeDisabled()
  await page.locator('#find').fill('SUPP')
  await expect(page.locator('#credit')).toHaveValue('USD/Supplier')
  await amount.fill('0.0000001')
  await amount.press('Enter')
  await expect(confirm).toBeEnabled()
  await amount.fill('2')
  await amount.fill('0.0000001')
  await expect(confirm).toBeDisabled()
  await review.click()
  await confirm.click()
  await expect(confirm).toBeDisabled()
  await expect(page.locator('#result')).toContainText('No funds moved')
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({width,height:800})
    expect(await page.locator('#transfer').evaluate(f => f.scrollWidth <= f.clientWidth &&
      Array.from(f.querySelectorAll('input,button,select')).every(e => e.offsetHeight >= 32))).toBe(true)
  }
})

test('UTC presets, custom dates and relative times', async ({page}) => {
  await page.goto('/#components')
  await page.evaluate(()=>document.documentElement.dataset.theme='light')
  const range = page.locator('ak-date-range')
  const custom = range.getByText('Custom')
  const panel = range.getByRole('dialog')
  const shot = async (locator,name) => {
    if (process.env.RANGE_SHOTS) await locator.screenshot({path:process.env.RANGE_SHOTS+'/'+name+'.png'})
  }
  await expect(range.getByText('All time · UTC')).toBeVisible()
  await shot(range,'presets')
  await shot(page.locator('.tools'),'toolbar')
  await custom.click()
  await panel.getByLabel('Previous month').click()
  await expect(panel.getByText('Nov 2026')).toBeVisible()
  await shot(panel,'absolute')
  await page.addScriptTag({path:require.resolve('axe-core/axe.min.js')})
  for (const theme of ['dark','light']) {
    const errors = await panel.evaluate(async (el,theme)=>{
      document.documentElement.dataset.theme=theme
      return (await axe.run(el,{runOnly:['wcag2a','wcag2aa','wcag21a','wcag21aa']})).violations.map(v=>v.id)
    },theme)
    expect(errors).toEqual([])
  }
  await panel.getByLabel('2 Dec 2026',{exact:true}).click()
  await panel.getByLabel('30 Nov 2026').click()
  await panel.getByText('Apply range').click()
  await expect(range.getByText('30 Nov 2026 – 2 Dec 2026 · UTC')).toBeVisible()
  await expect(page.locator('[data-grid=Reviews] tbody tr')).toHaveCount(1)
  await custom.click()
  await panel.getByText('Relative').click()
  await shot(panel,'relative')
  await panel.getByLabel('15 minutes').click()
  await expect(page.getByText('No matching records')).toBeVisible()
  await range.getByText('1h').click()
  await expect(page.locator('[data-grid=Reviews] tbody tr')).toHaveCount(1)
  await custom.click()
  await panel.getByLabel('30 minutes').click()
  await expect(page.locator('[data-grid=Reviews] tbody tr')).toHaveCount(1)
  await custom.click()
  await panel.getByText('Absolute').click()
  await panel.getByLabel('Next month').click()
  await expect(panel.getByText('Jan 2027')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(custom).toBeFocused()
  await expect(range.getByText('Last 30 minutes · UTC')).toBeVisible()
  await custom.click()
  await panel.getByText('Absolute').click()
  await panel.getByText('Clear').click()
  await expect(range.getByText('All time · UTC')).toBeVisible()
  await page.setViewportSize({width:320,height:640})
  await custom.click()
  await shot(panel,'mobile')
  for (const mode of ['Absolute','Relative']) {
    await panel.getByText(mode).click()
    expect(await panel.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
  }
})

test('keyboard moves across months and Escape discards an unfinished range', async ({page}) => {
  await page.setViewportSize({width:375,height:740})
  await page.goto('/#components')
  const range = page.locator('ak-date-range')
  await range.getByText('Custom').press('Enter')
  const panel = range.getByRole('dialog')
  await expect(panel.getByText('Absolute')).toBeFocused()
  await panel.getByLabel('1 Dec 2026',{exact:true}).press('ArrowLeft')
  await expect(panel.getByLabel('30 Nov 2026')).toBeFocused()
  await page.keyboard.press('Enter')
  await page.keyboard.press('Escape')
  await expect(range.getByText('All time · UTC')).toBeVisible()
  await range.getByText('Custom').click()
  await expect(panel.getByText('Select a date range')).toBeVisible()
})

test('the native fallback preserves the invalid interval alert', async ({page}) => {
  await page.addInitScript(() => { delete HTMLElement.prototype.showPopover })
  await page.goto('/#components')
  const grid = page.locator('[data-grid=Reviews]')
  await grid.getByLabel('Date range').selectOption({label:'Last 7 days'})
  await expect(grid.getByText('7 records')).toBeVisible()
  await grid.getByLabel('From (UTC)').fill('2026-12-19')
  await expect(grid.locator('tbody tr')).toHaveCount(1)
  await grid.getByLabel('Through (UTC)').fill('2026-12-18')
  await expect(grid.getByRole('alert')).toBeVisible()
  await expect(grid.locator('tbody tr')).toHaveCount(0)
})

test('day-only picker crosses leap day without exposing sub-day choices', async ({page}) => {
  await page.goto('/#components')
  await page.evaluate(() => {
    const el = document.createElement('ak-date-range')
    el.setAttribute('today','2028-03-01')
    el.addEventListener('rangechange', ({detail}) => {
      el.setAttribute('from',detail.from)
      el.setAttribute('until',detail.until)
    })
    document.querySelector('#components').append(el)
  })
  const range = page.locator('ak-date-range[today="2028-03-01"]')
  await expect(range.getByText('1h')).toHaveCount(0)
  await range.getByText('1w').click()
  await expect(range).toHaveAttribute('from','2028-02-24')
  await range.getByText('Custom').click()
  await expect(range.getByText('Minutes')).toHaveCount(0)
  await range.getByLabel('2 days').click()
  await expect(range).toHaveAttribute('from','2028-02-29')
  await expect(range).toHaveAttribute('until','2028-03-01')
})

test('both swatch sets and range states use the shipped surface colours', async ({page,context}) => {
  await context.grantPermissions(['clipboard-read','clipboard-write'])
  await page.goto('/#colours')
  const palettes = page.locator('.palettes')
  const range = page.locator('ak-date-range')
  const shot = async (el,name) => {
    if (process.env.RANGE_SHOTS) await el.screenshot({path:process.env.RANGE_SHOTS+'/'+name+'.png'})
  }
  await expect(palettes.getByRole('button')).toHaveCount(20)
  await shot(page.locator('#colours'),'colours')
  const token = (el,name) => el.evaluate((node,key) => {
    const hex = getComputedStyle(node).getPropertyValue(key).trim()
    return 'rgb(' + hex.slice(1).match(/../g).map(v=>parseInt(v,16)).join(', ') + ')'
  },name)
  const sample = palettes.locator('[data-theme=dark] button').filter({hasText:'--accent'})
  await sample.click()
  expect(await page.evaluate(()=>navigator.clipboard.readText())).toBe('#43E4FA')
  for (const theme of ['dark','light']) {
    await page.evaluate(t=>document.documentElement.dataset.theme=t,theme)
    for (const swatch of await palettes.getByRole('button').all()) {
      const [key,value] = await swatch.locator('code').allTextContents()
      expect(value).toMatch(/^#[0-9A-F]{6}$/)
      expect(await swatch.evaluate((node,k)=>getComputedStyle(node).getPropertyValue(k).trim().toUpperCase(),key)).toBe(value)
      expect(await swatch.evaluate(node=>getComputedStyle(node,'::before').backgroundColor)).toBe(await token(swatch,key))
    }
    const selected = range.getByRole('button',{name:'All',exact:true})
    await expect(selected).toHaveCSS('background-color',await token(range,'--gold'))
    await expect(selected).toHaveCSS('color',await token(range,'--on-gold'))
    await range.getByText('Custom').click()
    const panel = range.getByRole('dialog')
    await expect(panel).toHaveCSS('background-color',await token(range,'--panel'))
    await expect(panel.locator('[aria-current=date]')).toHaveCSS('border-color',await token(range,'--accent'))
    await panel.getByLabel('10 Dec 2026').click()
    await panel.getByLabel('15 Dec 2026').click()
    await expect(panel.getByLabel('12 Dec 2026')).toHaveCSS('background-color',await token(range,'--line'))
    await expect(panel.getByText('Apply range')).toHaveCSS('background-color',await token(range,'--gold'))
    await shot(panel,'selection-'+theme)
    await page.keyboard.press('Escape')
  }
  await page.setViewportSize({width:320,height:700})
  expect(await palettes.evaluate(el=>el.scrollWidth<=el.clientWidth)).toBe(true)
})

test('the released date binding round-trips rolling selections without submitting', async ({page}) => {
  await page.goto('/#components')
  const response = await page.request.get('/assets/components/src/bindings.json')
  const {schema,components} = await response.json()
  expect(schema).toBe(1)
  const binding = components['date-range']
  expect(binding.api).toBe(1)
  for (const path of [...binding.styles,...binding.scripts]) {
    expect((await page.request.get('/assets/'+path)).ok()).toBe(true)
  }
  const range = page.locator(binding.element)
  await range.evaluate(el=>{
    el.setAttribute('period','3h')
    el.addEventListener('rangechange',event=>{
      event.stopImmediatePropagation()
      el.dataset.selection = JSON.stringify(event.detail)
      el.setAttribute('period',event.detail.period)
    },{capture:true})
  })
  await expect(range.getByText('3h')).toHaveAttribute('aria-pressed','true')
  await range.getByText('Custom').click()
  await range.getByRole('button',{name:'Last 15 minutes'}).click()
  expect(JSON.parse(await range.getAttribute('data-selection'))).toEqual({
    from:'2026-12-19T12:15:00.000Z',until:'2026-12-19T12:30:00.000Z',period:'15m'
  })
  await range.getByText('All',{exact:true}).click()
  expect(JSON.parse(await range.getAttribute('data-selection'))).toEqual({from:'',until:'',period:''})
})

test('bound component styles use semantic font families', async ({request}) => {
  const index = await (await request.get('/assets/components/src/bindings.json')).json()
  for (const file of index.components['date-range'].styles) {
    const css = await (await request.get('/assets/'+file)).text()
    for (const [,family] of css.matchAll(/font-family\s*:\s*([^;}]+)/g)) {
      expect(family.trim()).toMatch(/^(inherit|var\(--font(-[a-z]+)?\))$/)
    }
  }
})
