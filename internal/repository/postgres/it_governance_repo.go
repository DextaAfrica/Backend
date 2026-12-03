package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DextaAfrica/Backend/internal/domain"
)

type ITGovernanceRepository struct {
	pool *pgxpool.Pool
}

func NewITGovernanceRepository(pool *pgxpool.Pool) *ITGovernanceRepository {
	return &ITGovernanceRepository{pool: pool}
}

func (r *ITGovernanceRepository) UpsertCredentialRequest(ctx context.Context, req *domain.ITCredentialRequest) error {
	if req.ID == "" {
		req.ID = uuid.NewString()
	}
	if req.Status == "" {
		req.Status = "PENDING_IT_APPROVAL"
	}

	const q = `
		INSERT INTO it_credential_requests (
			id, ticket_number, user_id, requester_name, requester_email,
			department, request_type, priority, reason, status,
			reviewed_by_email, it_notes, resolved_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (ticket_number) DO UPDATE SET
			status = EXCLUDED.status,
			reviewed_by_email = EXCLUDED.reviewed_by_email,
			it_notes = EXCLUDED.it_notes,
			resolved_at = EXCLUDED.resolved_at
		RETURNING created_at`

	if err := r.pool.QueryRow(ctx, q,
		req.ID, req.TicketNumber, req.UserID, req.RequesterName, req.RequesterEmail,
		req.Department, req.RequestType, req.Priority, req.Reason, req.Status,
		req.ReviewedByEmail, req.ITNotes, req.ResolvedAt,
	).Scan(&req.CreatedAt); err != nil {
		return fmt.Errorf("it_gov_repo: upsert credential request: %w", err)
	}
	return nil
}

func (r *ITGovernanceRepository) ListCredentialRequests(ctx context.Context) ([]domain.ITCredentialRequest, error) {
	const q = `
		SELECT id, ticket_number, user_id, requester_name, requester_email,
		       department, request_type, priority, reason, status,
		       reviewed_by_email, it_notes, resolved_at, created_at
		FROM it_credential_requests
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("it_gov_repo: list credential requests: %w", err)
	}
	defer rows.Close()

	var out []domain.ITCredentialRequest
	for rows.Next() {
		var item domain.ITCredentialRequest
		if err := rows.Scan(
			&item.ID, &item.TicketNumber, &item.UserID, &item.RequesterName, &item.RequesterEmail,
			&item.Department, &item.RequestType, &item.Priority, &item.Reason, &item.Status,
			&item.ReviewedByEmail, &item.ITNotes, &item.ResolvedAt, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("it_gov_repo: scan credential request: %w", err)
		}
		out = append(out, item)
	}
	return out, nil
}

func (r *ITGovernanceRepository) UpsertSecurityAlert(ctx context.Context, alert *domain.ITSecurityAlert) error {
	if alert.ID == "" {
		alert.ID = uuid.NewString()
	}
	if alert.Status == "" {
		alert.Status = "OPEN"
	}

	const q = `
		INSERT INTO it_security_alerts (
			id, user_id, user_email, user_name, department,
			alert_type, severity, title, description, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			status = EXCLUDED.status
		RETURNING created_at`

	if err := r.pool.QueryRow(ctx, q,
		alert.ID, alert.UserID, alert.UserEmail, alert.UserName, alert.Department,
		alert.AlertType, alert.Severity, alert.Title, alert.Description, alert.Status,
	).Scan(&alert.CreatedAt); err != nil {
		return fmt.Errorf("it_gov_repo: upsert security alert: %w", err)
	}
	return nil
}

func (r *ITGovernanceRepository) ListSecurityAlerts(ctx context.Context) ([]domain.ITSecurityAlert, error) {
	const q = `
		SELECT id, user_id, user_email, user_name, department,
		       alert_type, severity, title, description, status, created_at
		FROM it_security_alerts
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("it_gov_repo: list security alerts: %w", err)
	}
	defer rows.Close()

	var out []domain.ITSecurityAlert
	for rows.Next() {
		var item domain.ITSecurityAlert
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.UserName, &item.Department,
			&item.AlertType, &item.Severity, &item.Title, &item.Description, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("it_gov_repo: scan security alert: %w", err)
		}
		out = append(out, item)
	}
	return out, nil
}
