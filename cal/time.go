package cal

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/civil"
	"github.com/invopop/jsonschema"
)

// maxOffset is the largest UTC offset allowed by RFC 3339, in minutes.
const maxOffset = 14 * 60

// Time represents a simple time of day without a date component, with an
// optional offset from UTC.
type Time struct {
	civil.Time
	offset    int // minutes east of UTC
	hasOffset bool
}

// NewTime provides a pointer to a new time instance.
func NewTime(hour, minute, second int) *Time {
	t := MakeTime(hour, minute, second)
	return &t
}

// MakeTime provides a new time instance.
func MakeTime(hour, minute, second int) Time {
	return Time{
		Time: civil.Time{
			Hour:   hour,
			Minute: minute,
			Second: second,
		},
	}
}

// TimeNow generates a new time instance for now.
func TimeNow() Time {
	return TimeNowIn(time.UTC)
}

// TimeNowIn provides the current time of the day in the provided
// location.
func TimeNowIn(loc *time.Location) Time {
	t := time.Now().In(loc)
	ct := civil.TimeOf(t)
	ct.Nanosecond = 0 // ignore nanoseconds
	return Time{Time: ct}
}

// WithOffset returns a copy of the time with the given offset from UTC,
// in minutes east of UTC.
func (t Time) WithOffset(minutes int) Time {
	t.offset = minutes
	t.hasOffset = true
	return t
}

// Offset returns the offset from UTC in minutes east of UTC, and whether
// one is set.
func (t Time) Offset() (int, bool) {
	return t.offset, t.hasOffset
}

// IsZero returns true if the time is the zero value (00:00:00) without
// an offset. This is used by the `omitzero` JSON tag to determine if the
// time should be omitted from JSON output.
func (t Time) IsZero() bool {
	return !t.hasOffset && t.Time.IsZero()
}

// String returns the time in ISO format, followed by the offset if set,
// like 13:45:30 or 13:45:30+01:00. A zero offset is written as Z.
func (t Time) String() string {
	s := t.Time.String()
	if !t.hasOffset {
		return s
	}
	if t.offset == 0 {
		return s + "Z"
	}
	sign := '+'
	m := t.offset
	if m < 0 {
		sign = '-'
		m = -m
	}
	return fmt.Sprintf("%s%c%02d:%02d", s, sign, m/60, m%60)
}

// MarshalJSON outputs the time as a JSON string.
func (t Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

// UnmarshalJSON is used to parse a time from json and ensures that
// we can handle invalid data reasonably.
func (t *Time) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*t = Time{}
		return nil
	}
	s, offset, hasOffset, err := splitOffset(s)
	if err != nil {
		return err
	}
	dt, err := civil.ParseTime(s)
	if err != nil {
		return err
	}
	*t = Time{Time: dt, offset: offset, hasOffset: hasOffset}
	return nil
}

// splitOffset removes a trailing "Z" or "±HH:MM" offset from the time,
// returning the offset in minutes.
func splitOffset(s string) (string, int, bool, error) {
	if rest, ok := strings.CutSuffix(s, "Z"); ok {
		return rest, 0, true, nil
	}
	n := len(s)
	if n < 6 || (s[n-6] != '+' && s[n-6] != '-') {
		return s, 0, false, nil
	}
	h, errH := strconv.Atoi(s[n-5 : n-3])
	m, errM := strconv.Atoi(s[n-2:])
	if errH != nil || errM != nil || s[n-3] != ':' || m > 59 {
		return "", 0, false, fmt.Errorf("invalid time offset %q", s[n-6:])
	}
	offset := h*60 + m
	if offset > maxOffset {
		return "", 0, false, fmt.Errorf("time offset %q out of range", s[n-6:])
	}
	if s[n-6] == '-' {
		offset = -offset
	}
	return s[:n-6], offset, true, nil
}

// JSONSchema returns a custom json schema for the current hour, minute,
// and seconds of the day.
func (Time) JSONSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:        "string",
		Title:       "Time",
		Pattern:     `^([0-1][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](Z|[+-]((0[0-9]|1[0-3]):[0-5][0-9]|14:00))?$`,
		Description: "Civil time in simplified ISO format, like 13:45:30, with an optional offset from UTC, like 13:45:30Z or 13:45:30+01:00",
	}
}
