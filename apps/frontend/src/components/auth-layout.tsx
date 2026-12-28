import type { ReactNode } from 'react';
import { Bridge } from '@/components/bridge';
import { Header } from '@/components/header';
import { useDictionary } from '@/i18n/i18n';

export function AuthLayout({ children }: { children: ReactNode }) {
  const dictionary = useDictionary();

  return (
    <div className="shell">
      <div className="scene">
        <Bridge />
        <div className="scene-text">
          <strong>{dictionary.slogan}</strong>
          <span>{dictionary.sloganText}</span>
        </div>
      </div>
      <div className="panel">
        <Header />
        <main className="content">{children}</main>
      </div>
    </div>
  );
}
