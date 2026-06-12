CREATE TABLE books (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(255) NOT NULL,
    author      VARCHAR(255) NOT NULL,
    isbn        VARCHAR(20) UNIQUE NOT NULL,
    year        INTEGER NOT NULL,
    genre       VARCHAR(100) NOT NULL,
    copies      INTEGER NOT NULL CHECK (copies >= 0),
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);
