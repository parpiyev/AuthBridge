-- +goose Up
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  full_name text,
  email text,
  email_verified_at timestamptz,
  password_hash text,
  is_deleted boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT users_verified_has_email CHECK (email_verified_at IS NULL OR email IS NOT NULL),
  CONSTRAINT users_password_needs_verified_email CHECK (password_hash IS NULL OR email_verified_at IS NOT NULL),
  -- Deleting an account clears its personal data.
  CONSTRAINT users_deleted_is_anonymous CHECK (
    CASE WHEN is_deleted
      THEN full_name IS NULL AND email IS NULL AND email_verified_at IS NULL AND password_hash IS NULL
      ELSE full_name IS NOT NULL
    END
  )
);
-- Unconfirmed emails (Facebook) may repeat: they prove nothing about who owns them.
CREATE UNIQUE INDEX users_verified_email_key ON users (lower(email))
  WHERE email_verified_at IS NOT NULL AND NOT is_deleted;

CREATE TABLE identities (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id uuid NOT NULL REFERENCES users (id),
  provider text NOT NULL CHECK (provider IN ('google', 'facebook')),
  provider_user_id text NOT NULL,
  email text,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider, provider_user_id),
  UNIQUE (user_id, provider)
);

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id uuid NOT NULL REFERENCES users (id),
  token_hash bytea NOT NULL UNIQUE,
  user_agent text NOT NULL,
  ip inet NOT NULL,
  authenticated_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- A sign-up by email that is not confirmed yet. code_hash is NULL when the email already has an
-- account: the row looks the same from outside, but no code fits it.
CREATE TABLE signups (
  id uuid PRIMARY KEY DEFAULT uuidv4(),
  email text NOT NULL,
  full_name text NOT NULL,
  password_hash text NOT NULL,
  code_hash bytea,
  attempts integer NOT NULL DEFAULT 0,
  code_sent_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);

CREATE TABLE email_verifications (
  id uuid PRIMARY KEY DEFAULT uuidv4(),
  user_id uuid NOT NULL REFERENCES users (id),
  email text NOT NULL,
  code_hash bytea,
  attempts integer NOT NULL DEFAULT 0,
  code_sent_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);
CREATE INDEX email_verifications_user_id_idx ON email_verifications (user_id);

CREATE TABLE password_resets (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id uuid NOT NULL REFERENCES users (id),
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL
);
CREATE INDEX password_resets_user_id_idx ON password_resets (user_id);

CREATE TABLE oauth_states (
  state_hash bytea PRIMARY KEY,
  provider text NOT NULL CHECK (provider IN ('google', 'facebook')),
  code_verifier text,
  nonce text,
  -- Set when a signed-in person connects a provider.
  link_user_id uuid REFERENCES users (id),
  expires_at timestamptz NOT NULL
);

-- A provider account waiting for the owner of the existing account to sign in.
CREATE TABLE pending_links (
  token_hash bytea PRIMARY KEY,
  user_id uuid NOT NULL REFERENCES users (id),
  provider text NOT NULL CHECK (provider IN ('google', 'facebook')),
  provider_user_id text NOT NULL,
  email text NOT NULL,
  expires_at timestamptz NOT NULL
);

-- One row per counted attempt; limits are counted over a time window.
CREATE TABLE rate_limit_hits (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  action text NOT NULL,
  -- SHA-256 of what is limited: an email with an IP, an IP, an email.
  key_hash bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX rate_limit_hits_lookup_idx ON rate_limit_hits (action, key_hash, created_at);

CREATE TABLE auth_events (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id uuid REFERENCES users (id),
  type text NOT NULL,
  ip inet NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX auth_events_created_at_idx ON auth_events (created_at);

-- +goose Down
DROP TABLE auth_events, rate_limit_hits, pending_links, oauth_states, password_resets,
  email_verifications, signups, sessions, identities, users;
