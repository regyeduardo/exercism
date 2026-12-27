package booking

import "time"
import "fmt"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	layout := "1/02/2006 15:04:05"

	v, err := time.Parse(layout, date)

	fmt.Println(err)

	return v
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	layout := "January 2, 2006 15:04:05"

	s, err := time.Parse(layout, date)

	fmt.Println("Err: ", err)

	return time.Now().After(s)
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	layout := "Monday, January 2, 2006 15:04:05"

	s, err := time.Parse(layout, date)

	fmt.Println("Err: ", err)
	
	start := time.Date(1995,time.September,22,12,0,0,0,time.UTC)
	end := time.Date(1995,time.September,22,18,0,0,0,time.UTC)

	return s.Hour() >= start.Hour() && s.Hour() < end.Hour()
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	layout := "1/2/2006 15:04:05"

	s, err := time.Parse(layout, date)

	fmt.Println(err)

	formattedTime := s.Format("Monday, January 2, 2006, at 15:04")
	
	return "You have an appointment on " + formattedTime + "."
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	return time.Date(time.Now().Year(),time.September,15,00,0,0,0,time.UTC)
}
