ALTER TABLE operators ADD COLUMN settle_seconds integer NOT NULL DEFAULT 300 CHECK (settle_seconds>0);
ALTER TABLE releases ADD COLUMN public_replay boolean NOT NULL DEFAULT false;
CREATE TABLE books (
    hash bytea PRIMARY KEY,
    payload bytea NOT NULL
);
ALTER TABLE rounds ADD COLUMN book_hash bytea,
    ADD COLUMN deadline timestamptz,
    ADD COLUMN refund_by text;
UPDATE rounds SET deadline=created_at+interval '5 minutes' WHERE status='OPEN';
CREATE INDEX due_rounds ON rounds(operator,deadline) WHERE status='OPEN';
CREATE INDEX replay_lookup ON rounds(mode,outcome) WHERE status IN ('OPEN','CLOSED');
ALTER TABLE wallet_operations ADD COLUMN version integer NOT NULL DEFAULT 1,
    ADD COLUMN due timestamptz DEFAULT now()+interval '8 seconds',
    ADD COLUMN escalated boolean NOT NULL DEFAULT false,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
UPDATE wallet_operations o SET created_at=a.started_at FROM delivery_attempts a WHERE a.operation=o.id AND attempt=1;
CREATE INDEX due_operations ON wallet_operations(due) WHERE status='pending';
CREATE INDEX journal_time ON wallet_operations(created_at,id);
CREATE INDEX operator_reference ON wallet_operations((receipt->>'operator_transaction_id'));
CREATE INDEX commands_round ON commands(round_id);
CREATE TABLE cases (
    operator text REFERENCES operators,
    operation text,
    reason text NOT NULL,
    checked_at timestamptz NOT NULL DEFAULT now(),
    resolved boolean NOT NULL DEFAULT false,
    PRIMARY KEY(operator,operation)
);
CREATE TABLE audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at timestamptz NOT NULL DEFAULT clock_timestamp(),
    actor text NOT NULL,
    operator text NOT NULL,
    action text NOT NULL,
    target text NOT NULL,
    reason text NOT NULL
);
CREATE TABLE exports (
    cursor_id text PRIMARY KEY, operator text NOT NULL, start_at timestamptz NOT NULL,
    end_at timestamptz NOT NULL, expires timestamptz NOT NULL DEFAULT now()+interval '15 minutes',
    items jsonb NOT NULL, next_cursor text NOT NULL
);
CREATE INDEX exports_gc ON exports(expires);
CREATE TABLE replay_links (
    token_hash bytea PRIMARY KEY, round_id bigint REFERENCES rounds,
    expires timestamptz NOT NULL DEFAULT now()+interval '5 minutes'
);
