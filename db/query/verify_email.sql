-- name: CreateVerifyEmail :one
INSERT INTO verify_emails (
    username,
    email,
    secret_code
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: UpdateVerifyEmail :one
UPDATE verify_emails
SET
    is_used = TRUE
WHERE
    verify_emails.id = @id
    AND verify_emails.secret_code = @secret_code
    AND verify_emails.is_used = FALSE
    AND verify_emails.expired_at > now()
    AND verify_emails.email = (SELECT u.email FROM users u WHERE u.username = verify_emails.username)
    AND NOT EXISTS (
        SELECT 1 FROM verify_emails newer
        WHERE newer.username = verify_emails.username AND newer.id > verify_emails.id
    )
RETURNING *;
