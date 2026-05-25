package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) CreateStory(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		h.log.Warn("create story: parse form", "user_id", userID, "err", err)
		http.Error(w, "ошибка чтения формы", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("media")
	if err != nil {
		h.log.Warn("create story: no media file", "user_id", userID, "err", err)
		http.Error(w, "медиафайл обязателен", http.StatusBadRequest)
		return
	}
	if header.Size == 0 {
		http.Error(w, "файл пустой", http.StatusBadRequest)
		return
	}
	defer file.Close()

	mediaURL, err := h.saveUploadedFile(file, header)
	if err != nil {
		h.log.Warn("create story: save media", "user_id", userID, "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	story, err := h.services.Story.Create(r.Context(), userID, mediaURL, "image")
	if err != nil {
		h.log.Error("create story: db insert", "user_id", userID, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.log.Info("story created", "story_id", story.ID, "user_id", userID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) ViewStory(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	storyID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid story id", http.StatusBadRequest)
		return
	}

	if err := h.services.Story.MarkViewed(r.Context(), storyID, userID); err != nil {
		h.log.Warn("view story: mark viewed", "story_id", storyID, "user_id", userID, "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}
