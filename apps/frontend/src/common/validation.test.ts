import { expect, test } from 'vitest';
import { validateFullName, validateNewPassword } from '@/common/validation';

test.each([
  ['Aziza', null],
  ['🙂'.repeat(100), null],
  ['🙂'.repeat(101), 'FULL_NAME_TOO_LONG'],
  [` ${'a'.repeat(100)} `, null],
  ['   ', 'REQUIRED'],
  ['\u200B\u200B', 'REQUIRED'],
  ['\u3164', 'REQUIRED'],
  ['\u0301', 'REQUIRED'],
  ['\u200BAziza', null],
])('the name %j', (fullName, expectedError) => {
  expect(validateFullName(fullName, {})).toBe(expectedError);
});

test.each([
  ['🙂'.repeat(8), null],
  ['🙂'.repeat(7), 'PASSWORD_LENGTH'],
  [' '.repeat(8), 'INVALID_PASSWORD'],
  ['\t\u00A0'.repeat(4), 'INVALID_PASSWORD'],
  ['a b c d ', null],
])('the password %j', (password, expectedError) => {
  expect(validateNewPassword(password, {})).toBe(expectedError);
});
