package handler

import "net/http"

func (h *Handler) NotificationsPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	notifs, err := h.services.Notification.List(r.Context(), userID)
	if err != nil {
		h.log.Error("notifications: list", "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_ = h.services.Notification.MarkAllRead(r.Context(), userID)

	h.render(w, r, "notifications", map[string]any{
		"Notifications": notifs,
		"UserID":        userID,
	})
}

func (h *Handler) NotificationCount(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	count, err := h.services.Notification.UnreadCount(r.Context(), userID)
	if err != nil {
		h.log.Warn("notifications: count", "user_id", userID, "err", err)
		count = 0
	}
	h.renderPartial(w, "partial/notification_badge", "notification_badge",
		map[string]any{"Count": count})
}

func (h *Handler) BookmarksPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	posts, err := h.services.Bookmark.List(r.Context(), userID)
	if err != nil {
		h.log.Error("bookmarks: list", "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("bookmarks page", "user_id", userID, "count", len(posts))
	h.render(w, r, "bookmarks", map[string]any{
		"Posts":  posts,
		"UserID": userID,
	})
}
