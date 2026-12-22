-- Each operator ID identifies one operator in one environment.
CREATE TABLE operators (
    id text PRIMARY KEY,
    enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE games (id text PRIMARY KEY);
CREATE TABLE releases (
    game text REFERENCES games,
    digest text NOT NULL,
    PRIMARY KEY (game,digest)
);
CREATE TABLE assignments (
    operator text REFERENCES operators,
    game text NOT NULL,
    digest text NOT NULL,
    currency text NOT NULL,
    countries text[] NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    PRIMARY KEY(operator,game),
    FOREIGN KEY(game,digest) REFERENCES releases
);
CREATE TABLE operator_nonces (
    tag text, kid text, nonce text, expires timestamptz NOT NULL,
    PRIMARY KEY(tag,kid,nonce)
);
CREATE TABLE game_sessions (
    ref text PRIMARY KEY,
    operator text NOT NULL REFERENCES operators,
    launch_key text NOT NULL,
    fingerprint bytea NOT NULL,
    code text UNIQUE NOT NULL,
    redeem_until timestamptz NOT NULL DEFAULT now()+interval '60 seconds',
    token_hash bytea UNIQUE,
    authenticated boolean NOT NULL DEFAULT false,
    expires timestamptz NOT NULL DEFAULT now()+interval '2 hours',
    player text NOT NULL,
    external_id text NOT NULL,
    game text NOT NULL,
    digest text NOT NULL,
    currency text NOT NULL,
    country text NOT NULL,
    device text NOT NULL,
    language text NOT NULL,
    demo boolean NOT NULL,
    demo_balance bigint CHECK (demo_balance BETWEEN 0 AND 9007199254740991),
    CHECK (demo = (demo_balance IS NOT NULL)),
    UNIQUE(operator,launch_key),
    UNIQUE(operator,demo,player,ref),
    FOREIGN KEY(game,digest) REFERENCES releases
);
CREATE TABLE rounds (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY CHECK (id BETWEEN 1 AND 9007199254740991),
    operator text NOT NULL,
    demo boolean NOT NULL,
    player text NOT NULL,
    session_ref text NOT NULL,
    mode text NOT NULL,
    amount bigint NOT NULL CHECK(amount>0),
    debit bigint NOT NULL CHECK(debit>0),
    payout bigint NOT NULL CHECK(payout>=0),
    outcome int NOT NULL,
    cursor_text text NOT NULL DEFAULT '' CHECK(octet_length(cursor_text)<=32),
    status text NOT NULL CHECK(status IN ('BET_PENDING','OPEN','WIN_PENDING','REJECTED','CLOSED','HELD','REFUND_PENDING','REFUNDED')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(operator,demo,player,id),
    FOREIGN KEY(operator,demo,player,session_ref) REFERENCES game_sessions(operator,demo,player,ref)
);
-- Terminal transitions free the slot atomically with the receipt.
CREATE UNIQUE INDEX one_active_round ON rounds(operator,demo,player)
 WHERE status NOT IN ('CLOSED','REJECTED','REFUNDED');
CREATE TABLE commands (
    operator text NOT NULL,
    demo boolean NOT NULL,
    player text NOT NULL,
    key text NOT NULL,
    intent bytea NOT NULL,
    round_id bigint,
    http_status int,
    response bytea,
    CHECK ((response IS NULL) = (http_status IS NULL)),
    PRIMARY KEY(operator,demo,player,key),
    FOREIGN KEY(operator,demo,player,round_id) REFERENCES rounds(operator,demo,player,id)
);
CREATE TABLE wallet_operations (
    id text PRIMARY KEY,
    round_id bigint NOT NULL REFERENCES rounds,
    action text NOT NULL CHECK(action IN ('bet','win','refund')),
    units bigint NOT NULL CHECK(units>0),
    bet_id text REFERENCES wallet_operations,
    CHECK ((action='bet') = (bet_id IS NULL)),
    status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','applied','rejected')),
    receipt jsonb,
    UNIQUE(round_id,action)
);
CREATE UNIQUE INDEX one_settlement ON wallet_operations(round_id) WHERE action IN ('win','refund');
CREATE TABLE delivery_attempts (
    operation text REFERENCES wallet_operations,
    attempt int NOT NULL,
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    result text,
    PRIMARY KEY(operation,attempt)
);
