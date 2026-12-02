package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/request"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

type CertificateHandler struct {
	certs *service.CertificateService
}

func NewCertificateHandler(certs *service.CertificateService) *CertificateHandler {
	return &CertificateHandler{certs: certs}
}

func (h *CertificateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	items, err := h.certs.ListTemplates(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, items)
}

func (h *CertificateHandler) UpsertTemplate(w http.ResponseWriter, r *http.Request) {
	var tpl domain.CertificateTemplate
	if err := request.Decode(w, r, &tpl); err != nil {
		response.Error(w, r, err)
		return
	}
	if err := h.certs.UpsertTemplate(r.Context(), &tpl); err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, tpl)
}

func (h *CertificateHandler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.certs.DeleteTemplate(r.Context(), id); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

func (h *CertificateHandler) ListBatches(w http.ResponseWriter, r *http.Request) {
	items, err := h.certs.ListBatches(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, items)
}

func (h *CertificateHandler) SyncBatch(w http.ResponseWriter, r *http.Request) {
	var batch domain.CertificateBatch
	if err := request.Decode(w, r, &batch); err != nil {
		response.Error(w, r, err)
		return
	}
	if err := h.certs.SyncBatch(r.Context(), &batch); err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, batch)
}

func (h *CertificateHandler) Verify(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	v, err := h.certs.VerifyByCode(r.Context(), code)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, v)
}
