### Changed

- `ParseDuration`, and thereby reading an MPD, accepts years and months in durations, such as
  `P0Y0M0DT0H0M4S`. As in DASH-IF IOP v4.3, a month is 30 days and a year is 12 months.

### Fixed

- `ParseDuration` returns an error for a duration that does not fit in `time.Duration` (about 292 years),
  such as `P200000D`, instead of a wrong value.
