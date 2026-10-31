// Package audit registra eventos en la bitácora encadenada (append-only).
package audit

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"tendersecure/internal/repositories"
)

type Event struct {
	ActorID    uuid.NullUUID
	Action     string
	EntityType string
	EntityID   uuid.NullUUID
	Payload    map[string]any
}

// Record inserta el evento encadenándolo al último hash del tenant.
// Debe llamarse dentro de la misma transacción del cambio de negocio (ver database.WithTenantTx).
func Record(ctx context.Context, q *repositories.Queries, tenantID uuid.UUID, e Event) (repositories.AuditEvent, error) {
	if err := q.LockAuditChain(ctx); err != nil {
		return repositories.AuditEvent{}, fmt.Errorf("bloquear cadena: %w", err)
	}

	prevHash, err := q.LastAuditHash(ctx)
	if err != nil && err != pgx.ErrNoRows {
		return repositories.AuditEvent{}, fmt.Errorf("leer último hash: %w", err)
	}

	payload, err := json.Marshal(nonNil(e.Payload))
	if err != nil {
		return repositories.AuditEvent{}, fmt.Errorf("serializar payload: %w", err)
	}

	createdAt := time.Now().UTC().Truncate(time.Microsecond)
	hash, err := Hash(tenantID, e, payload, prevHash, createdAt)
	if err != nil {
		return repositories.AuditEvent{}, err
	}

	return q.InsertAuditEvent(ctx, repositories.InsertAuditEventParams{
		ActorID:    e.ActorID,
		Action:     e.Action,
		EntityType: e.EntityType,
		EntityID:   e.EntityID,
		Payload:    payload,
		PrevHash:   prevHash,
		Hash:       hash,
		CreatedAt:  pgtype.Timestamptz{Time: createdAt, Valid: true},
	})
}

// Hash calcula SHA-256(payload_canónico ‖ hash_anterior).
// El payload canónico es JSON con campos en orden fijo y fecha en UTC. El payload se vuelve a
// serializar porque jsonb no conserva los bytes originales (espacios, orden de claves);
// json.Marshal ordena las claves de los mapas.
func Hash(tenantID uuid.UUID, e Event, payload []byte, prevHash []byte, createdAt time.Time) ([]byte, error) {
	var decoded any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, fmt.Errorf("leer payload: %w", err)
	}
	payload, err := json.Marshal(decoded)
	if err != nil {
		return nil, fmt.Errorf("canonicalizar payload: %w", err)
	}
	canonical, err := json.Marshal(struct {
		TenantID   uuid.UUID       `json:"tenant_id"`
		ActorID    uuid.NullUUID   `json:"actor_id"`
		Action     string          `json:"action"`
		EntityType string          `json:"entity_type"`
		EntityID   uuid.NullUUID   `json:"entity_id"`
		Payload    json.RawMessage `json:"payload"`
		CreatedAt  string          `json:"created_at"`
	}{tenantID, e.ActorID, e.Action, e.EntityType, e.EntityID, payload, createdAt.UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return nil, fmt.Errorf("serializar evento: %w", err)
	}
	h := sha256.New()
	h.Write(canonical)
	h.Write(prevHash)
	return h.Sum(nil), nil
}

func nonNil(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
