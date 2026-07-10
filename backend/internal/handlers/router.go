package handlers

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	appmw "thaitax-backend/internal/middleware"
	"thaitax-backend/internal/ocr"
)

// authed adapts a (w, r, userID) handler into a standard http.HandlerFunc,
// pulling the authenticated user's ID out of request context (set by the
// appmw.Auth middleware). Keeps every handler's business logic free of
// context-plumbing boilerplate.
func authed(fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appmw.UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		fn(w, r, userID)
	}
}

// RouterConfig bundles everything the router needs to wire up handlers.
type RouterConfig struct {
	DB             *sql.DB
	JWTSecret      string
	AllowedOrigins []string
	OCRProvider    ocr.Provider
	UploadDir      string
}

// NewRouter builds the full HTTP route tree for the API.
func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(appmw.Recover)
	r.Use(appmw.Logging)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	authH := &AuthHandler{DB: cfg.DB, JWTSecret: cfg.JWTSecret}
	walletH := &WalletHandler{DB: cfg.DB}
	txH := &TransactionHandler{DB: cfg.DB}
	refH := &ReferenceHandler{DB: cfg.DB}
	dedH := &DeductionHandler{DB: cfg.DB}
	taxH := &TaxHandler{DB: cfg.DB}
	dashH := &DashboardHandler{DB: cfg.DB}
	exportH := &ExportHandler{DB: cfg.DB}
	receiptH := &ReceiptHandler{DB: cfg.DB, OCR: cfg.OCRProvider, UploadDir: cfg.UploadDir}
	recurringH := &RecurringHandler{DB: cfg.DB}
	alertH := &AlertHandler{DB: cfg.DB}

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api", func(api chi.Router) {
		// Public
		api.Post("/auth/register", authH.Register)
		api.Post("/auth/login", authH.Login)

		// Reference data (read-only, doesn't require a user's own data but
		// still requires login to keep the API surface consistent/simple)
		api.Group(func(pub chi.Router) {
			pub.Get("/reference/income-categories", refH.IncomeCategories)
			pub.Get("/reference/expense-categories", refH.ExpenseCategories)
			pub.Get("/reference/deduction-types", refH.DeductionTypes)
			pub.Get("/reference/tax-brackets", refH.TaxBrackets)
		})

		// Authenticated routes
		api.Group(func(priv chi.Router) {
			priv.Use(appmw.Auth(cfg.JWTSecret))

			priv.Get("/auth/me", authed(authH.Me))

			priv.Get("/wallets", authed(walletH.List))
			priv.Post("/wallets", authed(walletH.Create))
			priv.Put("/wallets/{id}", authed(walletH.Update))
			priv.Delete("/wallets/{id}", authed(walletH.Archive))

			priv.Get("/transactions", authed(txH.List))
			priv.Post("/transactions", authed(txH.Create))
			priv.Put("/transactions/{id}", authed(txH.Update))
			priv.Delete("/transactions/{id}", authed(txH.Delete))

			priv.Get("/deductions", authed(dedH.List))
			priv.Post("/deductions", authed(dedH.Create))
			priv.Put("/deductions/{id}", authed(dedH.Update))
			priv.Delete("/deductions/{id}", authed(dedH.Delete))
			priv.Get("/deductions/limits-check", authed(dedH.LimitsCheck))

			priv.Get("/tax/calculate", authed(taxH.Calculate))
			priv.Post("/tax/whatif", authed(taxH.WhatIf))
			priv.Get("/tax/bracket-alert", authed(taxH.BracketAlert))

			priv.Get("/dashboard/summary", authed(dashH.Summary))

			priv.Get("/export/transactions.csv", authed(exportH.TransactionsCSV))
			priv.Get("/export/tax-filing", authed(exportH.TaxFilingSummary))

			priv.Post("/receipts/upload", authed(receiptH.Upload))
			priv.Get("/receipts/{id}", authed(receiptH.Get))

			priv.Get("/recurring", authed(recurringH.List))
			priv.Post("/recurring", authed(recurringH.Create))
			priv.Delete("/recurring/{id}", authed(recurringH.Deactivate))
			priv.Post("/recurring/run-due", authed(recurringH.RunDue))

			priv.Get("/alerts", authed(alertH.List))
			priv.Patch("/alerts/{id}/read", authed(alertH.MarkRead))
		})
	})

	return r
}
