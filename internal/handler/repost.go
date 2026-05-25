package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ToggleRepost(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	reposted, err := h.services.Repost.Toggle(r.Context(), userID, postID)
	if err != nil {
		h.log.Error("toggle repost", "post_id", postID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("repost toggled", "post_id", postID, "user_id", userID, "reposted", reposted)
	h.renderPartial(w, "partial/repost_button", "repost_button", map[string]any{
		"PostID":       postID,
		"RepostedByMe": reposted,
	})
}
