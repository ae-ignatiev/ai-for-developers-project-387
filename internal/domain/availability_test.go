package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return location
}

func rulesFor(t *testing.T, location *time.Location, workingHours map[time.Weekday][]domain.MinuteInterval) domain.AvailabilityRules {
	rules := domain.AvailabilityRules{
		Location:          location,
		BookingWindowDays: 14,
		StartGridMinutes:  15,
		StopSlots:         []domain.StopSlot{},
	}
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		rules.WorkingHours[weekday] = append([]domain.MinuteInterval(nil), workingHours[weekday]...)
	}
	return rules
}

func allDayIntervals(t *testing.T) map[time.Weekday][]domain.MinuteInterval {
	t.Helper()
	intervals := map[time.Weekday][]domain.MinuteInterval{}
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		intervals[weekday] = []domain.MinuteInterval{{Start: 0, End: 1440}}
	}
	return intervals
}

func defaultWorkIntervals(t *testing.T) map[time.Weekday][]domain.MinuteInterval {
	t.Helper()
	intervals := map[time.Weekday][]domain.MinuteInterval{}
	for weekday := time.Monday; weekday <= time.Friday; weekday++ {
		intervals[weekday] = []domain.MinuteInterval{{Start: 9 * 60, End: 18 * 60}}
	}
	return intervals
}

func queryFor(t *testing.T, rules domain.AvailabilityRules, now time.Time, offered []int, busy ...domain.TimeInterval) domain.AvailabilityQuery {
	t.Helper()
	return domain.AvailabilityQuery{Rules: rules, Now: now, OfferedDurations: offered, Busy: busy}
}

func formatStart(t *testing.T, starts []time.Time) []string {
	t.Helper()
	formatted := make([]string, len(starts))
	for index, start := range starts {
		formatted[index] = start.Format("2006-01-02T15:04:05-07:00")
	}
	return formatted
}

func TestAvailabilityGridAndOfferedDuration(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, moscow)

	unoffered, err := domain.AvailableStarts(queryFor(t, rules, now, []int{60}), "2026-12-15", 45)
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("unoffered duration error = %v, want ValidationError", err)
	}
	if len(validation.Fields) != 1 || validation.Fields[0].Path != "/durationMinutes" {
		t.Fatalf("fields = %+v, want /durationMinutes", validation.Fields)
	}
	if unoffered != nil {
		t.Fatalf("starts = %v, want nil", unoffered)
	}

	starts, err := domain.AvailableStarts(queryFor(t, rules, now, []int{60}), "2026-12-15", 60)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"2026-12-15T09:00:00+03:00",
		"2026-12-15T09:15:00+03:00",
		"2026-12-15T09:30:00+03:00",
		"2026-12-15T09:45:00+03:00",
		"2026-12-15T10:00:00+03:00",
		"2026-12-15T10:15:00+03:00",
		"2026-12-15T10:30:00+03:00",
		"2026-12-15T10:45:00+03:00",
		"2026-12-15T11:00:00+03:00",
		"2026-12-15T11:15:00+03:00",
		"2026-12-15T11:30:00+03:00",
		"2026-12-15T11:45:00+03:00",
		"2026-12-15T12:00:00+03:00",
		"2026-12-15T12:15:00+03:00",
		"2026-12-15T12:30:00+03:00",
		"2026-12-15T12:45:00+03:00",
		"2026-12-15T13:00:00+03:00",
		"2026-12-15T13:15:00+03:00",
		"2026-12-15T13:30:00+03:00",
		"2026-12-15T13:45:00+03:00",
		"2026-12-15T14:00:00+03:00",
		"2026-12-15T14:15:00+03:00",
		"2026-12-15T14:30:00+03:00",
		"2026-12-15T14:45:00+03:00",
		"2026-12-15T15:00:00+03:00",
		"2026-12-15T15:15:00+03:00",
		"2026-12-15T15:30:00+03:00",
		"2026-12-15T15:45:00+03:00",
		"2026-12-15T16:00:00+03:00",
		"2026-12-15T16:15:00+03:00",
		"2026-12-15T16:30:00+03:00",
		"2026-12-15T16:45:00+03:00",
		"2026-12-15T17:00:00+03:00",
	}
	if got := formatStart(t, starts); !reflect.DeepEqual(got, want) {
		t.Fatalf("starts =\n%v\nwant\n%v", got, want)
	}
	for _, start := range starts {
		if start.Location().String() != "Europe/Moscow" {
			t.Fatalf("start location = %v, want Europe/Moscow", start.Location())
		}
	}
}

func TestAvailabilityBookingWindowBoundaries(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, allDayIntervals(t))
	rules.BookingWindowDays = 3
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, moscow)
	offered := []int{60, 120}

	before, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-13", 60)
	if err != nil || len(before) != 0 {
		t.Fatalf("before window starts = %v, err = %v", before, err)
	}
	lastDate, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-16", 60)
	if err != nil {
		t.Fatal(err)
	}
	if got := formatStart(t, lastDate); got[0] != "2026-12-16T00:00:00+03:00" || got[len(got)-1] != "2026-12-16T23:00:00+03:00" {
		t.Fatalf("last in-window date starts = %v", got)
	}
	after, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-17", 60)
	if err != nil || len(after) != 0 {
		t.Fatalf("after window starts = %v, err = %v", after, err)
	}

	// The whole Meeting must fit, not only its start.
	crossingWindow, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-16", 120)
	if err != nil {
		t.Fatal(err)
	}
	gotCrossing := formatStart(t, crossingWindow)
	if gotCrossing[len(gotCrossing)-1] != "2026-12-16T22:00:00+03:00" {
		t.Fatalf("last in-window start = %v, want 22:00", gotCrossing)
	}
	lastStart := time.Date(2026, 12, 16, 23, 0, 0, 0, moscow)
	if domain.IsAvailable(queryFor(t, rules, now, offered), lastStart, 120) {
		t.Fatal("Meeting ending after window must be unavailable")
	}
	fittingStart := time.Date(2026, 12, 16, 22, 0, 0, 0, moscow)
	if !domain.IsAvailable(queryFor(t, rules, now, offered), fittingStart, 120) {
		t.Fatal("Meeting ending exactly at window end must be available")
	}
}

func TestAvailabilityReturnsNoStartsWhenOfferedDurationExceedsWindow(t *testing.T) {
	t.Parallel()
	const duration = 300_000_000
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	rules := rulesFor(t, time.UTC, defaultWorkIntervals(t))
	query := queryFor(t, rules, now, []int{duration})
	starts, err := domain.AvailableStarts(query, "2026-12-15", duration)
	if err != nil || starts == nil || len(starts) != 0 {
		t.Fatalf("got %d starts and %v, want empty availability", len(starts), err)
	}
}

func TestAvailabilityCurrentTime(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	offered := []int{60}
	now := time.Date(2026, 12, 14, 10, 14, 59, 0, moscow)
	query := queryFor(t, rules, now, offered)

	starts, err := domain.AvailableStarts(query, "2026-12-14", 60)
	if err != nil {
		t.Fatal(err)
	}
	got := formatStart(t, starts)
	if got[0] != "2026-12-14T10:15:00+03:00" || got[len(got)-1] != "2026-12-14T17:00:00+03:00" {
		t.Fatalf("today starts = %v", got)
	}

	atNow := time.Date(2026, 12, 14, 10, 14, 59, 0, moscow)
	if domain.IsAvailable(query, atNow, 60) {
		t.Fatal("start equal to now must be unavailable")
	}
	next := time.Date(2026, 12, 14, 10, 15, 0, 0, moscow)
	if !domain.IsAvailable(query, next, 60) {
		t.Fatal("next future grid start must be available")
	}
	past := time.Date(2026, 12, 14, 10, 0, 0, 0, moscow)
	if domain.IsAvailable(query, past, 60) {
		t.Fatal("past start must be unavailable")
	}
}

func TestAvailabilityDefaultWorkingSchedule(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	offered := []int{60}
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, moscow)
	query := queryFor(t, rules, now, offered)

	weekend, err := domain.AvailableStarts(query, "2026-12-19", 60)
	if err != nil || len(weekend) != 0 {
		t.Fatalf("weekend starts = %v, err = %v", weekend, err)
	}
	monday, err := domain.AvailableStarts(query, "2026-12-21", 60)
	if err != nil {
		t.Fatal(err)
	}
	got := formatStart(t, monday)
	if got[0] != "2026-12-21T09:00:00+03:00" || got[len(got)-1] != "2026-12-21T17:00:00+03:00" {
		t.Fatalf("monday starts = %v", got)
	}
	if domain.IsAvailable(query, time.Date(2026, 12, 21, 17, 15, 0, 0, moscow), 60) {
		t.Fatal("17:15 + 60 minutes crosses 18:00 working end")
	}
}

func TestAvailabilityContinuousWorkingCoverage(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	touching := map[time.Weekday][]domain.MinuteInterval{}
	for weekday := time.Monday; weekday <= time.Friday; weekday++ {
		touching[weekday] = []domain.MinuteInterval{
			{Start: 9 * 60, End: 12 * 60},
			{Start: 12 * 60, End: 18 * 60},
		}
	}
	touchingRules := rulesFor(t, moscow, touching)
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, moscow)
	offered := []int{60}
	touchingQuery := queryFor(t, touchingRules, now, offered)
	acrossBoundary := time.Date(2026, 12, 15, 11, 30, 0, 0, moscow)
	if !domain.IsAvailable(touchingQuery, acrossBoundary, 60) {
		t.Fatal("Meeting across touching working intervals must be available")
	}

	brutus := rulesFor(t, moscow, map[time.Weekday][]domain.MinuteInterval{})
	for weekday := time.Monday; weekday <= time.Friday; weekday++ {
		brutus.WorkingHours[weekday] = []domain.MinuteInterval{
			{Start: 9 * 60, End: 12 * 60},
			{Start: 13 * 60, End: 18 * 60},
		}
	}
	breakQuery := queryFor(t, brutus, now, offered)
	if domain.IsAvailable(breakQuery, acrossBoundary, 60) {
		t.Fatal("Meeting crossing a break must be unavailable")
	}
	inFirstInterval := time.Date(2026, 12, 15, 11, 0, 0, 0, moscow)
	if domain.IsAvailable(breakQuery, inFirstInterval, 120) {
		t.Fatal("Meeting jumping into a separate working interval must be unavailable")
	}
}

func TestAvailabilityStopSlots(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	rules.StopSlots = []domain.StopSlot{{Date: "2026-12-15", MinuteInterval: domain.MinuteInterval{Start: 12 * 60, End: 13 * 60}}}
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, moscow)
	offered := []int{60}
	query := queryFor(t, rules, now, offered)

	if !domain.IsAvailable(query, time.Date(2026, 12, 15, 11, 0, 0, 0, moscow), 60) {
		t.Fatal("Meeting ending at stop-slot start must be available")
	}
	if !domain.IsAvailable(query, time.Date(2026, 12, 15, 13, 0, 0, 0, moscow), 60) {
		t.Fatal("Meeting starting at stop-slot end must be available")
	}
	if domain.IsAvailable(query, time.Date(2026, 12, 15, 11, 30, 0, 0, moscow), 60) {
		t.Fatal("Meeting partially overlapping stop-slot must be unavailable")
	}
	if domain.IsAvailable(query, time.Date(2026, 12, 15, 12, 30, 0, 0, moscow), 60) {
		t.Fatal("Meeting inside stop-slot must be unavailable")
	}

	rules.StopSlots = []domain.StopSlot{{Date: "2026-12-15", MinuteInterval: domain.MinuteInterval{Start: 0, End: 1440}}}
	starts, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-15", 60)
	if err != nil || len(starts) != 0 {
		t.Fatalf("all-day stop-slot starts = %v, err = %v", starts, err)
	}

	rules.StopSlots = []domain.StopSlot{
		{Date: "2026-12-15", MinuteInterval: domain.MinuteInterval{Start: 12 * 60, End: 14 * 60}},
		{Date: "2026-12-15", MinuteInterval: domain.MinuteInterval{Start: 13 * 60, End: 15 * 60}},
	}
	if domain.IsAvailable(queryFor(t, rules, now, offered), time.Date(2026, 12, 15, 14, 30, 0, 0, moscow), 60) {
		t.Fatal("overlapping stop-slots must merge semantically")
	}
	if !domain.IsAvailable(queryFor(t, rules, now, offered), time.Date(2026, 12, 15, 15, 0, 0, 0, moscow), 60) {
		t.Fatal("start after merged stop-slots must be available")
	}

	rules.StopSlots = []domain.StopSlot{{Date: "2026-12-15", MinuteInterval: domain.MinuteInterval{Start: 5 * 60, End: 6 * 60}}}
	working, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-12-15", 60)
	if err != nil || formatStart(t, working)[0] != "2026-12-15T09:00:00+03:00" {
		t.Fatalf("stop-slot outside working time affected availability: %v err %v", working, err)
	}
}

func TestAvailabilityBusyMeetingsExposeOnlyFreeStarts(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, moscow)
	offered := []int{60}
	busyStart := time.Date(2026, 12, 15, 10, 0, 0, 0, moscow)
	busy := []domain.TimeInterval{{Start: busyStart, End: busyStart.Add(time.Hour)}}
	query := queryFor(t, rules, now, offered, busy...)

	starts, err := domain.AvailableStarts(query, "2026-12-15", 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range starts {
		local := start.In(moscow)
		minuteOfDay := local.Hour()*60 + local.Minute()
		if minuteOfDay > 9*60 && minuteOfDay < 11*60 {
			t.Fatalf("busy interval leaked into starts: %v", local)
		}
	}
	if !domain.IsAvailable(query, busyStart.Add(time.Hour), 60) {
		t.Fatal("start touching Meeting end must be available")
	}
	if domain.IsAvailable(query, busyStart.Add(30*time.Minute), 60) {
		t.Fatal("partial overlap with Meeting must be unavailable")
	}
}

func TestAvailabilitySpringForwardSkipsNonexistentStarts(t *testing.T) {
	t.Parallel()
	newYork := mustLocation(t, "America/New_York")
	rules := rulesFor(t, newYork, allDayIntervals(t))
	now := time.Date(2026, 3, 8, 0, 30, 0, 0, newYork)
	offered := []int{60}
	query := queryFor(t, rules, now, offered)

	starts, err := domain.AvailableStarts(query, "2026-03-08", 60)
	if err != nil {
		t.Fatal(err)
	}
	got := formatStart(t, starts)
	if got[0] != "2026-03-08T00:45:00-05:00" {
		t.Fatalf("first spring start = %v", got[0])
	}
	for _, start := range starts {
		local := start.In(newYork)
		if local.Hour() == 2 {
			t.Fatalf("nonexistent local start returned: %v", start)
		}
	}
	// Real elapsed minutes may cross the gap when coverage and all other
	// predicates pass: 01:30 + 60 minutes reaches 03:30 local time.
	if !domain.IsAvailable(query, time.Date(2026, 3, 8, 1, 30, 0, 0, newYork), 60) {
		t.Fatal("Meeting crossing spring gap must be available in all-day working time")
	}
}

func TestAvailabilityAutumnRepetitionKeepsBothOccurrences(t *testing.T) {
	t.Parallel()
	newYork := mustLocation(t, "America/New_York")
	rules := rulesFor(t, newYork, allDayIntervals(t))
	now := time.Date(2026, 11, 1, 0, 30, 0, 0, newYork)
	offered := []int{30}
	query := queryFor(t, rules, now, offered)

	starts, err := domain.AvailableStarts(query, "2026-11-01", 30)
	if err != nil {
		t.Fatal(err)
	}
	var repeated []time.Time
	for _, start := range starts {
		local := start.In(newYork)
		if local.Hour() == 1 && local.Minute() == 0 {
			repeated = append(repeated, start)
		}
	}
	if len(repeated) != 2 {
		t.Fatalf("repeated 01:00 occurrences = %d, want 2", len(repeated))
	}
	if !repeated[0].Before(repeated[1]) {
		t.Fatalf("repeated starts not chronological: %v", repeated)
	}
	_, firstOffset := repeated[0].In(newYork).Zone()
	_, secondOffset := repeated[1].In(newYork).Zone()
	if firstOffset == secondOffset {
		t.Fatalf("repeated starts share offset %d", firstOffset)
	}

	rules.StopSlots = []domain.StopSlot{{Date: "2026-11-01", MinuteInterval: domain.MinuteInterval{Start: 60, End: 120}}}
	stopped, err := domain.AvailableStarts(queryFor(t, rules, now, offered), "2026-11-01", 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range stopped {
		local := start.In(newYork)
		if local.Hour() == 1 {
			t.Fatalf("stop-slot 01:00-02:00 did not close both repeated occurrences: %v", local)
		}
	}
}

func TestAvailabilityMidnightBoundariesAndDayStart(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, allDayIntervals(t))
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, moscow)
	offered := []int{15}
	query := queryFor(t, rules, now, offered)

	starts, err := domain.AvailableStarts(query, "2026-12-27", 15)
	if err != nil {
		t.Fatal(err)
	}
	got := formatStart(t, starts)
	if got[len(got)-1] != "2026-12-27T23:45:00+03:00" {
		t.Fatalf("last 24:00-boundary start = %v", got)
	}
	after, err := domain.AvailableStarts(query, "2026-12-28", 15)
	if err != nil || len(after) != 0 {
		t.Fatalf("window end date starts = %v, err = %v", after, err)
	}
	if domain.IsAvailable(query, time.Date(2026, 12, 27, 0, 0, 0, 0, moscow).AddDate(0, 0, 1), 15) {
		t.Fatal("24:00 must never be a start")
	}

	saoPaulo := mustLocation(t, "America/Sao_Paulo")
	midnightRules := rulesFor(t, saoPaulo, allDayIntervals(t))
	midnightNow := time.Date(2018, 11, 3, 23, 0, 0, 0, saoPaulo)
	midnightQuery := queryFor(t, midnightRules, midnightNow, offered)
	midnightStarts, err := domain.AvailableStarts(midnightQuery, "2018-11-04", 15)
	if err != nil {
		t.Fatal(err)
	}
	midnightGot := formatStart(t, midnightStarts)
	if midnightGot[0] != "2018-11-04T01:00:00-02:00" {
		t.Fatalf("first start after midnight DST gap = %v", midnightGot)
	}
	for _, start := range midnightStarts {
		local := start.In(saoPaulo)
		if local.Hour() == 0 {
			t.Fatalf("nonexistent midnight start returned: %v", start)
		}
	}
}

func TestAvailabilityRejectsMalformedDate(t *testing.T) {
	t.Parallel()
	moscow := mustLocation(t, "Europe/Moscow")
	rules := rulesFor(t, moscow, defaultWorkIntervals(t))
	query := queryFor(t, rules, time.Date(2026, 12, 14, 10, 0, 0, 0, moscow), []int{60})
	for _, date := range []string{"", "2026-12-4", "2026-13-01", "not-a-date", "2026-12-15T00:00:00"} {
		if _, err := domain.AvailableStarts(query, date, 60); err == nil {
			t.Fatalf("date %q accepted", date)
		}
	}
}
