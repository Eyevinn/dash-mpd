package mpd

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// This file is essentially a copy of https://github.com/zencoder/go-dash/blob/master/mpd/duration_test.go
// Copyright BrightCove Inc under Apache v2 License.

func TestDuration(t *testing.T) {
	in := map[string]string{
		"60m":   "PT1H",
		"1800s": "PT30M",
		"0s":    "PT0S",
		"6m16s": "PT6M16S",
		"1.97s": "PT1.97S",
	}
	for ins, ex := range in {
		timeDur, err := time.ParseDuration(ins)
		require.NoError(t, err)
		dur := Duration(timeDur)
		require.Equal(t, ex, dur.String())
	}
}

func TestParseDuration(t *testing.T) {
	in := map[string]float64{
		"PT0S":          0,
		"PT1M":          60,
		"PT2H":          7200,
		"PT6M16S":       376,
		"PT1.97S":       1.97,
		"PT1H2M3.456S":  3723.456,
		"P1DT2H":        (26 * time.Hour).Seconds(),
		"PT20M":         (20 * time.Minute).Seconds(),
		"PT1M30.5S":     (time.Minute + 30*time.Second + 500*time.Millisecond).Seconds(),
		"PT1004199059S": (1004199059 * time.Second).Seconds(),
		"P20M":          (600 * 24 * time.Hour).Seconds(),  // A month is 30 days
		"P20Y":          (7200 * 24 * time.Hour).Seconds(), // A year is 12 months
	}
	for ins, ex := range in {
		act, err := ParseDuration(ins)
		require.NoError(t, err, ins)
		require.Equal(t, ex, act.Seconds(), ins)
	}
}

func TestParseBadDurations(t *testing.T) {
	in := map[string]string{
		"P15.5D": `duration must be in the format: P[nY][nM][nD][T[nH][nM][nS]]`, // Only seconds can be expressed as a decimal
		"P2H":    `duration must be in the format: P[nY][nM][nD][T[nH][nM][nS]]`, // "T" must be present to separate days and hours
		"2DT1H":  `duration must be in the format: P[nY][nM][nD][T[nH][nM][nS]]`, // "P" must always be present
		"PT2M1H": `duration must be in the format: P[nY][nM][nD][T[nH][nM][nS]]`, // Hours must appear before Minutes
		"P":      `at least one number and designator are required`,              // At least one number and designator are required
		"-P20H":  `duration cannot be negative`,                                  // Negative duration doesn't make sense
	}
	for ins, msg := range in {
		_, err := ParseDuration(ins)
		require.EqualError(t, err, msg, fmt.Sprintf("Expected an error for: %s", ins))
	}
}

func TestParseDurationExtended(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		cases := []struct {
			input    string
			expected float64
		}{
			{"PT0S", 0},
			{"P1D", (24 * time.Hour).Seconds()},
			{"PT1H", time.Hour.Seconds()},
			{"PT1M", time.Minute.Seconds()},
			{"PT1S", time.Second.Seconds()},
			{"PT0.5S", 0.5},
			{"P1DT2H3M4.5S", (24*time.Hour + 2*time.Hour + 3*time.Minute + 4*time.Second + 500*time.Millisecond).Seconds()},
		}
		for _, tc := range cases {
			act, err := ParseDuration(tc.input)
			require.NoError(t, err, tc.input)
			require.InDelta(t, tc.expected, act.Seconds(), 1e-9, tc.input)
		}
	})

	t.Run("error cases", func(t *testing.T) {
		cases := []string{
			"",
			"P",
			"PT",
			"PT1.5M", // decimal not on S
			"P1H",    // H before T
			"P-1D",   // negative value inside
			"P1D2H",  // H before T (no T separator)
			"PT1Y",   // Y after T
			"PT1D",   // D after T
			"PT1D2H", // D after T
			"P1.5Y",  // decimal not on S
			"P1.5M",  // decimal not on S
			"P1M1Y",  // order: M before Y not valid
			"P1D1M",  // order: D before months not valid
			"P1D1Y",  // order: D before Y not valid
			"P1M1M",  // duplicate M before T
			"PT1M1M", // duplicate M after T
			"P1W",    // unknown unit
			"P1S1H",  // order: S before H not valid
			"P1D1D",  // duplicate D
		}
		for _, tc := range cases {
			_, err := ParseDuration(tc)
			require.Error(t, err, "expected error for: %s", tc)
		}
	})
}

func TestParseDurationYearsAndMonths(t *testing.T) {
	const day = 24 * time.Hour
	cases := []struct {
		input    string
		expected time.Duration
		output   string
	}{
		{"P0Y0M0DT0H0M4S", 4 * time.Second, "PT4S"},
		{"P0Y0DT4S", 4 * time.Second, "PT4S"},
		{"P0Y", 0, "PT0S"},
		{"P1M", 30 * day, "PT720H"},
		{"P1Y", 360 * day, "PT8640H"},
		{"P12M", 360 * day, "PT8640H"},
		{"P1MT1M", 30*day + time.Minute, "PT720H1M"},
		{"P1Y2M3DT4H5M6.7S", 423*day + 4*time.Hour + 5*time.Minute + 6700*time.Millisecond, "PT10156H5M6.7S"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			act, err := ParseDuration(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, act)
			dur := Duration(act)
			require.Equal(t, tc.output, dur.String())
		})
	}
}

// The largest time.Duration is 106751 days, 23 hours, 47 minutes and 16.854775807 seconds.
func TestParseDurationLimits(t *testing.T) {
	const day = 24 * time.Hour
	valid := map[string]time.Duration{
		"P296Y":              296 * 360 * day,
		"P3558M":             3558 * 30 * day,
		"P106751D":           106751 * day,
		"P106751DT23H47M16S": 106751*day + 23*time.Hour + 47*time.Minute + 16*time.Second,
		"PT2562047H":         2562047 * time.Hour,
		"PT9223372036S":      9223372036 * time.Second,
	}
	for ins, ex := range valid {
		act, err := ParseDuration(ins)
		require.NoError(t, err, ins)
		require.Equal(t, ex, act, ins)
	}

	tooLarge := []string{
		"P297Y",
		"P3559M",
		"P106752D",
		"P200000D",
		"P106751DT24H",
		"P106751DT23H48M",
		"P106751DT23H47M17S",
		"PT2562048H",
		"PT153722868M",
		"PT9223372037S",
		"P99999999999999999999D",
	}
	for _, ins := range tooLarge {
		_, err := ParseDuration(ins)
		require.EqualError(t, err, "duration is too large", ins)
	}
}

func TestUnMarshalReMarshalDuration(t *testing.T) {
	cases := []string{
		"PT0.0002S",
		"PT0.334S",
		"PT2.002S",
		"PT2S",
		"PT1M",
		"PT0S",
	}

	for _, dur := range cases {
		timeDur, err := ParseDuration(dur)
		require.NoError(t, err)

		tDur := Duration(timeDur)
		outDur := tDur.String()
		require.Equal(t, dur, outDur)
	}
}
