package memo

import (
	"errors"
	"net/http"
	"strings"

	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/httpx"
)

type Handler struct {
	store   *Store
	authSvc *auth.Service
}

func NewHandler(store *Store, authSvc *auth.Service) *Handler {
	return &Handler{store: store, authSvc: authSvc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	phone, ok := httpx.PhoneFromRequest(r, h.authSvc)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/memos")
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.list(w, r, phone)
		case http.MethodPost:
			h.create(w, r, phone)
		default:
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	if strings.HasSuffix(path, "/complete") {
		id := strings.Trim(strings.TrimSuffix(path, "/complete"), "/")
		if id == "" || strings.Contains(id, "/") {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		if r.Method == http.MethodPatch || r.Method == http.MethodPost {
			h.toggleComplete(w, phone, id)
			return
		}
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if strings.Contains(path, "/") {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}

	id := path
	switch r.Method {
	case http.MethodGet:
		h.get(w, phone, id)
	case http.MethodPut, http.MethodPatch:
		h.update(w, r, phone, id)
	case http.MethodDelete:
		h.delete(w, phone, id)
	default:
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request, phone string) {
	filter := r.URL.Query().Get("filter")
	list, err := h.store.List(phone, filter)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, list)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request, phone string) {
	var req CreateMemoRequest
	if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	m, err := h.store.Create(phone, req)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.OK(w, m)
}

func (h *Handler) get(w http.ResponseWriter, phone, id string) {
	m, err := h.store.Get(phone, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, m)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request, phone, id string) {
	var req UpdateMemoRequest
	if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	m, err := h.store.Update(phone, id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, m)
}

func (h *Handler) delete(w http.ResponseWriter, phone, id string) {
	if err := h.store.Delete(phone, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, nil)
}

func (h *Handler) toggleComplete(w http.ResponseWriter, phone, id string) {
	m, err := h.store.ToggleComplete(phone, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, m)
}
