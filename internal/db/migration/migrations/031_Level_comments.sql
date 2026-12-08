-- Comments players leave on levels, and their thumbs up and down. A level is named by type, ID and
-- domain, as plays and scores name them: the game's own levels aren't in slots, and their IDs
-- repeat between games.
CREATE TABLE level_comments
(
    id        bigserial   PRIMARY KEY,
    domain    int         NOT NULL,
    slot_type slotType    NOT NULL,
    slot_id   bigint      NOT NULL,
    author_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    message   text        NOT NULL,
    posted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX level_comments_level ON level_comments (domain, slot_type, slot_id, posted_at DESC);

CREATE TABLE level_comment_ratings
(
    comment_id bigint   NOT NULL REFERENCES level_comments (id) ON DELETE CASCADE,
    user_id    uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    rating     smallint NOT NULL CHECK (rating IN (-1, 1)),
    PRIMARY KEY (comment_id, user_id)
);
