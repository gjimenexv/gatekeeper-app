package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gatekeeper/database"
	"gatekeeper/models"
	"gatekeeper/utils"

	"github.com/gin-gonic/gin"
)

type ValidationController struct{}

func NewValidationController() *ValidationController {
	return &ValidationController{}
}

type ValidateQRCodeRequest struct {
	QRData string `json:"qr_data" binding:"required"`
}

func (ctrl *ValidationController) ValidateQRCode(c *gin.Context) {
	securityUserID, _ := c.Get("user_id")

	var req ValidateQRCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse QR code data: GATEKEEPER:code:entryRequestID:validFrom:validUntil:signature
	parts := strings.Split(req.QRData, ":")
	if len(parts) != 6 || parts[0] != "GATEKEEPER" {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":  false,
			"result": models.ValidationFailed,
			"error":  "Invalid QR code format",
		})
		return
	}

	code := parts[1]
	entryRequestID, _ := strconv.ParseUint(parts[2], 10, 64)
	validFromUnix, _ := strconv.ParseInt(parts[3], 10, 64)
	validUntilUnix, _ := strconv.ParseInt(parts[4], 10, 64)
	signature := parts[5]

	validFrom := time.Unix(validFromUnix, 0)
	validUntil := time.Unix(validUntilUnix, 0)

	// Verify signature
	if !utils.ValidateSignature(code, uint(entryRequestID), validFrom, validUntil, signature) {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationFailed, "Invalid signature")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationFailed,
			"error":  "QR code signature verification failed",
		})
		return
	}

	// Get entry request
	var entryRequest models.EntryRequest
	if err := database.DB.Preload("Landlord").Preload("QRCode").First(&entryRequest, entryRequestID).Error; err != nil {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationFailed, "Entry request not found")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationFailed,
			"error":  "Entry request not found",
		})
		return
	}

	// Check if QR code exists and matches
	if entryRequest.QRCode == nil || entryRequest.QRCode.Code != code {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationFailed, "QR code mismatch")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationFailed,
			"error":  "QR code not found or mismatch",
		})
		return
	}

	// Check if QR code is active
	if !entryRequest.QRCode.IsActive {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationRevoked, "QR code revoked")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationRevoked,
			"error":  "QR code has been revoked",
		})
		return
	}

	// Check validity period
	now := time.Now()
	if now.Before(validFrom) || now.After(validUntil) {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationExpired, "QR code expired")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationExpired,
			"error":  "QR code has expired",
		})
		return
	}

	// Check if single-entry QR code has been used
	if entryRequest.EntryType == models.TypeSingleEntry && entryRequest.QRCode.UsedCount > 0 {
		ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationUsed, "Single-entry QR code already used")
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"result": models.ValidationUsed,
			"error":  "This single-entry QR code has already been used",
		})
		return
	}

	// Update usage count
	entryRequest.QRCode.UsedCount++
	now = time.Now()
	entryRequest.QRCode.LastUsedAt = &now
	database.DB.Save(entryRequest.QRCode)

	// Log successful entry
	ctrl.logEntry(uint(entryRequestID), securityUserID.(uint), models.ValidationSuccess, "Entry granted")

	c.JSON(http.StatusOK, gin.H{
		"valid":  true,
		"result": models.ValidationSuccess,
		"entry_details": gin.H{
			"guest_name":    entryRequest.GuestName,
			"guest_email":   entryRequest.GuestEmail,
			"guest_phone":   entryRequest.GuestPhone,
			"purpose":       entryRequest.Purpose,
			"landlord_name": entryRequest.Landlord.Name,
			"entry_type":    entryRequest.EntryType,
			"valid_until":   validUntil,
		},
	})
}

func (ctrl *ValidationController) logEntry(entryRequestID, securityUserID uint, result models.ValidationResult, notes string) {
	var entryRequest models.EntryRequest
	database.DB.Preload("Landlord").First(&entryRequest, entryRequestID)

	entryLog := models.EntryLog{
		EntryRequestID: entryRequestID,
		SecurityUserID: &securityUserID,
		ValidationTime: time.Now(),
		Result:         result,
		GuestName:      entryRequest.GuestName,
		LandlordName:   entryRequest.Landlord.Name,
		Notes:          notes,
	}

	database.DB.Create(&entryLog)
}

func (ctrl *ValidationController) GetEntryLogs(c *gin.Context) {
	userRole, _ := c.Get("user_role")
	userID, _ := c.Get("user_id")

	query := database.DB.Preload("EntryRequest").Preload("SecurityUser")

	// If landlord, only show their entries
	if userRole == models.RoleLandlord {
		query = query.Joins("JOIN entry_requests ON entry_logs.entry_request_id = entry_requests.id").
			Where("entry_requests.landlord_id = ?", userID)
	}

	var logs []models.EntryLog
	if err := query.Order("validation_time DESC").Limit(100).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entry logs"})
		return
	}

	c.JSON(http.StatusOK, logs)
}

func (ctrl *ValidationController) GetAnalytics(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// Get statistics
	var totalRequests int64
	var pendingRequests int64
	var approvedRequests int64
	var deniedRequests int64

	database.DB.Model(&models.EntryRequest{}).Where("landlord_id = ?", userID).Count(&totalRequests)
	database.DB.Model(&models.EntryRequest{}).Where("landlord_id = ? AND status = ?", userID, models.StatusPending).Count(&pendingRequests)
	database.DB.Model(&models.EntryRequest{}).Where("landlord_id = ? AND status = ?", userID, models.StatusApproved).Count(&approvedRequests)
	database.DB.Model(&models.EntryRequest{}).Where("landlord_id = ? AND status = ?", userID, models.StatusDenied).Count(&deniedRequests)

	// Get successful entries in the last 30 days
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	var recentEntries int64
	database.DB.Model(&models.EntryLog{}).
		Joins("JOIN entry_requests ON entry_logs.entry_request_id = entry_requests.id").
		Where("entry_requests.landlord_id = ? AND entry_logs.result = ? AND entry_logs.validation_time > ?",
			userID, models.ValidationSuccess, thirtyDaysAgo).
		Count(&recentEntries)

	c.JSON(http.StatusOK, gin.H{
		"total_requests":    totalRequests,
		"pending_requests":  pendingRequests,
		"approved_requests": approvedRequests,
		"denied_requests":   deniedRequests,
		"recent_entries":    recentEntries,
	})
}
