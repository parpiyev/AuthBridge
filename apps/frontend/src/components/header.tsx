import { ROUTES } from '@/common/router';
import { Link } from '@/components/link';
import {
  changeLanguage,
  LANGUAGES,
  type LanguageType,
  useLanguage,
  useDictionary,
} from '@/i18n/i18n';

const LANGUAGE_NAMES: Record<LanguageType, { short: string; full: string }> = {
  uz: { short: 'Oʻz', full: 'Oʻzbekcha' },
  ru: { short: 'Рус', full: 'Русский' },
  en: { short: 'Eng', full: 'English' },
};

function LanguageSwitcher() {
  const language = useLanguage();

  return (
    <div className="languages" role="group" aria-label={useDictionary().language}>
      {LANGUAGES.map((option) => (
        <button
          key={option}
          type="button"
          lang={option}
          aria-label={LANGUAGE_NAMES[option].full}
          aria-pressed={option === language}
          onClick={() => changeLanguage(option)}
        >
          {LANGUAGE_NAMES[option].short}
        </button>
      ))}
    </div>
  );
}

function Mark() {
  return (
    <svg
      width="28"
      height="28"
      viewBox="0 0 28 28"
      fill="none"
      strokeLinecap="round"
      aria-hidden="true"
    >
      <path
        d="M14 4 3 21M14 4l-6 17M14 4l6 17M14 4l11 17"
        stroke="currentColor"
        strokeWidth="1.6"
      />
      <path d="M2 21h24" stroke="currentColor" strokeWidth="2.4" />
      <path d="M14 3v22" stroke="var(--pylon)" strokeWidth="3" />
    </svg>
  );
}

export function Header() {
  return (
    <header className="top">
      <Link className="brand" to={ROUTES.home}>
        <Mark />
        AuthBridge
      </Link>
      <LanguageSwitcher />
    </header>
  );
}
