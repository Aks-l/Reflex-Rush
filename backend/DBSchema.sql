-- USERS
CREATE TABLE IF NOT EXISTS users (
    id              BIGSERIAL PRIMARY KEY,
    email           TEXT UNIQUE,
    username        TEXT UNIQUE,
    display_name    TEXT,
    country_code    CHAR(2),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS login_details (
    user_id         BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    password_hash   TEXT NOT NULL, -- store Argon2id/BCrypt hash, never plaintext
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE INDEX country_index ON users(country_code); --Index to speed up search by country

-- SCORES
CREATE TABLE IF NOT EXISTS scores (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mode        TEXT NOT NULL DEFAULT 'singleplayer',
    value       INTEGER NOT NULL CHECK (value >= 0),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS dailyscores (
    score_id BIGSERIAL PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS monthlyscores (
    score_id BIGSERIAL PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS yearlyscores (
    score_id BIGSERIAL PRIMARY KEY
);

-- Score indexes
CREATE INDEX IF NOT EXISTS mode_scores_index ON scores (mode, value DESC); --Index for mode leaderboards
CREATE INDEX IF NOT EXISTS mode_user_score_index ON scores (mode, user_id, value DESC); --Index for user scores by mode

-- Populate with some initial data
INSERT INTO users (email, username, display_name, country_code) VALUES
('alice@example.com', 'alice', 'Alice', 'US'),
('bob@example.com', 'bob', 'Bob555', 'NO'),
('charlie@example.com', 'charlie', 'Charlie_123', 'US');

INSERT INTO scores (user_id, mode, value) VALUES
(1, 'singleplayer', 1500),
(1, 'multiplayer', 1200),
(2, 'singleplayer', 1800),
(3, 'multiplayer', 1600),
(2, 'multiplayer', 1400);

INSERT INTO dailyscores (score_id) VALUES
(1);

INSERT INTO monthlyscores (score_id) VALUES
(1),
(2),
(3),
(4),
(5);
