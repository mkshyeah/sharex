package handler

import (
	"net/http"
)

func (h *Handler) SuggestHashtags(w http.ResponseWriter, r *http.Request) {
	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "content required", http.StatusBadRequest)
		return
	}

	tags, err := h.services.Ollama.SuggestHashtags(r.Context(), content)
	if err != nil {
		h.log.Warn("ai: suggest hashtags", "err", err)
		// Возвращаем сообщение об ошибке вместо тегов
		h.renderPartial(w, "partial/ai_tags", "ai_tags", map[string]any{
			"Error": "AI временно недоступен. Запустите: docker exec sharex-ollama-1 ollama pull llama3.2",
		})
		return
	}

	h.renderPartial(w, "partial/ai_tags", "ai_tags", map[string]any{
		"Tags": tags,
	})
}
