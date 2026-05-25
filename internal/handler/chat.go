package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ChatsPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	chats, err := h.services.Chat.ListForUser(r.Context(), userID)
	if err != nil {
		h.log.Error("chats: list for user", "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("chats page", "user_id", userID, "count", len(chats))
	h.render(w, r, "chats", map[string]any{
		"Chats":  chats,
		"UserID": userID,
	})
}

func (h *Handler) ChatRoomPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	chatID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid chat id", http.StatusBadRequest)
		return
	}

	chat, err := h.services.Chat.GetByID(r.Context(), chatID, userID)
	if err != nil {
		h.log.Warn("chat room: not found or forbidden", "chat_id", chatID, "user_id", userID, "err", err)
		http.NotFound(w, r)
		return
	}

	messages, err := h.services.Chat.ListMessages(r.Context(), chatID)
	if err != nil {
		h.log.Error("chat room: list messages", "chat_id", chatID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("chat room opened", "chat_id", chatID, "user_id", userID, "messages", len(messages))
	h.render(w, r, "chat_room", map[string]any{
		"Chat":     chat,
		"Messages": messages,
		"UserID":   userID,
	})
}

func (h *Handler) StartChat(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	otherID, err := strconv.ParseInt(r.FormValue("user_id"), 10, 64)
	if err != nil {
		h.log.Warn("start chat: invalid user_id param", "user_id", userID, "err", err)
		http.Error(w, "invalid user", http.StatusBadRequest)
		return
	}
	if otherID == userID {
		http.Error(w, "cannot chat with yourself", http.StatusBadRequest)
		return
	}

	chatID, err := h.services.Chat.GetOrCreate(r.Context(), userID, otherID)
	if err != nil {
		h.log.Error("start chat: get or create", "user_id", userID, "other_id", otherID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("chat started", "chat_id", chatID, "user_id", userID, "other_id", otherID)
	http.Redirect(w, r, "/chats/"+strconv.FormatInt(chatID, 10), http.StatusSeeOther)
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	chatID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid chat id", http.StatusBadRequest)
		return
	}

	if _, err := h.services.Chat.GetByID(r.Context(), chatID, userID); err != nil {
		h.log.Warn("send message: user not in chat", "chat_id", chatID, "user_id", userID, "err", err)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.log.Warn("send message: parse form", "chat_id", chatID, "user_id", userID, "err", err)
		http.Error(w, "ошибка чтения формы", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	var mediaURL, mediaType string
	var sharedPostID *int64

	// Шаринг поста через shared_post_id
	if sharedStr := r.FormValue("shared_post_id"); sharedStr != "" {
		if pid, e := strconv.ParseInt(sharedStr, 10, 64); e == nil {
			sharedPostID = &pid
			mediaType = "post_share"
			h.log.Info("send message: sharing post", "chat_id", chatID, "post_id", pid)
		}
	}

	// Медиафайл (изображение или аудио)
	if file, header, ferr := r.FormFile("media"); ferr == nil && header != nil && header.Size > 0 {
		defer file.Close()
		if url, saveErr := h.saveUploadedFileExtended(file, header); saveErr == nil {
			mediaURL = url
			mediaType = detectChatMediaType(header.Header.Get("Content-Type"))
			h.log.Info("send message: media uploaded", "chat_id", chatID, "type", mediaType, "url", url)
		} else {
			h.log.Warn("send message: save media failed", "chat_id", chatID, "user_id", userID, "err", saveErr)
		}
	}

	if content == "" && mediaURL == "" && sharedPostID == nil {
		http.Error(w, "message required", http.StatusBadRequest)
		return
	}

	msg, err := h.services.Chat.SendMessage(r.Context(), chatID, userID, content, mediaURL, mediaType, sharedPostID)
	if err != nil {
		h.log.Error("send message: db insert", "chat_id", chatID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("message sent", "msg_id", msg.ID, "chat_id", chatID, "user_id", userID, "type", mediaType)

	// Broadcast to other participants via SSE (rendered with UserID=0 → left-aligned)
	go h.broadcastMessage(chatID, userID, map[string]any{
		"Msg":    msg,
		"UserID": int64(0),
	})

	h.renderPartial(w, "partial/chat_message", "chat_message", map[string]any{
		"Msg":    msg,
		"UserID": userID,
	})
}

func detectChatMediaType(ct string) string {
	switch ct {
	case "audio/webm", "audio/ogg", "audio/mp4", "audio/mpeg":
		return "audio"
	default:
		return "image"
	}
}
