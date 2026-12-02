package domain

import (
	"context"
	"encoding/json"
	"time"
)

type CertificateTemplate struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	BackgroundURL  string          `json:"backgroundUrl"`
	BackgroundType string          `json:"backgroundType"`
	CanvasWidth    int             `json:"canvasWidth"`
	CanvasHeight   int             `json:"canvasHeight"`
	FieldsJSON     json.RawMessage `json:"fieldsJson"`
	CreatedBy      string          `json:"createdBy"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type CertificateBatch struct {
	ID              string                 `json:"id"`
	TemplateID      string                 `json:"templateId"`
	Title           string                 `json:"title"`
	ProgramName     string                 `json:"programName"`
	EmailSubject    string                 `json:"emailSubject"`
	EmailBody       string                 `json:"emailBody"`
	BatchSize       int                    `json:"batchSize"`
	DelaySeconds    int                    `json:"delaySeconds"`
	TotalRecipients int                    `json:"totalRecipients"`
	SentCount       int                    `json:"sentCount"`
	FailedCount     int                    `json:"failedCount"`
	Status          string                 `json:"status"`
	CreatedBy       string                 `json:"createdBy"`
	CreatedAt       time.Time              `json:"createdAt"`
	CompletedAt     *time.Time             `json:"completedAt,omitempty"`
	Recipients      []CertificateRecipient `json:"recipients,omitempty"`
}

type CertificateRecipient struct {
	ID              string          `json:"id"`
	BatchID         string          `json:"batchId"`
	FullName        string          `json:"fullName"`
	Email           string          `json:"email"`
	CertificateCode string          `json:"certificateCode"`
	MetadataJSON    json.RawMessage `json:"metadataJson,omitempty"`
	Status          string          `json:"status"`
	ErrorMessage    string          `json:"errorMessage,omitempty"`
	SentAt          *time.Time      `json:"sentAt,omitempty"`
	CreatedAt       time.Time       `json:"createdAt"`
}

type CertificateVerification struct {
	CertificateCode string     `json:"certificateCode"`
	FullName        string     `json:"fullName"`
	Email           string     `json:"email"`
	ProgramName     string     `json:"programName"`
	BatchTitle      string     `json:"batchTitle"`
	TemplateName    string     `json:"templateName"`
	Status          string     `json:"status"`
	IssuedAt        *time.Time `json:"issuedAt,omitempty"`
}

type CertificateRepository interface {
	UpsertTemplate(ctx context.Context, tpl *CertificateTemplate) error
	ListTemplates(ctx context.Context) ([]CertificateTemplate, error)
	DeleteTemplate(ctx context.Context, id string) error
	UpsertBatchWithRecipients(ctx context.Context, batch *CertificateBatch) error
	ListBatches(ctx context.Context) ([]CertificateBatch, error)
	VerifyByCode(ctx context.Context, code string) (*CertificateVerification, error)
}
