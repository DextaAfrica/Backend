package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DextaAfrica/Backend/internal/domain"
)

type SubscriberRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriberRepository(pool *pgxpool.Pool) *SubscriberRepository {
	return &SubscriberRepository{pool: pool}
}

const subscriberColumns = `id, email, first_name, last_name, phone, company, database_id, category, notes, status, subscribed_at, unsubscribed_at, created_at`

func scanSubscriber(row pgx.Row, s *domain.Subscriber) error {
	return row.Scan(
		&s.ID,
		&s.Email,
		&s.FirstName,
		&s.LastName,
		&s.Phone,
		&s.Company,
		&s.DatabaseID,
		&s.Category,
		&s.Notes,
		&s.Status,
		&s.SubscribedAt,
		&s.UnsubscribedAt,
		&s.CreatedAt,
	)
}

// Upsert (re)subscribes an email. Signing up again after unsubscribing
// simply flips the status back rather than erroring, which matches how a
// newsletter form should behave for a returning visitor.
func (r *SubscriberRepository) Upsert(ctx context.Context, email string) (*domain.Subscriber, error) {
	return r.UpsertDetails(ctx, &domain.Subscriber{
		Email:    email,
		Category: domain.AudienceCategoryNewsletter,
	})
}

// UpsertDetails upserts a subscriber with optional CRM/audience segment metadata
// such as databaseId and category (CLIENT, INVESTOR, PARTNER, REALTOR, CONTRACTOR, LEAD, NEWSLETTER).
func (r *SubscriberRepository) UpsertDetails(ctx context.Context, sub *domain.Subscriber) (*domain.Subscriber, error) {
	category := sub.Category
	if category == "" {
		category = domain.AudienceCategoryNewsletter
	}
	const q = `
		INSERT INTO newsletter_subscribers (
			email, first_name, last_name, phone, company, database_id, category, notes, status, subscribed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'subscribed', now())
		ON CONFLICT (email) DO UPDATE SET
			first_name = CASE WHEN EXCLUDED.first_name <> '' THEN EXCLUDED.first_name ELSE newsletter_subscribers.first_name END,
			last_name = CASE WHEN EXCLUDED.last_name <> '' THEN EXCLUDED.last_name ELSE newsletter_subscribers.last_name END,
			phone = CASE WHEN EXCLUDED.phone <> '' THEN EXCLUDED.phone ELSE newsletter_subscribers.phone END,
			company = CASE WHEN EXCLUDED.company <> '' THEN EXCLUDED.company ELSE newsletter_subscribers.company END,
			database_id = CASE WHEN EXCLUDED.database_id <> '' THEN EXCLUDED.database_id ELSE newsletter_subscribers.database_id END,
			category = CASE WHEN EXCLUDED.category <> '' THEN EXCLUDED.category ELSE newsletter_subscribers.category END,
			notes = CASE WHEN EXCLUDED.notes <> '' THEN EXCLUDED.notes ELSE newsletter_subscribers.notes END,
			status = 'subscribed',
			subscribed_at = now(),
			unsubscribed_at = NULL
		RETURNING ` + subscriberColumns

	s := &domain.Subscriber{}
	err := scanSubscriber(r.pool.QueryRow(
		ctx, q,
		sub.Email, sub.FirstName, sub.LastName, sub.Phone, sub.Company, sub.DatabaseID, category, sub.Notes,
	), s)
	if err != nil {
		return nil, fmt.Errorf("newsletter_repo: upsert: %w", err)
	}
	return s, nil
}

func (r *SubscriberRepository) Unsubscribe(ctx context.Context, email string) error {
	const q = `
		UPDATE newsletter_subscribers
		SET status = 'unsubscribed', unsubscribed_at = now()
		WHERE email = $1`

	tag, err := r.pool.Exec(ctx, q, email)
	if err != nil {
		return fmt.Errorf("newsletter_repo: unsubscribe: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriberRepository) GetByEmail(ctx context.Context, email string) (*domain.Subscriber, error) {
	const q = `SELECT ` + subscriberColumns + ` FROM newsletter_subscribers WHERE email = $1`

	s := &domain.Subscriber{}
	err := scanSubscriber(r.pool.QueryRow(ctx, q, email), s)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("newsletter_repo: get by email: %w", err)
	}
	return s, nil
}

func (r *SubscriberRepository) List(ctx context.Context, params domain.ListParams) (domain.PageResult[domain.Subscriber], error) {
	return r.ListFiltered(ctx, domain.SubscriberFilter{}, params)
}

func (r *SubscriberRepository) ListFiltered(ctx context.Context, filter domain.SubscriberFilter, params domain.ListParams) (domain.PageResult[domain.Subscriber], error) {
	var conditions []string
	var args []any
	argIdx := 1

	if cat := strings.TrimSpace(filter.Category); cat != "" && !strings.EqualFold(cat, "ALL") {
		conditions = append(conditions, fmt.Sprintf("UPPER(category) = UPPER($%d)", argIdx))
		args = append(args, cat)
		argIdx++
	}
	if dbID := strings.TrimSpace(filter.DatabaseID); dbID != "" && !strings.EqualFold(dbID, "ALL") {
		conditions = append(conditions, fmt.Sprintf("database_id = $%d", argIdx))
		args = append(args, dbID)
		argIdx++
	}
	if st := strings.TrimSpace(filter.Status); st != "" && !strings.EqualFold(st, "ALL") {
		conditions = append(conditions, fmt.Sprintf("LOWER(status) = LOWER($%d)", argIdx))
		args = append(args, st)
		argIdx++
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + q + "%"
		conditions = append(conditions, fmt.Sprintf("(email ILIKE $%d OR first_name ILIKE $%d OR last_name ILIKE $%d OR company ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, like)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	countQ := `SELECT count(*) FROM newsletter_subscribers ` + whereClause
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return domain.PageResult[domain.Subscriber]{}, fmt.Errorf("newsletter_repo: count: %w", err)
	}

	listQ := fmt.Sprintf(`
		SELECT %s FROM newsletter_subscribers %s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		subscriberColumns, whereClause, argIdx, argIdx+1,
	)
	args = append(args, params.PerPage, params.Offset())

	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return domain.PageResult[domain.Subscriber]{}, fmt.Errorf("newsletter_repo: list: %w", err)
	}
	defer rows.Close()

	var items []domain.Subscriber
	for rows.Next() {
		s := domain.Subscriber{}
		if err := scanSubscriber(rows, &s); err != nil {
			return domain.PageResult[domain.Subscriber]{}, fmt.Errorf("newsletter_repo: scan: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return domain.PageResult[domain.Subscriber]{}, fmt.Errorf("newsletter_repo: rows: %w", err)
	}

	return domain.PageResult[domain.Subscriber]{
		Items: items, TotalItems: total, Page: params.Page, PerPage: params.PerPage,
	}, nil
}
