package membership

import (
	"net/http"
	"strings"

	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/httpx"
)

type Handler struct {
	store            *Store
	authSvc          *auth.Service
	allowDevActivate bool
}

func NewHandler(store *Store, authSvc *auth.Service, allowDevActivate bool) *Handler {
	return &Handler{
		store:            store,
		authSvc:          authSvc,
		allowDevActivate: allowDevActivate,
	}
}

// ServeHTTP 挂载 /api/v1/membership 与 /api/v1/membership/
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	phone, ok := httpx.PhoneFromRequest(r, h.authSvc)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/membership")
	path = strings.Trim(path, "/")

	switch {
	case path == "" && r.Method == http.MethodGet:
		h.get(w, phone)
	case path == "activate" && r.Method == http.MethodPost:
		h.activate(w, r, phone)
	default:
		httpx.Error(w, http.StatusNotFound, "not found")
	}
}

func (h *Handler) get(w http.ResponseWriter, phone string) {
	st, err := h.store.GetStatus(phone)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.OK(w, st)
}

func (h *Handler) activate(w http.ResponseWriter, r *http.Request, phone string) {
	if !h.allowDevActivate {
		httpx.Error(w, http.StatusForbidden, "membership activation is disabled in production")
		return
	}
	var req ActivateRequest
	if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	st, err := h.store.Activate(phone, req.Tier, req.Days)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.OK(w, map[string]interface{}{
		"status": st,
		"note":   "开发占位接口，未对接真实支付",
	})
}
