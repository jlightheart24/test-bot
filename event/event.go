package event

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Event represents a calendar event found on a webpage.
type Event struct {
	Title       string
	Date        string
	Description string
	URL         string
	ID          string // md5 hash of title+date for deduplication
}

func (e Event) String() string {
	return fmt.Sprintf("[%s] %s — %s", e.Date, e.Title, e.URL)
}

// Fetch retrieves and parses events from the given URL.
func Fetch(pageURL string) ([]Event, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	// Mimic a real browser to avoid 403 blocks.
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading body: %w", err)
	}

	return parseEvents(string(body)), nil
}

// Regex patterns for The Events Calendar (WordPress plugin) markup.
var (
	// Matches an article block for a tribe_events post type.
	articleRe = regexp.MustCompile(`(?s)<article[^>]+class="[^"]*type-tribe_events[^"]*"[^>]*>(.*?)</article>`)

	// Extracts the event title text from tribe heading links.
	titleRe = regexp.MustCompile(`(?s)class="[^"]*tribe-event-url[^"]*"[^>]*>(.*?)</a>`)

	// Extracts date/time text.
	dateRe = regexp.MustCompile(`(?s)class="[^"]*tribe-events-schedule[^"]*"[^>]*>(.*?)</[^>]+>`)

	// Extracts a description paragraph.
	descRe = regexp.MustCompile(`(?s)class="[^"]*tribe-events-list-event-description[^"]*"[^>]*>.*?<p>(.*?)</p>`)

	// Extracts an href from the first anchor.
	hrefRe = regexp.MustCompile(`<a[^>]+href="([^"]+)"`)

	// Strips all HTML tags.
	tagRe = regexp.MustCompile(`<[^>]+>`)
)

func parseEvents(html string) []Event {
	var events []Event

	matches := articleRe.FindAllStringSubmatch(html, -1)
	for _, m := range matches {
		block := m[1]
		e := extractEvent(block)
		if e.Title != "" {
			events = append(events, e)
		}
	}
	return events
}

func extractEvent(block string) Event {
	title := firstMatch(titleRe, block)
	date := firstMatch(dateRe, block)
	desc := firstMatch(descRe, block)

	// URL from first anchor in block
	link := ""
	if lm := hrefRe.FindStringSubmatch(block); len(lm) > 1 {
		link = lm[1]
	}

	title = cleanText(title)
	date = cleanText(date)
	desc = cleanText(desc)

	if title == "" {
		return Event{}
	}

	hash := md5.Sum([]byte(title + date))
	return Event{
		Title:       title,
		Date:        date,
		Description: desc,
		URL:         link,
		ID:          fmt.Sprintf("%x", hash),
	}
}

// firstMatch returns the first capture group of the regex, or empty string.
func firstMatch(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// cleanText strips HTML tags and normalizes whitespace.
func cleanText(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}
