package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/models"
)

type TransactionHandler struct {
	DB *sql.DB
}

// List returns transactions for the user, optionally filtered by tax_year,
// wallet_id, transaction_type, and paginated with limit/offset.
func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request, userID string) {
	q := r.URL.Query()
	taxYear := q.Get("tax_year")
	if taxYear == "" {
		taxYear = strconv.Itoa(time.Now().Year() + 543 - 543) // current Gregorian year
	}
	walletID := q.Get("wallet_id")
	txType := q.Get("transaction_type")

	limit := 50
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 200 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(q.Get("offset")); err == nil && o >= 0 {
		offset = o
	}

	query := `
		SELECT id, wallet_id, transaction_type, amount, to_char(tx_date, 'YYYY-MM-DD'), COALESCE(note,''),
		       income_category_id, expense_category_id, tax_year, is_recurring, receipt_id, created_at
		FROM transactions
		WHERE user_id = $1 AND tax_year = $2`
	args := []interface{}{userID, taxYear}
	argN := 3

	if walletID != "" {
		query += " AND wallet_id = $" + strconv.Itoa(argN)
		args = append(args, walletID)
		argN++
	}
	if txType != "" {
		query += " AND transaction_type = $" + strconv.Itoa(argN)
		args = append(args, txType)
		argN++
	}
	query += " ORDER BY tx_date DESC, created_at DESC LIMIT $" + strconv.Itoa(argN) + " OFFSET $" + strconv.Itoa(argN+1)
	args = append(args, limit, offset)

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch transactions")
		return
	}
	defer rows.Close()

	out := []models.Transaction{}
	for rows.Next() {
		var t models.Transaction
		var incomeCatID, expenseCatID sql.NullInt64
		var receiptID sql.NullString
		if err := rows.Scan(&t.ID, &t.WalletID, &t.TransactionType, &t.Amount, &t.TxDate, &t.Note,
			&incomeCatID, &expenseCatID, &t.TaxYear, &t.IsRecurring, &receiptID, &t.CreatedAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "scan error")
			return
		}
		if incomeCatID.Valid {
			v := int(incomeCatID.Int64)
			t.IncomeCategoryID = &v
		}
		if expenseCatID.Valid {
			v := int(expenseCatID.Int64)
			t.ExpenseCategoryID = &v
		}
		if receiptID.Valid {
			t.ReceiptID = &receiptID.String
		}
		t.UserID = userID
		out = append(out, t)
	}
	httpx.JSON(w, http.StatusOK, out)
}

type transactionRequest struct {
	WalletID          string  `json:"wallet_id"`
	TransactionType   string  `json:"transaction_type"`
	Amount            float64 `json:"amount"`
	TxDate            string  `json:"tx_date"`
	Note              string  `json:"note"`
	IncomeCategoryID  *int    `json:"income_category_id"`
	ExpenseCategoryID *int    `json:"expense_category_id"`
	ReceiptID         *string `json:"receipt_id"`
}

func validTxType(t string) bool {
	return t == "income" || t == "expense" || t == "transfer"
}

// Create records a new income/expense/transfer entry.
func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request, userID string) {
	var req transactionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.WalletID == "" || !validTxType(req.TransactionType) || req.Amount < 0 || req.TxDate == "" {
		httpx.Error(w, http.StatusBadRequest, "wallet_id, transaction_type, amount, tx_date are required")
		return
	}
	if req.TransactionType == "income" && req.IncomeCategoryID == nil {
		httpx.Error(w, http.StatusBadRequest, "income_category_id is required for income transactions")
		return
	}
	if req.TransactionType == "expense" && req.ExpenseCategoryID == nil {
		httpx.Error(w, http.StatusBadRequest, "expense_category_id is required for expense transactions")
		return
	}

	parsedDate, err := time.Parse("2006-01-02", req.TxDate)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tx_date must be in YYYY-MM-DD format")
		return
	}
	taxYear := parsedDate.Year()

	var id string
	err = h.DB.QueryRow(`
		INSERT INTO transactions
			(user_id, wallet_id, transaction_type, amount, tx_date, note,
			 income_category_id, expense_category_id, tax_year, receipt_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id`,
		userID, req.WalletID, req.TransactionType, req.Amount, req.TxDate, req.Note,
		req.IncomeCategoryID, req.ExpenseCategoryID, taxYear, req.ReceiptID,
	).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create transaction: "+err.Error())
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]interface{}{"id": id, "tax_year": taxYear})
}

// Update edits an existing transaction owned by the user.
func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request, userID string) {
	txID := chi.URLParam(r, "id")
	var req transactionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	parsedDate, err := time.Parse("2006-01-02", req.TxDate)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "tx_date must be in YYYY-MM-DD format")
		return
	}

	res, err := h.DB.Exec(`
		UPDATE transactions SET
			wallet_id=$1, transaction_type=$2, amount=$3, tx_date=$4, note=$5,
			income_category_id=$6, expense_category_id=$7, tax_year=$8
		WHERE id=$9 AND user_id=$10`,
		req.WalletID, req.TransactionType, req.Amount, req.TxDate, req.Note,
		req.IncomeCategoryID, req.ExpenseCategoryID, parsedDate.Year(), txID, userID,
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to update transaction")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "transaction not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// Delete removes a transaction owned by the user.
func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request, userID string) {
	txID := chi.URLParam(r, "id")
	res, err := h.DB.Exec(`DELETE FROM transactions WHERE id=$1 AND user_id=$2`, txID, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to delete transaction")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "transaction not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
