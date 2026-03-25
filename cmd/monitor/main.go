package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jlight/test-bot/event"
	"github.com/jlight/test-bot/notifier"
)

const (
	eventsURL    = "https://www.rooferscoffeeshop.com/events"
	pollInterval = 15 * time.Minute
	stateFile    = "seen_events.json"
)

func main() {
	cfg := notifier.Config{
		GmailUser:      requireEnv("GMAIL_USER"),
		GmailPassword:  requireEnv("GMAIL_APP_PASSWORD"),
		RecipientEmail: requireEnv("NOTIFY_EMAIL"),
	}

	log.Printf("Starting event monitor for %s (checking every %s)", eventsURL, pollInterval)

	// Run immediately on startup, then on a 15-minute ticker.
	check(cfg)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for range ticker.C {
		check(cfg)
	}
}

func check(cfg notifier.Config) {
	log.Printf("Checking for new events...")

	events, err := event.Fetch(eventsURL)
	if err != nil {
		log.Printf("ERROR fetching events: %v", err)
		return
	}
	log.Printf("Found %d event(s) on page", len(events))

	seen := loadSeen()
	var newEvents []event.Event
	for _, e := range events {
		if !seen[e.ID] {
			newEvents = append(newEvents, e)
		}
	}

	if len(newEvents) == 0 {
		log.Printf("No new events.")
		return
	}

	log.Printf("Detected %d new event(s), sending notification...", len(newEvents))
	for _, e := range newEvents {
		fmt.Println(" ", e)
	}

	if err := notifier.SendNewEvents(cfg, newEvents); err != nil {
		log.Printf("ERROR sending notification: %v", err)
		return
	}
	log.Printf("Notification sent to %s", cfg.RecipientEmail)

	// Persist all current event IDs as seen
	for _, e := range events {
		seen[e.ID] = true
	}
	saveSeen(seen)
}

// loadSeen reads previously seen event IDs from disk.
func loadSeen() map[string]bool {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return make(map[string]bool)
	}
	var seen map[string]bool
	if err := json.Unmarshal(data, &seen); err != nil {
		return make(map[string]bool)
	}
	return seen
}

// saveSeen persists seen event IDs to disk.
func saveSeen(seen map[string]bool) {
	data, err := json.MarshalIndent(seen, "", "  ")
	if err != nil {
		log.Printf("ERROR marshaling state: %v", err)
		return
	}
	if err := os.WriteFile(stateFile, data, 0600); err != nil {
		log.Printf("ERROR saving state: %v", err)
	}
}

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("Required environment variable %s is not set", key)
	}
	return val
}
