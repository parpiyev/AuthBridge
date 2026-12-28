import { randomInt, randomUUID } from 'node:crypto';
import type { Locator, Page } from '@playwright/test';
import { readCode } from './mail.ts';
import { expect, type PersonType, texts } from './fixtures.ts';

export type ProviderNameType = 'Google' | 'Facebook' | 'Telegram';

export type ProfileType = {
  accountId: string;
  name: string;
  // Empty when the person did not share it.
} & ({ email: string } | { phone: string });

export function createProfile({ fullName, email }: Pick<PersonType, 'fullName' | 'email'>) {
  return { accountId: randomUUID(), name: fullName, email };
}

// Telegram gives a phone number instead of an email, without the plus.
export function createTelegramProfile({ fullName }: Pick<PersonType, 'fullName'>) {
  const lastDigits = String(randomInt(10_000_000)).padStart(7, '0');

  return { accountId: String(randomInt(2 ** 40)), name: fullName, phone: `99890${lastDigits}` };
}

export async function fillNewPassword(page: Page, password: string, confirmation = password) {
  await page.getByLabel(/^(Parol|Yangi parol)$/).fill(password);
  await page.getByLabel(texts.confirmPassword, { exact: true }).fill(confirmation);
}

export async function fillSignUp(page: Page, person: PersonType) {
  await page.goto('/register');
  await page.getByLabel(texts.fullName, { exact: true }).fill(person.fullName);
  await page.getByLabel(texts.email, { exact: true }).fill(person.email);
  await fillNewPassword(page, person.password);
}

export async function submitCode(page: Page, code: string) {
  await page.getByLabel(texts.code, { exact: true }).fill(code);
  await page.getByRole('button', { name: texts.confirm }).click();
}

export async function expectAccount(page: Page, fullName: string) {
  await expect(page).toHaveURL('/account');
  await expect(page.getByRole('heading', { level: 1, name: fullName, exact: true })).toBeVisible();
}

export async function signUp(page: Page, person: PersonType) {
  await fillSignUp(page, person);
  await page.getByRole('button', { name: texts.signUp }).click();
  await expect(page).toHaveURL('/verify');
  await submitCode(page, await readCode(person.email));
  await expectAccount(page, person.fullName);
}

export async function submitSignIn(page: Page, { email, password }: Omit<PersonType, 'fullName'>) {
  await page.getByLabel(texts.email, { exact: true }).fill(email);
  await page.getByLabel(texts.password, { exact: true }).fill(password);
  await page.getByRole('button', { name: texts.signIn }).click();
}

export async function signIn(page: Page, person: PersonType) {
  await page.goto('/login');
  await submitSignIn(page, person);
  await expectAccount(page, person.fullName);
}

// "Sign in again" is about the account that is open, so only the password is asked for.
export async function signInAgain(page: Page, { email, password }: PersonType) {
  await expect(page.getByRole('heading', { name: texts.reauthenticationTitle })).toBeVisible();
  const emailField = page.getByLabel(texts.email, { exact: true });
  await expect(emailField).toHaveValue(email);
  await expect(emailField).not.toBeEditable();
  await page.getByLabel(texts.password, { exact: true }).fill(password);
  await page.getByRole('button', { name: texts.signIn, exact: true }).click();
}

export async function signOut(page: Page) {
  await page.getByRole('button', { name: texts.signOut }).click();
  await expect(page.getByRole('heading', { name: texts.loginTitle })).toBeVisible();
}

// The page of the stand-in for Google, Facebook and Telegram.
export async function agree(page: Page, provider: ProviderNameType, profile: ProfileType) {
  await expect(page.getByRole('heading', { name: `Fake ${provider.toLowerCase()}` })).toBeVisible();
  await page.getByLabel('Account ID').fill(profile.accountId);
  await page.getByLabel('Name').fill(profile.name);
  if ('phone' in profile) await page.locator('input[name=phone]').fill(profile.phone);
  else await page.locator('input[name=email]').fill(profile.email);
  await page.getByRole('button', { name: 'Continue' }).click();
}

export async function refuse(page: Page) {
  await page.getByRole('button', { name: 'Deny' }).click();
}

export function continueWith(page: Page, provider: ProviderNameType) {
  return page.getByRole('link', { name: texts.continueWith.replace('{provider}', provider) });
}

export async function signInWith(page: Page, provider: ProviderNameType, profile: ProfileType) {
  await page.goto('/login');
  await continueWith(page, provider).click();
  await agree(page, provider, profile);
}

// On the page "there is an account with this email".
export function confirmWith(page: Page, provider: ProviderNameType) {
  return page.getByRole('link', { name: texts.linkConfirmWith.replace('{provider}', provider) });
}

export function connectButton(page: Page, provider: ProviderNameType): Locator {
  return page.getByRole('link', { name: texts.connectProvider.replace('{provider}', provider) });
}

export function disconnectButton(page: Page, provider: ProviderNameType): Locator {
  return page.getByRole('button', {
    name: texts.disconnectProvider.replace('{provider}', provider),
  });
}
