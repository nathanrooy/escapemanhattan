CREATE TABLE IF NOT EXISTS subscribers.strava (
    id            integer    NOT NULL PRIMARY KEY,
    emid          text       UNIQUE,
    first_name    text       ,
    last_name     text       ,
    join_datetime timestamp  ,
    access_token  text       NOT NULL,
    refresh_token text       NOT NULL,
    expires_at    integer    NOT NULL);