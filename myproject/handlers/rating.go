package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"ride_backend/db"
	"ride_backend/models"

	"github.com/gorilla/mux"
)

// POST /ratings/add
func CreateRating(w http.ResponseWriter, r *http.Request) {
	var rating models.Rating
	if err := json.NewDecoder(r.Body).Decode(&rating); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	// FIX: validate all required fields (reviewer_id and reviewee_id are strings)
	if rating.RideID == 0 || rating.ReviewerID == "" || rating.RevieweeID == "" || rating.Rating == 0 {
		errorResponse(w, http.StatusBadRequest, "ride_id, reviewer_id, reviewee_id and rating are required")
		return
	}
	if rating.Rating < 1 || rating.Rating > 5 {
		errorResponse(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}

	// FIX: check for duplicate rating (same reviewer on same ride)
	var existing int
	checkErr := db.DB.QueryRow(
		`SELECT COUNT(*) FROM ratings WHERE ride_id=$1 AND reviewer_id=$2`,
		rating.RideID, rating.ReviewerID,
	).Scan(&existing)
	if checkErr == nil && existing > 0 {
		errorResponse(w, http.StatusConflict, "You have already rated this ride")
		return
	}

	err := db.DB.QueryRow(
		`INSERT INTO ratings (ride_id, reviewer_id, reviewee_id, rating, comment)
		 VALUES ($1,$2,$3,$4,$5) RETURNING rating_id`,
		rating.RideID, rating.ReviewerID, rating.RevieweeID, rating.Rating, rating.Comment,
	).Scan(&rating.ID)

	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to create rating: "+err.Error())
		return
	}
	jsonResponse(w, http.StatusCreated, rating)
}

// GET /ratings
func GetAllRatings(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(
		`SELECT rating_id, ride_id, reviewer_id, reviewee_id, rating, COALESCE(comment,'')
		 FROM ratings ORDER BY rating_id`)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch ratings")
		return
	}
	defer rows.Close()

	ratings := []models.Rating{}
	for rows.Next() {
		var rat models.Rating
		if err := rows.Scan(&rat.ID, &rat.RideID, &rat.ReviewerID, &rat.RevieweeID,
			&rat.Rating, &rat.Comment); err != nil {
			continue
		}
		ratings = append(ratings, rat)
	}
	jsonResponse(w, http.StatusOK, ratings)
}

// GET /ratings/{id}
func GetRatingByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	var rat models.Rating
	err = db.DB.QueryRow(
		`SELECT rating_id, ride_id, reviewer_id, reviewee_id, rating, COALESCE(comment,'')
		 FROM ratings WHERE rating_id=$1`, id,
	).Scan(&rat.ID, &rat.RideID, &rat.ReviewerID, &rat.RevieweeID, &rat.Rating, &rat.Comment)

	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusNotFound, "Rating not found")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch rating")
		return
	}
	jsonResponse(w, http.StatusOK, rat)
}

// PUT /ratings/{id}  — FIX: was missing entirely
func UpdateRating(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	var rating models.Rating
	if err := json.NewDecoder(r.Body).Decode(&rating); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if rating.Rating < 1 || rating.Rating > 5 {
		errorResponse(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}

	result, err := db.DB.Exec(
		`UPDATE ratings SET ride_id=$1, reviewer_id=$2, reviewee_id=$3, rating=$4, comment=$5
		 WHERE rating_id=$6`,
		rating.RideID, rating.ReviewerID, rating.RevieweeID, rating.Rating, rating.Comment, id,
	)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to update rating: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		errorResponse(w, http.StatusNotFound, "Rating not found")
		return
	}
	rating.ID = id
	jsonResponse(w, http.StatusOK, rating)
}

// DELETE /ratings/{id}  — FIX: was missing entirely
func DeleteRating(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	result, err := db.DB.Exec(`DELETE FROM ratings WHERE rating_id=$1`, id)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to delete rating")
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		errorResponse(w, http.StatusNotFound, "Rating not found")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Rating deleted successfully"})
}
