import { type ComponentProps, type ReactNode, useId, useState } from 'react';
import type { FieldErrorCodeType } from '@/common/validation';
import { EyeIcon } from '@/components/icons';
import { useDictionary } from '@/i18n/i18n';

type FieldPropsType = Omit<ComponentProps<'input'>, 'id' | 'type'> & {
  name: string;
  label: string;
  hint?: string;
  errorCode?: FieldErrorCodeType | null;
  // Marked together with a message above the form: a wrong email or password.
  isInvalid?: boolean;
};

type FieldFramePropsType = Pick<FieldPropsType, 'label' | 'hint' | 'errorCode'> & {
  inputId: string;
  aside?: ReactNode;
  children: ReactNode;
};

function FieldFrame({ inputId, label, hint, errorCode, aside, children }: FieldFramePropsType) {
  const { fieldErrors, errors } = useDictionary();
  const texts = { ...errors, ...fieldErrors };

  return (
    <div className="field">
      <div className="row">
        <label htmlFor={inputId}>{label}</label>
        {aside}
      </div>
      {children}
      {hint && (
        <p className="hint" id={`${inputId}-hint`}>
          {hint}
        </p>
      )}
      {errorCode && (
        <p className="field-error" id={`${inputId}-error`} role="alert">
          {texts[errorCode]}
        </p>
      )}
    </div>
  );
}

function getInputState(
  inputId: string,
  { hint, errorCode, isInvalid }: Pick<FieldPropsType, 'hint' | 'errorCode' | 'isInvalid'>,
) {
  const descriptions = [errorCode && `${inputId}-error`, hint && `${inputId}-hint`];

  return {
    id: inputId,
    'aria-invalid': Boolean(errorCode) || isInvalid || undefined,
    'aria-describedby': descriptions.filter(Boolean).join(' ') || undefined,
    'aria-required': true,
  };
}

export function TextField({
  label,
  hint,
  errorCode,
  isInvalid,
  type = 'text',
  ...inputProps
}: FieldPropsType & { type?: 'text' | 'email' }) {
  const inputId = useId();

  return (
    <FieldFrame inputId={inputId} label={label} hint={hint} errorCode={errorCode}>
      <input
        {...inputProps}
        {...getInputState(inputId, { hint, errorCode, isInvalid })}
        type={type}
      />
    </FieldFrame>
  );
}

type PasswordFieldPropsType = FieldPropsType & {
  aside?: ReactNode;
  // For a second password on the screen, so that a screen reader can tell the buttons apart.
  eyeTexts?: { show: string; hide: string };
};

export function PasswordField({
  label,
  hint,
  errorCode,
  isInvalid,
  aside,
  eyeTexts,
  ...inputProps
}: PasswordFieldPropsType) {
  const inputId = useId();
  const dictionary = useDictionary();
  const { show, hide } = eyeTexts ?? {
    show: dictionary.showPassword,
    hide: dictionary.hidePassword,
  };
  const [isShown, setIsShown] = useState(false);

  return (
    <FieldFrame inputId={inputId} label={label} hint={hint} errorCode={errorCode} aside={aside}>
      <span className="password">
        <input
          {...inputProps}
          {...getInputState(inputId, { hint, errorCode, isInvalid })}
          type={isShown ? 'text' : 'password'}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
        />
        <button
          type="button"
          aria-label={isShown ? hide : show}
          aria-controls={inputId}
          onClick={() => setIsShown(!isShown)}
        >
          <EyeIcon isOpen={isShown} />
        </button>
      </span>
    </FieldFrame>
  );
}

type NewPasswordFieldsPropsType = {
  label: string;
  fieldErrors: Record<string, FieldErrorCodeType | null>;
};

// Typed twice so that a slip is caught here; only the first one is sent.
export function NewPasswordFields({ label, fieldErrors }: NewPasswordFieldsPropsType) {
  const dictionary = useDictionary();

  return (
    <>
      <PasswordField
        name="password"
        label={label}
        hint={dictionary.passwordHint}
        errorCode={fieldErrors.password}
        autoComplete="new-password"
      />
      <PasswordField
        name="confirmation"
        label={dictionary.confirmPassword}
        eyeTexts={{ show: dictionary.showConfirmation, hide: dictionary.hideConfirmation }}
        errorCode={fieldErrors.confirmation}
        autoComplete="new-password"
      />
    </>
  );
}
