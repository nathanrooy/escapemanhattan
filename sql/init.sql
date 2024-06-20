CREATE TABLE IF NOT EXISTS subscribers.strava (
    id            integer    NOT NULL PRIMARY KEY,
    emid          text       NOT NULL UNIQUE,
    first_name    text       NOT NULL,
    last_name     text       NOT NULL,
    access_token  text       NOT NULL,
    refresh_token text       NOT NULL,
    expires_at    integer    NOT NULL);