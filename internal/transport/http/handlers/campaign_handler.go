package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/middleware"
	"github.com/DextaAfrica/Backend/internal/transport/http/request"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

type CampaignHandler struct {
	campaigns *service.CampaignService
}

func NewCampaignHandler(campaigns *service.CampaignService) *CampaignHandler {
	return &CampaignHandler{campaigns: campaigns}
}

// Admin: POST /admin/campaigns
// Queues a bulk email campaign asynchronously and returns 202 Accepted immediately
// so HTTP/2 proxies never time out during large deliveries.
func (h *CampaignHandler) Queue(w http.ResponseWriter, r *http.Request) {
	var req service.QueueCampaignInput
	if err := request.Decode(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	actor := strings.TrimSpace(r.Header.Get("X-Actor-Email"))
	if actor == "" {
		actor = middleware.AdminIDFromContext(r.Context())
	}
	req.CreatedBy = actor

	campaign, err := h.campaigns.QueueCampaign(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.JSON(w, http.StatusAccepted, map[string]any{
		"success":  true,
		"campaign": campaign,
	})
}

// Admin: GET /admin/campaigns/active-tasks
func (h *CampaignHandler) ListActiveTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.campaigns.ListActiveTasks(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.OK(w, map[string]any{
		"tasks": tasks,
	})
}

// Admin: GET /admin/campaigns/{id}
func (h *CampaignHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	campaign, err := h.campaigns.GetCampaign(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.OK(w, map[string]any{
		"campaign": campaign,
	})
}

// Admin: POST /admin/campaigns/{id}/pause
func (h *CampaignHandler) Pause(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	campaign, err := h.campaigns.PauseCampaign(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.OK(w, map[string]any{
		"success":  true,
		"campaign": campaign,
	})
}

// Admin: POST /admin/campaigns/{id}/resume
func (h *CampaignHandler) Resume(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	campaign, err := h.campaigns.ResumeCampaign(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.OK(w, map[string]any{
		"success":  true,
		"campaign": campaign,
	})
}

// Admin: POST /admin/campaigns/{id}/cancel
func (h *CampaignHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	campaign, err := h.campaigns.CancelCampaign(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.OK(w, map[string]any{
		"success":  true,
		"campaign": campaign,
	})
}
