DROP TRIGGER invalidate_credentials ON users;
DROP FUNCTION invalidate_credentials();
ALTER TABLE users DROP COLUMN preferred_currency;
DROP INDEX verify_emails_username_id_idx;
DROP TABLE web_sessions;
