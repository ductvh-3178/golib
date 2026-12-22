CREATE TABLE books (
    id        bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    isbn      text    NOT NULL UNIQUE,
    title     text    NOT NULL,
    author    text    NOT NULL DEFAULT '',
    year      integer CHECK (year > 0),
    genre     text    NOT NULL DEFAULT 'fiction' CHECK (genre IN ('fiction', 'science', 'history', 'tech')),
    copies    integer NOT NULL CHECK (copies >= 0),
    available integer NOT NULL,
    CHECK (available BETWEEN 0 AND copies)
);

CREATE TABLE members (
    id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name  text   NOT NULL,
    email text   NOT NULL UNIQUE
);

CREATE TABLE loans (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    book_id     bigint      NOT NULL REFERENCES books (id),
    member_id   bigint      NOT NULL REFERENCES members (id),
    borrowed_at timestamptz NOT NULL,
    due_at      timestamptz NOT NULL,
    returned_at timestamptz
);

CREATE INDEX loans_open_member_idx ON loans (member_id) WHERE returned_at IS NULL;
