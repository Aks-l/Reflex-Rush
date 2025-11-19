CREATE TYPE game_mode AS ENUM ('casual', 'versus');

-- USERS
CREATE TABLE IF NOT EXISTS users (
    id              BIGSERIAL PRIMARY KEY,
    email           TEXT UNIQUE,
    username        TEXT UNIQUE,
    display_name    TEXT,
    country_code    CHAR(2),
    is_admin        BOOLEAN NOT NULL DEFAULT false,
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

-- AUTHENTICATION TOKENS (authmodule)
CREATE TABLE IF NOT EXISTS refresh_tokens (
    token           VARCHAR(255) PRIMARY KEY,
    username        TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_refresh_expires ON refresh_tokens(expires_at);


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
('charlie@example.com', 'charlie', 'Charlie_123', 'US'),
('diana@example.com', 'diana', 'Diana', 'GB'),
('erik@example.com', 'erik', 'Erik99', 'SE'),
('frank@example.com', 'frank', 'Franky', 'DE'),
('grace@example.com', 'grace', 'Grace_Hopper', 'US'),
('hans@example.com', 'hans', 'Hans', 'NO'),
('isabella@example.com', 'isabella', 'Isabella22', 'IT'),
('jack@example.com', 'jack', 'JackTheDev', 'CA'),
('kate@example.com', 'kate', 'Kate_L', 'AU'),
('li@example.com', 'li', 'Li Zhang', 'CN'),
('maria@example.com', 'maria', 'MariaG', 'ES'),
('nina@example.com', 'nina', 'Nina_01', 'PL'),
('oliver@example.com', 'oliver', 'Oli', 'GB'),
('peter@example.com', 'peter', 'Peter_P', 'US'),
('quinn@example.com', 'quinn', 'Quinnie', 'IE'),
('ravi@example.com', 'ravi', 'Ravi Kumar', 'IN'),
('sofia@example.com', 'sofia', 'Sofia_B', 'PT'),
('tom@example.com', 'tom', 'Tommy', 'US'),
('uma@example.com', 'uma', 'Uma', 'BR'),
('victor@example.com', 'victor', 'Victor_V', 'MX'),
('wen@example.com', 'wen', 'Wen Li', 'CN'),
('yasmin@example.com', 'yasmin', 'Yasmin', 'EG'),
('zoe@example.com', 'zoe', 'ZoeCat', 'NZ');


INSERT INTO friends (username, friendname)
SELECT u1.username, u2.username
FROM users u1
CROSS JOIN users u2
WHERE
    -- Alice's friends
    (u1.username = 'alice' AND u2.username IN ('charlie', 'bob', 'grace', 'kate')) OR
    (u1.username IN ('charlie', 'bob', 'grace', 'kate') AND u2.username = 'alice') OR

    -- Charlie's friends
    (u1.username = 'charlie' AND u2.username IN ('alice', 'bob', 'erik', 'maria')) OR
    (u1.username IN ('alice', 'bob', 'erik', 'maria') AND u2.username = 'charlie') OR

 
    (u1.username = 'bob' AND u2.username IN ('erik', 'grace')) OR
    (u1.username IN ('erik', 'grace') AND u2.username = 'bob') OR

    (u1.username = 'grace' AND u2.username IN ('kate', 'maria')) OR
    (u1.username IN ('kate', 'maria') AND u2.username = 'grace');



INSERT INTO scores (username, mode, value) VALUES
('alice', 'singleplayer', 150.60),
('alice', 'multiplayer', 120.50),
('alice', 'custom', 125.50),

('bob', 'singleplayer', 180.60),
('bob', 'multiplayer', 160.50),
('bob', 'custom', 123.50),
('bob', 'singleplayer', 160.50),

('charlie', 'multiplayer', 140.50),
('charlie', 'singleplayer', 150.60),

('diana', 'singleplayer', 145.75),
('diana', 'multiplayer', 132.40),

('erik', 'multiplayer', 189.20),
('erik', 'custom', 74.55),

('frank', 'singleplayer', 98.30),
('frank', 'custom', 120.10),

('grace', 'multiplayer', 156.80),
('grace', 'custom', 112.25),

('hans', 'singleplayer', 135.90),
('hans', 'multiplayer', 88.40),

('isabella', 'singleplayer', 178.65),
('isabella', 'custom', 93.70),

('jack', 'multiplayer', 164.55),
('jack', 'custom', 102.30),

('kate', 'singleplayer', 190.20),
('kate', 'multiplayer', 141.75),

('li', 'custom', 77.40),
('li', 'singleplayer', 98.25),

('maria', 'multiplayer', 166.10),
('maria', 'custom', 123.55),

('nina', 'singleplayer', 108.80),
('nina', 'multiplayer', 121.45),

('oliver', 'custom', 175.60),
('oliver', 'singleplayer', 144.35),

('peter', 'multiplayer', 182.10),
('peter', 'singleplayer', 129.70),

('quinn', 'custom', 117.20),
('quinn', 'multiplayer', 160.80),

('ravi', 'singleplayer', 173.40),
('ravi', 'custom', 94.55),

('sofia', 'multiplayer', 138.25),
('sofia', 'custom', 121.70),

('tom', 'singleplayer', 199.90),
('tom', 'custom', 143.10),

('uma', 'multiplayer', 177.25),
('uma', 'singleplayer', 133.60),

('victor', 'custom', 128.45),
('victor', 'multiplayer', 162.30),

('wen', 'singleplayer', 110.25),
('wen', 'multiplayer', 97.80),

('yasmin', 'custom', 151.60),
('yasmin', 'singleplayer', 86.45),

('zoe', 'multiplayer', 180.15),
('zoe', 'custom', 142.70);



-- MATCHMAKING
CREATE TABLE IF NOT EXISTS matchmaking_queue (
    id          BIGSERIAL PRIMARY KEY,
    username    TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    queued_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    game_mode   game_mode NOT NULL
);

CREATE INDEX IF NOT EXISTS queued_at_index ON matchmaking_queue(queued_at);

CREATE TABLE IF NOT EXISTS matches (
    id                BIGSERIAL PRIMARY KEY,
    player1_username  TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    player2_username  TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    seed              BIGINT NOT NULL,
    game_mode         game_mode NOT NULL,
    date_added        TIMESTAMPTZ NOT NULL DEFAULT now(),
    winner_username   TEXT REFERENCES users(username) ON DELETE SET NULL
);

-- Insert matches between alice and charlie
INSERT INTO matches (player1_username, player2_username, seed, game_mode, date_added, winner_username) VALUES
('alice', 'charlie', 123456, 'versus', now() - INTERVAL '10 days', 'alice'),  -- Alice wins
('charlie', 'alice', 234567, 'versus', now() - INTERVAL '9 days', 'charlie'),   -- Charlie wins
('alice', 'charlie', 345678, 'casual', now() - INTERVAL '8 days', 'alice'),   -- Alice wins
('alice', 'charlie', 456789, 'versus', now() - INTERVAL '7 days', 'charlie'),   -- Charlie wins
('charlie', 'alice', 567890, 'casual', now() - INTERVAL '6 days', 'alice'),   -- Alice wins
('alice', 'charlie', 678901, 'versus', now() - INTERVAL '5 days', NULL),-- Draw
('charlie', 'alice', 789012, 'casual', now() - INTERVAL '4 days', 'charlie'),   -- Charlie wins
('alice', 'charlie', 890123, 'versus', now() - INTERVAL '3 days', 'alice'),   -- Alice wins
('charlie', 'alice', 901234, 'casual', now() - INTERVAL '2 days', 'alice'),   -- Alice wins
('alice', 'charlie', 112345, 'versus', now() - INTERVAL '1 day', 'charlie'),    -- Charlie wins
('charlie', 'alice', 223456, 'casual', now() - INTERVAL '12 hours', 'alice'), -- Alice wins
('alice', 'charlie', 334567, 'versus', now() - INTERVAL '6 hours', 'charlie');  -- Charlie wins

-- Insert multiplayer scores above
INSERT INTO scores (username, mode, value, recorded_at) VALUES

('alice', 'multiplayer', 185.30, now() - INTERVAL '10 days'),
('charlie', 'multiplayer', 142.75, now() - INTERVAL '10 days'),

('charlie', 'multiplayer', 178.50, now() - INTERVAL '9 days'),
('alice', 'multiplayer', 155.20, now() - INTERVAL '9 days'),

('alice', 'multiplayer', 192.80, now() - INTERVAL '8 days'),
('charlie', 'multiplayer', 168.40, now() - INTERVAL '8 days'),

('charlie', 'multiplayer', 195.60, now() - INTERVAL '7 days'),
('alice', 'multiplayer', 172.30, now() - INTERVAL '7 days'),

('alice', 'multiplayer', 201.50, now() - INTERVAL '6 days'),
('charlie', 'multiplayer', 188.90, now() - INTERVAL '6 days'),

('alice', 'multiplayer', 175.75, now() - INTERVAL '5 days'),
('charlie', 'multiplayer', 175.75, now() - INTERVAL '5 days'),

('charlie', 'multiplayer', 189.25, now() - INTERVAL '4 days'),
('alice', 'multiplayer', 163.80, now() - INTERVAL '4 days'),

('alice', 'multiplayer', 198.40, now() - INTERVAL '3 days'),
('charlie', 'multiplayer', 177.55, now() - INTERVAL '3 days'),

('alice', 'multiplayer', 205.90, now() - INTERVAL '2 days'),
('charlie', 'multiplayer', 191.20, now() - INTERVAL '2 days'),

('charlie', 'multiplayer', 202.15, now() - INTERVAL '1 day'),
('alice', 'multiplayer', 187.60, now() - INTERVAL '1 day'),

('alice', 'multiplayer', 210.30, now() - INTERVAL '12 hours'),
('charlie', 'multiplayer', 195.45, now() - INTERVAL '12 hours'),

('charlie', 'multiplayer', 215.80, now() - INTERVAL '6 hours'),
('alice', 'multiplayer', 203.20, now() - INTERVAL '6 hours');

INSERT INTO dailyscores (score_id) VALUES
(50),
(51),
(52),
(53);

INSERT INTO monthlyscores (score_id) VALUES
(24),
(25),
(26),
(27),
(28),
(29),
(30),
(31),
(32),
(33),
(34),
(35),
(36),
(37),
(38),
(39),
(40),
(41),
(42),
(43),
(44),
(45),
(46),
(47),
(48),
(49),
(50),
(51),
(52),
(53);

INSERT INTO yearlyscores (score_id) VALUES
(1),
(2),
(3),
(4),
(5),
(6),
(7),
(8),
(9),
(10),
(11),
(12),
(13),
(14),
(15),
(16),
(17),
(18),
(19),
(20),
(21),
(22),
(23),
(24),
(25),
(26),
(27),
(28),
(29),
(30),
(31),
(32),
(33),
(34),
(35),
(36),
(37),
(38),
(39),
(40),
(41),
(42),
(43),
(44),
(45),
(46),
(47),
(48),
(49),
(50),
(51),
(52),
(53);
