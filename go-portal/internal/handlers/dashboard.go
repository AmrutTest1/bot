package handlers

import (
	"net/http"
)

// Program holds display and configuration data for a portal program card.
type Program struct {
	Key         string
	Name        string
	Icon        string
	Description string
	URL         string
	ComingSoon  bool
}

// programs returns the ordered list of available programs from config.
func (a *App) programs() []Program {
	return []Program{
		{
			Key:         "draft_copy_program",
			Name:        "Draft Copy Program",
			Icon:        "📋",
			Description: "Create and manage draft copy programs",
			URL:         a.Config.DraftCopyURL,
		},
		{
			Key:         "open_elective_program",
			Name:        "Open Elective Program",
			Icon:        "📚",
			Description: "Manage open elective programs",
			URL:         a.Config.OpenElectiveURL,
		},
		{
			Key:         "ns_pending_rejected",
			Name:        "NS, Pending & Rejected Report",
			Icon:        "📊",
			Description: "View reports on NS, Pending, and Rejected submissions",
			URL:         a.Config.NSPendingURL,
		},
		{
			Key:         "submitted_ns_count",
			Name:        "Submitted and NS Report Count",
			Icon:        "📈",
			Description: "Count of submitted and NS reports",
			URL:         a.Config.SubmittedNSURL,
		},
		{
			Key:         "teacher_wise",
			Name:        "Teacher Wise Report",
			Icon:        "👨‍🏫",
			Description: "Reports organized by teacher",
			URL:         a.Config.TeacherWiseURL,
		},
		{
			Key:         "work_done_list",
			Name:        "Work Done List",
			Icon:        "✅",
			Description: "Track completed work",
			URL:         a.Config.WorkDoneURL,
		},
		{
			Key:         "compare_students_data",
			Name:        "Compare Students Data",
			Icon:        "🔍",
			Description: "Compare and analyze student data",
			URL:         a.Config.CompareStudentsURL,
			ComingSoon:  true,
		},
	}
}

// Dashboard renders the main programs listing page.
func (a *App) Dashboard(w http.ResponseWriter, r *http.Request) {
	user := a.requireAuth(w, r)
	if user == nil {
		return
	}
	a.render(w, "dashboard.html", map[string]any{
		"User":     user,
		"Programs": a.programs(),
		"Msg":      r.URL.Query().Get("msg"),
	})
}

// LaunchProgram logs APP_ACCESS and redirects the user to the program URL.
func (a *App) LaunchProgram(w http.ResponseWriter, r *http.Request) {
	user := a.requireAuth(w, r)
	if user == nil {
		return
	}

	// Extract program key from the URL path: /launch/{key}
	key := r.URL.Path[len("/launch/"):]
	if key == "" {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	var target string
	for _, p := range a.programs() {
		if p.Key == key {
			if p.ComingSoon {
				http.Redirect(w, r, "/dashboard?msg=coming_soon", http.StatusSeeOther)
				return
			}
			target = p.URL
			break
		}
	}
	if target == "" {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	_ = a.Activity.Log(user.ID, user.Username, "APP_ACCESS",
		"Accessed program: "+key, clientIP(r))

	http.Redirect(w, r, target, http.StatusFound)
}
