CREATE TABLE routines (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    repeat TEXT NOT NULL CHECK (repeat IN ('daily', 'weekly')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);