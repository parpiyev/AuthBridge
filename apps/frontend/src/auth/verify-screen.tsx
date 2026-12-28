import { useState } from 'react';
import { resendSignupCode, verifySignup } from '@/common/api';
import { readChallenge, saveChallenge } from '@/common/challenge';
import { navigate, ROUTES } from '@/common/router';
import { completeSignIn } from '@/common/session';
import { AuthLayout } from '@/components/auth-layout';
import { CodeForm } from '@/components/code-form';
import { Heading } from '@/components/heading';
import { Redirect } from '@/components/redirect';
import { RichText } from '@/components/rich-text';
import { useDictionary } from '@/i18n/i18n';

export function VerifyScreen() {
  const dictionary = useDictionary();
  const [challenge, setChallenge] = useState(() => readChallenge('signup'));

  if (!challenge) return <Redirect to={ROUTES.register} />;

  return (
    <AuthLayout>
      <Heading title={dictionary.codeTitle}>
        <RichText text={dictionary.codeText} values={{ email: <b>{challenge.email}</b> }} />
      </Heading>
      <CodeForm
        challenge={challenge}
        onSubmit={async (code) => completeSignIn(await verifySignup(challenge.id, code))}
        onResend={async () =>
          setChallenge(
            saveChallenge('signup', await resendSignupCode(challenge.id), challenge.fullName),
          )
        }
        onChangeEmail={() => navigate(ROUTES.register)}
      />
    </AuthLayout>
  );
}
