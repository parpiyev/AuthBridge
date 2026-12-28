import type { MeType } from '@/common/api';

const UZBEK_PHONE = /^\+998(\d{2})(\d{3})(\d{2})(\d{2})$/;

// +998901234567 → +998 90 123 45 67. Numbers of other countries stay as they came.
export function formatPhone(phone: string): string {
  return phone.replace(UZBEK_PHONE, '+998 $1 $2 $3 $4');
}

// What a person knows the account by. An account opened with Telegram has a number, not an email.
export function getContact({ email, identities }: MeType): string | null {
  const phone = identities.find((identity) => identity.phone)?.phone;

  return email ?? (phone ? formatPhone(phone) : null);
}

export function describeAccount(me: MeType): string {
  return [me.fullName, getContact(me)].filter(Boolean).join(', ');
}
