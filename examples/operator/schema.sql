-- Disposable sandbox only. One operator and one environment per database.
CREATE TABLE IF NOT EXISTS accounts (
    player_id text PRIMARY KEY,
    currency text NOT NULL,
    balance bigint NOT NULL CHECK (balance BETWEEN 0 AND 9007199254740991)
);
CREATE TABLE IF NOT EXISTS sessions (
    session_id text PRIMARY KEY,
    player_id text NOT NULL REFERENCES accounts,
    game_id text NOT NULL,
    active boolean NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS entries (
    transaction_id text PRIMARY KEY,
    player_id text NOT NULL REFERENCES accounts,
    action text NOT NULL CHECK (action IN ('bet','win','refund')),
    round_id text NOT NULL,
    bet_transaction_id text UNIQUE REFERENCES entries,
    request jsonb NOT NULL,
    receipt jsonb NOT NULL,
    before_units bigint NOT NULL,
    after_units bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((action = 'bet') = (bet_transaction_id IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS one_debit ON entries(player_id, round_id) WHERE action = 'bet' AND receipt->>'status' = 'applied';
CREATE TABLE IF NOT EXISTS nonces (
    tag text NOT NULL,
    key_id text NOT NULL,
    nonce text NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (tag,key_id,nonce)
);
CREATE INDEX IF NOT EXISTS nonce_expiry ON nonces(expires_at);
