-- name: LastAuditHash :one
SELECT hash
FROM audit_events
ORDER BY id DESC
LIMIT 1;

-- name: InsertAuditEvent :one
INSERT INTO audit_events (tenant_id, actor_id, action, entity_type, entity_id, payload, prev_hash, hash, created_at)
VALUES (current_tenant_id(), $1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListAuditEvents :many
SELECT *
FROM audit_events
ORDER BY id
LIMIT $1;

-- name: LockAuditChain :exec
-- Serializa la escritura de la cadena del tenant actual hasta el fin de la transacción.
SELECT pg_advisory_xact_lock(hashtextextended(current_tenant_id()::text, 0));
