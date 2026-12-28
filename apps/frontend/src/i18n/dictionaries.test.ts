import { afterEach, expect, test, vi } from 'vitest';
import { detectLanguage, DICTIONARIES } from '@/i18n/i18n';

type TextsType = Record<string, string>;

// "errors.NOT_FOUND" → text; functions are called to get theirs.
function flatten(value: unknown, path = ''): TextsType {
  if (typeof value === 'string') return { [path]: value };
  if (typeof value === 'function') return { [path]: value(5) as string };

  return Object.assign(
    {},
    ...Object.entries(value as object).map(([key, child]) =>
      flatten(child, path ? `${path}.${key}` : key),
    ),
  ) as TextsType;
}

function getPlaceholders(text: string): string[] {
  return (text.match(/\{\w+\}/g) ?? []).sort();
}

const ru = flatten(DICTIONARIES.ru);
const uz = flatten(DICTIONARIES.uz);
const en = flatten(DICTIONARIES.en);

afterEach(() => {
  vi.restoreAllMocks();
});

test.each([
  ['uz', uz],
  ['en', en],
])('%s has the same keys and placeholders as ru', (_language, dictionary) => {
  expect(Object.keys(dictionary).sort()).toEqual(Object.keys(ru).sort());

  for (const [key, text] of Object.entries(ru)) {
    expect(getPlaceholders(dictionary[key]), key).toEqual(getPlaceholders(text));
    expect(dictionary[key].trim(), key).not.toBe('');
  }
});

test('Uzbek uses its own letters, not apostrophes', () => {
  for (const [key, text] of Object.entries(uz)) {
    expect(text, key).not.toMatch(/['`‘’]/);
    // U+02BB belongs to o and g only, U+02BC to the glottal stop.
    expect(text, key).not.toMatch(/(?<![oOgG])ʻ|[oOgG]ʼ/);
  }
});

test('language: the saved choice, then the browser, then Uzbek', () => {
  const languages = vi.spyOn(navigator, 'languages', 'get');

  languages.mockReturnValue(['de-DE', 'ru-RU']);
  expect(detectLanguage()).toBe('ru');

  languages.mockReturnValue(['de-DE']);
  expect(detectLanguage()).toBe('uz');

  localStorage.setItem('authbridge.language', 'en');
  expect(detectLanguage()).toBe('en');

  localStorage.setItem('authbridge.language', 'xx');
  expect(detectLanguage()).toBe('uz');
});
