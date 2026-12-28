import type { DictionaryType } from '@/i18n/ru';

function pluralize(count: number, unit: string): string {
  return `${count} ${unit}${count === 1 ? '' : 's'}`;
}

export const en: DictionaryType = {
  language: 'Language',
  loading: 'Loading…',
  retry: 'Try again',
  cancel: 'Cancel',
  save: 'Save',
  minutes: (count) => pluralize(count, 'minute'),
  hours: (count) => pluralize(count, 'hour'),
  seconds: (count) => pluralize(count, 'second'),

  slogan: 'Four ways, one account',
  sloganText: 'Google, Facebook, Telegram or email. Sign in with whichever suits you.',

  fullName: 'Name',
  email: 'Email',
  emailPlaceholder: 'name@example.uz',
  password: 'Password',
  newPassword: 'New password',
  confirmPassword: 'Repeat the password',
  passwordHint: 'At least 8 characters. A long phrase is better than a short complex password.',
  showPassword: 'Show password',
  hidePassword: 'Hide password',
  showConfirmation: 'Show repeated password',
  hideConfirmation: 'Hide repeated password',

  continueWith: 'Continue with {provider}',
  orWithEmail: 'or with email',
  consent: 'By continuing, you agree to the {terms} and {privacy}.',
  consentTerms: 'terms of use',
  consentPrivacy: 'privacy policy',

  loginTitle: 'Sign in to your account',
  reauthenticationTitle: 'Sign in again',
  reauthenticationText: 'This action needs a recent sign-in. Please sign in again to continue.',
  reauthenticationWhich: 'Your account: {account}',
  signInWithAnother: 'Sign in with another account',
  signIn: 'Sign in',
  forgotPassword: 'Forgot your password?',
  noAccount: 'No account yet?',
  toRegister: 'Sign up',
  backToAccount: 'Back to the account',

  registerTitle: 'Create an account',
  signUp: 'Sign up',
  hasAccount: 'Already have an account?',
  toLogin: 'Sign in',

  codeTitle: 'Confirm your email',
  codeText: 'We sent a 6-digit code to {email}. The code is valid for 10 minutes.',
  code: 'Code',
  confirm: 'Confirm',
  resendWait: 'No code yet? You can ask for a new one in {time}. Check the spam folder too.',
  resendHint: 'No code yet? Check the spam folder or ask for a new one.',
  resend: 'Send a new code',
  codeResent: 'A new code is on its way. The old one no longer works.',
  changeEmail: 'Change the email',
  startAgain: 'Start again',

  forgotTitle: 'Reset your password',
  forgotText: 'Enter your email and we will send a link for setting a new password.',
  sendLink: 'Send the link',
  backToLogin: 'Back to sign-in',
  sentTitle: 'Check your mail',
  sentText:
    'If there is an account with this email, we sent a link to it. It is valid for 30 minutes.',

  resetTitle: 'Set a new password',
  resetText: 'After you save it, sessions on other devices will be closed.',
  savePassword: 'Save the password',
  resetInvalidTitle: 'This link does not work',
  requestNewLink: 'Ask for a new link',

  linkTitle: 'There is an account with this email',
  linkText:
    '{email} is already registered. To connect {provider}, confirm that the account is yours: sign in the way you did before.',
  linkSubmit: 'Connect {provider}',
  linkConfirmWith: 'Confirm with {provider}',
  linkExpiredTitle: 'The connection was not finished',
  linkExpiredText: 'The time to confirm has run out. Sign in and try again.',
  or: 'or',
  chooseAnotherMethod: 'Choose another method',

  accountTitle: 'Account',
  noEmail: 'No email',
  emailUnconfirmed: '{email}, not confirmed',
  editName: 'Change the name',
  methodsTitle: 'Sign-in methods',
  emailAndPassword: 'Email and password',
  notConnected: 'Not connected',
  connected: 'Connected',
  connect: 'Connect',
  connectProvider: 'Connect {provider}',
  disconnect: 'Disconnect',
  disconnectProvider: 'Disconnect {provider}',
  lastMethod: 'This is the only sign-in method. To disconnect it, add another one first.',
  passwordNotSet: 'No password set',
  passwordNeedsEmail: 'To set a password, confirm your email first.',
  addEmail: 'Add an email',
  confirmEmail: 'Confirm the email',
  setPassword: 'Set a password',
  change: 'Change',
  changePassword: 'Change the password',
  signOut: 'Sign out',

  deleteAccount: 'Delete account',
  deleteAccountText:
    'Your name, email, phone number and connected sign-in methods will be deleted for good.',
  deleteTitle: 'Delete the account?',
  deleteText:
    'Your name, email, phone number, password and connected sign-in methods will be deleted at once. This cannot be undone.',
  deleteWhich: 'Account to delete: {account}',
  deleteConfirm: 'Yes, delete',

  addEmailTitle: 'Add an email',
  confirmEmailTitle: 'Confirm your email',
  emailText:
    'We will send a code to this address. With a confirmed email you can set a password and recover the account.',
  sendCode: 'Send the code',

  notFoundTitle: 'Page not found',
  notFoundText: 'The address may be mistyped, or the page has been removed.',
  toHome: 'Go to AuthBridge',
  failedTitle: 'The page could not be opened',

  notices: {
    passwordSaved: 'The password is saved. Sessions on other devices are closed.',
    emailConfirmed: 'The email is confirmed.',
    googleConnected: 'Google is connected. You can now sign in with it too.',
    facebookConnected: 'Facebook is connected. You can now sign in with it too.',
    telegramConnected: 'Telegram is connected. You can now sign in with it too.',
    methodDisconnected: 'The sign-in method is disconnected.',
    nameSaved: 'The name is saved.',
    accountDeleted: 'The account is deleted.',
  },

  fieldErrors: {
    REQUIRED: 'Fill in this field.',
    INVALID_FULL_NAME: 'This name was not accepted. Check it: it needs ordinary letters.',
    INVALID_EMAIL: 'Check the address: it should look like name@example.uz.',
    FULL_NAME_TOO_LONG: 'The name can have at most 100 characters.',
    PASSWORD_LENGTH: 'The password must have 8 to 128 characters.',
    INVALID_PASSWORD: 'This password will not do: it needs 8 to 128 characters, not only spaces.',
    PASSWORD_MISMATCH: 'The passwords are not the same.',
    CODE_INCOMPLETE: 'Enter the 6 digits from the email.',
  },

  tooManyAttempts: 'Too many attempts. Try again in {wait}.',

  errors: {
    VALIDATION_FAILED: 'The data was not accepted. Check the fields and send it again.',
    PASSWORD_TOO_COMMON: 'This password is too common. Think of another one.',
    INVALID_CREDENTIALS: 'Wrong email or password. Try again or reset the password.',
    INVALID_CODE: 'The code did not match. Check the email and enter it again.',
    CODE_EXPIRED: 'This code no longer works. Ask for a new one.',
    TOO_MANY_CODES: 'No more codes can be sent this time. Enter the last one or start again.',
    INVALID_RESET_TOKEN: 'The link is too old or already used. Ask for a new one.',
    UNAUTHENTICATED: 'Your session has ended. Sign in to continue.',
    REAUTHENTICATION_REQUIRED: 'Please sign in again to continue.',
    ACCOUNT_CHANGED: 'Another account is open in this browser now. Nothing was changed.',
    FORBIDDEN_ORIGIN: 'The request was not accepted. Reload the page and try again.',
    NOT_FOUND: 'This request is out of date. Start again.',
    EMAIL_TAKEN:
      'This email is confirmed in another account. Sign in to that account or enter another email.',
    EMAIL_NOT_VERIFIED: 'To set a password, confirm your email first.',
    EMAIL_ALREADY_VERIFIED: 'The email of this account is already confirmed.',
    LAST_SIGN_IN_METHOD:
      'This is the only sign-in method. To disconnect it, add another one first.',
    TOO_MANY_ATTEMPTS: 'Too many attempts. Try again a little later.',
    SERVICE_BUSY: 'There are too many requests right now. Try again in a few seconds.',
    INTERNAL_ERROR: 'Something went wrong on our side. Try again a little later.',
    OAUTH_DENIED: 'Permission was not given. Try again or choose another method.',
    OAUTH_FAILED: 'Sign-in with Google, Facebook or Telegram was not finished. Try again.',
    PROVIDER_UNAVAILABLE: 'This method is not working right now. Choose another one.',
    PHONE_REQUIRED:
      'A phone number is needed to sign in with Telegram. Try again and allow Telegram to share it.',
    IDENTITY_IN_USE:
      'This Google, Facebook or Telegram account is already connected to another AuthBridge account.',
    IDENTITY_NOT_LINKED:
      'This Google, Facebook or Telegram account is not connected to your account. Choose the connected one.',
    LINK_EXPIRED:
      'The time to confirm has run out, so nothing was connected. You can connect it on the account page, under “Sign-in methods”.',
    NETWORK_ERROR: 'No connection to the server. Check the internet and try again.',
    TIMEOUT: 'The server did not answer in time. Try again.',
  },
};
