-- Run with psql -v operator=... -v lobby=... -v parent=... -v games=game-a,game-b
-- Explicit snapshot of selected public test releases. Re-run to update or withdraw.
\set ON_ERROR_STOP on
BEGIN;
CREATE TEMP TABLE partner(op text CHECK(op ~ '^[a-z][a-z0-9-]{1,39}$' AND op <> 'local'), games text[]) ON COMMIT DROP;
INSERT INTO partner VALUES (:'operator',string_to_array(:'games',','));
INSERT INTO operators(id,lobby_urls,embed_origin)
 SELECT op, ARRAY[:'lobby'], :'parent' FROM partner
 ON CONFLICT(id) DO UPDATE SET lobby_urls=excluded.lobby_urls,embed_origin=excluded.embed_origin;
DO $$
BEGIN
 IF EXISTS(SELECT FROM sandbox_wallets JOIN partner ON operator=op) OR EXISTS (
 SELECT FROM partner,unnest(games) g WHERE NOT EXISTS (
 SELECT FROM assignments a JOIN packages p ON p.digest=a.digest JOIN operators o ON o.id=a.operator
 WHERE a.operator='local' AND a.game=g AND a.enabled AND o.enabled AND p.status='approved')) THEN
 RAISE EXCEPTION 'Choose a separate operator and published sandbox games';
 END IF;
END $$;
UPDATE assignments SET enabled=false FROM partner WHERE operator=op AND NOT(game=ANY(games));
INSERT INTO assignments(operator,game,digest,currency,countries,min_units,max_units)
 SELECT op,game,digest,currency,countries,min_units,max_units FROM assignments,partner
 WHERE operator='local' AND enabled AND game=ANY(games)
 ON CONFLICT(operator,game) DO UPDATE SET enabled=true,digest=excluded.digest,currency=excluded.currency,
 countries=excluded.countries,min_units=excluded.min_units,max_units=excluded.max_units;
COMMIT;
