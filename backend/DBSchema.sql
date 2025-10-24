-- USERS
CREATE TABLE IF NOT EXISTS users (
    id              BIGSERIAL PRIMARY KEY,
    email           TEXT UNIQUE,
    username        TEXT UNIQUE,
    display_name    TEXT,
    country_code    CHAR(2),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS friends (
    username     TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    friendname   TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (username, friendname)
);


CREATE TABLE IF NOT EXISTS login_details (
    username        TEXT PRIMARY KEY REFERENCES users(username) ON DELETE CASCADE,
    password_hash   TEXT NOT NULL, -- store Argon2id/BCrypt hash, never plaintext
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE INDEX country_index ON users(country_code); --Index to speed up search by country

-- SCORES
CREATE TABLE IF NOT EXISTS scores (
    id          BIGSERIAL PRIMARY KEY,
    username    TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    mode        TEXT NOT NULL DEFAULT 'singleplayer',
    value       REAL NOT NULL CHECK (value >= 0),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS dailyscores (
    score_id BIGSERIAL PRIMARY KEY REFERENCES scores(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS monthlyscores (
    score_id BIGSERIAL PRIMARY KEY REFERENCES scores(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS yearlyscores (
    score_id BIGSERIAL PRIMARY KEY REFERENCES scores(id) ON DELETE CASCADE
);

-- Score indexes
CREATE INDEX IF NOT EXISTS mode_scores_index ON scores (mode, value DESC); --Index for mode leaderboards
CREATE INDEX IF NOT EXISTS mode_user_score_index ON scores (mode, username, value DESC); --Index for user scores by mode

-- Populate with some initial data
INSERT INTO users (email, username, display_name, country_code) VALUES
('alice@example.com', 'alice', 'Alice', 'US'),
('bob@example.com', 'bob', 'Bob555', 'NO'),
('charlie@example.com', 'charlie', 'Charlie_123', 'US');

INSERT INTO friends (username, friendname)
SELECT u1.username, u2.username
FROM users u1
CROSS JOIN users u2
WHERE (u1.username = 'alice' AND u2.username = 'charlie')
   OR (u1.username = 'charlie' AND u2.username = 'alice');


INSERT INTO scores (username, mode, value) VALUES
('alice', 'singleplayer', 1500.60),
('alice', 'multiplayer', 1200.50),
('alice', 'custom', 120.50),
('alice', 'custom', 125.50),
('bob', 'singleplayer', 1800.60),
('bob', 'multiplayer', 1600.50),
('bob', 'custom', 123.50),
('bob', 'singleplayer', 160.50),
('charlie', 'multiplayer', 1400.50),
('charlie', 'singleplayer', 1500.60);


-- MATCHMAKING
CREATE TABLE IF NOT EXISTS matchmaking_queue (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    queued_at   TIMESTAMPTZ NOT NULL DEFAULT now()
    --mode      TEXT NOT NULL DEFAULT '1v1',
);

CREATE INDEX IF NOT EXISTS queued_at_index ON matchmaking_queue(queued_at);

CREATE TABLE IF NOT EXISTS matches (
    id          BIGSERIAL PRIMARY KEY,
    player1_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    player2_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seed        BIGINT NOT NULL,
    winner_id   BIGINT REFERENCES users(id) ON DELETE SET NULL
);

INSERT INTO dailyscores (score_id) VALUES
(1),
(2),
(3),
(4),
(5),
(6),
(7),
(8),
(9),
(10);

INSERT INTO monthlyscores (score_id) VALUES
(1),
(2),
(3),
(4),
(5),
(6);

INSERT INTO yearlyscores (score_id) VALUES
(1),
(2),
(3),
(4);

