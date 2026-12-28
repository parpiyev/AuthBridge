import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { MeType } from '@/common/api';
import type { AppErrorCodeType } from '@/common/errors';

export const server = setupServer();

export const API = '/api/v1';

export const ME: MeType = {
  id: '4f8f5a0e-0b7e-4c57-9d5b-0a5d7a1f3c11',
  fullName: 'Aziza Karimova',
  email: 'aziza@misol.uz',
  isEmailVerified: true,
  hasPassword: true,
  recentSignInUntil: new Date(Date.now() + 600_000).toISOString(),
  identities: [
    {
      provider: 'google',
      email: 'aziza@misol.uz',
      phone: null,
      connectedAt: '2026-12-28T10:00:00Z',
    },
  ],
};

export const TELEGRAM_ME: MeType = {
  ...ME,
  email: null,
  isEmailVerified: false,
  hasPassword: false,
  identities: [
    {
      provider: 'telegram',
      email: null,
      phone: '+998901234567',
      connectedAt: '2026-12-28T10:00:00Z',
    },
  ],
};

export function answerError(
  status: number,
  code: AppErrorCodeType,
  headers: Record<string, string> = {},
) {
  return HttpResponse.json({ code, message: 'for developers' }, { status, headers });
}

export function refuseField(field: string) {
  return HttpResponse.json({ code: 'VALIDATION_FAILED', message: '', field }, { status: 400 });
}

export function signedInAs(me: MeType) {
  server.use(http.get(`${API}/me`, () => HttpResponse.json(me)));
}

export function signedOut() {
  server.use(http.get(`${API}/me`, () => answerError(401, 'UNAUTHENTICATED')));
}
