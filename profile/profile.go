package profile

import (
	"fmt"

	"github.com/jlight/test-bot/friend"
)

// Profile holds information about a user.
// HeightInches is used to estimate stride length when one is not provided.
type Profile struct {
	Name         string
	Age          int
	HeightInches float64

	// StrideLength is the user's average stride in feet.
	// If zero, it is estimated from HeightInches.
	StrideLength float64
	Friends      []friend.Friend
}

// New creates a Profile and estimates stride length from height if not supplied.
func New(name string, age int, heightInches float64) *Profile {
	p := &Profile{
		Name:         name,
		Age:          age,
		HeightInches: heightInches,
	}
	p.StrideLength = estimateStrideLength(heightInches)
	return p
}

// estimateStrideLength returns an approximate stride in feet.
// The multiplier 0.413 is a common fitness-industry approximation.
func estimateStrideLength(heightInches float64) float64 {
	return heightInches * 0.413 / 12
}

// AddFriend adds a friend to the user's friends list.
func (p *Profile) AddFriend(f friend.Friend) {
	p.Friends = append(p.Friends, f)
}

// GetFriends returns all friends.
func (p *Profile) GetFriends() []friend.Friend {
	return p.Friends
}

func (p *Profile) String() string {
	return fmt.Sprintf("Name: %s | Age: %d | Height: %.1f in | Stride: %.2f ft | Friends: %d",
		p.Name, p.Age, p.HeightInches, p.StrideLength, len(p.Friends))
}
