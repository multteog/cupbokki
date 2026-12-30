import { groupFor } from '../engine/core/groups.js';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveLanguage } from '../engine/core/i18n.js';
import { messages, scenes } from '../engine/core/messages.js';

const examples = JSON.parse(readFileSync(new URL('../examples.json', import.meta.url)));

test('explicit README language overrides the browser and unsupported tags fall back', () => {
  assert.equal(resolveLanguage('en', 'ko-KR'), 'en');
  assert.equal(resolveLanguage('ja', 'en-US'), 'ja');
  assert.equal(resolveLanguage('zh-CN', 'ja'), 'zh-CN');
  assert.equal(resolveLanguage('invalid', 'ko-KR'), 'ko');
  assert.equal(resolveLanguage(null, 'zh-Hans'), 'zh-CN');
  assert.equal(resolveLanguage(null, 'fr'), 'en');
});

test('all scene metadata and shared messages have three translations', () => {
  assert.equal(Object.keys(scenes).length, examples.length);
  for (const translations of [...Object.values(messages), ...Object.values(scenes).flatMap(Object.values)]) {
    assert.equal(translations.length, 3);
    assert.ok(translations.every(value => value.trim().length > 0));
  }
});

test('navigation preserves the selected language, variant and benchmark options', async (context) => {
  const previous = globalThis.location;
  context.after(() => {
    if (previous) { globalThis.location = previous; } else { delete globalThis.location; }
  });
  for (const lang of ['en', 'ko', 'ja', 'zh-CN']) {
    globalThis.location = new URL('https://example.org/cupbokki/?lang=' + lang);
    const ui = await import('../engine/core/i18n.js?test=' + lang);
    assert.equal(ui.language, lang);
    for (const scene of examples) {
      const url = new URL(ui.localizedUrl('./' + scene.name + '/?bench=1&variant=mesh#results'));
      assert.equal(url.pathname, '/cupbokki/' + scene.name + '/');
      assert.equal(url.searchParams.get('lang'), lang);
      assert.equal(url.searchParams.get('variant'), 'mesh');
      assert.equal(url.searchParams.get('bench'), '1');
      assert.equal(url.hash, '#results');
      for (const field of ['title', 'description', 'computation']) {
        assert.equal(ui.sceneText(scene, field) === scene[field], lang === 'en', scene.name + ' ' + field);
      }
      for (const variant of scene.variants) {
        assert.equal(ui.variantText(scene, variant.name) === variant.label, lang === 'en', variant.name);
      }
    }
  }
});

test('README ratios use the linked variant and matching median step times', () => {
  const { entries } = JSON.parse(readFileSync(new URL('../results.json', import.meta.url)));
  for (const file of ['README.md', 'README.ko.md', 'README.ja.md', 'README.zh-CN.md']) {
    const rows = readFileSync(new URL('../../' + file, import.meta.url), 'utf8')
      .split('\n').filter(line => line.startsWith('| <a href='));
    assert.equal(rows.length, new Set(examples.map(e => groupFor(e.name) ?? e.name)).size);
    for (const example of examples) {
      const row = rows.find(line => line.includes('/' + example.name + '/index.html'));
      assert.ok(row, example.name);
      const links = [...row.matchAll(/<a href="([^"]+)"/g)].map(m => new URL(m[1].replaceAll('&amp;', '&')));
      const members = groupFor(example.name)?.names ?? [example.name];
      assert.deepEqual(links.map(link => link.pathname.split('/').at(-2)), members);
      const index = members.indexOf(example.name);
      const url = links[index];
      const variant = url.searchParams.get('variant') ?? example.defaultVariant ?? 'default';
      const entry = entries.find(e => e.example === example.name && e.variant === variant);
      assert.ok(entry?.agreement.passed, example.name);
      const times = entry.counts.map(c => c.js.median / c.wasm.median);
      const range = `${Math.min(...times).toFixed(2)}–${Math.max(...times).toFixed(2)}×`;
      const ratios = row.split('|')[4].trim().split('<br>');
      assert.equal(ratios.length, members.length);
      assert.equal(ratios[index], range, file + ' ' + example.name);
    }
  }
});
