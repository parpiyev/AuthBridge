import { useRef, useState } from 'react';
import { type ApiError, toApiError } from '@/common/errors';
import { leaveForSignIn, showCurrentAccount } from '@/common/session';

// Runs a request of a button or a form: one at a time, with its error kept for the screen.
export function useSubmit() {
  const isRunning = useRef(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function submit(send: () => Promise<void>): Promise<ApiError | null> {
    if (isRunning.current) return null;

    isRunning.current = true;
    setIsSubmitting(true);
    setError(null);

    try {
      await send();
      return null;
    } catch (caughtError) {
      const apiError = toApiError(caughtError);

      if (apiError.code === 'UNAUTHENTICATED' || apiError.code === 'REAUTHENTICATION_REQUIRED') {
        leaveForSignIn(apiError.code);
        return null;
      }
      if (apiError.code === 'ACCOUNT_CHANGED') {
        showCurrentAccount();
        return null;
      }

      setError(apiError);
      return apiError;
    } finally {
      isRunning.current = false;
      setIsSubmitting(false);
    }
  }

  return { submit, isSubmitting, error, clearError: () => setError(null) };
}
