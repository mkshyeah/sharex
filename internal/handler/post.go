package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	tab := r.URL.Query().Get("tab")

	var posts []any
	var err error

	switch tab {
	case "following":
		pp, e := h.services.Post.ListFollowing(r.Context(), userID)
		posts, err = toAny(pp), e
	case "trending":
		pp, e := h.services.Post.ListTrending(r.Context(), userID)
		posts, err = toAny(pp), e
	default:
		tab = "all"
		pp, e := h.services.Post.List(r.Context(), userID)
		posts, err = toAny(pp), e
	}

	if err != nil {
		h.log.Error("index: list posts", "tab", tab, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	stories, err := h.services.Story.ListActive(r.Context(), userID)
	if err != nil {
		h.log.Warn("index: list stories", "user_id", userID, "err", err)
	}

	top5, err := h.services.Post.TopByLikes(r.Context(), userID, 5)
	if err != nil {
		h.log.Warn("index: top5", "user_id", userID, "err", err)
	}

	h.render(w, r, "index", map[string]any{
		"Posts":   posts,
		"UserID":  userID,
		"Tab":     tab,
		"Stories": stories,
		"Top5":    top5,
	})
}

func (h *Handler) HashtagPage(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	tag := chi.URLParam(r, "tag")

	posts, err := h.services.Post.ListByHashtag(r.Context(), tag, userID)
	if err != nil {
		h.log.Error("hashtag: list posts", "tag", tag, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	h.render(w, r, "hashtag", map[string]any{
		"Posts":   posts,
		"Hashtag": tag,
		"UserID":  userID,
	})
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	_ = r.ParseMultipartForm(5 << 20)

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "content required", http.StatusBadRequest)
		return
	}

	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil && header != nil && header.Size > 0 {
		defer file.Close()
		if url, saveErr := h.saveUploadedFile(file, header); saveErr == nil {
			imageURL = url
		} else {
			h.log.Warn("create post: save image", "user_id", userID, "err", saveErr)
		}
	}

	post, err := h.services.Post.Create(r.Context(), userID, content, imageURL)
	if err != nil {
		h.log.Error("create post", "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("post created", "post_id", post.ID, "user_id", userID)
	h.renderPartial(w, "partial/post_card", "post_card", map[string]any{
		"Post":   post,
		"UserID": userID,
	})
}

func (h *Handler) ToggleLike(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	liked, count, err := h.services.Post.ToggleLike(r.Context(), postID, userID)
	if err != nil {
		h.log.Error("toggle like", "post_id", postID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.renderPartial(w, "partial/like_button", "like_button", map[string]any{
		"PostID":    postID,
		"LikeCount": count,
		"LikedByMe": liked,
	})
}

func (h *Handler) ToggleBookmark(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	saved, err := h.services.Bookmark.Toggle(r.Context(), userID, postID)
	if err != nil {
		h.log.Error("toggle bookmark", "post_id", postID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.renderPartial(w, "partial/bookmark_button", "bookmark_button", map[string]any{
		"PostID":         postID,
		"BookmarkedByMe": saved,
	})
}

func toAny[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}
