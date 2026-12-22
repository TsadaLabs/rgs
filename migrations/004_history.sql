-- Delivery diagnostics rotate separately. The global command/transaction
-- identities and pinned release data remain online across every rotation.
CREATE TABLE archived_attempts (
    operation text NOT NULL REFERENCES wallet_operations,
    attempt integer NOT NULL,
    started_at timestamptz NOT NULL,
    finished_at timestamptz NOT NULL,
    result text NOT NULL,
    PRIMARY KEY(operation, attempt, finished_at)
) PARTITION BY RANGE(finished_at);

CREATE VIEW attempt_history AS
    SELECT * FROM delivery_attempts
    UNION ALL SELECT * FROM archived_attempts;
CREATE INDEX finished_attempts ON delivery_attempts(finished_at,operation,attempt)
    WHERE finished_at IS NOT NULL;
