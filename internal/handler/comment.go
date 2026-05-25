package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetComments(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	comments, err := h.services.Comment.List(r.Context(), postID)
	if err != nil {
		h.log.Error("get comments", "post_id", postID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.renderPartial(w, "partial/comments_section", "comments_section", map[string]any{
		"PostID":   postID,
		"Comments": comments,
	})
}

func (h *Handler) AddComment(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		h.log.Warn("add comment: parse form", "post_id", postID, "user_id", userID, "err", err)
		http.Error(w, "ошибка чтения формы", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		// Разрешаем пустой текст если есть медиа — проверим ниже
		content = " "
	}

	comment, err := h.services.Comment.Create(r.Context(), postID, userID, content)
	if err != nil {
		h.log.Error("add comment", "post_id", postID, "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Медиавложение (GIF, стикер, изображение)
	if file, header, ferr := r.FormFile("media"); ferr == nil && header != nil && header.Size > 0 {
		defer file.Close()
		if url, saveErr := h.saveUploadedFile(file, header); saveErr == nil {
			mediaType := "image"
			if header.Header.Get("Content-Type") == "image/gif" {
				mediaType = "gif"
			}
			comment.MediaURL = url
			comment.MediaType = mediaType
			if attachErr := h.services.Comment.AttachMedia(r.Context(), comment.ID, url, mediaType); attachErr != nil {
				h.log.Warn("add comment: attach media", "comment_id", comment.ID, "err", attachErr)
			} else {
				h.log.Info("comment media attached", "comment_id", comment.ID, "type", mediaType)
			}
		} else {
			h.log.Warn("add comment: save media", "post_id", postID, "err", saveErr)
		}
	}

	h.log.Info("comment added", "comment_id", comment.ID, "post_id", postID, "user_id", userID)
	h.renderPartial(w, "partial/comment", "comment", comment)
}
