package models

import "time"

type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	FullName      string    `json:"full_name"`
	TaxID         string    `json:"tax_id,omitempty"`
	MaritalStatus string    `json:"marital_status"`
	HasDisability bool      `json:"has_disability"`
	DarkMode      bool      `json:"dark_mode"`
	CreatedAt     time.Time `json:"created_at"`
}

type Wallet struct {
	ID             string  `json:"id"`
	UserID         string  `json:"user_id"`
	Name           string  `json:"name"`
	WalletType     string  `json:"wallet_type"`
	Color          string  `json:"color"`
	Icon           string  `json:"icon"`
	OpeningBalance float64 `json:"opening_balance"`
	CurrentBalance float64 `json:"current_balance"` // computed, not stored
	IsArchived     bool    `json:"is_archived"`
}

type IncomeCategory struct {
	ID                int      `json:"id"`
	Code              string   `json:"code"`
	NameTH            string   `json:"name_th"`
	NameEN            string   `json:"name_en"`
	Description       string   `json:"description"`
	DeductionType     string   `json:"deduction_type"` // flat | actual | choice_40_or_actual | none
	DeductionFlatRate *float64 `json:"deduction_flat_rate,omitempty"`
	DeductionFlatCap  *float64 `json:"deduction_flat_cap,omitempty"`
}

type ExpenseCategory struct {
	ID     int    `json:"id"`
	NameTH string `json:"name_th"`
	NameEN string `json:"name_en"`
	Icon   string `json:"icon"`
}

type Transaction struct {
	ID                string    `json:"id"`
	UserID            string    `json:"user_id"`
	WalletID          string    `json:"wallet_id"`
	TransactionType   string    `json:"transaction_type"` // income | expense | transfer
	Amount            float64   `json:"amount"`
	TxDate            string    `json:"tx_date"` // YYYY-MM-DD
	Note              string    `json:"note,omitempty"`
	IncomeCategoryID  *int      `json:"income_category_id,omitempty"`
	ExpenseCategoryID *int      `json:"expense_category_id,omitempty"`
	TaxYear           int       `json:"tax_year"`
	IsRecurring       bool      `json:"is_recurring"`
	RecurringRuleID   *string   `json:"recurring_rule_id,omitempty"`
	ReceiptID         *string   `json:"receipt_id,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type RecurringRule struct {
	ID                string  `json:"id"`
	UserID            string  `json:"user_id"`
	WalletID          string  `json:"wallet_id"`
	TransactionType   string  `json:"transaction_type"`
	Amount            float64 `json:"amount"`
	IncomeCategoryID  *int    `json:"income_category_id,omitempty"`
	ExpenseCategoryID *int    `json:"expense_category_id,omitempty"`
	Note              string  `json:"note,omitempty"`
	Frequency         string  `json:"frequency"`
	DayOfMonth        *int    `json:"day_of_month,omitempty"`
	StartDate         string  `json:"start_date"`
	EndDate           *string `json:"end_date,omitempty"`
	NextRunDate       string  `json:"next_run_date"`
	IsActive          bool    `json:"is_active"`
}

type DeductionType struct {
	ID               int      `json:"id"`
	Code             string   `json:"code"`
	NameTH           string   `json:"name_th"`
	NameEN           string   `json:"name_en"`
	Category         string   `json:"category"`
	MaxAmount        *float64 `json:"max_amount,omitempty"`
	MaxPercentIncome *float64 `json:"max_percent_income,omitempty"`
	CombinedGroup    *string  `json:"combined_group,omitempty"`
}

type DeductionEntry struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	DeductionTypeID int       `json:"deduction_type_id"`
	TaxYear         int       `json:"tax_year"`
	Amount          float64   `json:"amount"`
	Quantity        int       `json:"quantity"`
	Note            string    `json:"note,omitempty"`
	ReceiptID       *string   `json:"receipt_id,omitempty"`
	IsSimulated     bool      `json:"is_simulated"`
	CreatedAt       time.Time `json:"created_at"`
}

type TaxBracket struct {
	ID        int      `json:"id"`
	TaxYear   int      `json:"tax_year"`
	MinIncome float64  `json:"min_income"`
	MaxIncome *float64 `json:"max_income,omitempty"`
	Rate      float64  `json:"rate"`
}

type Receipt struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	TransactionID   *string   `json:"transaction_id,omitempty"`
	FilePath        string    `json:"file_path"`
	FileName        string    `json:"file_name"`
	MimeType        string    `json:"mime_type"`
	OCRStatus       string    `json:"ocr_status"`
	OCRRawText      string    `json:"ocr_raw_text,omitempty"`
	OCRAmount       *float64  `json:"ocr_amount,omitempty"`
	OCRDate         *string   `json:"ocr_date,omitempty"`
	OCRMerchantName string    `json:"ocr_merchant_name,omitempty"`
	OCRConfidence   *float64  `json:"ocr_confidence,omitempty"`
	UploadedAt      time.Time `json:"uploaded_at"`
}

type Alert struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	AlertType string    `json:"alert_type"`
	Severity  string    `json:"severity"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
