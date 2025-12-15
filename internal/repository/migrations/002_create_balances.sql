CREATE TABLE balances (
    user_id UUID REFERENCES users(id),
    asset_type TEXT NOT NULL,
    amount DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (user_id, asset_type)
);
