-- name: GetRoleByName :one
SELECT id, name, description, created_at
FROM roles
WHERE name = sqlc.arg(name);

-- name: ListRoles :many
SELECT id, name, description, created_at
FROM roles
ORDER BY name;

-- name: ListPermissions :many
SELECT id, name, description, created_at
FROM permissions
ORDER BY name;

-- name: AssignRoleToUser :exec
INSERT INTO user_roles (user_id, role_id, created_at)
VALUES (sqlc.arg(user_id), sqlc.arg(role_id), now())
ON CONFLICT DO NOTHING;

-- name: GetRolesByUserID :many
SELECT r.id, r.name, r.description, r.created_at
FROM roles r
JOIN user_roles ur ON ur.role_id = r.id
WHERE ur.user_id = sqlc.arg(user_id)
ORDER BY r.name;

-- name: GetPermissionsByUserID :many
SELECT DISTINCT p.id, p.name, p.description, p.created_at
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
JOIN user_roles ur ON ur.role_id = rp.role_id
WHERE ur.user_id = sqlc.arg(user_id)
ORDER BY p.name;
