import type { DictionaryType } from '@/i18n/ru';

const EMAIL_MAX_LENGTH = 254;
const FULL_NAME_MAX_LENGTH = 100;
const PASSWORD_MIN_LENGTH = 8;
const PASSWORD_MAX_LENGTH = 128;

export type FieldErrorCodeType =
  | keyof DictionaryType['fieldErrors']
  // Answers of the backend that belong to one field.
  | 'PASSWORD_TOO_COMMON'
  | 'INVALID_CODE';

export type FormValuesType = Record<string, string>;
export type ValidatorType = (value: string, values: FormValuesType) => FieldErrorCodeType | null;

// Characters, not UTF-16 units, as the backend counts them.
function countCharacters(text: string): number {
  return [...text].length;
}

// Something a person can see: not only spaces, controls, zero-width signs and blank fillers.
const VISIBLE_CHARACTER = /[^\p{C}\p{M}\p{Z}\p{Default_Ignorable_Code_Point}\u2800]/u;

export const validateFullName: ValidatorType = (value) => {
  if (!VISIBLE_CHARACTER.test(value)) return 'REQUIRED';

  return countCharacters(value.trim()) > FULL_NAME_MAX_LENGTH ? 'FULL_NAME_TOO_LONG' : null;
};

export const validateEmail: ValidatorType = (value) => {
  const email = value.trim();
  if (!email) return 'REQUIRED';

  const isValid = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) && email.length <= EMAIL_MAX_LENGTH;
  return isValid ? null : 'INVALID_EMAIL';
};

export const validateCurrentPassword: ValidatorType = (password) => (password ? null : 'REQUIRED');

export const validateNewPassword: ValidatorType = (password) => {
  const length = countCharacters(password);
  if (length < PASSWORD_MIN_LENGTH || length > PASSWORD_MAX_LENGTH) return 'PASSWORD_LENGTH';

  return password.trim() ? null : 'INVALID_PASSWORD';
};

export const validateConfirmation: ValidatorType = (confirmation, { password }) =>
  confirmation === password ? null : 'PASSWORD_MISMATCH';

export const validateCode: ValidatorType = (code) =>
  /^\d{6}$/.test(code) ? null : 'CODE_INCOMPLETE';
