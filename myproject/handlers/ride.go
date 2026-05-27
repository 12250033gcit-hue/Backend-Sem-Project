package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"ride_backend/db"
	"ride_backend/models"

	"github.com/gorilla/mux"
)

// POST /rides/add
func CreateRide(w http.ResponseWriter, r *http.Request) {
	var ride models.Ride
	if err := json.NewDecoder(r.Body).Decode(&ride); err != nil {. 
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if ride.DriverID == "" || ride.Pickup == "" || ride.Destination == "" || ride.Time == "" {
		errorResponse(w, http.StatusBadRequest, "driver_id, pickup, destination, and time are required")
		return
	}
	if ride.SeatsAvailable == 0 {
		ride.SeatsAvailable = 1
	}
	if ride.Status == "" {
		ride.Status = "scheduled"
	}

	err := db.DB.QueryRow(
		`INSERT INTO rides (driver_id, pickup, destination, time, seats_available, status)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING ride_id, status`,
		ride.DriverID, ride.Pickup, ride.Destination, ride.Time,
		ride.SeatsAvailable, ride.Status,
	).Scan(&ride.ID, &ride.Status)

	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to create ride: "+err.Error())
		return
	}
	jsonResponse(w, http.StatusCreated, ride)
}

// GET /rides
func GetAllRides(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(
		`SELECT ride_id, driver_id, pickup, destination, time, seats_available, status
		 FROM rides ORDER BY ride_id`)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch rides")
		return
	}
	defer rows.Close()

	rides := []models.Ride{}
	for rows.Next() {
		var ride models.Ride
		if err := rows.Scan(&ride.ID, &ride.DriverID, &ride.Pickup, &ride.Destination,
			&ride.Time, &ride.SeatsAvailable, &ride.Status); err != nil {
			continue
		}
		rides = append(rides, ride)
	}
	jsonResponse(w, http.StatusOK, rides)
}

// GET /rides/{id}
func GetRideByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var ride models.Ride
	err = db.DB.QueryRow(
		`SELECT ride_id, driver_id, pickup, destination, time, seats_available, status
		 FROM rides WHERE ride_id=$1`, id,
	).Scan(&ride.ID, &ride.DriverID, &ride.Pickup, &ride.Destination,
		&ride.Time, &ride.SeatsAvailable, &ride.Status)

	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusNotFound, "Ride not found")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch ride")
		return
	}
	jsonResponse(w, http.StatusOK, ride)
}

// PUT /rides/{id}
func UpdateRide(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var input models.Ride
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if input.Status == "" {
		errorResponse(w, http.StatusBadRequest, "status is required")
		return
	}

	var currentStatus, pickup, destination string
	db.DB.QueryRow(
		`SELECT status, pickup, destination FROM rides WHERE ride_id=$1`, id,
	).Scan(&currentStatus, &pickup, &destination)

	res, err := db.DB.Exec(
		`UPDATE rides SET pickup=$1, destination=$2, time=$3, seats_available=$4, status=$5
		 WHERE ride_id=$6`,
		input.Pickup, input.Destination, input.Time, input.SeatsAvailable, input.Status, id,
	)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to update ride: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Ride not found")
		return
	}

	// Notify passengers on status change
	if input.Status != currentStatus {
		var msg string
		switch input.Status {
		case "on the way":
			msg = fmt.Sprintf("Your driver is on the way to %s!", pickup)
		case "arrived":
			msg = fmt.Sprintf("Your driver has arrived at %s!", pickup)
		case "in progress":
			msg = "Your ride has started! Enjoy your trip."
		case "completed":
			msg = fmt.Sprintf("Your ride from %s to %s is completed! Please rate your driver.", pickup, destination)
		}
		if msg != "" {
			rows, err := db.DB.Query(
				`SELECT passenger_id FROM bookings WHERE ride_id=$1 AND status='confirmed'`, id,
			)
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var passengerID string
					rows.Scan(&passengerID)
					createNotification(passengerID, msg)
				}
			}
			if input.Status == "completed" {
				var driverID string
				db.DB.QueryRow(`SELECT driver_id FROM rides WHERE ride_id=$1`, id).Scan(&driverID)
				createNotification(driverID, fmt.Sprintf("Ride from %s to %s completed!", pickup, destination))
			}
		}
	}

	var ride models.Ride
	db.DB.QueryRow(
		`SELECT ride_id, driver_id, pickup, destination, time, seats_available, status
		 FROM rides WHERE ride_id=$1`, id,
	).Scan(&ride.ID, &ride.DriverID, &ride.Pickup, &ride.Destination,
		&ride.Time, &ride.SeatsAvailable, &ride.Status)
	jsonResponse(w, http.StatusOK, ride)
}

// DELETE /rides/{id}
func DeleteRide(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	res, err := db.DB.Exec(`DELETE FROM rides WHERE ride_id=$1`, id)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to delete ride: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Ride not found")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Ride deleted successfully"})
}
