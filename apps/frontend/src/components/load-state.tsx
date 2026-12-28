import type { ApiError } from '@/common/errors';
import { Heading } from '@/components/heading';
import { ErrorAlert } from '@/components/messages';
import { useDictionary } from '@/i18n/i18n';

export function Loading() {
  return (
    <p className="muted" role="status">
      {useDictionary().loading}
    </p>
  );
}

type LoadFailurePropsType = { error: ApiError; onRetry: () => void };

export function LoadFailure({ error, onRetry }: LoadFailurePropsType) {
  const dictionary = useDictionary();

  return (
    <>
      <Heading title={dictionary.failedTitle} />
      <ErrorAlert error={error} />
      <button type="button" className="button" onClick={onRetry}>
        {dictionary.retry}
      </button>
    </>
  );
}
