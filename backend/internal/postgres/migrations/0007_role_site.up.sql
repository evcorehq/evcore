-- A role counts for every site, or only for the ones in csms.role_site. The
-- roles that are there keep counting for every one.
ALTER TABLE csms.role
ADD COLUMN every_site boolean NOT NULL DEFAULT true;

ALTER TABLE csms.role ALTER COLUMN every_site DROP DEFAULT;

CREATE TABLE csms.role_site (
    role_name text NOT NULL REFERENCES csms.role (name) ON DELETE CASCADE,
    site_id bigint NOT NULL REFERENCES csms.site (id) ON DELETE CASCADE,
    PRIMARY KEY (role_name, site_id)
);

CREATE INDEX role_site_site_id ON csms.role_site (site_id);
