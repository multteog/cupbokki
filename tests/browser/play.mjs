import assert from 'node:assert/strict';

// Exercise the same ES module as the page. The replay uses simulation ticks,
// never browser frame timing, so a slow CI runner sees the same game.
export async function checkPlay(page) {
  await page.goto('http://localhost/play/index.html?lang=ko');
  const phase = value => page.waitForFunction(v => document.body.dataset.phase === v, value);
  await phase('ready');
  assert.equal(await page.locator('h1').textContent(), '컵 캐치');
  assert.equal(await page.locator('#score').textContent(), '0 / 12');
  await page.keyboard.press('ArrowRight');
  await phase('run');
  await page.keyboard.press('Space');
  await phase('pause');
  await page.locator('#action').click();
  await phase('run');
  await page.keyboard.press('r');
  await phase('ready');
  await page.locator('canvas').click({position:{x:30, y:40}});
  await phase('run');
  await page.locator('#reset').click();
  await phase('ready');

  const snapshots = await page.evaluate(async () => {
    const entry = document.querySelector('script[type="module"]').src;
    const {createGame} = await import(new URL('./game.mjs', entry).href);
    const game = await createGame();
    const [address, count] = game.items();
    const drops = game.view(Int32Array, address, count * 4);
    const replay = () => {
      game.reset(37);
      for (let i = 0; i < 961; i++) {
        game.step(i % 100 < 50 ? 1 : -1, i % 33 === 0 ? 350 : -1);
      }
      return [...game.state(), ...drops];
    };
    const a = replay(), b = replay();
    game.reset(37);
    for (let i = 0; i < game.duration(); i++) game.step(0, -1);
    const loss = game.state();
    game.reset(37);
    // Follow the next rice cake to cross the rim, ignoring the chilies.
    for (let tick = 0; tick < 700; tick++) {
      let target = -1, soonest = Infinity;
      for (let i = 0; i < drops.length; i += 4) {
        if (drops[i + 3] !== 1 || drops[i + 1] >= 382) continue;
        const time = (382 - drops[i + 1]) / drops[i + 2];
        if (time < soonest) {
          soonest = time;
          target = drops[i];
        }
      }
      game.step(0, target);
    }
    return {a, b, loss, win:game.state(), sameBuffer:drops.buffer === game.memory.buffer};
  });
  assert.deepEqual(snapshots.a, snapshots.b);
  assert.deepEqual(snapshots.a.slice(0, 5), [961, 603, 1, 3, 0]);
  assert.deepEqual(snapshots.loss.slice(0, 5), [2700, 400, 9, 1, 2]);
  assert.deepEqual(snapshots.win.slice(0, 5), [604, 632, 12, 2, 1]);
  assert.ok(snapshots.sameBuffer);
}
