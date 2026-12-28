import { useState } from 'react';
import { createPasswordReset } from '@/common/api';
import { ROUTES } from '@/common/router';
import { useForm } from '@/common/use-form';
import { validateEmail } from '@/common/validation';
import { AuthLayout } from '@/components/auth-layout';
import { TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { useDictionary } from '@/i18n/i18n';

export function ForgotPasswordScreen() {
  const dictionary = useDictionary();
  const [isSent, setIsSent] = useState(false);
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { email: validateEmail },
    async ({ email }) => {
      await createPasswordReset(email.trim());
      setIsSent(true);
    },
  );

  if (isSent) {
    return (
      <AuthLayout>
        <Heading key="sent" title={dictionary.sentTitle}>
          {dictionary.sentText}
        </Heading>
        <Link className="button outline" to={ROUTES.login}>
          {dictionary.backToLogin}
        </Link>
      </AuthLayout>
    );
  }

  return (
    <AuthLayout>
      <Heading title={dictionary.forgotTitle}>{dictionary.forgotText}</Heading>
      <form {...formProps}>
        <ErrorAlert error={error} />
        <TextField
          name="email"
          type="email"
          label={dictionary.email}
          placeholder={dictionary.emailPlaceholder}
          errorCode={fieldErrors.email}
          autoComplete="username"
        />
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.sendLink}
        </button>
      </form>
      <p className="links">
        <Link to={ROUTES.login}>{dictionary.backToLogin}</Link>
      </p>
    </AuthLayout>
  );
}
