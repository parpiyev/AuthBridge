import { createPerson, expect, openOtherDevice, test, texts } from './support/fixtures.ts';
import {
  agree,
  continueWith,
  createProfile,
  expectAccount,
  refuse,
  signInWith,
  signOut,
} from './support/steps.ts';

for (const provider of ['Google', 'Facebook'] as const) {
  test(`${provider}: a new person is registered from the sign-in page and comes back`, async ({
    page,
    browser,
  }) => {
    const person = createPerson();
    const profile = createProfile(person);
    await signInWith(page, provider, profile);
    await expectAccount(page, person.fullName);
    await expect(page.getByRole('main')).toContainText(person.email);

    // A changed name shows that it is the same account, not a new one.
    const newName = `${person.fullName} (yangi)`;
    await page.getByRole('button', { name: texts.editName }).click();
    await page.getByLabel(texts.fullName, { exact: true }).fill(newName);
    await page.getByRole('button', { name: texts.save }).click();
    await expectAccount(page, newName);

    await signOut(page);
    await signInWith(page, provider, profile);
    await expectAccount(page, newName);

    const otherDevice = await openOtherDevice(browser);
    await signInWith(otherDevice, provider, profile);
    await expectAccount(otherDevice, newName);
  });

  test(`${provider}: a refusal returns to sign-in with the other methods`, async ({ page }) => {
    await page.goto('/login');
    await continueWith(page, provider).click();
    await refuse(page);

    await expect(page).toHaveURL('/login');
    await expect(page.getByRole('alert')).toHaveText(texts.errors.OAUTH_DENIED);
    await expect(continueWith(page, 'Google')).toBeVisible();
    await expect(continueWith(page, 'Facebook')).toBeVisible();
    await expect(page.getByLabel(texts.email, { exact: true })).toBeVisible();
  });
}

test('signing in with a provider works while another tab has started it too', async ({
  page,
  context,
}) => {
  const person = createPerson();
  await page.goto('/login');
  await continueWith(page, 'Google').click();
  const otherTab = await context.newPage();
  await otherTab.goto('/login');
  await continueWith(otherTab, 'Facebook').click();
  await expect(otherTab.getByRole('heading', { name: 'Fake facebook' })).toBeVisible();

  await agree(page, 'Google', createProfile(person));
  await expectAccount(page, person.fullName);
});

test('Facebook without an email still opens an account', async ({ page }) => {
  const person = createPerson();
  await signInWith(page, 'Facebook', createProfile({ ...person, email: '' }));

  await expectAccount(page, person.fullName);
  await expect(page.getByText(texts.noEmail).first()).toBeVisible();
  await expect(page.getByRole('link', { name: texts.addEmail })).toBeVisible();
});

test('the email from Facebook is shown as not confirmed', async ({ page }) => {
  const person = createPerson();
  await signInWith(page, 'Facebook', createProfile(person));

  await expectAccount(page, person.fullName);
  const unconfirmed = texts.emailUnconfirmed.replace('{email}', person.email);
  await expect(page.getByText(unconfirmed).first()).toBeVisible();
  await expect(page.getByRole('link', { name: texts.confirmEmail })).toBeVisible();
});
