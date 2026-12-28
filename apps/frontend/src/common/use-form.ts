import { type FormEvent, type SubmitEvent, useState } from 'react';
import type { ApiError } from '@/common/errors';
import { useSubmit } from '@/common/use-submit';
import type { FieldErrorCodeType, FormValuesType, ValidatorType } from '@/common/validation';

type FieldErrorsType = Record<string, FieldErrorCodeType | null>;

// What a refusal of the backend means for the person who filled in the field.
const REFUSED_FIELDS: Record<NonNullable<ApiError['field']>, FieldErrorCodeType> = {
  fullName: 'INVALID_FULL_NAME',
  email: 'INVALID_EMAIL',
  password: 'INVALID_PASSWORD',
  code: 'CODE_INCOMPLETE',
};

// Shown under the field instead of above the form.
function toFieldErrors({ code, field }: ApiError): FieldErrorsType | null {
  if (code === 'PASSWORD_TOO_COMMON') return { password: code };
  if (code === 'INVALID_CODE') return { code };

  return code === 'VALIDATION_FAILED' && field ? { [field]: REFUSED_FIELDS[field] } : null;
}

function focusField(form: HTMLFormElement, name: string) {
  const field = form.elements.namedItem(name);
  if (field instanceof HTMLElement) field.focus();
}

// The browser's own messages come in the browser's language, so the fields are checked here.
export function useForm(
  validators: Record<string, ValidatorType>,
  onSubmit: (values: FormValuesType) => Promise<void>,
) {
  const [fieldErrors, setFieldErrors] = useState<FieldErrorsType>({});
  const { submit, isSubmitting, error, clearError } = useSubmit();

  // Only a field that this form has can carry the message.
  function findRefusedFields(apiError: ApiError) {
    const refusedFields = toFieldErrors(apiError);

    return refusedFields && Object.keys(refusedFields)[0] in validators ? refusedFields : null;
  }

  async function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form)) as FormValuesType;

    const foundErrors = Object.fromEntries(
      Object.entries(validators).map(([name, validate]) => [name, validate(values[name], values)]),
    );
    setFieldErrors(foundErrors);
    clearError();

    const invalidField = Object.keys(foundErrors).find((name) => foundErrors[name]);
    if (invalidField) {
      focusField(form, invalidField);
      return;
    }

    const apiError = await submit(() => onSubmit(values));
    if (!apiError) return;

    const refusedFields = findRefusedFields(apiError);
    if (refusedFields) {
      setFieldErrors(refusedFields);
      focusField(form, Object.keys(refusedFields)[0]);
    }
    if (apiError.code === 'INVALID_CREDENTIALS') focusField(form, 'password');
  }

  // What was said about the old value no longer holds.
  function handleInput({ target }: FormEvent<HTMLFormElement>) {
    const { name } = target as HTMLInputElement;
    setFieldErrors((currentErrors) => ({ ...currentErrors, [name]: null }));
    clearError();
  }

  // For another request of the same form, such as a new code: it starts with a clean form.
  function sendRequest(send: () => Promise<void>) {
    setFieldErrors({});
    return submit(send);
  }

  return {
    formProps: {
      onSubmit: (event: SubmitEvent<HTMLFormElement>) => void handleSubmit(event),
      onInput: handleInput,
      noValidate: true,
    },
    sendRequest,
    isSubmitting,
    fieldErrors,
    error: error && findRefusedFields(error) ? null : error,
  };
}
