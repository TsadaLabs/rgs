ALTER TABLE catalog_heads ADD COLUMN studios jsonb NOT NULL DEFAULT '{}';
ALTER TABLE catalog_pages ADD COLUMN resource text NOT NULL DEFAULT 'games';
