// Package jobs define los workers de River (tareas diferidas).
package jobs

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

// VerifyAuditChainArgs es un job de ejemplo: aquí irá la verificación periódica de la cadena de hashes.
type VerifyAuditChainArgs struct{}

func (VerifyAuditChainArgs) Kind() string { return "verify_audit_chain" }

type VerifyAuditChainWorker struct {
	river.WorkerDefaults[VerifyAuditChainArgs]
}

func (w *VerifyAuditChainWorker) Work(ctx context.Context, job *river.Job[VerifyAuditChainArgs]) error {
	slog.InfoContext(ctx, "verify_audit_chain: pendiente de implementar", "job_id", job.ID)
	return nil
}

func NewClient(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &VerifyAuditChainWorker{})

	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 5}},
		Workers: workers,
	})
}
