package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DextaAfrica/Backend/internal/domain"
)

type CertificateRepository struct {
	pool *pgxpool.Pool
}

func NewCertificateRepository(pool *pgxpool.Pool) *CertificateRepository {
	return &CertificateRepository{pool: pool}
}

func (r *CertificateRepository) UpsertTemplate(ctx context.Context, tpl *domain.CertificateTemplate) error {
	if tpl.ID == "" {
		tpl.ID = uuid.NewString()
	}
	if tpl.BackgroundType == "" {
		tpl.BackgroundType = "IMAGE"
	}
	if tpl.CanvasWidth <= 0 {
		tpl.CanvasWidth = 1200
	}
	if tpl.CanvasHeight <= 0 {
		tpl.CanvasHeight = 850
	}
	if len(tpl.FieldsJSON) == 0 {
		tpl.FieldsJSON = json.RawMessage("[]")
	}

	const q = `
		INSERT INTO certificate_templates (
			id, name, description, background_url, background_type,
			canvas_width, canvas_height, fields_json, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			background_url = EXCLUDED.background_url,
			background_type = EXCLUDED.background_type,
			canvas_width = EXCLUDED.canvas_width,
			canvas_height = EXCLUDED.canvas_height,
			fields_json = EXCLUDED.fields_json,
			updated_at = now()
		RETURNING created_at, updated_at`

	err := r.pool.QueryRow(ctx, q,
		tpl.ID,
		tpl.Name,
		tpl.Description,
		tpl.BackgroundURL,
		tpl.BackgroundType,
		tpl.CanvasWidth,
		tpl.CanvasHeight,
		tpl.FieldsJSON,
		tpl.CreatedBy,
	).Scan(&tpl.CreatedAt, &tpl.UpdatedAt)
	if err != nil {
		return fmt.Errorf("certificate_repo: upsert template: %w", err)
	}
	return nil
}

func (r *CertificateRepository) ListTemplates(ctx context.Context) ([]domain.CertificateTemplate, error) {
	const q = `
		SELECT id, name, description, background_url, background_type,
		       canvas_width, canvas_height, fields_json, created_by, created_at, updated_at
		FROM certificate_templates
		ORDER BY updated_at DESC
		LIMIT 100`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("certificate_repo: list templates: %w", err)
	}
	defer rows.Close()

	var out []domain.CertificateTemplate
	for rows.Next() {
		var t domain.CertificateTemplate
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &t.BackgroundURL, &t.BackgroundType,
			&t.CanvasWidth, &t.CanvasHeight, &t.FieldsJSON, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("certificate_repo: scan template: %w", err)
		}
		out = append(out, t)
	}
	return out, nil
}

func (r *CertificateRepository) DeleteTemplate(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM certificate_templates WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("certificate_repo: delete template: %w", err)
	}
	return nil
}

func (r *CertificateRepository) UpsertBatchWithRecipients(ctx context.Context, batch *domain.CertificateBatch) error {
	if batch.ID == "" {
		batch.ID = uuid.NewString()
	}
	if batch.BatchSize <= 0 {
		batch.BatchSize = 25
	}
	if batch.DelaySeconds < 0 {
		batch.DelaySeconds = 2
	}
	if batch.Status == "" {
		batch.Status = "DRAFT"
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("certificate_repo: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const qBatch = `
		INSERT INTO certificate_batches (
			id, template_id, title, program_name, email_subject, email_body,
			batch_size, delay_seconds, total_recipients, sent_count, failed_count,
			status, created_by, completed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			program_name = EXCLUDED.program_name,
			email_subject = EXCLUDED.email_subject,
			email_body = EXCLUDED.email_body,
			batch_size = EXCLUDED.batch_size,
			delay_seconds = EXCLUDED.delay_seconds,
			total_recipients = EXCLUDED.total_recipients,
			sent_count = EXCLUDED.sent_count,
			failed_count = EXCLUDED.failed_count,
			status = EXCLUDED.status,
			completed_at = EXCLUDED.completed_at
		RETURNING created_at`

	if err := tx.QueryRow(ctx, qBatch,
		batch.ID,
		batch.TemplateID,
		batch.Title,
		batch.ProgramName,
		batch.EmailSubject,
		batch.EmailBody,
		batch.BatchSize,
		batch.DelaySeconds,
		batch.TotalRecipients,
		batch.SentCount,
		batch.FailedCount,
		batch.Status,
		batch.CreatedBy,
		batch.CompletedAt,
	).Scan(&batch.CreatedAt); err != nil {
		return fmt.Errorf("certificate_repo: upsert batch: %w", err)
	}

	const qRec = `
		INSERT INTO certificate_recipients (
			id, batch_id, full_name, email, certificate_code,
			metadata_json, status, error_message, sent_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (certificate_code) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			email = EXCLUDED.email,
			status = EXCLUDED.status,
			error_message = EXCLUDED.error_message,
			sent_at = EXCLUDED.sent_at`

	for i := range batch.Recipients {
		rec := &batch.Recipients[i]
		if rec.ID == "" {
			rec.ID = uuid.NewString()
		}
		if rec.Status == "" {
			rec.Status = "QUEUED"
		}
		if len(rec.MetadataJSON) == 0 {
			rec.MetadataJSON = json.RawMessage("{}")
		}
		if _, err := tx.Exec(ctx, qRec,
			rec.ID, batch.ID, rec.FullName, rec.Email, rec.CertificateCode,
			rec.MetadataJSON, rec.Status, rec.ErrorMessage, rec.SentAt,
		); err != nil {
			return fmt.Errorf("certificate_repo: upsert recipient: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("certificate_repo: commit tx: %w", err)
	}
	return nil
}

func (r *CertificateRepository) ListBatches(ctx context.Context) ([]domain.CertificateBatch, error) {
	const q = `
		SELECT id, template_id, title, program_name, email_subject, email_body,
		       batch_size, delay_seconds, total_recipients, sent_count, failed_count,
		       status, created_by, created_at, completed_at
		FROM certificate_batches
		ORDER BY created_at DESC
		LIMIT 50`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("certificate_repo: list batches: %w", err)
	}
	defer rows.Close()

	var out []domain.CertificateBatch
	for rows.Next() {
		var b domain.CertificateBatch
		if err := rows.Scan(
			&b.ID, &b.TemplateID, &b.Title, &b.ProgramName, &b.EmailSubject, &b.EmailBody,
			&b.BatchSize, &b.DelaySeconds, &b.TotalRecipients, &b.SentCount, &b.FailedCount,
			&b.Status, &b.CreatedBy, &b.CreatedAt, &b.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("certificate_repo: scan batch: %w", err)
		}
		out = append(out, b)
	}
	return out, nil
}

func (r *CertificateRepository) VerifyByCode(ctx context.Context, code string) (*domain.CertificateVerification, error) {
	const q = `
		SELECT r.certificate_code, r.full_name, r.email, b.program_name, b.title,
		       t.name, r.status, COALESCE(r.sent_at, r.created_at)
		FROM certificate_recipients r
		JOIN certificate_batches b ON b.id = r.batch_id
		JOIN certificate_templates t ON t.id = b.template_id
		WHERE r.certificate_code = $1`

	v := &domain.CertificateVerification{}
	err := r.pool.QueryRow(ctx, q, code).Scan(
		&v.CertificateCode, &v.FullName, &v.Email, &v.ProgramName,
		&v.BatchTitle, &v.TemplateName, &v.Status, &v.IssuedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("certificate_repo: verify code: %w", err)
	}
	return v, nil
}
