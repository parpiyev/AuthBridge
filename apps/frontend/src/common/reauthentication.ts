import type { MeType } from '@/common/api';
import { type RouteType, toRoute } from '@/common/router';

const RETURN_PATH_KEY = 'authbridge.return-path';
const REAUTHENTICATION_KEY = 'authbridge.reauthentication';
const WRONG_CLOCK_KEY = 'authbridge.wrong-clock';

// The page to open after signing in. It has to survive the visit to the provider.
export function rememberReturnPath(route: RouteType) {
  sessionStorage.setItem(RETURN_PATH_KEY, route);
}

// Only a known page of the app, so the stored value can never lead anywhere else.
export function takeReturnPath(): RouteType | null {
  const route = toRoute(sessionStorage.getItem(RETURN_PATH_KEY));
  sessionStorage.removeItem(RETURN_PATH_KEY);

  return route;
}

// While this is set, /login stays open although the person is signed in.
export function startReauthentication() {
  sessionStorage.setItem(REAUTHENTICATION_KEY, 'true');
}

export function isReauthenticating(): boolean {
  return sessionStorage.getItem(REAUTHENTICATION_KEY) !== null;
}

export function endReauthentication() {
  sessionStorage.removeItem(REAUTHENTICATION_KEY);
  sessionStorage.removeItem(RETURN_PATH_KEY);
}

// Right after a sign-in the moment lies ahead. If it does not, the clock of the device is wrong
// and must not send the person to sign in over and over.
export function checkClock({ recentSignInUntil }: MeType) {
  if (Date.parse(recentSignInUntil) > Date.now()) sessionStorage.removeItem(WRONG_CLOCK_KEY);
  else sessionStorage.setItem(WRONG_CLOCK_KEY, 'true');
}

// Only spares a useless form; the backend decides.
export function isSignInRecent({ recentSignInUntil }: MeType): boolean {
  const isClockWrong = sessionStorage.getItem(WRONG_CLOCK_KEY) !== null;

  return isClockWrong || Date.parse(recentSignInUntil) > Date.now();
}
