package notifier

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/jlight/test-bot/event"
)

// Config holds Gmail SMTP credentials and recipient info.
type Config struct {
	GmailUser     string // sender Gmail address
	GmailPassword string // Gmail app password (not account password)
	RecipientEmail string
}

const smtpHost = "smtp.gmail.com"
const smtpPort = "587"

// SendNewEvents sends an email listing all new events.
// Does nothing if events is empty.
func SendNewEvents(cfg Config, events []event.Event) error {
	if len(events) == 0 {
		return nil
	}

	subject := fmt.Sprintf("New Event Alert: %d new event(s) on Roofers Coffee Shop", len(events))
	body := buildBody(events)
	msg := buildMessage(cfg.GmailUser, cfg.RecipientEmail, subject, body)

	auth := smtp.PlainAuth("", cfg.GmailUser, cfg.GmailPassword, smtpHost)
	addr := smtpHost + ":" + smtpPort

	if err := smtp.SendMail(addr, auth, cfg.GmailUser, []string{cfg.RecipientEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("sending email: %w", err)
	}
	return nil
}

func buildBody(events []event.Event) string {
	var sb strings.Builder
	sb.WriteString("The following new events were detected on https://www.rooferscoffeeshop.com/events:\n\n")
	for i, e := range events {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, e.Title))
		if e.Date != "" {
			sb.WriteString(fmt.Sprintf("   Date: %s\n", e.Date))
		}
		if e.Description != "" {
			sb.WriteString(fmt.Sprintf("   Description: %s\n", e.Description))
		}
		if e.URL != "" {
			sb.WriteString(fmt.Sprintf("   Link: %s\n", e.URL))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func buildMessage(from, to, subject, body string) string {
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body,
	)
}
