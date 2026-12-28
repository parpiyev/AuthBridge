import { useSyncExternalStore } from 'react';
import { fetchMe, type MeType } from '@/common/api';
import { clearChallenge } from '@/common/challenge';
import { type ApiError, type AppErrorCodeType, toApiError } from '@/common/errors';
import {
  checkClock,
  endReauthentication,
  isReauthenticating,
  rememberReturnPath,
  startReauthentication,
  takeReturnPath,
} from '@/common/reauthentication';
import { getAddress, navigate, type NoticeType, ROUTES, type RouteType } from '@/common/router';

type SessionType =
  | { status: 'loading' }
  | { status: 'failed'; error: ApiError }
  | { status: 'signedOut' }
  | { status: 'signedIn'; me: MeType };

// Kept outside React, like the address: both change together, without a render in between.
const listeners = new Set<() => void>();
let session: SessionType = { status: 'loading' };
// The page was opened by a provider after "sign in again".
let hasJustSignedIn = false;

export function setSession(nextSession: SessionType) {
  session = nextSession;
  listeners.forEach((listener) => listener());
}

export function saveMe(me: MeType) {
  setSession({ status: 'signedIn', me });
}

function subscribe(listener: () => void) {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function useSession(): SessionType {
  return useSyncExternalStore(subscribe, () => session);
}

export async function loadSession() {
  setSession({ status: 'loading' });

  try {
    const me = await fetchMe();
    if (hasJustSignedIn) checkClock(me);
    hasJustSignedIn = false;
    saveMe(me);
  } catch (error) {
    const apiError = toApiError(error);
    const isSignedOut = apiError.code === 'UNAUTHENTICATED';
    setSession(isSignedOut ? { status: 'signedOut' } : { status: 'failed', error: apiError });
  }
}

type SignInMessageType = { notice?: NoticeType; errorCode?: AppErrorCodeType };

export function completeSignIn(me: MeType, { notice, errorCode }: SignInMessageType = {}) {
  const returnRoute = takeReturnPath() ?? ROUTES.account;
  // Only the account page shows messages.
  const route = notice || errorCode ? ROUTES.account : returnRoute;
  endReauthentication();
  checkClock(me);
  clearChallenge('signup');
  navigate(route, { isReplacing: true, notice, errorCode });
  saveMe(me);
}

export function completeSignOut(notice?: NoticeType) {
  endReauthentication();
  clearChallenge('email-verification');
  navigate(ROUTES.login, { isReplacing: true, notice });
  setSession({ status: 'signedOut' });
}

// "Sign in again"; afterwards the person comes back to the given page.
export function requestSignIn(returnRoute: RouteType, options?: { isReplacing: boolean }) {
  rememberReturnPath(returnRoute);
  startReauthentication();
  navigate(ROUTES.login, options);
}

// The backend wants a sign-in first; afterwards the person comes back to this page.
export function leaveForSignIn(code: 'UNAUTHENTICATED' | 'REAUTHENTICATION_REQUIRED') {
  const returnRoute = getAddress().route ?? ROUTES.account;

  if (code === 'REAUTHENTICATION_REQUIRED') {
    requestSignIn(returnRoute);
    return;
  }

  // An ordinary sign-in may open another account: it must not land on the deletion of that one.
  if (returnRoute !== ROUTES.accountDelete) rememberReturnPath(returnRoute);
  navigate(ROUTES.login, { errorCode: code });
  setSession({ status: 'signedOut' });
}

// The browser is signed in to another account than the screen showed.
export function showCurrentAccount() {
  endReauthentication();
  clearChallenge('email-verification');
  void loadSession();
  navigate(ROUTES.account, { isReplacing: true, errorCode: 'ACCOUNT_CHANGED' });
}

// The backend and the providers return to fixed addresses; called once, when the page loads.
export function handleBackendRedirect() {
  const { route, errorCode, notice } = getAddress();

  if (route === ROUTES.login && errorCode === 'REAUTHENTICATION_REQUIRED') {
    startReauthentication();
    navigate(ROUTES.login, { isReplacing: true });
  }

  // Only "sign in again" ends with this answer.
  if (route === ROUTES.login && errorCode === 'IDENTITY_NOT_LINKED') startReauthentication();

  if (route === ROUTES.account && errorCode === 'ACCOUNT_CHANGED') {
    clearChallenge('email-verification');
  }

  if (route === ROUTES.account && !errorCode) {
    hasJustSignedIn = isReauthenticating();
    const returnRoute = notice ? null : takeReturnPath();
    if (returnRoute) navigate(returnRoute, { isReplacing: true });
  }
}
