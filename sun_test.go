package sun_test

import (
	"testing"
	"time"

	"github.com/crmin/sun"
)

func TestDailyEventsOrdering(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("KST", 9*60*60)
	date := time.Date(2026, time.June, 21, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(37.5665, 126.9780)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	events, err := calc.DailyEvents(date)
	if err != nil {
		t.Fatalf("DailyEvents() error = %v", err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		t.Fatalf("Transit() error = %v", err)
	}

	required := map[string]*time.Time{
		"astronomical dawn": events.AstronomicalDawn,
		"nautical dawn":     events.NauticalDawn,
		"civil dawn":        events.CivilDawn,
		"sunrise":           events.Sunrise,
		"sunset":            events.Sunset,
		"civil dusk":        events.CivilDusk,
		"nautical dusk":     events.NauticalDusk,
		"astronomical dusk": events.AstronomicalDusk,
	}
	for name, got := range required {
		if got == nil {
			t.Fatalf("%s should not be nil", name)
		}
	}

	ordered := []*time.Time{
		events.AstronomicalDawn,
		events.NauticalDawn,
		events.CivilDawn,
		events.Sunrise,
		&transit.Time,
		events.Sunset,
		events.CivilDusk,
		events.NauticalDusk,
		events.AstronomicalDusk,
	}

	for i := 1; i < len(ordered); i++ {
		if !ordered[i-1].Before(*ordered[i]) {
			t.Fatalf("event %d should be before event %d: %v >= %v", i-1, i, ordered[i-1], ordered[i])
		}
	}
}

func TestDailyEventsPreserveRequestedTimezone(t *testing.T) {
	t.Parallel()

	date := time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)

	calc, err := sun.NewCalculator(37.5665, 126.9780)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	events, err := calc.DailyEvents(date)
	if err != nil {
		t.Fatalf("DailyEvents() error = %v", err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		t.Fatalf("Transit() error = %v", err)
	}

	if events.Sunrise == nil || events.Sunrise.Location().String() != time.UTC.String() {
		t.Fatalf("sunrise should use requested timezone, got %v", events.Sunrise)
	}
	if transit.Time.Location().String() != time.UTC.String() {
		t.Fatalf("transit should use requested timezone, got %v", transit.Time.Location())
	}
}

func TestCrossingTimeMatchesTransitPosition(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("UTC+2", 2*60*60)
	date := time.Date(2026, time.April, 15, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(48.8566, 2.3522)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		t.Fatalf("Transit() error = %v", err)
	}

	got, err := calc.CrossingTime(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		t.Fatalf("CrossingTime() error = %v", err)
	}

	diff := got.Sub(transit.Time)
	if diff < 0 {
		diff = -diff
	}
	if diff > 30*time.Second {
		t.Fatalf("crossing time should match transit: got=%v transit=%v diff=%v", got, transit.Time, diff)
	}
}

func TestCrossingTimeReturnsErrorWhenTargetNotReached(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("KST", 9*60*60)
	date := time.Date(2026, time.December, 21, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(37.5665, 126.9780)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	if _, err := calc.CrossingTime(date, 70, 180); err == nil {
		t.Fatal("CrossingTime() should fail when the target is never reached")
	}
}

func TestCrossingTimesInYearIncludesReferenceDay(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("UTC+2", 2*60*60)
	date := time.Date(2026, time.April, 15, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(48.8566, 2.3522)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		t.Fatalf("Transit() error = %v", err)
	}

	got, err := calc.CrossingTimesInYear(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		t.Fatalf("CrossingTimesInYear() error = %v", err)
	}
	if len(got) == 0 {
		t.Fatal("CrossingTimesInYear() should return at least one time")
	}

	found := false
	for _, candidate := range got {
		if candidate.Location().String() != loc.String() {
			t.Fatalf("expected timezone %q, got %q", loc, candidate.Location())
		}
		if candidate.Year() != 2026 {
			t.Fatalf("expected result year 2026, got %v", candidate)
		}

		diff := candidate.Sub(transit.Time)
		if diff < 0 {
			diff = -diff
		}
		if diff <= 30*time.Second {
			found = true
		}
	}

	if !found {
		t.Fatalf("expected annual crossings to include transit time %v, got %v", transit.Time, got)
	}
}

func TestCrossingTimesInYearReturnsSortedResults(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("KST", 9*60*60)
	date := time.Date(2026, time.March, 12, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(37.539401, 127.123682)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		t.Fatalf("Transit() error = %v", err)
	}

	got, err := calc.CrossingTimesInYear(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		t.Fatalf("CrossingTimesInYear() error = %v", err)
	}

	for i := 1; i < len(got); i++ {
		if got[i].Before(got[i-1]) {
			t.Fatalf("results should be sorted: %v before %v", got[i], got[i-1])
		}
	}
}

func TestCrossingTimesInYearReturnsErrorWhenTargetNotReached(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("KST", 9*60*60)
	date := time.Date(2026, time.December, 21, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(37.5665, 126.9780)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	if _, err := calc.CrossingTimesInYear(date, 89.9, 180); err == nil {
		t.Fatal("CrossingTimesInYear() should fail when the target is never reached in the year")
	}
}

func TestDailyEventsAllowMissingPolarEvents(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("CET", 1*60*60)
	date := time.Date(2026, time.June, 21, 0, 0, 0, 0, loc)

	calc, err := sun.NewCalculator(69.6492, 18.9553)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	events, err := calc.DailyEvents(date)
	if err != nil {
		t.Fatalf("DailyEvents() error = %v", err)
	}

	if events.Sunrise != nil || events.Sunset != nil {
		t.Fatalf("expected no sunrise/sunset during polar day, got sunrise=%v sunset=%v", events.Sunrise, events.Sunset)
	}
}

func TestPositionAtRejectsZeroTime(t *testing.T) {
	t.Parallel()

	calc, err := sun.NewCalculator(0, 0)
	if err != nil {
		t.Fatalf("NewCalculator() error = %v", err)
	}

	if _, err := calc.PositionAt(time.Time{}); err == nil {
		t.Fatal("PositionAt() should reject zero time")
	}
}
