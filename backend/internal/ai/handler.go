package ai

import (
	"net/http"

	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/httpx"
)

type Handler struct {
	client  *Client
	authSvc *auth.Service
}

func NewHandler(client *Client, authSvc *auth.Service) *Handler {
	return &Handler{client: client, authSvc: authSvc}
}

type chatBody struct {
	Messages []Message `json:"messages"`
	// 快捷动作：general | summarize | polish | todos
	Action string `json:"action"`
}

// Chat POST /api/v1/ai/chat
func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := httpx.PhoneFromRequest(r, h.authSvc); !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var body chatBody
	if err := httpx.DecodeJSON(w, r, &body, 0); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if len(body.Messages) == 0 {
		httpx.Error(w, http.StatusBadRequest, "messages required")
		return
	}

	msgs := make([]Message, len(body.Messages))
	copy(msgs, body.Messages)

	// 根据快捷动作强化最后一条 user 提示
	if body.Action != "" && body.Action != "general" {
		last := msgs[len(msgs)-1]
		if last.Role == "user" {
			switch body.Action {
			case "summarize":
				last.Content = "请总结以下内容，给出要点列表：\n\n" + last.Content
			case "polish":
				last.Content = "请润色以下文字，保持原意，使表达更清晰专业：\n\n" + last.Content
			case "todos":
				last.Content = "请根据以下描述生成清晰的待办列表（编号）：\n\n" + last.Content
			}
			msgs[len(msgs)-1] = last
		}
	}

	reply, err := h.client.Chat(msgs)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, err.Error())
		return
	}

	httpx.OK(w, map[string]interface{}{
		"reply": reply,
		"mock":  !h.client.Enabled(),
		"model": h.client.model,
	})
}
