import { formatPhone } from '../src/common/contact.ts';
import { createPerson, expect, openOtherDevice, test, texts } from './support/fixtures.ts';
import {
  agree,
  connectButton,
  continueWith,
  createTelegramProfile,
  disconnectButton,
  expectAccount,
  signInWith,
  signOut,
  signUp,
} from './support/steps.ts';

test('a new person is in at once, sees the number and comes back', async ({ page, browser }) => {
  const person = createPerson();
  const profile = createTelegramProfile(person);
  await signInWith(page, 'Telegram', profile);

  await expectAccount(page, person.fullName);
  // Under the name and in the list of methods.
  await expect(page.getByText(formatPhone(`+${profile.phone}`), { exact: true })).toHaveCount(2);
  await expect(page.getByRole('link', { name: texts.addEmail })).toBeVisible();
  await expect(page.getByRole('link', { name: texts.setPassword })).toBeHidden();

  // A changed name shows that it is the same account, not a new one.
  const newName = `${person.fullName} (yangi)`;
  await page.getByRole('button', { name: texts.editName }).click();
  await page.getByLabel(texts.fullName, { exact: true }).fill(newName);
  await page.getByRole('button', { name: texts.save }).click();
  await expectAccount(page, newName);

  const otherDevice = await openOtherDevice(browser);
  await signInWith(otherDevice, 'Telegram', profile);
  await expectAccount(otherDevice, newName);
});

test('without a number nobody is signed in and nothing is created', async ({ page }) => {
  const person = createPerson();
  const profile = createTelegramProfile(person);
  await signInWith(page, 'Telegram', { ...profile, phone: '' });

  await expect(page).toHaveURL('/login');
  await expect(page.getByRole('alert')).toHaveText(texts.errors.PHONE_REQUIRED);
  await page.goto('/account');
  await expect(page).toHaveURL('/login');

  // The account opened now has the name given now, so there was none before.
  const secondName = `${person.fullName} ikkinchi`;
  await signInWith(page, 'Telegram', { ...profile, name: secondName });
  await expectAccount(page, secondName);
});

test('Telegram is connected with a number, used and disconnected', async ({ page }) => {
  const person = createPerson();
  const profile = createTelegramProfile(person);
  await signUp(page, person);

  await connectButton(page, 'Telegram').click();
  await agree(page, 'Telegram', { ...profile, phone: '' });
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.PHONE_REQUIRED);

  await connectButton(page, 'Telegram').click();
  await agree(page, 'Telegram', profile);
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('status')).toHaveText(texts.notices.telegramConnected);
  const phone = page.getByText(formatPhone(`+${profile.phone}`), { exact: true });
  await expect(phone).toBeVisible();

  await signOut(page);
  await signInWith(page, 'Telegram', profile);
  await expectAccount(page, person.fullName);

  await disconnectButton(page, 'Telegram').click();
  await expect(page.getByRole('status')).toHaveText(texts.notices.methodDisconnected);
  await page.reload();
  await expect(connectButton(page, 'Telegram')).toBeVisible();
  await expect(phone).toBeHidden();
});

test('an account with Telegram only is deleted for good', async ({ page }) => {
  const person = createPerson();
  const profile = createTelegramProfile(person);
  await signInWith(page, 'Telegram', profile);
  await expectAccount(page, person.fullName);
  await expect(disconnectButton(page, 'Telegram')).toBeDisabled();

  await page.getByRole('link', { name: texts.deleteAccount }).click();
  const account = `${person.fullName}, ${formatPhone(`+${profile.phone}`)}`;
  await expect(page.getByText(account)).toBeVisible();
  await page.getByRole('button', { name: texts.deleteConfirm }).click();
  await expect(page).toHaveURL('/login');
  await expect(page.getByRole('status')).toHaveText(texts.notices.accountDeleted);

  const newName = `${person.fullName} qaytdi`;
  await continueWith(page, 'Telegram').click();
  await agree(page, 'Telegram', { ...profile, name: newName });
  await expectAccount(page, newName);
});
