package handlers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"thaitax-backend/internal/httpx"
)

type ExportHandler struct {
	DB *sql.DB
}

// TransactionsCSV streams all of a user's transactions for a tax year as a
// downloadable CSV file (Tax Filing Export / general bookkeeping export).
func (h *ExportHandler) TransactionsCSV(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear := r.URL.Query().Get("tax_year")
	if taxYear == "" {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT to_char(t.tx_date, 'YYYY-MM-DD'), t.transaction_type, w.name,
		       COALESCE(ic.name_th, ec.name_th, ''), t.amount, COALESCE(t.note,'')
		FROM transactions t
		JOIN wallets w ON w.id = t.wallet_id
		LEFT JOIN income_categories ic ON ic.id = t.income_category_id
		LEFT JOIN expense_categories ec ON ec.id = t.expense_category_id
		WHERE t.user_id=$1 AND t.tax_year=$2
		ORDER BY t.tx_date`, userID, taxYear)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch transactions")
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="transactions_%s.csv"`, taxYear))
	w.Write([]byte("\xEF\xBB\xBF")) // UTF-8 BOM so Excel renders Thai characters correctly

	cw := csv.NewWriter(w)
	cw.Write([]string{"วันที่", "ประเภท", "กระเป๋าเงิน", "หมวดหมู่", "จำนวนเงิน", "หมายเหตุ"})
	for rows.Next() {
		var date, txType, wallet, category, note string
		var amount float64
		if err := rows.Scan(&date, &txType, &wallet, &category, &amount, &note); err != nil {
			continue
		}
		cw.Write([]string{date, txType, wallet, category, strconv.FormatFloat(amount, 'f', 2, 64), note})
	}
	cw.Flush()
}

// TaxFilingSummary computes and persists (as a snapshot) the numbers needed
// for ภ.ง.ด.90/91, structured to mirror the official form sections, and
// returns them as JSON (the frontend can render this to PDF, or the client
// can request ?format=csv for a spreadsheet-friendly version).
func (h *ExportHandler) TaxFilingSummary(w http.ResponseWriter, r *http.Request, userID string) {
	taxYear, err := strconv.Atoi(r.URL.Query().Get("tax_year"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tax_year query parameter is required")
		return
	}
	formType := r.URL.Query().Get("form_type")
	if formType != "90" && formType != "91" {
		formType = "90"
	}

	result, err := computeFullTax(h.DB, userID, taxYear, nil, nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to calculate tax: "+err.Error())
		return
	}

	breakdownJSON, _ := json.Marshal(result)

	_, err = h.DB.Exec(`
		INSERT INTO tax_filing_snapshots
			(user_id, tax_year, form_type, total_income, total_expense_deduction,
			 total_allowance, net_income, tax_due, tax_withheld, tax_payable_or_refund, breakdown_json)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,0,$8,$9)
		ON CONFLICT (user_id, tax_year, form_type) DO UPDATE SET
			total_income=EXCLUDED.total_income,
			total_expense_deduction=EXCLUDED.total_expense_deduction,
			total_allowance=EXCLUDED.total_allowance,
			net_income=EXCLUDED.net_income,
			tax_due=EXCLUDED.tax_due,
			tax_payable_or_refund=EXCLUDED.tax_payable_or_refund,
			breakdown_json=EXCLUDED.breakdown_json,
			generated_at=now()`,
		userID, taxYear, formType, result.TotalGrossIncome, result.TotalExpenseDeduction,
		result.TotalAllowance, result.NetIncome, result.TaxResult.TaxDue, breakdownJSON,
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to save filing snapshot: "+err.Error())
		return
	}

	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="tax_filing_%d_%s.csv"`, taxYear, formType))
		w.Write([]byte("\xEF\xBB\xBF"))
		cw := csv.NewWriter(w)
		cw.Write([]string{"รายการ", "จำนวนเงิน (บาท)"})
		cw.Write([]string{"เงินได้รวมทั้งปี (มาตรา 40)", strconv.FormatFloat(result.TotalGrossIncome, 'f', 2, 64)})
		cw.Write([]string{"หักค่าใช้จ่าย", strconv.FormatFloat(result.TotalExpenseDeduction, 'f', 2, 64)})
		cw.Write([]string{"หักค่าลดหย่อนรวม", strconv.FormatFloat(result.TotalAllowance, 'f', 2, 64)})
		cw.Write([]string{"เงินได้สุทธิ", strconv.FormatFloat(result.NetIncome, 'f', 2, 64)})
		cw.Write([]string{"ภาษีที่ต้องชำระ", strconv.FormatFloat(result.TaxResult.TaxDue, 'f', 2, 64)})
		cw.Flush()
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"form_type":   formType,
		"tax_year":    taxYear,
		"calculation": result,
	})
}
