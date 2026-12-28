import { useState } from 'react';
import {
  confirmEmailVerification,
  createEmailVerification,
  type EmailChallengeType,
  type MeType,
  resendEmailVerificationCode,
} from '@/common/api';
import { clearChallenge, readChallenge, saveChallenge } from '@/common/challenge';
import { navigate, ROUTES } from '@/common/router';
import { saveMe } from '@/common/session';
import { useForm } from '@/common/use-form';
import { validateEmail } from '@/common/validation';
import { RecentSignIn } from '@/account/recent-sign-in';
import { CodeForm } from '@/components/code-form';
import { TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { PageLayout } from '@/components/page-layout';
import { Redirect } from '@/components/redirect';
import { RichText } from '@/components/rich-text';
import { useDictionary } from '@/i18n/i18n';

type EmailFormPropsType = {
  me: MeType;
  onSent: (challenge: EmailChallengeType) => void;
};

function EmailForm({ me, onSent }: EmailFormPropsType) {
  const dictionary = useDictionary();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { email: validateEmail },
    async ({ email }) => onSent(await createEmailVerification(me.id, email.trim())),
  );

  return (
    <>
      <Heading title={me.email ? dictionary.confirmEmailTitle : dictionary.addEmailTitle}>
        {dictionary.emailText}
      </Heading>
      <form className="narrow" {...formProps}>
        <ErrorAlert error={error} />
        <TextField
          name="email"
          type="email"
          label={dictionary.email}
          placeholder={dictionary.emailPlaceholder}
          defaultValue={me.email ?? ''}
          errorCode={fieldErrors.email}
          autoComplete="email"
        />
        <div className="actions">
          <button type="submit" className="button" disabled={isSubmitting}>
            {dictionary.sendCode}
          </button>
          <Link className="button outline" to={ROUTES.account}>
            {dictionary.cancel}
          </Link>
        </div>
      </form>
    </>
  );
}

export function EmailScreen({ me }: { me: MeType }) {
  const dictionary = useDictionary();
  const [challenge, setChallenge] = useState(() => readChallenge('email-verification'));

  if (me.isEmailVerified) return <Redirect to={ROUTES.account} />;

  // Only sending the code needs a recent sign-in, not entering it.
  if (!challenge) {
    return (
      <RecentSignIn me={me} route={ROUTES.accountEmail}>
        <PageLayout>
          <EmailForm
            me={me}
            onSent={(sentChallenge) =>
              setChallenge(saveChallenge('email-verification', sentChallenge))
            }
          />
        </PageLayout>
      </RecentSignIn>
    );
  }

  async function confirm(verificationId: string, code: string) {
    const confirmedMe = await confirmEmailVerification(me.id, verificationId, code);
    clearChallenge('email-verification');
    navigate(ROUTES.account, { isReplacing: true, notice: 'emailConfirmed' });
    saveMe(confirmedMe);
  }

  return (
    <PageLayout>
      <Heading key="code" title={dictionary.codeTitle}>
        <RichText text={dictionary.codeText} values={{ email: <b>{challenge.email}</b> }} />
      </Heading>
      <div className="stack narrow">
        <CodeForm
          challenge={challenge}
          onSubmit={(code) => confirm(challenge.id, code)}
          onResend={async () =>
            setChallenge(
              saveChallenge(
                'email-verification',
                await resendEmailVerificationCode(me.id, challenge.id),
              ),
            )
          }
          onChangeEmail={() => {
            clearChallenge('email-verification');
            setChallenge(null);
          }}
        />
        <p className="links">
          <Link to={ROUTES.account}>{dictionary.backToAccount}</Link>
        </p>
      </div>
    </PageLayout>
  );
}
