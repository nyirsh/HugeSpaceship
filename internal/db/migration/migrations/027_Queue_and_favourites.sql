-- Hearted levels already live in hearts: keep one heart per player and level, so hearting twice is
-- a no-op
DELETE FROM hearts AS a USING hearts AS b
WHERE a.ctid < b.ctid AND a.slot_id = b.slot_id AND a.owner = b.owner;
DELETE FROM hearts WHERE slot_id IS NULL OR owner IS NULL;
CREATE UNIQUE INDEX hearts_slot_owner ON hearts (owner, slot_id);

-- The levels each player has queued to play later (the game calls the queue lolcatftw)
CREATE TABLE queued_slots
(
    user_id  uuid      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    slot_id  int       NOT NULL REFERENCES slots (id) ON DELETE CASCADE,
    added_at timestamp NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, slot_id)
);

-- The players each player has hearted
CREATE TABLE favourite_users
(
    user_id   uuid      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    target_id uuid      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    added_at  timestamp NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, target_id)
);
CREATE INDEX favourite_users_target ON favourite_users (target_id);
