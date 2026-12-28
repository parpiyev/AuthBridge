import type { ReactNode } from 'react';
import { Header } from '@/components/header';

export function PageLayout({ children }: { children: ReactNode }) {
  return (
    <div className="page">
      <Header />
      <main className="page-content">{children}</main>
    </div>
  );
}
