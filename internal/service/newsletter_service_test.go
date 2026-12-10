package service_test

import (
	"context"
	"testing"

	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
)

type mockSubscriberRepo struct {
	lastUpsert *domain.Subscriber
	lastFilter domain.SubscriberFilter
}

func (m *mockSubscriberRepo) Upsert(ctx context.Context, email string) (*domain.Subscriber, error) {
	return m.UpsertDetails(ctx, &domain.Subscriber{Email: email, Category: domain.AudienceCategoryNewsletter})
}

func (m *mockSubscriberRepo) UpsertDetails(ctx context.Context, sub *domain.Subscriber) (*domain.Subscriber, error) {
	m.lastUpsert = sub
	return &domain.Subscriber{
		ID:         "sub-1",
		Email:      sub.Email,
		FirstName:  sub.FirstName,
		LastName:   sub.LastName,
		DatabaseID: sub.DatabaseID,
		Category:   sub.Category,
		Status:     domain.SubscriberStatusSubscribed,
	}, nil
}

func (m *mockSubscriberRepo) Unsubscribe(ctx context.Context, email string) error {
	return nil
}

func (m *mockSubscriberRepo) GetByEmail(ctx context.Context, email string) (*domain.Subscriber, error) {
	return nil, domain.ErrNotFound
}

func (m *mockSubscriberRepo) List(ctx context.Context, params domain.ListParams) (domain.PageResult[domain.Subscriber], error) {
	return m.ListFiltered(ctx, domain.SubscriberFilter{}, params)
}

func (m *mockSubscriberRepo) ListFiltered(ctx context.Context, filter domain.SubscriberFilter, params domain.ListParams) (domain.PageResult[domain.Subscriber], error) {
	m.lastFilter = filter
	return domain.PageResult[domain.Subscriber]{
		Items:      []domain.Subscriber{},
		TotalItems: 0,
		Page:       params.Page,
		PerPage:    params.PerPage,
	}, nil
}

type noopForwarder struct{}

func (noopForwarder) Forward(ctx context.Context, email string) {}

func TestNewsletterService_AudienceSegmentsAndDatabaseID(t *testing.T) {
	repo := &mockSubscriberRepo{}
	svc := service.NewNewsletterService(repo, noopForwarder{})
	ctx := context.Background()

	for _, segment := range []string{"realtor", "LEAD", "Client"} {
		sub, err := svc.SubscribeWithDetails(ctx, &domain.Subscriber{
			Email:      "  Agent@DextaAfrica.com ",
			FirstName:  "Ada",
			DatabaseID: "db-realtors-01",
			Category:   segment,
		})
		if err != nil {
			t.Fatalf("unexpected error for segment %s: %v", segment, err)
		}
		if sub.DatabaseID != "db-realtors-01" {
			t.Fatalf("expected databaseId db-realtors-01, got %q", sub.DatabaseID)
		}
		if sub.Email != "agent@dextaafrica.com" {
			t.Fatalf("expected normalized lowercase email, got %q", sub.Email)
		}
	}

	if _, err := svc.SubscribeWithDetails(ctx, &domain.Subscriber{
		Email:    "bad@dextaafrica.com",
		Category: "UNKNOWN_SEGMENT",
	}); err == nil {
		t.Fatal("expected validation error for unsupported audience category")
	}

	if _, err := svc.ListFiltered(ctx, domain.SubscriberFilter{
		Category:   "realtor",
		DatabaseID: "db-realtors-01",
	}, 1, 20); err != nil {
		t.Fatalf("ListFiltered failed: %v", err)
	}
	if repo.lastFilter.Category != domain.AudienceCategoryRealtor {
		t.Fatalf("expected normalized REALTOR filter, got %q", repo.lastFilter.Category)
	}
}
