
-- name: CreateObjectType :exec
INSERT INTO object_types
  (id, tenant_id, name, icon)
VALUES
  ($1, $2, $3, $4);
