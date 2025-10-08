package controllers

import (
	"net/http"
	"time"

	"gatekeeper/database"
	"gatekeeper/models"
	"gatekeeper/services"
	"gatekeeper/utils"

	"github.com/gin-gonic/gin"
)

type EntryRequestController struct {
	emailService *services.EmailService
}

func NewEntryRequestController() *EntryRequestController {
	return &EntryRequestController{
		emailService: services.NewEmailService(),
	}
}

type CreateEntryRequestRequest struct {
	GuestName  string            `json:"guest_name" binding:"required"`
	GuestEmail string            `json:"guest_email" binding:"required,email"`
	GuestPhone string            `json:"guest_phone"`
	Purpose    string            `json:"purpose"`
	EntryType  models.EntryType  `json:"entry_type" binding:"required,oneof=single date_range recurring"`
	ValidFrom  time.Time         `json:"valid_from" binding:"required"`
	ValidUntil time.Time         `json:"valid_until" binding:"required"`
}

type GuestEntryRequestRequest struct {
	LandlordEmail string    `json:"landlord_email" binding:"required,email"`
	GuestName     string    `json:"guest_name" binding:"required"`
	GuestEmail    string    `json:"guest_email" binding:"required,email"`
	GuestPhone    string    `json:"guest_phone"`
	Purpose       string    `json:"purpose"`
	RequestedDate time.Time `json:"requested_date" binding:"required"`
}

type ApproveEntryRequestRequest struct {
	ApprovalComment string `json:"approval_comment"`
}

type DenyEntryRequestRequest struct {
	ApprovalComment string `json:"approval_comment" binding:"required"`
}

func (ctrl *EntryRequestController) CreateEntryRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateEntryRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate dates
	if req.ValidFrom.After(req.ValidUntil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid from date must be before valid until date"})
		return
	}

	entryRequest := models.EntryRequest{
		LandlordID: userID.(uint),
		GuestName:  req.GuestName,
		GuestEmail: req.GuestEmail,
		GuestPhone: req.GuestPhone,
		Purpose:    req.Purpose,
		Status:     models.StatusApproved, // Auto-approved for landlord-created requests
		EntryType:  req.EntryType,
		ValidFrom:  req.ValidFrom,
		ValidUntil: req.ValidUntil,
	}

	if err := database.DB.Create(&entryRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create entry request"})
		return
	}

	// Generate QR code
	code, signature, imageData, err := utils.GenerateQRCode(entryRequest.ID, entryRequest.ValidFrom, entryRequest.ValidUntil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate QR code"})
		return
	}

	qrCode := models.QRCode{
		EntryRequestID: entryRequest.ID,
		Code:           code,
		Signature:      signature,
		ImageData:      imageData,
		IsActive:       true,
	}

	if err := database.DB.Create(&qrCode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save QR code"})
		return
	}

	// Load the entry request with QR code
	database.DB.Preload("QRCode").First(&entryRequest, entryRequest.ID)
	if entryRequest.QRCode != nil {
		entryRequest.QRCode.ImageBase64 = utils.ImageToBase64(entryRequest.QRCode.ImageData)
	}

	// Send QR code to guest
	qrCodeBase64 := utils.ImageToBase64(imageData)
	ctrl.emailService.SendApprovalNotification(req.GuestEmail, req.GuestName, qrCodeBase64)

	c.JSON(http.StatusCreated, entryRequest)
}

func (ctrl *EntryRequestController) SubmitGuestRequest(c *gin.Context) {
	var req GuestEntryRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find landlord
	var landlord models.User
	if err := database.DB.Where("email = ? AND role = ?", req.LandlordEmail, models.RoleLandlord).First(&landlord).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Landlord not found"})
		return
	}

	// Create entry request with pending status
	entryRequest := models.EntryRequest{
		LandlordID: landlord.ID,
		GuestName:  req.GuestName,
		GuestEmail: req.GuestEmail,
		GuestPhone: req.GuestPhone,
		Purpose:    req.Purpose,
		Status:     models.StatusPending,
		EntryType:  models.TypeSingleEntry,
		ValidFrom:  req.RequestedDate,
		ValidUntil: req.RequestedDate.Add(24 * time.Hour), // Default 24 hours validity
	}

	if err := database.DB.Create(&entryRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create entry request"})
		return
	}

	// Send notification to landlord
	ctrl.emailService.SendEntryRequestNotification(landlord.Email, req.GuestName, req.GuestEmail, req.Purpose)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Entry request submitted successfully",
		"request": entryRequest,
	})
}

func (ctrl *EntryRequestController) ApproveEntryRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")
	requestID := c.Param("id")

	var req ApproveEntryRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var entryRequest models.EntryRequest
	if err := database.DB.Where("id = ? AND landlord_id = ?", requestID, userID).First(&entryRequest).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Entry request not found"})
		return
	}

	if entryRequest.Status != models.StatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only pending requests can be approved"})
		return
	}

	entryRequest.Status = models.StatusApproved
	entryRequest.ApprovalComment = req.ApprovalComment

	if err := database.DB.Save(&entryRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve request"})
		return
	}

	// Generate QR code
	code, signature, imageData, err := utils.GenerateQRCode(entryRequest.ID, entryRequest.ValidFrom, entryRequest.ValidUntil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate QR code"})
		return
	}

	qrCode := models.QRCode{
		EntryRequestID: entryRequest.ID,
		Code:           code,
		Signature:      signature,
		ImageData:      imageData,
		IsActive:       true,
	}

	if err := database.DB.Create(&qrCode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save QR code"})
		return
	}

	// Send approval notification with QR code
	qrCodeBase64 := utils.ImageToBase64(imageData)
	ctrl.emailService.SendApprovalNotification(entryRequest.GuestEmail, entryRequest.GuestName, qrCodeBase64)

	database.DB.Preload("QRCode").First(&entryRequest, entryRequest.ID)
	if entryRequest.QRCode != nil {
		entryRequest.QRCode.ImageBase64 = utils.ImageToBase64(entryRequest.QRCode.ImageData)
	}

	c.JSON(http.StatusOK, entryRequest)
}

func (ctrl *EntryRequestController) DenyEntryRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")
	requestID := c.Param("id")

	var req DenyEntryRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var entryRequest models.EntryRequest
	if err := database.DB.Where("id = ? AND landlord_id = ?", requestID, userID).First(&entryRequest).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Entry request not found"})
		return
	}

	if entryRequest.Status != models.StatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only pending requests can be denied"})
		return
	}

	entryRequest.Status = models.StatusDenied
	entryRequest.ApprovalComment = req.ApprovalComment

	if err := database.DB.Save(&entryRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to deny request"})
		return
	}

	// Send denial notification
	ctrl.emailService.SendDenialNotification(entryRequest.GuestEmail, entryRequest.GuestName, req.ApprovalComment)

	c.JSON(http.StatusOK, entryRequest)
}

func (ctrl *EntryRequestController) GetEntryRequests(c *gin.Context) {
	userID, _ := c.Get("user_id")
	status := c.Query("status")

	query := database.DB.Where("landlord_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var entryRequests []models.EntryRequest
	if err := query.Preload("QRCode").Order("created_at DESC").Find(&entryRequests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entry requests"})
		return
	}

	// Convert image data to base64 for response
	for i := range entryRequests {
		if entryRequests[i].QRCode != nil {
			entryRequests[i].QRCode.ImageBase64 = utils.ImageToBase64(entryRequests[i].QRCode.ImageData)
		}
	}

	c.JSON(http.StatusOK, entryRequests)
}

func (ctrl *EntryRequestController) GetEntryRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")
	requestID := c.Param("id")

	var entryRequest models.EntryRequest
	if err := database.DB.Where("id = ? AND landlord_id = ?", requestID, userID).Preload("QRCode").First(&entryRequest).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Entry request not found"})
		return
	}

	if entryRequest.QRCode != nil {
		entryRequest.QRCode.ImageBase64 = utils.ImageToBase64(entryRequest.QRCode.ImageData)
	}

	c.JSON(http.StatusOK, entryRequest)
}

func (ctrl *EntryRequestController) RevokeQRCode(c *gin.Context) {
	userID, _ := c.Get("user_id")
	requestID := c.Param("id")

	var entryRequest models.EntryRequest
	if err := database.DB.Where("id = ? AND landlord_id = ?", requestID, userID).Preload("QRCode").First(&entryRequest).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Entry request not found"})
		return
	}

	if entryRequest.QRCode == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "QR code not found"})
		return
	}

	entryRequest.QRCode.IsActive = false
	if err := database.DB.Save(entryRequest.QRCode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke QR code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "QR code revoked successfully"})
}
