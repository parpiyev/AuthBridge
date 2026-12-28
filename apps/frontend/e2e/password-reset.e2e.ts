import { createPerson, expect, openOtherDevice, test, texts } from './support/fixtures.ts';
import { readResetLink } from './support/mail.ts';
import {
  expectAccount,
  fillNewPassword,
  signIn,
  signOut,
  signUp,
  submitSignIn,
} from './support/steps.ts';

test('a new password by the link from the email', async ({ page, browser }) => {
  const person = createPerson();
  const newPassword = `yangi ${person.password}`;
  await signUp(page, person);
  await signOut(page);
  const otherDevice = await openOtherDevice(browser);
  await signIn(otherDevice, person);

  await page.getByRole('link', { name: texts.forgotPassword }).click();
  await page.getByLabel(texts.email, { exact: true }).fill(person.email);
  await page.getByRole('button', { name: texts.sendLink }).click();
  await expect(page.getByRole('heading', { name: texts.sentTitle })).toBeVisible();

  // The letter with the sign-up code was the first one.
  const link = await readResetLink(person.email, 2);
  await page.goto(link);
  await expect(page.getByRole('heading', { name: texts.resetTitle })).toBeVisible();
  await expect(page).toHaveURL('/reset-password');

  await fillNewPassword(page, newPassword, person.password);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expect(page.getByRole('alert')).toHaveText(texts.fieldErrors.PASSWORD_MISMATCH);

  await fillNewPassword(page, newPassword);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.passwordSaved);

  // The other device is signed out and the old password no longer works there.
  await otherDevice.reload();
  await expect(otherDevice).toHaveURL('/login');
  await submitSignIn(otherDevice, person);
  await expect(otherDevice.getByRole('alert')).toHaveText(texts.errors.INVALID_CREDENTIALS);
  await signIn(otherDevice, { ...person, password: newPassword });

  // The link works once.
  await signOut(page);
  await page.goto(link);
  await fillNewPassword(page, `yana ${person.password}`);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expect(page.getByRole('heading', { name: texts.resetInvalidTitle })).toBeVisible();
  await expect(page.getByRole('link', { name: texts.requestNewLink })).toBeVisible();
});

test('the page of a reset link survives a reload', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);
  await page.goto('/forgot-password');
  await page.getByLabel(texts.email, { exact: true }).fill(person.email);
  await page.getByRole('button', { name: texts.sendLink }).click();
  await page.goto(await readResetLink(person.email, 2));
  await expect(page.getByRole('heading', { name: texts.resetTitle })).toBeVisible();

  await page.reload();
  await expect(page.getByRole('heading', { name: texts.resetTitle })).toBeVisible();
  await expect(page).toHaveURL('/reset-password');
  await fillNewPassword(page, `yangi ${person.password}`);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expectAccount(page, person.fullName);
});

test('an unknown email gets the same answer', async ({ page }) => {
  await page.goto('/forgot-password');
  await page.getByLabel(texts.email, { exact: true }).fill(createPerson().email);
  await page.getByRole('button', { name: texts.sendLink }).click();

  await expect(page.getByRole('heading', { name: texts.sentTitle })).toBeVisible();
});
