package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/fymd/personal-assistant/backend/internal/httpx"
)

const (
	ipWindow     = time.Minute
	ipMaxSendReq = 10
)

type Handler struct {
	svc    *Service
	ipMu   sync.Mutex
	ipHits map[string][]time.Time
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc:    svc,
		ipHits: make(map[string][]time.Time),
	}
}

type sendCodeRequest struct {
	Phone string `json:"phone"`
}

type loginRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

func (h *Handler) allowIP(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now()
	cutoff := now.Add(-ipWindow)

	h.ipMu.Lock()
	defer h.ipMu.Unlock()

	// 定期清理已过期 IP 窗口
	if len(h.ipHits) > 1000 {
		for k, times := range h.ipHits {
			if len(times) == 0 || times[len(times)-1].Before(cutoff) {
				delete(h.ipHits, k)
			}
		}
	}

	hits := h.ipHits[ip]
	kept := hits[:0]
	for _, t := range hits {
		if !t.Before(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= ipMaxSendReq {
		h.ipHits[ip] = kept
		return false
	}
	kept = append(kept, now)
	h.ipHits[ip] = kept
	return true
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if p := strings.TrimSpace(parts[0]); p != "" {
			return p
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// SendCode POST /api/v1/auth/send-code
func (h *Handler) SendCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req sendCodeRequest
	if err := httpx.DecodeJSON(w, r, &req, 0); err != nil || strings.TrimSpace(req.Phone) == "" {
		httpx.Error(w, http.StatusBadRequest, "phone is required")
		return
	}

	if !h.allowIP(r) {
		httpx.Error(w, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	if _, err := h.svc.SendCode(req.Phone); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	data := map[string]string{}
	if h.svc.SMSProviderName() == "mock" {
		data["hint"] = "开发环境 mock 短信，请查看服务端日志中的验证码"
	}

	httpx.OK(w, data)
}

// Login POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginRequest
	if err := httpx.DecodeJSON(w, r, &req, 0); err != nil || strings.TrimSpace(req.Phone) == "" || strings.TrimSpace(req.Code) == "" {
		httpx.Error(w, http.StatusBadRequest, "phone and code are required")
		return
	}

	token, err := h.svc.Login(req.Phone, req.Code)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	httpx.OK(w, map[string]interface{}{
		"token":      token,
		"phone":      strings.TrimSpace(req.Phone),
		"expires_in": int(h.svc.AccessTTL().Seconds()),
	})
}
