package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"ride_backend/db"
	"ride_backend/models"

	"github.com/gorilla/mux"
)

// POST /login
func Login(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if creds.Email == "" || creds.Password == "" {
		errorResponse(w, http.StatusBadRequest, "email and password are required")
		return
	}

	var u models.User
	err := db.DB.QueryRow(
		`SELECT user_id, name, email, role FROM users WHERE email=$1 AND password=$2`,
		creds.Email, creds.Password,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role)

	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusUnauthorized, "Invalid email or password")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Login failed")
		return
	}
	jsonResponse(w, http.StatusOK, u)
}

// POST /users/add
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if user.ID == "" || user.Name == "" || user.Email == "" || user.Password == "" || user.Role == "" {
		errorResponse(w, http.StatusBadRequest, "user_id, name, email, password, and role are required")
		return
	}
	if user.Role != "driver" && user.Role != "passenger" {
		errorResponse(w, http.StatusBadRequest, "role must be 'driver' or 'passenger'")
		return
	}

	_, err := db.DB.Exec(
		`INSERT INTO users (user_id, name, email, password, role) VALUES ($1,$2,$3,$4,$5)`,
		user.ID, user.Name, user.Email, user.Password, user.Role,
	)
	if err != nil {
		if isUniqueViolation(err) {
			errorResponse(w, http.StatusConflict, "email or user ID already registered")
			return
		}
		errorResponse(w, http.StatusInternalServerError, "Failed to create user: "+err.Error())
		return
	}
	user.Password = ""
	jsonResponse(w, http.StatusCreated, user)
}

// GET /users/{id}
func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var u models.User
	err := db.DB.QueryRow(
		`SELECT user_id, name, email, role FROM users WHERE user_id=$1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role)

	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusNotFound, "User not found")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}
	jsonResponse(w, http.StatusOK, u)
}

// PUT /users/{id}
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var input models.User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if input.Name == "" || input.Email == "" {
		errorResponse(w, http.StatusBadRequest, "name and email are required")
		return
	}

	res, err := db.DB.Exec(
		`UPDATE users SET name=$1, email=$2, password=COALESCE(NULLIF($3,''),password) WHERE user_id=$4`,
		input.Name, input.Email, input.Password, id,
	)
	if err != nil {
		if isUniqueViolation(err) {
			errorResponse(w, http.StatusConflict, "email already in use")
			return
		}
		errorResponse(w, http.StatusInternalServerError, "Failed to update user: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	var u models.User
	db.DB.QueryRow(
		`SELECT user_id, name, email, role FROM users WHERE user_id=$1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	jsonResponse(w, http.StatusOK, u)
}
