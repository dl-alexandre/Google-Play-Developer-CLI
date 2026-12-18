package cli

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"google.golang.org/api/androidpublisher/v3"
	playdeveloperreporting "google.golang.org/api/playdeveloperreporting/v1beta1"

	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/api"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/errors"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/output"
)

// MonitorRolloutCmd samples the selected Play track and app-level vitals.
// Duration zero performs one read, which is useful for CI and smoke checks.
type MonitorRolloutCmd struct {
	Track             string        `help:"Track to monitor" default:"production" enum:"internal,alpha,beta,production"`
	Duration          time.Duration `help:"Monitoring duration (0 performs one sample)" default:"0"`
	CheckInterval     time.Duration `help:"Time between samples" default:"5m"`
	CrashThreshold    float64       `help:"Crash rate threshold (0-1)" default:"0.01"`
	AnrThreshold      float64       `help:"ANR rate threshold (0-1)" default:"0.005"`
	ErrorThreshold    float64       `help:"Error count threshold across the reported window" default:"100"`
	AlertOnBreaches   bool          `help:"Add an output warning when a threshold is breached (does not send alerts)"`
	ExitOnDegradation bool          `help:"Return an error if a sample breaches a threshold"`
	DryRun            bool          `help:"Show the monitoring plan without contacting Play"`
	Format            string        `help:"Output format: json, table, html" default:"json" enum:"json,table,html"`
}

type rolloutMonitorReader interface {
	Observe(ctx context.Context, track string) (*rolloutMonitorSample, error)
}

type rolloutMonitorReaderFactory func(context.Context, *Globals) (rolloutMonitorReader, error)

type rolloutMetricPage struct {
	rows      []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	nextToken string
}

var rolloutMonitorReaderFactoryForRun rolloutMonitorReaderFactory = newPlayRolloutMonitorReader

type rolloutMonitorSample struct {
	Track           string               `json:"track"`
	Release         *rolloutReleaseState `json:"release,omitempty"`
	CrashRate       *float64             `json:"crashRate,omitempty"`
	AnrRate         *float64             `json:"anrRate,omitempty"`
	ErrorCount      *float64             `json:"errorCount,omitempty"`
	DataWindowStart string               `json:"dataWindowStart"`
	DataWindowEnd   string               `json:"dataWindowEnd"`
}

type rolloutReleaseState struct {
	Name              string   `json:"name,omitempty"`
	Status            string   `json:"status"`
	VersionCodes      []string `json:"versionCodes,omitempty"`
	RolloutPercentage *float64 `json:"rolloutPercentage,omitempty"`
}

type rolloutMetricBreach struct {
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
}

type rolloutMonitorCheck struct {
	Timestamp       time.Time             `json:"timestamp"`
	Release         *rolloutReleaseState  `json:"release,omitempty"`
	CrashRate       *float64              `json:"crashRate,omitempty"`
	AnrRate         *float64              `json:"anrRate,omitempty"`
	ErrorCount      *float64              `json:"errorCount,omitempty"`
	DataWindowStart string                `json:"dataWindowStart"`
	DataWindowEnd   string                `json:"dataWindowEnd"`
	HealthStatus    string                `json:"healthStatus"`
	MissingMetrics  []string              `json:"missingMetrics,omitempty"`
	Breaches        []rolloutMetricBreach `json:"breaches"`
}

type rolloutMonitorResult struct {
	Package            string                `json:"package"`
	Track              string                `json:"track"`
	Status             string                `json:"status"`
	DataScope          string                `json:"dataScope"`
	StartedAt          time.Time             `json:"startedAt"`
	Duration           time.Duration         `json:"duration"`
	PollCount          int                   `json:"pollCount"`
	Thresholds         map[string]float64    `json:"thresholds"`
	Checks             []rolloutMonitorCheck `json:"checks"`
	ThresholdsBreached int                   `json:"thresholdsBreached"`
}

// Run executes rollout monitoring. It reads Play state and reporting metrics;
// it never changes a track release or commits an edit.
func (cmd *MonitorRolloutCmd) Run(globals *Globals) error {
	if globals == nil {
		globals = &Globals{}
	}
	if err := requirePackage(globals.Package); err != nil {
		return err
	}
	if !api.IsValidTrack(cmd.Track) {
		return errors.ErrTrackInvalid
	}
	if err := cmd.validate(); err != nil {
		return err
	}
	if cmd.DryRun {
		return outputResult(output.NewResult(map[string]interface{}{
			"monitoringPlan": map[string]interface{}{
				"package":           globals.Package,
				"track":             cmd.Track,
				"duration":          cmd.Duration.String(),
				"checkInterval":     cmd.CheckInterval.String(),
				"crashThreshold":    cmd.CrashThreshold,
				"anrThreshold":      cmd.AnrThreshold,
				"errorThreshold":    cmd.ErrorThreshold,
				"alertOnBreaches":   cmd.AlertOnBreaches,
				"exitOnDegradation": cmd.ExitOnDegradation,
				"dataScope":         "vitals filtered to selected release version codes; rollout cohort membership is not available",
			},
		}).WithNoOp("dry-run mode"), globals.Output, globals.Pretty)
	}

	ctx := globals.Context
	if ctx == nil {
		ctx = context.Background()
	}
	reader, err := rolloutMonitorReaderFactoryForRun(ctx, globals)
	if err != nil {
		return err
	}
	if reader == nil {
		return errors.NewAPIError(errors.CodeGeneralError, "rollout monitor reader is unavailable")
	}

	start := time.Now()
	result := &rolloutMonitorResult{
		Package:   globals.Package,
		Track:     cmd.Track,
		Status:    "healthy",
		DataScope: "vitals filtered to selected release version codes; rollout cohort membership is not available",
		StartedAt: start,
		Thresholds: map[string]float64{
			"crashRate":  cmd.CrashThreshold,
			"anrRate":    cmd.AnrThreshold,
			"errorCount": cmd.ErrorThreshold,
		},
		Checks: make([]rolloutMonitorCheck, 0),
	}

	deadline := start.Add(cmd.Duration)
	for {
		sample, observeErr := reader.Observe(ctx, cmd.Track)
		if observeErr != nil {
			return errors.NewAPIError(errors.CodeGeneralError, "rollout monitoring sample failed").WithHint(observeErr.Error())
		}
		check := evaluateRolloutMonitorSample(sample, time.Now(), cmd.CrashThreshold, cmd.AnrThreshold, cmd.ErrorThreshold)
		result.Checks = append(result.Checks, check)
		result.PollCount++
		result.ThresholdsBreached += len(check.Breaches)
		if check.HealthStatus == "degraded" {
			result.Status = "degraded"
		} else if check.HealthStatus == "unknown" && result.Status == "healthy" {
			result.Status = "unknown"
		}

		if cmd.Duration <= 0 || time.Now().After(deadline) {
			break
		}
		wait := cmd.CheckInterval
		if remaining := time.Until(deadline); wait > remaining {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			result.Duration = time.Since(start)
			return outputResultResult(output.NewResult(result).WithWarnings("monitoring stopped because its context was canceled"), cmd.Format, globals.Pretty)
		}
		if time.Now().After(deadline) {
			break
		}
	}
	result.Duration = time.Since(start)

	out := output.NewResult(result).WithServices("androidpublisher", "playdeveloperreporting")
	if result.ThresholdsBreached > 0 && cmd.AlertOnBreaches {
		out = out.WithWarnings(fmt.Sprintf("%d rollout monitoring threshold breaches detected", result.ThresholdsBreached))
	}
	if err := outputResultResult(out, cmd.Format, globals.Pretty); err != nil {
		return err
	}
	if result.ThresholdsBreached > 0 && cmd.ExitOnDegradation {
		return errors.NewAPIError(errors.CodeGeneralError, "rollout health degraded during monitoring").
			WithDetails(map[string]interface{}{"thresholdsBreached": result.ThresholdsBreached})
	}
	return nil
}

func (cmd *MonitorRolloutCmd) validate() error {
	if cmd.Duration < 0 {
		return errors.NewAPIError(errors.CodeValidationError, "monitoring duration cannot be negative")
	}
	if cmd.Duration > 0 && cmd.CheckInterval <= 0 {
		return errors.NewAPIError(errors.CodeValidationError, "check interval must be greater than zero for continuous monitoring")
	}
	thresholds := []struct {
		name  string
		value float64
		max   float64
	}{
		{"crash", cmd.CrashThreshold, 1},
		{"ANR", cmd.AnrThreshold, 1},
		{"error count", cmd.ErrorThreshold, math.MaxFloat64},
	}
	for _, threshold := range thresholds {
		if math.IsNaN(threshold.value) || math.IsInf(threshold.value, 0) || threshold.value < 0 || threshold.value > threshold.max {
			return errors.NewAPIError(errors.CodeValidationError, fmt.Sprintf("%s threshold is out of range", threshold.name))
		}
	}
	return nil
}

func evaluateRolloutMonitorSample(sample *rolloutMonitorSample, timestamp time.Time, crashThreshold, anrThreshold, errorThreshold float64) rolloutMonitorCheck {
	check := rolloutMonitorCheck{
		Timestamp:      timestamp,
		HealthStatus:   "healthy",
		Breaches:       make([]rolloutMetricBreach, 0),
		MissingMetrics: make([]string, 0),
	}
	if sample == nil {
		check.HealthStatus = "unknown"
		check.MissingMetrics = []string{"track", "crashRate", "anrRate", "errorCount"}
		return check
	}
	if sample.Track == "" {
		check.MissingMetrics = append(check.MissingMetrics, "track")
	}
	if sample.Release == nil {
		check.MissingMetrics = append(check.MissingMetrics, "trackRelease")
	}
	check.Release = sample.Release
	check.CrashRate = sample.CrashRate
	check.AnrRate = sample.AnrRate
	check.ErrorCount = sample.ErrorCount
	check.DataWindowStart = sample.DataWindowStart
	check.DataWindowEnd = sample.DataWindowEnd

	checkMetric := func(name string, value *float64, threshold float64) {
		if value == nil {
			check.MissingMetrics = append(check.MissingMetrics, name)
			return
		}
		if *value > threshold {
			check.Breaches = append(check.Breaches, rolloutMetricBreach{Metric: name, Value: *value, Threshold: threshold})
		}
	}
	checkMetric("crashRate", sample.CrashRate, crashThreshold)
	checkMetric("anrRate", sample.AnrRate, anrThreshold)
	checkMetric("errorCount", sample.ErrorCount, errorThreshold)
	if len(check.Breaches) > 0 {
		check.HealthStatus = "degraded"
	} else if len(check.MissingMetrics) > 0 {
		check.HealthStatus = "unknown"
	}
	return check
}

type playRolloutMonitorReader struct {
	client    *api.Client
	publisher *androidpublisher.Service
	reporting *playdeveloperreporting.Service
	packageID string
}

func newPlayRolloutMonitorReader(ctx context.Context, globals *Globals) (rolloutMonitorReader, error) {
	client, err := createAPIClient(ctx, globals)
	if err != nil {
		return nil, err
	}
	publisher, err := client.AndroidPublisher()
	if err != nil {
		return nil, errors.NewAPIError(errors.CodeGeneralError, fmt.Sprintf("failed to initialize publisher service: %v", err))
	}
	reporting, err := client.PlayReporting()
	if err != nil {
		return nil, errors.NewAPIError(errors.CodeGeneralError, fmt.Sprintf("failed to initialize reporting service: %v", err))
	}
	return &playRolloutMonitorReader{client: client, publisher: publisher, reporting: reporting, packageID: globals.Package}, nil
}

func (reader *playRolloutMonitorReader) Observe(ctx context.Context, trackName string) (*rolloutMonitorSample, error) {
	var track *androidpublisher.Track
	if err := withTemporaryEdit(ctx, reader.client, reader.publisher, reader.packageID, func(editID string) error {
		var err error
		track, err = reader.publisher.Edits.Tracks.Get(reader.packageID, editID, trackName).Context(ctx).Do()
		return err
	}); err != nil {
		return nil, fmt.Errorf("read %s track: %w", trackName, err)
	}

	now := time.Now().UTC()
	windowEnd := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -2)
	windowStart := windowEnd.AddDate(0, 0, -7)
	timeline := buildRolloutTimelineSpec(windowStart, windowEnd)
	release := selectTrackRelease(track)
	sample := &rolloutMonitorSample{
		Track:           trackName,
		Release:         summarizeTrackRelease(track),
		DataWindowStart: windowStart.Format("2006-01-02"),
		DataWindowEnd:   windowEnd.Format("2006-01-02"),
	}
	if release == nil || len(release.VersionCodes) == 0 {
		return sample, nil
	}

	crashRate, err := reader.queryMetric(ctx, func() ([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, error) {
		name := fmt.Sprintf("apps/%s/crashRateMetricSet", reader.packageID)
		return fetchAllRolloutMetricPages(func(pageToken string) (rolloutMetricPage, error) {
			resp, err := reader.reporting.Vitals.Crashrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryCrashRateMetricSetRequest{
				TimelineSpec: timeline,
				Dimensions:   []string{"versionCode"},
				Metrics:      []string{metricCrashRate},
				PageSize:     100,
				PageToken:    pageToken,
			}).Context(ctx).Do()
			if err != nil {
				return rolloutMetricPage{}, err
			}
			return rolloutMetricPage{rows: resp.Rows, nextToken: resp.NextPageToken}, nil
		})
	}, metricCrashRate, false, release.VersionCodes)
	if err != nil {
		return nil, fmt.Errorf("query crash rate: %w", err)
	}
	anrRate, err := reader.queryMetric(ctx, func() ([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, error) {
		name := fmt.Sprintf("apps/%s/anrRateMetricSet", reader.packageID)
		return fetchAllRolloutMetricPages(func(pageToken string) (rolloutMetricPage, error) {
			resp, err := reader.reporting.Vitals.Anrrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryAnrRateMetricSetRequest{
				TimelineSpec: timeline,
				Dimensions:   []string{"versionCode"},
				Metrics:      []string{metricAnrRate},
				PageSize:     100,
				PageToken:    pageToken,
			}).Context(ctx).Do()
			if err != nil {
				return rolloutMetricPage{}, err
			}
			return rolloutMetricPage{rows: resp.Rows, nextToken: resp.NextPageToken}, nil
		})
	}, metricAnrRate, false, release.VersionCodes)
	if err != nil {
		return nil, fmt.Errorf("query ANR rate: %w", err)
	}
	errorCount, err := reader.queryMetric(ctx, func() ([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, error) {
		name := fmt.Sprintf("apps/%s/errorCountMetricSet", reader.packageID)
		return fetchAllRolloutMetricPages(func(pageToken string) (rolloutMetricPage, error) {
			resp, err := reader.reporting.Vitals.Errors.Counts.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryErrorCountMetricSetRequest{
				TimelineSpec: timeline,
				Dimensions:   []string{"versionCode"},
				Metrics:      []string{"errorReportCount"},
				PageSize:     100,
				PageToken:    pageToken,
			}).Context(ctx).Do()
			if err != nil {
				return rolloutMetricPage{}, err
			}
			return rolloutMetricPage{rows: resp.Rows, nextToken: resp.NextPageToken}, nil
		})
	}, "errorReportCount", true, release.VersionCodes)
	if err != nil {
		return nil, fmt.Errorf("query error count: %w", err)
	}

	sample.CrashRate = crashRate
	sample.AnrRate = anrRate
	sample.ErrorCount = errorCount
	return sample, nil
}

func fetchAllRolloutMetricPages(query func(pageToken string) (rolloutMetricPage, error)) ([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, error) {
	rows := make([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, 0)
	pageToken := ""
	seenTokens := make(map[string]struct{})
	for {
		page, err := query(pageToken)
		if err != nil {
			return nil, err
		}
		rows = append(rows, page.rows...)
		if page.nextToken == "" {
			return rows, nil
		}
		if _, seen := seenTokens[page.nextToken]; seen {
			return nil, fmt.Errorf("reporting API repeated page token %q", page.nextToken)
		}
		seenTokens[page.nextToken] = struct{}{}
		pageToken = page.nextToken
	}
}

func (reader *playRolloutMonitorReader) queryMetric(ctx context.Context, query func() ([]*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, error), metricName string, sum bool, versionCodes []int64) (*float64, error) {
	if err := reader.client.Acquire(ctx); err != nil {
		return nil, err
	}
	defer reader.client.Release()

	var value *float64
	err := reader.client.DoWithRetry(ctx, func() error {
		rows, err := query()
		if err != nil {
			return err
		}
		value, err = aggregateRolloutMetric(rows, metricName, sum, versionCodes)
		return err
	})
	if err != nil {
		return nil, err
	}
	return value, nil
}

func aggregateRolloutMetric(rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow, metricName string, sum bool, versionCodes []int64) (*float64, error) {
	acceptedVersionCodes := make(map[int64]struct{}, len(versionCodes))
	for _, code := range versionCodes {
		acceptedVersionCodes[code] = struct{}{}
	}
	var total float64
	var count int
	for _, row := range rows {
		if row == nil {
			continue
		}
		versionMatches := false
		for _, dimension := range row.Dimensions {
			if dimension == nil || dimension.Dimension != "versionCode" {
				continue
			}
			if _, ok := acceptedVersionCodes[dimension.Int64Value]; ok {
				versionMatches = true
				break
			}
		}
		if !versionMatches {
			continue
		}
		for _, metric := range row.Metrics {
			if metric == nil || metric.Metric != metricName || metric.DecimalValue == nil {
				continue
			}
			parsed := 0.0
			if metric.DecimalValue.Value != "" {
				value, err := strconv.ParseFloat(metric.DecimalValue.Value, 64)
				if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
					return nil, fmt.Errorf("invalid %s value %q", metricName, metric.DecimalValue.Value)
				}
				parsed = value
			}
			total += parsed
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}
	if !sum {
		total /= float64(count)
	}
	return &total, nil
}

func summarizeTrackRelease(track *androidpublisher.Track) *rolloutReleaseState {
	selected := selectTrackRelease(track)
	if selected == nil {
		return nil
	}

	state := &rolloutReleaseState{
		Name:         selected.Name,
		Status:       selected.Status,
		VersionCodes: make([]string, 0, len(selected.VersionCodes)),
	}
	for _, code := range selected.VersionCodes {
		state.VersionCodes = append(state.VersionCodes, fmt.Sprintf("%d", code))
	}
	if percentage, ok := compareReleaseRolloutPercentage(selected); ok {
		state.RolloutPercentage = &percentage
	}
	return state
}

func selectTrackRelease(track *androidpublisher.Track) *androidpublisher.TrackRelease {
	if track == nil || len(track.Releases) == 0 {
		return nil
	}
	var selected *androidpublisher.TrackRelease
	for _, release := range track.Releases {
		if release != nil && release.Status == statusInProgress {
			selected = release
			break
		}
	}
	if selected == nil {
		for _, release := range track.Releases {
			if release != nil {
				selected = release
				break
			}
		}
	}
	if selected == nil {
		return nil
	}
	return selected
}

func buildRolloutTimelineSpec(start, end time.Time) *playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec {
	toDateTime := func(value time.Time) *playdeveloperreporting.GoogleTypeDateTime {
		return &playdeveloperreporting.GoogleTypeDateTime{
			Year:  int64(value.Year()),
			Month: int64(value.Month()),
			Day:   int64(value.Day()),
			TimeZone: &playdeveloperreporting.GoogleTypeTimeZone{
				Id: "UTC",
			},
		}
	}
	return &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec{
		AggregationPeriod: "DAILY",
		StartTime:         toDateTime(start),
		EndTime:           toDateTime(end),
	}
}
