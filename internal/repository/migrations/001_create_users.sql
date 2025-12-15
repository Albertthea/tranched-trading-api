CREATE TABLE users (
    id UUID PRIMARY KEY,
    username TEXT NOT NULL,
    password TEXT NOT NULL
        -- NOTE: plain-text passwords are used only for the task.
        -- In production, this column would store a password hash.
);
