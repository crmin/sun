package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()

	input, err := parseArgs([]string{"37.539401", "127.123682", "2026-03-12", "45.5", "180"})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}

	if input.latitude != 37.539401 || input.longitude != 127.123682 {
		t.Fatalf("unexpected coordinates: %+v", input)
	}
	if input.date.Location().String() != "Asia/Seoul" {
		t.Fatalf("expected Asia/Seoul timezone, got %q", input.date.Location())
	}
	if input.date.Format("2006-01-02") != "2026-03-12" {
		t.Fatalf("unexpected date: %v", input.date)
	}
	if input.altitude != 45.5 || input.azimuth != 180 {
		t.Fatalf("unexpected target: %+v", input)
	}
}

func TestParseArgsRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	cases := [][]string{
		{},
		{"37.5"},
		{"bad", "127.123682", "2026-03-12", "45.5", "180"},
		{"37.539401", "bad", "2026-03-12", "45.5", "180"},
		{"37.539401", "127.123682", "2026/03/12", "45.5", "180"},
		{"37.539401", "127.123682", "2026-03-12", "bad", "180"},
		{"37.539401", "127.123682", "2026-03-12", "45.5", "bad"},
	}

	for _, args := range cases {
		if _, err := parseArgs(args); err == nil {
			t.Fatalf("parseArgs(%v) should fail", args)
		}
	}
}

func TestRunPrintsAnnualCrossings(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := run(&output, []string{"37.539401", "127.123682", "2026-03-12", "45.5", "180"})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	text := output.String()
	for _, fragment := range []string{
		"location: lat=37.539401 lon=127.123682 tz=Asia/Seoul",
		"date: 2026-03-12",
		"target: alt=45.50 az=180.00",
		"matches:",
		"1. ",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected output to contain %q, got %q", fragment, text)
		}
	}
}

func TestRunReturnsWriterError(t *testing.T) {
	t.Parallel()

	err := run(failingWriter{}, []string{"37.539401", "127.123682", "2026-03-12", "45.5", "180"})
	if err == nil {
		t.Fatal("run() should return writer error")
	}
}

func TestRunReturnsNoCrossingError(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := run(&output, []string{"37.539401", "127.123682", "2026-03-12", "89.9", "180"})
	if err == nil {
		t.Fatal("run() should return no crossing error")
	}
}

func TestRunRejectsBadArgs(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := run(&output, []string{"37.539401", "127.123682"}); err == nil {
		t.Fatal("run() should reject bad args")
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRFC3339LineShape(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := run(&output, []string{"37.539401", "127.123682", "2026-03-12", "45.5", "180"}); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	last := strings.TrimPrefix(lines[len(lines)-1], "1. ")
	if _, err := time.Parse(time.RFC3339, last); err != nil {
		t.Fatalf("expected RFC3339 timestamp, got %q", last)
	}
}
