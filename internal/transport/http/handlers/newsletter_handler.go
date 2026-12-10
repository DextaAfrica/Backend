package handlers

import (
	"net/http"
	"time"

	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/request"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

type NewsletterHandler struct {
	newsletter *service.NewsletterService
}

func NewNewsletterHandler(newsletter *service.NewsletterService) *NewsletterHandler {
	return &NewsletterHandler{newsletter: newsletter}
}

type subscriberResponse struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	FirstName    string    `json:"firstName,omitempty"`
	LastName     string    `json:"lastName,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	Company      string    `json:"company,omitempty"`
	DatabaseID   string    `json:"databaseId,omitempty"`
	Category     string    `json:"category"`
	Notes        string    `json:"notes,omitempty"`
	Status       string    `json:"status"`
	SubscribedAt time.Time `json:"subscribedAt"`
}

func toSubscriberResponse(s *domain.Subscriber) subscriberResponse {
	return subscriberResponse{
		ID:           s.ID,
		Email:        s.Email,
		FirstName:    s.FirstName,
		LastName:     s.LastName,
		Phone:        s.Phone,
		Company:      s.Company,
		DatabaseID:   s.DatabaseID,
		Category:     s.Category,
		Notes:        s.Notes,
		Status:       string(s.Status),
		SubscribedAt: s.SubscribedAt,
	}
}

func (h *NewsletterHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var req request.SubscribeRequest
	if err := request.Decode(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	sub, err := h.newsletter.SubscribeWithDetails(r.Context(), &domain.Subscriber{
		Email:      req.Email,
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Phone:      req.Phone,
		Company:    req.Company,
		DatabaseID: req.DatabaseID,
		Category:   req.Category,
		Notes:      req.Notes,
	})
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, toSubscriberResponse(sub))
}

func (h *NewsletterHandler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	var req request.UnsubscribeRequest
	if err := request.Decode(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.newsletter.Unsubscribe(r.Context(), req.Email); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

func (h *NewsletterHandler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	perPage := queryInt(r, "perPage", 20)
	q := r.URL.Query()
	filter := domain.SubscriberFilter{
		Category:   q.Get("category"),
		DatabaseID: q.Get("databaseId"),
		Status:     q.Get("status"),
		Query:      q.Get("q"),
	}

	result, err := h.newsletter.ListFiltered(r.Context(), filter, page, perPage)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	out := make([]subscriberResponse, len(result.Items))
	for i := range result.Items {
		out[i] = toSubscriberResponse(&result.Items[i])
	}
	response.Paginated(w, out, response.Meta{
		Page: result.Page, PerPage: result.PerPage,
		TotalItems: result.TotalItems, TotalPages: result.TotalPages(),
	})
}
