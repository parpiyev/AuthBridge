import { randomUUID } from 'node:crypto';
import type { IncomingMessage, ServerResponse } from 'node:http';
import type { components } from '@authbridge/api-contract';
import type { Plugin } from 'vite';

// A stand-in for the backend, only for looking at the screens: `pnpm dev:mock`.
// It lives in the dev server, so nothing of it can get into the build.
//
// Code: 123456. Password reset link: /reset-password#token=mock (printed in the terminal).
// Accounts: ism@misol.uz / misol-parol (password), and whatever is created on the way.
// GET /api/v1/mock/old-session makes the sign-in "not recent".
// GET /api/v1/mock/expired-link lets the time to confirm a link run out.
// Fields that the backend refuses: a name or an email with "refused" in it.

type SchemasType = components['schemas'];
type MeType = SchemasType['Me'];
type ProviderType = SchemasType['Provider'];
type AccountType = Omit<MeType, 'recentSignInUntil'> & { password: string | null };
type SessionType = { accountId: string; recentSignInUntil: string };

const CODE = '123456';
const COMMON_PASSWORDS = ['password', '12345678', 'qwertyuiop'];
const MAX_WRONG_PASSWORDS = 5;
const RECENT_SIGN_IN_MS = 600_000;
const RESEND_INTERVAL_MS = 60_000;
const MAX_RESENT_CODES = 5;
const UZBEK_PHONE = '+998901234567';
const FOREIGN_PHONE = '+4915112345678';

const accounts = new Map<string, AccountType>();
const sessions = new Map<string, SessionType>();
type ChallengeType = {
  email: string;
  fullName: string;
  password: string;
  resendAt: number;
  resentCodes: number;
};
const challenges = new Map<string, ChallengeType>();
let pendingLink: { accountId: string; provider: ProviderType } | null = null;
let wrongPasswords = 0;

function addAccount(account: Omit<AccountType, 'id'>): AccountType {
  const savedAccount = { id: randomUUID(), ...account };
  accounts.set(savedAccount.id, savedAccount);

  return savedAccount;
}

addAccount({
  fullName: 'Aziza Karimova',
  email: 'ism@misol.uz',
  isEmailVerified: true,
  hasPassword: true,
  password: 'misol-parol',
  identities: [],
});

function getRecentSignInUntil() {
  return new Date(Date.now() + RECENT_SIGN_IN_MS).toISOString();
}

function toMe(
  { password: _password, ...me }: AccountType,
  recentSignInUntil = getRecentSignInUntil(),
): MeType {
  return { ...me, recentSignInUntil };
}

function toIdentity(
  provider: ProviderType,
  email: string | null,
  phone = UZBEK_PHONE,
): SchemasType['Identity'] {
  const isTelegram = provider === 'telegram';

  return {
    provider,
    email: isTelegram ? null : email,
    phone: isTelegram ? phone : null,
    connectedAt: new Date().toISOString(),
  };
}

function findByEmail(email: string) {
  return [...accounts.values()].find(
    (account) => account.isEmailVerified && account.email === email,
  );
}

async function readBody(request: IncomingMessage): Promise<Record<string, string>> {
  let text = '';
  for await (const chunk of request) text += chunk;

  return text ? JSON.parse(text) : {};
}

function sendJson(response: ServerResponse, status: number, body?: unknown) {
  response.statusCode = status;
  if (body !== undefined) response.setHeader('content-type', 'application/json');
  response.end(body === undefined ? undefined : JSON.stringify(body));
}

function sendError(
  response: ServerResponse,
  status: number,
  code: SchemasType['ErrorCode'],
  field?: SchemasType['Error']['field'],
) {
  sendJson(response, status, { code, message: 'mock', field });
}

function sendTooManyAttempts(response: ServerResponse, seconds: number) {
  response.setHeader('retry-after', String(Math.ceil(seconds)));
  sendError(response, 429, 'TOO_MANY_ATTEMPTS');
}

function redirect(response: ServerResponse, location: string) {
  response.statusCode = 303;
  response.setHeader('location', location);
  response.end();
}

// Gives back the provider whose pending link this sign-in has completed. An ordinary sign-in
// only forgets the link.
function signIn(
  response: ServerResponse,
  account: AccountType,
  completesPendingLink = false,
): ProviderType | null {
  const isCompleting = completesPendingLink && pendingLink?.accountId === account.id;
  const linkedProvider = (isCompleting && pendingLink?.provider) || null;
  if (linkedProvider) account.identities.push(toIdentity(linkedProvider, account.email));
  pendingLink = null;

  const token = randomUUID();
  sessions.set(token, { accountId: account.id, recentSignInUntil: getRecentSignInUntil() });
  response.setHeader('set-cookie', `mock_session=${token}; Path=/; HttpOnly; SameSite=Lax`);

  return linkedProvider;
}

function createChallenge(email: string, fullName = '', password = '') {
  const id = randomUUID();
  const resendAt = Date.now() + RESEND_INTERVAL_MS;
  challenges.set(id, { email, fullName, password, resendAt, resentCodes: 0 });

  return toChallenge(id, email);
}

function toChallenge(id: string, email: string): SchemasType['EmailChallenge'] {
  return {
    id,
    email,
    expiresAt: new Date(Date.now() + 600_000).toISOString(),
    resendAt: new Date(Date.now() + RESEND_INTERVAL_MS).toISOString(),
  };
}

function resendCode(response: ServerResponse, id: string, challenge: ChallengeType) {
  const waitMs = challenge.resendAt - Date.now();
  if (waitMs > 0) return sendTooManyAttempts(response, waitMs / 1000);
  if (challenge.resentCodes >= MAX_RESENT_CODES) return sendError(response, 409, 'TOO_MANY_CODES');

  challenge.resentCodes += 1;
  challenge.resendAt = Date.now() + RESEND_INTERVAL_MS;
  sendJson(response, 201, toChallenge(id, challenge.email));
}

// Telegram gives a number instead of an email.
const TELEGRAM_OUTCOMES = {
  new: 'New person, Uzbek number',
  'foreign-phone': 'New person, foreign number',
  'no-phone': 'The person does not share the number',
};

// The provider's page, with every way it can end.
function sendProviderPage(response: ServerResponse, provider: ProviderType, intent: string) {
  const emailOutcomes = {
    new: 'New person, provider gives a confirmed email',
    unconfirmed: 'New person, unconfirmed email',
    'no-email': 'New person, no email',
    match: 'Email belongs to ism@misol.uz',
  };
  const outcomes = {
    ...(provider === 'telegram' ? TELEGRAM_OUTCOMES : emailOutcomes),
    linked: 'Already connected to ism@misol.uz',
    denied: 'The person refuses',
    failed: 'The provider fails',
    unavailable: 'The provider is not configured',
  };
  const links = Object.entries(outcomes).map(
    ([outcome, text]) =>
      `<li><a href="/api/v1/oauth/${provider}/callback?intent=${intent}&outcome=${outcome}">${text}</a></li>`,
  );
  response.setHeader('content-type', 'text/html; charset=utf-8');
  response.end(
    `<title>Mock ${provider}</title><h1>Mock ${provider}</h1><ul>${links.join('')}</ul>`,
  );
}

// The page that a sign-in with this intent was started from.
const PAGES_OF_INTENT: Record<string, string> = {
  link: '/account',
  'confirm-link': '/link',
};

function finishOauth(
  response: ServerResponse,
  provider: ProviderType,
  outcome: string,
  intent: string,
  account: AccountType | null,
) {
  const failure = {
    denied: 'OAUTH_DENIED',
    failed: 'OAUTH_FAILED',
    unavailable: 'PROVIDER_UNAVAILABLE',
  }[outcome];
  if (failure) return redirect(response, `${PAGES_OF_INTENT[intent] ?? '/login'}?error=${failure}`);
  if (outcome === 'no-phone' && (intent === 'link' || intent === 'signin')) {
    return redirect(response, `${PAGES_OF_INTENT[intent] ?? '/login'}?error=PHONE_REQUIRED`);
  }

  const phone = outcome === 'foreign-phone' ? FOREIGN_PHONE : UZBEK_PHONE;
  if (intent === 'link' && account) {
    if (outcome === 'linked') return redirect(response, '/account?error=IDENTITY_IN_USE');
    account.identities.push(toIdentity(provider, 'aziza@misol.uz', phone));
    return redirect(response, `/account?linked=${provider}`);
  }

  if (intent === 'reauthenticate' && account) {
    const isConnected = account.identities.some((identity) => identity.provider === provider);
    if (outcome !== 'linked' || !isConnected) {
      return redirect(response, '/login?error=IDENTITY_NOT_LINKED');
    }
    signIn(response, account);
    return redirect(response, '/account');
  }

  const target = findByEmail('ism@misol.uz');
  if (intent === 'confirm-link') {
    const isConnected = target?.identities.some((identity) => identity.provider === provider);
    if (!target || outcome !== 'linked' || !isConnected) {
      return redirect(response, '/link?error=IDENTITY_NOT_LINKED');
    }
    const linkedProvider = signIn(response, target, true);
    return redirect(
      response,
      linkedProvider ? `/account?linked=${linkedProvider}` : '/account?error=LINK_EXPIRED',
    );
  }

  if (outcome === 'match' && target) {
    pendingLink = { accountId: target.id, provider };
    return redirect(response, '/link');
  }

  const hasEmail = outcome !== 'no-email' && provider !== 'telegram';
  const email = !hasEmail ? null : `${provider}-${accounts.size}@misol.uz`;
  const newAccount = () =>
    addAccount({
      fullName: 'Muhammadqodir Abdurahmonov',
      email,
      isEmailVerified: hasEmail && outcome === 'new',
      hasPassword: false,
      password: null,
      identities: [toIdentity(provider, email, phone)],
    });
  signIn(response, outcome === 'linked' && target ? target : newAccount());
  redirect(response, '/account');
}

async function handle(request: IncomingMessage, response: ServerResponse) {
  const url = new URL(request.url ?? '/', 'http://localhost');
  const [resource, id, action] = url.pathname.split('/').filter(Boolean);
  const endpoint = `${request.method} /${[resource, id, action].filter(Boolean).join('/')}`;
  const body = request.method === 'GET' ? {} : await readBody(request);
  const token = /mock_session=([^;]+)/.exec(request.headers.cookie ?? '')?.[1] ?? '';
  const session = sessions.get(token);
  const account = session ? (accounts.get(session.accountId) ?? null) : null;
  const isRecent = session !== undefined && Date.parse(session.recentSignInUntil) > Date.now();
  const refusedField = (['fullName', 'email'] as const).find((name) =>
    body[name]?.includes('refused'),
  );
  const isCommonPassword = COMMON_PASSWORDS.includes(body.password);

  if (resource === 'oauth') {
    const provider = id as ProviderType;
    const intent = url.searchParams.get('intent') ?? 'signin';

    if (action === 'callback') {
      const outcome = url.searchParams.get('outcome') ?? 'new';
      return finishOauth(response, provider, outcome, intent, account);
    }
    if (intent === 'link' || intent === 'reauthenticate') {
      if (!account) return redirect(response, '/login?error=UNAUTHENTICATED');
      if (url.searchParams.get('account') !== account.id) {
        return redirect(response, '/account?error=ACCOUNT_CHANGED');
      }
    }
    if (intent === 'link' && !isRecent) {
      return redirect(response, '/login?error=REAUTHENTICATION_REQUIRED');
    }
    if (intent === 'confirm-link' && !pendingLink) {
      return redirect(response, '/login?error=LINK_EXPIRED');
    }
    if (intent === 'signin') pendingLink = null;
    return sendProviderPage(response, provider, intent);
  }

  if (resource === 'signups') {
    if (!id) {
      if (isCommonPassword) return sendError(response, 400, 'PASSWORD_TOO_COMMON');
      if (refusedField) return sendError(response, 400, 'VALIDATION_FAILED', refusedField);
      const [waitMs] = [...challenges.values()]
        .filter(({ email }) => email === body.email)
        .map(({ resendAt }) => resendAt - Date.now())
        .filter((wait) => wait > 0);
      if (waitMs) return sendTooManyAttempts(response, waitMs / 1000);
      return sendJson(response, 201, createChallenge(body.email, body.fullName, body.password));
    }
    const signup = challenges.get(id);
    if (!signup) return sendError(response, 404, 'NOT_FOUND');
    if (action === 'codes') return resendCode(response, id, signup);
    if (body.code !== CODE) return sendError(response, 400, 'INVALID_CODE');
    if (findByEmail(signup.email)) return sendError(response, 409, 'EMAIL_TAKEN');
    const newAccount = addAccount({
      fullName: signup.fullName,
      email: signup.email,
      password: signup.password,
      isEmailVerified: true,
      hasPassword: true,
      identities: [],
    });
    signIn(response, newAccount);
    return sendJson(response, 201, toMe(newAccount));
  }

  if (endpoint === 'POST /sessions') {
    if (wrongPasswords >= MAX_WRONG_PASSWORDS) {
      wrongPasswords = 0;
      return sendTooManyAttempts(response, 900);
    }
    const owner = findByEmail(body.email);
    if (!owner || owner.password !== body.password) {
      wrongPasswords += 1;
      return sendError(response, 401, 'INVALID_CREDENTIALS');
    }
    wrongPasswords = 0;
    signIn(response, owner, Boolean(body.completesPendingLink));
    return sendJson(response, 201, toMe(owner));
  }

  if (endpoint === 'DELETE /sessions/current') {
    sessions.delete(token);
    return sendJson(response, 204);
  }

  if (endpoint === 'POST /password-resets') {
    console.log('Mock reset link: http://localhost:5173/reset-password#token=mock');
    return sendJson(response, 202);
  }

  if (endpoint === 'PUT /password-resets/current') {
    const owner = findByEmail('ism@misol.uz');
    if (body.token !== 'mock' || !owner) return sendError(response, 400, 'INVALID_RESET_TOKEN');
    if (isCommonPassword) return sendError(response, 400, 'PASSWORD_TOO_COMMON');
    owner.password = body.password;
    signIn(response, owner);
    return sendJson(response, 200, toMe(owner));
  }

  if (resource === 'identity-links') {
    if (request.method === 'DELETE') {
      pendingLink = null;
      return sendJson(response, 204);
    }
    const target = pendingLink && accounts.get(pendingLink.accountId);
    if (!pendingLink || !target) return sendError(response, 404, 'NOT_FOUND');
    return sendJson(response, 200, {
      provider: pendingLink.provider,
      email: target.email,
    });
  }

  if (endpoint === 'GET /mock/expired-link') {
    pendingLink = null;
    return redirect(response, '/account');
  }

  if (!account || !session) return sendError(response, 401, 'UNAUTHENTICATED');

  if (endpoint === 'GET /mock/old-session') {
    session.recentSignInUntil = new Date(0).toISOString();
    return redirect(response, '/account');
  }

  if (endpoint === 'GET /me') {
    return sendJson(response, 200, toMe(account, session.recentSignInUntil));
  }

  if (request.headers['x-account-id'] !== account.id) {
    return sendError(response, 409, 'ACCOUNT_CHANGED');
  }

  if (endpoint === 'PATCH /me') {
    if (refusedField) return sendError(response, 400, 'VALIDATION_FAILED', refusedField);
    account.fullName = body.fullName;
    return sendJson(response, 200, toMe(account, session.recentSignInUntil));
  }

  // Entering a code needs no recent sign-in; asking for the first one does.
  const isCodeStep = id === 'email-verifications' && action;
  if (!isRecent && !isCodeStep) return sendError(response, 403, 'REAUTHENTICATION_REQUIRED');

  if (endpoint === 'DELETE /me') {
    accounts.delete(account.id);
    sessions.delete(token);
    return sendJson(response, 204);
  }

  if (endpoint === 'PUT /me/password') {
    if (isCommonPassword) return sendError(response, 400, 'PASSWORD_TOO_COMMON');
    account.password = body.password;
    account.hasPassword = true;
    return sendJson(response, 204);
  }

  if (id === 'identities') {
    if (!account.hasPassword && account.identities.length === 1) {
      return sendError(response, 409, 'LAST_SIGN_IN_METHOD');
    }
    account.identities = account.identities.filter(({ provider }) => provider !== action);
    return sendJson(response, 204);
  }

  if (id === 'email-verifications') {
    if (!action) {
      if (refusedField) return sendError(response, 400, 'VALIDATION_FAILED', refusedField);
      return sendJson(response, 201, createChallenge(body.email));
    }
    const verification = challenges.get(action);
    if (!verification) return sendError(response, 404, 'NOT_FOUND');
    if (url.pathname.endsWith('/codes')) return resendCode(response, action, verification);
    if (body.code !== CODE) return sendError(response, 400, 'INVALID_CODE');
    account.email = verification.email;
    account.isEmailVerified = true;
    return sendJson(response, 200, toMe(account, session.recentSignInUntil));
  }

  return sendError(response, 404, 'NOT_FOUND');
}

export function mockApi(): Plugin {
  return {
    name: 'authbridge-mock-api',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use('/api/v1', (request, response) => {
        handle(request, response).catch((error: unknown) => {
          console.error(error);
          sendError(response, 500, 'INTERNAL_ERROR');
        });
      });
    },
  };
}
