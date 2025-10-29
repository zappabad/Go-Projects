
-- Enable FK enforcement (off by default in SQLite)
PRAGMA foreign_keys = ON;

-- SQLite
DROP TABLE IF EXISTS album;

-- Create the table
CREATE TABLE album (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title VARCHAR(128) NOT NULL,
  artist VARCHAR(255) NOT NULL,
  price DECIMAL(5,2) NOT NULL
);

-- Insert data
INSERT INTO album (title, artist, price) VALUES
  ('Blue Train', 'John Coltrane', 56.99),
  ('Giant Steps', 'John Coltrane', 63.99),
  ('Jeru', 'Gerry Mulligan', 17.99),
  ('Sarah Vaughan', 'Sarah Vaughan', 34.98);
  
-- USERS: stores username and a SHA-256 hash (hex string) of the password
CREATE TABLE IF NOT EXISTS users (
  user_id       INTEGER PRIMARY KEY,
  username      TEXT    NOT NULL UNIQUE,
  -- 64 hex chars (256 bits) – store only the hash; do hashing in your app
  password_hash TEXT    NOT NULL
                CHECK (length(password_hash) = 64
                       AND password_hash GLOB '[0-9a-fA-F]*'),
  created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

-- GAMES: autoincrement id as requested
CREATE TABLE IF NOT EXISTS games (
  game_id     INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT,                 -- optional: game title/name
  created_by  INTEGER               -- optional: who created it
               REFERENCES users(user_id)
               ON DELETE SET NULL
               ON UPDATE CASCADE,
  created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

-- Many-to-many: which players are in which games
CREATE TABLE IF NOT EXISTS game_players (
  game_id    INTEGER NOT NULL
             REFERENCES games(game_id)
             ON DELETE CASCADE
             ON UPDATE CASCADE,
  user_id    INTEGER NOT NULL
             REFERENCES users(user_id)
             ON DELETE CASCADE
             ON UPDATE CASCADE,
  joined_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  PRIMARY KEY (game_id, user_id)
);

-- GAME ACTIONS: every action taken by a player in a game
-- action_data uses JSON1 validation; remove the CHECK(...) if your SQLite lacks JSON1.
CREATE TABLE IF NOT EXISTS game_actions (
  action_id    INTEGER PRIMARY KEY AUTOINCREMENT,
  game_id      INTEGER NOT NULL
               REFERENCES games(game_id)
               ON DELETE CASCADE
               ON UPDATE CASCADE,
  user_id      INTEGER NOT NULL
               REFERENCES users(user_id)
               ON DELETE CASCADE
               ON UPDATE CASCADE,
  action_type  TEXT,                        -- optional categorization, e.g., "move", "attack"
  action_data  TEXT    NOT NULL
               CHECK (json_valid(action_data)),  -- requires JSON1
  created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

-- Helpful indexes for common queries:
CREATE INDEX IF NOT EXISTS idx_game_players_user ON game_players(user_id);
CREATE INDEX IF NOT EXISTS idx_actions_game_time ON game_actions(game_id, created_at);
CREATE INDEX IF NOT EXISTS idx_actions_user_time ON game_actions(user_id, created_at);
