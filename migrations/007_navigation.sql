-- Operators explicitly register complete return URLs and an optional iframe parent.
ALTER TABLE operators
 ADD COLUMN lobby_urls text[] NOT NULL DEFAULT '{}',
 ADD COLUMN embed_origin text NOT NULL DEFAULT '';
ALTER TABLE game_sessions
 ADD COLUMN lobby_url text NOT NULL DEFAULT '',
 ADD COLUMN embed_origin text NOT NULL DEFAULT '';
