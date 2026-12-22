package domain

// OwnerSchedule is a consistent snapshot of Meetings on the Owner's current
// date or within the requested Calendar month.
type OwnerSchedule struct {
	OwnerTimeZone string
	CurrentDate   string
	Month         string
	Meetings      []Meeting
}
