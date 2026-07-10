package handlers

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/models"
)

type AlertHandler struct {
	DB *sql.DB
}

// List returns unread-first alerts for the user (bracket jumps, deduction
// limit warnings, goal progress, system notices).
func (h *AlertHandler) List(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.DB.Query(`
		SELECT id, alert_type, severity, title, message, is_read, created_at
		FROM alerts WHERE user_id=$1 ORDER BY is_read ASC, created_at DESC LIMIT 50`, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch alerts")
		return
	}
	defer rows.Close()

	out := []models.Alert{}
	for rows.Next() {
		var a models.Alert
		if err := rows.Scan(&a.ID, &a.AlertType, &a.Severity, &a.Title, &a.Message, &a.IsRead, &a.CreatedAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		a.UserID = userID
		out = append(out, a)
	}
	httpx.JSON(w, http.StatusOK, out)
}

// MarkRead marks a single alert as read.
func (h *AlertHandler) MarkRead(w http.ResponseWriter, r *http.Request, userID string) {
	id := chi.URLParam(r, "id")
	res, err := h.DB.Exec(`UPDATE alerts SET is_read=TRUE WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to update alert")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "alert not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "read"})
}
