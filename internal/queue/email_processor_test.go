package queue

import (
	"errors"
	"testing"
)

// Mock email service for testing
type mockEmailService struct {
	sendEmailFunc func(recipient, subject, body string) error
}

func (m *mockEmailService) SendEmail(recipient, subject, body string) error {
	if m.sendEmailFunc != nil {
		return m.sendEmailFunc(recipient, subject, body)
	}
	return nil
}

func TestMailProcessor_Process_ValidPayload(t *testing.T) {
	var capturedRecipient, capturedSubject, capturedBody string

	mockMail := &mockEmailService{
		sendEmailFunc: func(recipient, subject, body string) error {
			capturedRecipient = recipient
			capturedSubject = subject
			capturedBody = body
			return nil
		},
	}

	processor := &mailProcessor{mailService: mockMail}

	payload := `{"Recipient":"user@example.com","Subject":"Test Subject","Body":"Test Body"}`

	err := processor.Process(payload)
	if err != nil {
		t.Fatalf("Process() error = %v; want nil", err)
	}

	if capturedRecipient != "user@example.com" {
		t.Errorf("Recipient = %q; want %q", capturedRecipient, "user@example.com")
	}
	if capturedSubject != "Test Subject" {
		t.Errorf("Subject = %q; want %q", capturedSubject, "Test Subject")
	}
	if capturedBody != "Test Body" {
		t.Errorf("Body = %q; want %q", capturedBody, "Test Body")
	}
}

func TestMailProcessor_Process_InvalidJSON(t *testing.T) {
	mockMail := &mockEmailService{}
	processor := &mailProcessor{mailService: mockMail}

	payload := `{"Recipient":"user@example.com","Subject":"Test"` // malformed JSON

	err := processor.Process(payload)
	if err == nil {
		t.Fatal("Process() error = nil; want JSON unmarshal error")
	}
}

func TestMailProcessor_Process_SendEmailError(t *testing.T) {
	expectedErr := errors.New("SMTP connection failed")

	mockMail := &mockEmailService{
		sendEmailFunc: func(recipient, subject, body string) error {
			return expectedErr
		},
	}

	processor := &mailProcessor{mailService: mockMail}

	payload := `{"Recipient":"user@example.com","Subject":"Test","Body":"Body"}`

	err := processor.Process(payload)
	if err == nil {
		t.Fatal("Process() error = nil; want SendEmail error")
	}
	if err != expectedErr {
		t.Errorf("Process() error = %v; want %v", err, expectedErr)
	}
}

func TestMailProcessor_Process_EmptyFields(t *testing.T) {
	var capturedRecipient, capturedSubject, capturedBody string

	mockMail := &mockEmailService{
		sendEmailFunc: func(recipient, subject, body string) error {
			capturedRecipient = recipient
			capturedSubject = subject
			capturedBody = body
			return nil
		},
	}

	processor := &mailProcessor{mailService: mockMail}

	payload := `{"Recipient":"","Subject":"","Body":""}`

	err := processor.Process(payload)
	if err != nil {
		t.Fatalf("Process() error = %v; want nil", err)
	}

	if capturedRecipient != "" {
		t.Errorf("Recipient = %q; want empty string", capturedRecipient)
	}
	if capturedSubject != "" {
		t.Errorf("Subject = %q; want empty string", capturedSubject)
	}
	if capturedBody != "" {
		t.Errorf("Body = %q; want empty string", capturedBody)
	}
}

func TestMailProcessor_Process_HTMLBody(t *testing.T) {
	var capturedBody string

	mockMail := &mockEmailService{
		sendEmailFunc: func(recipient, subject, body string) error {
			capturedBody = body
			return nil
		},
	}

	processor := &mailProcessor{mailService: mockMail}

	htmlBody := "<html><body><h1>Hello</h1></body></html>"
	payload := `{"Recipient":"user@example.com","Subject":"HTML Test","Body":"` + htmlBody + `"}`

	err := processor.Process(payload)
	if err != nil {
		t.Fatalf("Process() error = %v; want nil", err)
	}

	if capturedBody != htmlBody {
		t.Errorf("Body = %q; want %q", capturedBody, htmlBody)
	}
}
