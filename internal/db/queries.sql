-- name: GetUser :one
SELECT * FROM User
WHERE id = ? LIMIT 1;

-- name: GetUserByUsername :one
SELECT * FROM User
WHERE username = ? LIMIT 1;

-- name: ListUsers :many
SELECT * FROM User
ORDER BY first_name, last_name;

-- name: CreateUser :execresult
INSERT INTO User (
  email, username, first_name, last_name, salt, hashed_password, role, enable, created_at, updated_at, phone_number
) VALUES (
  ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: UpdateUser :exec
UPDATE User
SET email = ?,
    username = ?,
    first_name = ?,
    last_name = ?,
    role = ?,
    enable = ?,
    updated_at = ?,
    phone_number = ?
WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM User
WHERE id = ?;
