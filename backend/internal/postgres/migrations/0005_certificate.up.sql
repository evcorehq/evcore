-- The last certificate that each station got from the authority of the CSMS.
-- The engine keeps the stations, and their identities are case insensitive.
CREATE TABLE csms.certificate (
    station_key text PRIMARY KEY CHECK (station_key = lower(station_key)),
    -- The OCPP version that asks the station to renew it.
    protocol text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX certificate_expires_at ON csms.certificate (expires_at);
