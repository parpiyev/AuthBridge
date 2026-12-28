import { cleanup, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { expect, test, vi } from 'vitest';
import { en } from '@/i18n/en';
import { openApp } from '@/test-app';
import { answerError, API, ME, server, signedInAs, signedOut, TELEGRAM_ME } from '@/test-server';

const PASSWORD = 'a long enough phrase';
const LONG_AGO = new Date(0).toISOString();
const OLD_SIGN_IN = { ...ME, recentSignInUntil: LONG_AGO };

test('the only sign-in method cannot be disconnected and says why', async () => {
  signedInAs({ ...ME, hasPassword: false });
  openApp('/account');

  const button = await screen.findByRole<HTMLButtonElement>('button', {
    name: 'Disconnect Google',
  });
  expect(button.disabled).toBe(true);
  expect(document.getElementById(button.getAttribute('aria-describedby')!)?.textContent).toBe(
    en.lastMethod,
  );
});

test('a message for the sign-in page reaches a person who is already signed in', async () => {
  signedInAs(ME);
  openApp('/login?error=LINK_EXPIRED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.LINK_EXPIRED);
  expect(window.location.pathname).toBe('/account');
});

test('with a password the last provider can be disconnected', async () => {
  signedInAs(ME);
  server.use(
    http.delete(`${API}/me/identities/google`, () => new HttpResponse(null, { status: 204 })),
  );
  openApp('/account');

  await userEvent.click(await screen.findByRole('button', { name: 'Disconnect Google' }));

  const connect = await screen.findByRole('link', { name: 'Connect Google' });
  expect(connect.getAttribute('href')).toBe(
    `/api/v1/oauth/google/authorization?intent=link&account=${ME.id}`,
  );
  expect(screen.getByRole('status').textContent).toBe(en.notices.methodDisconnected);
});

test('an unconfirmed email is offered for confirmation instead of a password', async () => {
  signedInAs({ ...ME, isEmailVerified: false, hasPassword: false });
  openApp('/account/password');

  await screen.findByRole('heading', { name: en.confirmEmailTitle });
  expect(window.location.pathname).toBe('/account/email');
});

test('a signed-out person is taken from the account to sign-in', async () => {
  signedOut();
  openApp('/account/delete');

  await screen.findByRole('heading', { name: en.loginTitle });
  expect(window.location.pathname).toBe('/login');
});

test('an old sign-in asks to sign in again and comes back to the same page', async () => {
  signedInAs(ME);
  server.use(
    http.delete(`${API}/me`, () => answerError(403, 'REAUTHENTICATION_REQUIRED')),
    http.post(`${API}/sessions`, () => HttpResponse.json(ME, { status: 201 })),
  );
  openApp('/account/delete');

  await userEvent.click(await screen.findByRole('button', { name: en.deleteConfirm }));

  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  expect(window.location.pathname).toBe('/login');

  await userEvent.type(screen.getByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.signIn }));

  await screen.findByRole('heading', { name: en.deleteTitle });
  expect(window.location.pathname).toBe('/account/delete');
  expect(sessionStorage.length).toBe(0);
});

test('the same after a sign-in with a provider, which always returns to /account', async () => {
  signedInAs(ME);
  sessionStorage.setItem('authbridge.return-path', '/account/password');
  sessionStorage.setItem('authbridge.reauthentication', 'true');
  openApp('/account');

  await screen.findByRole('heading', { name: en.changePassword });
  await waitFor(() => expect(sessionStorage.length).toBe(0));
});

test('signing in again is about one account and its own methods', async () => {
  signedInAs(ME);
  openApp('/login?error=REAUTHENTICATION_REQUIRED');

  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  expect(screen.getByText('Aziza Karimova, aziza@misol.uz')).toBeTruthy();
  const email = screen.getByLabelText<HTMLInputElement>(en.email);
  expect([email.value, email.readOnly, email.autocomplete]).toEqual([
    'aziza@misol.uz',
    true,
    'username',
  ]);
  expect(screen.getByRole('link', { name: 'Continue with Google' }).getAttribute('href')).toBe(
    `/api/v1/oauth/google/authorization?intent=reauthenticate&account=${ME.id}`,
  );
  expect(screen.queryByRole('link', { name: 'Continue with Facebook' })).toBeNull();
  expect(screen.queryByRole('link', { name: en.toRegister })).toBeNull();
});

test('signing in again without a password offers only the provider', async () => {
  signedInAs({ ...ME, hasPassword: false });
  openApp('/login?error=REAUTHENTICATION_REQUIRED');

  await screen.findByRole('link', { name: 'Continue with Google' });
  expect(screen.queryByLabelText(en.password)).toBeNull();
});

test('a provider account that is not connected is reported on the same page', async () => {
  signedInAs(ME);
  openApp('/login?error=IDENTITY_NOT_LINKED');

  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  expect(screen.getByRole('alert').textContent).toBe(en.errors.IDENTITY_NOT_LINKED);
});

test('signing in with another account signs out first and forgets the page', async () => {
  signedInAs(OLD_SIGN_IN);
  server.use(http.delete(`${API}/sessions/current`, () => new HttpResponse(null, { status: 204 })));
  openApp('/account/delete');

  await userEvent.click(await screen.findByRole('button', { name: en.signInWithAnother }));

  await screen.findByRole('heading', { name: en.loginTitle });
  expect(sessionStorage.length).toBe(0);
});

const OTHER = { ...ME, id: 'b7c2ad0b-9a0f-4d0c-9d43-1f3a2a4c5d6e', fullName: 'Bobur Aliyev' };

test('an open page changes only the account it shows', async () => {
  signedInAs(ME);
  const onDelete = vi.fn();
  server.use(
    http.delete(`${API}/me`, ({ request }) => {
      onDelete(request.headers.get('x-account-id'));
      return answerError(409, 'ACCOUNT_CHANGED');
    }),
  );
  openApp('/account/delete');
  await screen.findByRole('button', { name: en.deleteConfirm });

  // Meanwhile another tab has signed in to another account.
  signedInAs(OTHER);
  await userEvent.click(screen.getByRole('button', { name: en.deleteConfirm }));

  await screen.findByRole('heading', { name: OTHER.fullName });
  expect(screen.getByRole('alert').textContent).toBe(en.errors.ACCOUNT_CHANGED);
  expect(window.location.pathname).toBe('/account');
  expect(onDelete).toHaveBeenCalledExactlyOnceWith(ME.id);
});

test('an ended session never leads to the deletion of the account opened next', async () => {
  signedInAs(ME);
  server.use(
    http.delete(`${API}/me`, () => answerError(401, 'UNAUTHENTICATED')),
    http.post(`${API}/sessions`, () => HttpResponse.json(OTHER, { status: 201 })),
  );
  openApp('/account/delete');
  await userEvent.click(await screen.findByRole('button', { name: en.deleteConfirm }));

  await screen.findByRole('heading', { name: en.loginTitle });
  await userEvent.type(screen.getByLabelText(en.email), 'bobur@misol.uz');
  await userEvent.type(screen.getByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.signIn }));

  await screen.findByRole('heading', { name: OTHER.fullName });
  expect(window.location.pathname).toBe('/account');
});

test('a redirect that wants a new sign-in keeps the sign-in page open', async () => {
  signedInAs(ME);
  openApp('/login?error=REAUTHENTICATION_REQUIRED');

  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  await userEvent.click(screen.getByRole('link', { name: en.backToAccount }));

  await screen.findByRole('heading', { name: ME.fullName });
  expect(sessionStorage.length).toBe(0);
});

test('after deletion the sign-in page confirms it', async () => {
  signedInAs(ME);
  server.use(http.delete(`${API}/me`, () => new HttpResponse(null, { status: 204 })));
  openApp('/account/delete');

  await userEvent.click(await screen.findByRole('button', { name: en.deleteConfirm }));

  expect((await screen.findByRole('status')).textContent).toBe(en.notices.accountDeleted);
  expect(window.location.pathname).toBe('/login');
});

test('the name is changed in place', async () => {
  signedInAs(ME);
  server.use(
    http.patch(`${API}/me`, async ({ request }) => {
      const { fullName } = (await request.json()) as { fullName: string };
      return HttpResponse.json({ ...ME, fullName });
    }),
  );
  openApp('/account');

  await userEvent.click(await screen.findByRole('button', { name: en.editName }));
  const input = screen.getByLabelText(en.fullName);
  await userEvent.clear(input);
  await userEvent.type(input, 'Aziza Yusupova{Enter}');

  await screen.findByRole('heading', { name: 'Aziza Yusupova' });
  await waitFor(() =>
    expect(document.activeElement).toBe(screen.getByRole('button', { name: en.editName })),
  );
});

async function signInAgain() {
  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  await userEvent.type(screen.getByLabelText(en.password), PASSWORD);
  await userEvent.click(screen.getByRole('button', { name: en.signIn }));
}

test.each([
  ['/account/password', en.changePassword, OLD_SIGN_IN],
  ['/account/delete', en.deleteTitle, OLD_SIGN_IN],
  ['/account/email', en.confirmEmailTitle, { ...OLD_SIGN_IN, isEmailVerified: false }],
])('%s asks to sign in again before anything is filled in', async (route, title, me) => {
  signedInAs(me);
  server.use(
    http.post(`${API}/sessions`, () =>
      HttpResponse.json({ ...me, recentSignInUntil: ME.recentSignInUntil }, { status: 201 }),
    ),
  );
  openApp(route);

  await signInAgain();

  await screen.findByRole('heading', { name: title });
  expect(window.location.pathname).toBe(route);
  expect(sessionStorage.length).toBe(0);
});

test('a wrong device clock does not ask twice after a password sign-in', async () => {
  signedInAs(OLD_SIGN_IN);
  server.use(http.post(`${API}/sessions`, () => HttpResponse.json(OLD_SIGN_IN, { status: 201 })));
  openApp('/account/delete');

  await signInAgain();

  await screen.findByRole('heading', { name: en.deleteTitle });
});

test('a wrong device clock does not ask twice after a provider sign-in', async () => {
  signedInAs(OLD_SIGN_IN);
  openApp('/account/delete');
  await screen.findByRole('heading', { name: en.reauthenticationTitle });

  cleanup();
  openApp('/account');

  await screen.findByRole('heading', { name: en.deleteTitle });
});

test('with an old sign-in connect and disconnect ask to sign in first', async () => {
  signedInAs(OLD_SIGN_IN);
  openApp('/account');

  await userEvent.click(await screen.findByRole('button', { name: 'Disconnect Google' }));
  await screen.findByRole('heading', { name: en.reauthenticationTitle });

  await userEvent.click(screen.getByRole('link', { name: en.backToAccount }));
  await userEvent.click(await screen.findByRole('link', { name: 'Connect Facebook' }));
  await screen.findByRole('heading', { name: en.reauthenticationTitle });
  expect(window.location.pathname).toBe('/login');
});

test('an account from Telegram is known by its phone number', async () => {
  signedInAs(TELEGRAM_ME);
  openApp('/account');

  await screen.findByRole('heading', { name: TELEGRAM_ME.fullName });
  // Under the name and in the row of Telegram.
  expect(screen.getAllByText('+998 90 123 45 67')).toHaveLength(2);
  // The password still needs an email.
  expect(screen.getByRole('link', { name: en.addEmail })).toBeTruthy();
  expect(screen.queryByRole('link', { name: en.setPassword })).toBeNull();

  await userEvent.click(screen.getByRole('link', { name: en.deleteAccount }));
  await screen.findByRole('heading', { name: en.deleteTitle });
  expect(screen.getByText('Aziza Karimova, +998 90 123 45 67')).toBeTruthy();
});

test('signing in again with Telegram names the account by its phone number', async () => {
  signedInAs({ ...TELEGRAM_ME, recentSignInUntil: LONG_AGO });
  openApp('/account/delete');

  const telegram = await screen.findByRole('link', { name: 'Continue with Telegram' });
  expect(telegram.getAttribute('href')).toBe(
    `/api/v1/oauth/telegram/authorization?intent=reauthenticate&account=${ME.id}`,
  );
  expect(screen.getByText('Aziza Karimova, +998 90 123 45 67')).toBeTruthy();
  expect(screen.queryByRole('link', { name: 'Continue with Google' })).toBeNull();
});

test('without a phone number Telegram is not connected and the page says why', async () => {
  signedInAs(ME);
  openApp('/account?error=PHONE_REQUIRED');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.PHONE_REQUIRED);
  expect(screen.getByRole('link', { name: 'Connect Telegram' })).toBeTruthy();
});

test.each([
  ['google', en.notices.googleConnected],
  ['facebook', en.notices.facebookConnected],
  ['telegram', en.notices.telegramConnected],
])('a connected provider (%s) is confirmed once and leaves the address', async (provider, text) => {
  signedInAs(ME);
  openApp(`/account?linked=${provider}`);

  const notice = await screen.findByText(text);
  expect(notice.getAttribute('role')).toBe('status');
  expect(window.location.search).toBe('');
});

test('an unknown provider in the address is ignored', async () => {
  signedInAs(ME);
  openApp('/account?linked=evil');

  await screen.findByRole('heading', { name: ME.fullName });
  expect(screen.queryByRole('status')).toBeNull();
});

test('a provider that does not work is reported on the account page', async () => {
  signedInAs(ME);
  openApp('/account?error=PROVIDER_UNAVAILABLE');

  expect((await screen.findByRole('alert')).textContent).toBe(en.errors.PROVIDER_UNAVAILABLE);
});
