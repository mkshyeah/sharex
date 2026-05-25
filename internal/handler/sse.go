package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// SSEPayload is the JSON envelope sent to SSE clients.
type SSEPayload struct {
	SenderID int64  `json:"sid"`
	HTML     string `json:"html"`
}

// ChatEvents streams new chat messages to connected browsers via SSE.
func (h *Handler) ChatEvents(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	chatID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if _, err := h.services.Chat.GetByID(r.Context(), chatID, userID); err != nil {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := h.hub.Subscribe(chatID)
	defer h.hub.Unsubscribe(chatID, ch)

	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		case payload, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

// broadcastMessage renders the message HTML for all other chat participants
// and publishes it via the hub.
func (h *Handler) broadcastMessage(chatID, senderID int64, data any) {
	var buf bytes.Buffer
	if err := h.tmpls["partial/chat_message"].ExecuteTemplate(&buf, "chat_message", data); err != nil {
		h.log.Warn("broadcast: render chat_message", "err", err)
		return
	}
	payload, _ := json.Marshal(SSEPayload{SenderID: senderID, HTML: buf.String()})
	h.hub.Publish(chatID, string(payload))
}
