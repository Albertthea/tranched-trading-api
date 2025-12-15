-- Idempotency keys are NOT used in this task.
-- I think it's really nececasrry to add this possibility for future extension.
-- for making POST /orders idempotent.

CREATE TABLE idempotency_keys (
    user_id UUID NOT NULL REFERENCES users(id),
    key TEXT NOT NULL,
    request  JSONB NOT NULL,
    response  JSONB NOT NULL,
    PRIMARY KEY (user_id, key)
);
