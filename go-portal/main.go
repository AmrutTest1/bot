package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AmrutTest1/bot/go-portal/internal/config"
	portaldb "github.com/AmrutTest1/bot/go-portal/internal/db"
	"github.com/AmrutTest1/bot/go-portal/internal/handlers"
	"github.com/AmrutTest1/bot/go-portal/internal/models"
)

func main() {
	loadDotEnv(".env")

	cfg := config.Load()

	db, err := portaldb.Open(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"formatTime": func(t time.Time) string {
			return t.Format("02 Jan 2006 15:04")
		},
	}).ParseGlob("templates/*.html")
	if err != nil {
		log.Fatalf("templates: %v", err)
	}
	if _, err := tmpl.ParseGlob("templates/admin/*.html"); err != nil {
		log.Fatalf("admin templates: %v", err)
	}

	app := &handlers.App{
		Config: cfg,
		Users:  &models.UserStore{DB: db},
		Sessions: &models.SessionStore{
			DB:      db,
			Timeout: cfg.SessionTimeout,
		},
		Activity:  &models.ActivityStore{DB: db},
		Templates: tmpl,
	}

	// Periodically purge expired sessions.
	go func() {
		for {
			time.Sleep(1 * time.Hour)
			if err := app.Sessions.DeleteExpired(); err != nil {
				log.Printf("session cleanup: %v", err)
			}
		}
	}()

	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.LoginPage(w, r)
		case http.MethodPost:
			app.Login(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/logout", app.Logout)

	// User routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/dashboard", app.Dashboard)
	mux.HandleFunc("/launch/", app.LaunchProgram)

	// Admin routes
	mux.HandleFunc("/admin/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.AdminUsers(w, r)
		case http.MethodPost:
			app.AdminCreateUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/admin/users/new", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.AdminNewUserForm(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/admin/users/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/edit") && r.Method == http.MethodGet:
			app.AdminEditUserForm(w, r)
		case strings.HasSuffix(path, "/edit") && r.Method == http.MethodPost:
			app.AdminUpdateUser(w, r)
		case strings.HasSuffix(path, "/delete") && r.Method == http.MethodPost:
			app.AdminDeleteUser(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/admin/logs", app.AdminLogs)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Go portal listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// loadDotEnv reads a .env file and sets environment variables.
// Variables already set in the environment take precedence.
func loadDotEnv(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		return // .env is optional
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		// Strip optional surrounding quotes.
		if len(val) >= 2 &&
			((val[0] == '"' && val[len(val)-1] == '"') ||
				(val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
