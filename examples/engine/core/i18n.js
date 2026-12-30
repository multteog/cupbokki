import { groupFor } from './groups.js';
import { messages, scenes } from './messages.js';

const languages = { en: 'English', ko: '한국어', ja: '日本語', 'zh-CN': '简体中文' };
export function resolveLanguage(requested, browser = 'en') {
  for (const tag of [requested, browser]) {
    const base = tag?.toLowerCase().split('-')[0];
    if (base === 'zh') {
      return 'zh-CN';
    }
    if (Object.hasOwn(languages, base)) {
      return base;
    }
  }
  return 'en';
}
export const language = resolveLanguage(
  new URLSearchParams(globalThis.location?.search).get('lang'),
  globalThis.navigator?.language,
);
const column = Object.keys(languages).indexOf(language) - 1;

export function t(text) {
  if (column < 0 || typeof text !== 'string') {
    return text;
  }
  if (Object.hasOwn(messages, text)) {
    return messages[text][column];
  }
  if (/^about [0-9,]+$/.test(text)) {
    return t('about') + text.slice(5);
  }
  if (/^(moving|still) · \d+k$/.test(text)) {
    return text.replace(/^\w+/, (word) => t(word));
  }
  return text.replace(
    /^(\d+(?:\.\d+)?) (cells|tiles|segments|nodes)$/,
    (_, count, unit) => count + ' ' + t(unit),
  );
}

export function sceneText(scene, field = 'title') {
  return scenes[scene.name]?.[field]?.[column] ?? scene[field];
}

export function variantText(scene, name) {
  const variants = scene.variants;
  const variant = Array.isArray(variants) ? variants.find((item) => item.name === name) : variants?.[name];
  return t(variant?.label ?? name ?? 'default');
}

export function localizedUrl(href, lang = language) {
  const url = new URL(href, location.href);
  url.searchParams.set('lang', lang);
  return url.href;
}

export function languagePicker() {
  document.documentElement.lang = language;
  const picker = document.createElement('select');
  picker.className = 'language-picker';
  picker.setAttribute('aria-label', t('Language'));
  for (const [code, label] of Object.entries(languages)) {
    const option = new Option(label, code);
    option.lang = code;
    picker.add(option);
  }
  picker.value = language;
  picker.addEventListener('change', () => location.assign(localizedUrl(location.href, picker.value)));
  return picker;
}

export function setupNavigation(scene) {
  document.title = sceneText(scene);
  const description = document.querySelector('meta[name="description"]');
  if (description && column >= 0 && scenes[scene.name]) {
    description.content = sceneText(scene, 'description');
  }
  const back = document.querySelector('.page-back');
  if (!back) {
    return;
  }
  back.href = localizedUrl('../');
  back.textContent = t('examples');
  const nav = document.createElement('nav');
  nav.className = 'scene-nav';
  back.replaceWith(nav);
  nav.append(back);
  const group = groupFor(scene.name);
  if (group) {
    const picker = document.createElement('select');
    picker.className = 'language-picker';
    picker.setAttribute('aria-label', t(group.title));
    group.names.forEach((name, i) => picker.add(new Option(t(group.labels[i]), name)));
    picker.value = scene.name;
    picker.addEventListener('change', () => {
      const url = new URL('../' + picker.value + '/', location.href);
      if (new URLSearchParams(location.search).get('bench') === '1') url.searchParams.set('bench', '1');
      location.assign(localizedUrl(url.href));
    });
    nav.append(picker);
  }
  nav.append(languagePicker());
}
