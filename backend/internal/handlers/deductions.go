package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/models"
	"thaitax-backend/internal/taxengine"
)

type DeductionHandler struct {
	DB *sql.DB
}

// List returns all real (non-simulated) deduction entries for a tax year.
func (h *DeductionHandler) List(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear := r.URL.Query().Get("tax_year")
	if taxYear == "" {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT de.id, de.deduction_type_id, dt.code, de.tax_year, de.amount, de.quantity,
		       COALESCE(de.note,''), de.receipt_id, de.is_simulated, de.created_at
		FROM deduction_entries de
		JOIN deduction_types dt ON dt.id = de.deduction_type_id
		WHERE de.user_id = $1 AND de.tax_year = $2 AND de.is_simulated = FALSE
		ORDER BY de.created_at DESC`, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch deductions")
		return
	}
	defer rows.Close()

	type entryOut struct {
		models.DeductionEntry
		TypeCode string `json:"type_code"`
	}
	out := []entryOut{}
	for rows.Next() {
		var e entryOut
		var receiptID sql.NullString
		if err := rows.Scan(&e.ID, &e.DeductionTypeID, &e.TypeCode, &e.TaxYear, &e.Amount, &e.Quantity,
			&e.Note, &receiptID, &e.IsSimulated, &e.CreatedAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if receiptID.Valid {
			e.ReceiptID = &receiptID.String
		}
		e.UserID = userID
		out = append(out, e)
	}
	httpx.JSON(w, http.StatusOK, out)
}

type deductionRequest struct {
	DeductionTypeID int     `json:"deduction_type_id"`
	TaxYear         int     `json:"tax_year"`
	Amount          float64 `json:"amount"`
	Quantity        int     `json:"quantity"`
	Note            string  `json:"note"`
	ReceiptID       *string `json:"receipt_id"`
}

// Create adds a deduction entry, then returns any limit violations so the UI
// can warn the user immediately (Limit Validation feature).
func (h *DeductionHandler) Create(w http.ResponseWriter, r *http.Request, userID string) {
	var req deductionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.DeductionTypeID == 0 || req.TaxYear == 0 {
		httpx.Error(w, http.StatusBadRequest, "deduction_type_id, tax_year, amount are required")
		return
	}
	if req.Quantity == 0 {
		req.Quantity = 1
	}

	var id string
	err := h.DB.QueryRow(`
		INSERT INTO deduction_entries (user_id, deduction_type_id, tax_year, amount, quantity, note, receipt_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		userID, req.DeductionTypeID, req.TaxYear, req.Amount, req.Quantity, req.Note, req.ReceiptID,
	).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create deduction entry")
		return
	}

	violations, totalIncome, err := checkLimitsForYear(h.DB, userID, req.TaxYear)
	if err != nil {
		httpx.JSON(w, http.StatusCreated, map[string]interface{}{"id": id})
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]interface{}{
		"id":           id,
		"violations":   violations,
		"total_income": totalIncome,
	})
}

// Update edits a deduction entry.
func (h *DeductionHandler) Update(w http.ResponseWriter, r *http.Request, userID string) {
	entryID := chi.URLParam(r, "id")
	var req deductionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res, err := h.DB.Exec(`
		UPDATE deduction_entries SET deduction_type_id=$1, amount=$2, quantity=$3, note=$4
		WHERE id=$5 AND user_id=$6`,
		req.DeductionTypeID, req.Amount, req.Quantity, req.Note, entryID, userID,
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to update deduction")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "deduction entry not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// Delete removes a deduction entry.
func (h *DeductionHandler) Delete(w http.ResponseWriter, r *http.Request, userID string) {
	entryID := chi.URLParam(r, "id")
	res, err := h.DB.Exec(`DELETE FROM deduction_entries WHERE id=$1 AND user_id=$2`, entryID, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to delete deduction")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "deduction entry not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// checkLimitsForYear aggregates a user's claimed deductions for a tax year
// and validates them against legal caps. Shared by Create() and the
// dedicated /limits-check endpoint.
func checkLimitsForYear(db *sql.DB, userID string, taxYear int) ([]taxengine.DeductionLimitViolation, float64, error) {
	rules, err := loadDeductionRules(db)
	if err != nil {
		return nil, 0, err
	}

	claimed := map[string]float64{}
	quantities := map[string]float64{}
	rows, err := db.Query(`
		SELECT dt.code, SUM(de.amount * de.quantity), SUM(de.quantity)
		FROM deduction_entries de
		JOIN deduction_types dt ON dt.id = de.deduction_type_id
		WHERE de.user_id = $1 AND de.tax_year = $2 AND de.is_simulated = FALSE
		GROUP BY dt.code`, userID, taxYear)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var amt, qty float64
		if err := rows.Scan(&code, &amt, &qty); err != nil {
			return nil, 0, err
		}
		claimed[code] = amt
		quantities[code] = qty
	}

	totalIncome, err := sumGrossIncome(db, userID, taxYear)
	if err != nil {
		return nil, 0, err
	}

	violations := taxengine.ValidateDeductionLimits(claimed, rules, totalIncome, quantities)
	return violations, totalIncome, nil
}

func loadDeductionRules(db *sql.DB) ([]taxengine.DeductionRule, error) {
	rows, err := db.Query(`SELECT code, COALESCE(max_amount,0), COALESCE(max_percent_income,0), COALESCE(combined_group,'') FROM deduction_types WHERE is_active = TRUE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rules []taxengine.DeductionRule
	for rows.Next() {
		var rule taxengine.DeductionRule
		if err := rows.Scan(&rule.Code, &rule.MaxAmount, &rule.MaxPercentIncome, &rule.CombinedGroup); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func sumGrossIncome(db *sql.DB, userID string, taxYear int) (float64, error) {
	var total sql.NullFloat64
	err := db.QueryRow(`
		SELECT SUM(amount) FROM transactions
		WHERE user_id=$1 AND tax_year=$2 AND transaction_type='income'`, userID, taxYear,
	).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

// LimitsCheck is a standalone endpoint for re-checking limits without
// creating a new entry (used after edits, or for the What-If dashboard badge).
func (h *DeductionHandler) LimitsCheck(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear, err := strconv.Atoi(r.URL.Query().Get("tax_year"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}
	violations, totalIncome, err := checkLimitsForYear(h.DB, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to check limits")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"violations":   violations,
		"total_income": totalIncome,
	})
}
