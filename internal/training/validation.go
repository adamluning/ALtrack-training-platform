// Shared validation for training entries, goals, and personal bests.
// Handlers use these checks before saving submitted values.
package training

import (
	"errors"
	"math"
	"strings"
	"time"
)

// validateSessionFields checks that a session has a title and description.
func validateSessionFields(title, description string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(description) == "" {
		return errors.New("Fill both session title and description.")
	}
	return nil
}

// validateVolume checks distance and duration values for a sport.
func validateVolume(distance float64, duration int, sport string) error {
	if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 || duration < 0 {
		return errors.New("Distance and duration must be nonnegative.")
	}
	if sport == "strength" && duration <= 0 {
		return errors.New("Enter a duration in minutes.")
	}
	return nil
}

// validateGoal checks the goal title, target, and end date.
func validateGoal(title, target, date string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(target) == "" {
		return errors.New("Fill both goal title and target.")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return errors.New("Invalid goal date.")
	}
	return nil
}

// validatePB checks the personal best distance and time format.
func validatePB(distance, value string) error {
	if strings.TrimSpace(distance) == "" || value == "" {
		return errors.New("Fill both PB distance and time.")
	}
	if _, err := time.Parse("15:04:05", value); err != nil || len(value) != 8 {
		return errors.New("Time must be in hh:mm:ss format.")
	}
	return nil
}
