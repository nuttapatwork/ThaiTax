package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"thaitax-backend/internal/httpx"
)

type DashboardHandler struct {
	DB *sql.DB
}

type categorySlice struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}

type deductionProgress struct {
	Code       string  `json:"code"`
	NameTH     string  `json:"name_th"`
	Claimed    float64 `json:"claimed"`
	Target     float64 `json:"target"`
	MaxAllowed float64 `json:"max_allowed"`
	Percent    float64 `json:"percent"` // claimed / max_allowed * 100
}

type yearTrend struct {
	Year         int     `json:"year"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
}

// Summary powers the Interactive Dashboard: income/expense composition,
// deduction-goal progress bars, and a multi-year income/expense trend line.
func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear, err := strconv.Atoi(r.URL.Query().Get("tax_year"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}

	incomeByCategory, err := querySlices(h.DB, `
		SELECT ic.name_th, SUM(t.amount) FROM transactions t
		JOIN income_categories ic ON ic.id = t.income_category_id
		WHERE t.user_id=$1 AND t.tax_year=$2 AND t.transaction_type='income'
		GROUP BY ic.name_th ORDER BY 2 DESC`, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load income breakdown")
		return
	}

	expenseByCategory, err := querySlices(h.DB, `
		SELECT ec.name_th, SUM(t.amount) FROM transactions t
		JOIN expense_categories ec ON ec.id = t.expense_category_id
		WHERE t.user_id=$1 AND t.tax_year=$2 AND t.transaction_type='expense'
		GROUP BY ec.name_th ORDER BY 2 DESC`, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load expense breakdown")
		return
	}

	var totalIncome, totalExpense float64
	_ = h.DB.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM transactions WHERE user_id=$1 AND tax_year=$2 AND transaction_type='income'`, userID, taxYear).Scan(&totalIncome)
	_ = h.DB.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM transactions WHERE user_id=$1 AND tax_year=$2 AND transaction_type='expense'`, userID, taxYear).Scan(&totalExpense)

	// Deduction goal progress
	rows, err := h.DB.Query(`
		SELECT dt.code, dt.name_th, COALESCE(dt.max_amount,0),
		       COALESCE((SELECT SUM(de.amount * de.quantity) FROM deduction_entries de
		                 WHERE de.user_id=$1 AND de.tax_year=$2 AND de.deduction_type_id=dt.id AND de.is_simulated=FALSE), 0) AS claimed,
		       COALESCE((SELECT target_amount FROM deduction_goals g
		                 WHERE g.user_id=$1 AND g.tax_year=$2 AND g.deduction_type_id=dt.id), 0) AS target
		FROM deduction_types dt
		WHERE dt.is_active = TRUE AND dt.category IN ('investment','insurance')
		ORDER BY dt.id`, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load deduction progress")
		return
	}
	defer rows.Close()

	progress := []deductionProgress{}
	for rows.Next() {
		var p deductionProgress
		if err := rows.Scan(&p.Code, &p.NameTH, &p.MaxAllowed, &p.Claimed, &p.Target); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if p.MaxAllowed > 0 {
			p.Percent = (p.Claimed / p.MaxAllowed) * 100
			if p.Percent > 100 {
				p.Percent = 100
			}
		}
		progress = append(progress, p)
	}

	// Multi-year trend (last 5 years including current)
	trendRows, err := h.DB.Query(`
		SELECT tax_year,
		       SUM(CASE WHEN transaction_type='income' THEN amount ELSE 0 END),
		       SUM(CASE WHEN transaction_type='expense' THEN amount ELSE 0 END)
		FROM transactions
		WHERE user_id=$1 AND tax_year BETWEEN $2 AND $3
		GROUP BY tax_year ORDER BY tax_year`, userID, taxYear-4, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load trend")
		return
	}
	defer trendRows.Close()

	trend := []yearTrend{}
	for trendRows.Next() {
		var t yearTrend
		if err := trendRows.Scan(&t.Year, &t.TotalIncome, &t.TotalExpense); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		trend = append(trend, t)
	}

	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"tax_year":            taxYear,
		"total_income":        totalIncome,
		"total_expense":       totalExpense,
		"net_cashflow":        totalIncome - totalExpense,
		"income_by_category":  incomeByCategory,
		"expense_by_category": expenseByCategory,
		"deduction_progress":  progress,
		"multi_year_trend":    trend,
	})
}

func querySlices(db *sql.DB, query string, args ...interface{}) ([]categorySlice, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []categorySlice{}
	for rows.Next() {
		var c categorySlice
		if err := rows.Scan(&c.Label, &c.Amount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
