import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import '@fontsource-variable/onest';
import { App } from '@/app';
import { handleBackendRedirect, loadSession } from '@/common/session';
import '@/styles/tokens.css';
import '@/styles/base.css';
import '@/styles/layout.css';

handleBackendRedirect();
void loadSession();

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
