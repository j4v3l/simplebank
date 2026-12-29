CREATE TABLE web_sessions (
    token_hash bytea PRIMARY KEY,
    username varchar NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '1 day'
);
CREATE INDEX ON web_sessions (username);
CREATE INDEX ON web_sessions (expires_at);
CREATE INDEX ON verify_emails (username, id DESC);

ALTER TABLE users ADD COLUMN preferred_currency varchar NOT NULL DEFAULT 'USD'
    CHECK (preferred_currency IN ('USD','EUR','GBP','CAD'));

-- Protect both the gRPC service and the browser API, including address changes
-- back to a previously used email and concurrent verification attempts.
CREATE FUNCTION invalidate_credentials() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.email <> OLD.email THEN
        NEW.is_email_verified := false;
        UPDATE verify_emails SET is_used = true WHERE username = OLD.username AND NOT is_used;
    END IF;
    IF NEW.hashed_password <> OLD.hashed_password THEN
        DELETE FROM web_sessions WHERE username = OLD.username;
        UPDATE sessions SET is_blocked = true WHERE username = OLD.username;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER invalidate_credentials BEFORE UPDATE OF email, hashed_password ON users
    FOR EACH ROW EXECUTE FUNCTION invalidate_credentials();
