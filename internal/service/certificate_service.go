package service

import (
	"context"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/domain"
)

type CertificateService struct {
	repo domain.CertificateRepository
}

func NewCertificateService(repo domain.CertificateRepository) *CertificateService {
	return &CertificateService{repo: repo}
}

func (s *CertificateService) UpsertTemplate(ctx context.Context, tpl *domain.CertificateTemplate) error {
	if tpl.Name == "" || tpl.BackgroundURL == "" {
		return apperror.Validation("template name and backgroundUrl are required", nil)
	}
	return s.repo.UpsertTemplate(ctx, tpl)
}

func (s *CertificateService) ListTemplates(ctx context.Context) ([]domain.CertificateTemplate, error) {
	return s.repo.ListTemplates(ctx)
}

func (s *CertificateService) DeleteTemplate(ctx context.Context, id string) error {
	if id == "" {
		return apperror.Validation("template id is required", nil)
	}
	return s.repo.DeleteTemplate(ctx, id)
}

func (s *CertificateService) SyncBatch(ctx context.Context, batch *domain.CertificateBatch) error {
	if batch.TemplateID == "" || batch.Title == "" {
		return apperror.Validation("templateId and title are required", nil)
	}
	return s.repo.UpsertBatchWithRecipients(ctx, batch)
}

func (s *CertificateService) ListBatches(ctx context.Context) ([]domain.CertificateBatch, error) {
	return s.repo.ListBatches(ctx)
}

func (s *CertificateService) VerifyByCode(ctx context.Context, code string) (*domain.CertificateVerification, error) {
	if code == "" {
		return nil, apperror.Validation("certificate code is required", nil)
	}
	return s.repo.VerifyByCode(ctx, code)
}
