// Read-only sample calendar, goal, and personal best data for the preview.
// Dates are based on the day supplied by the browser.
package training

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// previewDate parses the browser date used for preview data.
func previewDate(c *gin.Context) (time.Time, bool) {
	date, err := time.Parse("2006-01-02", c.Query("today"))
	if err != nil || date.Year() < 1900 || date.Year() > 9998 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid preview date"})
		return time.Time{}, false
	}
	return date, true
}

// PreviewCalendarHandler returns sample sessions for the requested month.
func PreviewCalendarHandler(c *gin.Context) {
	today, ok := previewDate(c)
	if !ok {
		return
	}
	year, yerr := strconv.Atoi(c.Query("year"))
	month, merr := strconv.Atoi(c.Query("month"))
	if yerr != nil || merr != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid month"})
		return
	}
	past := today.AddDate(0, 0, -2).Format("2006-01-02")
	current := today.Format("2006-01-02")
	sessions := []Session{
		{ID: 1, Sport: "running", Title: "Recovery run", Description: "Easy recovery run.", Date: current, Notes: "Plan to finish after work"},
		{ID: 2, Sport: "running", Title: "Threshold session", Description: "10 km tempo with steady pace.", Date: past, Completed: true, DistanceKm: 12, DurationMin: 68, Notes: "Strong finish, felt controlled."},
		{ID: 3, Sport: "cycling", Title: "Endurance ride", Description: "Steady ride on rolling roads.", Date: past, Completed: true, DistanceKm: 32, DurationMin: 74, Notes: "Kept a comfortable pace."},
	}
	result := make(map[string][]Session)
	prefix := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
	for _, s := range sessions {
		if len(s.Date) >= 7 && s.Date[:7] == prefix {
			result[s.Date] = append(result[s.Date], s)
		}
	}
	c.JSON(http.StatusOK, result)
}

// PreviewGoalsHandler returns sample goals for the requested year.
func PreviewGoalsHandler(c *gin.Context) {
	today, ok := previewDate(c)
	if !ok {
		return
	}
	year := strconv.Itoa(today.Year())
	goals := []Goal{}
	if c.Query("year") == year {
		goals = []Goal{
			{ID: 1, Sport: "running", Title: "Run 600 km this year", Target: "600 km", EndDate: year + "-12-31", Status: "in_progress"},
			{ID: 2, Sport: "cycling", Title: "Ride 2,000 km", Target: "2,000 km", EndDate: year + "-12-31", Status: "in_progress"},
			{ID: 3, Sport: "running", Title: "Set new PB at 5k race", Target: "Sub 25 min", EndDate: year + "-09-30", Status: "in_progress"},
		}
	}
	c.JSON(http.StatusOK, goals)
}

// PreviewPBsHandler returns sample personal bests.
func PreviewPBsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, []PB{
		{ID: 1, Sport: "running", Distance: "5 km", Time: "00:26:05"},
		{ID: 2, Sport: "running", Distance: "10 km", Time: "00:54:30"},
		{ID: 3, Sport: "cycling", Distance: "40 km time trial", Time: "01:05:00"},
	})
}
