package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jlight/test-bot/event"
	"github.com/jlight/test-bot/notifier"
)

const (
	pollInterval = 15 * time.Minute
	stateFile    = "seen_events.json"
)

func main() {
	cfg := notifier.Config{
		GmailUser:      requireEnv("GMAIL_USER"),
		GmailPassword:  requireEnv("GMAIL_APP_PASSWORD"),
		RecipientEmail: requireEnv("NOTIFY_EMAIL"),
	}

	accessToken := requireEnv("FB_ACCESS_TOKEN")
	pageIDs := parsePageIDs(requireEnv("FB_PAGE_IDS"))

	log.Printf("Starting event monitor for %d Facebook page(s) (checking every %s)", len(pageIDs), pollInterval)
	for _, id := range pageIDs {
		log.Printf("  - page ID: %s", id)
	}

	// Run immediately on startup, then on a 15-minute ticker.
	check(cfg, accessToken, pageIDs)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for range ticker.C {
		check(cfg, accessToken, pageIDs)
	}
}

func check(cfg notifier.Config, accessToken string, pageIDs []string) {
	log.Printf("Checking for new events across %d page(s)...", len(pageIDs))

	events, err := event.FetchAll(pageIDs, accessToken)
	if err != nil {
		log.Printf("ERROR fetching events: %v", err)
		return
	}
	log.Printf("Found %d total upcoming event(s)", len(events))

	seen := loadSeen()
	var newEvents []event.Event
	for _, e := range events {
		if !seen[e.Hash] {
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

	// Mark all currently fetched events as seen.
	for _, e := range events {
		seen[e.Hash] = true
	}
	saveSeen(seen)
}

// parsePageIDs splits a comma-separated list of Facebook Page IDs.
func parsePageIDs(s string) []string {
	var ids []string
	for _, id := range strings.Split(s, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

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
