-- What a player may do beyond playing. Admins pick levels for Team Picks.
CREATE TYPE user_role AS ENUM ('player', 'admin');
ALTER TABLE users ADD COLUMN role user_role NOT NULL DEFAULT 'player';

-- Tokens a player sends to the web API, as "Authorization: Bearer <token>". Only a SHA-256 hash of
-- each is kept, so the database doesn't hold usable tokens.
CREATE TABLE api_tokens
(
    token_hash   bytea       PRIMARY KEY,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);
CREATE INDEX api_tokens_user ON api_tokens (user_id);

-- Team Picks: levels an admin picked, newest pick first, and who picked them
ALTER TABLE slots ADD COLUMN team_picked_at timestamptz;
ALTER TABLE slots ADD COLUMN team_picked_by uuid REFERENCES users (id) ON DELETE SET NULL;
CREATE INDEX slots_team_picked ON slots (domain, team_picked_at DESC) WHERE team_picked_at IS NOT NULL;
