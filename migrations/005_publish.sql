-- Single-owner sandbox approval is recorded separately from an independent review.
ALTER TABLE packages
 ADD COLUMN sandbox_approved_by text CHECK (sandbox_approved_by IS NULL OR
   (sandbox_approved_by='owner' AND uploader='owner' AND approver IS NULL AND status='approved')),
 ADD COLUMN title text NOT NULL DEFAULT '',
 ADD COLUMN category text NOT NULL DEFAULT 'Instant',
 ADD COLUMN cover bytea CHECK (octet_length(cover)<=524288);
CREATE INDEX packages_by_game ON packages(game,created_at DESC);
