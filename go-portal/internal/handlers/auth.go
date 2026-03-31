package handlers

import (
	"net/http"
	"time"
)

// LoginPage renders the login form.
func (a *App) LoginPage(w http.ResponseWriter, r *http.Request) {
	// If already logged in, go to dashboard.
	if u := a.currentUser(r); u != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	a.render(w, "login.html", map[string]any{
		"Error": r.URL.Query().Get("error"),
	})
}

// Login handles the login form submission.
func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?error=bad+request", http.StatusSeeOther)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	user, err := a.Users.GetByUsername(username)
	if err != nil || !user.CheckPassword(password) {
		a.render(w, "login.html", map[string]any{
			"Error": "Invalid username or password.",
		})
		return
	}
	if !user.IsActive {
		a.render(w, "login.html", map[string]any{
			"Error": "Your account is disabled. Please contact an administrator.",
		})
		return
	}

	sid, err := a.Sessions.Create(user.ID, clientIP(r), r.UserAgent())
	if err != nil {
		http.Error(w, "Could not create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.Config.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(a.Config.SessionTimeout),
	})

	_ = a.Activity.Log(user.ID, user.Username, "LOGIN", "Successful login", clientIP(r))
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// Logout clears the session and redirects to login.
func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		u := a.currentUser(r)
		if u != nil {
			_ = a.Activity.Log(u.ID, u.Username, "LOGOUT", "User logged out", clientIP(r))
		}
		_ = a.Sessions.Delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.Config.SecureCookies,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
