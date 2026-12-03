package handlers

import (
	"net/http"

	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/request"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

type ITGovernanceHandler struct {
	gov *service.ITGovernanceService
}

func NewITGovernanceHandler(gov *service.ITGovernanceService) *ITGovernanceHandler {
	return &ITGovernanceHandler{gov: gov}
}

func (h *ITGovernanceHandler) SyncCredentialRequest(w http.ResponseWriter, r *http.Request) {
	var req domain.ITCredentialRequest
	if err := request.Decode(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}
	if err := h.gov.SyncCredentialRequest(r.Context(), &req); err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, req)
}

func (h *ITGovernanceHandler) ListCredentialRequests(w http.ResponseWriter, r *http.Request) {
	items, err := h.gov.ListCredentialRequests(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, items)
}

func (h *ITGovernanceHandler) SyncSecurityAlert(w http.ResponseWriter, r *http.Request) {
	var alert domain.ITSecurityAlert
	if err := request.Decode(w, r, &alert); err != nil {
		response.Error(w, r, err)
		return
	}
	if err := h.gov.SyncSecurityAlert(r.Context(), &alert); err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, alert)
}

func (h *ITGovernanceHandler) ListSecurityAlerts(w http.ResponseWriter, r *http.Request) {
	items, err := h.gov.ListSecurityAlerts(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, items)
}
