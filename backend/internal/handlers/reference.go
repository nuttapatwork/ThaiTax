package handlers

import (
	"database/sql"
	"net/http"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/models"
)

// ReferenceHandler serves mostly-static lookup data: income categories
// (มาตรา 40), expense categories, deduction types, and tax brackets.
type ReferenceHandler struct {
	DB *sql.DB
}

func (h *ReferenceHandler) IncomeCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT id, code, name_th, name_en, description, deduction_type, deduction_flat_rate, deduction_flat_cap
		FROM income_categories ORDER BY code`)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch income categories")
		return
	}
	defer rows.Close()

	out := []models.IncomeCategory{}
	for rows.Next() {
		var c models.IncomeCategory
		var rate, cap sql.NullFloat64
		if err := rows.Scan(&c.ID, &c.Code, &c.NameTH, &c.NameEN, &c.Description, &c.DeductionType, &rate, &cap); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if rate.Valid {
			c.DeductionFlatRate = &rate.Float64
		}
		if cap.Valid {
			c.DeductionFlatCap = &cap.Float64
		}
		out = append(out, c)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *ReferenceHandler) ExpenseCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name_th, name_en, icon FROM expense_categories ORDER BY id`)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch expense categories")
		return
	}
	defer rows.Close()

	out := []models.ExpenseCategory{}
	for rows.Next() {
		var c models.ExpenseCategory
		if err := rows.Scan(&c.ID, &c.NameTH, &c.NameEN, &c.Icon); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		out = append(out, c)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *ReferenceHandler) DeductionTypes(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT id, code, name_th, name_en, category, max_amount, max_percent_income, combined_group
		FROM deduction_types WHERE is_active = TRUE ORDER BY category, id`)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch deduction types")
		return
	}
	defer rows.Close()

	out := []models.DeductionType{}
	for rows.Next() {
		var d models.DeductionType
		var maxAmt, maxPct sql.NullFloat64
		var group sql.NullString
		if err := rows.Scan(&d.ID, &d.Code, &d.NameTH, &d.NameEN, &d.Category, &maxAmt, &maxPct, &group); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if maxAmt.Valid {
			d.MaxAmount = &maxAmt.Float64
		}
		if maxPct.Valid {
			d.MaxPercentIncome = &maxPct.Float64
		}
		if group.Valid {
			d.CombinedGroup = &group.String
		}
		out = append(out, d)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *ReferenceHandler) TaxBrackets(w http.ResponseWriter, r *http.Request) {
	year := r.URL.Query().Get("year")
	if year == "" {
		year = "2026"
	}
	rows, err := h.DB.Query(`
		SELECT id, tax_year, min_income, max_income, rate FROM tax_brackets
		WHERE tax_year = $1 ORDER BY min_income`, year)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch tax brackets")
		return
	}
	defer rows.Close()

	out := []models.TaxBracket{}
	for rows.Next() {
		var b models.TaxBracket
		var maxIncome sql.NullFloat64
		if err := rows.Scan(&b.ID, &b.TaxYear, &b.MinIncome, &maxIncome, &b.Rate); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if maxIncome.Valid {
			b.MaxIncome = &maxIncome.Float64
		}
		out = append(out, b)
	}
	httpx.JSON(w, http.StatusOK, out)
}
