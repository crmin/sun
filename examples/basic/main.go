package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/crmin/sun"
)

func main() {
	date := time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)
	if err := writeExample(os.Stdout, date); err != nil {
		panic(err)
	}
}

func writeExample(w io.Writer, date time.Time) error {
	calc, err := sun.NewCalculator(37.5665, 126.9780)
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

	if _, err := fmt.Fprintf(w, "astronomical dawn: %v\n", events.AstronomicalDawn); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "sunrise: %v\n", events.Sunrise); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "transit: %s alt=%.2f az=%.2f\n", transit.Time.Format(time.RFC3339), transit.Altitude, transit.Azimuth); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "sunset: %v\n", events.Sunset); err != nil {
		return err
	}
	return nil
}
