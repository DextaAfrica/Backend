package domain

import (
	"context"
	"strings"
	"time"
)

type SubscriberStatus string

const (
	SubscriberStatusSubscribed   SubscriberStatus = "subscribed"
	SubscriberStatusUnsubscribed SubscriberStatus = "unsubscribed"
)

const (
	AudienceCategoryNewsletter = "NEWSLETTER"
	AudienceCategoryClient     = "CLIENT"
	AudienceCategoryInvestor   = "INVESTOR"
	AudienceCategoryPartner    = "PARTNER"
	AudienceCategoryRealtor    = "REALTOR"
	AudienceCategoryContractor = "CONTRACTOR"
	AudienceCategoryLead       = "LEAD"
)

// NormalizeAudienceCategory validates and normalizes an audience segment category.
func NormalizeAudienceCategory(raw string) (string, bool) {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if c == "" {
		return AudienceCategoryNewsletter, true
	}
	switch c {
	case AudienceCategoryNewsletter,
		AudienceCategoryClient,
		AudienceCategoryInvestor,
		AudienceCategoryPartner,
		AudienceCategoryRealtor,
		AudienceCategoryContractor,
		AudienceCategoryLead:
		return c, true
	default:
		return "", false
	}
}

type Subscriber struct {
	ID             string
	Email          string
	FirstName      string
	LastName       string
	Phone          string
	Company        string
	DatabaseID     string
	Category       string
	Notes          string
	Status         SubscriberStatus
	SubscribedAt   time.Time
	UnsubscribedAt *time.Time
	CreatedAt      time.Time
}

type SubscriberFilter struct {
	Category   string
	DatabaseID string
	Status     string
	Query      string
}

type SubscriberRepository interface {
	Upsert(ctx context.Context, email string) (*Subscriber, error)
	UpsertDetails(ctx context.Context, sub *Subscriber) (*Subscriber, error)
	Unsubscribe(ctx context.Context, email string) error
	GetByEmail(ctx context.Context, email string) (*Subscriber, error)
	List(ctx context.Context, params ListParams) (PageResult[Subscriber], error)
	ListFiltered(ctx context.Context, filter SubscriberFilter, params ListParams) (PageResult[Subscriber], error)
}
