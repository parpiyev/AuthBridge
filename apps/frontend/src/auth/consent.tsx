import { ROUTES } from '@/common/router';
import { Link } from '@/components/link';
import { RichText } from '@/components/rich-text';
import { useDictionary } from '@/i18n/i18n';

// On both pages: Google, Facebook and Telegram open an account from the sign-in page too.
// The texts open in a new tab, so that a half-filled form is not lost.
export function Consent() {
  const dictionary = useDictionary();

  return (
    <p className="hint">
      <RichText
        text={dictionary.consent}
        values={{
          terms: (
            <Link to={ROUTES.terms} target="_blank">
              {dictionary.consentTerms}
            </Link>
          ),
          privacy: (
            <Link to={ROUTES.privacy} target="_blank">
              {dictionary.consentPrivacy}
            </Link>
          ),
        }}
      />
    </p>
  );
}
