package mpd

import (
	"math"
	"strconv"
	"time"

	"github.com/Eyevinn/dash-mpd/xml"
)

// ParseDurationError for parsing xs:Duration string
type ParseDurationError struct {
	msg string
}

func (p ParseDurationError) Error() string {
	return p.msg
}

func newParseDurationError(msg string) ParseDurationError {
	return ParseDurationError{msg: msg}
}

// This file is essentially a copy of https://github.com/zencoder/go-dash/blob/master/mpd/duration.go,
// adopted to work with the patched XML parser.
// Another change is that rendered times ending with 0S or 0M0S have that part removed.
// Copyright BrightCove Inc under Apache v2 License.

// Duration is an alias of time.Duration and has nano-second precision from Epoch start.
//
// XML marshaling methods need Duration to be included as a pointer in XML.
type Duration time.Duration

func (d *Duration) MarshalXMLAttr(name xml.Name) (xml.Attr, error) {
	if d == nil {
		return xml.Attr{}, nil
	}
	return xml.Attr{Name: name, Value: d.String()}, nil
}

// UnmarshalXMLAttr parses an xs:duration, which may have whitespace around it.
func (d *Duration) UnmarshalXMLAttr(attr xml.Attr) error {
	dur, err := ParseDuration(trimXMLSpace(attr.Value))
	if err != nil {
		return err
	}
	*d = Duration(dur)
	return nil
}

// String renders a Duration in XML Duration Data Type format.
//
// It handles negative durations, although they should not occur.
// The highest output unit is hours (H).
// There is never more than 3 decimals to the seconds.
func (d *Duration) String() string {
	// Largest time is 2540400h10m10.000s
	var buf [32]byte
	w := len(buf)

	u := uint64(*d)
	if u == 0 {
		return "PT0S"
	}
	neg := *d < 0
	if neg {
		u = -u
	}

	s := u / uint64(time.Second)
	ns := u - s*uint64(time.Second)
	ms := uint64(math.Round(float64(ns) * 1.0e-6))

	w--
	buf[w] = 'S' // End with Seconds

	switch {
	case s == 0 && ms == 0:
		// Time smaller than ms, return higher precision
		w, u = fmtFrac(buf[:w], u, 9)
		w = fmtInt(buf[:w], u)
	case s == 0:
		// Time smaller than 1s, return ms
		w, _ = fmtFrac(buf[:w], ms, 3)
		w--
		buf[w] = '0'
	default:
		// Time larger than 1s, return s and potentially ms
		u = 1000*s + ms
		w, u = fmtFrac(buf[:w], u, 3)
		// u is now integer seconds
		w = fmtInt(buf[:w], u%60)
		u /= 60
		if string(buf[w:]) == "0S" {
			w = len(buf) // Reset
		}

		// u is now integer minutes
		if u > 0 {
			w--
			buf[w] = 'M'
			w = fmtInt(buf[:w], u%60)
			u /= 60
			if string(buf[w:]) == "0M" {
				w = len(buf) // Reset
			}

			// u is now integer hours
			// Stop at hours because days can be different lengths.
			if u > 0 {
				w--
				buf[w] = 'H'
				w = fmtInt(buf[:w], u)
			}
		}
	}

	w--
	buf[w] = 'T'
	w--
	buf[w] = 'P'
	if neg {
		w--
		buf[w] = '-'
	}

	return string(buf[w:])
}

// fmtFrac formats the fraction of v/10**prec (e.g., ".12345") into the
// tail of buf, omitting trailing zeros.  it omits the decimal
// point too when the fraction is 0.  It returns the index where the
// output bytes begin and the value v/10**prec.
func fmtFrac(buf []byte, v uint64, prec int) (nw int, nv uint64) {
	// Omit trailing zeros up to and including decimal point.
	w := len(buf)
	print := false
	for range prec {
		digit := v % 10
		print = print || digit != 0
		if print {
			w--
			buf[w] = byte(digit) + '0'
		}
		v /= 10
	}
	if print {
		w--
		buf[w] = '.'
	}
	return w, v
}

// fmtInt formats v into the tail of buf.
// It returns the index where the output begins.
func fmtInt(buf []byte, v uint64) int {
	w := len(buf)
	if v == 0 {
		w--
		buf[w] = '0'
	} else {
		for v > 0 {
			w--
			buf[w] = byte(v%10) + '0'
			v /= 10
		}
	}
	return w
}

// Lengths of the xs:duration units that time has no constants for. The lengths of months and years
// are the ones in DASH-IF IOP v4.3, clause 3.2.7.4.
const (
	day   = 24 * time.Hour
	month = 30 * day
	year  = 12 * month
)

const (
	durationFormatMsg   = "duration must be in the format: P[nY][nM][nD][T[nH][nM][nS]]"
	durationTooLargeMsg = "duration is too large"
)

// durationUnit returns the position of a unit in an xs:duration, counted from 1, and its length.
// M is months before the T and minutes after it, and D is accepted on both sides of it.
// The position is 0 if the unit is not allowed.
func durationUnit(unit byte, afterT bool) (pos int, length time.Duration) {
	switch {
	case unit == 'Y' && !afterT:
		return 1, year
	case unit == 'M' && !afterT:
		return 2, month
	case unit == 'D':
		return 3, day
	case unit == 'H' && afterT:
		return 4, time.Hour
	case unit == 'M' && afterT:
		return 5, time.Minute
	case unit == 'S' && afterT:
		return 6, time.Second
	}
	return 0, 0
}

// ParseDuration parses an xsd Duration string and returns corresponding time.Duration.
//
// Years and months have no exact length, so they are converted as in DASH-IF IOP v4.3,
// clause 3.2.7.4: a month is 30 days and a year is 12 months, which is 360 days.
// That clause also says that MPDs shall not use these units.
//
// Negative durations, and durations that do not fit in a time.Duration (about 292 years),
// give an error.
func ParseDuration(str string) (time.Duration, error) {
	if len(str) < 3 {
		return 0, newParseDurationError("at least one number and designator are required")
	}
	if str[0] == '-' {
		return 0, newParseDurationError("duration cannot be negative")
	}
	if str[0] != 'P' {
		return 0, newParseDurationError(durationFormatMsg)
	}

	var (
		total   time.Duration
		i       = 1 // cursor, positioned just after 'P'
		afterT  = false
		lastPos = 0 // position of the last unit read, 0 if none
	)

	// add adds n units to total and reports whether the result fits in a time.Duration.
	add := func(n uint64, unit time.Duration) bool {
		if n > uint64((math.MaxInt64-total)/unit) {
			return false
		}
		total += time.Duration(n) * unit
		return true
	}

	for i < len(str) {
		c := str[i]
		if c == 'T' {
			if afterT {
				return 0, newParseDurationError(durationFormatMsg)
			}
			afterT = true
			i++
			continue
		}
		if c == '-' {
			return 0, newParseDurationError("duration cannot be negative")
		}
		// Must now read digits (and maybe '.', only if looking for S).
		start := i
		sawDot := false
		for i < len(str) {
			b := str[i]
			if b >= '0' && b <= '9' {
				i++
				continue
			}
			if b == '.' && !sawDot {
				sawDot = true
				i++
				continue
			}
			break
		}
		if i == start {
			return 0, newParseDurationError(durationFormatMsg)
		}
		if i == len(str) {
			return 0, newParseDurationError(durationFormatMsg)
		}
		unit := str[i]
		i++
		pos, length := durationUnit(unit, afterT)
		if pos <= lastPos { // Not allowed here, repeated or in the wrong order
			return 0, newParseDurationError(durationFormatMsg)
		}
		if sawDot && unit != 'S' {
			return 0, newParseDurationError(durationFormatMsg)
		}
		lastPos = pos

		numStr := str[start : i-1] // digits (and maybe '.') without the unit letter

		if unit == 'S' {
			f, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, newParseDurationError("error parsing Seconds")
			}
			ns := f * float64(time.Second)
			// float64(math.MaxInt64) is rounded up to 1<<63, which does not fit in an int64.
			if ns >= math.MaxInt64 || !add(uint64(ns), time.Nanosecond) {
				return 0, newParseDurationError(durationTooLargeMsg)
			}
			continue
		}

		// numStr has only digits, so the only possible error is that the number is out of range.
		n, err := strconv.ParseUint(numStr, 10, 64)
		if err != nil || !add(n, length) {
			return 0, newParseDurationError(durationTooLargeMsg)
		}
	}
	if lastPos == 0 {
		return 0, newParseDurationError("at least one number and designator are required")
	}
	return total, nil
}

// Seconds returns the duration as a floating point number of seconds.
func (d *Duration) Seconds() float64 {
	return float64(*d) / float64(time.Second)
}
