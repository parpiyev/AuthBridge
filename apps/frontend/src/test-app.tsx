import { act, render } from '@testing-library/react';
import { App } from '@/app';
import { handleBackendRedirect, loadSession } from '@/common/session';

// Opens the app at an address, as main.tsx does after a page load.
export function openApp(address: string) {
  window.history.replaceState(null, '', address);
  window.dispatchEvent(new PopStateEvent('popstate'));

  act(() => {
    handleBackendRedirect();
    void loadSession();
  });

  render(<App />);
}
