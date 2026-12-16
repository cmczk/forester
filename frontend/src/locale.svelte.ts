import { baseLocale, isLocale, overwriteGetLocale, type Locale } from './paraglide/runtime.js';

let current = $state<Locale>(baseLocale);

overwriteGetLocale(() => current);

export function applyLanguage(language: string) {
  current = isLocale(language) ? language : baseLocale;
  document.documentElement.lang = current;
}
