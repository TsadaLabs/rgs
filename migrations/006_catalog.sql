-- The last catalog observed by each operator, including withdrawn cards.
CREATE TABLE catalog_heads (
    operator text PRIMARY KEY REFERENCES operators ON DELETE CASCADE,
    as_of timestamptz NOT NULL,
    cards jsonb NOT NULL DEFAULT '{}'
);

-- Each cursor refers to exactly one immutable page and the original filters.
CREATE TABLE catalog_pages (
    cursor_id text PRIMARY KEY,
    operator text NOT NULL REFERENCES operators ON DELETE CASCADE,
    page_size integer NOT NULL,
    updated_after timestamptz,
    body jsonb NOT NULL,
    expires timestamptz NOT NULL DEFAULT now() + interval '15 minutes'
);
CREATE INDEX catalog_pages_gc ON catalog_pages (expires);
