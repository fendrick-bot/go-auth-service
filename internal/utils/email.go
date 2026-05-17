package utils

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"

	"github.com/fendrick-bot/go-auth-service/internal/config"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var emailFuncMap = map[string]func(string, string, string) error{
	"reset":   SendResetEmail,
	"verify":  SendVerificationEmail,
	"welcome": nil, // Placeholder for welcome email function
}

func SendEmail(ctx context.Context, emailType, to, revieverName, token string) error {
	if emailType == "" {
		log.Println("⚠️ Email type is empty, skipping email sending")
		return nil
	}

	if sendFunc, exists := emailFuncMap[emailType]; exists {
		err := sendFunc(revieverName, to, token)
		if err != nil {
			log.Printf("⚠️ Failed to send %s email to %s: %v", emailType, to, err)
			return err
		}
		// log.Printf("✅ Successfully sent %s email to %s", emailType, to)
	} else {
		log.Printf("⚠️ No function defined for email type: %s", emailType)
		return errors.New("⚠️ No function defined for email type")
	}
	return nil
}

func SendResetEmail(receiverName, reciverEmail, token string) error {

	// Parse template
	tmpl, err := template.ParseFiles("internal/templates/email_templates/reset_password.tmpl")
	if err != nil {
		log.Printf("⚠️ Error parsing template: %v", err)
		return err
	}

	resetLink := fmt.Sprintf("https://goauthservice.com/reset-password?token=%s", token)

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]string{
		"reset_link": resetLink,
		"logo_url":   "https://i.ibb.co/XrDNJbRS/Screenshot-2025-06-06-121736.png",
	}); err != nil {
		log.Printf("⚠️ Error executing template: %v", err)
		return err
	}

	htmlContent := buf.String()

	// sending reset email
	from := mail.NewEmail(config.EmailAuthConfig.SenderName, config.EmailAuthConfig.SenderEmail)
	subject := "Reset Password for Go Auth Service"
	to := mail.NewEmail(receiverName, reciverEmail)
	plainTextContent := "Reset your Go Auth Service Password by using the below link. "
	message := mail.NewSingleEmail(from, subject, to, plainTextContent, htmlContent)

	cliet := sendgrid.NewSendClient(config.EmailAuthConfig.SendGridAPIKey)
	_, err = cliet.Send(message)

	if err != nil {
		log.Fatal("⚠️ Failed to send reset email")
		return err
	}
	return nil
}

func SendVerificationEmail(receiverName, reciverEmail, token string) error {
	tmpl, err := template.ParseFiles("internal/templates/email_templates/verify_email.tmpl")
	if err != nil {
		log.Printf("⚠️ Error parsing verification template: %v", err)
		return err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]string{
		"verification_link": token,
		"logo_url":          "https://i.ibb.co/XrDNJbRS/Screenshot-2025-06-06-121736.png",
	}); err != nil {
		log.Printf("⚠️ Error executing verification template: %v", err)
		return err
	}
	htmlContent := buf.String()
	from := mail.NewEmail(config.EmailAuthConfig.SenderName, config.EmailAuthConfig.SenderEmail)
	subject := "Verify Email for Go Auth Service"
	to := mail.NewEmail(receiverName, reciverEmail)
	plainTextContent := "Verify your Go Auth Service Email by using the below link. "
	message := mail.NewSingleEmail(from, subject, to, plainTextContent, htmlContent)

	cliet := sendgrid.NewSendClient(config.EmailAuthConfig.SendGridAPIKey)
	_, err = cliet.Send(message)

	if err != nil {
		log.Fatal("⚠️ Failed to send verification email")
		return err
	}
	return nil

}
