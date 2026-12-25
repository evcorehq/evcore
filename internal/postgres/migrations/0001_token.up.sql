-- The tokens that may charge. Migrate creates the schema before it runs this
-- file; the CREATE SCHEMA line is here for sqlc, which reads only these files.
CREATE SCHEMA IF NOT EXISTS csms;

-- id is the identifier as the operator gave it: idTag in OCPP 1.6, idToken in
-- OCPP 2.0.1 and 2.1, where it has at most 255 characters.
-- id_key is the key: idTag and idToken are case insensitive.
-- group_id is the parentIdTag of OCPP 1.6 and the groupIdToken of OCPP 2.x.
-- Empty means no group.
CREATE TABLE csms.token (
    id text NOT NULL CHECK (id ~ '^[ -~]{1,255}$'),
    id_key text GENERATED ALWAYS AS (lower(id)) STORED PRIMARY KEY,
    group_id text NOT NULL CHECK (group_id ~ '^[ -~]{0,255}$'),
    holder text NOT NULL,
    blocked boolean NOT NULL,
    expires_at timestamptz
);
