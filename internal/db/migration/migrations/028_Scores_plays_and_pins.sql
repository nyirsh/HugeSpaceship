-- Scores: each player's best on a level, per scoreboard type. Developer (story) levels have no row
-- in slots and their IDs repeat between games, so a score names its level by type, ID and domain.
ALTER TABLE scoreboard DROP CONSTRAINT scoreboard_slot_id_fkey;
ALTER TABLE scoreboard ADD COLUMN slot_type slotType NOT NULL DEFAULT 'user';
ALTER TABLE scoreboard ADD COLUMN domain int NOT NULL DEFAULT 0;
UPDATE scoreboard AS sc SET domain = s.domain FROM slots AS s WHERE s.id = sc.slot_id;
DELETE FROM scoreboard AS a USING scoreboard AS b
WHERE a.slot_id = b.slot_id AND a.type = b.type AND a.main_player = b.main_player
  AND (a.score < b.score OR (a.score = b.score AND a.ctid < b.ctid));
CREATE UNIQUE INDEX scoreboard_best ON scoreboard (domain, slot_type, slot_id, type, main_player);
CREATE INDEX scoreboard_ranking ON scoreboard (domain, slot_type, slot_id, type, score DESC);

-- Each time a player starts a level
CREATE TABLE plays
(
    domain    int         NOT NULL,
    slot_type slotType    NOT NULL,
    slot_id   int         NOT NULL,
    user_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    played_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX plays_slot ON plays (domain, slot_type, slot_id, user_id);

-- Pin progress: a value per pin that only goes up. The game sends progress and awards separately,
-- but they're the same values for the same pins, so one is kept, as Refresh does.
CREATE TABLE user_pins
(
    user_id uuid   NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    pin_id  bigint NOT NULL,
    value   bigint NOT NULL,
    PRIMARY KEY (user_id, pin_id)
);
-- The up to three pins a player shows on their profile, in order
ALTER TABLE users ADD COLUMN profile_pins bigint[] NOT NULL DEFAULT '{}';
