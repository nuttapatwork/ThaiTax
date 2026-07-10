package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"thaitax-backend/internal/httpx"
)

type RecurringHandler struct {
	DB *sql.DB
}

type recurringRequest struct {
	WalletID          string  `json:"wallet_id"`
	TransactionType   string  `json:"transaction_type"`
	Amount            float64 `json:"amount"`
	IncomeCategoryID  *int    `json:"income_category_id"`
	ExpenseCategoryID *int    `json:"expense_category_id"`
	Note              string  `json:"note"`
	Frequency         string  `json:"frequency"` // daily | weekly | monthly | yearly
	DayOfMonth        *int    `json:"day_of_month"`
	StartDate         string  `json:"start_date"`
	EndDate           *string `json:"end_date"`
}

// List returns all recurring rules for the user.
func (h *RecurringHandler) List(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.DB.Query(`
		SELECT id, wallet_id, transaction_type, amount, income_category_id, expense_category_id,
		       COALESCE(note,''), frequency, day_of_month, to_char(start_date,'YYYY-MM-DD'),
		       to_char(end_date,'YYYY-MM-DD'), to_char(next_run_date,'YYYY-MM-DD'), is_active
		FROM recurring_rules WHERE user_id=$1 ORDER BY next_run_date`, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch recurring rules")
		return
	}
	defer rows.Close()

	type ruleOut struct {
		ID                string  `json:"id"`
		WalletID          string  `json:"wallet_id"`
		TransactionType   string  `json:"transaction_type"`
		Amount            float64 `json:"amount"`
		IncomeCategoryID  *int    `json:"income_category_id,omitempty"`
		ExpenseCategoryID *int    `json:"expense_category_id,omitempty"`
		Note              string  `json:"note"`
		Frequency         string  `json:"frequency"`
		DayOfMonth        *int    `json:"day_of_month,omitempty"`
		StartDate         string  `json:"start_date"`
		EndDate           *string `json:"end_date,omitempty"`
		NextRunDate       string  `json:"next_run_date"`
		IsActive          bool    `json:"is_active"`
	}

	out := []ruleOut{}
	for rows.Next() {
		var ru ruleOut
		var incomeCatID, expenseCatID sql.NullInt64
		var dayOfMonth sql.NullInt64
		var endDate sql.NullString
		if err := rows.Scan(&ru.ID, &ru.WalletID, &ru.TransactionType, &ru.Amount, &incomeCatID, &expenseCatID,
			&ru.Note, &ru.Frequency, &dayOfMonth, &ru.StartDate, &endDate, &ru.NextRunDate, &ru.IsActive); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if incomeCatID.Valid {
			v := int(incomeCatID.Int64)
			ru.IncomeCategoryID = &v
		}
		if expenseCatID.Valid {
			v := int(expenseCatID.Int64)
			ru.ExpenseCategoryID = &v
		}
		if dayOfMonth.Valid {
			v := int(dayOfMonth.Int64)
			ru.DayOfMonth = &v
		}
		if endDate.Valid {
			ru.EndDate = &endDate.String
		}
		out = append(out, ru)
	}
	httpx.JSON(w, http.StatusOK, out)
}

// Create adds a new recurring rule (e.g. monthly salary or rent).
func (h *RecurringHandler) Create(w http.ResponseWriter, r *http.Request, userID string) {
	var req recurringRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.WalletID == "" || req.StartDate == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Frequency == "" {
		req.Frequency = "monthly"
	}

	var id string
	err := h.DB.QueryRow(`
		INSERT INTO recurring_rules
			(user_id, wallet_id, transaction_type, amount, income_category_id, expense_category_id,
			 note, frequency, day_of_month, start_date, end_date, next_run_date)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$10)
		RETURNING id`,
		userID, req.WalletID, req.TransactionType, req.Amount, req.IncomeCategoryID, req.ExpenseCategoryID,
		req.Note, req.Frequency, req.DayOfMonth, req.StartDate, req.EndDate,
	).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create recurring rule: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id})
}

// Deactivate stops a recurring rule from generating future transactions.
func (h *RecurringHandler) Deactivate(w http.ResponseWriter, r *http.Request, userID string) {
	id := chi.URLParam(r, "id")
	res, err := h.DB.Exec(`UPDATE recurring_rules SET is_active=FALSE WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to deactivate rule")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "recurring rule not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "deactivated"})
}

// RunDue finds all active recurring rules whose next_run_date has arrived,
// materializes them into real transactions, and advances next_run_date.
// In production this is called by a scheduled job (cron / systemd timer);
// it is also exposed as an authenticated endpoint so it can be triggered
// manually or by an external scheduler (e.g. a cloud Cron Job hitting this
// route once a day).
func (h *RecurringHandler) RunDue(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.DB.Query(`
		SELECT id, wallet_id, transaction_type, amount, income_category_id, expense_category_id,
		       note, frequency, day_of_month, to_char(next_run_date,'YYYY-MM-DD'), to_char(end_date,'YYYY-MM-DD')
		FROM recurring_rules
		WHERE user_id=$1 AND is_active=TRUE AND next_run_date <= CURRENT_DATE`, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to query due rules")
		return
	}
	defer rows.Close()

	type due struct {
		id, walletID, txType, note, frequency, nextRunDate string
		amount                                             float64
		incomeCatID, expenseCatID, dayOfMonth              sql.NullInt64
		endDate                                            sql.NullString
	}
	var dues []due
	for rows.Next() {
		var d due
		if err := rows.Scan(&d.id, &d.walletID, &d.txType, &d.amount, &d.incomeCatID, &d.expenseCatID,
			&d.note, &d.frequency, &d.dayOfMonth, &d.nextRunDate, &d.endDate); err != nil {
			continue
		}
		dues = append(dues, d)
	}
	rows.Close()

	created := 0
	today := time.Now().Truncate(24 * time.Hour)

	for _, d := range dues {
		nextRun, err := time.Parse("2006-01-02", d.nextRunDate)
		if err != nil {
			continue
		}

		active := true
		// Materialize every missed occurrence up to today (capped at 366
		// iterations as a safety guard against malformed data), so calling
		// this endpoint after a long gap catches up fully instead of only
		// advancing one period per call.
		for i := 0; i < 366 && !nextRun.After(today) && active; i++ {
			_, err = h.DB.Exec(`
				INSERT INTO transactions
					(user_id, wallet_id, transaction_type, amount, tx_date, note,
					 income_category_id, expense_category_id, tax_year, is_recurring, recurring_rule_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,TRUE,$10)`,
				userID, d.walletID, d.txType, d.amount, nextRun.Format("2006-01-02"), d.note,
				d.incomeCatID, d.expenseCatID, nextRun.Year(), d.id,
			)
			if err != nil {
				break
			}
			created++

			switch d.frequency {
			case "daily":
				nextRun = nextRun.AddDate(0, 0, 1)
			case "weekly":
				nextRun = nextRun.AddDate(0, 0, 7)
			case "yearly":
				nextRun = nextRun.AddDate(1, 0, 0)
			default: // monthly
				nextRun = nextRun.AddDate(0, 1, 0)
			}

			if d.endDate.Valid {
				if endDate, err := time.Parse("2006-01-02", d.endDate.String); err == nil && !nextRun.Before(endDate) {
					active = false
				}
			}
		}

		h.DB.Exec(`UPDATE recurring_rules SET next_run_date=$1, is_active=$2 WHERE id=$3`,
			nextRun.Format("2006-01-02"), active, d.id)
	}

	httpx.JSON(w, http.StatusOK, map[string]int{"transactions_created": created})
}
