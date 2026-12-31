const { test, expect } = require('@playwright/test');

for (const [width, colorScheme] of [[320, 'light'], [1280, 'dark']]) {
  test('access screen at ' + width, async ({ browser }) => {
    const page = await browser.newPage({ viewport: { width, height: 900 }, colorScheme });
    await page.goto('/access.html');
    await page.evaluate(() => document.fonts.ready);
    await expect(page.locator('ak-access')).toHaveCSS('font-family', /Katagami Sans/);
    await expect(page.locator('code').first()).toHaveCSS('font-family', /Katagami Mono/);
    await expect(page.locator('html')).toHaveCSS('color-scheme', colorScheme);
    expect(await page.locator('.ak-brand img').evaluate(img => img.naturalWidth)).toBeGreaterThan(0);
    await expect(page.locator('form,script')).toHaveCount(0);
    await page.locator('strong').last().evaluate(el => el.textContent = 'x'.repeat(120));
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.keyboard.press('Tab');
    await expect(page.locator('.ak-action')).toBeFocused();
    await page.close();
  });
}
