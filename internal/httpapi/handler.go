package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/kosamrv-ux/shortn/internal/shorten"
)

// Handler wires HTTP requests to the shorten service.
type Handler struct {
	svc     *shorten.Service
	baseURL string
}

// NewHandler returns a Handler. baseURL is used to render absolute short links.
func NewHandler(svc *shorten.Service, baseURL string) *Handler {
	return &Handler{svc: svc, baseURL: baseURL}
}

type createRequest struct {
	URL string `json:"url"`
}

type linkResponse struct {
	Code      string `json:"code"`
	URL       string `json:"url"`
	ShortURL  string `json:"short_url"`
	Visits    int64  `json:"visits"`
	CreatedAt string `json:"created_at"`
}

func (h *Handler) toResponse(l *shorten.Link) linkResponse {
	return linkResponse{
		Code:      l.Code,
		URL:       l.URL,
		ShortURL:  h.baseURL + "/" + l.Code,
		Visits:    l.Visits,
		CreatedAt: l.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Create handles POST /api/links.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	link, err := h.svc.Shorten(req.URL)
	if err != nil {
		if errors.Is(err, shorten.ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "could not shorten url")
		return
	}
	writeJSON(w, http.StatusCreated, h.toResponse(link))
}

// List handles GET /api/links.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	links, err := h.svc.List(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list links")
		return
	}
	out := make([]linkResponse, 0, len(links))
	for i := range links {
		out = append(out, h.toResponse(&links[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": out})
}

// Stats handles GET /api/links/{code}.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	link, err := h.svc.Stats(code)
	if err != nil {
		h.writeLookupError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.toResponse(link))
}

// Delete handles DELETE /api/links/{code}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if err := h.svc.Delete(code); err != nil {
		h.writeLookupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Redirect handles GET /{code} and sends the visitor to the target URL.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	target, err := h.svc.Resolve(code)
	if err != nil {
		h.writeLookupError(w, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) writeLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, shorten.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no such link")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
