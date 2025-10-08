package services

import (
	"fmt"

	"gatekeeper/config"

	"gopkg.in/gomail.v2"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService() *EmailService {
	return &EmailService{
		config: config.LoadConfig(),
	}
}

func (s *EmailService) SendEmail(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.config.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(s.config.SMTPHost, s.config.SMTPPort, s.config.SMTPUser, s.config.SMTPPassword)

	if err := d.DialAndSend(m); err != nil {
		return err
	}

	return nil
}

func (s *EmailService) SendEntryRequestNotification(landlordEmail, guestName, guestEmail, purpose string) error {
	subject := "New Entry Request"
	body := fmt.Sprintf(`
		<h2>New Entry Request</h2>
		<p>You have received a new entry request:</p>
		<ul>
			<li><strong>Guest Name:</strong> %s</li>
			<li><strong>Guest Email:</strong> %s</li>
			<li><strong>Purpose:</strong> %s</li>
		</ul>
		<p>Please log in to your account to review and approve/deny this request.</p>
		<p><a href="%s">View Request</a></p>
	`, guestName, guestEmail, purpose, s.config.FrontendURL)

	return s.SendEmail(landlordEmail, subject, body)
}

func (s *EmailService) SendApprovalNotification(guestEmail, guestName, qrCodeBase64 string) error {
	subject := "Entry Request Approved"
	body := fmt.Sprintf(`
		<h2>Your Entry Request Has Been Approved</h2>
		<p>Dear %s,</p>
		<p>Your entry request has been approved. Please use the QR code below for entry:</p>
		<img src="data:image/png;base64,%s" alt="QR Code" style="width: 256px; height: 256px;" />
		<p>Please present this QR code at the gate for entry.</p>
	`, guestName, qrCodeBase64)

	return s.SendEmail(guestEmail, subject, body)
}

func (s *EmailService) SendDenialNotification(guestEmail, guestName, reason string) error {
	subject := "Entry Request Denied"
	body := fmt.Sprintf(`
		<h2>Entry Request Update</h2>
		<p>Dear %s,</p>
		<p>Unfortunately, your entry request has been denied.</p>
		<p><strong>Reason:</strong> %s</p>
	`, guestName, reason)

	return s.SendEmail(guestEmail, subject, body)
}

func (s *EmailService) SendVerificationEmail(email, token string) error {
	subject := "Verify Your Email"
	verificationURL := fmt.Sprintf("%s/verify-email?token=%s", s.config.FrontendURL, token)
	body := fmt.Sprintf(`
		<h2>Email Verification</h2>
		<p>Please click the link below to verify your email address:</p>
		<p><a href="%s">Verify Email</a></p>
		<p>If you did not create this account, please ignore this email.</p>
	`, verificationURL)

	return s.SendEmail(email, subject, body)
}

func (s *EmailService) SendPasswordResetEmail(email, token string) error {
	subject := "Password Reset Request"
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.config.FrontendURL, token)
	body := fmt.Sprintf(`
		<h2>Password Reset</h2>
		<p>You requested a password reset. Click the link below to reset your password:</p>
		<p><a href="%s">Reset Password</a></p>
		<p>This link will expire in 1 hour.</p>
		<p>If you did not request this, please ignore this email.</p>
	`, resetURL)

	return s.SendEmail(email, subject, body)
}
