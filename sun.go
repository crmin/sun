package sun

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	ErrInvalidTime  = errors.New("invalid time")
	ErrNoCrossing   = errors.New("sun does not pass the requested altitude and azimuth")
	ErrInvalidAngle = errors.New("invalid angle")
)

type Calculator struct {
	latitude  float64
	longitude float64
	latRad    float64
}

type Position struct {
	Time     time.Time
	Altitude float64
	Azimuth  float64
}

type DailyEvents struct {
	AstronomicalDawn *time.Time
	NauticalDawn     *time.Time
	CivilDawn        *time.Time
	Sunrise          *time.Time
	Sunset           *time.Time
	CivilDusk        *time.Time
	NauticalDusk     *time.Time
	AstronomicalDusk *time.Time
}

func NewCalculator(latitude, longitude float64) (Calculator, error) {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return Calculator{}, fmt.Errorf("latitude out of range: %w", ErrInvalidAngle)
	}
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return Calculator{}, fmt.Errorf("longitude out of range: %w", ErrInvalidAngle)
	}

	return Calculator{
		latitude:  latitude,
		longitude: longitude,
		latRad:    degToRad(latitude),
	}, nil
}

func (c Calculator) PositionAt(at time.Time) (Position, error) {
	if err := validateTime(at); err != nil {
		return Position{}, err
	}

	altitude, azimuth := c.altitudeAndAzimuth(at)
	return Position{
		Time:     at,
		Altitude: altitude,
		Azimuth:  azimuth,
	}, nil
}

func (c Calculator) Transit(date time.Time) (Position, error) {
	start, end, err := dayBounds(date)
	if err != nil {
		return Position{}, err
	}

	const step = 2 * time.Minute

	bestTime := start
	bestAltitude := math.Inf(-1)

	for probe := start; !probe.After(end); probe = probe.Add(step) {
		altitude := c.altitudeAt(probe)
		if altitude > bestAltitude {
			bestAltitude = altitude
			bestTime = probe
		}
	}

	left := maxTime(start, bestTime.Add(-step))
	right := minTime(end, bestTime.Add(step))
	refined := c.maximizeAltitude(left, right)

	return c.PositionAt(refined)
}

func (c Calculator) DailyEvents(date time.Time) (DailyEvents, error) {
	if _, _, err := dayBounds(date); err != nil {
		return DailyEvents{}, err
	}

	var events DailyEvents
	for _, target := range []struct {
		altitude float64
		assign   func(dawn, dusk *time.Time)
	}{
		{
			altitude: -18,
			assign: func(dawn, dusk *time.Time) {
				events.AstronomicalDawn = dawn
				events.AstronomicalDusk = dusk
			},
		},
		{
			altitude: -12,
			assign: func(dawn, dusk *time.Time) {
				events.NauticalDawn = dawn
				events.NauticalDusk = dusk
			},
		},
		{
			altitude: -6,
			assign: func(dawn, dusk *time.Time) {
				events.CivilDawn = dawn
				events.CivilDusk = dusk
			},
		},
		{
			altitude: 0,
			assign: func(dawn, dusk *time.Time) {
				events.Sunrise = dawn
				events.Sunset = dusk
			},
		},
	} {
		dawn, dusk, err := c.findAltitudeWindow(date, target.altitude)
		if err != nil {
			return DailyEvents{}, err
		}
		target.assign(dawn, dusk)
	}

	return events, nil
}

func (c Calculator) CrossingTime(date time.Time, altitude, azimuth float64) (time.Time, error) {
	start, end, err := dayBounds(date)
	if err != nil {
		return time.Time{}, err
	}
	if math.IsNaN(altitude) || math.IsInf(altitude, 0) || altitude < -90 || altitude > 90 {
		return time.Time{}, fmt.Errorf("altitude out of range: %w", ErrInvalidAngle)
	}
	if math.IsNaN(azimuth) || math.IsInf(azimuth, 0) {
		return time.Time{}, fmt.Errorf("azimuth out of range: %w", ErrInvalidAngle)
	}

	target := horizonVector(altitude, normalizeAngle(azimuth))
	const step = 2 * time.Minute

	bestTime := start
	bestDistance := math.Inf(1)

	for probe := start; !probe.After(end); probe = probe.Add(step) {
		distance := c.directionDistance(probe, target)
		if distance < bestDistance {
			bestDistance = distance
			bestTime = probe
		}
	}

	left := maxTime(start, bestTime.Add(-step))
	right := minTime(end, bestTime.Add(step))
	refined := c.minimizeDirectionDistance(left, right, target)
	if c.directionDistance(refined, target) > 0.05 {
		return time.Time{}, ErrNoCrossing
	}

	return refined, nil
}

func (c Calculator) CrossingTimesInYear(date time.Time, altitude, azimuth float64) ([]time.Time, error) {
	if err := validateTime(date); err != nil {
		return nil, err
	}
	if math.IsNaN(altitude) || math.IsInf(altitude, 0) || altitude < -90 || altitude > 90 {
		return nil, fmt.Errorf("altitude out of range: %w", ErrInvalidAngle)
	}
	if math.IsNaN(azimuth) || math.IsInf(azimuth, 0) {
		return nil, fmt.Errorf("azimuth out of range: %w", ErrInvalidAngle)
	}

	loc := date.Location()
	current := time.Date(date.Year(), time.January, 1, 0, 0, 0, 0, loc)
	nextYear := time.Date(date.Year()+1, time.January, 1, 0, 0, 0, 0, loc)

	var crossings []time.Time
	for ; current.Before(nextYear); current = current.Add(24 * time.Hour) {
		crossing, err := c.CrossingTime(current, altitude, azimuth)
		if err == nil {
			crossings = append(crossings, crossing)
			continue
		}
		if errors.Is(err, ErrNoCrossing) {
			continue
		}
		return nil, err
	}

	if len(crossings) == 0 {
		return nil, ErrNoCrossing
	}

	return crossings, nil
}

func validateTime(at time.Time) error {
	if at.IsZero() {
		return fmt.Errorf("zero time is not timezone aware enough for date-based solar calculations: %w", ErrInvalidTime)
	}
	if at.Location() == nil {
		return fmt.Errorf("missing timezone location: %w", ErrInvalidTime)
	}
	return nil
}

func dayBounds(date time.Time) (time.Time, time.Time, error) {
	if err := validateTime(date); err != nil {
		return time.Time{}, time.Time{}, err
	}

	loc := date.Location()
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)
	return start, start.Add(24 * time.Hour), nil
}

func (c Calculator) altitudeAndAzimuth(at time.Time) (float64, float64) {
	jd := julianDay(at.UTC())
	rightAscension, declination := solarCoordinates(jd)

	localSiderealTime := normalizeAngle(greenwichMeanSiderealTime(jd) + c.longitude)
	hourAngle := degToRad(normalizeSignedAngle(localSiderealTime - rightAscension))
	declinationRad := degToRad(declination)

	sinAltitude := math.Sin(c.latRad)*math.Sin(declinationRad) + math.Cos(c.latRad)*math.Cos(declinationRad)*math.Cos(hourAngle)
	altitude := math.Asin(clamp(sinAltitude, -1, 1))

	azimuth := math.Atan2(
		math.Sin(hourAngle),
		math.Cos(hourAngle)*math.Sin(c.latRad)-math.Tan(declinationRad)*math.Cos(c.latRad),
	)

	return radToDeg(altitude), normalizeAngle(radToDeg(azimuth) + 180)
}

func (c Calculator) altitudeAt(at time.Time) float64 {
	altitude, _ := c.altitudeAndAzimuth(at)
	return altitude
}

func (c Calculator) findAltitudeWindow(date time.Time, targetAltitude float64) (*time.Time, *time.Time, error) {
	start, end, err := dayBounds(date)
	if err != nil {
		return nil, nil, err
	}

	type crossing struct {
		at     time.Time
		rising bool
	}

	const step = 5 * time.Minute

	var crossings []crossing
	prev := start
	prevValue := c.altitudeAt(prev) - targetAltitude

	for probe := start.Add(step); !probe.After(end); probe = probe.Add(step) {
		currValue := c.altitudeAt(probe) - targetAltitude
		if changedSign(prevValue, currValue) {
			at := c.bisectAltitudeCrossing(prev, probe, targetAltitude)
			crossings = append(crossings, crossing{
				at:     at,
				rising: currValue > prevValue,
			})
		}
		prev = probe
		prevValue = currValue
	}

	var dawn *time.Time
	var dusk *time.Time
	for _, crossing := range crossings {
		if crossing.rising && dawn == nil {
			dawn = timePtr(crossing.at)
			continue
		}
		if !crossing.rising {
			dusk = timePtr(crossing.at)
		}
	}

	return dawn, dusk, nil
}

func (c Calculator) bisectAltitudeCrossing(left, right time.Time, targetAltitude float64) time.Time {
	leftValue := c.altitudeAt(left) - targetAltitude

	for i := 0; i < 50; i++ {
		mid := midpoint(left, right)
		midValue := c.altitudeAt(mid) - targetAltitude
		if changedSign(leftValue, midValue) {
			right = mid
			continue
		}
		left = mid
		leftValue = midValue
	}

	return midpoint(left, right)
}

func (c Calculator) maximizeAltitude(left, right time.Time) time.Time {
	for i := 0; i < 60; i++ {
		span := right.Sub(left)
		if span <= time.Millisecond {
			break
		}

		leftThird := left.Add(span / 3)
		rightThird := right.Add(-span / 3)
		if c.altitudeAt(leftThird) < c.altitudeAt(rightThird) {
			left = leftThird
			continue
		}
		right = rightThird
	}

	return midpoint(left, right)
}

func (c Calculator) minimizeDirectionDistance(left, right time.Time, target [3]float64) time.Time {
	for i := 0; i < 60; i++ {
		span := right.Sub(left)
		if span <= time.Millisecond {
			break
		}

		leftThird := left.Add(span / 3)
		rightThird := right.Add(-span / 3)
		if c.directionDistance(leftThird, target) > c.directionDistance(rightThird, target) {
			left = leftThird
			continue
		}
		right = rightThird
	}

	return midpoint(left, right)
}

func (c Calculator) directionDistance(at time.Time, target [3]float64) float64 {
	altitude, azimuth := c.altitudeAndAzimuth(at)
	current := horizonVector(altitude, azimuth)
	dot := clamp(
		current[0]*target[0]+current[1]*target[1]+current[2]*target[2],
		-1,
		1,
	)
	return radToDeg(math.Acos(dot))
}

func solarCoordinates(jd float64) (float64, float64) {
	t := (jd - 2451545.0) / 36525.0

	geomMeanLong := normalizeAngle(280.46646 + t*(36000.76983+0.0003032*t))
	geomMeanAnomaly := normalizeAngle(357.52911 + t*(35999.05029-0.0001537*t))
	eccentricity := 0.016708634 - t*(0.000042037+0.0000001267*t)

	equationOfCenter := math.Sin(degToRad(geomMeanAnomaly))*(1.914602-t*(0.004817+0.000014*t)) +
		math.Sin(degToRad(2*geomMeanAnomaly))*(0.019993-0.000101*t) +
		math.Sin(degToRad(3*geomMeanAnomaly))*0.000289

	trueLongitude := geomMeanLong + equationOfCenter
	omega := 125.04 - 1934.136*t
	apparentLongitude := trueLongitude - 0.00569 - 0.00478*math.Sin(degToRad(omega))

	meanObliquity := 23.0 + (26.0+(21.448-t*(46.815+t*(0.00059-t*0.001813)))/60.0)/60.0
	correctedObliquity := meanObliquity + 0.00256*math.Cos(degToRad(omega))

	longitudeRad := degToRad(apparentLongitude)
	obliquityRad := degToRad(correctedObliquity)

	rightAscension := normalizeAngle(radToDeg(math.Atan2(
		math.Cos(obliquityRad)*math.Sin(longitudeRad),
		math.Cos(longitudeRad),
	)))
	declination := radToDeg(math.Asin(math.Sin(obliquityRad) * math.Sin(longitudeRad)))

	_ = eccentricity

	return rightAscension, declination
}

func greenwichMeanSiderealTime(jd float64) float64 {
	t := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t - t*t*t/38710000.0
	return normalizeAngle(gmst)
}

func julianDay(at time.Time) float64 {
	return float64(at.Unix())/86400 + 2440587.5 + float64(at.Nanosecond())/86400/1e9
}

func horizonVector(altitude, azimuth float64) [3]float64 {
	altitudeRad := degToRad(altitude)
	azimuthRad := degToRad(azimuth)
	return [3]float64{
		math.Cos(altitudeRad) * math.Sin(azimuthRad),
		math.Cos(altitudeRad) * math.Cos(azimuthRad),
		math.Sin(altitudeRad),
	}
}

func timePtr(at time.Time) *time.Time {
	value := at
	return &value
}

func midpoint(left, right time.Time) time.Time {
	return left.Add(right.Sub(left) / 2)
}

func changedSign(a, b float64) bool {
	return (a <= 0 && b >= 0) || (a >= 0 && b <= 0)
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func normalizeAngle(value float64) float64 {
	normalized := math.Mod(value, 360)
	if normalized < 0 {
		normalized += 360
	}
	return normalized
}

func normalizeSignedAngle(value float64) float64 {
	normalized := normalizeAngle(value)
	if normalized > 180 {
		normalized -= 360
	}
	return normalized
}

func degToRad(value float64) float64 {
	return value * math.Pi / 180
}

func radToDeg(value float64) float64 {
	return value * 180 / math.Pi
}
