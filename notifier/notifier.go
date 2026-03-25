package notifier

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/jlight/test-bot/event"
)

// Config holds Gmail SMTP credentials and recipient info.
type Config struct {
	GmailUser      string // sender Gmail address
	GmailPassword  string // Gmail app password (not account password)
	RecipientEmail string
}

const smtpHost = "smtp.gmail.com"
const smtpPort = "587"

// SendNewEvents sends an email listing all new events grouped by page.
// Does nothing if events is empty.
func SendNewEvents(cfg Config, events []event.Event) error {
	if len(events) == 0 {
		return nil
	}

	subject := fmt.Sprintf("New Event Alert: %d new Facebook event(s) detected", len(events))
	body := buildBody(events)
	msg := buildMessage(cfg.GmailUser, cfg.RecipientEmail, subject, body)

	auth := smtp.PlainAuth("", cfg.GmailUser, cfg.GmailPassword, smtpHost)
	addr := smtpHost + ":" + smtpPort

	if err := smtp.SendMail(addr, auth, cfg.GmailUser, []string{cfg.RecipientEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("sending email: %w", err)
	}
	return nil
}

// buildBody groups events by page name for a clean, readable email.
func buildBody(events []event.Event) string {
	var sb strings.Builder
	sb.WriteString("The following new events were detected on Facebook:\n")

	// Group events by page.
	pageOrder := []string{}
	byPage := map[string][]event.Event{}
	for _, e := range events {
		if _, exists := byPage[e.PageName]; !exists {
			pageOrder = append(pageOrder, e.PageName)
		}
		byPage[e.PageName] = append(byPage[e.PageName], e)
	}

	for _, page := range pageOrder {
		sb.WriteString(fmt.Sprintf("\n── %s ──\n", page))
		for i, e := range byPage[page] {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, e.Title))
			if e.Date != "" {
				sb.WriteString(fmt.Sprintf("   Starts: %s\n", e.Date))
			}
			if e.EndDate != "" {
				sb.WriteString(fmt.Sprintf("   Ends:   %s\n", e.EndDate))
			}
			if e.Place != "" {
				sb.WriteString(fmt.Sprintf("   Where:  %s\n", e.Place))
			}
			if e.Description != "" {
				desc := e.Description
				if len(desc) > 200 {
					desc = desc[:200] + "..."
				}
				sb.WriteString(fmt.Sprintf("   About:  %s\n", desc))
			}
			sb.WriteString(fmt.Sprintf("   Link:   %s\n", e.URL))
		}
	}

	return sb.String()
}

func buildMessage(from, to, subject, body string) string {
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body,
	)
}
