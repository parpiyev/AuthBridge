import type { ApiError } from '@/common/errors';
import { getErrorText } from '@/common/errors';
import type { NoticeType } from '@/common/router';
import { useDictionary } from '@/i18n/i18n';

export function ErrorAlert({ error }: { error: ApiError | null }) {
  const dictionary = useDictionary();
  if (!error) return null;

  return (
    <p className="alert" role="alert">
      {getErrorText(dictionary, error)}
    </p>
  );
}

export function Notice({ notice }: { notice: NoticeType | null }) {
  const dictionary = useDictionary();
  if (!notice) return null;

  return (
    <p className="note" role="status">
      {dictionary.notices[notice]}
    </p>
  );
}
