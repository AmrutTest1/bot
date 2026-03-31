package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// AdminUsers lists all users (admin only).
func (a *App) AdminUsers(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	users, err := a.Users.List()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	a.render(w, "admin_users.html", map[string]any{
		"User":    admin,
		"Users":   users,
		"Success": r.URL.Query().Get("success"),
		"Error":   r.URL.Query().Get("error"),
	})
}

// AdminNewUserForm renders the create-user form (admin only).
func (a *App) AdminNewUserForm(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	a.render(w, "admin_user_form.html", map[string]any{
		"User":      admin,
		"FormTitle": "Create User",
		"IsNew":     true,
	})
}

// AdminCreateUser processes the create-user form (admin only).
func (a *App) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/users?error=bad+request", http.StatusSeeOther)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	role := r.FormValue("role")
	isActive := r.FormValue("is_active") == "1"

	if username == "" || password == "" || (role != "admin" && role != "user") {
		a.render(w, "admin_user_form.html", map[string]any{
			"User":      admin,
			"FormTitle": "Create User",
			"IsNew":     true,
			"Error":     "Username, password, and a valid role are required.",
			"Form": map[string]any{
				"username":  username,
				"email":     email,
				"role":      role,
				"is_active": isActive,
			},
		})
		return
	}

	_, err := a.Users.Create(username, email, password, role, isActive)
	if err != nil {
		a.render(w, "admin_user_form.html", map[string]any{
			"User":      admin,
			"FormTitle": "Create User",
			"IsNew":     true,
			"Error":     "Could not create user: " + err.Error(),
			"Form": map[string]any{
				"username":  username,
				"email":     email,
				"role":      role,
				"is_active": isActive,
			},
		})
		return
	}
	_ = a.Activity.Log(admin.ID, admin.Username, "CREATE_USER",
		fmt.Sprintf("Created user '%s' (role=%s)", username, role), clientIP(r))
	http.Redirect(w, r, "/admin/users?success=User+created", http.StatusSeeOther)
}

// AdminEditUserForm renders the edit-user form (admin only).
func (a *App) AdminEditUserForm(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/admin/users/", "/edit")
	if err != nil {
		http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
		return
	}
	target, err := a.Users.GetByID(id)
	if err != nil {
		http.Redirect(w, r, "/admin/users?error=User+not+found", http.StatusSeeOther)
		return
	}
	a.render(w, "admin_user_form.html", map[string]any{
		"User":      admin,
		"FormTitle": "Edit User",
		"IsNew":     false,
		"Target":    target,
		"Form": map[string]any{
			"id":        target.ID,
			"username":  target.Username,
			"email":     target.Email,
			"role":      target.Role,
			"is_active": target.IsActive,
		},
	})
}

// AdminUpdateUser processes the edit-user form (admin only).
func (a *App) AdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/admin/users/", "/edit")
	if err != nil {
		http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/users?error=bad+request", http.StatusSeeOther)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	role := r.FormValue("role")
	isActive := r.FormValue("is_active") == "1"
	newPassword := r.FormValue("password")

	if username == "" || (role != "admin" && role != "user") {
		http.Redirect(w, r, fmt.Sprintf("/admin/users/%d/edit?error=Invalid+input", id), http.StatusSeeOther)
		return
	}

	if err := a.Users.Update(id, username, email, role, isActive); err != nil {
		http.Redirect(w, r, fmt.Sprintf("/admin/users/%d/edit?error=Update+failed", id), http.StatusSeeOther)
		return
	}
	if newPassword != "" {
		if err := a.Users.UpdatePassword(id, newPassword); err != nil {
			http.Redirect(w, r, fmt.Sprintf("/admin/users/%d/edit?error=Password+update+failed", id), http.StatusSeeOther)
			return
		}
	}
	_ = a.Activity.Log(admin.ID, admin.Username, "EDIT_USER",
		fmt.Sprintf("Updated user id=%d ('%s', role=%s)", id, username, role), clientIP(r))
	http.Redirect(w, r, "/admin/users?success=User+updated", http.StatusSeeOther)
}

// AdminDeleteUser deletes a user (admin only).
func (a *App) AdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/admin/users/", "/delete")
	if err != nil {
		http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
		return
	}
	if id == admin.ID {
		http.Redirect(w, r, "/admin/users?error=Cannot+delete+yourself", http.StatusSeeOther)
		return
	}
	if err := a.Users.Delete(id); err != nil {
		http.Redirect(w, r, "/admin/users?error=Delete+failed", http.StatusSeeOther)
		return
	}
	_ = a.Activity.Log(admin.ID, admin.Username, "DELETE_USER",
		fmt.Sprintf("Deleted user id=%d", id), clientIP(r))
	http.Redirect(w, r, "/admin/users?success=User+deleted", http.StatusSeeOther)
}

// AdminLogs shows the activity log (admin only).
func (a *App) AdminLogs(w http.ResponseWriter, r *http.Request) {
	admin := a.requireAdmin(w, r)
	if admin == nil {
		return
	}
	logs, err := a.Activity.List(200)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	a.render(w, "admin_logs.html", map[string]any{
		"User": admin,
		"Logs": logs,
	})
}

// parseIDFromPath extracts a numeric ID from a URL path of the form
// {prefix}{id}{suffix}. Example: "/admin/users/42/edit" → 42.
func parseIDFromPath(path, prefix, suffix string) (int64, error) {
	s := strings.TrimPrefix(path, prefix)
	s = strings.TrimSuffix(s, suffix)
	return strconv.ParseInt(s, 10, 64)
}
