import { type ReactNode, useId } from 'react';
import type { ProviderType } from '@/common/api';

// The brand logos keep their own colours; everything else takes them from the variables.
export function GoogleLogo() {
  return (
    <svg width="20" height="20" viewBox="0 0 48 48" aria-hidden="true">
      <path
        fill="#EA4335"
        d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z"
      />
      <path
        fill="#4285F4"
        d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z"
      />
      <path
        fill="#FBBC05"
        d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z"
      />
      <path
        fill="#34A853"
        d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z"
      />
    </svg>
  );
}

export function FacebookLogo() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="#1877F2"
        d="M24 12a12 12 0 1 0-13.88 11.85v-8.38H7.08V12h3.04V9.36c0-3 1.8-4.67 4.54-4.67 1.31 0 2.68.24 2.68.24v2.95h-1.51c-1.49 0-1.95.92-1.95 1.87V12h3.32l-.53 3.47h-2.8v8.38A12 12 0 0 0 24 12z"
      />
      <path
        fill="#fff"
        d="m16.67 15.47.53-3.47h-3.32V9.75c0-.95.46-1.87 1.95-1.87h1.51V4.93s-1.37-.24-2.68-.24c-2.74 0-4.54 1.67-4.54 4.67V12H7.08v3.47h3.04v8.38a12.1 12.1 0 0 0 3.76 0v-8.38z"
      />
    </svg>
  );
}

export function TelegramLogo() {
  // Each copy on the page needs its own name for the gradient.
  const gradientId = useId();

  return (
    <svg width="20" height="20" viewBox="0 0 1000 1000" aria-hidden="true">
      <linearGradient id={gradientId} x1="50%" y1="0%" x2="50%" y2="100%">
        <stop offset="0%" stopColor="#2AABEE" />
        <stop offset="100%" stopColor="#229ED9" />
      </linearGradient>
      <circle cx="500" cy="500" r="500" fill={`url(#${gradientId})`} />
      <path
        fill="#fff"
        d="M226.3 494.7c145.8-63.5 243-105.4 291.6-125.6 138.9-57.7 167.7-67.8 186.5-68.1 4.2-.1 13.4 1 19.4 5.8 5.1 4.1 6.5 9.7 7.1 13.6.7 3.8 1.5 12.7.9 19.6-7.6 79.1-40.1 270.9-56.7 359.5-7 37.5-20.8 50-34.2 51.3-29 2.7-51.1-19.2-79.2-37.6-44-28.9-68.8-46.9-111.5-75-49.4-32.5-17.4-50.4 10.8-79.6 7.3-7.7 135.2-124 137.7-134.6.3-1.3.6-6.2-2.3-8.8-3-2.6-7.3-1.7-10.4-1-4.4 1-74.7 47.4-210.9 139.4-20 13.7-38 20.3-54.2 20-17.9-.4-52.2-10.1-77.7-18.4-31.4-10.2-56.2-15.6-54.1-32.9 1.2-9 13.6-18.2 37.2-27.6z"
      />
    </svg>
  );
}

export const PROVIDERS: ProviderType[] = ['google', 'facebook', 'telegram'];

export const PROVIDER_NAMES: Record<ProviderType, string> = {
  google: 'Google',
  facebook: 'Facebook',
  telegram: 'Telegram',
};

const PROVIDER_LOGOS: Record<ProviderType, ReactNode> = {
  google: <GoogleLogo />,
  facebook: <FacebookLogo />,
  telegram: <TelegramLogo />,
};

export function ProviderLogo({ provider }: { provider: ProviderType }) {
  return PROVIDER_LOGOS[provider];
}

export function MailIcon() {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <rect x="2" y="4" width="20" height="16" rx="3" />
      <path d="m3 7 9 6 9-6" />
    </svg>
  );
}

// Open eye: the password is visible. Crossed eye: it is hidden.
export function EyeIcon({ isOpen }: { isOpen: boolean }) {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
      <circle cx="12" cy="12" r="3" />
      {!isOpen && <path d="M4 4l16 16" />}
    </svg>
  );
}
