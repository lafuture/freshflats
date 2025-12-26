CREATE TABLE IF NOT EXISTS aparts (
    id BIGINT PRIMARY KEY,
    price INTEGER,
    squares FLOAT,
    apart_floor  INTEGER,
    house_floor  INTEGER,
    rooms       INTEGER,
    comission   INTEGER,
    deposit     INTEGER,
    metro       VARCHAR(50) NOT NULL,
    time_to_metro INTEGER,
    district  VARCHAR(50),
    title       VARCHAR(100) NOT NULL,
    link        VARCHAR(1000) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW() NOT NULL
);
