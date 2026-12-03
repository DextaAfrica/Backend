package service

import (
	"context"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/domain"
)

type ITGovernanceService struct {
	repo domain.ITGovernanceRepository
}

func NewITGovernanceService(repo domain.ITGovernanceRepository) *ITGovernanceService {
	return &ITGovernanceService{repo: repo}
}

func (s *ITGovernanceService) SyncCredentialRequest(ctx context.Context, req *domain.ITCredentialRequest) error {
	if req.TicketNumber == "" || req.RequesterEmail == "" {
		return apperror.Validation("ticketNumber and requesterEmail are required", nil)
	}
	return s.repo.UpsertCredentialRequest(ctx, req)
}

func (s *ITGovernanceService) ListCredentialRequests(ctx context.Context) ([]domain.ITCredentialRequest, error) {
	return s.repo.ListCredentialRequests(ctx)
}

func (s *ITGovernanceService) SyncSecurityAlert(ctx context.Context, alert *domain.ITSecurityAlert) error {
	if alert.UserEmail == "" || alert.Title == "" {
		return apperror.Validation("userEmail and title are required", nil)
	}
	return s.repo.UpsertSecurityAlert(ctx, alert)
}

func (s *ITGovernanceService) ListSecurityAlerts(ctx context.Context) ([]domain.ITSecurityAlert, error) {
	return s.repo.ListSecurityAlerts(ctx)
}
