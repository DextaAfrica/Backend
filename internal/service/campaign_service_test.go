package service

import (
	"context"
	"sync"
	"testing"

	"github.com/DextaAfrica/Backend/internal/config"
	"github.com/DextaAfrica/Backend/internal/domain"
)

type mockCampaignRepo struct {
	mu         sync.Mutex
	campaigns  map[string]*domain.EmailCampaign
	recipients map[string][]domain.EmailCampaignRecipient
}

func newMockCampaignRepo() *mockCampaignRepo {
	return &mockCampaignRepo{
		campaigns:  make(map[string]*domain.EmailCampaign),
		recipients: make(map[string][]domain.EmailCampaignRecipient),
	}
}

func (m *mockCampaignRepo) CreateAndQueue(_ context.Context, campaign *domain.EmailCampaign, recipients []domain.EmailCampaignRecipient) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if campaign.ID == "" {
		campaign.ID = "camp-1"
	}
	campaign.TotalRecipients = len(recipients)
	campaign.PendingCount = len(recipients)
	cp := *campaign
	m.campaigns[campaign.ID] = &cp

	recs := make([]domain.EmailCampaignRecipient, len(recipients))
	for i, r := range recipients {
		r.ID = "rec-" + r.Email
		r.CampaignID = campaign.ID
		r.Status = domain.RecipientStatusPending
		recs[i] = r
	}
	m.recipients[campaign.ID] = recs
	return nil
}

func (m *mockCampaignRepo) GetByID(_ context.Context, id string) (*domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (m *mockCampaignRepo) GetStatus(_ context.Context, id string) (domain.CampaignStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return "", domain.ErrNotFound
	}
	return c.Status, nil
}

func (m *mockCampaignRepo) ListActiveAndRecent(_ context.Context) ([]domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.EmailCampaign
	for _, c := range m.campaigns {
		out = append(out, *c)
	}
	return out, nil
}

func (m *mockCampaignRepo) ListActiveSending(_ context.Context) ([]domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.EmailCampaign
	for _, c := range m.campaigns {
		if c.Status == domain.CampaignStatusSending {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (m *mockCampaignRepo) ListPendingRecipients(_ context.Context, campaignID string, limit int) ([]domain.EmailCampaignRecipient, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.EmailCampaignRecipient
	for _, r := range m.recipients[campaignID] {
		if r.Status == domain.RecipientStatusPending {
			out = append(out, r)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

func (m *mockCampaignRepo) MarkRecipientSent(_ context.Context, recipientID, campaignID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	recs := m.recipients[campaignID]
	for i := range recs {
		if recs[i].ID == recipientID && recs[i].Status == domain.RecipientStatusPending {
			recs[i].Status = domain.RecipientStatusSent
			c := m.campaigns[campaignID]
			c.SentCount++
			c.PendingCount--
			break
		}
	}
	return nil
}

func (m *mockCampaignRepo) MarkRecipientFailed(_ context.Context, recipientID, campaignID, errMsg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	recs := m.recipients[campaignID]
	for i := range recs {
		if recs[i].ID == recipientID && recs[i].Status == domain.RecipientStatusPending {
			recs[i].Status = domain.RecipientStatusFailed
			recs[i].ErrorMessage = errMsg
			c := m.campaigns[campaignID]
			c.FailedCount++
			c.PendingCount--
			break
		}
	}
	return nil
}

func (m *mockCampaignRepo) Pause(_ context.Context, id string) (*domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if c.Status == domain.CampaignStatusSending {
		c.Status = domain.CampaignStatusPaused
	}
	cp := *c
	return &cp, nil
}

func (m *mockCampaignRepo) Resume(_ context.Context, id string) (*domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if c.Status == domain.CampaignStatusPaused {
		c.Status = domain.CampaignStatusSending
	}
	cp := *c
	return &cp, nil
}

func (m *mockCampaignRepo) Cancel(_ context.Context, id string) (*domain.EmailCampaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	recs := m.recipients[id]
	for i := range recs {
		if recs[i].Status == domain.RecipientStatusPending {
			recs[i].Status = domain.RecipientStatusCancelled
			c.CancelledCount++
			c.PendingCount--
		}
	}
	c.Status = domain.CampaignStatusCancelled
	cp := *c
	return &cp, nil
}

func (m *mockCampaignRepo) FinalizeIfComplete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.campaigns[id]
	if !ok {
		return nil
	}
	for _, r := range m.recipients[id] {
		if r.Status == domain.RecipientStatusPending {
			return nil
		}
	}
	if c.Status == domain.CampaignStatusSending {
		c.Status = domain.CampaignStatusSent
	}
	return nil
}

func TestCampaignMidFlightCancelStopsDelivery(t *testing.T) {
	repo := newMockCampaignRepo()
	svc := NewCampaignService(repo, config.SMTP{})

	var delivered []string
	svc.sendFn = func(ctx context.Context, to, subject, htmlBody string) error {
		delivered = append(delivered, to)
		if len(delivered) == 2 {
			// Trigger kill-switch right after the 2nd email is sent.
			if _, err := svc.CancelCampaign(ctx, "camp-1"); err != nil {
				return err
			}
		}
		return nil
	}

	ctx := context.Background()
	c, err := svc.QueueCampaign(ctx, QueueCampaignInput{
		Title:       "Investor Update",
		Subject:     "Q4 Update",
		ContentHTML: "<p>Hello {{firstName}}</p>",
		Recipients: []CampaignRecipientInput{
			{Email: "a@example.com", FullName: "Alice"},
			{Email: "b@example.com", FullName: "Bob"},
			{Email: "a@example.com", FullName: "Alice Duplicate"}, // should deduplicate
			{Email: "invalid-email", FullName: "Bad"},
			{Email: "c@example.com", FullName: "Charlie"},
			{Email: "d@example.com", FullName: "Diana"},
			{Email: "e@example.com", FullName: "Eve"},
		},
		CreatedBy: "admin@dextaafrica.com",
	})
	if err != nil {
		t.Fatalf("QueueCampaign failed: %v", err)
	}
	if c.TotalRecipients != 5 {
		t.Fatalf("expected 5 deduplicated valid recipients, got %d", c.TotalRecipients)
	}

	if err := svc.ProcessActiveCampaigns(ctx); err != nil {
		t.Fatalf("ProcessActiveCampaigns failed: %v", err)
	}

	if len(delivered) != 2 {
		t.Fatalf("expected delivery to halt at 2 emails, got %d (%v)", len(delivered), delivered)
	}

	updated, err := svc.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatalf("GetCampaign failed: %v", err)
	}
	if updated.Status != domain.CampaignStatusCancelled {
		t.Fatalf("expected status CANCELLED, got %s", updated.Status)
	}
	if updated.SentCount != 1 {
		t.Fatalf("expected SentCount=1, got %d", updated.SentCount)
	}
	if updated.CancelledCount != 4 {
		t.Fatalf("expected CancelledCount=4, got %d", updated.CancelledCount)
	}
}

func TestCampaignPauseAndResume(t *testing.T) {
	repo := newMockCampaignRepo()
	svc := NewCampaignService(repo, config.SMTP{})

	var delivered []string
	svc.sendFn = func(ctx context.Context, to, subject, htmlBody string) error {
		delivered = append(delivered, to)
		if len(delivered) == 1 {
			if _, err := svc.PauseCampaign(ctx, "camp-1"); err != nil {
				return err
			}
		}
		return nil
	}

	ctx := context.Background()
	c, err := svc.QueueCampaign(ctx, QueueCampaignInput{
		Title:       "Pause Test",
		Subject:     "Hello",
		ContentHTML: "<p>Hi</p>",
		Recipients: []CampaignRecipientInput{
			{Email: "one@example.com"},
			{Email: "two@example.com"},
			{Email: "three@example.com"},
		},
	})
	if err != nil {
		t.Fatalf("QueueCampaign failed: %v", err)
	}

	if err := svc.ProcessActiveCampaigns(ctx); err != nil {
		t.Fatalf("ProcessActiveCampaigns failed: %v", err)
	}
	if len(delivered) != 1 {
		t.Fatalf("expected 1 delivered before pause, got %d", len(delivered))
	}

	if _, err := svc.ResumeCampaign(ctx, c.ID); err != nil {
		t.Fatalf("ResumeCampaign failed: %v", err)
	}
	if err := svc.ProcessActiveCampaigns(ctx); err != nil {
		t.Fatalf("ProcessActiveCampaigns after resume failed: %v", err)
	}
	if len(delivered) != 3 {
		t.Fatalf("expected all 3 delivered after resume, got %d", len(delivered))
	}

	updated, err := svc.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatalf("GetCampaign failed: %v", err)
	}
	if updated.Status != domain.CampaignStatusSent {
		t.Fatalf("expected status SENT, got %s", updated.Status)
	}
}
