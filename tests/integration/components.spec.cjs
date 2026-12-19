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
  for (const selector of ['#components','#drawers','dialog']) {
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
