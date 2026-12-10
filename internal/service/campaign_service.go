package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/config"
	"github.com/DextaAfrica/Backend/internal/domain"
)

const campaignBatchSize = 25

type CampaignRecipientInput struct {
	Email    string `json:"email"`
	FullName string `json:"fullName"`
}

type QueueCampaignInput struct {
	Title       string                   `json:"title"`
	Subject     string                   `json:"subject"`
	ContentHTML string                   `json:"contentHtml"`
	Recipients  []CampaignRecipientInput `json:"recipients"`
	CreatedBy   string                   `json:"-"`
}

type CampaignEmailSender func(ctx context.Context, to, subject, htmlBody string) error

type CampaignService struct {
	repo    domain.CampaignRepository
	smtpCfg config.SMTP
	sendFn  CampaignEmailSender
}

func NewCampaignService(repo domain.CampaignRepository, smtpCfg config.SMTP) *CampaignService {
	svc := &CampaignService{
		repo:    repo,
		smtpCfg: smtpCfg,
	}
	svc.sendFn = svc.sendViaSMTP
	return svc
}

func sanitizeHeaderValue(v string) string {
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return strings.TrimSpace(v)
}

func (s *CampaignService) QueueCampaign(ctx context.Context, in QueueCampaignInput) (*domain.EmailCampaign, error) {
	subject := sanitizeHeaderValue(in.Subject)
	if subject == "" {
		return nil, apperror.Validation("email subject is required", map[string]string{"subject": "required"})
	}
	contentHTML := strings.TrimSpace(in.ContentHTML)
	if contentHTML == "" {
		return nil, apperror.Validation("email contentHtml is required", map[string]string{"contentHtml": "required"})
	}
	title := sanitizeHeaderValue(in.Title)
	if title == "" {
		title = subject
	}

	seen := make(map[string]struct{}, len(in.Recipients))
	recipients := make([]domain.EmailCampaignRecipient, 0, len(in.Recipients))
	for _, r := range in.Recipients {
		rawEmail := strings.ToLower(strings.TrimSpace(r.Email))
		if rawEmail == "" {
			continue
		}
		parsed, err := mail.ParseAddress(rawEmail)
		if err != nil || parsed.Address == "" {
			continue
		}
		cleanEmail := strings.ToLower(strings.TrimSpace(parsed.Address))
		if _, exists := seen[cleanEmail]; exists {
			continue
		}
		seen[cleanEmail] = struct{}{}
		recipients = append(recipients, domain.EmailCampaignRecipient{
			Email:    cleanEmail,
			FullName: strings.TrimSpace(r.FullName),
			Status:   domain.RecipientStatusPending,
		})
	}

	if len(recipients) == 0 {
		return nil, apperror.Validation("at least one valid recipient email is required", map[string]string{"recipients": "at least one valid email required"})
	}

	campaign := &domain.EmailCampaign{
		Title:       title,
		Subject:     subject,
		ContentHTML: contentHTML,
		Status:      domain.CampaignStatusSending,
		CreatedBy:   strings.TrimSpace(in.CreatedBy),
	}

	if err := s.repo.CreateAndQueue(ctx, campaign, recipients); err != nil {
		return nil, err
	}

	slog.Info("bulk email campaign queued",
		"campaignId", campaign.ID,
		"title", campaign.Title,
		"totalRecipients", campaign.TotalRecipients,
		"createdBy", campaign.CreatedBy,
	)

	return campaign, nil
}

func (s *CampaignService) GetCampaign(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, apperror.NotFound("campaign")
		}
		return nil, err
	}
	return c, nil
}

func (s *CampaignService) ListActiveTasks(ctx context.Context) ([]domain.EmailCampaign, error) {
	items, err := s.repo.ListActiveAndRecent(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.EmailCampaign{}, nil
	}
	return items, nil
}

func (s *CampaignService) PauseCampaign(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	c, err := s.repo.Pause(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, apperror.NotFound("campaign")
		}
		return nil, err
	}
	slog.Info("bulk email campaign paused", "campaignId", c.ID, "sent", c.SentCount, "pending", c.PendingCount)
	return c, nil
}

func (s *CampaignService) ResumeCampaign(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	c, err := s.repo.Resume(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, apperror.NotFound("campaign")
		}
		return nil, err
	}
	slog.Info("bulk email campaign resumed", "campaignId", c.ID, "pending", c.PendingCount)
	return c, nil
}

func (s *CampaignService) CancelCampaign(ctx context.Context, id string) (*domain.EmailCampaign, error) {
	c, err := s.repo.Cancel(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, apperror.NotFound("campaign")
		}
		return nil, err
	}
	slog.Warn("bulk email campaign cancelled via kill-switch",
		"campaignId", c.ID,
		"sent", c.SentCount,
		"cancelled", c.CancelledCount,
	)
	return c, nil
}

func (s *CampaignService) ProcessActiveCampaigns(ctx context.Context) error {
	campaigns, err := s.repo.ListActiveSending(ctx)
	if err != nil {
		return err
	}
	for i := range campaigns {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := s.processSingleCampaign(ctx, &campaigns[i]); err != nil {
			slog.Error("campaign dispatch cycle error", "campaignId", campaigns[i].ID, "error", err)
		}
	}
	return nil
}

func (s *CampaignService) processSingleCampaign(ctx context.Context, c *domain.EmailCampaign) error {
	pending, err := s.repo.ListPendingRecipients(ctx, c.ID, campaignBatchSize)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		return s.repo.FinalizeIfComplete(ctx, c.ID)
	}

	for _, rec := range pending {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Mid-flight kill-switch check before every single email delivery.
		status, err := s.repo.GetStatus(ctx, c.ID)
		if err != nil {
			return err
		}
		if status == domain.CampaignStatusCancelled || status == domain.CampaignStatusPaused {
			slog.Info("campaign dispatch halted mid-flight", "campaignId", c.ID, "status", status)
			return nil
		}

		body := personalizeCampaignHTML(c.ContentHTML, rec.FullName)
		if sendErr := s.sendFn(ctx, rec.Email, c.Subject, body); sendErr != nil {
			if markErr := s.repo.MarkRecipientFailed(ctx, rec.ID, c.ID, sendErr.Error()); markErr != nil {
				return markErr
			}
			continue
		}

		if markErr := s.repo.MarkRecipientSent(ctx, rec.ID, c.ID); markErr != nil {
			return markErr
		}
	}

	return s.repo.FinalizeIfComplete(ctx, c.ID)
}

func personalizeCampaignHTML(contentHTML, fullName string) string {
	name := strings.TrimSpace(fullName)
	if name == "" {
		name = "Valued Partner"
	}
	firstName := name
	if parts := strings.Fields(name); len(parts) > 0 {
		firstName = parts[0]
	}
	safeName := html.EscapeString(name)
	safeFirst := html.EscapeString(firstName)
	out := strings.ReplaceAll(contentHTML, "{{name}}", safeName)
	out = strings.ReplaceAll(out, "{{fullName}}", safeName)
	out = strings.ReplaceAll(out, "{{firstName}}", safeFirst)
	return out
}

func (s *CampaignService) sendViaSMTP(_ context.Context, to, subject, htmlBody string) error {
	if !s.smtpCfg.IsConfigured() {
		slog.Info("smtp not configured; simulated campaign email dispatch", "to", to, "subject", subject)
		return nil
	}

	from := sanitizeHeaderValue(s.smtpCfg.From)
	if from == "" {
		from = "operations@dextaafrica.com"
	}
	cleanTo := sanitizeHeaderValue(to)
	cleanSubject := sanitizeHeaderValue(subject)

	var msg bytes.Buffer
	msg.WriteString("From: ")
	msg.WriteString(from)
	msg.WriteString("\r\nTo: ")
	msg.WriteString(cleanTo)
	msg.WriteString("\r\nSubject: ")
	msg.WriteString(cleanSubject)
	msg.WriteString("\r\nMIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(htmlBody)

	addr := net.JoinHostPort(s.smtpCfg.Host, fmt.Sprintf("%d", s.smtpCfg.Port))
	var auth smtp.Auth
	if s.smtpCfg.User != "" && s.smtpCfg.Password != "" {
		auth = smtp.PlainAuth("", s.smtpCfg.User, s.smtpCfg.Password, s.smtpCfg.Host)
	}

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("connect to smtp %s: %w", addr, err)
	}
	_ = conn.Close()

	return smtp.SendMail(addr, auth, from, []string{cleanTo}, msg.Bytes())
}
