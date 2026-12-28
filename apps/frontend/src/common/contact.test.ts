import { expect, test } from 'vitest';
import { describeAccount, formatPhone, getContact } from '@/common/contact';
import { ME, TELEGRAM_ME } from '@/test-server';

test.each([
  ['+998901234567', '+998 90 123 45 67'],
  ['+99890123456', '+99890123456'],
  ['+4915112345678', '+4915112345678'],
  ['+79001234567', '+79001234567'],
])('the number %s is shown as %s', (phone, expectedText) => {
  expect(formatPhone(phone)).toBe(expectedText);
});

test('an account is known by its email, then by its number', () => {
  const both = { ...TELEGRAM_ME, email: ME.email };

  expect(getContact(both)).toBe(ME.email);
  expect(describeAccount(TELEGRAM_ME)).toBe('Aziza Karimova, +998 90 123 45 67');
  expect(describeAccount({ ...TELEGRAM_ME, identities: [] })).toBe('Aziza Karimova');
});
