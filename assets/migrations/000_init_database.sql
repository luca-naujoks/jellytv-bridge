CREATE TABLE IF NOT EXISTS channels
(
    id       TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    language TEXT,
    provider TEXT,
    icon_url TEXT
);

CREATE TABLE IF NOT EXISTS channel_leagues
(
    channel_id TEXT NOT NULL,
    league_id  TEXT NOT NULL,

    PRIMARY KEY (channel_id, league_id),

    FOREIGN KEY (channel_id) REFERENCES channels (id) ON DELETE CASCADE,
    FOREIGN KEY (league_id) REFERENCES leagues (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS leagues
(
    id     TEXT PRIMARY KEY,
    slug   TEXT,
    name   TEXT,
    region TEXT,
    image  TEXT
);