import { type ChangeEvent, useEffect, useId, useReducer, useRef, useState } from 'react';
import type { EmailChallengeType } from '@/common/api';
import { useForm } from '@/common/use-form';
import { validateCode } from '@/common/validation';
import { ErrorAlert } from '@/components/messages';
import { fillText } from '@/i18n/fill-text';
import { useDictionary } from '@/i18n/i18n';

const CODE_LENGTH = 6;

function getSecondsLeft(moment: string): number {
  return Math.max(0, Math.ceil((Date.parse(moment) - Date.now()) / 1000));
}

function useSecondsLeft(moment: string): number {
  const [, tick] = useReducer((count: number) => count + 1, 0);

  useEffect(() => {
    const timer = setInterval(tick, 1000);

    return () => clearInterval(timer);
  }, []);

  return getSecondsLeft(moment);
}

function formatTime(seconds: number): string {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

type CodeFormPropsType = {
  challenge: EmailChallengeType;
  onSubmit: (code: string) => Promise<void>;
  onResend: () => Promise<void>;
  onChangeEmail: () => void;
};

export function CodeForm({ challenge, onSubmit, onResend, onChangeEmail }: CodeFormPropsType) {
  const dictionary = useDictionary();
  const inputId = useId();
  const input = useRef<HTMLInputElement>(null);
  const [isResent, setIsResent] = useState(false);
  const secondsLeft = useSecondsLeft(challenge.resendAt);
  const [hasCodesLeft, setHasCodesLeft] = useState(true);
  const { formProps, sendRequest, isSubmitting, fieldErrors, error } = useForm(
    { code: validateCode },
    async ({ code }) => {
      setIsResent(false);
      await onSubmit(code);
    },
  );

  // A pasted code may come with spaces around or inside it.
  function keepDigits(event: ChangeEvent<HTMLInputElement>) {
    event.target.value = event.target.value.replace(/\D/g, '').slice(0, CODE_LENGTH);
  }

  async function resend() {
    setIsResent(false);
    const resendError = await sendRequest(async () => {
      await onResend();
      setIsResent(true);
      if (input.current) {
        input.current.value = '';
        input.current.focus();
      }
    });
    if (resendError?.code === 'TOO_MANY_CODES') setHasCodesLeft(false);
  }

  return (
    <>
      <form {...formProps}>
        <ErrorAlert error={error} />
        {isResent && (
          <p className="note" role="status">
            {dictionary.codeResent}
          </p>
        )}
        <div className="field">
          <label htmlFor={inputId}>{dictionary.code}</label>
          <input
            ref={input}
            id={inputId}
            className="code"
            name="code"
            inputMode="numeric"
            autoComplete="one-time-code"
            aria-invalid={Boolean(fieldErrors.code) || undefined}
            aria-describedby={fieldErrors.code ? `${inputId}-error` : undefined}
            aria-required
            onChange={keepDigits}
          />
          {fieldErrors.code && (
            <p className="field-error" id={`${inputId}-error`} role="alert">
              {fieldErrors.code === 'INVALID_CODE'
                ? dictionary.errors.INVALID_CODE
                : dictionary.fieldErrors.CODE_INCOMPLETE}
            </p>
          )}
        </div>
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.confirm}
        </button>
      </form>
      <div className="field">
        {hasCodesLeft && (
          <p className="hint">
            {secondsLeft > 0
              ? fillText(dictionary.resendWait, { time: formatTime(secondsLeft) })
              : dictionary.resendHint}
          </p>
        )}
        <div className="links">
          {hasCodesLeft && secondsLeft === 0 && (
            <button
              type="button"
              className="link-button"
              disabled={isSubmitting}
              onClick={() => void resend()}
            >
              {dictionary.resend}
            </button>
          )}
          <button type="button" className="link-button" onClick={onChangeEmail}>
            {hasCodesLeft ? dictionary.changeEmail : dictionary.startAgain}
          </button>
        </div>
      </div>
    </>
  );
}
