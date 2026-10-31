// Tests de integración contra un PostgreSQL real (Testcontainers). Requieren Docker.
// Ejecutar con: go test ./... (se omiten con -short).
package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"tendersecure/internal/audit"
	"tendersecure/internal/database"
	"tendersecure/internal/repositories"
)

const appPassword = "app_test_password"

type env struct {
	owner *pgxpool.Pool
	app   *pgxpool.Pool
}

func setup(t *testing.T) env {
	t.Helper()
	if testing.Short() {
		t.Skip("test de integración omitido con -short")
	}
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("tendersecure"),
		tcpostgres.WithUsername("tendersecure_owner"),
		tcpostgres.WithPassword("owner_test_password"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("iniciar PostgreSQL (¿Docker está corriendo?): %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	ownerURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	owner, err := database.Connect(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)

	// Mismo rol que crea infra/docker/postgres/01-roles.sh.
	if _, err := owner.Exec(ctx, fmt.Sprintf("CREATE ROLE tendersecure_app LOGIN PASSWORD '%s' NOSUPERUSER NOBYPASSRLS", appPassword)); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, ownerURL); err != nil {
		t.Fatal(err)
	}

	appURL := strings.Replace(ownerURL, "tendersecure_owner:owner_test_password", "tendersecure_app:"+appPassword, 1)
	app, err := database.Connect(ctx, appURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	return env{owner: owner, app: app}
}

func createTenant(t *testing.T, owner *pgxpool.Pool, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := owner.Exec(context.Background(), "INSERT INTO tenants (id, name) VALUES ($1, $2)", id, name); err != nil {
		t.Fatal(err)
	}
	return id
}

func recordEvent(t *testing.T, pool *pgxpool.Pool, tenantID uuid.UUID, action string) repositories.AuditEvent {
	t.Helper()
	var ev repositories.AuditEvent
	err := database.WithTenantTx(context.Background(), pool, tenantID, func(_ pgx.Tx, q *repositories.Queries) error {
		var err error
		ev, err = audit.Record(context.Background(), q, tenantID, audit.Event{
			Action:     action,
			EntityType: "offer",
			Payload:    map[string]any{"version": 3, "document_sha256": "abc"},
		})
		return err
	})
	if err != nil {
		t.Fatalf("registrar evento: %v", err)
	}
	return ev
}

func TestRLS_TenantOnlySeesOwnData(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	tenantA := createTenant(t, e.owner, "Empresa A")
	tenantB := createTenant(t, e.owner, "Empresa B")

	recordEvent(t, e.app, tenantA, "offer_viewed")
	recordEvent(t, e.app, tenantB, "offer_downloaded")

	err := database.WithTenantTx(ctx, e.app, tenantA, func(_ pgx.Tx, q *repositories.Queries) error {
		tenant, err := q.GetCurrentTenant(ctx)
		if err != nil {
			return err
		}
		if tenant.ID != tenantA {
			t.Errorf("tenant actual = %s, se esperaba %s", tenant.ID, tenantA)
		}
		events, err := q.ListAuditEvents(ctx, 100)
		if err != nil {
			return err
		}
		if len(events) != 1 || events[0].TenantID != tenantA {
			t.Errorf("la Empresa A ve %d eventos (incluidos ajenos): %+v", len(events), events)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRLS_NoTenantSeesNothing(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	recordEvent(t, e.app, createTenant(t, e.owner, "Empresa A"), "offer_viewed")

	var count int
	if err := e.app.QueryRow(ctx, "SELECT count(*) FROM audit_events").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("sin tenant fijado se ven %d eventos; se esperaban 0", count)
	}
}

func TestAudit_ChainLinksPreviousHash(t *testing.T) {
	e := setup(t)
	tenant := createTenant(t, e.owner, "Empresa A")

	first := recordEvent(t, e.app, tenant, "offer_submitted")
	second := recordEvent(t, e.app, tenant, "offer_viewed")

	if first.PrevHash != nil {
		t.Errorf("el primer evento no debería tener hash anterior")
	}
	if string(second.PrevHash) != string(first.Hash) {
		t.Errorf("el segundo evento no apunta al hash del primero")
	}

	want, err := audit.Hash(tenant, audit.Event{Action: second.Action, EntityType: second.EntityType}, second.Payload, second.PrevHash, second.CreatedAt.Time)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != string(second.Hash) {
		t.Errorf("el hash guardado no coincide con el recalculado")
	}
}

func TestAudit_IsAppendOnly(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	tenant := createTenant(t, e.owner, "Empresa A")
	ev := recordEvent(t, e.app, tenant, "offer_viewed")

	// Ni siquiera el dueño del esquema puede modificar o borrar eventos.
	for _, stmt := range []string{
		"UPDATE audit_events SET action = 'alterado' WHERE id = $1",
		"DELETE FROM audit_events WHERE id = $1",
	} {
		if _, err := e.owner.Exec(ctx, stmt, ev.ID); err == nil {
			t.Errorf("se permitió: %s", stmt)
		}
	}
}
