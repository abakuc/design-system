const {test, expect} = require('@playwright/test');

for (const forcedColors of ['none', 'active']) {
  test('static source with forced colours ' + forcedColors, async ({page}) => {
    await page.emulateMedia({forcedColors});
    await page.setViewportSize({width: 400, height: 400});
    await page.setContent(`<pre tabindex="0" class="source-block"><code class="type-code" data-source="sample"></code></pre>`);
    await page.addStyleTag({path:'dist/typography.css'});
    const code = page.locator('code');
    const source = '\n\t<img src=x> π ≤ 2\n' + 'x'.repeat(200) + '  \n';
    await code.evaluate((el, text) => {
      el.textContent = text;
      el.style.setProperty('--source-face', 'MissingSample, monospace');
    }, source);
    const family = () => code.evaluate(el => getComputedStyle(el).fontFamily);
    const original = await family();
    await page.keyboard.press('Tab');
    await expect(page.locator('pre')).toBeFocused();
    const overflows = () => page.locator('pre').evaluate(el => el.scrollWidth > el.clientWidth);
    expect(await overflows()).toBe(true);
    await code.evaluate(el => {
      el.dataset.renderer = 'font';
    });
    expect(await family()).toBe(original);
    await code.evaluate(el => { el.dataset.palette = 'unknown'; });
    expect(await family()).toBe(original);
    await code.evaluate(el => { el.dataset.palette = 'light'; });
    expect((await family()).includes('MissingSample')).toBe(forcedColors === 'none');
    await code.evaluate(el => {
      el.dataset.palette = 'dark';
      el.parentNode.dataset.wrap = '';
    });
    expect((await family()).includes('MissingSample')).toBe(forcedColors === 'none');
    expect(await overflows()).toBe(false);
    expect(await code.evaluate(el => getComputedStyle(el).fontPalette)).toBe(forcedColors === 'none' ? 'dark' : 'normal');
    expect(await code.evaluate(el => {
      const range = document.createRange();
      range.selectNodeContents(el);
      getSelection().removeAllRanges();
      getSelection().addRange(range);
      return getSelection().getRangeAt(0).toString();
    })).toBe(source);
    await code.evaluate(el => delete el.dataset.renderer);
    expect(await family()).toBe(original);
    expect(await code.textContent()).toBe(source);
    await expect(code.locator('*')).toHaveCount(0);
  });
}

// Preserve the failing native-selection comparison independently of DOM ranges.
test('Chromium native selection preserves a final LF', async ({page}) => {
  await page.setContent('<pre><code>sample\n</code></pre>');
  const selected = await page.locator('code').evaluate(el => {
    getSelection().selectAllChildren(el);
    return getSelection().toString();
  });
  test.fail(true, 'Blink omits the final LF. Keep migration blocked until verified.');
  expect(selected).toBe('sample\n');
});
