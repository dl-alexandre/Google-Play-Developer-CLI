//go:build unit
// +build unit

package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/api/androidpublisher/v3"
	playdeveloperreporting "google.golang.org/api/playdeveloperreporting/v1beta1"
)

type fixtureRolloutMonitorReader struct {
	samples []*rolloutMonitorSample
	index   int
}

func (reader *fixtureRolloutMonitorReader) Observe(_ context.Context, _ string) (*rolloutMonitorSample, error) {
	if reader.index >= len(reader.samples) {
		return nil, context.Canceled
	}
	sample := reader.samples[reader.index]
	reader.index++
	return sample, nil
}

func TestCompareReleasesFixtureMapsTrackSnapshot(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "compare-releases-production.json"))
	if err != nil {
		t.Fatal(err)
	}
	var track androidpublisher.Track
	if err := json.Unmarshal(body, &track); err != nil {
		t.Fatal(err)
	}

	got := buildCompareReleaseAppData("com.example.app", &track, 10)
	if got.ReleaseCount != 2 {
		t.Fatalf("release count = %d, want 2", got.ReleaseCount)
	}
	if got.LatestVersion != "Release 42" {
		t.Fatalf("latest version = %q, want release name", got.LatestVersion)
	}
	if got.Releases[0].RolloutPercentage == nil || *got.Releases[0].RolloutPercentage != 10 {
		t.Fatalf("in-progress rollout = %#v, want 10%%", got.Releases[0].RolloutPercentage)
	}
	if got.Releases[1].RolloutPercentage == nil || *got.Releases[1].RolloutPercentage != 100 {
		t.Fatalf("completed rollout = %#v, want 100%%", got.Releases[1].RolloutPercentage)
	}
	if got.Releases[0].VersionCodes[0] != "4200" || got.Releases[0].VersionCodes[1] != "4201" {
		t.Fatalf("version codes = %v, want [4200 4201]", got.Releases[0].VersionCodes)
	}
}

func TestEvaluateRolloutMonitorSamplesFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "rollout-monitor-samples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var samples []*rolloutMonitorSample
	if err := json.Unmarshal(body, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 3 {
		t.Fatalf("loaded %d samples, want 3", len(samples))
	}

	got := []rolloutMonitorCheck{
		evaluateRolloutMonitorSample(samples[0], time.Now(), .01, .005, 100),
		evaluateRolloutMonitorSample(samples[1], time.Now(), .01, .005, 100),
		evaluateRolloutMonitorSample(samples[2], time.Now(), .01, .005, 100),
	}
	if got[0].HealthStatus != "healthy" {
		t.Fatalf("baseline health = %q, want healthy", got[0].HealthStatus)
	}
	if got[1].HealthStatus != "degraded" || len(got[1].Breaches) != 1 || got[1].Breaches[0].Metric != "crashRate" {
		t.Fatalf("breach sample = %+v, want crash breach", got[1])
	}
	if got[2].HealthStatus != "unknown" || len(got[2].MissingMetrics) != 1 || got[2].MissingMetrics[0] != "crashRate" {
		t.Fatalf("missing-data sample = %+v, want unknown crash rate", got[2])
	}
}

func TestAggregateRolloutMetricFiltersToReleaseVersionsFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "rollout-metric-rows.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatal(err)
	}

	crashRate, err := aggregateRolloutMetric(rows, "crashRate", false, []int64{4200})
	if err != nil {
		t.Fatal(err)
	}
	if crashRate == nil || *crashRate != .02 {
		t.Fatalf("filtered crash rate = %v, want 0.02", crashRate)
	}
	errorCount, err := aggregateRolloutMetric(rows, "errorReportCount", true, []int64{4200, 4201})
	if err != nil {
		t.Fatal(err)
	}
	if errorCount == nil || *errorCount != 5 {
		t.Fatalf("filtered error count = %v, want 5", errorCount)
	}
	missing, err := aggregateRolloutMetric(rows, "crashRate", false, []int64{5000})
	if err != nil {
		t.Fatal(err)
	}
	if missing != nil {
		t.Fatalf("unmatched version code metrics = %v, want no data", *missing)
	}
}

func TestFetchAllRolloutMetricPages(t *testing.T) {
	rows := []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow{
		{AggregationPeriod: "DAILY"},
		{AggregationPeriod: "DAILY"},
	}
	var tokens []string
	got, err := fetchAllRolloutMetricPages(func(token string) (rolloutMetricPage, error) {
		tokens = append(tokens, token)
		if token == "" {
			return rolloutMetricPage{rows: rows[:1], nextToken: "next"}, nil
		}
		return rolloutMetricPage{rows: rows[1:]}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(tokens) != 2 || tokens[0] != "" || tokens[1] != "next" {
		t.Fatalf("page fetch result rows=%d tokens=%v, want 2 rows and [empty next]", len(got), tokens)
	}

	_, err = fetchAllRolloutMetricPages(func(token string) (rolloutMetricPage, error) {
		return rolloutMetricPage{nextToken: "same"}, nil
	})
	if err == nil {
		t.Fatal("expected repeated page token to fail")
	}
}

func TestMonitorRolloutCmd_RunUsesFixtureReader(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "rollout-monitor-samples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var samples []*rolloutMonitorSample
	if err := json.Unmarshal(body, &samples); err != nil {
		t.Fatal(err)
	}
	previousFactory := rolloutMonitorReaderFactoryForRun
	rolloutMonitorReaderFactoryForRun = func(context.Context, *Globals) (rolloutMonitorReader, error) {
		return &fixtureRolloutMonitorReader{samples: samples[1:2]}, nil
	}
	t.Cleanup(func() { rolloutMonitorReaderFactoryForRun = previousFactory })

	body = []byte(captureValidateStdout(t, func() error {
		return (&MonitorRolloutCmd{
			Track:          "production",
			CrashThreshold: .01,
			AnrThreshold:   .005,
			ErrorThreshold: 100,
			Format:         "json",
		}).Run(&Globals{Package: "com.example.app", Output: "json"})
	}))
	var root map[string]interface{}
	if err := json.Unmarshal(body, &root); err != nil {
		t.Fatalf("decode monitor output: %v\n%s", err, body)
	}
	data, _ := root["data"].(map[string]interface{})
	if data == nil {
		t.Fatalf("monitor output missing data: %#v", root)
	}
	if data["status"] != "degraded" {
		t.Fatalf("report status = %v, want degraded", data["status"])
	}
	if data["pollCount"] != float64(1) {
		t.Fatalf("poll count = %v, want one fixture sample", data["pollCount"])
	}
	if data["dataScope"] == "" {
		t.Fatal("report must state the vitals scope")
	}
}
