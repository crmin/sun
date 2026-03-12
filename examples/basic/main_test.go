package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestWriteExamplePrintsSolarEvents(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	date, err := exampleDate()
	if err != nil {
		t.Fatalf("exampleDate() error = %v", err)
	}

	if err := writeExample(&output, date); err != nil {
		t.Fatalf("writeExample() error = %v", err)
	}
	text := output.String()
	for _, fragment := range []string{
		"location: lat=37.539401 lon=127.123682 tz=Asia/Seoul",
		"date: 2026-03-12",
		"astronomical dawn:",
		"nautical dawn:",
		"civil dawn:",
		"sunrise:",
		"transit:",
		"position at 09:00:",
		"crossing time for transit alt/az:",
		"annual crossings for transit alt/az:",
		"annual crossing 1:",
		"sunset:",
		"civil dusk:",
		"nautical dusk:",
		"astronomical dusk:",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected output to contain %q, got %q", fragment, text)
		}
	}
}

func TestWriteExampleReturnsWriterError(t *testing.T) {
	t.Parallel()

	date, err := exampleDate()
	if err != nil {
		t.Fatalf("exampleDate() error = %v", err)
	}

	counter := &countingWriter{}
	if err := writeExample(counter, date); err != nil {
		t.Fatalf("writeExample() error = %v", err)
	}

	for failAt := 1; failAt <= counter.writes; failAt++ {
		err := writeExample(&failingWriter{failAt: failAt}, date)
		if err == nil {
			t.Fatalf("writeExample() should return writer error at write %d", failAt)
		}
	}
}

func TestExampleDateUsesSeoulTimezone(t *testing.T) {
	t.Parallel()

	date, err := exampleDate()
	if err != nil {
		t.Fatalf("exampleDate() error = %v", err)
	}

	if got := date.Location().String(); got != "Asia/Seoul" {
		t.Fatalf("expected Asia/Seoul timezone, got %q", got)
	}
	if date.Format("2006-01-02") != "2026-03-12" {
		t.Fatalf("expected 2026-03-12, got %s", date.Format("2006-01-02"))
	}
}

func TestFormatTime(t *testing.T) {
	t.Parallel()

	if got := formatTime(nil); got != "n/a" {
		t.Fatalf("expected n/a for nil time, got %q", got)
	}

	at := time.Date(2026, time.March, 12, 9, 0, 0, 0, time.UTC)
	if got := formatTime(&at); got != at.Format(time.RFC3339) {
		t.Fatalf("expected RFC3339 time, got %q", got)
	}
}

func TestMainPrintsSolarEvents(t *testing.T) {
	t.Parallel()

	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	defer reader.Close()

	os.Stdout = writer
	defer func() {
		os.Stdout = originalStdout
	}()

	main()

	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() error = %v", err)
	}

	var output bytes.Buffer
	if _, err := io.Copy(&output, reader); err != nil {
		t.Fatalf("io.Copy() error = %v", err)
	}
	if !strings.Contains(output.String(), "annual crossings for transit alt/az:") {
		t.Fatalf("expected main() output to contain crossing line, got %q", output.String())
	}
}

type failingWriter struct {
	writes int
	failAt int
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == w.failAt {
		return 0, errors.New("write failed")
	}
	return len(p), nil
}

type countingWriter struct {
	writes int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++
	return len(p), nil
}
