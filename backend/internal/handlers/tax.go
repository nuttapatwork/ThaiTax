package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/taxengine"
)

type TaxHandler struct {
	DB *sql.DB
}

// TaxCalculationResult is the full shape returned by both the real-time
// calculator and the What-If simulator, so the frontend can render both
// with the same component.
type TaxCalculationResult struct {
	TaxYear               int                                 `json:"tax_year"`
	TotalGrossIncome      float64                             `json:"total_gross_income"`
	IncomeByCategory      []taxengine.ExpenseDeductionResult  `json:"income_by_category"`
	TotalExpenseDeduction float64                             `json:"total_expense_deduction"`
	TotalAllowance        float64                             `json:"total_allowance"`
	AllowanceByType       map[string]float64                  `json:"allowance_by_type"`
	NetIncome             float64                             `json:"net_income"`
	TaxResult             taxengine.ProgressiveTaxResult      `json:"tax_result"`
	Violations            []taxengine.DeductionLimitViolation `json:"violations"`
}

func loadBrackets(db *sql.DB, taxYear int) ([]taxengine.Bracket, error) {
	rows, err := db.Query(`SELECT min_income, COALESCE(max_income,0), rate FROM tax_brackets WHERE tax_year=$1`, taxYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var brackets []taxengine.Bracket
	for rows.Next() {
		var b taxengine.Bracket
		if err := rows.Scan(&b.MinIncome, &b.MaxIncome, &b.Rate); err != nil {
			return nil, err
		}
		brackets = append(brackets, b)
	}
	return brackets, nil
}

func loadIncomeCategoryRules(db *sql.DB) (map[string]taxengine.CategoryRule, error) {
	rows, err := db.Query(`SELECT code, deduction_type, COALESCE(deduction_flat_rate,0), COALESCE(deduction_flat_cap,0) FROM income_categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rules := map[string]taxengine.CategoryRule{}
	for rows.Next() {
		var rule taxengine.CategoryRule
		if err := rows.Scan(&rule.Code, &rule.DeductionType, &rule.DeductionFlatRate, &rule.DeductionFlatCap); err != nil {
			return nil, err
		}
		rules[rule.Code] = rule
	}
	return rules, nil
}

// computeFullTax is the shared engine used by both the real calculator and
// the What-If simulator. extraIncome/extraDeductions (keyed by code) let the
// caller layer hypothetical amounts on top of what's already recorded.
func computeFullTax(db *sql.DB, userID string, taxYear int, extraIncomeByCategory, extraDeductionByCode map[string]float64) (*TaxCalculationResult, error) {
	categoryRules, err := loadIncomeCategoryRules(db)
	if err != nil {
		return nil, err
	}
	deductionRules, err := loadDeductionRules(db)
	if err != nil {
		return nil, err
	}
	brackets, err := loadBrackets(db, taxYear)
	if err != nil {
		return nil, err
	}

	// 1) Aggregate real recorded income per category (มาตรา 40 code).
	incomeByCategory := map[string]float64{}
	rows, err := db.Query(`
		SELECT ic.code, SUM(t.amount)
		FROM transactions t
		JOIN income_categories ic ON ic.id = t.income_category_id
		WHERE t.user_id=$1 AND t.tax_year=$2 AND t.transaction_type='income'
		GROUP BY ic.code`, userID, taxYear)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var amt float64
		if err := rows.Scan(&code, &amt); err != nil {
			rows.Close()
			return nil, err
		}
		incomeByCategory[code] = amt
	}
	rows.Close()

	for code, amt := range extraIncomeByCategory {
		incomeByCategory[code] += amt
	}

	// 2) Apply มาตรา 40 expense deductions per category.
	var totalGross, totalExpenseDeduction, totalNetAfterExpense float64
	var incomeBreakdown []taxengine.ExpenseDeductionResult
	for code, amt := range incomeByCategory {
		rule, ok := categoryRules[code]
		if !ok {
			continue
		}
		res := taxengine.CalcExpenseDeduction(rule, amt)
		incomeBreakdown = append(incomeBreakdown, res)
		totalGross += amt
		totalExpenseDeduction += res.DeductionAmount
		totalNetAfterExpense += res.NetAfterExpense
	}

	// 3) Aggregate real deduction entries, apply extras, then clamp to legal caps.
	claimedByType := map[string]float64{}
	quantityByType := map[string]float64{}
	// Personal allowance always applies automatically (60,000 THB baseline).
	claimedByType["personal"] = 60000
	quantityByType["personal"] = 1

	rows2, err := db.Query(`
		SELECT dt.code, SUM(de.amount * de.quantity), SUM(de.quantity)
		FROM deduction_entries de
		JOIN deduction_types dt ON dt.id = de.deduction_type_id
		WHERE de.user_id=$1 AND de.tax_year=$2 AND de.is_simulated=FALSE
		GROUP BY dt.code`, userID, taxYear)
	if err != nil {
		return nil, err
	}
	for rows2.Next() {
		var code string
		var amt, qty float64
		if err := rows2.Scan(&code, &amt, &qty); err != nil {
			rows2.Close()
			return nil, err
		}
		claimedByType[code] += amt
		quantityByType[code] += qty
	}
	rows2.Close()

	for code, amt := range extraDeductionByCode {
		claimedByType[code] += amt
		if _, ok := quantityByType[code]; !ok {
			quantityByType[code] = 1
		}
	}

	violations := taxengine.ValidateDeductionLimits(claimedByType, deductionRules, totalGross, quantityByType)
	clamped := taxengine.ClampDeductionsToLimits(claimedByType, deductionRules, totalGross, quantityByType)

	var totalAllowance float64
	for _, v := range clamped {
		totalAllowance += v
	}

	netIncome := totalNetAfterExpense - totalAllowance
	if netIncome < 0 {
		netIncome = 0
	}

	taxResult := taxengine.CalcProgressiveTax(netIncome, brackets)

	return &TaxCalculationResult{
		TaxYear:               taxYear,
		TotalGrossIncome:      totalGross,
		IncomeByCategory:      incomeBreakdown,
		TotalExpenseDeduction: totalExpenseDeduction,
		TotalAllowance:        totalAllowance,
		AllowanceByType:       clamped,
		NetIncome:             netIncome,
		TaxResult:             taxResult,
		Violations:            violations,
	}, nil
}

// Calculate returns the real-time tax calculation for a tax year, based
// entirely on data the user has actually recorded.
func (h *TaxHandler) Calculate(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear, err := strconv.Atoi(r.URL.Query().Get("tax_year"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}
	result, err := computeFullTax(h.DB, userID, taxYear, nil, nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to calculate tax: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, result)
}

type whatIfRequest struct {
	TaxYear         int                `json:"tax_year"`
	ExtraIncome     map[string]float64 `json:"extra_income"`     // by มาตรา 40 code
	ExtraDeductions map[string]float64 `json:"extra_deductions"` // by deduction type code
}

// WhatIf simulates the tax impact of hypothetical additional income or
// deductions without persisting anything (What-If Analysis feature).
func (h *TaxHandler) WhatIf(w http.ResponseWriter, r *http.Request, userID string) {
	var req whatIfRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.TaxYear == 0 {
		httpx.Error(w, http.StatusBadRequest, "tax_year is required")
		return
	}

	baseline, err := computeFullTax(h.DB, userID, req.TaxYear, nil, nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to compute baseline: "+err.Error())
		return
	}
	simulated, err := computeFullTax(h.DB, userID, req.TaxYear, req.ExtraIncome, req.ExtraDeductions)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to compute simulation: "+err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"baseline":       baseline,
		"simulated":      simulated,
		"tax_difference": simulated.TaxResult.TaxDue - baseline.TaxResult.TaxDue,
	})
}

// BracketAlert reports how close the user is to crossing into a higher tax
// bracket, given their currently recorded net income.
func (h *TaxHandler) BracketAlert(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear, err := strconv.Atoi(r.URL.Query().Get("tax_year"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}
	result, err := computeFullTax(h.DB, userID, taxYear, nil, nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to calculate tax")
		return
	}

	warn := result.TaxResult.NextBracketGap > 0 && result.TaxResult.NextBracketGap < 50000
	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"current_marginal_rate": result.TaxResult.MarginalRate,
		"next_bracket_rate":     result.TaxResult.NextBracketRate,
		"gap_to_next_bracket":   result.TaxResult.NextBracketGap,
		"should_warn":           warn,
	})
}
