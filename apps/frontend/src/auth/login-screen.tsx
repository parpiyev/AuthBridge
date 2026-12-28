import { createSession } from '@/common/api';
import { ApiError } from '@/common/errors';
import { ROUTES, useArrival } from '@/common/router';
import { completeSignIn } from '@/common/session';
import { useForm } from '@/common/use-form';
import { validateCurrentPassword, validateEmail } from '@/common/validation';
import { Consent } from '@/auth/consent';
import { AuthLayout } from '@/components/auth-layout';
import { PasswordField, TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert, Notice } from '@/components/messages';
import { ProviderButtons } from '@/components/provider-buttons';
import { useDictionary } from '@/i18n/i18n';

export function LoginScreen() {
  const dictionary = useDictionary();
  const [arrival, setArrival] = useArrival();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { email: validateEmail, password: validateCurrentPassword },
    async ({ email, password }) => {
      completeSignIn(await createSession({ email: email.trim(), password }));
    },
  );
  const isRejected = error?.code === 'INVALID_CREDENTIALS';

  return (
    <AuthLayout>
      <Heading title={dictionary.loginTitle} />
      <Notice notice={arrival.notice} />
      {arrival.errorCode && <ErrorAlert error={new ApiError(arrival.errorCode)} />}
      <ProviderButtons />
      <div className="or">{dictionary.orWithEmail}</div>
      <form {...formProps} onSubmitCapture={() => setArrival({ errorCode: null, notice: null })}>
        <ErrorAlert error={error} />
        <TextField
          name="email"
          type="email"
          label={dictionary.email}
          placeholder={dictionary.emailPlaceholder}
          errorCode={fieldErrors.email}
          isInvalid={isRejected}
          autoComplete="username"
        />
        <PasswordField
          name="password"
          label={dictionary.password}
          errorCode={fieldErrors.password}
          isInvalid={isRejected}
          autoComplete="current-password"
          aside={<Link to={ROUTES.forgotPassword}>{dictionary.forgotPassword}</Link>}
        />
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.signIn}
        </button>
      </form>
      <p className="links muted">
        {dictionary.noAccount} <Link to={ROUTES.register}>{dictionary.toRegister}</Link>
      </p>
      <Consent />
    </AuthLayout>
  );
}
