-- name: GetCurrentTenant :one
SELECT id, name, created_at
FROM tenants
WHERE id = current_tenant_id();
