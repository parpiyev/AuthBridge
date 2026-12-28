import { http, HttpResponse } from 'msw';
import { afterEach, expect, test, vi } from 'vitest';
import { createSession, createSignup, deleteMe, fetchMe, getAuthorizationUrl } from '@/common/api';
import { ApiError, getErrorText } from '@/common/errors';
import { changeLanguage } from '@/i18n/i18n';
import { en } from '@/i18n/en';
import { ru } from '@/i18n/ru';
import { uz } from '@/i18n/uz';
import { answerError, API, ME, refuseField, server } from '@/test-server';

const CREDENTIALS = { email: 'ism@misol.uz', password: 'misol-parol' };

test('sends JSON, the language of the interface and the cookie of the same origin only', async () => {
  let request: Request | undefined;
  server.use(
    http.post(`${API}/sessions`, (info) => {
      request = info.request.clone();
      return HttpResponse.json(ME, { status: 201 });
    }),
  );
  changeLanguage('ru');

  expect(await createSession(CREDENTIALS)).toEqual(ME);
  expect(await request?.json()).toEqual(CREDENTIALS);
  expect(request?.headers.get('accept-language')).toBe('ru');
  expect(request?.credentials).toBe('same-origin');

  changeLanguage('en');
});

afterEach(() => {
  vi.restoreAllMocks();
});

test('names the account it is about to change', async () => {
  const onRequest = vi.fn();
  server.use(
    http.delete(`${API}/me`, ({ request }) => {
      onRequest(request.headers.get('x-account-id'));
      return new HttpResponse(null, { status: 204 });
    }),
  );

  await deleteMe(ME.id);
  expect(onRequest).toHaveBeenCalledExactlyOnceWith(ME.id);
});

test('a request without an answer ends', async () => {
  const shortSignal = AbortSignal.timeout(10);
  const limit = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(shortSignal);
  server.use(http.get(`${API}/me`, () => new Promise<never>(() => {})));

  await expect(fetchMe()).rejects.toMatchObject({ code: 'TIMEOUT' });
  expect(limit).toHaveBeenCalledWith(20_000);
});

test('a refused field is named, but at sign-in a refused password is just a wrong one', async () => {
  server.use(http.post(`${API}/signups`, () => refuseField('email')));
  await expect(createSignup({ fullName: 'Aziza', ...CREDENTIALS })).rejects.toMatchObject({
    code: 'VALIDATION_FAILED',
    field: 'email',
  });

  server.use(http.post(`${API}/sessions`, () => refuseField('password')));
  await expect(createSession(CREDENTIALS)).rejects.toMatchObject({ code: 'INVALID_CREDENTIALS' });

  server.use(http.post(`${API}/sessions`, () => refuseField('email')));
  await expect(createSession(CREDENTIALS)).rejects.toMatchObject({ field: 'email' });
});

test('turns an answer with an error into its code and waiting time', async () => {
  server.use(
    http.post(`${API}/sessions`, () =>
      answerError(429, 'TOO_MANY_ATTEMPTS', { 'retry-after': '900' }),
    ),
  );

  await expect(createSession(CREDENTIALS)).rejects.toMatchObject({
    code: 'TOO_MANY_ATTEMPTS',
    retryAfterSeconds: 900,
  });
});

test('no answer is a network error, a gateway page is an internal one', async () => {
  server.use(http.get(`${API}/me`, () => HttpResponse.error()));
  await expect(fetchMe()).rejects.toMatchObject({ code: 'NETWORK_ERROR' });

  server.use(
    http.get(`${API}/me`, () => new HttpResponse('<h1>Bad gateway</h1>', { status: 502 })),
  );
  await expect(fetchMe()).rejects.toMatchObject({ code: 'INTERNAL_ERROR' });
});

test('says how long to wait, rounded up to minutes or hours', () => {
  const error = new ApiError('TOO_MANY_ATTEMPTS', 841);

  expect(getErrorText(uz, error)).toBe(
    'Urinishlar juda koʻp. 15 daqiqadan keyin qayta urinib koʻring.',
  );
  expect(getErrorText(ru, error)).toContain('через 15 минут.');
  expect(getErrorText(ru, new ApiError('TOO_MANY_ATTEMPTS', 41))).toContain('через 41 секунду.');
  expect(getErrorText(en, new ApiError('TOO_MANY_ATTEMPTS', 60))).toContain('in 1 minute.');
  expect(getErrorText(en, new ApiError('TOO_MANY_ATTEMPTS', 3600))).toContain('in 60 minutes.');
  expect(getErrorText(en, new ApiError('TOO_MANY_ATTEMPTS', 3601))).toContain('in 2 hours.');
  expect(getErrorText(ru, new ApiError('TOO_MANY_ATTEMPTS', 86_400))).toContain('через 24 часа.');
  expect(getErrorText(uz, new ApiError('TOO_MANY_ATTEMPTS', 86_400))).toContain('24 soatdan');
  expect(getErrorText(en, new ApiError('TOO_MANY_ATTEMPTS'))).toBe(en.errors.TOO_MANY_ATTEMPTS);
});

test('builds the address of the provider sign-in', () => {
  expect(getAuthorizationUrl('google')).toBe('/api/v1/oauth/google/authorization');
  expect(getAuthorizationUrl('facebook', { intent: 'link', account: ME.id })).toBe(
    `/api/v1/oauth/facebook/authorization?intent=link&account=${ME.id}`,
  );
  expect(getAuthorizationUrl('google', { intent: 'confirm-link' })).toBe(
    '/api/v1/oauth/google/authorization?intent=confirm-link',
  );
});
