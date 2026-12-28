import { expirePendingLink } from './support/database.ts';
import { createPerson, expect, test, texts } from './support/fixtures.ts';
import {
  agree,
  confirmWith,
  connectButton,
  createProfile,
  disconnectButton,
  expectAccount,
  signIn,
  signInWith,
  signOut,
  signUp,
} from './support/steps.ts';

const linkGoogle = texts.linkSubmit.replace('{provider}', 'Google');

test('a matching email is linked after the password of the account', async ({ page }) => {
  const person = createPerson();
  const profile = createProfile({ ...person, fullName: 'Boshqa ism' });
  await signUp(page, person);
  await signOut(page);

  await signInWith(page, 'Google', profile);
  await expect(page).toHaveURL('/link');
  await expect(page.getByRole('heading', { name: texts.linkTitle })).toBeVisible();
  await expect(page.getByText(person.email)).toBeVisible();
  // The page does not say which methods the account has.
  await expect(confirmWith(page, 'Facebook')).toBeVisible();

  await page.getByLabel(texts.password, { exact: true }).fill('boshqa parol');
  await page.getByRole('button', { name: linkGoogle }).click();
  await expect(page.getByRole('alert')).toHaveText(texts.errors.INVALID_CREDENTIALS);

  await page.getByLabel(texts.password, { exact: true }).fill(person.password);
  await page.getByRole('button', { name: linkGoogle }).click();
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.googleConnected);
  await expect(disconnectButton(page, 'Google')).toBeEnabled();

  await signOut(page);
  await signInWith(page, 'Google', profile);
  await expectAccount(page, person.fullName);
});

test('a cancelled link leaves the account as it was', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);

  await signInWith(page, 'Google', createProfile(person));
  await page.getByRole('button', { name: texts.chooseAnotherMethod }).click();
  await expect(page).toHaveURL('/login');

  await signIn(page, person);
  await expect(connectButton(page, 'Google')).toBeVisible();

  await page.goto('/link');
  await expect(page.getByRole('heading', { name: texts.linkExpiredTitle })).toBeVisible();
});

test('an ordinary sign-in does not connect the waiting provider', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);
  await signInWith(page, 'Google', createProfile(person));
  await expect(page).toHaveURL('/link');

  await signIn(page, person);
  await expect(connectButton(page, 'Google')).toBeVisible();
});

test('a link that expired over the open form is reported', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);
  await signInWith(page, 'Google', createProfile(person));
  await expect(page.getByRole('heading', { name: texts.linkTitle })).toBeVisible();
  await expirePendingLink(person.email);

  await page.getByLabel(texts.password, { exact: true }).fill(person.password);
  await page.getByRole('button', { name: linkGoogle }).click();
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.LINK_EXPIRED);
  await expect(connectButton(page, 'Google')).toBeVisible();
});

test('a matching email is linked after signing in with the connected provider', async ({
  page,
}) => {
  const person = createPerson();
  const googleProfile = createProfile(person);
  await signInWith(page, 'Google', googleProfile);
  await expectAccount(page, person.fullName);
  await signOut(page);

  await signInWith(page, 'Facebook', createProfile(person));
  await expect(page).toHaveURL('/link');
  // The page does not say that this account has no password.
  await expect(page.getByLabel(texts.password, { exact: true })).toBeVisible();

  await confirmWith(page, 'Google').click();
  await agree(page, 'Google', createProfile(createPerson()));
  await expect(page).toHaveURL('/link');
  await expect(page.getByRole('alert')).toHaveText(texts.errors.IDENTITY_NOT_LINKED);

  await confirmWith(page, 'Google').click();
  await agree(page, 'Google', googleProfile);
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.facebookConnected);
  await expect(disconnectButton(page, 'Facebook')).toBeEnabled();
});
