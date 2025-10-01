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
    value       INTEGER NOT NULL CHECK (value >= 0),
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

INSERT INTO scores (username, mode, value) VALUES
('alice', 'singleplayer', 1500),
('alice', 'multiplayer', 1200),
('bob', 'singleplayer', 1800),
('bob', 'multiplayer', 1600),
('charlie', 'multiplayer', 1400);

INSERT INTO dailyscores (score_id) VALUES
(1);

INSERT INTO monthlyscores (score_id) VALUES
(1),
(2),
(3),
(4),
(5);
