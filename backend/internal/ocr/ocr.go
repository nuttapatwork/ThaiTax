// Package ocr extracts date/amount/merchant fields from receipt images.
// It supports Google Cloud Vision (production) and a Mock provider
// (local development / demos without an API key).
package ocr

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Result is the structured data extracted from a receipt image.
type Result struct {
	RawText      string
	Amount       float64
	Date         string // YYYY-MM-DD, best-effort
	MerchantName string
	Confidence   float64
}

// Provider extracts structured receipt data from raw image bytes.
type Provider interface {
	Extract(imageBytes []byte) (*Result, error)
}

// NewProvider builds an OCR provider from configuration. Falls back to Mock
// if "google_vision" is requested but no API key is configured, so local
// development never hard-fails.
func NewProvider(providerName, googleVisionAPIKey string) Provider {
	switch providerName {
	case "google_vision":
		if googleVisionAPIKey == "" {
			return &MockProvider{}
		}
		return &GoogleVisionProvider{APIKey: googleVisionAPIKey}
	default:
		return &MockProvider{}
	}
}

// ---------------------------------------------------------------------------
// Google Cloud Vision implementation
// ---------------------------------------------------------------------------

type GoogleVisionProvider struct {
	APIKey string
}

type visionRequest struct {
	Requests []visionImageRequest `json:"requests"`
}
type visionImageRequest struct {
	Image    visionImage     `json:"image"`
	Features []visionFeature `json:"features"`
}
type visionImage struct {
	Content string `json:"content"` // base64
}
type visionFeature struct {
	Type string `json:"type"`
}
type visionResponse struct {
	Responses []struct {
		FullTextAnnotation struct {
			Text string `json:"text"`
		} `json:"fullTextAnnotation"`
	} `json:"responses"`
}

// Extract calls the Google Cloud Vision "TEXT_DETECTION" REST API and then
// applies regex-based parsing (amount/date/merchant heuristics) to the
// returned OCR text, since Vision itself does not understand receipt
// semantics.
func (g *GoogleVisionProvider) Extract(imageBytes []byte) (*Result, error) {
	reqBody := visionRequest{
		Requests: []visionImageRequest{{
			Image:    visionImage{Content: base64.StdEncoding.EncodeToString(imageBytes)},
			Features: []visionFeature{{Type: "DOCUMENT_TEXT_DETECTION"}},
		}},
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling vision request: %w", err)
	}

	url := fmt.Sprintf("https://vision.googleapis.com/v1/images:annotate?key=%s", g.APIKey)
	resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("calling Vision API: %w", err)
	}
	defer resp.Body.Close()

	var visionResp visionResponse
	if err := json.NewDecoder(resp.Body).Decode(&visionResp); err != nil {
		return nil, fmt.Errorf("decoding Vision response: %w", err)
	}
	if len(visionResp.Responses) == 0 {
		return &Result{Confidence: 0}, nil
	}

	text := visionResp.Responses[0].FullTextAnnotation.Text
	return parseReceiptText(text), nil
}

// ---------------------------------------------------------------------------
// Mock implementation (no external network calls; for local dev / demos)
// ---------------------------------------------------------------------------

type MockProvider struct{}

func (m *MockProvider) Extract(imageBytes []byte) (*Result, error) {
	// A real slip-scanning demo without network access can't truly OCR an
	// image, so this mock returns a clearly-labeled placeholder result and
	// lets the user fill in/correct the fields manually. Swap OCR_PROVIDER
	// to "google_vision" with a real API key in production.
	return &Result{
		RawText:      "[MOCK OCR] ไม่ได้เชื่อมต่อผู้ให้บริการ OCR จริง กรุณากรอกข้อมูลด้วยตนเองหรือตั้งค่า GOOGLE_VISION_API_KEY",
		Amount:       0,
		Date:         "",
		MerchantName: "",
		Confidence:   0,
	}, nil
}

// ---------------------------------------------------------------------------
// Shared receipt-text parsing heuristics
// ---------------------------------------------------------------------------

var amountRegex = regexp.MustCompile(`(?i)(total|รวม|ยอดรวม|จำนวนเงิน)[^0-9]{0,15}([0-9][0-9,]*\.?[0-9]{0,2})`)
var dateRegex = regexp.MustCompile(`(\d{1,2})[/-](\d{1,2})[/-](\d{2,4})`)

func parseReceiptText(text string) *Result {
	res := &Result{RawText: text, Confidence: 0.6}

	if m := amountRegex.FindStringSubmatch(text); len(m) == 3 {
		clean := strings.ReplaceAll(m[2], ",", "")
		if amt, err := strconv.ParseFloat(clean, 64); err == nil {
			res.Amount = amt
			res.Confidence = 0.85
		}
	}

	if m := dateRegex.FindStringSubmatch(text); len(m) == 4 {
		day, month, year := m[1], m[2], m[3]
		if len(year) == 2 {
			year = "20" + year
		}
		if len(day) == 1 {
			day = "0" + day
		}
		if len(month) == 1 {
			month = "0" + month
		}
		res.Date = fmt.Sprintf("%s-%s-%s", year, month, day)
	}

	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > 0 {
		res.MerchantName = strings.TrimSpace(lines[0])
	}

	return res
}
