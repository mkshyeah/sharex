package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nav := navUserFromCtx(r)
		if nav == nil || !nav.IsAdmin {
			http.Error(w, "403 Forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.services.Admin.Stats(r.Context())
	if err != nil {
		h.log.Error("admin: stats", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	regs, _ := h.services.Admin.RegistrationsPerDay(r.Context(), 30)
	posts, _ := h.services.Admin.PostsPerDay(r.Context(), 30)
	likes, _ := h.services.Admin.LikesPerDay(r.Context(), 30)
	tags, _ := h.services.Admin.TopHashtags(r.Context(), 8)

	h.render(w, r, "admin_dashboard", map[string]any{
		"UserID": navUserFromCtx(r).ID,
		"Stats":  stats,
		"Regs":   regs,
		"Posts":  posts,
		"Likes":  likes,
		"Tags":   tags,
	})
}

func (h *Handler) AdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.services.Admin.ListUsers(r.Context())
	if err != nil {
		h.log.Error("admin: list users", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.render(w, r, "admin_users", map[string]any{
		"UserID": navUserFromCtx(r).ID,
		"Users":  users,
	})
}

func (h *Handler) AdminToggleBlock(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	nav := navUserFromCtx(r)
	if nav != nil && nav.ID == id {
		http.Error(w, "cannot block yourself", http.StatusBadRequest)
		return
	}
	blocked, err := h.services.Admin.ToggleBlock(r.Context(), id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.log.Info("admin: toggle block", "target_id", id, "blocked", blocked)
	// Return updated button via HTMX
	h.renderPartial(w, "partial/admin_block_btn", "admin_block_btn",
		map[string]any{"ID": id, "IsBlocked": blocked})
}

func (h *Handler) AdminToggleAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	nav := navUserFromCtx(r)
	if nav != nil && nav.ID == id {
		http.Error(w, "cannot change your own role", http.StatusBadRequest)
		return
	}
	isAdmin, err := h.services.Admin.ToggleAdmin(r.Context(), id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.log.Info("admin: toggle admin", "target_id", id, "is_admin", isAdmin)
	h.renderPartial(w, "partial/admin_role_btn", "admin_role_btn",
		map[string]any{"ID": id, "IsAdmin": isAdmin})
}

func (h *Handler) AdminPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.services.Admin.ListPosts(r.Context())
	if err != nil {
		h.log.Error("admin: list posts", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.render(w, r, "admin_posts", map[string]any{
		"UserID": navUserFromCtx(r).ID,
		"Posts":  posts,
	})
}

func (h *Handler) AdminDeletePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := h.services.Admin.DeletePost(r.Context(), id); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.log.Info("admin: post deleted", "post_id", id)
	w.WriteHeader(http.StatusOK) // HTMX will remove the row via hx-swap="delete"
}
