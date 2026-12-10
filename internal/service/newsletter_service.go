package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/domain"
)

type NewsletterService struct {
	repo      domain.SubscriberRepository
	forwarder NewsletterForwarder
}

func NewNewsletterService(repo domain.SubscriberRepository, forwarder NewsletterForwarder) *NewsletterService {
	return &NewsletterService{repo: repo, forwarder: forwarder}
}

func (s *NewsletterService) Subscribe(ctx context.Context, email string) (*domain.Subscriber, error) {
	return s.SubscribeWithDetails(ctx, &domain.Subscriber{
		Email:    email,
		Category: domain.AudienceCategoryNewsletter,
	})
}

func (s *NewsletterService) SubscribeWithDetails(ctx context.Context, input *domain.Subscriber) (*domain.Subscriber, error) {
	cat, ok := domain.NormalizeAudienceCategory(input.Category)
	if !ok {
		return nil, apperror.Validation("invalid audience category", map[string]string{
			"category": "must be one of CLIENT, INVESTOR, PARTNER, REALTOR, CONTRACTOR, LEAD, NEWSLETTER",
		})
	}

	subInput := &domain.Subscriber{
		Email:      strings.TrimSpace(strings.ToLower(input.Email)),
		FirstName:  strings.TrimSpace(input.FirstName),
		LastName:   strings.TrimSpace(input.LastName),
		Phone:      strings.TrimSpace(input.Phone),
		Company:    strings.TrimSpace(input.Company),
		DatabaseID: strings.TrimSpace(input.DatabaseID),
		Category:   cat,
		Notes:      strings.TrimSpace(input.Notes),
	}

	sub, err := s.repo.UpsertDetails(ctx, subInput)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("newsletter: subscribe: %w", err))
	}
	s.forwarder.Forward(ctx, sub.Email)
	return sub, nil
}

func (s *NewsletterService) Unsubscribe(ctx context.Context, email string) error {
	if err := s.repo.Unsubscribe(ctx, email); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return apperror.NotFound("subscriber")
		}
		return apperror.Internal(fmt.Errorf("newsletter: unsubscribe: %w", err))
	}
	return nil
}

func (s *NewsletterService) List(ctx context.Context, page, perPage int) (domain.PageResult[domain.Subscriber], error) {
	return s.ListFiltered(ctx, domain.SubscriberFilter{}, page, perPage)
}

func (s *NewsletterService) ListFiltered(ctx context.Context, filter domain.SubscriberFilter, page, perPage int) (domain.PageResult[domain.Subscriber], error) {
	if filter.Category != "" && !strings.EqualFold(filter.Category, "ALL") {
		cat, ok := domain.NormalizeAudienceCategory(filter.Category)
		if !ok {
			return domain.PageResult[domain.Subscriber]{}, apperror.Validation("invalid audience category filter", map[string]string{
				"category": "must be one of CLIENT, INVESTOR, PARTNER, REALTOR, CONTRACTOR, LEAD, NEWSLETTER",
			})
		}
		filter.Category = cat
	}
	result, err := s.repo.ListFiltered(ctx, filter, NormalizeListParams(page, perPage, false))
	if err != nil {
		return domain.PageResult[domain.Subscriber]{}, apperror.Internal(fmt.Errorf("newsletter: list: %w", err))
	}
	return result, nil
}
