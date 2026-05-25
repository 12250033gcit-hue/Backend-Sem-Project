package models

type Rating struct {
	ID         int    `json:"rating_id"`
	RideID     int    `json:"ride_id"`
	ReviewerID string `json:"reviewer_id"`
	RevieweeID string `json:"reviewee_id"`
	Rating     int    `json:"rating"`
	Comment    string `json:"comment,omitempty"`
}
