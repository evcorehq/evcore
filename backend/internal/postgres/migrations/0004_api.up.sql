-- The places where the stations are. OCPI calls them locations.
CREATE TABLE csms.site (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    address text NOT NULL,
    postal_code text NOT NULL,
    city text NOT NULL,
    -- ISO 3166-1 alpha-3.
    country text NOT NULL,
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    -- A name of the IANA time zone database.
    time_zone text NOT NULL
);

-- The site of each station that has one. The engine keeps the stations, and
-- their identities are case insensitive.
CREATE TABLE csms.station_site (
    station_key text PRIMARY KEY CHECK (station_key = lower(station_key)),
    site_id bigint NOT NULL REFERENCES csms.site (id) ON DELETE CASCADE
);

CREATE INDEX station_site_site_id ON csms.station_site (site_id);

-- The sessions in the order in which the CSMS heard of them.
ALTER TABLE csms.session
ADD COLUMN id bigint NOT NULL GENERATED ALWAYS AS IDENTITY UNIQUE;

CREATE INDEX session_station_id ON csms.session (lower(station_id), id);
CREATE INDEX session_open ON csms.session (id) WHERE ended_at IS NULL;

DROP INDEX csms.session_created_at;

-- Who changed what. status is the HTTP status of the answer. It is null while
-- the change runs, and stays null when the CSMS stopped before the answer.
CREATE TABLE csms.audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now(),
    user_subject text NOT NULL,
    user_name text NOT NULL,
    operation text NOT NULL,
    target text NOT NULL,
    status integer
);
