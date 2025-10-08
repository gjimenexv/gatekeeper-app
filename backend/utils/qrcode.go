package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"gatekeeper/config"

	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
)

type QRCodeData struct {
	Code           string    `json:"code"`
	EntryRequestID uint      `json:"entry_request_id"`
	ValidFrom      time.Time `json:"valid_from"`
	ValidUntil     time.Time `json:"valid_until"`
	Signature      string    `json:"signature"`
}

// GenerateQRCode creates a QR code image and returns the unique code and signature
func GenerateQRCode(entryRequestID uint, validFrom, validUntil time.Time) (code string, signature string, imageData []byte, err error) {
	// Generate unique code
	code = uuid.New().String()

	// Create signature
	signature = CreateSignature(code, entryRequestID, validFrom, validUntil)

	// Create QR code data string
	qrData := fmt.Sprintf("GATEKEEPER:%s:%d:%d:%d:%s",
		code,
		entryRequestID,
		validFrom.Unix(),
		validUntil.Unix(),
		signature,
	)

	// Generate QR code image
	imageData, err = qrcode.Encode(qrData, qrcode.Medium, 256)
	if err != nil {
		return "", "", nil, err
	}

	return code, signature, imageData, nil
}

// CreateSignature generates HMAC signature for QR code
func CreateSignature(code string, entryRequestID uint, validFrom, validUntil time.Time) string {
	cfg := config.LoadConfig()

	data := fmt.Sprintf("%s:%d:%d:%d",
		code,
		entryRequestID,
		validFrom.Unix(),
		validUntil.Unix(),
	)

	h := hmac.New(sha256.New, []byte(cfg.QRSigningKey))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// ValidateSignature verifies the QR code signature
func ValidateSignature(code string, entryRequestID uint, validFrom, validUntil time.Time, signature string) bool {
	expectedSignature := CreateSignature(code, entryRequestID, validFrom, validUntil)
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// ImageToBase64 converts image bytes to base64 string
func ImageToBase64(imageData []byte) string {
	return base64.StdEncoding.EncodeToString(imageData)
}
