package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/crmin/sun"
)

func main() {
	date, err := exampleDate()
	if err != nil {
		panic(err)
	}

	if err := writeExample(os.Stdout, date); err != nil {
		panic(err)
	}
}

func writeExample(w io.Writer, date time.Time) error {
	const (
		latitude  = 37.539401
		longitude = 127.123682
	)

	calc, err := sun.NewCalculator(latitude, longitude)
	if err != nil {
		return err
	}

	events, err := calc.DailyEvents(date)
	if err != nil {
		return err
	}

	transit, err := calc.Transit(date)
	if err != nil {
		return err
	}

	positionTime := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, date.Location())
	position, err := calc.PositionAt(positionTime)
	if err != nil {
		return err
	}

	crossing, err := calc.CrossingTime(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		return err
	}

	annualCrossings, err := calc.CrossingTimesInYear(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "location: lat=%.6f lon=%.6f tz=%s\n", latitude, longitude, date.Location()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "date: %s\n", date.Format("2006-01-02")); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "astronomical dawn: %v\n", formatTime(events.AstronomicalDawn)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "nautical dawn: %v\n", formatTime(events.NauticalDawn)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "civil dawn: %v\n", formatTime(events.CivilDawn)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "sunrise: %v\n", formatTime(events.Sunrise)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "transit: %s alt=%.2f az=%.2f\n", transit.Time.Format(time.RFC3339), transit.Altitude, transit.Azimuth); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "position at 09:00: %s alt=%.2f az=%.2f\n", position.Time.Format(time.RFC3339), position.Altitude, position.Azimuth); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "crossing time for transit alt/az: %s\n", crossing.Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "annual crossings for transit alt/az: %d\n", len(annualCrossings)); err != nil {
		return err
	}
	for i, annualCrossing := range annualCrossings {
		if i >= 3 {
			break
		}
		if _, err := fmt.Fprintf(w, "annual crossing %d: %s\n", i+1, annualCrossing.Format(time.RFC3339)); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "sunset: %v\n", formatTime(events.Sunset)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "civil dusk: %v\n", formatTime(events.CivilDusk)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "nautical dusk: %v\n", formatTime(events.NauticalDusk)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "astronomical dusk: %v\n", formatTime(events.AstronomicalDusk)); err != nil {
		return err
	}
	return nil
}

func exampleDate() (time.Time, error) {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(2026, time.March, 12, 0, 0, 0, 0, loc), nil
}

func formatTime(at *time.Time) string {
	if at == nil {
		return "n/a"
	}
	return at.Format(time.RFC3339)
}
