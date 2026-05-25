package handler

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"sharex/internal/service"
	"sharex/internal/ws"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	services *service.Services
	tmpls    map[string]*template.Template
	log      *slog.Logger
	hub      *ws.Hub
}

var (
	reHashtag  = regexp.MustCompile(`#(\w+)`)
	reMention  = regexp.MustCompile(`@(\w+)`)
)

var templateFuncs = template.FuncMap{
	"add": func(a, b int) int { return a + b },
	"toJSON": func(v any) (template.JS, error) {
		b, err := json.Marshal(v)
		return template.JS(b), err
	},
	"truncate": func(s string, n int) string {
		runes := []rune(s)
		if len(runes) <= n {
			return s
		}
		return string(runes[:n]) + "…"
	},
	// dict builds map[string]any from k/v pairs for sub-template calls.
	"dict": func(pairs ...any) (map[string]any, error) {
		if len(pairs)%2 != 0 {
			return nil, errors.New("dict: odd number of arguments")
		}
		m := make(map[string]any, len(pairs)/2)
		for i := 0; i < len(pairs); i += 2 {
			m[fmt.Sprint(pairs[i])] = pairs[i+1]
		}
		return m, nil
	},
	// initial returns the uppercased first rune (for avatar placeholders).
	"initial": func(s string) string {
		for _, r := range s {
			return strings.ToUpper(string(r))
		}
		return "?"
	},
	// renderContent escapes HTML then makes #hashtags and @mentions into clickable links.
	"renderContent": func(content string) template.HTML {
		safe := html.EscapeString(content)
		safe = reHashtag.ReplaceAllStringFunc(safe, func(m string) string {
			tag := strings.TrimPrefix(m, "#")
			return `<a href="/hashtag/` + tag + `" class="text-indigo-400 hover:underline font-medium">#` + tag + `</a>`
		})
		safe = reMention.ReplaceAllStringFunc(safe, func(m string) string {
			user := strings.TrimPrefix(m, "@")
			return `<a href="/users/` + user + `" class="text-indigo-400 hover:underline font-medium">@` + user + `</a>`
		})
		return template.HTML(safe)
	},
}

func New(services *service.Services, log *slog.Logger) *Handler {
	h := &Handler{services: services, log: log, hub: ws.NewHub()}
	if err := os.MkdirAll(filepath.Join("static", "uploads"), 0755); err != nil {
		log.Warn("create uploads dir", "err", err)
	}
	h.loadTemplates()
	return h
}

func (h *Handler) loadTemplates() {
	h.tmpls = make(map[string]*template.Template)

	partials := []string{
		"templates/partials/post_card.html",
		"templates/partials/like_button.html",
		"templates/partials/follow_button.html",
		"templates/partials/bookmark_button.html",
		"templates/partials/repost_button.html",
		"templates/partials/comment.html",
		"templates/partials/comments_section.html",
		"templates/partials/notification_item.html",
		"templates/partials/stories_bar.html",
		"templates/partials/top5_sidebar.html",
		"templates/partials/chat_message.html",
		"templates/partials/users_list.html",
		"templates/partials/admin_block_btn.html",
		"templates/partials/admin_role_btn.html",
	}

	pages := []string{"index", "login", "register", "profile", "search",
		"bookmarks", "notifications", "hashtag", "chats", "chat_room",
		"admin_dashboard", "admin_users", "admin_posts"}
	for _, name := range pages {
		files := append(
			[]string{"templates/base.html", "templates/" + name + ".html"},
			partials...,
		)
		h.tmpls[name] = template.Must(
			template.New("").Funcs(templateFuncs).ParseFiles(files...),
		)
	}

	// HTMX partials
	h.tmpls["partial/post_card"] = template.Must(
		template.New("").Funcs(templateFuncs).ParseFiles(partials...))
	h.tmpls["partial/like_button"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/like_button.html"))
	h.tmpls["partial/follow_button"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/follow_button.html"))
	h.tmpls["partial/bookmark_button"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/bookmark_button.html"))
	h.tmpls["partial/repost_button"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/repost_button.html"))
	h.tmpls["partial/comment"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/comment.html"))
	h.tmpls["partial/comments_section"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/comments_section.html", "templates/partials/comment.html"))
	h.tmpls["partial/notification_badge"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/notification_badge.html"))
	h.tmpls["partial/chat_message"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/chat_message.html"))
	h.tmpls["partial/users_list"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/users_list.html"))
	h.tmpls["partial/ai_tags"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/ai_tags.html"))
	h.tmpls["partial/admin_block_btn"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/admin_block_btn.html"))
	h.tmpls["partial/admin_role_btn"] = template.Must(template.New("").Funcs(templateFuncs).
		ParseFiles("templates/partials/admin_role_btn.html"))
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(h.StructuredLogger)
	r.Use(middleware.Recoverer)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	r.Get("/login", h.LoginPage)
	r.Post("/login", h.Login)
	r.Get("/register", h.RegisterPage)
	r.Post("/register", h.Register)
	r.Get("/logout", h.Logout)

	r.Group(func(r chi.Router) {
		r.Use(h.AuthMiddleware)

		// Feed
		r.Get("/", h.IndexPage)
		r.Get("/hashtag/{tag}", h.HashtagPage)

		// Posts
		r.Post("/posts", h.CreatePost)
		r.Post("/posts/{id}/like", h.ToggleLike)
		r.Post("/posts/{id}/bookmark", h.ToggleBookmark)
		r.Post("/posts/{id}/repost", h.ToggleRepost)
		r.Get("/posts/{id}/comments", h.GetComments)
		r.Post("/posts/{id}/comments", h.AddComment)

		// Users
		r.Get("/search", h.SearchPage)
		r.Get("/users/{username}", h.ProfilePage)
		r.Post("/users/{username}/follow", h.ToggleFollow)
		r.Get("/users/{username}/followers", h.FollowersList)
		r.Get("/users/{username}/following", h.FollowingList)
		r.Post("/profile/edit", h.EditProfile)

		// Bookmarks
		r.Get("/bookmarks", h.BookmarksPage)

		// Notifications
		r.Get("/notifications", h.NotificationsPage)
		r.Get("/notifications/count", h.NotificationCount)

		// Stories
		r.Post("/stories", h.CreateStory)
		r.Post("/stories/{id}/view", h.ViewStory)

		// AI
		r.Post("/api/suggest-tags", h.SuggestHashtags)

		// Admin
		r.Route("/admin", func(r chi.Router) {
			r.Use(h.adminOnly)
			r.Get("/", h.AdminDashboard)
			r.Get("/users", h.AdminUsers)
			r.Post("/users/{id}/block", h.AdminToggleBlock)
			r.Post("/users/{id}/toggle-admin", h.AdminToggleAdmin)
			r.Get("/posts", h.AdminPosts)
			r.Delete("/posts/{id}", h.AdminDeletePost)
		})

		// Chats
		r.Get("/chats", h.ChatsPage)
		r.Post("/chats/start", h.StartChat)
		r.Get("/chats/{id}", h.ChatRoomPage)
		r.Post("/chats/{id}/messages", h.SendMessage)
		r.Get("/chats/{id}/events", h.ChatEvents)
	})

	return r
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, name string, data any) {
	// Inject NavUser so every page template can render the top-nav avatar.
	if m, ok := data.(map[string]any); ok {
		if nav := navUserFromCtx(r); nav != nil {
			m["NavUser"] = nav
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpls[name].ExecuteTemplate(w, "base", data); err != nil {
		h.log.Error("render", "name", name, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *Handler) renderPartial(w http.ResponseWriter, tmplKey, defineName string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpls[tmplKey].ExecuteTemplate(w, defineName, data); err != nil {
		h.log.Error("renderPartial", "key", tmplKey, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// saveUploadedFile validates content-type (images only), writes to static/uploads/, returns URL path.
func (h *Handler) saveUploadedFile(file multipart.File, _ *multipart.FileHeader) (string, error) {
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	ct := http.DetectContentType(buf[:n])

	ext := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}[ct]
	if ext == "" {
		return "", errors.New("неподдерживаемый формат — принимаются JPEG, PNG, GIF, WebP")
	}

	return h.writeUpload(file, buf[:n], ext)
}

// saveUploadedFileExtended accepts images and audio (webm/ogg/mp4/mpeg).
func (h *Handler) saveUploadedFileExtended(file multipart.File, fh *multipart.FileHeader) (string, error) {
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	ct := http.DetectContentType(buf[:n])

	// Используем Content-Type заголовок для аудио, т.к. DetectContentType не распознаёт WebM как аудио
	declared := fh.Header.Get("Content-Type")
	audioExts := map[string]string{
		"audio/webm": ".webm",
		"audio/ogg":  ".ogg",
		"audio/mp4":  ".m4a",
		"audio/mpeg": ".mp3",
	}
	if ext, ok := audioExts[declared]; ok {
		return h.writeUpload(file, buf[:n], ext)
	}

	ext := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}[ct]
	if ext == "" {
		return "", errors.New("неподдерживаемый формат")
	}
	return h.writeUpload(file, buf[:n], ext)
}

func (h *Handler) writeUpload(file multipart.File, head []byte, ext string) (string, error) {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%x%s", b, ext)

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	dst, err := os.Create(filepath.Join("static", "uploads", name))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	return "/static/uploads/" + name, err
}
