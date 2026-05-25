package models

type Ride struct {
	ID             int    `json:"ride_id"`
	DriverID       string `json:"driver_id"`
	Pickup         string `json:"pickup"`
	Destination    string `json:"destination"`
	Time           string `json:"time"`
	SeatsAvailable int    `json:"seats_available"`
	Status         string `json:"status"`
}
