package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/crmin/sun"
)

const usage = "usage: annual-crossings <lat> <lon> <date:YYYY-MM-DD> <alt> <az>"

func main() {
	if err := run(os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(w io.Writer, args []string) error {
	input, err := parseArgs(args)
	if err != nil {
		return err
	}

	calc, err := sun.NewCalculator(input.latitude, input.longitude)
	if err != nil {
		return err
	}

	crossings, err := calc.CrossingTimesInYear(input.date, input.altitude, input.azimuth)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "location: lat=%.6f lon=%.6f tz=%s\n", input.latitude, input.longitude, input.date.Location()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "date: %s\n", input.date.Format("2006-01-02")); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "target: alt=%.2f az=%.2f\n", input.altitude, input.azimuth); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "matches: %d\n", len(crossings)); err != nil {
		return err
	}
	for i, crossing := range crossings {
		if _, err := fmt.Fprintf(w, "%d. %s\n", i+1, crossing.Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}

type cliInput struct {
	latitude  float64
	longitude float64
	date      time.Time
	altitude  float64
	azimuth   float64
}

func parseArgs(args []string) (cliInput, error) {
	if len(args) != 5 {
		return cliInput{}, errors.New(usage)
	}

	latitude, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		return cliInput{}, fmt.Errorf("invalid lat: %w", err)
	}

	longitude, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return cliInput{}, fmt.Errorf("invalid lon: %w", err)
	}

	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return cliInput{}, err
	}

	date, err := time.ParseInLocation("2006-01-02", args[2], loc)
	if err != nil {
		return cliInput{}, fmt.Errorf("invalid date: %w", err)
	}

	altitude, err := strconv.ParseFloat(args[3], 64)
	if err != nil {
		return cliInput{}, fmt.Errorf("invalid alt: %w", err)
	}

	azimuth, err := strconv.ParseFloat(args[4], 64)
	if err != nil {
		return cliInput{}, fmt.Errorf("invalid az: %w", err)
	}

	return cliInput{
		latitude:  latitude,
		longitude: longitude,
		date:      date,
		altitude:  altitude,
		azimuth:   azimuth,
	}, nil
}
