import type { components } from '@authbridge/api-contract';
import { ApiError } from '@/common/errors';
import { getLanguage } from '@/i18n/i18n';

type SchemasType = components['schemas'];

export type MeType = SchemasType['Me'];
export type ProviderType = SchemasType['Provider'];
export type EmailChallengeType = SchemasType['EmailChallenge'];
export type PendingLinkType = SchemasType['PendingLink'];

const API_PATH = '/api/v1';
const TIMEOUT_MS = 20_000;

type RequestOptionsType = {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  body?: unknown;
  // The account that the screen shows: the backend refuses to change another one.
  accountId?: string;
};

async function readError(response: Response): Promise<ApiError> {
  // A proxy or gateway failure answers without our JSON body.
  const isJson = response.headers.get('content-type')?.includes('application/json');
  if (!isJson) return new ApiError('INTERNAL_ERROR');

  const { code, field } = (await response.json()) as SchemasType['Error'];
  const retryAfterSeconds = Number(response.headers.get('retry-after')) || null;

  return new ApiError(code, retryAfterSeconds, field);
}

async function send(
  path: string,
  { method = 'GET', body, accountId }: RequestOptionsType,
): Promise<unknown> {
  const headers = new Headers({ 'accept-language': getLanguage() });
  if (body !== undefined) headers.set('content-type', 'application/json');
  if (accountId) headers.set('x-account-id', accountId);

  const response = await fetch(API_PATH + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: 'same-origin',
    signal: AbortSignal.timeout(TIMEOUT_MS),
  });

  if (!response.ok) throw await readError(response);

  const hasBody = response.status !== 202 && response.status !== 204;
  return hasBody ? response.json() : undefined;
}

async function request<TResponse>(path: string, options: RequestOptionsType = {}) {
  try {
    return (await send(path, options)) as TResponse;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    if (error instanceof Error && error.name === 'TimeoutError') {
      throw new ApiError('TIMEOUT');
    }

    // No answer, or the connection broke in the middle of it.
    throw new ApiError('NETWORK_ERROR');
  }
}

export function createSignup(signup: SchemasType['SignupCreate']) {
  return request<EmailChallengeType>('/signups', { method: 'POST', body: signup });
}

export function resendSignupCode(signupId: string) {
  return request<EmailChallengeType>(`/signups/${signupId}/codes`, { method: 'POST' });
}

export function verifySignup(signupId: string, code: string) {
  return request<MeType>(`/signups/${signupId}/verification`, { method: 'POST', body: { code } });
}

// The generator makes a field with a default value required, although it may be left out.
type CredentialsType = Omit<SchemasType['SessionCreate'], 'completesPendingLink'> &
  Partial<SchemasType['SessionCreate']>;

export async function createSession(credentials: CredentialsType) {
  try {
    return await request<MeType>('/sessions', { method: 'POST', body: credentials });
  } catch (error) {
    // A password that breaks the rules belongs to no account, so it is simply a wrong one.
    if (error instanceof ApiError && error.field === 'password') {
      throw new ApiError('INVALID_CREDENTIALS');
    }
    throw error;
  }
}

export function deleteCurrentSession() {
  return request<void>('/sessions/current', { method: 'DELETE' });
}

export function createPasswordReset(email: string) {
  return request<void>('/password-resets', { method: 'POST', body: { email } });
}

export function completePasswordReset(reset: SchemasType['PasswordResetComplete']) {
  return request<MeType>('/password-resets/current', { method: 'PUT', body: reset });
}

export function fetchPendingLink() {
  return request<PendingLinkType>('/identity-links/current');
}

export function cancelPendingLink() {
  return request<void>('/identity-links/current', { method: 'DELETE' });
}

export function fetchMe() {
  return request<MeType>('/me');
}

export function updateFullName(accountId: string, fullName: string) {
  return request<MeType>('/me', { method: 'PATCH', body: { fullName }, accountId });
}

export function deleteMe(accountId: string) {
  return request<void>('/me', { method: 'DELETE', accountId });
}

export function setPassword(accountId: string, password: string) {
  return request<void>('/me/password', { method: 'PUT', body: { password }, accountId });
}

export function deleteIdentity(accountId: string, provider: ProviderType) {
  return request<void>(`/me/identities/${provider}`, { method: 'DELETE', accountId });
}

export function createEmailVerification(accountId: string, email: string) {
  return request<EmailChallengeType>('/me/email-verifications', {
    method: 'POST',
    body: { email },
    accountId,
  });
}

export function resendEmailVerificationCode(accountId: string, verificationId: string) {
  return request<EmailChallengeType>(`/me/email-verifications/${verificationId}/codes`, {
    method: 'POST',
    accountId,
  });
}

export function confirmEmailVerification(accountId: string, verificationId: string, code: string) {
  return request<MeType>(`/me/email-verifications/${verificationId}/confirmation`, {
    method: 'POST',
    body: { code },
    accountId,
  });
}

// Without an intent it is an ordinary sign-in.
export type OauthIntentType =
  { intent: 'confirm-link' } | { intent: 'link' | 'reauthenticate'; account: string };

// Opened as a page, not with fetch: the backend redirects to the provider.
export function getAuthorizationUrl(provider: ProviderType, intent?: OauthIntentType): string {
  const url = `${API_PATH}/oauth/${provider}/authorization`;

  return intent ? `${url}?${new URLSearchParams(intent).toString()}` : url;
}
