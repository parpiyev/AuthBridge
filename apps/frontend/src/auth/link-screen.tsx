import { useEffect, useState } from 'react';
import {
  cancelPendingLink,
  createSession,
  fetchPendingLink,
  type PendingLinkType,
} from '@/common/api';
import { ApiError, toApiError } from '@/common/errors';
import { navigate, ROUTES, useArrival } from '@/common/router';
import { completeSignIn } from '@/common/session';
import { useForm } from '@/common/use-form';
import { useSubmit } from '@/common/use-submit';
import { validateCurrentPassword } from '@/common/validation';
import { AuthLayout } from '@/components/auth-layout';
import { PasswordField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { PROVIDER_NAMES, PROVIDERS } from '@/components/icons';
import { Link } from '@/components/link';
import { Loading, LoadFailure } from '@/components/load-state';
import { ErrorAlert } from '@/components/messages';
import { ProviderButtons } from '@/components/provider-buttons';
import { RichText } from '@/components/rich-text';
import { fillText } from '@/i18n/fill-text';
import { useDictionary } from '@/i18n/i18n';

type PasswordConfirmationPropsType = { pendingLink: PendingLinkType; onSubmitStart: () => void };

function PasswordConfirmation({ pendingLink, onSubmitStart }: PasswordConfirmationPropsType) {
  const dictionary = useDictionary();
  const { provider, email } = pendingLink;
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { password: validateCurrentPassword },
    async ({ password }) => {
      const me = await createSession({ email, password, completesPendingLink: true });
      // The password was right, but the link may have run out over the open form.
      const isLinked = me.identities.some((identity) => identity.provider === provider);
      completeSignIn(
        me,
        isLinked ? { notice: `${provider}Connected` } : { errorCode: 'LINK_EXPIRED' },
      );
    },
  );

  return (
    <form {...formProps} onSubmitCapture={onSubmitStart}>
      <ErrorAlert error={error} />
      {/* For password managers: which account the password belongs to. */}
      <input type="email" autoComplete="username" value={email} readOnly hidden />
      <PasswordField
        name="password"
        label={dictionary.password}
        errorCode={fieldErrors.password}
        isInvalid={error?.code === 'INVALID_CREDENTIALS'}
        autoComplete="current-password"
        aside={<Link to={ROUTES.forgotPassword}>{dictionary.forgotPassword}</Link>}
      />
      <button type="submit" className="button" disabled={isSubmitting}>
        {fillText(dictionary.linkSubmit, { provider: PROVIDER_NAMES[provider] })}
      </button>
    </form>
  );
}

function LinkConfirmation({ pendingLink }: { pendingLink: PendingLinkType }) {
  const dictionary = useDictionary();
  const { provider, email } = pendingLink;
  const [arrival, setArrival] = useArrival();
  const cancelling = useSubmit();

  function cancel() {
    void cancelling.submit(async () => {
      await cancelPendingLink();
      navigate(ROUTES.login, { isReplacing: true });
    });
  }

  return (
    <>
      <Heading title={dictionary.linkTitle}>
        <RichText
          text={dictionary.linkText}
          values={{ email: <b>{email}</b>, provider: PROVIDER_NAMES[provider] }}
        />
      </Heading>
      {arrival.errorCode && <ErrorAlert error={new ApiError(arrival.errorCode)} />}
      {/* Both ways are always here: which of them the account has is told to nobody. */}
      <PasswordConfirmation
        pendingLink={pendingLink}
        onSubmitStart={() => setArrival({ errorCode: null, notice: null })}
      />
      <div className="or">{dictionary.or}</div>
      <ProviderButtons
        providers={PROVIDERS.filter((candidate) => candidate !== provider)}
        text={dictionary.linkConfirmWith}
        intent={{ intent: 'confirm-link' }}
      />
      <ErrorAlert error={cancelling.error} />
      <div className="links">
        <button
          type="button"
          className="link-button"
          disabled={cancelling.isSubmitting}
          onClick={cancel}
        >
          {dictionary.chooseAnotherMethod}
        </button>
      </div>
    </>
  );
}

function ExpiredLink() {
  const dictionary = useDictionary();

  return (
    <>
      <Heading title={dictionary.linkExpiredTitle}>{dictionary.linkExpiredText}</Heading>
      <Link className="button" to={ROUTES.login}>
        {dictionary.backToLogin}
      </Link>
    </>
  );
}

export function LinkScreen() {
  const [pendingLink, setPendingLink] = useState<PendingLinkType | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [attempt, setAttempt] = useState(1);

  useEffect(() => {
    async function load() {
      setError(null);

      try {
        setPendingLink(await fetchPendingLink());
      } catch (caughtError) {
        setError(toApiError(caughtError));
      }
    }

    void load();
  }, [attempt]);

  return (
    <AuthLayout>
      {pendingLink && <LinkConfirmation pendingLink={pendingLink} />}
      {!pendingLink && !error && <Loading />}
      {error?.code === 'NOT_FOUND' && <ExpiredLink />}
      {error && error.code !== 'NOT_FOUND' && (
        <LoadFailure error={error} onRetry={() => setAttempt(attempt + 1)} />
      )}
    </AuthLayout>
  );
}
