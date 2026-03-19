package friend

import (
	"fmt"
)

// Friend represents another user that can be tracked.
type Friend struct {
	Name       string
	Email      string
	TotalSteps int
	TotalMiles float64
}

// NewFriend creates a Friend with initial stats.
func NewFriend(name, email string) Friend {
	return Friend{Name: name, Email: email}
}

// UpdateStats updates the friend's total steps and miles.
func (f *Friend) UpdateStats(steps int, miles float64) {
	f.TotalSteps += steps
	f.TotalMiles += miles
}

func (f *Friend) String() string {
	return fmt.Sprintf("%s (%s) — %d steps | %.2f miles",
		f.Name, f.Email, f.TotalSteps, f.TotalMiles)
}
