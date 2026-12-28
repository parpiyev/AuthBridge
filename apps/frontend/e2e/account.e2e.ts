import { makeSignInOld } from './support/database.ts';
import { createPerson, expect, openOtherDevice, test, texts } from './support/fixtures.ts';
import { readCode } from './support/mail.ts';
import {
  agree,
  connectButton,
  continueWith,
  createProfile,
  disconnectButton,
  expectAccount,
  fillNewPassword,
  refuse,
  signIn,
  signInAgain,
  signInWith,
  signOut,
  signUp,
  submitCode,
  submitSignIn,
} from './support/steps.ts';

test('a provider is connected, used and disconnected', async ({ page }) => {
  const person = createPerson();
  const profile = createProfile({ ...person, email: createPerson().email });
  await signUp(page, person);

  await connectButton(page, 'Google').click();
  await refuse(page);
  await expect(page).toHaveURL('/account');
  await expect(page.getByRole('alert')).toHaveText(texts.errors.OAUTH_DENIED);

  await connectButton(page, 'Google').click();
  await agree(page, 'Google', profile);
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.googleConnected);

  await signOut(page);
  await signInWith(page, 'Google', profile);
  await expectAccount(page, person.fullName);

  await disconnectButton(page, 'Google').click();
  await expect(page.getByRole('status')).toHaveText(texts.notices.methodDisconnected);
  await page.reload();
  await expect(connectButton(page, 'Google')).toBeVisible();
});

test('the last method cannot be disconnected until there is another one', async ({ page }) => {
  const person = createPerson();
  await signInWith(page, 'Google', createProfile(person));
  await expectAccount(page, person.fullName);
  await expect(disconnectButton(page, 'Google')).toBeDisabled();
  await expect(page.getByText(texts.lastMethod)).toBeVisible();

  await connectButton(page, 'Facebook').click();
  await agree(page, 'Facebook', createProfile(person));
  await expect(page.getByRole('status')).toHaveText(texts.notices.facebookConnected);

  await disconnectButton(page, 'Google').click();
  await expect(connectButton(page, 'Google')).toBeVisible();
  await expect(disconnectButton(page, 'Facebook')).toBeDisabled();
});

test('a provider account of somebody else cannot be connected', async ({ page }) => {
  const owner = createPerson();
  const profile = createProfile(owner);
  await signInWith(page, 'Google', profile);
  await expectAccount(page, owner.fullName);
  await signOut(page);

  const person = createPerson();
  await signUp(page, person);
  await connectButton(page, 'Google').click();
  await agree(page, 'Google', profile);
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.IDENTITY_IN_USE);
  await expect(connectButton(page, 'Google')).toBeVisible();
});

test('a Facebook account gets an email and then a password', async ({ page }) => {
  const person = createPerson();
  await signInWith(page, 'Facebook', createProfile({ ...person, email: '' }));
  await expectAccount(page, person.fullName);

  await page.getByRole('link', { name: texts.addEmail }).click();
  await page.getByLabel(texts.email, { exact: true }).fill(person.email);
  await page.getByRole('button', { name: texts.sendCode }).click();
  await expect(page.getByRole('heading', { name: texts.codeTitle })).toBeVisible();
  await submitCode(page, await readCode(person.email));
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.emailConfirmed);

  await page.getByRole('link', { name: texts.setPassword }).click();
  await fillNewPassword(page, person.password);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.passwordSaved);

  await signOut(page);
  await signIn(page, person);
  await expect(disconnectButton(page, 'Facebook')).toBeEnabled();
});

test('changing the password closes the other sessions', async ({ page, browser }) => {
  const person = createPerson();
  await signUp(page, person);
  const otherDevice = await openOtherDevice(browser);
  await signIn(otherDevice, person);

  await page.getByRole('link', { name: texts.changePassword }).click();
  await fillNewPassword(page, `yangi ${person.password}`);
  await page.getByRole('button', { name: texts.savePassword }).click();
  await expect(page.getByRole('status')).toHaveText(texts.notices.passwordSaved);

  await page.reload();
  await expectAccount(page, person.fullName);
  await otherDevice.reload();
  await expect(otherDevice).toHaveURL('/login');
});

test('an old sign-in has to be repeated before the password is changed', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await makeSignInOld(person.email);
  await page.reload();

  await page.getByRole('link', { name: texts.changePassword }).click();
  await signInAgain(page, person);

  await expect(page).toHaveURL('/account/password');
  await expect(page.getByLabel(texts.newPassword, { exact: true })).toBeVisible();
});

test('signing in again never opens another account', async ({ page }) => {
  const person = createPerson();
  const profile = createProfile(person);
  await signInWith(page, 'Google', profile);
  await expectAccount(page, person.fullName);
  await makeSignInOld(person.email);
  await page.reload();

  await page.getByRole('link', { name: texts.deleteAccount }).click();
  await expect(page.getByRole('heading', { name: texts.reauthenticationTitle })).toBeVisible();
  await expect(page.getByText(`${person.fullName}, ${person.email}`)).toBeVisible();
  // Only the methods of this account.
  await expect(continueWith(page, 'Facebook')).toBeHidden();
  await expect(page.getByLabel(texts.password, { exact: true })).toBeHidden();

  await continueWith(page, 'Google').click();
  await agree(page, 'Google', createProfile(createPerson()));
  await expect(page).toHaveURL('/login');
  await expect(page.getByRole('alert')).toHaveText(texts.errors.IDENTITY_NOT_LINKED);
  await expect(page.getByText(`${person.fullName}, ${person.email}`)).toBeVisible();

  await continueWith(page, 'Google').click();
  await agree(page, 'Google', profile);
  await expect(page).toHaveURL('/account/delete');
  await expect(page.getByText(`${person.fullName}, ${person.email}`)).toBeVisible();
  await page.goto('/account');
  await expectAccount(page, person.fullName);
});

test('an open page never deletes an account it does not show', async ({ page, context }) => {
  const [first, second] = [createPerson(), createPerson()];
  await signUp(page, second);
  await signOut(page);
  await signUp(page, first);
  await page.getByRole('link', { name: texts.deleteAccount }).click();
  await expect(page.getByText(`${first.fullName}, ${first.email}`)).toBeVisible();

  const otherTab = await context.newPage();
  await otherTab.goto('/account');
  await signOut(otherTab);
  await signIn(otherTab, second);

  await page.getByRole('button', { name: texts.deleteConfirm }).click();
  await expectAccount(page, second.fullName);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.ACCOUNT_CHANGED);

  await otherTab.reload();
  await expectAccount(otherTab, second.fullName);
  await signOut(otherTab);
  await signIn(otherTab, first);
});

test('a deleted account is gone and its owner comes back as a new person', async ({ page }) => {
  const person = createPerson();
  const profile = createProfile(person);
  await signUp(page, person);
  await connectButton(page, 'Google').click();
  await agree(page, 'Google', profile);
  await expect(disconnectButton(page, 'Google')).toBeVisible();

  await page.getByRole('link', { name: texts.deleteAccount }).click();
  await expect(page.getByRole('heading', { name: texts.deleteTitle })).toBeVisible();
  await expect(page.getByText(`${person.fullName}, ${person.email}`)).toBeVisible();
  await page.getByRole('link', { name: texts.cancel }).click();
  await expectAccount(page, person.fullName);

  await page.getByRole('link', { name: texts.deleteAccount }).click();
  await page.getByRole('button', { name: texts.deleteConfirm }).click();
  await expect(page).toHaveURL('/login');
  await expect(page.getByRole('status')).toHaveText(texts.notices.accountDeleted);

  await submitSignIn(page, person);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.INVALID_CREDENTIALS);

  // No question about an existing account, and no password left from the old one.
  await signInWith(page, 'Google', profile);
  await expectAccount(page, person.fullName);
  await expect(page.getByText(texts.passwordNotSet)).toBeVisible();
});
