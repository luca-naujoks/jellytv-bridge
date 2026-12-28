-- Der MigrationManager verwaltet die Transaktion.
-- Fremdschlüssel auf der Verbindung vor Transaktionsbeginn aktivieren.

-- Der Spaltenname verhindert bei erneuter Ausführung eine zweite Umstellung.
ALTER TABLE channels
    RENAME COLUMN id TO login_name;

CREATE TABLE channels_new
(
    id         TEXT NOT NULL PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    login_name TEXT NOT NULL,
    name       TEXT NOT NULL,
    language   TEXT,
    provider   TEXT,
    icon_url   TEXT
);

-- Der Standardwert erzeugt pro Kanal genau eine neue ID.
INSERT INTO channels_new (login_name, name, language, provider, icon_url)
SELECT login_name, name, language, provider, icon_url
FROM channels;

CREATE TABLE channel_leagues_new
(
    channel_id TEXT NOT NULL,
    league_id  TEXT NOT NULL,
    PRIMARY KEY (channel_id, league_id),
    FOREIGN KEY (channel_id) REFERENCES channels_new (id) ON DELETE CASCADE,
    FOREIGN KEY (league_id) REFERENCES leagues (id) ON DELETE CASCADE
);

-- Bei einer fehlenden Zuordnung bricht NOT NULL den Import ab.
INSERT INTO channel_leagues_new (channel_id, league_id)
SELECT (SELECT c.id FROM channels_new AS c WHERE c.login_name = cl.channel_id),
       cl.league_id
FROM channel_leagues AS cl;

DROP TABLE channel_leagues;
DROP TABLE channels;
ALTER TABLE channels_new
    RENAME TO channels;
ALTER TABLE channel_leagues_new
    RENAME TO channel_leagues;
