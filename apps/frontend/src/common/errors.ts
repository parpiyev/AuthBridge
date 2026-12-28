import type { components } from '@authbridge/api-contract';
import type { DictionaryType } from '@/i18n/ru';
import { fillText } from '@/i18n/fill-text';

type ErrorCodeType = components['schemas']['ErrorCode'];
type ErrorFieldType = components['schemas']['Error']['field'];

// Two are ours: the request got no answer at all, or none in time.
export type AppErrorCodeType = ErrorCodeType | 'NETWORK_ERROR' | 'TIMEOUT';

export class ApiError extends Error {
  constructor(
    readonly code: AppErrorCodeType,
    readonly retryAfterSeconds: number | null = null,
    // The input that VALIDATION_FAILED is about.
    readonly field: ErrorFieldType = undefined,
  ) {
    super(`API error ${code}`);
  }
}

export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) return error;

  console.error(error);
  return new ApiError('INTERNAL_ERROR');
}

function formatWait(dictionary: DictionaryType, seconds: number): string {
  if (seconds < 60) return dictionary.seconds(seconds);
  if (seconds <= 3600) return dictionary.minutes(Math.ceil(seconds / 60));

  return dictionary.hours(Math.ceil(seconds / 3600));
}

export function getErrorText(dictionary: DictionaryType, error: ApiError): string {
  if (error.code === 'TOO_MANY_ATTEMPTS' && error.retryAfterSeconds) {
    return fillText(dictionary.tooManyAttempts, {
      wait: formatWait(dictionary, error.retryAfterSeconds),
    });
  }

  return dictionary.errors[error.code];
}
