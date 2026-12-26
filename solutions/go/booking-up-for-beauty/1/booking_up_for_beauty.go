package booking

import "time"
import "fmt"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	layout := "1/2/2006 15:04:05"

	t, _ := time.Parse(layout, date)

	return t
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	scheduled, _ := time.Parse("January 2, 2006 15:04:05", date)
	now := time.Now()

	return scheduled.Before(now)
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	s, _ := time.Parse("Monday, January 2, 2006 15:04:05", date)
	
	start := time.Date(
		s.Year(),
		s.Month(),
		s.Day(),
		12,
		0,
		0,
		0,
		s.Location(),
	)
	
	end := time.Date(
		s.Year(),
		s.Month(),
		s.Day(),
		18,
		0,
		0,
		0,
		s.Location(),
	)

	fmt.Println(date)
	fmt.Println(s.Format("Monday, January 02, 2006 15:04:05"))
	fmt.Println(start.Format("Monday, January 02, 2006 15:04:05"))
	fmt.Println(end.Format("Monday, January 02, 2006 15:04:05"))

	return !s.Before(start) && !s.After(end)
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	t, _ := time.Parse("1/2/2006 15:04:05", date)

	formatted := fmt.Sprintf("You have an appointment on %s, %s %s, %s, at %s.", 
							 t.Format("Monday"),
							 t.Format("January"),
							 t.Format("2"),
							 t.Format("2006"),
							 t.Format("15:04"))

	return formatted
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	return time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
}
