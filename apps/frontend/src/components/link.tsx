import type { ComponentProps, MouseEvent } from 'react';
import { isPlainClick, navigate, type RouteType } from '@/common/router';

type LinkPropsType = Omit<ComponentProps<'a'>, 'href' | 'onClick'> & { to: RouteType };

export function Link({ to, target, ...props }: LinkPropsType) {
  function handleClick(event: MouseEvent) {
    if (target || !isPlainClick(event)) return;

    event.preventDefault();
    navigate(to);
  }

  return <a {...props} href={to} target={target} onClick={handleClick} />;
}
