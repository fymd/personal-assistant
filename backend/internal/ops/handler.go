package ops

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/httpx"
)

type Handler struct {
	store   *Store
	authSvc *auth.Service
	hub     *SignalHub
}

func NewHandler(store *Store, authSvc *auth.Service) *Handler {
	return &Handler{
		store:   store,
		authSvc: authSvc,
		hub:     NewSignalHub(),
	}
}

// ServeHTTP 挂载 /api/v1/ops/...
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	phone, ok := httpx.PhoneFromRequest(r, h.authSvc)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/ops")
	path = strings.Trim(path, "/")

	if path == "remote-desktop" || strings.HasPrefix(path, "remote-desktop/") {
		h.handleRemoteDesktop(w, r, phone, path)
		return
	}
	if path == "history" || strings.HasPrefix(path, "history/") {
		h.handleHistory(w, r, phone, path)
		return
	}

	httpx.Error(w, http.StatusNotFound, "not found")
}

func (h *Handler) handleHistory(w http.ResponseWriter, r *http.Request, phone, path string) {
	id := strings.TrimPrefix(path, "history")
	id = strings.Trim(id, "/")

	if id == "" {
		switch r.Method {
		case http.MethodGet:
			tool := r.URL.Query().Get("tool")
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			list, err := h.store.ListHistory(phone, tool, limit)
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			httpx.OK(w, list)
		case http.MethodPost:
			var req CreateHistoryRequest
			if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
				httpx.Error(w, http.StatusBadRequest, "invalid body")
				return
			}
			hist, err := h.store.CreateHistory(phone, req)
			if err != nil {
				if errors.Is(err, ErrValidation) {
					httpx.Error(w, http.StatusBadRequest, err.Error())
					return
				}
				httpx.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			httpx.OK(w, hist)
		default:
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	if strings.Contains(id, "/") {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}

	if r.Method == http.MethodDelete {
		if err := h.store.DeleteHistory(phone, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.Error(w, http.StatusNotFound, "not found")
				return
			}
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		httpx.OK(w, nil)
		return
	}
	httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *Handler) handleRemoteDesktop(w http.ResponseWriter, r *http.Request, phone, path string) {
	rest := strings.TrimPrefix(path, "remote-desktop")
	rest = strings.Trim(rest, "/")

	if rest == "sessions" || strings.HasPrefix(rest, "sessions/") {
		h.handleSessions(w, r, phone, rest)
		return
	}

	if strings.Contains(rest, "/") {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}

	id := rest
	if id == "" {
		switch r.Method {
		case http.MethodGet:
			list, err := h.store.ListProfiles(phone)
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			httpx.OK(w, list)
		case http.MethodPost:
			var req CreateProfileRequest
			if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
				httpx.Error(w, http.StatusBadRequest, "invalid body")
				return
			}
			p, err := h.store.CreateProfile(phone, req)
			if err != nil {
				if errors.Is(err, ErrValidation) {
					httpx.Error(w, http.StatusBadRequest, err.Error())
					return
				}
				httpx.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			httpx.OK(w, p)
		default:
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		p, err := h.store.GetProfile(phone, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.Error(w, http.StatusNotFound, "not found")
				return
			}
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		httpx.OK(w, p)
	case http.MethodPut, http.MethodPatch:
		var req UpdateProfileRequest
		if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid body")
			return
		}
		p, err := h.store.UpdateProfile(phone, id, req)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.Error(w, http.StatusNotFound, "not found")
				return
			}
			if errors.Is(err, ErrValidation) {
				httpx.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		httpx.OK(w, p)
	case http.MethodDelete:
		if err := h.store.DeleteProfile(phone, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.Error(w, http.StatusNotFound, "not found")
				return
			}
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		httpx.OK(w, nil)
	default:
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleSessions(w http.ResponseWriter, r *http.Request, phone, rest string) {
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 1 {
		if r.Method != http.MethodPost {
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req CreateSessionRequest
		// 创建会话允许空 Body，若传了合法 JSON 则解析
		if r.ContentLength != 0 {
			if err := httpx.DecodeJSON(w, r, &req, 0); err != nil {
				httpx.Error(w, http.StatusBadRequest, "invalid body")
				return
			}
		}
		s := h.hub.Create(phone, req)
		httpx.OK(w, s.Public())
		return
	}

	sessionID := parts[1]
	if len(parts) == 2 {
		switch r.Method {
		case http.MethodGet:
			s, err := h.hub.Get(sessionID, phone)
			if err != nil {
				h.writeSessionErr(w, err)
				return
			}
			httpx.OK(w, s.Public())
		case http.MethodDelete:
			if err := h.hub.Delete(sessionID, phone); err != nil {
				h.writeSessionErr(w, err)
				return
			}
			httpx.OK(w, nil)
		default:
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	if len(parts) == 3 && parts[2] == "signal" {
		role := r.URL.Query().Get("role")
		if role == "" {
			role = "viewer"
		}
		if role != "viewer" && role != "agent" {
			httpx.Error(w, http.StatusBadRequest, "role must be viewer or agent")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var msg SignalMessage
			if err := httpx.DecodeJSON(w, r, &msg, 0); err != nil {
				httpx.Error(w, http.StatusBadRequest, "invalid body")
				return
			}
			if msg.Type == "" {
				httpx.Error(w, http.StatusBadRequest, "type required")
				return
			}
			if err := h.hub.Post(sessionID, phone, role, msg); err != nil {
				h.writeSessionErr(w, err)
				return
			}
			httpx.OK(w, nil)
		case http.MethodGet:
			since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
			msgs, err := h.hub.Poll(sessionID, phone, role, since)
			if err != nil {
				h.writeSessionErr(w, err)
				return
			}
			httpx.OK(w, msgs)
		default:
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	httpx.Error(w, http.StatusNotFound, "not found")
}

func (h *Handler) writeSessionErr(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrSessionForbidden) {
		httpx.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	httpx.Error(w, http.StatusNotFound, "session not found or expired")
}
