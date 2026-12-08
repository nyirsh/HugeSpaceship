-- The friends and blocked players each player's game reports, for matchmaking to use

CREATE TYPE np_relation AS ENUM (
    'friend',
    'blocked'
    );

CREATE TABLE user_np_relations
(
    user_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    relation np_relation NOT NULL,
    username text        NOT NULL, -- the other player's PSN or RPCN name; they may not play here
    PRIMARY KEY (user_id, relation, username)
);
