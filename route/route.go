package route

import (
	"fmt"

	"github.com/jlight/test-bot/location"
)

// Route represents a path from start to end with distance tracking.
type Route struct {
	Start           location.Location
	End             location.Location
	TotalDistance   float64
	CurrentPosition location.Location
	Progress        float64 // 0.0 to 1.0
}

// NewRoute creates a Route and calculates total distance.
func NewRoute(start, end location.Location) Route {
	totalDist := start.DistanceTo(end)
	return Route{
		Start:           start,
		End:             end,
		TotalDistance:   totalDist,
		CurrentPosition: start,
		Progress:        0.0,
	}
}

// UpdatePosition updates the current position along the route.
// It calculates progress as a percentage of the total route.
func (r *Route) UpdatePosition(current location.Location) {
	r.CurrentPosition = current
	distFromStart := r.Start.DistanceTo(current)
	r.Progress = distFromStart / r.TotalDistance
	if r.Progress > 1.0 {
		r.Progress = 1.0
	}
}

// RemainingDistance returns miles left to destination.
func (r *Route) RemainingDistance() float64 {
	return r.CurrentPosition.DistanceTo(r.End)
}

// DistanceTraveled returns miles covered so far.
func (r *Route) DistanceTraveled() float64 {
	return r.Start.DistanceTo(r.CurrentPosition)
}

func (r *Route) String() string {
	return fmt.Sprintf(
		"Route: %s → %s\nTotal: %.2f mi | Traveled: %.2f mi (%.1f%%) | Remaining: %.2f mi\nCurrent: %s",
		r.Start.Name, r.End.Name,
		r.TotalDistance,
		r.DistanceTraveled(),
		r.Progress*100,
		r.RemainingDistance(),
		r.CurrentPosition,
	)
}
