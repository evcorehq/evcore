-- The people that csms signs in itself. An OpenID Connect provider keeps its
-- own ones.
CREATE TABLE csms.account (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    -- In lower case. The program checks it.
    name text NOT NULL UNIQUE,
    email text NOT NULL,
    first_name text NOT NULL,
    last_name text NOT NULL,
    enabled boolean NOT NULL,
    -- The names of the roles. The built-in ones are not in csms.role.
    roles jsonb NOT NULL CHECK (jsonb_typeof(roles) = 'array'),
    created_at timestamptz NOT NULL DEFAULT now(),
    password_hash text NOT NULL,
    -- Somebody else knows the password, so the next sign-in needs a new one.
    must_change boolean NOT NULL DEFAULT true,
    -- The wrong passwords since the last good one.
    failures integer NOT NULL DEFAULT 0,
    locked_until timestamptz
);

-- The programs that call the API. key is the SHA-256 of the access token.
CREATE TABLE csms.program (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name text NOT NULL UNIQUE,
    key bytea NOT NULL UNIQUE CHECK (length(key) = 32),
    roles jsonb NOT NULL CHECK (jsonb_typeof(roles) = 'array'),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz
);

-- When the user has to sign in again. Null leaves it to the provider.
ALTER TABLE csms.login ADD COLUMN expires_at timestamptz;
