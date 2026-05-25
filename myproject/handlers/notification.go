package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"ride_backend/db"
	"ride_backend/models"

	"github.com/gorilla/mux"
)

// GET /notifications?user_id=X
func GetAllNotifications(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")

	var rows *sql.Rows
	var err error

	if userID != "" {
		rows, err = db.DB.Query(
			`SELECT notification_id, user_id, message, is_read
			 FROM notifications WHERE user_id=$1 ORDER BY notification_id DESC`, userID,
		)
	} else {
		rows, err = db.DB.Query(
			`SELECT notification_id, user_id, message, is_read
			 FROM notifications ORDER BY notification_id DESC`,
		)
	}

	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch notifications")
		return
	}
	defer rows.Close()

	notifs := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Message, &n.IsRead); err != nil {
			continue
		}
		notifs = append(notifs, n)
	}
	jsonResponse(w, http.StatusOK, notifs)
}

// GET /notifications/unread/{user_id}
func GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["user_id"]

	var count int
	db.DB.QueryRow(
		`SELECT COUNT(*) FROM notifications WHERE user_id=$1 AND is_read=false`, userID,
	).Scan(&count)

	jsonResponse(w, http.StatusOK, map[string]int{"unread_count": count})
}

// PUT /notifications/{id}
func UpdateNotification(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	res, err := db.DB.Exec(
		`UPDATE notifications SET is_read=true WHERE notification_id=$1`, id,
	)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to update notification: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	var n models.Notification
	db.DB.QueryRow(
		`SELECT notification_id, user_id, message, is_read FROM notifications WHERE notification_id=$1`, id,
	).Scan(&n.ID, &n.UserID, &n.Message, &n.IsRead)
	jsonResponse(w, http.StatusOK, n)
}

// DELETE /notifications/{id}
func DeleteNotification(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	res, err := db.DB.Exec(`DELETE FROM notifications WHERE notification_id=$1`, id)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to delete notification: "+err.Error())
		return
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		errorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Notification deleted"})
}
