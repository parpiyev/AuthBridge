-- +goose Up
ALTER TABLE identities DROP CONSTRAINT identities_provider_check;
ALTER TABLE identities ADD CONSTRAINT identities_provider_check
  CHECK (provider IN ('google', 'facebook', 'telegram'));
-- E.164. Telegram gives a phone number and never an email.
ALTER TABLE identities ADD COLUMN phone text CHECK (phone ~ '^\+[0-9]{7,15}$');
ALTER TABLE identities ADD CONSTRAINT identities_telegram_has_phone
  CHECK ((provider = 'telegram') = (phone IS NOT NULL));

ALTER TABLE oauth_states DROP CONSTRAINT oauth_states_provider_check;
ALTER TABLE oauth_states ADD CONSTRAINT oauth_states_provider_check
  CHECK (provider IN ('google', 'facebook', 'telegram'));
-- pending_links stay without telegram: only an email can point to an existing account.

-- +goose Down
DELETE FROM oauth_states WHERE provider = 'telegram';
DELETE FROM identities WHERE provider = 'telegram';

ALTER TABLE oauth_states DROP CONSTRAINT oauth_states_provider_check;
ALTER TABLE oauth_states ADD CONSTRAINT oauth_states_provider_check CHECK (provider IN ('google', 'facebook'));

ALTER TABLE identities DROP COLUMN phone;
ALTER TABLE identities DROP CONSTRAINT identities_provider_check;
ALTER TABLE identities ADD CONSTRAINT identities_provider_check CHECK (provider IN ('google', 'facebook'));
