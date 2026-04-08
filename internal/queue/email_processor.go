package queue

import (
	"encoding/json"

	"github.com/silly/testProject/internal/email"
)

type MailProcessor interface {
	Process(jobPayload string) error
}

type mailProcessor struct {
	mailService email.Email
}

// NewMailProcessor creates a new mail processor
func NewMailProcessor(mailService email.Email) MailProcessor {
	return &mailProcessor{mailService: mailService}
}

// EmailJobPayload defines the structure of the email job payload
type EmailJobPayload struct {
	Recipient string
	Subject   string
	Body      string
}

// Process processes an email job
func (m *mailProcessor) Process(payload string) error {
	var emailPayload EmailJobPayload
	// Unmarshal the payload into the email payload struct
	if err := json.Unmarshal([]byte(payload), &emailPayload); err != nil {
		return err
	}

	// Use the mail service to send the email
	return m.mailService.SendEmail(emailPayload.Recipient, emailPayload.Subject, emailPayload.Body)
}
