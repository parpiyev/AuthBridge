import { createSession, deleteCurrentSession, type MeType } from '@/common/api';
import { describeAccount } from '@/common/contact';
import { ApiError } from '@/common/errors';
import { ROUTES, useArrival } from '@/common/router';
import { completeSignIn, completeSignOut } from '@/common/session';
import { useForm } from '@/common/use-form';
import { useSubmit } from '@/common/use-submit';
import { validateCurrentPassword } from '@/common/validation';
import { AuthLayout } from '@/components/auth-layout';
import { PasswordField, TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { ProviderButtons } from '@/components/provider-buttons';
import { RichText } from '@/components/rich-text';
import { useDictionary } from '@/i18n/i18n';

type PasswordFormPropsType = { email: string; onSubmitStart: () => void };

function PasswordForm({ email, onSubmitStart }: PasswordFormPropsType) {
  const dictionary = useDictionary();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { password: validateCurrentPassword },
    async ({ password }) => completeSignIn(await createSession({ email, password })),
  );

  return (
    <form {...formProps} onSubmitCapture={onSubmitStart}>
      <ErrorAlert error={error} />
      <TextField
        type="email"
        name="email"
        label={dictionary.email}
        value={email}
        readOnly
        autoComplete="username"
      />
      <PasswordField
        name="password"
        label={dictionary.password}
        errorCode={fieldErrors.password}
        isInvalid={error?.code === 'INVALID_CREDENTIALS'}
        autoComplete="current-password"
        aside={<Link to={ROUTES.forgotPassword}>{dictionary.forgotPassword}</Link>}
      />
      <button type="submit" className="button" disabled={isSubmitting}>
        {dictionary.signIn}
      </button>
    </form>
  );
}

// Only for the account that is open: an ordinary sign-in here could open or create another one,
// and the person would then change or delete the wrong account.
export function SignInAgainScreen({ me }: { me: MeType }) {
  const dictionary = useDictionary();
  const [arrival, setArrival] = useArrival();
  const signingOut = useSubmit();
  const providers = me.identities.map(({ provider }) => provider);
  const passwordEmail = me.hasPassword ? me.email : null;

  function signInWithAnother() {
    void signingOut.submit(async () => {
      await deleteCurrentSession();
      completeSignOut();
    });
  }

  return (
    <AuthLayout>
      <Heading title={dictionary.reauthenticationTitle}>{dictionary.reauthenticationText}</Heading>
      <p>
        <RichText
          text={dictionary.reauthenticationWhich}
          values={{ account: <b>{describeAccount(me)}</b> }}
        />
      </p>
      {arrival.errorCode && <ErrorAlert error={new ApiError(arrival.errorCode)} />}
      {providers.length > 0 && (
        <ProviderButtons
          providers={providers}
          intent={{ intent: 'reauthenticate', account: me.id }}
        />
      )}
      {providers.length > 0 && passwordEmail && <div className="or">{dictionary.orWithEmail}</div>}
      {passwordEmail && (
        <PasswordForm
          email={passwordEmail}
          onSubmitStart={() => setArrival({ errorCode: null, notice: null })}
        />
      )}
      <ErrorAlert error={signingOut.error} />
      <div className="links">
        <Link to={ROUTES.account}>{dictionary.backToAccount}</Link>
        <button
          type="button"
          className="link-button"
          disabled={signingOut.isSubmitting}
          onClick={signInWithAnother}
        >
          {dictionary.signInWithAnother}
        </button>
      </div>
    </AuthLayout>
  );
}
