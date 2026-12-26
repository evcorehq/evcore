-- The browsers that a user signed in with. key is the SHA-256 of the cookie.
CREATE TABLE csms.login (
    key bytea PRIMARY KEY CHECK (length(key) = 32),
    subject text NOT NULL,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('admin', 'operator', 'viewer', '')),
    refresh_token text NOT NULL,
    id_token text NOT NULL,
    checked_until timestamptz NOT NULL
);

-- A new login deletes the old ones that nobody used for a day.
CREATE INDEX login_checked_until ON csms.login (checked_until);
