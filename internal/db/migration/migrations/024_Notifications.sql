-- Notifications for players, shown in game (and later on the website), see #51

CREATE TYPE notification_severity AS ENUM (
    'info',
    'warning',
    'moderation'
    );

CREATE TABLE notifications
(
    id         bigserial PRIMARY KEY,
    user_id    uuid REFERENCES users (id) ON DELETE CASCADE, -- NULL: a global notification, for every player
    severity   notification_severity NOT NULL DEFAULT 'info',
    text       text                  NOT NULL CHECK (text <> ''),
    created_at timestamptz           NOT NULL DEFAULT now(),
    expires_at timestamptz                                   -- NULL: never expires
);

CREATE INDEX notifications_user_id_idx ON notifications (user_id);

-- Which player has been sent which notification in game, so each is sent only once
CREATE TABLE notification_deliveries
(
    notification_id bigint      NOT NULL REFERENCES notifications (id) ON DELETE CASCADE,
    user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    delivered_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (notification_id, user_id)
);
