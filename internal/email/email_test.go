package email

import (
	"strings"
	"testing"
)

func TestNewSMTPEmail_UsesEnvironmentVariables(t *testing.T) {
	t.Setenv("SMTP_USERNAME", "sender@example.com")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "587")

	got := NewSMTPEmail()

	// Assert that the returned value is of type *email and has the expected fields set
	smtpEmail, ok := got.(*email)
	if !ok {
		t.Fatalf("NewSMTPEmail() returned %T, want *email", got)
	}

	if smtpEmail.FromAddress != "sender@example.com" {
		t.Fatalf("FromAddress = %q; want %q", smtpEmail.FromAddress, "sender@example.com")
	}

	if smtpEmail.SmtpAddress != "smtp.example.com:587" {
		t.Fatalf("SmtpAddress = %q; want %q", smtpEmail.SmtpAddress, "smtp.example.com:587")
	}

	if smtpEmail.Auth == nil {
		t.Fatal("Auth is nil; expected smtp.PlainAuth to be initialized")
	}
}

func TestSendEmail_ReturnsWrappedError_OnInvalidSMTPAddress(t *testing.T) {
	e := &email{
		SmtpAddress: "invalid-address", // deterministic failure (missing port)
		FromAddress: "sender@example.com",
	}

	err := e.SendEmail("recipient@example.com", "Subject", "<b>Hello</b>")
	if err == nil {
		t.Fatal("SendEmail() error = nil; want non-nil")
	}

	if !strings.Contains(err.Error(), "smtp.SendMail() failed with:") {
		t.Fatalf("error = %q; want wrapped smtp.SendMail error", err.Error())
	}
}
