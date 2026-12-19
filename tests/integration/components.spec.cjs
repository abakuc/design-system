const { test, expect } = require('@playwright/test')

test('inclusive calendar filters and paging preserve the selected register', async ({page}) => {
  await page.goto('/')
  const grid = page.locator('[data-grid=Reviews]')
  await expect(grid.getByText('18 records')).toBeVisible()
  if (process.env.CATALOGUE_SHOT) await page.screenshot({path:process.env.CATALOGUE_SHOT})
  await grid.getByText('Next').click()
  await expect(grid.getByText('Page 2 of 4')).toBeVisible()
  await grid.getByLabel('Date range').selectOption({label:'Last 7 days'})
  await expect(grid.getByText('Page 1 of 2')).toBeVisible()
  await grid.getByLabel('Rows').selectOption('10')
  await expect(grid.locator('tbody tr')).toHaveCount(7)
  await grid.getByLabel('From (UTC)').fill('2026-12-19')
  await expect(grid.locator('tbody tr')).toHaveCount(1)
  await grid.getByLabel('Through (UTC)').fill('2026-12-18')
  await expect(grid.getByRole('alert')).toBeVisible()
  await expect(grid.locator('tbody tr')).toHaveCount(0)
  await grid.getByText('Clear').click()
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
  for (const selector of ['#components','#financial','#drawers','dialog']) {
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
