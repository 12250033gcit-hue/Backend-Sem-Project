package models

type Booking struct {
	ID          int    `json:"booking_id"`
	RideID      int    `json:"ride_id"`
	PassengerID string `json:"passenger_id"`
	SeatsBooked int    `json:"seats_booked"`
	Status      string `json:"status"`
}
