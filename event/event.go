package event

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	graphAPIBase    = "https://graph.facebook.com/v19.0"
	eventFields     = "id,name,description,start_time,end_time,place"
)

// Event represents a calendar event fetched from a Facebook Page.
type Event struct {
	ID          string
	Title       string
	Date        string // formatted start time
	EndDate     string // formatted end time
	Description string
	Place       string
	PageID      string
	PageName    string
	URL         string
	Hash        string // md5 of ID+PageID for deduplication
}

func (e Event) String() string {
	return fmt.Sprintf("[%s] %s @ %s — %s", e.Date, e.Title, e.PageName, e.URL)
}

// graphEvent mirrors the Facebook Graph API event object.
type graphEvent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	Place       struct {
		Name string `json:"name"`
	} `json:"place"`
}

type graphEventsResponse struct {
	Data   []graphEvent `json:"data"`
	Paging struct {
		Next string `json:"next"`
	} `json:"paging"`
	Error *graphError `json:"error"`
}

type graphPageResponse struct {
	Name  string      `json:"name"`
	Error *graphError `json:"error"`
}

type graphError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// FetchPage retrieves upcoming events from a single Facebook Page.
func FetchPage(pageID, accessToken string) ([]Event, error) {
	pageName, err := resolvePageName(pageID, accessToken)
	if err != nil {
		return nil, fmt.Errorf("resolving page name for %s: %w", pageID, err)
	}

	client := &http.Client{Timeout: 30 * time.Second}

	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("fields", eventFields)
	params.Set("time_filter", "upcoming")

	apiURL := fmt.Sprintf("%s/%s/events?%s", graphAPIBase, pageID, params.Encode())

	var events []Event
	// Follow pagination until no more pages.
	for apiURL != "" {
		batch, next, err := fetchEventPage(client, apiURL)
		if err != nil {
			return nil, err
		}
		for _, ge := range batch {
			events = append(events, toEvent(ge, pageID, pageName))
		}
		apiURL = next
	}

	return events, nil
}

// FetchAll retrieves upcoming events from multiple Facebook Pages.
func FetchAll(pageIDs []string, accessToken string) ([]Event, error) {
	var all []Event
	for _, id := range pageIDs {
		events, err := FetchPage(id, accessToken)
		if err != nil {
			// Log and continue so one bad page doesn't abort everything.
			fmt.Printf("WARNING: skipping page %s: %v\n", id, err)
			continue
		}
		all = append(all, events...)
	}
	return all, nil
}

func fetchEventPage(client *http.Client, apiURL string) ([]graphEvent, string, error) {
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, "", fmt.Errorf("GET %s: %w", apiURL, err)
	}
	defer resp.Body.Close()

	var result graphEventsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", fmt.Errorf("decoding response: %w", err)
	}
	if result.Error != nil {
		return nil, "", fmt.Errorf("graph API error %d: %s", result.Error.Code, result.Error.Message)
	}

	return result.Data, result.Paging.Next, nil
}

func resolvePageName(pageID, accessToken string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("fields", "name")

	apiURL := fmt.Sprintf("%s/%s?%s", graphAPIBase, pageID, params.Encode())
	resp, err := client.Get(apiURL)
	if err != nil {
		return pageID, err
	}
	defer resp.Body.Close()

	var result graphPageResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return pageID, err
	}
	if result.Error != nil {
		return pageID, fmt.Errorf("graph API error %d: %s", result.Error.Code, result.Error.Message)
	}
	if result.Name == "" {
		return pageID, nil
	}
	return result.Name, nil
}

func toEvent(ge graphEvent, pageID, pageName string) Event {
	hash := md5.Sum([]byte(ge.ID + pageID))
	date := formatTime(ge.StartTime)
	endDate := formatTime(ge.EndTime)

	return Event{
		ID:          ge.ID,
		Title:       ge.Name,
		Date:        date,
		EndDate:     endDate,
		Description: ge.Description,
		Place:       ge.Place.Name,
		PageID:      pageID,
		PageName:    pageName,
		URL:         fmt.Sprintf("https://www.facebook.com/events/%s", ge.ID),
		Hash:        fmt.Sprintf("%x", hash),
	}
}

// formatTime parses Facebook's ISO 8601 timestamps into a readable format.
func formatTime(s string) string {
	if s == "" {
		return ""
	}
	formats := []string{
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t.Format("Mon Jan 2, 2006 3:04 PM")
		}
	}
	return s
}
