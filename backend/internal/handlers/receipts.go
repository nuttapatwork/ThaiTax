package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"thaitax-backend/internal/httpx"
	"thaitax-backend/internal/ocr"
)

type ReceiptHandler struct {
	DB        *sql.DB
	OCR       ocr.Provider
	UploadDir string
}

const maxUploadSize = 10 << 20 // 10 MB

// Upload accepts a multipart/form-data image (field name "file"), stores it
// on disk, runs OCR extraction synchronously, and persists both the file
// reference and extracted fields (Receipt Storage + OCR Auto-fill features).
func (h *ReceiptHandler) Upload(w http.ResponseWriter, r *http.Request, userID string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		httpx.Error(w, http.StatusBadRequest, "file too large or invalid multipart form (max 10MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	if err := os.MkdirAll(h.UploadDir, 0755); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to prepare upload directory")
		return
	}

	receiptID := uuid.NewString()
	ext := filepath.Ext(header.Filename)
	storedName := receiptID + ext
	fullPath := filepath.Join(h.UploadDir, storedName)

	dst, err := os.Create(fullPath)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to save file")
		return
	}
	defer dst.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to read uploaded file")
		return
	}
	if _, err := dst.Write(data); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to write file")
		return
	}

	ocrResult, ocrErr := h.OCR.Extract(data)
	ocrStatus := "done"
	if ocrErr != nil {
		ocrStatus = "failed"
		ocrResult = &ocr.Result{}
	}

	var ocrDate *string
	if ocrResult.Date != "" {
		if _, err := time.Parse("2006-01-02", ocrResult.Date); err == nil {
			ocrDate = &ocrResult.Date
		}
	}

	_, err = h.DB.Exec(`
		INSERT INTO receipts (id, user_id, file_path, file_name, mime_type, ocr_status,
			ocr_raw_text, ocr_amount, ocr_date, ocr_merchant_name, ocr_confidence)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		receiptID, userID, fullPath, header.Filename, header.Header.Get("Content-Type"), ocrStatus,
		ocrResult.RawText, nullableFloat(ocrResult.Amount), ocrDate, ocrResult.MerchantName, nullableFloat(ocrResult.Confidence),
	)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, fmt.Sprintf("failed to save receipt record: %v", err))
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]interface{}{
		"id":             receiptID,
		"ocr_status":     ocrStatus,
		"ocr_amount":     ocrResult.Amount,
		"ocr_date":       ocrResult.Date,
		"ocr_merchant":   ocrResult.MerchantName,
		"ocr_confidence": ocrResult.Confidence,
	})
}

func nullableFloat(f float64) interface{} {
	if f == 0 {
		return nil
	}
	return f
}

// Get returns receipt metadata (not the raw file — served separately/statically).
func (h *ReceiptHandler) Get(w http.ResponseWriter, r *http.Request, userID string) {
	id := chi.URLParam(r, "id")
	var (
		fileName, mimeType, ocrStatus, ocrText, merchant string
		ocrAmount, ocrConfidence                         sql.NullFloat64
		ocrDate                                          sql.NullString
	)
	err := h.DB.QueryRow(`
		SELECT file_name, mime_type, ocr_status, COALESCE(ocr_raw_text,''), COALESCE(ocr_merchant_name,''),
		       ocr_amount, to_char(ocr_date, 'YYYY-MM-DD'), ocr_confidence
		FROM receipts WHERE id=$1 AND user_id=$2`, id, userID,
	).Scan(&fileName, &mimeType, &ocrStatus, &ocrText, &merchant, &ocrAmount, &ocrDate, &ocrConfidence)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "receipt not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]interface{}{
		"file_name":      fileName,
		"mime_type":      mimeType,
		"ocr_status":     ocrStatus,
		"ocr_raw_text":   ocrText,
		"ocr_merchant":   merchant,
		"ocr_amount":     ocrAmount.Float64,
		"ocr_date":       ocrDate.String,
		"ocr_confidence": ocrConfidence.Float64,
	})
}
