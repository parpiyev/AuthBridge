import { type MeType, setPassword } from '@/common/api';
import { navigate, ROUTES } from '@/common/router';
import { saveMe } from '@/common/session';
import { useForm } from '@/common/use-form';
import { validateConfirmation, validateNewPassword } from '@/common/validation';
import { NewPasswordFields } from '@/components/fields';
import { RecentSignIn } from '@/account/recent-sign-in';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { PageLayout } from '@/components/page-layout';
import { Redirect } from '@/components/redirect';
import { useDictionary } from '@/i18n/i18n';

export function PasswordScreen({ me }: { me: MeType }) {
  const dictionary = useDictionary();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { password: validateNewPassword, confirmation: validateConfirmation },
    async ({ password }) => {
      await setPassword(me.id, password);
      navigate(ROUTES.account, { isReplacing: true, notice: 'passwordSaved' });
      saveMe({ ...me, hasPassword: true });
    },
  );

  // A password needs a confirmed email; that screen explains it.
  if (!me.isEmailVerified) return <Redirect to={ROUTES.accountEmail} />;

  return (
    <RecentSignIn me={me} route={ROUTES.accountPassword}>
      <PageLayout>
        <Heading title={me.hasPassword ? dictionary.changePassword : dictionary.setPassword}>
          {dictionary.resetText}
        </Heading>
        <form className="narrow" {...formProps}>
          <ErrorAlert error={error} />
          {/* For password managers: which account the password belongs to. */}
          <input type="email" autoComplete="username" value={me.email ?? ''} readOnly hidden />
          <NewPasswordFields label={dictionary.newPassword} fieldErrors={fieldErrors} />
          <div className="actions">
            <button type="submit" className="button" disabled={isSubmitting}>
              {dictionary.savePassword}
            </button>
            <Link className="button outline" to={ROUTES.account}>
              {dictionary.cancel}
            </Link>
          </div>
        </form>
      </PageLayout>
    </RecentSignIn>
  );
}
