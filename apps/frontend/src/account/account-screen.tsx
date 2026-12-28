import { type MouseEvent, type ReactNode, useEffect, useId, useRef, useState } from 'react';
import {
  deleteCurrentSession,
  deleteIdentity,
  getAuthorizationUrl,
  type MeType,
  type ProviderType,
  updateFullName,
} from '@/common/api';
import { formatPhone, getContact } from '@/common/contact';
import { ApiError } from '@/common/errors';
import { endReauthentication, isSignInRecent, rememberReturnPath } from '@/common/reauthentication';
import { type NoticeType, ROUTES, useArrival } from '@/common/router';
import { completeSignOut, requestSignIn, saveMe } from '@/common/session';
import { useForm } from '@/common/use-form';
import { useSubmit } from '@/common/use-submit';
import { validateFullName } from '@/common/validation';
import { TextField } from '@/components/fields';
import { Heading } from '@/components/heading';
import { MailIcon, PROVIDER_NAMES, ProviderLogo, PROVIDERS } from '@/components/icons';
import { Link } from '@/components/link';
import { ErrorAlert, Notice } from '@/components/messages';
import { PageLayout } from '@/components/page-layout';
import { fillText } from '@/i18n/fill-text';
import { useDictionary } from '@/i18n/i18n';

type AccountPartPropsType = {
  me: MeType;
  onNotice: (notice: NoticeType | null) => void;
};

function NameEditor({ me, onNotice }: AccountPartPropsType) {
  const dictionary = useDictionary();
  const [isEditing, setIsEditing] = useState(false);
  const editButton = useRef<HTMLButtonElement>(null);
  const wasEditing = useRef(false);

  // Closing the form gives the focus back to the button that opened it.
  useEffect(() => {
    if (wasEditing.current && !isEditing) editButton.current?.focus();
    wasEditing.current = isEditing;
  }, [isEditing]);

  if (isEditing) {
    return (
      <NameForm
        me={me}
        onCancel={() => setIsEditing(false)}
        onSaved={() => {
          setIsEditing(false);
          onNotice('nameSaved');
        }}
      />
    );
  }

  return (
    <div className="links">
      <button
        ref={editButton}
        type="button"
        className="link-button"
        onClick={() => {
          onNotice(null);
          setIsEditing(true);
        }}
      >
        {dictionary.editName}
      </button>
    </div>
  );
}

type NameFormPropsType = { me: MeType; onSaved: () => void; onCancel: () => void };

function NameForm({ me, onSaved, onCancel }: NameFormPropsType) {
  const dictionary = useDictionary();
  const { formProps, isSubmitting, fieldErrors, error } = useForm(
    { fullName: validateFullName },
    async ({ fullName }) => {
      saveMe(await updateFullName(me.id, fullName.trim()));
      onSaved();
    },
  );

  return (
    <form className="narrow" {...formProps}>
      <ErrorAlert error={error} />
      <TextField
        name="fullName"
        label={dictionary.fullName}
        defaultValue={me.fullName}
        errorCode={fieldErrors.fullName}
        autoComplete="name"
        autoFocus
      />
      <div className="actions">
        <button type="submit" className="button" disabled={isSubmitting}>
          {dictionary.save}
        </button>
        <button type="button" className="button outline" onClick={onCancel}>
          {dictionary.cancel}
        </button>
      </div>
    </form>
  );
}

type MethodRowPropsType = {
  icon: ReactNode;
  name: string;
  detail: string;
  explanation?: ReactNode;
  action: ReactNode;
};

function MethodRow({ icon, name, detail, explanation, action }: MethodRowPropsType) {
  return (
    <li>
      <span className="method-icon">{icon}</span>
      <div className="method">
        <b>{name}</b>
        <span className="hint">{detail}</span>
        {explanation}
      </div>
      {action}
    </li>
  );
}

function ProviderRow({
  me,
  provider,
  onNotice,
}: AccountPartPropsType & { provider: ProviderType }) {
  const dictionary = useDictionary();
  const reasonId = useId();
  const { submit, isSubmitting, error } = useSubmit();
  const providerName = PROVIDER_NAMES[provider];
  const identity = me.identities.find((candidate) => candidate.provider === provider);
  const contact = identity?.phone ? formatPhone(identity.phone) : identity?.email;
  const isLastMethod = !me.hasPassword && me.identities.length === 1;

  function connect(event: MouseEvent) {
    if (isSignInRecent(me)) {
      // The backend may still ask for a new sign-in and then has to lead back here.
      rememberReturnPath(ROUTES.account);
      return;
    }

    event.preventDefault();
    requestSignIn(ROUTES.account);
  }

  function disconnect() {
    if (!isSignInRecent(me)) {
      requestSignIn(ROUTES.account);
      return;
    }

    onNotice(null);
    void submit(async () => {
      await deleteIdentity(me.id, provider);
      const identities = me.identities.filter((candidate) => candidate.provider !== provider);
      saveMe({ ...me, identities });
      onNotice('methodDisconnected');
    });
  }

  const explanation = identity && isLastMethod && (
    <span className="hint" id={reasonId}>
      {dictionary.lastMethod}
    </span>
  );

  return (
    <MethodRow
      icon={<ProviderLogo provider={provider} />}
      name={providerName}
      detail={identity ? (contact ?? dictionary.connected) : dictionary.notConnected}
      explanation={
        <>
          {explanation}
          <ErrorAlert error={error} />
        </>
      }
      action={
        identity ? (
          <button
            type="button"
            className="button outline small"
            aria-label={fillText(dictionary.disconnectProvider, { provider: providerName })}
            aria-describedby={isLastMethod ? reasonId : undefined}
            disabled={isLastMethod || isSubmitting}
            onClick={disconnect}
          >
            {dictionary.disconnect}
          </button>
        ) : (
          <a
            className="button small"
            href={getAuthorizationUrl(provider, { intent: 'link', account: me.id })}
            aria-label={fillText(dictionary.connectProvider, { provider: providerName })}
            onClick={connect}
          >
            {dictionary.connect}
          </a>
        )
      }
    />
  );
}

function PasswordRow({ me }: { me: MeType }) {
  const dictionary = useDictionary();

  if (!me.isEmailVerified) {
    return (
      <MethodRow
        icon={<MailIcon />}
        name={dictionary.emailAndPassword}
        detail={
          me.email ? fillText(dictionary.emailUnconfirmed, { email: me.email }) : dictionary.noEmail
        }
        explanation={<span className="hint">{dictionary.passwordNeedsEmail}</span>}
        action={
          <Link className="button small" to={ROUTES.accountEmail}>
            {me.email ? dictionary.confirmEmail : dictionary.addEmail}
          </Link>
        }
      />
    );
  }

  return (
    <MethodRow
      icon={<MailIcon />}
      name={dictionary.emailAndPassword}
      detail={me.hasPassword ? (me.email ?? '') : dictionary.passwordNotSet}
      action={
        <Link
          className={me.hasPassword ? 'button outline small' : 'button small'}
          to={ROUTES.accountPassword}
          aria-label={me.hasPassword ? dictionary.changePassword : undefined}
        >
          {me.hasPassword ? dictionary.change : dictionary.setPassword}
        </Link>
      }
    />
  );
}

function SignOutButton() {
  const { signOut } = useDictionary();
  const { submit, isSubmitting, error } = useSubmit();

  function handleClick() {
    void submit(async () => {
      await deleteCurrentSession();
      completeSignOut();
    });
  }

  return (
    <div className="stack">
      <ErrorAlert error={error} />
      <div>
        <button
          type="button"
          className="button outline"
          disabled={isSubmitting}
          onClick={handleClick}
        >
          {signOut}
        </button>
      </div>
    </div>
  );
}

export function AccountScreen({ me }: { me: MeType }) {
  const dictionary = useDictionary();
  const [message, setMessage] = useArrival();
  const showNotice = (notice: NoticeType | null) => setMessage({ errorCode: null, notice });

  // Coming here ends an unfinished "sign in again".
  useEffect(endReauthentication, []);

  const emailText =
    me.email && !me.isEmailVerified
      ? fillText(dictionary.emailUnconfirmed, { email: me.email })
      : (getContact(me) ?? dictionary.noEmail);

  return (
    <PageLayout>
      <div className="stack">
        <Heading title={me.fullName} tabTitle={dictionary.accountTitle}>
          {emailText}
        </Heading>
        <Notice notice={message.notice} />
        {message.errorCode && <ErrorAlert error={new ApiError(message.errorCode)} />}
        <NameEditor me={me} onNotice={showNotice} />
      </div>
      <section>
        <h2>{dictionary.methodsTitle}</h2>
        <ul className="methods">
          {PROVIDERS.map((provider) => (
            <ProviderRow key={provider} me={me} provider={provider} onNotice={showNotice} />
          ))}
          <PasswordRow me={me} />
        </ul>
      </section>
      <SignOutButton />
      <section>
        <h2>{dictionary.deleteAccount}</h2>
        <div className="stack">
          <p className="muted">{dictionary.deleteAccountText}</p>
          <div>
            <Link className="button outline danger" to={ROUTES.accountDelete}>
              {dictionary.deleteAccount}
            </Link>
          </div>
        </div>
      </section>
    </PageLayout>
  );
}
