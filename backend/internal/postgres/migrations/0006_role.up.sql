-- The roles that the operator defines. The built-in ones are in the program.
CREATE TABLE csms.role (
    name text PRIMARY KEY,
    description text NOT NULL,
    -- A list of names, such as ["stations.read"].
    permissions jsonb NOT NULL CHECK (jsonb_typeof(permissions) = 'array')
);

-- A login has every role that the provider gives, not only the highest one. The
-- users that are signed in sign in again.
DELETE FROM csms.login;

ALTER TABLE csms.login DROP COLUMN role;

ALTER TABLE csms.login
ADD COLUMN roles jsonb NOT NULL CHECK (jsonb_typeof(roles) = 'array');

CREATE INDEX login_subject ON csms.login (subject);
