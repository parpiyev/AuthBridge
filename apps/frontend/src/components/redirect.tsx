import { useEffect } from 'react';
import { navigate, type RouteType } from '@/common/router';
import type { AppErrorCodeType } from '@/common/errors';

type RedirectPropsType = { to: RouteType; errorCode?: AppErrorCodeType | null };

export function Redirect({ to, errorCode }: RedirectPropsType) {
  useEffect(() => {
    navigate(to, { isReplacing: true, errorCode });
  }, [to, errorCode]);

  return null;
}
