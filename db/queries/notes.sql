-- name: CreateNote :one
INSERT INTO notes (title, body)
VALUES ($1, $2)
RETURNING id, title, body, created_at;

-- name: GetNote :one
SELECT id, title, body, created_at
FROM notes
WHERE id = $1;