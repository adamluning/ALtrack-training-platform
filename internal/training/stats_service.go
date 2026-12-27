// Statistics calculations for the dashboard and charts.
// Combines sports, calculates monthly targets and totals, and supplies preview volumes.
package training

import (
	"math"
	"time"

	"train-platform/internal/db"
)

// StatsSource supplies volumes for either an authenticated user or the preview.
type StatsSource struct {
	UserID       int
	Preview      bool
	BaseYear     int
	PreviewToday time.Time
}

// statsSports expands a sport selection into the sports to aggregate.
func statsSports(sport string) ([]string, bool) {
	if sport == "combined" {
		return []string{"running", "cycling", "strength"}, true
	}
	if sport == "" {
		return []string{"running"}, true
	}
	switch sport {
	case "running", "cycling", "strength":
		return []string{sport}, true
	default:
		return nil, false
	}
}

// StatsSummary contains the values used by the monthly chart and overview.
type StatsSummary struct {
	Distance          float64 `json:"distance_km"`
	Duration          int     `json:"duration_min"`
	DistanceGoal      float64 `json:"distance_goal_km"`
	DurationGoal      float64 `json:"duration_goal_min"`
	CompletedSessions int     `json:"completed_sessions"`
}

// monthly loads monthly distance and duration for the selected sports.
func (s StatsSource) monthly(year, month int, sports []string) (float64, int, error) {
	var distance float64
	var duration int
	for _, sport := range sports {
		if s.Preview {
			rows := previewMonths(year, s.BaseYear, sport)
			distance += rows[month-1].DistanceKm
			duration += rows[month-1].DurationMin
			continue
		}
		d, t, err := GetMonthlyStats(s.UserID, year, month, sport)
		if err != nil {
			return 0, 0, err
		}
		distance += d
		duration += t
	}
	return distance, duration, nil
}

// summary calculates monthly totals, comparison targets, and session counts.
func (s StatsSource) summary(year, month int, sports []string) (StatsSummary, error) {
	d, t, err := s.monthly(year, month, sports)
	if err != nil {
		return StatsSummary{}, err
	}
	var distances, durations float64
	var distanceCount, durationCount int
	for i := 1; i <= 3; i++ {
		date := time.Date(year, time.Month(month-i), 1, 0, 0, 0, 0, time.UTC)
		pd, pt, err := s.monthly(date.Year(), int(date.Month()), sports)
		if err != nil {
			return StatsSummary{}, err
		}
		if pd > 0 {
			distances += pd
			distanceCount++
		}
		if pt > 0 {
			durations += float64(pt)
			durationCount++
		}
	}
	dg, tg := 10.0, 60.0
	if distanceCount > 0 {
		dg = math.Max(dg, distances / float64(distanceCount))
	}
	if durationCount > 0 {
		tg = math.Max(tg, durations / float64(durationCount))
	}
	count := 0
	if s.Preview {
		past := s.PreviewToday.AddDate(0, 0, -2)
		if year == past.Year() && month == int(past.Month()) {
			// Preview has one completed running session and one cycling session.
			for _, sport := range sports {
				if sport == "running" || sport == "cycling" {
					count++
				}
			}
		}
	} else {
		count, err = countCompletedStatsSessions(s.UserID, year, month, sports)
		if err != nil {
			return StatsSummary{}, err
		}
	}
	return StatsSummary{d, t, dg, tg, count}, nil
}

type StatsPoint struct {
	Period   int     `json:"period"`
	Distance float64 `json:"distance_km"`
	Duration int     `json:"duration_min"`
}

type StatsYear struct {
	Year          int          `json:"year"`
	Points        []StatsPoint `json:"points"`
	TotalDistance float64      `json:"total_distance_km"`
	TotalDuration int          `json:"total_duration_min"`
}

// series builds a monthly or weekly chart series and its yearly totals.
func (s StatsSource) series(year int, resolution string, sports []string) (StatsYear, error) {
	n := 12
	if resolution == "week" {
		n = 53
	}
	result := StatsYear{Year: year, Points: make([]StatsPoint, n)}
	for i := range result.Points {
		result.Points[i].Period = i + 1
	}
	for _, sport := range sports {
		if resolution == "week" {
			var rows []WeeklyVolume
			var err error
			if s.Preview {
				rows = previewWeeks(year, s.BaseYear, sport)
			} else {
				rows, err = GetWeeklyStats(s.UserID, year, sport)
			}
			if err != nil {
				return StatsYear{}, err
			}
			for _, row := range rows {
				if row.Week < 1 || row.Week > n {
					continue
				}
				result.Points[row.Week-1].Distance += row.DistanceKm
				result.Points[row.Week-1].Duration += row.DurationMin
			}
		} else {
			var rows []MonthlyVolume
			var err error
			if s.Preview {
				rows = previewMonths(year, s.BaseYear, sport)
			} else {
				rows, err = GetYearlyStats(s.UserID, year, sport)
			}
			if err != nil {
				return StatsYear{}, err
			}
			for _, row := range rows {
				if row.Month < 1 || row.Month > n {
					continue
				}
				result.Points[row.Month-1].Distance += row.DistanceKm
				result.Points[row.Month-1].Duration += row.DurationMin
			}
		}
	}
	for _, point := range result.Points {
		result.TotalDistance += point.Distance
		result.TotalDuration += point.Duration
	}
	return result, nil
}

// countCompletedStatsSessions counts completed sessions for the selected month and sports.
func countCompletedStatsSessions(userID, year, month int, sports []string) (int, error) {
	count := 0
	for _, sport := range sports {
		var n int
		err := db.DB.QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id=$1 AND completed=true
			AND session_date >= make_date($2, $3, 1)
			AND session_date < make_date($2, $3, 1) + interval '1 month' AND sport=$4`,
			userID, year, month, sport).Scan(&n)
		if err != nil {
			return 0, err
		}
		count += n
	}
	return count, nil
}

// Preview data is deterministic and never accesses a user's records.
// previewMonths generates deterministic monthly volumes for preview charts.
func previewMonths(year, baseYear int, sport string) []MonthlyVolume {
	distances := []float64{32, 38, 44, 52, 61, 70, 76, 74, 66, 54, 44, 36}
	durations := []float64{190, 220, 245, 285, 335, 390, 420, 410, 370, 305, 250, 200}
	rows := make([]MonthlyVolume, 12)
	seed := float64(year) * 1234567
	rng := func() float64 {
		seed = math.Mod(seed*1664525+1013904223, 4294967296)
		return seed / 4294967296
	}
	for i := range rows {
		rows[i] = MonthlyVolume{Year: year, Month: i + 1, Sport: sport}
		if year <= baseYear-4 {
			continue
		}
		trend := 1 + (float64(i)-1.5)*0.1
		season := 0.5 + rng()*0.4
		shift := 1 - float64(baseYear-year)*0.2
		d := math.Max(0, distances[i]*trend*season*shift+(rng()-0.5)*4)
		t := math.Max(0, durations[i]*trend*season*shift+(rng()-0.5)*12)
		d = math.Round(d*10)/10
		t = math.Round(t)
		switch sport {
		case "cycling":
			d = math.Round(d*3.2*10)/10
			t = math.Round(t*2.4)
		case "strength":
			d = 0
			t = math.Round(t*0.65)
		}
		rows[i].DistanceKm = d
		rows[i].DurationMin = int(t)
	}
	return rows
}

// previewWeeks distributes preview monthly volumes across ISO weeks.
func previewWeeks(year, baseYear int, sport string) []WeeklyVolume {
	rows := make([]WeeklyVolume, 53)
	var durations [53]float64
	for i := range rows {
		rows[i] = WeeklyVolume{Year: year, Week: i + 1, Sport: sport}
	}
	for _, month := range previewMonths(year, baseYear, sport) {
		days := time.Date(year, time.Month(month.Month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
		for day := 1; day <= days; day++ {
			_, week := time.Date(year, time.Month(month.Month), day, 0, 0, 0, 0, time.UTC).ISOWeek()
			rows[week-1].DistanceKm += month.DistanceKm / float64(days)
			durations[week-1] += float64(month.DurationMin) / float64(days)
		}
	}
	for i := range rows {
		rows[i].DistanceKm = math.Round(rows[i].DistanceKm*10)/10
		rows[i].DurationMin = int(math.Round(durations[i]))
	}
	return rows
}

