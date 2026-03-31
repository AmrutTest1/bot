package handlers

import (
	"html/template"
	"net/http"

	"github.com/AmrutTest1/bot/go-portal/internal/config"
	"github.com/AmrutTest1/bot/go-portal/internal/models"
)

const sessionCookieName = "portal_session"

// App bundles shared dependencies for all handlers.
type App struct {
	Config    *config.Config
	Users     *models.UserStore
	Sessions  *models.SessionStore
	Activity  *models.ActivityStore
	Templates *template.Template
}

// currentUser retrieves the authenticated user from the request context,
// or returns nil if the request is not authenticated.
func (a *App) currentUser(r *http.Request) *models.User {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}
	sess, err := a.Sessions.GetValid(cookie.Value)
	if err != nil {
		return nil
	}
	user, err := a.Users.GetByID(sess.UserID)
	if err != nil || !user.IsActive {
		return nil
	}
	// Extend session TTL on activity.
	_ = a.Sessions.Touch(cookie.Value)
	return user
}

// requireAuth redirects to login if the user is not authenticated.
// Returns the current user on success.
func (a *App) requireAuth(w http.ResponseWriter, r *http.Request) *models.User {
	u := a.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil
	}
	return u
}

// requireAdmin redirects to dashboard if the user is not an admin.
// Returns the current user on success.
func (a *App) requireAdmin(w http.ResponseWriter, r *http.Request) *models.User {
	u := a.requireAuth(w, r)
	if u == nil {
		return nil
	}
	if !u.IsAdmin() {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return nil
	}
	return u
}

// clientIP extracts the client's IP address from the request.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}

// render executes the named template with the given data.
func (a *App) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.Templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
