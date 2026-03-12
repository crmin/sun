package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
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

	for _, failAt := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} {
		err := writeExample(&failingWriter{failAt: failAt}, date)
		if err == nil {
			t.Fatalf("writeExample() should return writer error at write %d", failAt)
		}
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
	if !strings.Contains(output.String(), "crossing time for transit alt/az:") {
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
