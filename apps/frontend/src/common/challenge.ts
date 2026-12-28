import type { EmailChallengeType } from '@/common/api';

// The email code being waited for. It survives a reload: on phones the browser often
// drops the page while the person is in the mail app. The password is never stored.
type ChallengeKindType = 'signup' | 'email-verification';

// The name is kept for "change the email", which opens the sign-up form again.
type SavedChallengeType = EmailChallengeType & { fullName?: string };

const RESEND_INTERVAL_MS = 60_000;

function getStorageKey(kind: ChallengeKindType): string {
  return `authbridge.${kind}`;
}

export function saveChallenge(
  kind: ChallengeKindType,
  { id, email, expiresAt, resendAt }: EmailChallengeType,
  fullName?: string,
): SavedChallengeType {
  // A wrong clock on the device must not make the wait longer than the real one.
  const latestResendAt = Date.now() + RESEND_INTERVAL_MS;
  const challenge = {
    id,
    email,
    expiresAt,
    resendAt: new Date(Math.min(Date.parse(resendAt), latestResendAt)).toISOString(),
    fullName,
  };
  sessionStorage.setItem(getStorageKey(kind), JSON.stringify(challenge));

  return challenge;
}

export function readChallenge(kind: ChallengeKindType): SavedChallengeType | null {
  const savedChallenge = sessionStorage.getItem(getStorageKey(kind));

  return savedChallenge ? (JSON.parse(savedChallenge) as SavedChallengeType) : null;
}

export function clearChallenge(kind: ChallengeKindType) {
  sessionStorage.removeItem(getStorageKey(kind));
}
