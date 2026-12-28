import { useSyncExternalStore } from 'react';
import { en } from '@/i18n/en';
import { ru, type DictionaryType } from '@/i18n/ru';
import { uz } from '@/i18n/uz';

const LANGUAGE_STORAGE_KEY = 'authbridge.language';

export const DICTIONARIES = { uz, ru, en } satisfies Record<string, DictionaryType>;

export type LanguageType = keyof typeof DICTIONARIES;

export const LANGUAGES: LanguageType[] = ['uz', 'ru', 'en'];

function findLanguage(candidate: string | null): LanguageType | undefined {
  return LANGUAGES.find((language) => language === candidate);
}

// The saved choice, then the first known language of the browser, then Uzbek.
export function detectLanguage(): LanguageType {
  const browserLanguage = navigator.languages
    .map((tag) => findLanguage(tag.toLowerCase().split('-')[0]))
    .find(Boolean);

  return findLanguage(localStorage.getItem(LANGUAGE_STORAGE_KEY)) ?? browserLanguage ?? 'uz';
}

const listeners = new Set<() => void>();
let currentLanguage = detectLanguage();
document.documentElement.lang = currentLanguage;

export function getLanguage(): LanguageType {
  return currentLanguage;
}

// Without a page reload: a half-filled form must not be lost.
export function changeLanguage(language: LanguageType) {
  localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
  currentLanguage = language;
  document.documentElement.lang = language;
  listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function useLanguage(): LanguageType {
  return useSyncExternalStore(subscribe, getLanguage);
}

export function useDictionary(): DictionaryType {
  return DICTIONARIES[useLanguage()];
}
