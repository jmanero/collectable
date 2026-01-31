
-- name: CreateRootObject :exec
INSERT INTO objects
  (id, tenant_id, type_id, name)
VALUES
  ($1, $2, $3, $4);

-- name: CreateObject :exec
INSERT INTO objects
  (id, tenant_id, parent_id, type_id, name)
VALUES
  ($1, $2, $3, $4, $5);

-- name: GetObject :one
SELECT * FROM objects
  WHERE id = $1 LIMIT 1;

-- name: ListRootObjects :many
SELECT * FROM objects
  WHERE tenant_id = $1 AND parent_id = NULL;

-- name: GetObjectAncestors :many
WITH RECURSIVE graph (id, parent_id, type_id, name) AS (
  SELECT id, parent_id, type_id, name FROM objects WHERE objects.id = $1
  UNION SELECT objects.id, objects.parent_id, objects.type_id, objects.name FROM objects, graph WHERE objects.id = graph.parent_id
)
  SELECT * FROM graph;

-- name: GetObjectDescendants :many
WITH RECURSIVE graph (id, parent_id, type_id, name, depth, path) AS (
  SELECT id, parent_id, type_id, name, 0, ARRAY[id] FROM objects WHERE objects.id = $1
  UNION SELECT objects.id, objects.parent_id, objects.type_id, objects.name, graph.depth+1, graph.path || objects.id FROM objects, graph WHERE objects.parent_id = graph.id
)
  SELECT id, parent_id, type_id, name, depth FROM graph ORDER BY path;

-- name: DeleteObject :exec
DELETE FROM objects
  WHERE id = $1;
