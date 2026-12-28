-- +goose Up
-- States live for 10 minutes, so the unfinished ones are simply dropped.
DELETE FROM oauth_states;

ALTER TABLE oauth_states RENAME COLUMN link_user_id TO user_id;
ALTER TABLE oauth_states ADD COLUMN intent text NOT NULL
  CHECK (intent IN ('signin', 'link', 'reauthenticate', 'confirm-link'));
-- Every intent but signin is bound to one account.
ALTER TABLE oauth_states ADD CHECK ((intent = 'signin') = (user_id IS NULL));

-- +goose Down
DELETE FROM oauth_states;

ALTER TABLE oauth_states DROP COLUMN intent;
ALTER TABLE oauth_states RENAME COLUMN user_id TO link_user_id;
