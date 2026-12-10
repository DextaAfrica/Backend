package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HousekeepingWorker periodically prunes expired idempotency keys and stale
// admin sessions so operational tables remain bounded in production.
type HousekeepingWorker struct {
	pool   *pgxpool.Pool
	stopCh chan struct{}
}

// NewHousekeepingWorker constructs a HousekeepingWorker using the shared pool.
func NewHousekeepingWorker(pool *pgxpool.Pool) *HousekeepingWorker {
	return &HousekeepingWorker{
		pool:   pool,
		stopCh: make(chan struct{}),
	}
}

// Start runs an immediate cleanup pass and then repeats every 6 hours until stopped.
func (w *HousekeepingWorker) Start(ctx context.Context) {
	slog.Info("automated housekeeping worker started")
	w.runCleanup(ctx)

	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("housekeeping worker shutting down...")
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.runCleanup(ctx)
		}
	}
}

// Stop signals the worker loop to exit.
func (w *HousekeepingWorker) Stop() {
	close(w.stopCh)
}

func (w *HousekeepingWorker) runCleanup(ctx context.Context) {
	cleanupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if tag, err := w.pool.Exec(cleanupCtx, `
		DELETE FROM idempotency_keys
		WHERE locked_until < now() - interval '24 hours'
	`); err != nil {
		slog.Warn("housekeeping: prune idempotency_keys failed", "error", err)
	} else if tag.RowsAffected() > 0 {
		slog.Info("housekeeping: pruned expired idempotency keys", "deleted", tag.RowsAffected())
	}

	if tag, err := w.pool.Exec(cleanupCtx, `
		DELETE FROM admin_sessions
		WHERE expires_at < now() - interval '7 days'
		   OR (revoked = true AND updated_at < now() - interval '7 days')
	`); err != nil {
		slog.Warn("housekeeping: prune admin_sessions failed", "error", err)
	} else if tag.RowsAffected() > 0 {
		slog.Info("housekeeping: pruned stale admin sessions", "deleted", tag.RowsAffected())
	}
}
