/* ------------ Interface for database communication -----------------
Structure:
	sessions:
		CreateSession
		GetSessionsGroupedByDay
		GetSessionsByMonth
		CompleteSession
		CreateSessionNote
		DeleteSession
	goals:
		CreateGoal
		GetGoalsByYear
		DeleteGoal
	stats:
		GetMonthlyStats
		GetYearlyStats
		GetWeeklyStats
	PBs:
		CreatePB
		GetPBs
		DeletePB
-------------------------------------------------------------------- */

// Handles database access for training records and statistics.
package training

import (
	"errors"
	"log"
	"time"
	"train-platform/internal/db"
)

var ErrSessionUnavailable = errors.New("You can complete this session on its scheduled date.")
var ErrStrengthDuration = errors.New("Enter a duration in minutes.")

// CreateSession inserts a training session.
func CreateSession(userID int, title, desc string, date time.Time, completed bool, notes string, distance_km float64, duration_min int, sport string) error {
	query := `INSERT INTO sessions (user_id, title, description, session_date, completed, notes, distance_km, duration_min, sport)
	          VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := db.DB.Exec(query, userID, title, desc, date, completed, notes, distance_km, duration_min, sport)
	if err != nil {
		log.Println("CreateSession DB error:", err)
	}
	return err
}

// GetSessionsGroupedByDay loads a month's sessions grouped by date.
func GetSessionsGroupedByDay(userID, year, month int) (map[string][]Session, error) {
	query := `
		SELECT id, title, description, session_date, completed, notes, distance_km, duration_min, sport
		FROM sessions
		WHERE user_id=$1
		AND EXTRACT(YEAR FROM session_date)=$2
		AND EXTRACT(MONTH FROM session_date)=$3
		ORDER BY session_date`
	rows, err := db.DB.Query(query, userID, year, month)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]Session)

	for rows.Next() {
		var s Session
		var date time.Time

		err := rows.Scan(&s.ID, &s.Title, &s.Description, &date, &s.Completed, &s.Notes, &s.DistanceKm, &s.DurationMin, &s.Sport)
		if err != nil {
			return nil, err
		}

		s.Date = date.Format("2006-01-02")
		s.CanComplete = !s.Completed && s.Date <= time.Now().Format("2006-01-02")
		result[s.Date] = append(result[s.Date], s)
	}

	return result, nil
}

// GetSessionsByMonth loads a flat list of sessions for a month.
func GetSessionsByMonth(userID, year, month int) ([]Session, error) {
	query := `SELECT id, title, description, session_date, completed, notes, sport
			  FROM sessions
			  WHERE user_id=$1
			  AND EXTRACT(YEAR FROM session_date)=$2
			  AND EXTRACT(MONTH FROM session_date)=$3
			  ORDER BY session_date`
	rows, err := db.DB.Query(query, userID, year, month)

	if err != nil {
		log.Println("GetSessionsByMonth query error:", err)
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		var date time.Time

		err := rows.Scan(&s.ID, &s.Title, &s.Description, &date, &s.Completed, &s.Notes, &s.Sport)
		if err != nil {
			return nil, err
		}

		s.Date = date.Format("2006-01-02")
		sessions = append(sessions, s)
	}
	return sessions, nil
}

// CompleteSession checks eligibility and marks a session complete with its volume.
func CompleteSession(userID int, id int64, distance_km float64, duration_min int) error {
	var sport string
	var date time.Time
	err := db.DB.QueryRow(`SELECT sport, session_date FROM sessions WHERE user_id=$1 AND id=$2`, userID, id).Scan(&sport, &date)
	if err != nil { return err }
	if date.Format("2006-01-02") > time.Now().Format("2006-01-02") { return ErrSessionUnavailable }
	if sport == "strength" && duration_min <= 0 { return ErrStrengthDuration }
	query := `UPDATE sessions
			  SET completed=true,
				  distance_km=CASE WHEN sport='strength' THEN 0::double precision ELSE $1::double precision END,
				  duration_min=$2
			  WHERE user_id=$3 AND id=$4`
	_, err = db.DB.Exec(query, distance_km, duration_min, userID, id)
	return err
}

// UpdateSession updates session details and training volume.
func UpdateSession(userID int, id int64, title, desc, notes string, distance_km float64, duration_min int, sport string) error {
	query := `UPDATE sessions
			  SET title=$1,
				  description=$2,
				  notes=$3,
				  distance_km=CASE WHEN $6='strength' THEN 0::double precision ELSE $4::double precision END,
				  duration_min=$5,
				  sport=$6
			  WHERE user_id=$7 AND id=$8`
	_, err := db.DB.Exec(query, title, desc, notes, distance_km, duration_min, sport, userID, id)
	return err
}

// CreateSessionNote saves a note on a session.
func CreateSessionNote(userID int, id int64, note string) error {
	query := `UPDATE sessions SET notes=$1 WHERE user_id=$2 AND id=$3`
	_, err := db.DB.Exec(query, note, userID, id)
	return err
}

// DeleteSession deletes a user's session.
func DeleteSession(userID int, id int64) error {
	query := `DELETE FROM sessions WHERE user_id=$1 AND id=$2`
	_, err := db.DB.Exec(query, userID, id)
	return err
}

// CreateGoal inserts a training goal.
func CreateGoal(userID int, title, target string, date time.Time, sport string) error {
	query := `INSERT INTO goals (user_id, title, target, end_date, sport)
	          VALUES ($1,$2,$3,$4,$5)`
	_, err := db.DB.Exec(query, userID, title, target, date, sport)
	if err != nil {
		log.Println("CreateGoal DB error:", err)
	}
	return err
}

// GetGoalsByYear loads goals with end dates in the requested year.
func GetGoalsByYear(userID, year int) ([]Goal, error) {
	query := `SELECT id, title, target, end_date, status, sport
			  FROM goals
			  WHERE user_id=$1 AND EXTRACT(YEAR FROM end_date)=$2
			  ORDER BY end_date`
	rows, err := db.DB.Query(query, userID, year)

	if err != nil {
		log.Println("GetGoalsByYear query error:", err)
		return nil, err
	}
	defer rows.Close()

	var goals []Goal
	for rows.Next() {
		var g Goal
		var date time.Time

		err := rows.Scan(&g.ID, &g.Title, &g.Target, &date, &g.Status, &g.Sport)
		if err != nil {
			return nil, err
		}

		g.EndDate = date.Format("2006-01-02")
		goals = append(goals, g)
	}
	return goals, nil
}

// UpdateGoalStatus changes a goal's status.
func UpdateGoalStatus(userID int, id int64, status string) error {
	query := `UPDATE goals SET status=$1 WHERE user_id=$2 AND id=$3`
	_, err := db.DB.Exec(query, status, userID, id)
	return err
}

// UpdateGoal updates a goal's details.
func UpdateGoal(userID int, id int64, title, target, endDate, sport string) error {
	query := `UPDATE goals
			  SET title=$1,
				  target=$2,
				  end_date=$3,
				  sport=$4
			  WHERE user_id=$5 AND id=$6`
	_, err := db.DB.Exec(query, title, target, endDate, sport, userID, id)
	return err
}

// DeleteGoal deletes a user's goal.
func DeleteGoal(userID int, id int64) error {
	query := `DELETE FROM goals WHERE user_id=$1 AND id=$2`
	_, err := db.DB.Exec(query, userID, id)
	return err
}

// GetMonthlyStats sums completed training volume for a month and sport.
func GetMonthlyStats(userID, year, month int, sport string) (float64, int, error) {
	query := `SELECT 
			  	  COALESCE(SUM(distance_km),0),
				  COALESCE(SUM(duration_min),0)
			  FROM sessions
			  WHERE user_id=$1
			  AND completed=true
			  AND EXTRACT(YEAR FROM session_date)=$2
			  AND EXTRACT(MONTH FROM session_date)=$3
			  AND sport=$4`
	row := db.DB.QueryRow(query, userID, year, month, sport)

	var totalDistance float64
	var totalDuration int
	err := row.Scan(&totalDistance, &totalDuration)
	return totalDistance, totalDuration, err
}

// GetYearlyStats returns monthly training totals for a year and sport.
func GetYearlyStats(userID, year int, sport string) ([]MonthlyVolume, error) {
	query := `SELECT 
				  EXTRACT(MONTH FROM session_date)::int AS month,
				  COALESCE(SUM(distance_km),0) AS distance_km,
			      COALESCE(SUM(duration_min),0) AS duration_min
			  FROM sessions
			  WHERE user_id=$1
			  AND completed = true
			  AND EXTRACT(YEAR FROM session_date) = $2
			  AND sport = $3
			  GROUP BY month
			  ORDER BY month`
	rows, err := db.DB.Query(query, userID, year, sport)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	monthMap := make(map[int]MonthlyVolume)
	for m := 1; m <= 12; m++ {
		monthMap[m] = MonthlyVolume{
			Year:        year,
			Month:       m,
			DistanceKm:  0,
			DurationMin: 0,
			Sport:       sport,
		}
	}

	for rows.Next() {
		var m MonthlyVolume
		m.Year = year
		m.Sport = sport
		if err := rows.Scan(&m.Month, &m.DistanceKm, &m.DurationMin); err != nil {
			return nil, err
		}
		monthMap[m.Month] = m
	}

	result := make([]MonthlyVolume, 0, 12)
	for m := 1; m <= 12; m++ {
		result = append(result, monthMap[m])
	}

	return result, nil
}

// GetWeeklyStats returns weekly training totals for a year and sport.
func GetWeeklyStats(userID, year int, sport string) ([]WeeklyVolume, error) {
	query := `SELECT
				  EXTRACT(WEEK FROM session_date)::int AS week,
				  COALESCE(SUM(distance_km),0) AS distance_km,
				  COALESCE(SUM(duration_min),0) AS duration_min
			  FROM sessions
			  WHERE user_id=$1
			  AND completed=true
			  AND session_date >= make_date($2, 1, 1)
			  AND session_date < make_date($2 + 1, 1, 1)
			  AND sport = $3
			  GROUP BY EXTRACT(WEEK FROM session_date)
			  ORDER BY week`
	rows, err := db.DB.Query(query, userID, year, sport)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	weekMap := make(map[int]WeeklyVolume, 53)
	for week := 1; week <= 53; week++ {
		weekMap[week] = WeeklyVolume{Year: year, Week: week, Sport: sport}
	}

	for rows.Next() {
		var volume WeeklyVolume
		volume.Year = year
		volume.Sport = sport
		if err := rows.Scan(&volume.Week, &volume.DistanceKm, &volume.DurationMin); err != nil {
			return nil, err
		}
		weekMap[volume.Week] = volume
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]WeeklyVolume, 0, 53)
	for week := 1; week <= 53; week++ {
		result = append(result, weekMap[week])
	}
	return result, nil
}

// CreatePB inserts a personal best.
func CreatePB(userID int, distance, time, sport string) error {
	query := `INSERT INTO pbs (user_id, distance, time, sport)
	          VALUES ($1,$2,$3,$4)`
	_, err := db.DB.Exec(query, userID, distance, time, sport)
	if err != nil {
		log.Println("CreatePB DB error:", err)
	}
	return err
}

// GetPBs loads a user's personal bests.
func GetPBs(userID int) ([]PB, error) {
	query := `SELECT id, distance, time::text, sport
			  FROM pbs
			  WHERE user_id=$1`
	rows, err := db.DB.Query(query, userID)

	if err != nil {
		log.Println("GetPBs query error:", err)
		return nil, err
	}
	defer rows.Close()

	var pbs []PB
	for rows.Next() {
		var pb PB
		var timeStr string

		err := rows.Scan(&pb.ID, &pb.Distance, &timeStr, &pb.Sport)
		if err != nil {
			return nil, err
		}

		pb.Time = timeStr
		pbs = append(pbs, pb)
	}
	return pbs, nil
}

// UpdatePB updates a personal best.
func UpdatePB(userID int, id int64, distance, time, sport string) error {
	query := `UPDATE pbs
			  SET distance=$1,
				  time=$2,
				  sport=$3
			  WHERE user_id=$4 AND id=$5`
	_, err := db.DB.Exec(query, distance, time, sport, userID, id)
	return err
}

// DeletePB deletes a user's personal best.
func DeletePB(userID int, id int64) error {
	query := `DELETE FROM pbs WHERE user_id=$1 AND id=$2`
	_, err := db.DB.Exec(query, userID, id)
	return err
}
