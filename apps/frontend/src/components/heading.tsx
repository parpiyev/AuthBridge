import { type ReactNode, useEffect, useRef } from 'react';
import { hasMovedInsideApp } from '@/common/router';

type HeadingPropsType = {
  title: string;
  // The browser tab; the same as the title unless the title is a person's name.
  tabTitle?: string;
  children?: ReactNode;
};

export function Heading({ title, tabTitle = title, children }: HeadingPropsType) {
  const titleElement = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    document.title = `${tabTitle} — AuthBridge`;
  }, [tabTitle]);

  // A new screen without a page load: the keyboard and the screen reader start at its title.
  useEffect(() => {
    if (hasMovedInsideApp()) titleElement.current?.focus({ preventScroll: true });
  }, []);

  return (
    <div className="heading">
      <h1 ref={titleElement} tabIndex={-1}>
        {title}
      </h1>
      {children && <p className="muted">{children}</p>}
    </div>
  );
}
