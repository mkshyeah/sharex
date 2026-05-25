package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type contextKey string

const (
	userIDKey  contextKey = "userID"
	navUserKey contextKey = "navUser"
)

// NavUser holds the minimum data needed to render the top-nav avatar.
type NavUser struct {
	ID        int64
	Username  string
	AvatarURL string
	IsAdmin   bool
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, err := h.services.Auth.ValidateToken(cookie.Value)
		if err != nil {
			h.log.Warn("invalid token", "err", err, "ip", r.RemoteAddr)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)

		// Load nav user data (username + avatar) for the top navigation bar.
		if u, loadErr := h.services.User.FindByID(r.Context(), userID); loadErr == nil {
			if u.IsBlocked {
				http.SetCookie(w, &http.Cookie{Name: "token", Value: "", MaxAge: -1, Path: "/"})
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			ctx = context.WithValue(ctx, navUserKey, &NavUser{
				ID: u.ID, Username: u.Username, AvatarURL: u.AvatarURL, IsAdmin: u.IsAdmin,
			})
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userIDFromCtx(r *http.Request) int64 {
	v, _ := r.Context().Value(userIDKey).(int64)
	return v
}

func navUserFromCtx(r *http.Request) *NavUser {
	v, _ := r.Context().Value(navUserKey).(*NavUser)
	return v
}

// loggedResponseWriter captures status code for logging and forwards http.Flusher.
type loggedResponseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (lw *loggedResponseWriter) WriteHeader(code int) {
	lw.status = code
	lw.ResponseWriter.WriteHeader(code)
}

func (lw *loggedResponseWriter) Write(b []byte) (int, error) {
	n, err := lw.ResponseWriter.Write(b)
	lw.size += n
	return n, err
}

// Flush forwards flush calls so SSE streaming works through this middleware.
func (lw *loggedResponseWriter) Flush() {
	if f, ok := lw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// StructuredLogger заменяет chi middleware.Logger на slog-совместимый.
func (h *Handler) StructuredLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := &loggedResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(lw, r)

		lvl := slog.LevelInfo
		if lw.status >= 500 {
			lvl = slog.LevelError
		} else if lw.status >= 400 {
			lvl = slog.LevelWarn
		}

		h.log.Log(r.Context(), lvl, "http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", lw.status,
			"size", lw.size,
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", r.RemoteAddr,
		)
	})
}
