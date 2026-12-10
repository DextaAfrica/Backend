package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DextaAfrica/Backend/internal/domain"
)

type CampaignRepository struct {
	pool *pgxpool.Pool
}

func NewCampaignRepository(pool *pgxpool.Pool) *CampaignRepository {
	return &CampaignRepository{pool: pool}
}

func computeCampaignProgress(c *domain.EmailCampaign) {
	processed := c.SentCount + c.FailedCount + c.CancelledCount
	pending := c.TotalRecipients - processed
	if pending < 0 {
		pending = 0
	}
	c.PendingCount = pending
	if c.TotalRecipients <= 0 {
		if c.Status == domain.CampaignStatusSent || c.Status == domain.CampaignStatusCancelled || c.Status == domain.CampaignStatusFailed {
			c.ProgressPct = 100
		} else {
			c.ProgressPct = 0
		}
		return
	}
	pct := (processed * 100) / c.TotalRecipients
	if pct > 100 {
		pct = 100
	}
	c.ProgressPct = pct
}

func scanCampaign(row pgx.Row, c *domain.EmailCampaign) error {
	err := row.Scan(
		&c.ID,
		&c.Title,
		&c.Subject,
		&c.ContentHTML,
		&c.Status,
		&c.TotalRecipients,
		&c.SentCount,
		&c.FailedCount,
		&c.CancelledCount,
		&c.CreatedBy,
		&c.StartedAt,
		&c.CompletedAt,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return err
	}
	computeCampaignProgress(c)
	return nil
}

const campaignColumns = `id, title, subject, content_html, status, total_recipients, sent_count, failed_count, cancelled_count, created_by, started_at, completed_at, created_at, updated_at`

func (r *CampaignRepository) CreateAndQueue(ctx context.Context, campaign *domain.EmailCampaign, recipients []domain.EmailCampaignRecipient) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin campaign tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if campaign.Status == "" {
		campaign.Status = domain.CampaignStatusSending
	}
	campaign.TotalRecipients = len(recipients)

	const insertCampaign = `
		INSERT INTO email_campaigns (title, subject, content_html, status, total_recipients, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + campaignColumns

	if err := scanCampaign(
		tx.QueryRow(ctx, insertCampaign,
			campaign.Title,
			campaign.Subject,
			campaign.ContentHTML,
			campaign.Status,
			campaign.TotalRecipients,
			campaign.CreatedBy,
		),
		campaign,
	); err != nil {
		return fmt.Errorf("insert email campaign: %w", err)
	}

	if len(recipients) > 0 {
		batch := &pgx.Batch{}
		const insertRecipient = `
			INSERT INTO email_campaign_recipients (campaign_id, email, full_name, status)
			VALUES ($1, $2, $3, 'PENDING')`
		for _, rec := range recipients {
			batch.Queue(insertRecipient, campaign.ID, rec.Email, rec.FullName)
		}
		br := tx.SendBatch(ctx, batch)
		for i := 0; i < len(recipients); i++ {
			if _, err := br.Exec(); err != nil {
				_ = br.Close()
				return fmt.Errorf("insert campaign recipient %d: %w", i, err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("close recipient batch: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit campaign tx: %w", err)
	}
	return nil
}

func (r *CampaignRepository) GetByID(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	const q = `SELECT ` + campaignColumns + ` FROM email_campaigns WHERE id = $1`
	var c domain.EmailCampaign
	err := scanCampaign(r.pool.QueryRow(ctx, q, id), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get email campaign: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepository) GetStatus(ctx context.Context, id string) (domain.CampaignStatus, error) {
	const q = `SELECT status FROM email_campaigns WHERE id = $1`
	var status domain.CampaignStatus
	err := r.pool.QueryRow(ctx, q, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get campaign status: %w", err)
	}
	return status, nil
}

func (r *CampaignRepository) ListActiveAndRecent(ctx context.Context) ([]domain.EmailCampaign, error) {
	const q = `
		SELECT id, title, subject, '' AS content_html, status, total_recipients, sent_count, failed_count, cancelled_count, created_by, started_at, completed_at, created_at, updated_at
		FROM email_campaigns
		WHERE status IN ('SENDING', 'PAUSED')
		   OR updated_at >= now() - interval '24 hours'
		ORDER BY
			CASE
				WHEN status = 'SENDING' THEN 0
				WHEN status = 'PAUSED' THEN 1
				ELSE 2
			END,
			updated_at DESC
		LIMIT 20`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list active and recent campaigns: %w", err)
	}
	defer rows.Close()

	var items []domain.EmailCampaign
	for rows.Next() {
		var c domain.EmailCampaign
		if err := scanCampaign(rows, &c); err != nil {
			return nil, fmt.Errorf("scan campaign: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate campaigns: %w", err)
	}
	return items, nil
}

func (r *CampaignRepository) ListActiveSending(ctx context.Context) ([]domain.EmailCampaign, error) {
	const q = `
		SELECT ` + campaignColumns + `
		FROM email_campaigns
		WHERE status = 'SENDING'
		ORDER BY started_at ASC
		LIMIT 10`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list sending campaigns: %w", err)
	}
	defer rows.Close()

	var items []domain.EmailCampaign
	for rows.Next() {
		var c domain.EmailCampaign
		if err := scanCampaign(rows, &c); err != nil {
			return nil, fmt.Errorf("scan sending campaign: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sending campaigns: %w", err)
	}
	return items, nil
}

func (r *CampaignRepository) ListPendingRecipients(ctx context.Context, campaignID string, limit int) ([]domain.EmailCampaignRecipient, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT id, campaign_id, email, full_name, status, error_message, attempts, sent_at, created_at
		FROM email_campaign_recipients
		WHERE campaign_id = $1 AND status = 'PENDING'
		ORDER BY created_at ASC
		LIMIT $2`

	rows, err := r.pool.Query(ctx, q, campaignID, limit)
	if err != nil {
		return nil, fmt.Errorf("list pending campaign recipients: %w", err)
	}
	defer rows.Close()

	var items []domain.EmailCampaignRecipient
	for rows.Next() {
		var rec domain.EmailCampaignRecipient
		if err := rows.Scan(
			&rec.ID,
			&rec.CampaignID,
			&rec.Email,
			&rec.FullName,
			&rec.Status,
			&rec.ErrorMessage,
			&rec.Attempts,
			&rec.SentAt,
			&rec.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan campaign recipient: %w", err)
		}
		items = append(items, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate campaign recipients: %w", err)
	}
	return items, nil
}

func (r *CampaignRepository) MarkRecipientSent(ctx context.Context, recipientID, campaignID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin mark sent tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE email_campaign_recipients
		SET status = 'SENT', attempts = attempts + 1, sent_at = now(), error_message = ''
		WHERE id = $1 AND campaign_id = $2 AND status = 'PENDING'`,
		recipientID, campaignID,
	)
	if err != nil {
		return fmt.Errorf("mark recipient sent: %w", err)
	}

	if tag.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE email_campaigns
			SET sent_count = sent_count + 1
			WHERE id = $1`,
			campaignID,
		); err != nil {
			return fmt.Errorf("increment campaign sent_count: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *CampaignRepository) MarkRecipientFailed(ctx context.Context, recipientID, campaignID, errMsg string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin mark failed tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}

	tag, err := tx.Exec(ctx, `
		UPDATE email_campaign_recipients
		SET status = 'FAILED', error_message = $3, attempts = attempts + 1
		WHERE id = $1 AND campaign_id = $2 AND status = 'PENDING'`,
		recipientID, campaignID, errMsg,
	)
	if err != nil {
		return fmt.Errorf("mark recipient failed: %w", err)
	}

	if tag.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE email_campaigns
			SET failed_count = failed_count + 1
			WHERE id = $1`,
			campaignID,
		); err != nil {
			return fmt.Errorf("increment campaign failed_count: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *CampaignRepository) Pause(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	const q = `
		UPDATE email_campaigns
		SET status = 'PAUSED'
		WHERE id = $1 AND status = 'SENDING'
		RETURNING ` + campaignColumns
	var c domain.EmailCampaign
	err := scanCampaign(r.pool.QueryRow(ctx, q, id), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.GetByID(ctx, id)
	}
	if err != nil {
		return nil, fmt.Errorf("pause campaign: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepository) Resume(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	const q = `
		UPDATE email_campaigns
		SET status = 'SENDING'
		WHERE id = $1 AND status = 'PAUSED'
		RETURNING ` + campaignColumns
	var c domain.EmailCampaign
	err := scanCampaign(r.pool.QueryRow(ctx, q, id), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.GetByID(ctx, id)
	}
	if err != nil {
		return nil, fmt.Errorf("resume campaign: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepository) Cancel(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cancel campaign tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE email_campaign_recipients
		SET status = 'CANCELLED'
		WHERE campaign_id = $1 AND status = 'PENDING'`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("cancel pending recipients: %w", err)
	}
	cancelledRows := int(tag.RowsAffected())

	const updateQ = `
		UPDATE email_campaigns
		SET status = 'CANCELLED',
		    cancelled_count = cancelled_count + $2,
		    completed_at = COALESCE(completed_at, now())
		WHERE id = $1 AND status IN ('DRAFT', 'SENDING', 'PAUSED')
		RETURNING ` + campaignColumns

	var c domain.EmailCampaign
	err = scanCampaign(tx.QueryRow(ctx, updateQ, id, cancelledRows), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return nil, fmt.Errorf("commit noop cancel tx: %w", commitErr)
		}
		return r.GetByID(ctx, id)
	}
	if err != nil {
		return nil, fmt.Errorf("cancel campaign: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cancel tx: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepository) FinalizeIfComplete(ctx context.Context, id string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin finalize campaign tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var pendingCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM email_campaign_recipients
		WHERE campaign_id = $1 AND status = 'PENDING'`,
		id,
	).Scan(&pendingCount); err != nil {
		return fmt.Errorf("count pending recipients: %w", err)
	}

	if pendingCount > 0 {
		return tx.Commit(ctx)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE email_campaigns
		SET status = CASE
				WHEN sent_count = 0 AND failed_count > 0 THEN 'FAILED'
				WHEN failed_count > 0 OR cancelled_count > 0 THEN 'PARTIAL'
				ELSE 'SENT'
			END,
			completed_at = COALESCE(completed_at, now())
		WHERE id = $1 AND status = 'SENDING'`,
		id,
	); err != nil {
		return fmt.Errorf("finalize campaign status: %w", err)
	}

	return tx.Commit(ctx)
}
