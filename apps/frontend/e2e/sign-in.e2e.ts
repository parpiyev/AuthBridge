import { createPerson, expect, test, texts } from './support/fixtures.ts';
import { expectAccount, signIn, signOut, signUp, submitSignIn } from './support/steps.ts';

test('sign-in, a wrong password and sign-out', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);

  await submitSignIn(page, { ...person, password: 'boshqa parol' });
  await expect(page.getByRole('alert')).toHaveText(texts.errors.INVALID_CREDENTIALS);
  await expect(page).toHaveURL('/login');

  await submitSignIn(page, person);
  await expectAccount(page, person.fullName);

  await signOut(page);
  await page.goto('/account');
  await expect(page).toHaveURL('/login');
});

test('an unknown email gets the same answer as a wrong password', async ({ page }) => {
  await page.goto('/login');
  await submitSignIn(page, createPerson());

  await expect(page.getByRole('alert')).toHaveText(texts.errors.INVALID_CREDENTIALS);
});

test('after five wrong passwords the waiting time is shown', async ({ page }) => {
  const person = createPerson();
  await page.goto('/login');

  for (let attempt = 1; attempt <= 5; attempt += 1) {
    const answer = page.waitForResponse('**/api/v1/sessions');
    await submitSignIn(page, person);
    expect((await answer).status()).toBe(401);
  }
  await submitSignIn(page, person);

  await expect(page.getByRole('alert')).toContainText(texts.minutes(15));
});

test('the session survives a reload', async ({ page }) => {
  const person = createPerson();
  await signUp(page, person);
  await signOut(page);
  await signIn(page, person);

  await page.reload();
  await expectAccount(page, person.fullName);
});

for (const path of ['/account', '/account/password', '/account/email', '/account/delete']) {
  test(`${path} leads a signed-out person to sign-in`, async ({ page }) => {
    await page.goto(path);

    await expect(page).toHaveURL('/login');
    await expect(page.getByRole('heading', { name: texts.loginTitle })).toBeVisible();
  });
}
