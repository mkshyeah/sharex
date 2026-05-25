package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) FollowersList(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	viewerID := userIDFromCtx(r)

	profile, err := h.services.User.GetProfile(r.Context(), username, viewerID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	users, err := h.services.Follow.ListFollowers(r.Context(), profile.ID)
	if err != nil {
		h.log.Error("followers list", "username", username, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.renderPartial(w, "partial/users_list", "users_list", map[string]any{"Users": users})
}

func (h *Handler) FollowingList(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	viewerID := userIDFromCtx(r)

	profile, err := h.services.User.GetProfile(r.Context(), username, viewerID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	users, err := h.services.Follow.ListFollowing(r.Context(), profile.ID)
	if err != nil {
		h.log.Error("following list", "username", username, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.renderPartial(w, "partial/users_list", "users_list", map[string]any{"Users": users})
}

func (h *Handler) ToggleFollow(w http.ResponseWriter, r *http.Request) {
	viewerID := userIDFromCtx(r)
	username := chi.URLParam(r, "username")

	profile, err := h.services.User.GetProfile(r.Context(), username, viewerID)
	if err != nil {
		h.log.Warn("toggle follow: user not found", "username", username, "err", err)
		http.NotFound(w, r)
		return
	}
	if profile.ID == viewerID {
		http.Error(w, "cannot follow yourself", http.StatusBadRequest)
		return
	}

	isFollowing, err := h.services.Follow.Toggle(r.Context(), viewerID, profile.ID)
	if err != nil {
		h.log.Error("toggle follow", "viewer_id", viewerID, "target_id", profile.ID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("follow toggled", "viewer_id", viewerID, "target", username, "following", isFollowing)
	h.renderPartial(w, "partial/follow_button", "follow_button", map[string]any{
		"UserID":       profile.ID,
		"Username":     username,
		"IsFollowing":  isFollowing,
		"IsOwnProfile": false,
	})
}
