import { getAuthorizationUrl, type OauthIntentType, type ProviderType } from '@/common/api';
import { PROVIDER_NAMES, ProviderLogo, PROVIDERS } from '@/components/icons';
import { fillText } from '@/i18n/fill-text';
import { useDictionary } from '@/i18n/i18n';

type ProviderButtonsPropsType = {
  providers?: ProviderType[];
  // The button text, with {provider} in it.
  text?: string;
  intent?: OauthIntentType;
};

export function ProviderButtons({ providers = PROVIDERS, text, intent }: ProviderButtonsPropsType) {
  const { continueWith } = useDictionary();

  return (
    <div className="providers">
      {providers.map((provider) => (
        <a key={provider} className="button outline" href={getAuthorizationUrl(provider, intent)}>
          <ProviderLogo provider={provider} />
          {fillText(text ?? continueWith, { provider: PROVIDER_NAMES[provider] })}
        </a>
      ))}
    </div>
  );
}
