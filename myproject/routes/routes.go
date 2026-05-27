package routes

import (
	"net/http"
	"ride_backend/handlers"

	"github.com/gorilla/mux"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	// ── Auth ───────────────────────────────────────────────
	r.HandleFunc("/login", handlers.Login).Methods("POST", "OPTIONS")

	// ── Users ──────────────────────────────────────────────
	r.HandleFunc("/users/add", handlers.CreateUser).Methods("POST", "OPTIONS")
	r.HandleFunc("/users/{id}", handlers.GetUserByID).Methods("GET", "OPTIONS")
	r.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT", "OPTIONS")

	// ── Rides ──────────────────────────────────────────────
	r.HandleFunc("/rides/add", handlers.CreateRide).Methods("POST", "OPTIONS")
	r.HandleFunc("/rides", handlers.GetAllRides).Methods("GET", "OPTIONS")
	r.HandleFunc("/rides/{id}", handlers.GetRideByID).Methods("GET", "OPTIONS")
	r.HandleFunc("/rides/{id}", handlers.UpdateRide).Methods("PUT", "OPTIONS")
	r.HandleFunc("/rides/{id}", handlers.DeleteRide).Methods("DELETE", "OPTIONS")

	// ── Bookings ───────────────────────────────────────────
	r.HandleFunc("/bookings/add", handlers.CreateBooking).Methods("POST", "OPTIONS")
	r.HandleFunc("/bookings", handlers.GetAllBookings).Methods("GET", "OPTIONS")
	r.HandleFunc("/bookings/{id}", handlers.GetBookingByID).Methods("GET", "OPTIONS")
	r.HandleFunc("/bookings/{id}", handlers.UpdateBooking).Methods("PUT", "OPTIONS")
	r.HandleFunc("/bookings/{id}", handlers.DeleteBooking).Methods("DELETE", "OPTIONS")

	// ── Ratings ────────────────────────────────────────────
	r.HandleFunc("/ratings/add", handlers.CreateRating).Methods("POST", "OPTIONS")
	r.HandleFunc("/ratings", handlers.GetAllRatings).Methods("GET", "OPTIONS")
	r.HandleFunc("/ratings/{id}", handlers.GetRatingByID).Methods("GET", "OPTIONS")
	// FIX: added missing PUT and DELETE routes for ratings
	r.HandleFunc("/ratings/{id}", handlers.UpdateRating).Methods("PUT", "OPTIONS")
	r.HandleFunc("/ratings/{id}", handlers.DeleteRating).Methods("DELETE", "OPTIONS")

	// ── Notifications ──────────────────────────────────────
	r.HandleFunc("/notifications", handlers.GetAllNotifications).Methods("GET", "OPTIONS")
	r.HandleFunc("/notifications/unread/{user_id}", handlers.GetUnreadCount).Methods("GET", "OPTIONS")
	r.HandleFunc("/notifications/{id}", handlers.UpdateNotification).Methods("PUT", "OPTIONS")
	r.HandleFunc("/notifications/{id}", handlers.DeleteNotification).Methods("DELETE", "OPTIONS")

	// ── Static frontend ────────────────────────────────────
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./frontend/")))

	return r
}

