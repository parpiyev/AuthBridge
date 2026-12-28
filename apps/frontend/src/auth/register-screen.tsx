import { createSignup } from '@/common/api';
import { readChallenge, saveChallenge } from '@/common/challenge';
import { navigate, ROUTES } from '@/common/router';
import { useForm } from '@/common/use-form';
import {
  validateConfirmation,
  validateEmail,
  validateFullName,
  validateNewPassword,
} from '@/common/validation';
import { Consent } from '@/auth/consent';
import { AuthLayout } from '@/components/auth-layout';
import { NewPasswordFields, TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { ProviderButtons } from '@/components/provider-buttons';
import { useDictionary } from '@/i18n/i18n';

export function RegisterScreen() {
  const dictionary = useDictionary();
  // Back from the code screen to change the email.
  const startedSignup = readChallenge('signup');
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    {
      fullName: validateFullName,
      email: validateEmail,
      password: validateNewPassword,
      confirmation: validateConfirmation,
    },
    async ({ fullName, email, password }) => {
      const challenge = await createSignup({
        fullName: fullName.trim(),
        email: email.trim(),
        password,
      });
      saveChallenge('signup', challenge, fullName.trim());
      navigate(ROUTES.verify);
    },
  );

  return (
    <AuthLayout>
      <Heading title={dictionary.registerTitle} />
      <ProviderButtons />
      <div className="or">{dictionary.orWithEmail}</div>
      <form {...formProps}>
        <ErrorAlert error={error} />
        <TextField
          name="fullName"
          label={dictionary.fullName}
          defaultValue={startedSignup?.fullName}
          errorCode={fieldErrors.fullName}
          autoComplete="name"
        />
        <TextField
          name="email"
          type="email"
          label={dictionary.email}
          placeholder={dictionary.emailPlaceholder}
          defaultValue={startedSignup?.email}
          errorCode={fieldErrors.email}
          autoComplete="username"
        />
        <NewPasswordFields label={dictionary.password} fieldErrors={fieldErrors} />
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.signUp}
        </button>
      </form>
      <p className="links muted">
        {dictionary.hasAccount} <Link to={ROUTES.login}>{dictionary.toLogin}</Link>
      </p>
      <Consent />
    </AuthLayout>
  );
}
