import { type MouseEvent, useEffect, useState, useSyncExternalStore } from 'react';
import type { AppErrorCodeType } from '@/common/errors';
import { ru, type DictionaryType } from '@/i18n/ru';

export const ROUTES = {
  home: '/',
  login: '/login',
  register: '/register',
  verify: '/verify',
  forgotPassword: '/forgot-password',
  resetPassword: '/reset-password',
  link: '/link',
  account: '/account',
  accountPassword: '/account/password',
  accountEmail: '/account/email',
  accountDelete: '/account/delete',
  privacy: '/privacy',
  dataDeletion: '/data-deletion',
  terms: '/terms',
} as const;

export type RouteType = (typeof ROUTES)[keyof typeof ROUTES];

// A message for the next screen: "password saved" on the account page.
export type NoticeType = keyof DictionaryType['notices'];

export function toRoute(path: string | null): RouteType | null {
  return Object.values(ROUTES).find((route) => route === path) ?? null;
}

const listeners = new Set<() => void>();

function readAddress(): string {
  return window.location.pathname + window.location.search;
}

let currentAddress = readAddress();
let hasNavigated = false;

function showAddress() {
  currentAddress = readAddress();
  listeners.forEach((listener) => listener());
}

window.addEventListener('popstate', () => {
  hasNavigated = true;
  showAddress();
});

type NavigateOptionsType = {
  // For a step that must not stay in the history: a redirect, a finished form.
  isReplacing?: boolean;
  notice?: NoticeType;
  errorCode?: AppErrorCodeType | null;
};

export function navigate(
  route: RouteType,
  { isReplacing, notice, errorCode }: NavigateOptionsType = {},
) {
  const address = errorCode ? `${route}?error=${errorCode}` : route;
  window.history[isReplacing ? 'replaceState' : 'pushState']({ notice }, '', address);
  window.scrollTo(0, 0);
  hasNavigated = true;
  showAddress();
}

// After a full page load the browser places the focus itself.
export function hasMovedInsideApp(): boolean {
  return hasNavigated;
}

function subscribe(listener: () => void) {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

function parseAddress(address: string) {
  const { pathname, searchParams } = new URL(address, window.location.origin);
  const errorParameter = searchParams.get('error') ?? '';
  const errorCode = Object.hasOwn(ru.errors, errorParameter)
    ? (errorParameter as AppErrorCodeType)
    : null;

  const route = toRoute(pathname.replace(/(.)\/$/, '$1'));
  // /account?linked=google: the provider has just been connected.
  const linkedNotice = `${searchParams.get('linked')}Connected`;
  const isLinked = route === ROUTES.account && Object.hasOwn(ru.notices, linkedNotice);

  return { route, errorCode, notice: isLinked ? (linkedNotice as NoticeType) : null };
}

export function getAddress() {
  return parseAddress(currentAddress);
}

export function useAddress() {
  return parseAddress(useSyncExternalStore(subscribe, () => currentAddress));
}

export type ArrivalType = { errorCode: AppErrorCodeType | null; notice: NoticeType | null };

// What the previous page left for this screen. It is shown once: the address is cleaned at once.
// The screen replaces it when it has something newer to say.
export function useArrival() {
  const arrivalState = useState<ArrivalType>(() => ({
    errorCode: getAddress().errorCode,
    notice: (window.history.state as { notice?: NoticeType } | null)?.notice ?? getAddress().notice,
  }));

  useEffect(() => {
    window.history.replaceState(null, '', window.location.pathname);
    showAddress();
  }, []);

  return arrivalState;
}

// Ctrl-click and the like keep their browser meaning.
export function isPlainClick(event: MouseEvent): boolean {
  return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
}
