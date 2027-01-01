-- The sign-in provider manages the users now, so no role lets a user change
-- them here.
UPDATE csms.role
SET permissions = permissions - 'users.write'
WHERE permissions ? 'users.write';

-- Each login that asks the provider again by its subject used this index.
DROP INDEX csms.login_subject;
