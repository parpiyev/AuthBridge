import { expect, test } from 'vitest';
import { rememberReturnPath, takeReturnPath } from '@/common/reauthentication';

test('gives a known page back once', () => {
  rememberReturnPath('/account/delete');

  expect(takeReturnPath()).toBe('/account/delete');
  expect(takeReturnPath()).toBeNull();
});

test.each([
  'https://evil.example/account',
  '//evil.example',
  '/\\evil.example',
  '/account/../evil',
  '/unknown',
  'javascript:alert(1)',
  '',
])('refuses %j', (path) => {
  // As if something else had written it.
  sessionStorage.setItem('authbridge.return-path', path);

  expect(takeReturnPath()).toBeNull();
});
