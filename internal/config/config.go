// Package config loads and validates the Owner's immutable booking schedule.
package config

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Interval struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type StopSlot struct {
	Date string `json:"date"`
	Interval
}

type Config struct {
	OwnerTimeZone         string                `json:"ownerTimeZone"`
	BookingWindowDays     int                   `json:"bookingWindowDays"`
	UpcomingMeetingsLimit int                   `json:"upcomingMeetingsLimit"`
	StartGridMinutes      int                   `json:"startGridMinutes"`
	LocationMaxCodePoints int                   `json:"locationMaxCodePoints"`
	WorkingHours          map[string][]Interval `json:"workingHours"`
	StopSlots             []StopSlot            `json:"stopSlots"`
}

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

func Defaults() Config {
	c := Config{
		OwnerTimeZone: "Europe/Moscow", BookingWindowDays: 14, UpcomingMeetingsLimit: 30,
		StartGridMinutes: 15, LocationMaxCodePoints: 250,
		WorkingHours: make(map[string][]Interval), StopSlots: []StopSlot{},
	}
	for _, day := range weekdays {
		c.WorkingHours[day] = []Interval{}
	}
	for _, day := range weekdays[:5] {
		c.WorkingHours[day] = []Interval{{Start: "09:00", End: "18:00"}}
	}
	return c
}

// Load uses built-in defaults only when the environment variable is unset.
func Load() (Config, error) {
	path, explicit := os.LookupEnv("REGISTRATURA_CONFIG")
	if !explicit {
		c := Defaults()
		return c, c.validate()
	}
	if path == "" {
		return Config{}, errors.New("REGISTRATURA_CONFIG: empty path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("REGISTRATURA_CONFIG: %w", err)
	}
	return Parse(bytes.NewReader(data))
}

func Parse(r io.Reader) (Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Config{}, err
	}
	scan := json.NewDecoder(strings.NewReader(string(data)))
	if err := uniqueValue(scan); err != nil {
		return Config{}, fmt.Errorf("config JSON: %w", err)
	}
	if _, err := scan.Token(); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("config JSON: trailing data")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return Config{}, errors.New("config JSON: expected object")
	}
	c := Defaults()
	if _, ok := fields["workingHours"]; ok {
		c.WorkingHours = make(map[string][]Interval)
	}
	if err := jsonv2.Unmarshal(data, &c, jsonv2.RejectUnknownMembers(true)); err != nil {
		return Config{}, fmt.Errorf("config JSON: %w", err)
	}
	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// uniqueValue rejects duplicate keys and null at any depth before typed decoding.
func uniqueValue(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token == nil {
		return errors.New("null is not allowed")
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string)
			if seen[name] {
				return fmt.Errorf("duplicate field %q", name)
			}
			seen[name] = true
			if err := uniqueValue(dec); err != nil {
				return err
			}
		}
	case '[':
		for dec.More() {
			if err := uniqueValue(dec); err != nil {
				return err
			}
		}
	default:
		return errors.New("unexpected delimiter")
	}
	_, err = dec.Token()
	return err
}

func (c Config) validate() error {
	var problems []string
	bad := func(path, message string) { problems = append(problems, path+": "+message) }
	if c.OwnerTimeZone == "" || c.OwnerTimeZone == "Local" {
		bad("ownerTimeZone", "must be an IANA timezone")
	} else if _, err := time.LoadLocation(c.OwnerTimeZone); err != nil {
		bad("ownerTimeZone", "must be an IANA timezone")
	}
	if c.BookingWindowDays <= 0 {
		bad("bookingWindowDays", "must be positive")
	}
	if c.UpcomingMeetingsLimit <= 0 {
		bad("upcomingMeetingsLimit", "must be positive")
	}
	if c.LocationMaxCodePoints <= 0 {
		bad("locationMaxCodePoints", "must be positive")
	}
	if c.StartGridMinutes <= 0 || 1440%c.StartGridMinutes != 0 {
		bad("startGridMinutes", "must divide 1440")
	}
	for day, intervals := range c.WorkingHours {
		if !isWeekday(day) {
			bad("workingHours."+day, "unknown weekday")
		}
		previous := -1
		type bounds struct{ start, end int }
		sorted := make([]bounds, 0, len(intervals))
		for i, interval := range intervals {
			start, end, valid := checkInterval(interval, c.StartGridMinutes)
			if !valid {
				bad(fmt.Sprintf("workingHours.%s[%d]", day, i), "invalid time, grid boundary, or interval order")
			} else {
				sorted = append(sorted, bounds{start, end})
			}
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].start < sorted[j].start })
		for _, interval := range sorted {
			if interval.start < previous {
				bad("workingHours."+day, "overlapping intervals")
			}
			previous = interval.end
		}
	}
	for i, stop := range c.StopSlots {
		path := fmt.Sprintf("stopSlots[%d]", i)
		date, err := time.Parse("2006-01-02", stop.Date)
		if err != nil || date.Format("2006-01-02") != stop.Date {
			bad(path+".date", "invalid date")
		}
		if _, _, valid := checkInterval(stop.Interval, c.StartGridMinutes); !valid {
			bad(path, "invalid time, grid boundary, or interval order")
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func isWeekday(day string) bool {
	for _, valid := range weekdays {
		if day == valid {
			return true
		}
	}
	return false
}

// Minutes parses a config wall-clock value ("HH:MM", or "24:00" as the end of
// a day) into minutes from midnight. 24:00 yields 1440.
func Minutes(value string) (int, bool) {
	return minutes(value, true)
}

// Weekday maps a config weekday name ("monday" .. "sunday") to time.Weekday.
func Weekday(name string) (time.Weekday, bool) {
	for index, day := range weekdays {
		if name == day {
			return time.Weekday((index + 1) % 7), true
		}
	}
	return 0, false
}

func checkInterval(interval Interval, grid int) (int, int, bool) {
	start, okStart := minutes(interval.Start, false)
	end, okEnd := minutes(interval.End, true)
	return start, end, okStart && okEnd && start < end && grid > 0 && start%grid == 0 && end%grid == 0
}

func minutes(value string, end bool) (int, bool) {
	if end && value == "24:00" {
		return 1440, true
	}
	if len(value) != 5 || value[2] != ':' {
		return 0, false
	}
	for _, index := range []int{0, 1, 3, 4} {
		if value[index] < '0' || value[index] > '9' {
			return 0, false
		}
	}
	hour, hErr := strconv.Atoi(value[:2])
	minute, mErr := strconv.Atoi(value[3:])
	if hErr != nil || mErr != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}
