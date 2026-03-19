package steps

import (
	"fmt"
	"time"

	"github.com/jlight/test-bot/profile"
)

const feetPerMile = 5280

// DailyLog records step activity for a single day.
type DailyLog struct {
	Date  time.Time
	Steps int
	Miles float64
}

// NewDailyLog creates a DailyLog, calculating miles from the user's stride length.
func NewDailyLog(p *profile.Profile, date time.Time, steps int) DailyLog {
	miles := float64(steps) * p.StrideLength / feetPerMile
	return DailyLog{
		Date:  date,
		Steps: steps,
		Miles: miles,
	}
}

func (d DailyLog) String() string {
	return fmt.Sprintf("%s — %d steps | %.2f miles",
		d.Date.Format("2006-01-02"), d.Steps, d.Miles)
}

// Tracker holds a user's full history of daily logs.
type Tracker struct {
	Profile *profile.Profile
	Logs    []DailyLog
}

// NewTracker creates a Tracker for the given profile.
func NewTracker(p *profile.Profile) *Tracker {
	return &Tracker{Profile: p}
}

// AddDay records steps for a given date.
func (t *Tracker) AddDay(date time.Time, steps int) {
	t.Logs = append(t.Logs, NewDailyLog(t.Profile, date, steps))
}

// TotalSteps returns the sum of all logged steps.
func (t *Tracker) TotalSteps() int {
	total := 0
	for _, l := range t.Logs {
		total += l.Steps
	}
	return total
}

// TotalMiles returns the sum of all logged miles.
func (t *Tracker) TotalMiles() float64 {
	total := 0.0
	for _, l := range t.Logs {
		total += l.Miles
	}
	return total
}
