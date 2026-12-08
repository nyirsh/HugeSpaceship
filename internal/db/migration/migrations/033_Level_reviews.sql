-- Reviews players write of published levels, one per player and level, and the thumbs up and down
-- other players give them. A review the level's creator deleted is kept and marked, as the game
-- shows it as deleted.
CREATE TABLE reviews
(
    id         bigserial   PRIMARY KEY,
    slot_id    int         NOT NULL REFERENCES slots (id) ON DELETE CASCADE,
    author_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    message    text        NOT NULL,
    labels     text[]      NOT NULL DEFAULT '{}',
    posted_at  timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_by text        CHECK (deleted_by IN ('moderator', 'level_author')),
    UNIQUE (slot_id, author_id)
);
CREATE INDEX reviews_author ON reviews (author_id, posted_at DESC);

CREATE TABLE review_ratings
(
    review_id bigint   NOT NULL REFERENCES reviews (id) ON DELETE CASCADE,
    user_id   uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    rating    smallint NOT NULL CHECK (rating IN (-1, 1)),
    PRIMARY KEY (review_id, user_id)
);
