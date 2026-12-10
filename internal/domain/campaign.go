package domain

import (
	"context"
	"time"
)

type CampaignStatus string

const (
	CampaignStatusDraft     CampaignStatus = "DRAFT"
	CampaignStatusSending   CampaignStatus = "SENDING"
	CampaignStatusPaused    CampaignStatus = "PAUSED"
	CampaignStatusSent      CampaignStatus = "SENT"
	CampaignStatusPartial   CampaignStatus = "PARTIAL"
	CampaignStatusCancelled CampaignStatus = "CANCELLED"
	CampaignStatusFailed    CampaignStatus = "FAILED"
)

type RecipientDeliveryStatus string

const (
	RecipientStatusPending   RecipientDeliveryStatus = "PENDING"
	RecipientStatusSent      RecipientDeliveryStatus = "SENT"
	RecipientStatusFailed    RecipientDeliveryStatus = "FAILED"
	RecipientStatusCancelled RecipientDeliveryStatus = "CANCELLED"
)

type EmailCampaign struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Subject         string         `json:"subject"`
	ContentHTML     string         `json:"contentHtml,omitempty"`
	Status          CampaignStatus `json:"status"`
	TotalRecipients int            `json:"totalRecipients"`
	SentCount       int            `json:"sentCount"`
	FailedCount     int            `json:"failedCount"`
	CancelledCount  int            `json:"cancelledCount"`
	PendingCount    int            `json:"pendingCount"`
	ProgressPct     int            `json:"progressPct"`
	CreatedBy       string         `json:"createdBy"`
	StartedAt       time.Time      `json:"startedAt"`
	CompletedAt     *time.Time     `json:"completedAt,omitempty"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
}

type EmailCampaignRecipient struct {
	ID           string                  `json:"id"`
	CampaignID   string                  `json:"campaignId"`
	Email        string                  `json:"email"`
	FullName     string                  `json:"fullName"`
	Status       RecipientDeliveryStatus `json:"status"`
	ErrorMessage string                  `json:"errorMessage,omitempty"`
	Attempts     int                     `json:"attempts"`
	SentAt       *time.Time              `json:"sentAt,omitempty"`
	CreatedAt    time.Time               `json:"createdAt"`
}

type CampaignRepository interface {
	CreateAndQueue(ctx context.Context, campaign *EmailCampaign, recipients []EmailCampaignRecipient) error
	GetByID(ctx context.Context, id string) (*EmailCampaign, error)
	GetStatus(ctx context.Context, id string) (CampaignStatus, error)
	ListActiveAndRecent(ctx context.Context) ([]EmailCampaign, error)
	ListActiveSending(ctx context.Context) ([]EmailCampaign, error)
	ListPendingRecipients(ctx context.Context, campaignID string, limit int) ([]EmailCampaignRecipient, error)
	MarkRecipientSent(ctx context.Context, recipientID, campaignID string) error
	MarkRecipientFailed(ctx context.Context, recipientID, campaignID, errMsg string) error
	Pause(ctx context.Context, id string) (*EmailCampaign, error)
	Resume(ctx context.Context, id string) (*EmailCampaign, error)
	Cancel(ctx context.Context, id string) (*EmailCampaign, error)
	FinalizeIfComplete(ctx context.Context, id string) error
}
