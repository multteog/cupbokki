import assert from 'node:assert/strict';

export async function checkGallery(page, url = 'http://localhost/index.html') {
  const viewport = page.viewportSize();
  for (const [lang,width,columns] of [['ko',320,1],['en',1280,3],['ja',768,2],['zh-CN',375,1]]) {
    await page.setViewportSize({width,height:800});
    await page.goto(url + '?lang=' + lang);
    await page.waitForSelector('.preview');
    const cards = page.locator('.example');
    assert.equal(await cards.count(),24);
    assert.equal(await page.locator('.example .speedup').count(),24);
    const result = await page.evaluate(async () => {
      const previews = [...document.querySelectorAll('.preview img')];
      for (const image of previews) image.loading = 'eager';
      await Promise.all(previews.map(image => image.decode()));
      return {
        overflow:document.documentElement.scrollWidth > innerWidth,
        columns:getComputedStyle(document.querySelector('#list')).gridTemplateColumns.split(' ').length,
        languages:[...document.querySelectorAll('.example a')].every(a => new URL(a.href).searchParams.get('lang') === document.documentElement.lang),
        lang:document.documentElement.lang
      };
    });
    assert.deepEqual(result,{overflow:false,columns,languages:true,lang});
    await page.locator('.filters button').nth(2).click();
    assert.equal(await cards.count(),13);
    await page.locator('input').fill('mesh-voxels');
    assert.equal(await cards.count(),1);
    await cards.locator('summary').first().click();
    assert.ok(await cards.locator('.variants a').count() >= 2);
    assert.ok(await cards.locator('.speedup-detail summary').isVisible());
    await page.locator('input').fill('no-matching-example');
    assert.equal(await cards.count(),0);
    await page.locator('input').fill('');
    await page.locator('.filters button').first().click();
    assert.equal(await cards.count(),24);
  }
  if (viewport) await page.setViewportSize(viewport);
}
