package handler

import (
	"net/http"

	"sharex/internal/domain"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	viewerID := userIDFromCtx(r)

	profile, err := h.services.User.GetProfile(r.Context(), username, viewerID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	profile.IsOwnProfile = profile.ID == viewerID

	tab := r.URL.Query().Get("tab")
	if tab != "reposts" {
		tab = "posts"
	}

	posts, err := h.services.Post.ListByUser(r.Context(), profile.ID, viewerID)
	if err != nil {
		h.log.Error("list user posts", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	reposts, err := h.services.Repost.ListByUser(r.Context(), profile.ID, viewerID)
	if err != nil {
		h.log.Error("list user reposts", "err", err)
	}

	h.render(w, r, "profile", map[string]any{
		"Profile": profile,
		"Posts":   posts,
		"Reposts": reposts,
		"Tab":     tab,
		"UserID":  viewerID,
	})
}

func (h *Handler) EditProfile(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	bio := r.FormValue("bio")
	username := r.FormValue("username")

	var avatarURL string
	file, header, err := r.FormFile("avatar")
	if err == nil && header != nil && header.Size > 0 {
		defer file.Close()
		if url, saveErr := h.saveUploadedFile(file, header); saveErr == nil {
			avatarURL = url
		} else {
			h.log.Warn("save avatar", "err", saveErr)
		}
	}

	if err := h.services.User.UpdateProfile(r.Context(), userID, bio, avatarURL); err != nil {
		h.log.Error("update profile", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/users/"+username, http.StatusSeeOther)
}

func (h *Handler) SearchPage(w http.ResponseWriter, r *http.Request) {
	viewerID := userIDFromCtx(r)
	query := r.URL.Query().Get("q")
	searchType := r.URL.Query().Get("type")
	if searchType == "" {
		searchType = "users"
	}

	var users []domain.UserProfile
	var posts []domain.Post

	if query != "" {
		var err error
		if searchType == "posts" {
			posts, err = h.services.Post.Search(r.Context(), query, viewerID)
		} else {
			users, err = h.services.User.Search(r.Context(), query, viewerID)
		}
		if err != nil {
			h.log.Error("search", "type", searchType, "err", err)
		}
	}

	h.render(w, r, "search", map[string]any{
		"Users":      users,
		"Posts":      posts,
		"Query":      query,
		"SearchType": searchType,
		"UserID":     viewerID,
		"ViewerID":   viewerID,
	})
}
