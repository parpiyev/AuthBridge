import { type ReactNode, useEffect, useState } from 'react';
import type { MeType } from '@/common/api';
import { endReauthentication, isSignInRecent } from '@/common/reauthentication';
import type { RouteType } from '@/common/router';
import { requestSignIn } from '@/common/session';

type RecentSignInPropsType = {
  me: MeType;
  route: RouteType;
  children: ReactNode;
};

// Asks to sign in again before anything is typed. It looks only when the page opens:
// if the moment passes over an open form, the backend answers for it.
export function RecentSignIn({ me, route, children }: RecentSignInPropsType) {
  const [isAllowed] = useState(() => isSignInRecent(me));

  useEffect(() => {
    if (isAllowed) endReauthentication();
    else requestSignIn(route, { isReplacing: true });
  }, [isAllowed, route]);

  return isAllowed ? children : null;
}
