package domain

import (
	"context"
	"time"
)

type ITCredentialRequest struct {
	ID              string     `json:"id"`
	TicketNumber    string     `json:"ticketNumber"`
	UserID          *string    `json:"userId,omitempty"`
	RequesterName   string     `json:"requesterName"`
	RequesterEmail  string     `json:"requesterEmail"`
	Department      string     `json:"department"`
	RequestType     string     `json:"requestType"`
	Priority        string     `json:"priority"`
	Reason          string     `json:"reason"`
	Status          string     `json:"status"`
	ReviewedByEmail string     `json:"reviewedByEmail,omitempty"`
	ITNotes         string     `json:"itNotes,omitempty"`
	ResolvedAt      *time.Time `json:"resolvedAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type ITSecurityAlert struct {
	ID          string    `json:"id"`
	UserID      *string   `json:"userId,omitempty"`
	UserEmail   string    `json:"userEmail"`
	UserName    string    `json:"userName"`
	Department  string    `json:"department"`
	AlertType   string    `json:"alertType"`
	Severity    string    `json:"severity"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ITGovernanceRepository interface {
	UpsertCredentialRequest(ctx context.Context, req *ITCredentialRequest) error
	ListCredentialRequests(ctx context.Context) ([]ITCredentialRequest, error)
	UpsertSecurityAlert(ctx context.Context, alert *ITSecurityAlert) error
	ListSecurityAlerts(ctx context.Context) ([]ITSecurityAlert, error)
}
