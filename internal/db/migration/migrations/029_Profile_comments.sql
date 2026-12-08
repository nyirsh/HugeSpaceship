-- Comments players leave on each other's profiles, and their thumbs up and down
CREATE TABLE profile_comments
(
    id         bigserial   PRIMARY KEY,
    profile_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    author_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    message    text        NOT NULL,
    posted_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX profile_comments_profile ON profile_comments (profile_id, posted_at DESC);

CREATE TABLE profile_comment_ratings
(
    comment_id bigint   NOT NULL REFERENCES profile_comments (id) ON DELETE CASCADE,
    user_id    uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    rating     smallint NOT NULL CHECK (rating IN (-1, 1)),
    PRIMARY KEY (comment_id, user_id)
);
