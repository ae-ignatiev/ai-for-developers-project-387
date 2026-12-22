package domain

import (
	"errors"
	"sort"
	"time"
)

// ErrInvalidDate reports a date that is not a canonical YYYY-MM-DD calendar date.
var ErrInvalidDate = errors.New("invalid date")

// MinuteInterval is a local-time interval on one Owner-local date, expressed as
// minutes from that date's 00:00. End is exclusive and may be 1440 for 24:00.
type MinuteInterval struct {
	Start int
	End   int
}

// StopSlot blocks new bookings on one Owner-local date.
type StopSlot struct {
	Date string
	MinuteInterval
}

// TimeInterval is a half-open real-time interval [Start, End).
type TimeInterval struct {
	Start time.Time
	End   time.Time
}

// AvailabilityRules is the immutable Owner schedule interpreted by the single
// availability predicate. WorkingHours is indexed by time.Weekday.
type AvailabilityRules struct {
	Location          *time.Location
	BookingWindowDays int
	StartGridMinutes  int
	WorkingHours      [7][]MinuteInterval
	StopSlots         []StopSlot
}

// AvailabilityQuery supplies one availability read or create check: the same
// rules, current instant, offered Invitation durations, and busy intervals.
type AvailabilityQuery struct {
	Rules            AvailabilityRules
	Now              time.Time
	OfferedDurations []int
	Busy             []TimeInterval
}

// AvailableStarts returns every free start for the requested Owner-local date
// and offered duration, ordered by real instant. A well-formed date outside the
// booking window or a duration with no candidates yields an empty result, not
// an error. An unoffered duration is a validation failure for /durationMinutes.
func AvailableStarts(query AvailabilityQuery, date string, durationMinutes int) ([]time.Time, error) {
	dateUTC, err := parseLocalDate(date)
	if err != nil {
		return nil, err
	}
	if !OffersDuration(query.OfferedDurations, durationMinutes) {
		return nil, &ValidationError{Fields: []FieldError{{Path: "/durationMinutes", Code: FieldNotAllowed}}}
	}
	context := newAvailabilityContext(query)
	if !context.valid {
		return []time.Time{}, nil
	}
	todayUTC := context.todayUTC()
	dayOffset := int(dateUTC.Sub(todayUTC) / (24 * time.Hour))
	if dayOffset < 0 || dayOffset >= context.rules.BookingWindowDays {
		return []time.Time{}, nil
	}

	starts := make([]time.Time, 0)
	for minute := 0; minute < 1440; minute += context.rules.StartGridMinutes {
		wall := dateUTC.Add(time.Duration(minute) * time.Minute)
		for _, candidate := range resolveLocalExact(wall, context.rules.Location) {
			if context.isAvailable(candidate, durationMinutes) {
				starts = append(starts, candidate.In(context.rules.Location))
			}
		}
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].Before(starts[j]) })
	deduplicated := starts[:0]
	for _, start := range starts {
		if len(deduplicated) > 0 && deduplicated[len(deduplicated)-1].Equal(start) {
			continue
		}
		deduplicated = append(deduplicated, start)
	}
	return deduplicated, nil
}

// PublicAvailability is one public free-starts read for an Invitation. Starts
// carries only free public starts in the Owner time zone; no busy details.
type PublicAvailability struct {
	Revision        int
	Date            string
	DurationMinutes int
	Starts          []time.Time
}

// IsAvailable applies the shared booking predicate to one candidate Meeting.
// It never reveals why a candidate is unavailable beyond the boolean result.
func IsAvailable(query AvailabilityQuery, start time.Time, durationMinutes int) bool {
	return newAvailabilityContext(query).isAvailable(start, durationMinutes)
}

type availabilityContext struct {
	rules       AvailabilityRules
	now         time.Time
	valid       bool
	windowStart time.Time
	windowEnd   time.Time
	working     []TimeInterval
	stops       []TimeInterval
	busy        []TimeInterval
	offered     map[int]bool
}

func newAvailabilityContext(query AvailabilityQuery) *availabilityContext {
	context := &availabilityContext{rules: query.Rules, now: query.Now, offered: map[int]bool{}}
	rules := query.Rules
	if rules.Location == nil || rules.BookingWindowDays <= 0 || rules.StartGridMinutes <= 0 || 1440%rules.StartGridMinutes != 0 {
		return context
	}
	context.valid = true
	for _, duration := range query.OfferedDurations {
		context.offered[duration] = true
	}
	context.windowStart = localDateStart(context.todayUTC(), rules.Location)
	context.windowEnd = localDateStart(context.todayUTC().AddDate(0, 0, rules.BookingWindowDays), rules.Location)

	for offset := 0; offset < rules.BookingWindowDays; offset++ {
		dateUTC := context.todayUTC().AddDate(0, 0, offset)
		for _, interval := range rules.WorkingHours[dateUTC.Weekday()] {
			context.working = append(context.working, localIntervalInstances(dateUTC, interval, rules.Location)...)
		}
	}
	context.working = mergeIntervals(context.working)

	for _, stop := range rules.StopSlots {
		dateUTC, err := parseLocalDate(stop.Date)
		if err != nil {
			continue
		}
		context.stops = append(context.stops, localIntervalInstances(dateUTC, stop.MinuteInterval, rules.Location)...)
	}
	context.stops = mergeIntervals(context.stops)

	context.busy = mergeIntervals(append([]TimeInterval(nil), query.Busy...))
	return context
}

func (context *availabilityContext) todayUTC() time.Time {
	localNow := context.now.In(context.rules.Location)
	return time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)
}

func (context *availabilityContext) isAvailable(start time.Time, durationMinutes int) bool {
	if !context.valid || durationMinutes <= 0 || durationMinutes%context.rules.StartGridMinutes != 0 {
		return false
	}
	if !context.offered[durationMinutes] {
		return false
	}
	if !start.After(context.now) {
		return false
	}
	localStart := start.In(context.rules.Location)
	if localStart.Second() != 0 || localStart.Nanosecond() != 0 {
		return false
	}
	minuteOfDay := localStart.Hour()*60 + localStart.Minute()
	if minuteOfDay%context.rules.StartGridMinutes != 0 {
		return false
	}
	// Compare in minutes before converting to time.Duration, which can overflow
	// for a valid offered duration much longer than the booking window.
	remainingMinutes := context.windowEnd.Sub(start) / time.Minute
	if start.Before(context.windowStart) || int64(durationMinutes) > int64(remainingMinutes) {
		return false
	}
	end := start.Add(time.Duration(durationMinutes) * time.Minute)
	if !containsInterval(context.working, start, end) {
		return false
	}
	if overlapsAny(context.stops, start, end) || overlapsAny(context.busy, start, end) {
		return false
	}
	return true
}

// OffersDuration reports whether durationMinutes is among the Invitation's
// offered durations.
func OffersDuration(offered []int, durationMinutes int) bool {
	for _, duration := range offered {
		if duration == durationMinutes {
			return true
		}
	}
	return false
}

func containsInterval(intervals []TimeInterval, start, end time.Time) bool {
	for _, interval := range intervals {
		if !start.Before(interval.Start) && !end.After(interval.End) {
			return true
		}
		if interval.Start.After(end) {
			return false
		}
	}
	return false
}

func overlapsAny(intervals []TimeInterval, start, end time.Time) bool {
	for _, interval := range intervals {
		if start.Before(interval.End) && interval.Start.Before(end) {
			return true
		}
		if interval.Start.After(end) {
			return false
		}
	}
	return false
}

func mergeIntervals(intervals []TimeInterval) []TimeInterval {
	if len(intervals) == 0 {
		return []TimeInterval{}
	}
	sorted := append([]TimeInterval(nil), intervals...)
	sort.Slice(sorted, func(i, j int) bool {
		if !sorted[i].Start.Equal(sorted[j].Start) {
			return sorted[i].Start.Before(sorted[j].Start)
		}
		return sorted[i].End.Before(sorted[j].End)
	})
	merged := make([]TimeInterval, 0, len(sorted))
	for _, interval := range sorted {
		if len(merged) == 0 || interval.Start.After(merged[len(merged)-1].End) {
			merged = append(merged, interval)
			continue
		}
		if interval.End.After(merged[len(merged)-1].End) {
			merged[len(merged)-1].End = interval.End
		}
	}
	return merged
}

// localDateStart returns the first real instant whose Owner-local date equals
// the given UTC-midnight date. A nonexistent local midnight resolves to the
// first real instant after the gap; a repeated midnight keeps the earlier one.
func localDateStart(dateUTC time.Time, location *time.Location) time.Time {
	return boundaryAtOrAfter(dateUTC, location)
}

// localIntervalInstances maps one local daily interval onto every real
// [start,end) interval whose local wall time lies inside it. DST gaps drop the
// nonexistent part and repeated hours produce both occurrences.
func localIntervalInstances(dateUTC time.Time, interval MinuteInterval, location *time.Location) []TimeInterval {
	if interval.Start < 0 || interval.Start >= interval.End || interval.End > 1440 {
		return nil
	}
	dayStart := localDateStart(dateUTC, location)
	dayEnd := localDateStart(dateUTC.AddDate(0, 0, 1), location)
	nominalStart := dateUTC.Add(time.Duration(interval.Start) * time.Minute)
	nominalEnd := dateUTC.Add(time.Duration(interval.End) * time.Minute)

	instances := make([]TimeInterval, 0, 2)
	current := dayStart
	for current.Before(dayEnd) {
		zoned := current.In(location)
		_, zoneEnd := zoned.ZoneBounds()
		segmentEnd := zoneEnd
		if zoneEnd.IsZero() || zoneEnd.After(dayEnd) {
			segmentEnd = dayEnd
		}
		_, offset := zoned.Zone()
		shift := time.Duration(offset) * time.Second
		start := maxTime(current, nominalStart.Add(-shift))
		end := minTime(segmentEnd, nominalEnd.Add(-shift))
		if start.Before(end) {
			instances = append(instances, TimeInterval{Start: start, End: end})
		}
		if !segmentEnd.After(current) {
			break
		}
		current = segmentEnd
	}
	return instances
}

// resolveLocalExact returns every real instant whose Owner-local wall time
// equals the naive UTC-encoded nominal time: zero for a DST gap, one normally,
// two for a repeated local time.
func resolveLocalExact(nominal time.Time, location *time.Location) []time.Time {
	candidates := make([]time.Time, 0, 2)
	seen := map[int64]bool{}
	for _, offset := range zoneOffsetsAround(nominal, location) {
		candidate := nominal.Add(-time.Duration(offset) * time.Second)
		if naiveUTC(candidate.In(location)).Equal(nominal) && !seen[candidate.UnixNano()] {
			seen[candidate.UnixNano()] = true
			candidates = append(candidates, candidate)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Before(candidates[j]) })
	return candidates
}

// boundaryAtOrAfter returns the earliest real instant whose Owner-local wall
// time is at or after the naive UTC-encoded nominal time.
func boundaryAtOrAfter(nominal time.Time, location *time.Location) time.Time {
	var best time.Time
	found := false
	for _, offset := range zoneOffsetsAround(nominal, location) {
		candidate := nominal.Add(-time.Duration(offset) * time.Second)
		if naiveUTC(candidate.In(location)).Before(nominal) {
			continue
		}
		if !found || candidate.Before(best) {
			best = candidate
			found = true
		}
	}
	if !found {
		return time.Date(nominal.Year(), nominal.Month(), nominal.Day(), nominal.Hour(), nominal.Minute(), nominal.Second(), 0, location)
	}
	return best
}

// zoneOffsetsAround collects UTC offsets on both sides of any transition near
// the nominal wall time, so gap and repetition resolution sees each season.
func zoneOffsetsAround(nominal time.Time, location *time.Location) []int {
	approximate := time.Date(nominal.Year(), nominal.Month(), nominal.Day(), nominal.Hour(), nominal.Minute(), nominal.Second(), 0, location)
	offsets := map[int]bool{}
	add := func(moment time.Time) {
		_, offset := moment.Zone()
		offsets[offset] = true
	}
	add(approximate)
	add(approximate.Add(-48 * time.Hour))
	add(approximate.Add(48 * time.Hour))
	zoneStart, zoneEnd := approximate.ZoneBounds()
	if !zoneStart.IsZero() {
		add(zoneStart.Add(-time.Second))
	}
	if !zoneEnd.IsZero() {
		add(zoneEnd)
	}
	result := make([]int, 0, len(offsets))
	for offset := range offsets {
		result = append(result, offset)
	}
	sort.Ints(result)
	return result
}

func naiveUTC(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), value.Hour(), value.Minute(), value.Second(), 0, time.UTC)
}

func parseLocalDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return time.Time{}, ErrInvalidDate
	}
	return parsed, nil
}

func minTime(first, second time.Time) time.Time {
	if first.Before(second) {
		return first
	}
	return second
}

func maxTime(first, second time.Time) time.Time {
	if first.After(second) {
		return first
	}
	return second
}
