CREATE TABLE studios (id text PRIMARY KEY, title text NOT NULL);
CREATE TABLE members (studio text REFERENCES studios, actor text NOT NULL, PRIMARY KEY(studio,actor));
INSERT INTO studios VALUES ('orchard','Orchard Lab');
INSERT INTO members VALUES ('orchard','artist');
CREATE TABLE studio_games(game text PRIMARY KEY REFERENCES games,studio text NOT NULL REFERENCES studios);
CREATE TABLE packages(
 digest text PRIMARY KEY, game text NOT NULL REFERENCES studio_games,
 uploader text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 content bytea NOT NULL CHECK(octet_length(content)<=8388608),
 status text NOT NULL DEFAULT 'queued' CHECK(status IN ('queued','checking','invalid','verified','approved')),
 lease timestamptz, report jsonb, problem text, approver text CHECK(approver<>uploader),
 warm boolean NOT NULL DEFAULT false, UNIQUE(game,digest)
);
CREATE INDEX validation_queue ON packages(status,created_at);
CREATE TABLE sandbox_wallets(
 operator text PRIMARY KEY REFERENCES operators, environment text NOT NULL DEFAULT 'sandbox' CHECK(environment='sandbox'),
 endpoint text NOT NULL CHECK(endpoint='https://simulator.invalid/v1/wallet'),
 generation int NOT NULL DEFAULT 1, ready int NOT NULL DEFAULT 0
);
ALTER TABLE assignments ADD COLUMN min_units bigint NOT NULL DEFAULT 1,
 ADD COLUMN max_units bigint NOT NULL DEFAULT 9007199254740991,
 ADD COLUMN previous text, ADD CHECK(min_units>0 AND min_units<=max_units),
 ADD FOREIGN KEY(game,previous) REFERENCES releases;
CREATE TABLE invitations(
 hash bytea PRIMARY KEY,operator text REFERENCES operators,game text NOT NULL,player text NOT NULL,
 kind text NOT NULL,expires timestamptz NOT NULL DEFAULT now()+interval '60 seconds'
);
CREATE TABLE validation_sessions(ref text PRIMARY KEY REFERENCES game_sessions, report jsonb, command text);
ALTER TABLE rounds ADD COLUMN finished_at timestamptz;
UPDATE rounds r SET finished_at=COALESCE((SELECT max(finished_at) FROM delivery_attempts a JOIN wallet_operations o ON a.operation=o.id WHERE o.round_id=r.id),created_at)
 WHERE status IN ('CLOSED','REFUNDED','REJECTED');
CREATE MATERIALIZED VIEW daily AS
 SELECT r.operator,s.game,s.currency,r.mode,s.digest,
 ((coalesce(r.finished_at,r.created_at) AT TIME ZONE 'UTC')::date)::text AS day,
 count(*) FILTER(WHERE r.status='CLOSED') AS settled,
 coalesce(sum(r.debit) FILTER(WHERE r.status='CLOSED'),0)::bigint AS turnover,
 coalesce(sum(r.payout) FILTER(WHERE r.status='CLOSED'),0)::bigint AS paid,
 count(*) FILTER(WHERE r.status='REFUNDED') AS refunds,
 coalesce(sum(r.debit) FILTER(WHERE r.status NOT IN ('CLOSED','REJECTED','REFUNDED')),0)::bigint AS outstanding
 FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref WHERE NOT r.demo
 GROUP BY 1,2,3,4,5,6;
CREATE UNIQUE INDEX daily_key ON daily(operator,game,currency,mode,digest,day);
