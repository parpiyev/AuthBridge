import { createPerson, expect, openOtherDevice, test, texts } from './support/fixtures.ts';
import { readCode, waitForLetter } from './support/mail.ts';
import { expectAccount, fillSignUp, signIn, signOut, signUp, submitCode } from './support/steps.ts';

test('an account appears after the code from the email', async ({ page }) => {
  const person = createPerson();
  await fillSignUp(page, person);
  await page.getByRole('button', { name: texts.signUp }).click();

  await expect(page.getByRole('heading', { name: texts.codeTitle })).toBeVisible();
  await expect(page.getByText(person.email)).toBeVisible();
  const code = await readCode(person.email);

  const wrongCode = code === '000000' ? '000001' : '000000';
  await submitCode(page, wrongCode);
  await expect(page.getByRole('alert')).toHaveText(texts.errors.INVALID_CODE);
  await expect(page.getByLabel(texts.code, { exact: true })).toBeFocused();

  await submitCode(page, code);
  await expectAccount(page, person.fullName);
  await expect(page.getByRole('main')).toContainText(person.email);

  await signOut(page);
  await signIn(page, person);
});

test('the code screen survives a reload', async ({ page }) => {
  const person = createPerson();
  await fillSignUp(page, person);
  await page.getByRole('button', { name: texts.signUp }).click();
  const code = await readCode(person.email);

  await page.reload();
  await submitCode(page, code);
  await expectAccount(page, person.fullName);
});

test('a taken email gets the same screen and another letter', async ({ page, browser }) => {
  const person = createPerson();
  await signUp(page, person);

  // The same device would have to wait 60 seconds before another letter.
  const otherDevice = await openOtherDevice(browser);
  await fillSignUp(otherDevice, person);
  await otherDevice.getByRole('button', { name: texts.signUp }).click();
  await expect(otherDevice.getByRole('heading', { name: texts.codeTitle })).toBeVisible();

  const letter = await waitForLetter(person.email, 2);
  expect(letter.Subject).toContain('sizda hisob bor');
  expect(letter.Text).toContain('/login');
  expect(letter.Text).toContain('/forgot-password');
});

test('an address the server refuses is reported under its field', async ({ page }) => {
  await fillSignUp(page, { ...createPerson(), email: 'gʻani@qa.example' });
  await page.getByRole('button', { name: texts.signUp }).click();

  await expect(page.getByRole('alert')).toHaveText(texts.fieldErrors.INVALID_EMAIL);
  const email = page.getByLabel(texts.email, { exact: true });
  await expect(email).toBeFocused();
  await expect(email).toHaveAttribute('aria-invalid', 'true');
});

test('a name of 60 emoji is within the limit of 100 characters', async ({ page }) => {
  await fillSignUp(page, { ...createPerson(), fullName: '🙂'.repeat(60) });
  await page.getByRole('button', { name: texts.signUp }).click();

  await expect(page).toHaveURL('/verify');
});

test('different passwords are reported and nothing is sent', async ({ page }) => {
  const person = createPerson();
  const sentSignups: string[] = [];
  page.on('request', (request) => {
    if (request.method() === 'POST') sentSignups.push(request.url());
  });
  await fillSignUp(page, person);
  const confirmation = page.getByLabel(texts.confirmPassword, { exact: true });
  await confirmation.fill(`${person.password}x`);
  await page.getByRole('button', { name: texts.signUp }).click();

  await expect(page.getByRole('alert')).toHaveText(texts.fieldErrors.PASSWORD_MISMATCH);
  await expect(confirmation).toBeFocused();
  await expect(confirmation).toHaveAttribute('aria-invalid', 'true');
  expect(sentSignups).toEqual([]);

  await confirmation.fill(person.password);
  await page.getByRole('button', { name: texts.signUp }).click();
  await expect(page).toHaveURL('/verify');
});

test('each password field has its own eye button', async ({ page }) => {
  await page.goto('/register');
  const password = page.getByLabel(texts.password, { exact: true });
  const confirmation = page.getByLabel(texts.confirmPassword, { exact: true });
  await password.fill('koʻprik ustuni');
  await expect(password).toHaveAttribute('type', 'password');

  await page.getByRole('button', { name: texts.showPassword, exact: true }).click();
  await expect(password).toHaveAttribute('type', 'text');
  await expect(password).toHaveValue('koʻprik ustuni');
  await expect(confirmation).toHaveAttribute('type', 'password');

  await page.getByRole('button', { name: texts.hidePassword, exact: true }).click();
  await expect(password).toHaveAttribute('type', 'password');
});
