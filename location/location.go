package location

import (
	"fmt"
	"math"
)

const earthRadiusMiles = 3959.0

// Location represents a point on the map with coordinates.
type Location struct {
	Name      string
	Latitude  float64
	Longitude float64
}

// NewLocation creates a Location with the given name and coordinates.
func NewLocation(name string, lat, lon float64) Location {
	return Location{Name: name, Latitude: lat, Longitude: lon}
}

// DistanceTo calculates the haversine distance in miles to another location.
func (l Location) DistanceTo(other Location) float64 {
	lat1 := toRad(l.Latitude)
	lat2 := toRad(other.Latitude)
	deltaLat := toRad(other.Latitude - l.Latitude)
	deltaLon := toRad(other.Longitude - l.Longitude)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Asin(math.Sqrt(a))
	return earthRadiusMiles * c
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}

func (l Location) String() string {
	return fmt.Sprintf("%s (%.4f, %.4f)", l.Name, l.Latitude, l.Longitude)
}
