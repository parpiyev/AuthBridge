import type { ReactNode } from 'react';
import type { MeType } from '@/common/api';
import { isReauthenticating } from '@/common/reauthentication';
import { type RouteType, ROUTES, useAddress } from '@/common/router';
import { loadSession, useSession } from '@/common/session';
import { AccountScreen } from '@/account/account-screen';
import { DeleteScreen } from '@/account/delete-screen';
import { EmailScreen } from '@/account/email-screen';
import { PasswordScreen } from '@/account/password-screen';
import { ForgotPasswordScreen } from '@/auth/forgot-password-screen';
import { LinkScreen } from '@/auth/link-screen';
import { LoginScreen } from '@/auth/login-screen';
import { RegisterScreen } from '@/auth/register-screen';
import { ResetPasswordScreen } from '@/auth/reset-password-screen';
import { SignInAgainScreen } from '@/auth/sign-in-again-screen';
import { VerifyScreen } from '@/auth/verify-screen';
import { Loading, LoadFailure } from '@/components/load-state';
import { NotFoundScreen } from '@/components/not-found-screen';
import { PageLayout } from '@/components/page-layout';
import { Redirect } from '@/components/redirect';
import { LegalScreen } from '@/legal/legal-screen';

const ACCOUNT_SCREENS: Partial<Record<RouteType, (me: MeType) => ReactNode>> = {
  [ROUTES.account]: (me) => <AccountScreen me={me} />,
  [ROUTES.accountPassword]: (me) => <PasswordScreen me={me} />,
  [ROUTES.accountEmail]: (me) => <EmailScreen me={me} />,
  [ROUTES.accountDelete]: (me) => <DeleteScreen me={me} />,
};

// These open at once, without knowing who is there.
const OPEN_SCREENS: Partial<Record<RouteType, ReactNode>> = {
  [ROUTES.verify]: <VerifyScreen />,
  [ROUTES.forgotPassword]: <ForgotPasswordScreen />,
  [ROUTES.resetPassword]: <ResetPasswordScreen />,
  [ROUTES.link]: <LinkScreen />,
  [ROUTES.privacy]: <LegalScreen key="privacy" document="privacy" />,
  [ROUTES.dataDeletion]: <LegalScreen key="dataDeletion" document="dataDeletion" />,
  [ROUTES.terms]: <LegalScreen key="terms" document="terms" />,
};

export function App() {
  const { route, errorCode } = useAddress();
  const session = useSession();
  const accountScreen = route && ACCOUNT_SCREENS[route];

  if (!route) return <NotFoundScreen />;
  if (OPEN_SCREENS[route]) return OPEN_SCREENS[route];

  if (session.status === 'loading') {
    return (
      <div className="loading">
        <Loading />
      </div>
    );
  }

  if (session.status === 'failed') {
    return (
      <PageLayout>
        <LoadFailure error={session.error} onRetry={() => void loadSession()} />
      </PageLayout>
    );
  }

  if (session.status === 'signedIn') {
    if (accountScreen) return accountScreen(session.me);
    if (route === ROUTES.login && isReauthenticating()) {
      return <SignInAgainScreen me={session.me} />;
    }

    return <Redirect to={ROUTES.account} errorCode={errorCode} />;
  }

  if (route === ROUTES.login) return <LoginScreen />;
  if (route === ROUTES.register) return <RegisterScreen />;

  return <Redirect to={ROUTES.login} errorCode={errorCode} />;
}
