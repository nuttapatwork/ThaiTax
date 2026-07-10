package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"thaitax-backend/internal/auth"
	"thaitax-backend/internal/httpx"
)

type AuthHandler struct {
	DB        *sql.DB
	JWTSecret string
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  userSummary `json:"user"`
}

type userSummary struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

// Register creates a new user account.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Password) < 8 {
		httpx.Error(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	if req.Email == "" || req.FullName == "" {
		httpx.Error(w, http.StatusBadRequest, "email and full_name are required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	var userID string
	err = h.DB.QueryRow(
		`INSERT INTO users (email, password_hash, full_name) VALUES ($1, $2, $3) RETURNING id`,
		req.Email, hash, req.FullName,
	).Scan(&userID)
	if err != nil {
		httpx.Error(w, http.StatusConflict, "email already registered or invalid data")
		return
	}

	// Seed a default cash wallet so the user has somewhere to record transactions immediately.
	_, _ = h.DB.Exec(
		`INSERT INTO wallets (user_id, name, wallet_type, color, icon) VALUES ($1, 'เงินสด', 'cash', '#10B981', 'wallet')`,
		userID,
	)

	token, err := auth.IssueToken(h.JWTSecret, userID, req.Email, 7*24*time.Hour)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httpx.JSON(w, http.StatusCreated, authResponse{
		Token: token,
		User:  userSummary{ID: userID, Email: req.Email, FullName: req.FullName},
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login authenticates a user and returns a JWT.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var userID, passwordHash, fullName string
	err := h.DB.QueryRow(
		`SELECT id, password_hash, full_name FROM users WHERE email = $1`, req.Email,
	).Scan(&userID, &passwordHash, &fullName)
	if err == sql.ErrNoRows {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	} else if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "database error")
		return
	}

	valid, err := auth.VerifyPassword(req.Password, passwordHash)
	if err != nil || !valid {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := auth.IssueToken(h.JWTSecret, userID, req.Email, 7*24*time.Hour)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httpx.JSON(w, http.StatusOK, authResponse{
		Token: token,
		User:  userSummary{ID: userID, Email: req.Email, FullName: fullName},
	})
}

// Me returns the authenticated user's profile.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request, userID string) {
	var u struct {
		ID            string         `json:"id"`
		Email         string         `json:"email"`
		FullName      string         `json:"full_name"`
		TaxID         sql.NullString `json:"-"`
		MaritalStatus string         `json:"marital_status"`
		HasDisability bool           `json:"has_disability"`
		DarkMode      bool           `json:"dark_mode"`
	}
	err := h.DB.QueryRow(
		`SELECT id, email, full_name, tax_id, marital_status, has_disability, dark_mode FROM users WHERE id = $1`,
		userID,
	).Scan(&u.ID, &u.Email, &u.FullName, &u.TaxID, &u.MaritalStatus, &u.HasDisability, &u.DarkMode)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "user not found")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}
