# Task Management API (Go + PostgreSQL)

This project implements the **Go Developer Test**: a simple RESTful API for a Task Management System with CRUD, validation, PostgreSQL migrations, and bonus features (filtering, pagination, search).

## Requirements (from the brief)
- Task model with fields: `id`, `title` (required, unique), `description`, `status` (default `pending`), `due_date` (future only), `created_at`, `updated_at`.
- Endpoints: Create, List, Get, Update, Delete.
- Validation for required fields and data types with clear error messages.
- PostgreSQL storage and migrations included.
- Bonus: filter by `status` and `due_date`, pagination, and search by `title`.

## Quick Start (Windows)

### 1) Prerequisites
- Go 1.22+
- PostgreSQL 17 (listening on **port 1963** or change `.env` accordingly)
- Git (optional)

### 2) Create DB & user
Open **PowerShell** and connect to psql (adjust path/port if needed):
```powershell
"C:\Program Files\PostgreSQL\17\bin\psql.exe" -U postgres -h localhost -p 1963
```

Then run inside `psql`:
```sql
CREATE DATABASE taskdb;
CREATE USER taskuser WITH PASSWORD 'taskpass';
GRANT ALL PRIVILEGES ON DATABASE taskdb TO taskuser;
-- Optional: enable pg_trgm needed by title search index
CREATE EXTENSION IF NOT EXISTS pg_trgm;
\q
```

### 3) Configure environment
Copy `.env.example` to `.env` and update if needed:
```
DB_HOST=localhost
DB_PORT=1963
DB_USER=taskuser
DB_PASS=taskpass
DB_NAME=taskdb
DB_SSLMODE=disable
APP_PORT=8080
```

### 4) Apply migration (optional, AutoMigrate also runs)
```powershell
"C:\Program Files\PostgreSQL\17\bin\psql.exe" -U taskuser -h localhost -p 1963 -d taskdb -f .\migrations\001_init.sql
```

### 5) Run the API
```powershell
go mod tidy
go run .\cmd\server\main.go
```
API will listen on `http://localhost:8080`.

### 6) Test
```powershell
# Create
curl -Method POST http://localhost:8080/api/v1/tasks `
  -H "Content-Type: application/json" `
  -Body '{"title":"Finish report","description":"Q3 numbers","due_date":"2030-01-01T00:00:00Z"}'

# List (with pagination, filter, search)
curl "http://localhost:8080/api/v1/tasks?page=1&page_size=10&status=pending&search=report"

# Get
curl http://localhost:8080/api/v1/tasks/1

# Update
curl -Method PUT http://localhost:8080/api/v1/tasks/1 `
  -H "Content-Type: application/json" `
  -Body '{"status":"completed"}'

# Delete
curl -Method DELETE http://localhost:8080/api/v1/tasks/1
```

## Notes
- `due_date` must be in the future (RFC3339).
- `status` allowed values: `pending`, `completed` (defaults to `pending`).
- `title` must be unique.
