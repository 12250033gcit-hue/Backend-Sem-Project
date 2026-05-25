# 🚗 RideShare Backend – Semester Project

A Go + PostgreSQL REST API with a fully connected HTML/JS frontend.

---

## Project Structure

```
Backend_Sem_Project/
├── schema.sql                  ← Run this once to set up the DB
├── .devcontainer/              ← VS Code Dev Container config
│   ├── .env
│   ├── devcontainer.json
│   ├── docker-compose.yml
│   └── Dockerfile
└── myproject/
    ├── main.go
    ├── go.mod / go.sum
    ├── .air.toml               ← Hot-reload config
    ├── db/        db.go
    ├── models/    user, ride, booking, rating, notification
    ├── handlers/  user, ride, booking, rating, notification, response
    ├── routes/    routes.go
    └── frontend/
        ├── index.html          ← Redirects to login
        ├── login.html
        ├── register.html
        ├── users.html / users.js
        ├── rides.html / rides.js
        ├── bookings.html / bookings.js
        ├── ratings.html / ratings.js
        ├── notifications.html / notifications.js
        ├── style.css
        └── app.js              ← Shared API helpers
```

---

## Setup (Dev Container – recommended)

1. Open the folder in **VS Code**
2. Install the **Dev Containers** extension
3. Press `F1` → **Reopen in Container**
4. Once inside the container, open a terminal and run:

```bash
# 1. Create the database
psql -U postgres -h db -c "CREATE DATABASE project_db;"

# 2. Run the schema
psql -U postgres -h db -d project_db -f /workspaces/Backend_Sem_Project/schema.sql

# 3. Start the server (with hot-reload)
cd myproject
air
# OR without hot-reload:
go run .
```

5. Open your browser at **http://localhost:8080**

---

## Setup (Local – without Docker)

### Prerequisites
- Go 1.21+
- PostgreSQL 14+

```bash
# 1. Create database
psql -U postgres -c "CREATE DATABASE project_db;"
psql -U postgres -d project_db -f schema.sql

# 2. Set environment variables (or edit db/db.go defaults)
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=project_db

# 3. Run
cd myproject
go mod tidy
go run .
```

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/login` | Login (email + password) |
| POST | `/users/add` | Create user |
| GET  | `/users/{id}` | Get user |
| PUT  | `/users/{id}` | Update user |
| POST | `/rides/add` | Create ride |
| GET  | `/rides/{id}` | Get ride |
| PUT  | `/rides/{id}` | Update ride |
| POST | `/bookings/add` | Create booking |
| GET  | `/bookings/{id}` | Get booking |
| PUT  | `/bookings/{id}` | Update booking |
| POST | `/ratings/add` | Submit rating |
| GET  | `/ratings/{id}` | Get rating |
| PUT  | `/ratings/{id}` | Update rating |
| POST | `/notifications/add` | Send notification |
| GET  | `/notifications/{id}` | Get notification |
| PUT  | `/notifications/{id}` | Update notification |

---

## Frontend Pages

| Page | URL |
|------|-----|
| Login | `/login.html` |
| Register | `/register.html` |
| Users | `/users.html` |
| Rides | `/rides.html` |
| Bookings | `/bookings.html` |
| Ratings | `/ratings.html` |
| Notifications | `/notifications.html` |

---

## Notes

- The frontend is served as **static files** by the Go server itself.
- No CORS issues – everything runs on `localhost:8080`.
- Login stores the session in `sessionStorage`; all pages redirect to login if not authenticated.
