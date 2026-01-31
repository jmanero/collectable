
-- name: CreateTenant :exec
INSERT INTO tenants (id, name) VALUES ($1, $2);

-- name: GetTenant :one
SELECT * FROM tenants
  WHERE id = $1 LIMIT 1;

-- name: DeleteTenant :exec
DELETE FROM tenants
  WHERE id = $1;
