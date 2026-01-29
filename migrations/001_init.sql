CREATE TABLE users
(
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT UNIQUE NOT NULL,
    first_name    TEXT        NOT NULL,
    last_name     TEXT        NOT NULL,
    role          TEXT NOT NULL CHECK ( role IN ('USER', 'ADMIN') ),
    password_hash TEXT        NOT NULL
);

CREATE TABLE halls
(
    id     BIGSERIAL PRIMARY KEY,
    number INTEGER NOT NULL UNIQUE
);

CREATE TABLE movies
(
    id          BIGSERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    age_limit   TEXT NOT NULL,
    duration    INTERVAL NOT NULL,
    description TEXT NOT NULL
);

CREATE TABLE seats
(
    id          BIGSERIAL PRIMARY KEY,
    hall_id     BIGINT  NOT NULL REFERENCES halls (id),
    row_number  INTEGER NOT NULL,
    seat_number INTEGER NOT NULL,
    UNIQUE (hall_id, row_number, seat_number)
);

CREATE TABLE shows
(
    id         BIGSERIAL PRIMARY KEY,
    movie_id   BIGINT    NOT NULL REFERENCES movies (id),
    hall_id    BIGINT    NOT NULL REFERENCES halls (id),
    start_time TIMESTAMP NOT NULL
);

CREATE TABLE bookings
(
    id      BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id),
    show_id BIGINT NOT NULL REFERENCES shows (id),
    seat_id BIGINT NOT NULL REFERENCES seats (id),
    UNIQUE (show_id, seat_id)
);