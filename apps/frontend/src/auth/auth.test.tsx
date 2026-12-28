import { cleanup, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { expect, test, vi } from 'vitest';
import { en } from '@/i18n/en';
import { openApp } from '@/test-app';
import { answerError, API, ME, refuseField, server, signedInAs, signedOut } from '@/test-server';

const PASSWORD = 'a long enough phrase';

function getPath() {
  return window.location.pathname + window.location.search + window.location.hash;
}

async function fillSignup(password: string, confirmation: string) {
  await userEvent.type(await screen.findByLabelText(en.fullName), ' Aziza ');
  await userEvent.type(screen.getByLabelText(en.email), 'aziza@misol.uz');
  await userEvent.type(screen.getByLabelText(en.password), password);
  await userEvent.type(screen.getByLabelText(en.confirmPassword), confirmation);
  await userEvent.click(screen.getByRole('button', { name: en.signUp }));
}

async function signInWithPassword() {
  await userEvent.type(await screen.findByLabelText(en.email), 'aziza@misol.uz');
  await userEvent.type(screen.getByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.signIn }));
}

function toChallenge(email: string) {
  return {
    id: 'signup-1',
    email,
    expiresAt: new Date(Date.now() + 600_000).toISOString(),
    resendAt: new Date(Date.now() + 60_000).toISOString(),
  };
}

test('sign-in opens the account page and moves the focus to its title', async () => {
  signedOut();
  server.use(http.post(`${API}/sessions`, () => HttpResponse.json(ME, { status: 201 })));
  openApp('/');

  await signInWithPassword();

  const title = await screen.findByRole('heading', { level: 1, name: ME.fullName });
  expect(getPath()).toBe('/account');
  expect(document.activeElement).toBe(title);
  expect(document.title).toBe('Account — AuthBridge');
});

test('a refused sign-in marks both fields and says the way out', async () => {
  signedOut();
  server.use(http.post(`${API}/sessions`, () => answerError(401, 'INVALID_CREDENTIALS')));
  openApp('/login');

  await signInWithPassword();

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.INVALID_CREDENTIALS);
  expect(screen.getByLabelText(en.email).getAttribute('aria-invalid')).toBe('true');
  expect(screen.getByLabelText(en.password).getAttribute('aria-invalid')).toBe('true');
});

test('one click sends one request, the button keeps its label', async () => {
  signedOut();
  const onRequest = vi.fn();
  let answer = () => {};
  const answered = new Promise<void>((resolve) => (answer = resolve));
  server.use(
    http.post(`${API}/sessions`, async () => {
      onRequest();
      await answered;
      return HttpResponse.json(ME, { status: 201 });
    }),
  );
  openApp('/login');

  await signInWithPassword();
  const button = screen.getByRole<HTMLButtonElement>('button', { name: en.signIn });
  expect(button.disabled).toBe(true);
  await userEvent.type(screen.getByLabelText(en.password), '{Enter}');
  answer();

  await screen.findByRole('heading', { name: ME.fullName });
  expect(onRequest).toHaveBeenCalledTimes(1);
});

test('different passwords are reported under the second field, nothing is sent', async () => {
  signedOut();
  openApp('/register');

  await fillSignup(PASSWORD, 'another phrase');

  const confirmation = screen.getByLabelText(en.confirmPassword);
  expect(screen.getByRole('alert').textContent).toBe(en.fieldErrors.PASSWORD_MISMATCH);
  expect(confirmation.getAttribute('aria-invalid')).toBe('true');
  expect(confirmation.getAttribute('aria-describedby')).toBe(screen.getByRole('alert').id);
  expect(document.activeElement).toBe(confirmation);
});

test('the eye shows and hides only its own field', async () => {
  signedOut();
  openApp('/register');
  const password = await screen.findByLabelText<HTMLInputElement>(en.password);
  const confirmation = screen.getByLabelText<HTMLInputElement>(en.confirmPassword);

  await userEvent.click(screen.getByRole('button', { name: en.showPassword }));
  expect([password.type, confirmation.type]).toEqual(['text', 'password']);

  await userEvent.click(screen.getByRole('button', { name: en.hidePassword }));
  await userEvent.click(screen.getByRole('button', { name: en.showConfirmation }));
  expect([password.type, confirmation.type]).toEqual(['password', 'text']);
});

test('sign-up → code → account; one password is sent and never stored', async () => {
  signedOut();
  const onSignup = vi.fn();
  server.use(
    http.post(`${API}/signups`, async ({ request }) => {
      onSignup(await request.json());
      return HttpResponse.json(toChallenge('aziza@misol.uz'), { status: 201 });
    }),
    http.post(`${API}/signups/signup-1/verification`, async ({ request }) => {
      const { code } = (await request.json()) as { code: string };
      return code === '123456'
        ? HttpResponse.json(ME, { status: 201 })
        : answerError(400, 'INVALID_CODE');
    }),
  );
  openApp('/register');

  await fillSignup(PASSWORD, PASSWORD);

  const code = await screen.findByLabelText<HTMLInputElement>(en.code);
  expect(getPath()).toBe('/verify');
  expect(onSignup).toHaveBeenCalledWith({
    fullName: 'Aziza',
    email: 'aziza@misol.uz',
    password: PASSWORD,
  });
  expect(JSON.stringify({ ...sessionStorage, ...localStorage })).not.toContain(PASSWORD);
  expect(screen.getByText(/new one in (1:00|0:5\d)/)).toBeTruthy();
  expect(screen.queryByRole('button', { name: en.resend })).toBeNull();

  await userEvent.type(code, '000000');
  await userEvent.click(screen.getByRole('button', { name: en.confirm }));
  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.INVALID_CODE);

  await userEvent.clear(code);
  await userEvent.click(code);
  await userEvent.paste('123 456');
  await userEvent.click(screen.getByRole('button', { name: en.confirm }));

  await screen.findByRole('heading', { name: ME.fullName });
  expect(sessionStorage.length).toBe(0);
});

test('the code screen survives a reload and can ask for a new code', async () => {
  const past = new Date(Date.now() - 1000).toISOString();
  const challenge = { id: 'signup-1', email: 'aziza@misol.uz', expiresAt: past, resendAt: past };
  sessionStorage.setItem('authbridge.signup', JSON.stringify(challenge));
  signedOut();
  server.use(
    http.post(`${API}/signups/signup-1/codes`, () =>
      HttpResponse.json(
        { ...challenge, resendAt: new Date(Date.now() + 60_000).toISOString() },
        { status: 201 },
      ),
    ),
  );
  openApp('/verify');

  await userEvent.click(await screen.findByRole('button', { name: en.resend }));

  expect((await screen.findByRole('status')).textContent).toBe(en.codeResent);
  expect(screen.queryByRole('button', { name: en.resend })).toBeNull();
});

test('when the codes have run out, the way is to start again', async () => {
  const past = new Date(Date.now() - 1000).toISOString();
  const challenge = { ...toChallenge('aziza@misol.uz'), resendAt: past, fullName: 'Aziza' };
  sessionStorage.setItem('authbridge.signup', JSON.stringify(challenge));
  signedOut();
  server.use(http.post(`${API}/signups/signup-1/codes`, () => answerError(409, 'TOO_MANY_CODES')));
  openApp('/verify');

  await userEvent.click(await screen.findByRole('button', { name: en.resend }));

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.TOO_MANY_CODES);
  await userEvent.type(screen.getByLabelText(en.code), '1');
  expect(screen.queryByRole('button', { name: en.resend })).toBeNull();
  await userEvent.click(screen.getByRole('button', { name: en.startAgain }));
  await screen.findByRole('heading', { name: en.registerTitle });
});

test('changing the email keeps the typed name, but never the password', async () => {
  signedOut();
  server.use(
    http.post(`${API}/signups`, () =>
      HttpResponse.json(toChallenge('aziza@misol.uz'), { status: 201 }),
    ),
  );
  openApp('/register');
  await fillSignup(PASSWORD, PASSWORD);

  await userEvent.click(await screen.findByRole('button', { name: en.changeEmail }));

  expect((await screen.findByLabelText<HTMLInputElement>(en.fullName)).value).toBe('Aziza');
  expect(screen.getByLabelText<HTMLInputElement>(en.email).value).toBe('aziza@misol.uz');
  expect(screen.getByLabelText<HTMLInputElement>(en.password).value).toBe('');
});

test('a field refused by the backend is marked, focused and forgiven when it changes', async () => {
  signedOut();
  server.use(http.post(`${API}/signups`, () => refuseField('email')));
  openApp('/register');
  await fillSignup(PASSWORD, PASSWORD);

  const email = screen.getByLabelText(en.email);
  const alert = await screen.findByRole('alert');
  expect(alert.textContent).toBe(en.fieldErrors.INVALID_EMAIL);
  expect(email.getAttribute('aria-describedby')).toBe(alert.id);
  expect(email.getAttribute('aria-invalid')).toBe('true');
  expect(document.activeElement).toBe(email);

  await userEvent.type(email, 'x');
  expect(screen.queryByRole('alert')).toBeNull();
  expect(email.getAttribute('aria-invalid')).toBeNull();
});

test('an old answer of the server does not stay beside a new mistake', async () => {
  signedOut();
  server.use(http.post(`${API}/sessions`, () => answerError(401, 'INVALID_CREDENTIALS')));
  openApp('/login?error=OAUTH_DENIED');
  await signInWithPassword();
  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.INVALID_CREDENTIALS);

  await userEvent.clear(screen.getByLabelText(en.password));
  expect(screen.queryByRole('alert')).toBeNull();

  await userEvent.click(screen.getByRole('button', { name: en.signIn }));
  expect(screen.getByRole('alert').textContent).toBe(en.fieldErrors.REQUIRED);
});

test('without a started sign-up the code screen leads to it', async () => {
  signedOut();
  openApp('/verify');

  await screen.findByRole('heading', { name: en.registerTitle });
  expect(getPath()).toBe('/register');
});

test('the reset token leaves the address at once and is sent with the password', async () => {
  signedOut();
  const onReset = vi.fn();
  server.use(
    http.put(`${API}/password-resets/current`, async ({ request }) => {
      onReset(await request.json());
      return HttpResponse.json(ME);
    }),
  );
  openApp('/reset-password#token=secret-token');
  expect(getPath()).toBe('/reset-password');

  await userEvent.type(screen.getByLabelText(en.newPassword), PASSWORD);
  await userEvent.type(screen.getByLabelText(en.confirmPassword), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.savePassword }));

  expect((await screen.findByRole('status')).textContent).toBe(en.notices.passwordSaved);
  expect(sessionStorage.length).toBe(0);
  expect(onReset).toHaveBeenCalledWith({ token: 'secret-token', password: PASSWORD });
});

test('the reset page survives a reload until the link is refused', async () => {
  signedOut();
  server.use(
    http.put(`${API}/password-resets/current`, () => answerError(400, 'INVALID_RESET_TOKEN')),
  );
  openApp('/reset-password#token=secret-token');
  expect(getPath()).toBe('/reset-password');

  cleanup();
  openApp('/reset-password');
  await userEvent.type(screen.getByLabelText(en.newPassword), PASSWORD);
  await userEvent.type(screen.getByLabelText(en.confirmPassword), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.savePassword }));

  await screen.findByRole('heading', { name: en.resetInvalidTitle });
  expect(sessionStorage.length).toBe(0);
});

test('a used reset link offers a new one', async () => {
  signedOut();
  openApp('/reset-password');

  expect(screen.getByRole('heading', { name: en.resetInvalidTitle })).toBeTruthy();
  await userEvent.click(screen.getByRole('link', { name: en.requestNewLink }));
  expect(getPath()).toBe('/forgot-password');
});

function waitForLink(provider: string) {
  server.use(
    http.get(`${API}/identity-links/current`, () =>
      HttpResponse.json({ provider, email: 'aziza@misol.uz' }),
    ),
  );
}

test('link: both ways to confirm are offered, the way back cancels it', async () => {
  signedOut();
  waitForLink('facebook');
  const onCancel = vi.fn();
  server.use(
    http.delete(`${API}/identity-links/current`, () => {
      onCancel();
      return new HttpResponse(null, { status: 204 });
    }),
  );
  openApp('/link');

  await screen.findByRole('button', { name: 'Connect Facebook' });
  expect(screen.getByLabelText(en.password)).toBeTruthy();
  expect(screen.getByRole('link', { name: en.forgotPassword })).toBeTruthy();
  const google = screen.getByRole('link', { name: 'Confirm with Google' });
  expect(google.getAttribute('href')).toBe(
    '/api/v1/oauth/google/authorization?intent=confirm-link',
  );
  expect(screen.getByRole('link', { name: 'Confirm with Telegram' }).getAttribute('href')).toBe(
    '/api/v1/oauth/telegram/authorization?intent=confirm-link',
  );
  expect(screen.queryByRole('link', { name: 'Confirm with Facebook' })).toBeNull();

  await userEvent.click(screen.getByRole('button', { name: en.chooseAnotherMethod }));
  await screen.findByRole('heading', { name: en.loginTitle });
  expect(onCancel).toHaveBeenCalledOnce();
});

test('link: signing in with the password confirms the connection', async () => {
  signedOut();
  waitForLink('google');
  const onSignIn = vi.fn();
  server.use(
    http.post(`${API}/sessions`, async ({ request }) => {
      onSignIn(await request.json());
      return HttpResponse.json(ME, { status: 201 });
    }),
  );
  openApp('/link');

  await userEvent.type(await screen.findByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: 'Connect Google' }));

  expect((await screen.findByRole('status')).textContent).toBe(en.notices.googleConnected);
  expect(getPath()).toBe('/account');
  expect(onSignIn).toHaveBeenCalledWith({
    email: 'aziza@misol.uz',
    password: PASSWORD,
    completesPendingLink: true,
  });
});

test('link: if the time ran out over the open form, the account page says so', async () => {
  signedOut();
  waitForLink('facebook');
  server.use(http.post(`${API}/sessions`, () => HttpResponse.json(ME, { status: 201 })));
  openApp('/link');

  await userEvent.type(await screen.findByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: 'Connect Facebook' }));

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.LINK_EXPIRED);
  expect(getPath()).toBe('/account');
  expect(screen.queryByRole('status')).toBeNull();
});

test('link: a wrong provider account is reported and the choice stays', async () => {
  signedOut();
  waitForLink('facebook');
  openApp('/link?error=IDENTITY_NOT_LINKED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.IDENTITY_NOT_LINKED);
  expect(screen.getByRole('link', { name: 'Confirm with Google' })).toBeTruthy();
  expect(getPath()).toBe('/link');
});

test('an ordinary sign-in does not complete a waiting link', async () => {
  signedOut();
  const onSignIn = vi.fn();
  server.use(
    http.post(`${API}/sessions`, async ({ request }) => {
      onSignIn(await request.json());
      return HttpResponse.json(ME, { status: 201 });
    }),
  );
  openApp('/login?error=LINK_EXPIRED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.LINK_EXPIRED);
  await signInWithPassword();

  await screen.findByRole('heading', { name: ME.fullName });
  expect(onSignIn).toHaveBeenCalledWith({ email: 'aziza@misol.uz', password: PASSWORD });
});

test('link: an expired one leads back to sign-in', async () => {
  signedOut();
  server.use(http.get(`${API}/identity-links/current`, () => answerError(404, 'NOT_FOUND')));
  openApp('/link');

  await screen.findByRole('heading', { name: en.linkExpiredTitle });
});

test('an error of the provider is shown once and leaves the address', async () => {
  signedOut();
  openApp('/login?error=OAUTH_DENIED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.OAUTH_DENIED);
  expect(getPath()).toBe('/login');
});

test.each(['/login', '/register'])('%s offers every provider, in one order', async (route) => {
  signedOut();
  openApp(route);

  await screen.findByRole('link', { name: 'Continue with Telegram' });
  const labels = screen
    .getAllByRole('link', { name: /^Continue with/ })
    .map((link) => link.textContent);
  expect(labels).toEqual([
    'Continue with Google',
    'Continue with Facebook',
    'Continue with Telegram',
  ]);
});

test('without a phone number the sign-in page asks to allow it', async () => {
  signedOut();
  openApp('/login?error=PHONE_REQUIRED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.PHONE_REQUIRED);
  expect(screen.getByRole('link', { name: 'Continue with Telegram' })).toBeTruthy();
});

test('an unknown error code in the address is ignored', async () => {
  signedOut();
  openApp('/login?error=toString');

  await screen.findByRole('heading', { name: en.loginTitle });
  expect(screen.queryByRole('alert')).toBeNull();
});

test('a signed-in person is taken from sign-in to the account', async () => {
  signedInAs(ME);
  openApp('/login');

  await screen.findByRole('heading', { name: ME.fullName });
  expect(getPath()).toBe('/account');
});

test('no connection at the start offers a retry', async () => {
  server.use(http.get(`${API}/me`, () => HttpResponse.error()));
  openApp('/login');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.NETWORK_ERROR);
  signedOut();
  await userEvent.click(screen.getByRole('button', { name: en.retry }));
  await waitFor(() => screen.getByRole('heading', { name: en.loginTitle }));
});
