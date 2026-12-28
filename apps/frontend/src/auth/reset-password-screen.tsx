import { useEffect, useState } from 'react';
import { completePasswordReset } from '@/common/api';
import { ROUTES } from '@/common/router';
import { completeSignIn } from '@/common/session';
import { useForm } from '@/common/use-form';
import { validateConfirmation, validateNewPassword } from '@/common/validation';
import { AuthLayout } from '@/components/auth-layout';
import { NewPasswordFields } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { useDictionary } from '@/i18n/i18n';

// The email link is /reset-password#token=…: a fragment never reaches a server log.
// It is moved to the storage of the tab: neither the address bar nor the history holds it,
// and the page still works after a reload.
const TOKEN_KEY = 'authbridge.reset-token';

function readToken(): string | null {
  const token = new URLSearchParams(window.location.hash.slice(1)).get('token');
  if (token) sessionStorage.setItem(TOKEN_KEY, token);

  return token || sessionStorage.getItem(TOKEN_KEY);
}

function useResetToken(): string | null {
  const [token, setToken] = useState(readToken);

  useEffect(() => {
    const removeFromAddress = () => window.history.replaceState(null, '', window.location.pathname);
    // Another link from the mail opened in the same tab changes only the fragment.
    const readNewToken = () => {
      setToken(readToken());
      removeFromAddress();
    };

    removeFromAddress();
    window.addEventListener('hashchange', readNewToken);

    return () => window.removeEventListener('hashchange', readNewToken);
  }, []);

  return token;
}

function ResetPasswordForm({ token }: { token: string }) {
  const dictionary = useDictionary();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { password: validateNewPassword, confirmation: validateConfirmation },
    async ({ password }) => {
      const me = await completePasswordReset({ token, password });
      sessionStorage.removeItem(TOKEN_KEY);
      completeSignIn(me, { notice: 'passwordSaved' });
    },
  );
  const isRefused = error?.code === 'INVALID_RESET_TOKEN';

  useEffect(() => {
    if (isRefused) sessionStorage.removeItem(TOKEN_KEY);
  }, [isRefused]);

  if (isRefused) return <InvalidLink key="invalid" />;

  return (
    <>
      <Heading title={dictionary.resetTitle}>{dictionary.resetText}</Heading>
      <form {...formProps}>
        <ErrorAlert error={error} />
        <NewPasswordFields label={dictionary.newPassword} fieldErrors={fieldErrors} />
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.savePassword}
        </button>
      </form>
    </>
  );
}

function InvalidLink() {
  const dictionary = useDictionary();

  return (
    <>
      <Heading title={dictionary.resetInvalidTitle}>
        {dictionary.errors.INVALID_RESET_TOKEN}
      </Heading>
      <Link className="button" to={ROUTES.forgotPassword}>
        {dictionary.requestNewLink}
      </Link>
      <p className="links">
        <Link to={ROUTES.login}>{dictionary.backToLogin}</Link>
      </p>
    </>
  );
}

export function ResetPasswordScreen() {
  const token = useResetToken();

  return (
    <AuthLayout>
      {token ? <ResetPasswordForm key={token} token={token} /> : <InvalidLink />}
    </AuthLayout>
  );
}
