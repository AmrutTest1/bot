# Go Portal

A lightweight Go web portal providing MySQL-backed authentication, role-based access
control (admin / user), and a program launcher dashboard for your existing Python apps.

---

## Requirements

- Go 1.21+
- MySQL 5.7+ or MariaDB 10.5+
- The Python programs already running on ports 5001–5007

---

## Quick Start

### 1. Create the database

```bash
mysql -u root -p -e "CREATE DATABASE portal CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p portal < schema.sql
mysql -u root -p portal < seed.sql
```

### 2. Create a MySQL user (recommended)

```sql
CREATE USER 'portal_user'@'localhost' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON portal.* TO 'portal_user'@'localhost';
FLUSH PRIVILEGES;
```

### 3. Configure environment

```bash
cp .env.example .env
# Edit .env with your MySQL credentials and program URLs
```

### 4. Build and run

```bash
cd go-portal
go build -o portal .
./portal
```

The portal listens on `http://localhost:8080` by default.

---

## Default credentials (from seed.sql)

| Username | Password  | Role  |
|----------|-----------|-------|
| admin    | admin123  | admin |

**Change the password immediately after first login.**

---

## Environment variables

| Variable               | Default              | Description                          |
|------------------------|----------------------|--------------------------------------|
| `PORT`                 | `8080`               | HTTP listen port                     |
| `DB_HOST`              | `localhost`          | MySQL host                           |
| `DB_PORT`              | `3306`               | MySQL port                           |
| `DB_USER`              | `root`               | MySQL username                       |
| `DB_PASSWORD`          | *(empty)*            | MySQL password                       |
| `DB_NAME`              | `portal`             | MySQL database name                  |
| `SESSION_SECRET`       | `change-me-…`        | Random secret for session security   |
| `SESSION_TIMEOUT_HOURS`| `8`                  | Session lifetime in hours            |
| `DRAFT_COPY_URL`       | `http://localhost:5001` | URL for Draft Copy program        |
| `OPEN_ELECTIVE_URL`    | `http://localhost:5002` | URL for Open Elective program     |
| `NS_PENDING_URL`       | `http://localhost:5003` | URL for NS/Pending/Rejected report|
| `SUBMITTED_NS_URL`     | `http://localhost:5004` | URL for Submitted & NS Count      |
| `TEACHER_WISE_URL`     | `http://localhost:5005` | URL for Teacher Wise report       |
| `WORK_DONE_URL`        | `http://localhost:5006` | URL for Work Done list            |
| `COMPARE_STUDENTS_URL` | `http://localhost:5007` | URL for Compare Students Data     |

---

## Directory structure

```
go-portal/
├── main.go                  # Entry point, routing
├── go.mod / go.sum          # Go modules
├── schema.sql               # Database schema
├── seed.sql                 # Initial admin user
├── .env.example             # Environment template
├── README.md                # This file
├── internal/
│   ├── config/config.go     # Config loading from env
│   ├── db/db.go             # MySQL connection helper
│   ├── models/
│   │   ├── user.go          # User model + bcrypt
│   │   ├── session.go       # Session model
│   │   └── activity.go      # Activity log model
│   └── handlers/
│       ├── app.go           # Shared App struct, auth helpers
│       ├── auth.go          # Login / logout handlers
│       ├── dashboard.go     # Dashboard + program launcher
│       └── admin.go         # Admin: user CRUD + logs
└── templates/
    ├── login.html
    ├── dashboard.html
    └── admin/
        ├── admin_users.html
        ├── admin_user_form.html
        └── admin_logs.html
```

---

## Routes

| Method | Path                        | Access | Description                    |
|--------|-----------------------------|--------|--------------------------------|
| GET    | `/`                         | public | Redirect to `/dashboard`       |
| GET    | `/login`                    | public | Login form                     |
| POST   | `/login`                    | public | Authenticate user              |
| GET    | `/logout`                   | auth   | Clear session and redirect     |
| GET    | `/dashboard`                | auth   | Program cards                  |
| GET    | `/launch/{program_key}`     | auth   | Log APP_ACCESS + redirect      |
| GET    | `/admin/users`              | admin  | List users                     |
| GET    | `/admin/users/new`          | admin  | New user form                  |
| POST   | `/admin/users`              | admin  | Create user                    |
| GET    | `/admin/users/{id}/edit`    | admin  | Edit user form                 |
| POST   | `/admin/users/{id}/edit`    | admin  | Update user                    |
| POST   | `/admin/users/{id}/delete`  | admin  | Delete user                    |
| GET    | `/admin/logs`               | admin  | View activity log              |

---

## Running with systemd (production)

```ini
# /etc/systemd/system/portal.service
[Unit]
Description=Go Portal
After=network.target mysql.service

[Service]
User=www-data
WorkingDirectory=/opt/portal
EnvironmentFile=/opt/portal/.env
ExecStart=/opt/portal/portal
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now portal
```
