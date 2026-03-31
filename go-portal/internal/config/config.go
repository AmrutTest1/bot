package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	Port string

	// MySQL
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// Session
	SessionTimeout time.Duration
	SecureCookies  bool // set true when running behind HTTPS

	// Application URLs
	DraftCopyURL       string
	OpenElectiveURL    string
	NSPendingURL       string
	SubmittedNSURL     string
	TeacherWiseURL     string
	WorkDoneURL        string
	CompareStudentsURL string
}

// Load reads configuration from environment variables.
func Load() *Config {
	timeoutHours := 8
	if v := os.Getenv("SESSION_TIMEOUT_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			timeoutHours = n
		}
	}

	return &Config{
		Port:           getenv("PORT", "8080"),
		DBHost:         getenv("DB_HOST", "localhost"),
		DBPort:         getenv("DB_PORT", "3306"),
		DBUser:         getenv("DB_USER", "root"),
		DBPassword:     getenv("DB_PASSWORD", ""),
		DBName:         getenv("DB_NAME", "portal"),
		SessionTimeout: time.Duration(timeoutHours) * time.Hour,
		SecureCookies:  getenv("SECURE_COOKIES", "false") == "true",

		DraftCopyURL:       getenv("DRAFT_COPY_URL", "http://localhost:5001"),
		OpenElectiveURL:    getenv("OPEN_ELECTIVE_URL", "http://localhost:5002"),
		NSPendingURL:       getenv("NS_PENDING_URL", "http://localhost:5003"),
		SubmittedNSURL:     getenv("SUBMITTED_NS_URL", "http://localhost:5004"),
		TeacherWiseURL:     getenv("TEACHER_WISE_URL", "http://localhost:5005"),
		WorkDoneURL:        getenv("WORK_DONE_URL", "http://localhost:5006"),
		CompareStudentsURL: getenv("COMPARE_STUDENTS_URL", "http://localhost:5007"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
