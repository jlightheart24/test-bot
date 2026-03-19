package main

import (
	"fmt"
	"time"

	"github.com/jlight/test-bot/friend"
	"github.com/jlight/test-bot/location"
	"github.com/jlight/test-bot/profile"
	"github.com/jlight/test-bot/route"
	"github.com/jlight/test-bot/steps"
)

func main() {
	// Create a user profile (name, age, height in inches).
	user := profile.New("Alex", 30, 68)
	fmt.Println("=== USER PROFILE ===")
	fmt.Println(user)
	fmt.Println()

	// Add friends
	fmt.Println("=== ADDING FRIENDS ===")
	user.AddFriend(friend.NewFriend("Jordan", "jordan@example.com"))
	user.AddFriend(friend.NewFriend("Casey", "casey@example.com"))
	fmt.Printf("Added %d friends\n", len(user.GetFriends()))
	for _, f := range user.GetFriends() {
		fmt.Println(" ", f)
	}
	fmt.Println()

	// Create a tracker and log steps
	fmt.Println("=== STEP TRACKING ===")
	tracker := steps.NewTracker(user)
	tracker.AddDay(time.Now().AddDate(0, 0, -2), 8_200)
	tracker.AddDay(time.Now().AddDate(0, 0, -1), 10_500)
	tracker.AddDay(time.Now(), 6_300)

	for _, log := range tracker.Logs {
		fmt.Println(" ", log)
	}
	fmt.Printf("Total: %d steps | %.2f miles\n", tracker.TotalSteps(), tracker.TotalMiles())
	fmt.Println()

	// Create a route from start to end point
	fmt.Println("=== ROUTE & MAP ===")
	start := location.NewLocation("Home", 40.7128, -74.0060)
	end := location.NewLocation("Destination", 40.7489, -73.9680)
	myRoute := route.NewRoute(start, end)
	fmt.Println(myRoute)
	fmt.Println()

	// Update position as the user progresses along the route
	fmt.Println("=== UPDATING POSITION ===")
	checkpoint := location.NewLocation("Checkpoint", 40.7308, -73.9870)
	myRoute.UpdatePosition(checkpoint)
	fmt.Println(myRoute)
}
