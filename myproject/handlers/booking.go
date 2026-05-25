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

func createNotification(userID string, message string) {
	db.DB.Exec(
		`INSERT INTO notifications (user_id, message, is_read) VALUES ($1,$2,false)`,
		userID, message,
	)
}

// POST /bookings/add
func CreateBooking(w http.ResponseWriter, r *http.Request) {
	var b models.Booking
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if b.RideID == 0 || b.PassengerID == "" || b.SeatsBooked == 0 {
		errorResponse(w, http.StatusBadRequest, "ride_id, passenger_id, and seats_booked are required")
		return
	}

	var driverID string
	var seatsAvailable int
	var pickup, destination string
	err := db.DB.QueryRow(
		`SELECT driver_id, seats_available, pickup, destination FROM rides WHERE ride_id=$1`, b.RideID,
	).Scan(&driverID, &seatsAvailable, &pickup, &destination)
	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusNotFound, "Ride not found")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to check ride: "+err.Error())
		return
	}

	if seatsAvailable < b.SeatsBooked {
		errorResponse(w, http.StatusBadRequest, fmt.Sprintf("Only %d seats available", seatsAvailable))
		return
	}

	err = db.DB.QueryRow(
		`INSERT INTO bookings (ride_id, passenger_id, seats_booked, status)
		 VALUES ($1,$2,$3,'confirmed') RETURNING booking_id, status`,
		b.RideID, b.PassengerID, b.SeatsBooked,
	).Scan(&b.ID, &b.Status)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to create booking: "+err.Error())
		return
	}

	db.DB.Exec(
		`UPDATE rides SET seats_available = seats_available - $1 WHERE ride_id=$2`,
		b.SeatsBooked, b.RideID,
	)

	createNotification(driverID, fmt.Sprintf("A passenger has booked your ride from %s to %s!", pickup, destination))
	createNotification(b.PassengerID, fmt.Sprintf("Your booking is confirmed! Ride from %s to %s.", pickup, destination))

	jsonResponse(w, http.StatusCreated, b)
}

// GET /bookings
func GetAllBookings(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(
		`SELECT booking_id, ride_id, passenger_id, seats_booked, status
		 FROM bookings ORDER BY booking_id`)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch bookings")
		return
	}
	defer rows.Close()

	bookings := []models.Booking{}
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.RideID, &b.PassengerID, &b.SeatsBooked, &b.Status); err != nil {
			continue
		}
		bookings = append(bookings, b)
	}
	jsonResponse(w, http.StatusOK, bookings)
}

// GET /bookings/{id}
func GetBookingByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}

	var b models.Booking
	err = db.DB.QueryRow(
		`SELECT booking_id, ride_id, passenger_id, seats_booked, status
		 FROM bookings WHERE booking_id=$1`, id,
	).Scan(&b.ID, &b.RideID, &b.PassengerID, &b.SeatsBooked, &b.Status)

	if err == sql.ErrNoRows {
		errorResponse(w, http.StatusNotFound, "Booking not found")
		return
	} else if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch booking")
		return
	}
	jsonResponse(w, http.StatusOK, b)
}

// PUT /bookings/{id}
func UpdateBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}

	var input models.Booking
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if input.Status == "" {
		errorResponse(w, http.StatusBadRequest, "status is required")
		return
	}

	var current models.Booking
	db.DB.QueryRow(
		`SELECT booking_id, ride_id, passenger_id, seats_booked, status FROM bookings WHERE booking_id=$1`, id,
	).Scan(&current.ID, &current.RideID, &current.PassengerID, &current.SeatsBooked, &current.Status)

	res, err := db.DB.Exec(
		`UPDATE bookings SET status=$1 WHERE booking_id=$2`, input.Status, id,
	)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to update booking: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Booking not found")
		return
	}

	if input.Status == "cancelled" && current.Status != "cancelled" {
		db.DB.Exec(
			`UPDATE rides SET seats_available = seats_available + $1 WHERE ride_id=$2`,
			current.SeatsBooked, current.RideID,
		)
		var driverID string
		db.DB.QueryRow(`SELECT driver_id FROM rides WHERE ride_id=$1`, current.RideID).Scan(&driverID)
		createNotification(driverID, "A passenger has cancelled their booking.")
		createNotification(current.PassengerID, "Your booking has been cancelled.")
	}

	var b models.Booking
	db.DB.QueryRow(
		`SELECT booking_id, ride_id, passenger_id, seats_booked, status FROM bookings WHERE booking_id=$1`, id,
	).Scan(&b.ID, &b.RideID, &b.PassengerID, &b.SeatsBooked, &b.Status)
	jsonResponse(w, http.StatusOK, b)
}

// DELETE /bookings/{id}
func DeleteBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}

	var b models.Booking
	err = db.DB.QueryRow(
		`SELECT booking_id, ride_id, passenger_id, seats_booked, status FROM bookings WHERE booking_id=$1`, id,
	).Scan(&b.ID, &b.RideID, &b.PassengerID, &b.SeatsBooked, &b.Status)

	if err == nil && b.Status != "cancelled" {
		db.DB.Exec(
			`UPDATE rides SET seats_available = seats_available + $1 WHERE ride_id=$2`,
			b.SeatsBooked, b.RideID,
		)
		var driverID string
		db.DB.QueryRow(`SELECT driver_id FROM rides WHERE ride_id=$1`, b.RideID).Scan(&driverID)
		createNotification(driverID, "A passenger has cancelled their booking.")
	}

	res, err := db.DB.Exec(`DELETE FROM bookings WHERE booking_id=$1`, id)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to delete booking: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Booking not found")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Booking cancelled successfully"})
}
