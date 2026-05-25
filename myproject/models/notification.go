package models

type Notification struct {
	ID      int    `json:"notification_id"`
	UserID  string `json:"user_id"`
	Message string `json:"message"`
	IsRead  bool   `json:"is_read"`
}
