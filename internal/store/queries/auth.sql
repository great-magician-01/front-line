-- name: GetUserByUsername :one
SELECT id::text AS id, username, password_hash, created_at, updated_at
FROM users
WHERE username = sqlc.arg(username);

-- name: CreateUserIfMissing :execrows
INSERT INTO users (id, username, password_hash)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(username), sqlc.arg(password_hash))
ON CONFLICT (username) DO NOTHING;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = sqlc.arg(password_hash), updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at)
VALUES (sqlc.arg(token_hash), sqlc.arg(user_id)::uuid, sqlc.arg(csrf_token), sqlc.arg(expires_at));

-- name: GetSessionByTokenHash :one
SELECT s.user_id::text AS user_id, s.csrf_token, s.expires_at, u.username
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = sqlc.arg(token_hash) AND s.expires_at > now();

-- name: DeleteSessionByTokenHash :execrows
DELETE FROM sessions WHERE token_hash = sqlc.arg(token_hash);

-- name: DeleteSessionsByUserID :exec
DELETE FROM sessions WHERE user_id = sqlc.arg(user_id)::uuid;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= now();
