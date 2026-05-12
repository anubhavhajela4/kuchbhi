package auth

import (
	"fmt"
	"net/smtp"
)

// EmailSender handles sending emails via SMTP.
type EmailSender struct {
	from     string
	password string
	smtpHost string
	smtpPort string
}

// NewEmailSender creates a new EmailSender using Gmail SMTP.
func NewEmailSender(from, password string) *EmailSender {
	return &EmailSender{
		from:     from,
		password: password,
		smtpHost: "smtp.gmail.com",
		smtpPort: "587",
	}
}

// SendOTP sends a 6-digit OTP to the given email address.
func (e *EmailSender) SendOTP(to, otp string) error {
	subject := "Your CP Journey Verification Code"
	body := fmt.Sprintf(`Hello!

Your verification code is: %s

This code will expire in 15 minutes.
If you did not request this, please ignore this email.

— CP Journey Team`, otp)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"UTF-8\"\r\n\r\n%s",
		e.from, to, subject, body)

	auth := smtp.PlainAuth("", e.from, e.password, e.smtpHost)

	addr := e.smtpHost + ":" + e.smtpPort
	return smtp.SendMail(addr, auth, e.from, []string{to}, []byte(msg))
}
