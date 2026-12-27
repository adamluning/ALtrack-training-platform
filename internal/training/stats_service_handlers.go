// HTTP handlers for statistics summaries and chart series.
// Parses the requested period and sport and returns data from the statistics service.
package training

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// statsRequest reads and validates common statistics request parameters.
func statsRequest(c *gin.Context, preview bool) (StatsSource, []string, bool) {
	sports, ok := statsSports(c.Query("sport"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sport"})
		return StatsSource{}, nil, false
	}
	baseYear := time.Now().Year()
	if preview && c.Query("base_year") != "" {
		year, err := strconv.Atoi(c.Query("base_year"))
		if err != nil || year < 1900 || year > 9998 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base year"})
			return StatsSource{}, nil, false
		}
		baseYear = year
	}
	today := time.Now()
	if preview {
		var ok bool
		today, ok = previewDate(c)
		if !ok { return StatsSource{}, nil, false }
	}
	return StatsSource{UserID: c.GetInt("user_id"), Preview: preview, BaseYear: baseYear, PreviewToday: today}, sports, true
}

// serveStatsSummary returns the monthly statistics summary for a user or preview.
func serveStatsSummary(c *gin.Context, preview bool) {
	source, sports, ok := statsRequest(c, preview)
	if !ok {
		return
	}
	year, yerr := strconv.Atoi(c.Query("year"))
	month, merr := strconv.Atoi(c.Query("month"))
	if yerr != nil || merr != nil || year < 1900 || year > 9998 || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid year or month"})
		return
	}
	summary, err := source.summary(year, month, sports)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load statistics"})
		return
	}
	c.JSON(http.StatusOK, summary)
}

// serveStatsSeries returns chart series for the requested range of years.
func serveStatsSeries(c *gin.Context, preview bool) {
	source, sports, ok := statsRequest(c, preview)
	if !ok {
		return
	}
	start, serr := strconv.Atoi(c.Query("start_year"))
	end, eerr := strconv.Atoi(c.Query("end_year"))
	resolution := c.Query("resolution")
	if serr != nil || eerr != nil || start < 1900 || end > 9998 || end < start || end-start > 7 ||
		(resolution != "month" && resolution != "week") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid year range or resolution"})
		return
	}
	years := make([]StatsYear, 0, end-start+1)
	for year := start; year <= end; year++ {
		series, err := source.series(year, resolution, sports)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load statistics"})
			return
		}
		years = append(years, series)
	}
	c.JSON(http.StatusOK, years)
}

// StatsSummaryHandler serves the authenticated monthly summary.
func StatsSummaryHandler(c *gin.Context)        { serveStatsSummary(c, false) }
// StatsSeriesHandler serves authenticated chart series.
func StatsSeriesHandler(c *gin.Context)         { serveStatsSeries(c, false) }
// PreviewStatsSummaryHandler serves the sample monthly summary.
func PreviewStatsSummaryHandler(c *gin.Context) { serveStatsSummary(c, true) }
// PreviewStatsSeriesHandler serves sample chart series.
func PreviewStatsSeriesHandler(c *gin.Context) { serveStatsSeries(c, true) }
