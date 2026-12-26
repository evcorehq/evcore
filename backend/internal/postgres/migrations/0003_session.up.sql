-- The charging sessions, from the events of the engine. A column is null
-- while no event told its value. The readings are in Wh.
CREATE TABLE csms.session (
    protocol text NOT NULL,
    station_id text NOT NULL,
    transaction_id text NOT NULL,
    evse_id integer,
    connector_id integer,
    token text,
    started_at timestamptz,
    ended_at timestamptz,
    stop_reason text,
    first_reading bigint,
    first_reading_at timestamptz,
    last_reading bigint,
    last_reading_at timestamptz,
    -- When the CSMS heard of the session. It orders the list, because the
    -- clock of a station can be wrong.
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (station_id, transaction_id, protocol),
    CHECK ((first_reading IS NULL) = (first_reading_at IS NULL)),
    CHECK ((last_reading IS NULL) = (last_reading_at IS NULL))
);

CREATE INDEX session_created_at ON csms.session (created_at);

-- The last event of the engine that csms.session holds.
CREATE TABLE csms.last_event (
    protocol text PRIMARY KEY,
    event_id text NOT NULL
);
