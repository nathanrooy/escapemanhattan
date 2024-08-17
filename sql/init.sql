CREATE TABLE IF NOT EXISTS subscribers.strava (
    id            integer    NOT NULL PRIMARY KEY,
    emid          text       UNIQUE,
    first_name    text       ,
    last_name     text       ,
    join_datetime timestamp  ,
    last_update   timestamp  ,
    access_token  text       NOT NULL,
    refresh_token text       NOT NULL,
    expires_at    integer    NOT NULL
);

CREATE INDEX idx_subscribers_strava ON subscribers.strava (id, emid);

CREATE SCHEMA IF NOT EXISTS escapes

CREATE TABLE IF NOT EXISTS escapes.details (
    emid                        text        NOT NULL,
    activity_id                 text        NOT NULL,
    activity_date               timestamp   NOT NULL,
    activity_type               text        NOT NULL,
    activity_platform           text        NOT NULL,
    activity_name               text        NOT NULL,
    activity_distance_meters    float       NOT NULL,
    start_idx                   integer     NOT NULL,
    end_idx                     integer     NOT NULL,
    geofence_contact_idx        integer     NOT NULL,
    distance_meters             float       NOT NULL,
    duration_seconds            integer     NOT NULL,
    UNIQUE(emid, activity_id)
);

CREATE INDEX idx_escapes_details ON escapes.details (distance_meters, emid);

CREATE TABLE IF NOT EXISTS escapes.paths (
    emid        text    NOT NULL,
    activity_id text    NOT NULL,
    polyline    text    NOT NULL,
    UNIQUE(emid, activity_id)
);

CREATE INDEX idx_escapes_paths ON escapes.paths (emid, activity_id);