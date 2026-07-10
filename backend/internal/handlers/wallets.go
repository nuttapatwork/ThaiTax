package handlers

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/models"
)

type WalletHandler struct {
	DB *sql.DB
}

// List returns all wallets for the user with computed current balances.
func (h *WalletHandler) List(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.DB.Query(`
		SELECT w.id, w.name, w.wallet_type, w.color, w.icon, w.opening_balance, w.is_archived,
		       w.opening_balance
		         + COALESCE(SUM(CASE WHEN t.transaction_type = 'income' THEN t.amount ELSE 0 END), 0)
		         - COALESCE(SUM(CASE WHEN t.transaction_type = 'expense' THEN t.amount ELSE 0 END), 0) AS current_balance
		FROM wallets w
		LEFT JOIN transactions t ON t.wallet_id = w.id
		WHERE w.user_id = $1
		GROUP BY w.id
		ORDER BY w.created_at ASC`, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch wallets")
		return
	}
	defer rows.Close()

	wallets := []models.Wallet{}
	for rows.Next() {
		var wal models.Wallet
		if err := rows.Scan(&wal.ID, &wal.Name, &wal.WalletType, &wal.Color, &wal.Icon,
			&wal.OpeningBalance, &wal.IsArchived, &wal.CurrentBalance); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "failed to scan wallet")
			return
		}
		wal.UserID = userID
		wallets = append(wallets, wal)
	}
	httpx.JSON(w, http.StatusOK, wallets)
}

type walletRequest struct {
	Name           string  `json:"name"`
	WalletType     string  `json:"wallet_type"`
	Color          string  `json:"color"`
	Icon           string  `json:"icon"`
	OpeningBalance float64 `json:"opening_balance"`
}

// Create adds a new wallet.
func (h *WalletHandler) Create(w http.ResponseWriter, r *http.Request, userID string) {
	var req walletRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Color == "" {
		req.Color = "#4F46E5"
	}
	if req.Icon == "" {
		req.Icon = "wallet"
	}
	if req.WalletType == "" {
		req.WalletType = "bank"
	}

	var id string
	err := h.DB.QueryRow(
		`INSERT INTO wallets (user_id, name, wallet_type, color, icon, opening_balance)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		userID, req.Name, req.WalletType, req.Color, req.Icon, req.OpeningBalance,
	).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create wallet")
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id})
}

// Update edits an existing wallet owned by the user.
func (h *WalletHandler) Update(w http.ResponseWriter, r *http.Request, userID string) {
	walletID := chi.URLParam(r, "id")
	var req walletRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	res, err := h.DB.Exec(
		`UPDATE wallets SET name=$1, wallet_type=$2, color=$3, icon=$4, opening_balance=$5
		 WHERE id=$6 AND user_id=$7`,
		req.Name, req.WalletType, req.Color, req.Icon, req.OpeningBalance, walletID, userID,
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to update wallet")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "wallet not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// Archive soft-deletes a wallet (keeps historical transactions intact).
func (h *WalletHandler) Archive(w http.ResponseWriter, r *http.Request, userID string) {
	walletID := chi.URLParam(r, "id")
	res, err := h.DB.Exec(`UPDATE wallets SET is_archived = TRUE WHERE id=$1 AND user_id=$2`, walletID, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to archive wallet")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "wallet not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "archived"})
}
