// Defines training records and supported sports.
package training

import "strings"

type Goal struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Target  string `json:"target"`
	EndDate string `json:"end_date"`
	Status  string `json:"status"`
	Sport   string `json:"sport"`
}

type Session struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
	Completed   bool    `json:"completed"`
	Notes       string  `json:"notes"`
	DistanceKm  float64 `json:"distance_km"`
	DurationMin int     `json:"duration_min"`
	Sport       string  `json:"sport"`
	CanComplete bool    `json:"can_complete"`
}

type PB struct {
	ID       int64   `json:"id"`
	Distance string  `json:"distance"`
	Time     string  `json:"time"`
	Sport    string  `json:"sport"`
}

type MonthlyVolume struct {
	Year        int     `json:"year"`
	Month       int     `json:"month"`
	DistanceKm  float64 `json:"distance_km"`
	DurationMin int     `json:"duration_min"`
	Sport       string  `json:"sport"`
}

// NormalizeSport normalizes a sport name and reports whether it is supported.
func NormalizeSport(sport string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(sport)) {
	case "", "running":
		return "running", true
	case "cycling":
		return "cycling", true
	case "strength":
		return "strength", true
	default:
		return "", false
	}
}

type WeeklyVolume struct {
	Year        int     `json:"year"`
	Week        int     `json:"week"`
	DistanceKm  float64 `json:"distance_km"`
	DurationMin int     `json:"duration_min"`
	Sport       string  `json:"sport"`
}
