package lilrange

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	type testCase struct {
		input    string
		expected *Range
	}
	var invalidInputs []testCase = []testCase{
		// invalid inputs, so we expect nil
		{"0300", nil},
		{"0300-000", nil},
		{"300-000", nil},
		{"-000", nil},
		{"", nil},
		{"-", nil},
		{"-0300", nil},
		{"-0", nil},
		{"0030-0", nil},
	}

	for _, c := range invalidInputs {
		actual, err := Parse(c.input)
		assert.EqualValues(t, c.expected, actual, "input %q", c.input)
		assert.Error(t, err, "input %q", c.input)
	}

	type durationTest struct {
		input    string
		expected time.Duration
	}
	var durationTests []durationTest = []durationTest{
		// valid inputs, and we assert on the durations we compute
		{"0100-0200", 1 * time.Hour},
		{"0000-0002", 2 * time.Minute},
		{"2359-0000", 1 * time.Minute},
		{"2359-0001", 2 * time.Minute},
		{"2259-0001", 62 * time.Minute},
	}

	for _, dt := range durationTests {
		actual, err := Parse(dt.input)
		if err != nil {
			t.Errorf("duration test fail for %q: %v", dt.input, err)
			continue
		}
		assert.EqualValues(t, dt.expected, actual.Duration, "input %q", dt.input)
	}
}

func TestExtractAndValidate(t *testing.T) {
	type testCase struct {
		input    string
		expected []int
	}
	var cases = []testCase{
		// invalid cases
		{"0", []int{-1, -1}},
		{"223", []int{-1, -1}},
		{"2460", []int{-1, -1}},
		{"2460", []int{-1, -1}},
		{"0260", []int{-1, -1}},
		{"9901", []int{-1, -1}},
		{"12.1", []int{-1, -1}},
		{"12:1", []int{-1, -1}},
		{"1:21", []int{-1, -1}},
		{"1:21", []int{-1, -1}},
		{"1/21", []int{-1, -1}},
		// valid cases
		{"2359", []int{23, 59}},
		{"0000", []int{0, 0}},
		{"0001", []int{0, 1}},
		{"1111", []int{11, 11}},
		{"0223", []int{2, 23}},
	}

	for _, c := range cases {
		hr, min, _ := extractAndValidate(c.input)
		assert.EqualValues(t, c.expected, []int{hr, min})
	}
}

func TestCalculateDurationMinutes(t *testing.T) {

	type testCase struct {
		// inputs: startHr, startMin, endHr, endMin
		inputs   []int
		expected int
	}
	var cases = []testCase{
		{[]int{0, 0, 1, 0}, 60},
		{[]int{1, 0, 2, 0}, 60},
		{[]int{23, 0, 1, 0}, 120},
		{[]int{23, 15, 1, 0}, 105},
		{[]int{23, 15, 1, 10}, 115},
	}

	for _, c := range cases {
		dur, _ := CalculateDurationMinutes(c.inputs[0], c.inputs[1],
			c.inputs[2], c.inputs[3])
		assert.EqualValues(t, c.expected, dur)
	}
	// Assert that invalid inputs panic.
	assert.Panics(t, func() { CalculateDurationMinutes(-1, 0, 0, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(25, 0, 0, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 0, 25, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 69, 0, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 0, 0, 69) })
}

// utc builds a UTC instant on 2019-03-10 plus dayOffset days.
func utc(dayOffset, hr, min, sec int) time.Time {
	return time.Date(2019, time.March, 10+dayOffset, hr, min, sec, 0, time.UTC)
}

func TestParseReturnsErrorForInvalidInput(t *testing.T) {
	inputs := []string{
		"", "-", "0300", "0300-000", "300-000", "-0300", "0030-0",
		"0100-0200-0300", // too many components
		"0100--0200",
		" 0100-0200", // no whitespace trimming
		"0100-0200 ",
		"0100 - 0200",
		"0100-0200\n",
		"2400-0000", // hour out of range
		"0000-2400",
		"0060-0100", // minute out of range
		"0100-0160",
		"abcd-0100",
		"0100-abcd",
		"01:00-02:00",
		"+100-0200", // strconv.Atoi would accept a sign
		"0100-+200",
		"0100–0200", // en dash
		"٠١٠٠-0200", // non-ASCII digits
		"0100-０２００", // fullwidth digits
	}
	for _, in := range inputs {
		r, err := Parse(in)
		assert.Nil(t, r, "input %q", in)
		assert.Error(t, err, "input %q", in)
	}
}

func TestParseAt(t *testing.T) {
	type testCase struct {
		name   string
		input  string
		now    time.Time
		start  time.Time
		end    time.Time
		within bool
	}
	est := time.FixedZone("EST", -5*60*60)
	cases := []testCase{
		{"before today's range", "0100-0200", utc(0, 0, 30, 0),
			utc(0, 1, 0, 0), utc(0, 2, 0, 0), false},
		{"inside today's range", "0100-0200", utc(0, 1, 30, 0),
			utc(0, 1, 0, 0), utc(0, 2, 0, 0), true},
		{"after today's range rolls to tomorrow", "0100-0200", utc(0, 2, 30, 0),
			utc(1, 1, 0, 0), utc(1, 2, 0, 0), false},
		{"crosses midnight, now before start", "2300-0100", utc(0, 12, 0, 0),
			utc(0, 23, 0, 0), utc(1, 1, 0, 0), false},
		{"crosses midnight, now inside before midnight", "2300-0100", utc(0, 23, 30, 0),
			utc(0, 23, 0, 0), utc(1, 1, 0, 0), true},
		{"crosses midnight, now after the range ended", "2300-0100", utc(0, 1, 30, 0),
			utc(0, 23, 0, 0), utc(1, 1, 0, 0), false},
		{"whole day minus a minute", "0000-2359", utc(0, 12, 0, 0),
			utc(0, 0, 0, 0), utc(0, 23, 59, 0), true},
		// 20:30 EST on the 10th is 01:30 UTC on the 11th.
		{"now in a non-UTC zone is converted", "0100-0200",
			time.Date(2019, time.March, 10, 20, 30, 0, 0, est),
			utc(1, 1, 0, 0), utc(1, 2, 0, 0), true},
		{"rolls over a year boundary", "0100-0200",
			time.Date(2019, time.December, 31, 3, 0, 0, 0, time.UTC),
			time.Date(2020, time.January, 1, 1, 0, 0, 0, time.UTC),
			time.Date(2020, time.January, 1, 2, 0, 0, 0, time.UTC), false},
		{"crosses midnight into a new year", "2300-0100",
			time.Date(2019, time.December, 31, 23, 30, 0, 0, time.UTC),
			time.Date(2019, time.December, 31, 23, 0, 0, 0, time.UTC),
			time.Date(2020, time.January, 1, 1, 0, 0, 0, time.UTC), true},
		{"rolls over a leap day", "0100-0200",
			time.Date(2020, time.February, 28, 3, 0, 0, 0, time.UTC),
			time.Date(2020, time.February, 29, 1, 0, 0, 0, time.UTC),
			time.Date(2020, time.February, 29, 2, 0, 0, 0, time.UTC), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := parseAt(c.input, c.now)
			if !assert.NoError(t, err) {
				return
			}
			assert.True(t, c.start.Equal(r.Start), "start: want %v, got %v", c.start, r.Start)
			assert.True(t, c.end.Equal(r.End), "end: want %v, got %v", c.end, r.End)
			assert.Equal(t, time.UTC, r.Start.Location())
			assert.Equal(t, time.UTC, r.End.Location())
			assert.Equal(t, r.End.Sub(r.Start), r.Duration)
			assert.Equal(t, c.within, r.Within(c.now))
		})
	}
}

// The README promises that End is in the future. Check that, and that the
// fields agree with each other, for every minute of a day.
func TestParseAtInvariants(t *testing.T) {
	inputs := []string{"0000-0001", "0100-0200", "0000-2359", "1200-1201",
		"2300-0100", "2359-0000", "1200-1159", "0130-0100", "0001-0000"}
	for _, in := range inputs {
		// Second 0 lands exactly on the range's boundaries, second 30 avoids them.
		for i := 0; i < 2*24*60; i++ {
			m, sec := i/2, (i%2)*30
			now := utc(0, m/60, m%60, sec)
			r, err := parseAt(in, now)
			if !assert.NoError(t, err) {
				return
			}
			if !r.End.After(now) {
				t.Errorf("%s at %v: End %v is not in the future", in, now, r.End)
			}
			if r.Duration <= 0 || r.End.Sub(r.Start) != r.Duration {
				t.Errorf("%s at %v: Start %v, End %v, Duration %v disagree",
					in, now, r.Start, r.End, r.Duration)
			}
			if r.End.Sub(now) > 48*time.Hour {
				t.Errorf("%s at %v: End %v is more than two days away", in, now, r.End)
			}
		}
	}
}

// For every minute of a day, Within(now) on a freshly parsed range should
// agree with plain minute-of-day arithmetic on the range string.
func TestWithinAgreesWithClockArithmetic(t *testing.T) {
	type testCase struct {
		input      string
		start, end int // minutes after midnight
	}
	cases := []testCase{
		{"0100-0200", 60, 120},
		{"0000-2359", 0, 1439},
		{"1200-1201", 720, 721},
		{"2300-0100", 1380, 60},
		{"2359-0001", 1439, 1},
		{"1200-0600", 720, 360},
		{"0130-0100", 90, 60},
		{"0001-0000", 1, 0},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			var wrong []string
			// Second 0 lands exactly on the boundaries: the start minute is
			// inside the range and the end minute is outside it.
			for i := 0; i < 2*24*60; i++ {
				m, sec := i/2, (i%2)*30
				now := utc(0, m/60, m%60, sec)
				var expected bool
				if c.start < c.end {
					expected = m >= c.start && m < c.end
				} else {
					expected = m >= c.start || m < c.end
				}
				r, err := parseAt(c.input, now)
				if !assert.NoError(t, err) {
					return
				}
				if r.Within(now) != expected {
					wrong = append(wrong, now.Format("15:04:05"))
				}
			}
			if len(wrong) > 0 {
				t.Errorf("Within is wrong for %d of 2880 instants, from %s to %s",
					len(wrong), wrong[0], wrong[len(wrong)-1])
			}
		})
	}
}

// A range that crosses midnight is still running in the early hours of the
// next day. Parse should hand back the range that started yesterday.
func TestParseAtAfterMidnightInsideCrossingRange(t *testing.T) {
	now := utc(0, 0, 30, 0)
	r, err := parseAt("2300-0100", now)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, r.Within(now), "00:30 should be within 2300-0100")
	assert.True(t, utc(-1, 23, 0, 0).Equal(r.Start), "start: want %v, got %v", utc(-1, 23, 0, 0), r.Start)
	assert.True(t, utc(0, 1, 0, 0).Equal(r.End), "end: want %v, got %v", utc(0, 1, 0, 0), r.End)
}

// An end that is earlier than the start, within the same hour, wraps around
// midnight just like "2300-0100" does.
func TestSameHourWrap(t *testing.T) {
	dur, crosses := CalculateDurationMinutes(1, 30, 1, 0)
	assert.Equal(t, 23*60+30, dur)
	assert.True(t, crosses)

	r, err := parseAt("0130-0100", utc(0, 12, 0, 0))
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 23*time.Hour+30*time.Minute, r.Duration)
	assert.True(t, r.End.After(r.Start), "End %v should be after Start %v", r.End, r.Start)
}

// "0100-0100" can be read as empty or as a full day, so it is rejected.
func TestEqualStartAndEnd(t *testing.T) {
	for _, in := range []string{"0100-0100", "0000-0000", "2359-2359"} {
		r, err := parseAt(in, utc(0, 12, 0, 0))
		assert.Nil(t, r, "input %q", in)
		assert.Error(t, err, "input %q", in)
	}
	dur, crosses := CalculateDurationMinutes(1, 0, 1, 0)
	assert.Equal(t, 0, dur)
	assert.False(t, crosses)
}

func TestCalculateDurationMinutesCrossesMidnight(t *testing.T) {
	type testCase struct {
		inputs   []int
		duration int
		crosses  bool
	}
	cases := []testCase{
		{[]int{0, 0, 0, 1}, 1, false},
		{[]int{0, 0, 23, 59}, 1439, false},
		{[]int{9, 45, 10, 15}, 30, false},
		{[]int{10, 15, 10, 45}, 30, false},
		{[]int{23, 59, 0, 0}, 1, true},
		{[]int{23, 59, 0, 1}, 2, true},
		{[]int{12, 0, 11, 59}, 1439, true},
	}
	for _, c := range cases {
		dur, crosses := CalculateDurationMinutes(c.inputs[0], c.inputs[1],
			c.inputs[2], c.inputs[3])
		assert.Equal(t, c.duration, dur, "inputs %v", c.inputs)
		assert.Equal(t, c.crosses, crosses, "inputs %v", c.inputs)
	}
	assert.Panics(t, func() { CalculateDurationMinutes(0, -1, 0, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 0, -1, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 0, 0, -1) })
	assert.Panics(t, func() { CalculateDurationMinutes(24, 0, 0, 0) })
	assert.Panics(t, func() { CalculateDurationMinutes(0, 60, 0, 0) })
}

func TestNext(t *testing.T) {
	r, err := parseAt("2300-0100", time.Date(2019, time.December, 30, 12, 0, 0, 0, time.UTC))
	if !assert.NoError(t, err) {
		return
	}
	next := r.Next()
	assert.True(t, next.Start.Equal(time.Date(2019, time.December, 31, 23, 0, 0, 0, time.UTC)))
	assert.True(t, next.End.Equal(time.Date(2020, time.January, 1, 1, 0, 0, 0, time.UTC)))
	assert.Equal(t, r.Duration, next.Duration)
	assert.Equal(t, r.repr, next.repr)

	// Next returns a copy and leaves the receiver alone.
	assert.True(t, r.Start.Equal(time.Date(2019, time.December, 30, 23, 0, 0, 0, time.UTC)))

	// Ranges never overlap their successor.
	assert.False(t, next.Start.Before(r.End))

	third := next.Next()
	assert.Equal(t, 48*time.Hour, third.Start.Sub(r.Start))
	assert.Equal(t, 48*time.Hour, third.End.Sub(r.End))
}

func TestWithin(t *testing.T) {
	r, err := parseAt("0100-0200", utc(0, 0, 0, 0))
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, r.Within(utc(0, 1, 0, 1)))
	assert.True(t, r.Within(utc(0, 1, 59, 59)))
	// Start is inclusive, End is exclusive.
	assert.True(t, r.Within(r.Start))
	assert.False(t, r.Within(r.Start.Add(-time.Nanosecond)))
	assert.True(t, r.Within(r.End.Add(-time.Nanosecond)))
	assert.False(t, r.Within(r.End))
	assert.False(t, r.Within(utc(0, 0, 59, 59)))
	assert.False(t, r.Within(utc(0, 2, 0, 1)))
	// Same wall-clock time on other days is outside this range.
	assert.False(t, r.Within(utc(-1, 1, 30, 0)))
	assert.False(t, r.Within(utc(1, 1, 30, 0)))
	assert.True(t, r.Next().Within(utc(1, 1, 30, 0)))
	// The comparison is by instant, so the zone of the argument is irrelevant.
	est := time.FixedZone("EST", -5*60*60)
	assert.True(t, r.Within(time.Date(2019, time.March, 9, 20, 30, 0, 0, est)))
}

// At the exact instant a range ends, Parse moves on to the next one, so that
// End is always in the future.
func TestParseAtExactlyAtBoundaries(t *testing.T) {
	// At the end of a same-day range: tomorrow's range.
	r, err := parseAt("0100-0200", utc(0, 2, 0, 0))
	if assert.NoError(t, err) {
		assert.True(t, utc(1, 1, 0, 0).Equal(r.Start), "start: got %v", r.Start)
		assert.True(t, utc(1, 2, 0, 0).Equal(r.End), "end: got %v", r.End)
		assert.False(t, r.Within(utc(0, 2, 0, 0)))
	}
	// One nanosecond earlier we are still inside today's range.
	r, err = parseAt("0100-0200", utc(0, 2, 0, 0).Add(-time.Nanosecond))
	if assert.NoError(t, err) {
		assert.True(t, utc(0, 1, 0, 0).Equal(r.Start), "start: got %v", r.Start)
		assert.True(t, r.Within(utc(0, 2, 0, 0).Add(-time.Nanosecond)))
	}
	// At the start: inside today's range.
	r, err = parseAt("0100-0200", utc(0, 1, 0, 0))
	if assert.NoError(t, err) {
		assert.True(t, utc(0, 1, 0, 0).Equal(r.Start), "start: got %v", r.Start)
		assert.True(t, r.Within(utc(0, 1, 0, 0)))
	}
	// At the end of a range that began yesterday: tonight's range.
	r, err = parseAt("2300-0100", utc(0, 1, 0, 0))
	if assert.NoError(t, err) {
		assert.True(t, utc(0, 23, 0, 0).Equal(r.Start), "start: got %v", r.Start)
		assert.True(t, utc(1, 1, 0, 0).Equal(r.End), "end: got %v", r.End)
		assert.False(t, r.Within(utc(0, 1, 0, 0)))
	}
	// At midnight inside a crossing range: still yesterday's range.
	r, err = parseAt("2300-0100", utc(0, 0, 0, 0))
	if assert.NoError(t, err) {
		assert.True(t, utc(-1, 23, 0, 0).Equal(r.Start), "start: got %v", r.Start)
		assert.True(t, r.Within(utc(0, 0, 0, 0)))
	}
}
