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
	date := time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)

	if err := writeExample(&output, date); err != nil {
		t.Fatalf("writeExample() error = %v", err)
	}
	text := output.String()
	for _, fragment := range []string{
		"astronomical dawn:",
		"sunrise:",
		"transit:",
		"sunset:",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected output to contain %q, got %q", fragment, text)
		}
	}
}

func TestWriteExampleReturnsWriterError(t *testing.T) {
	t.Parallel()

	date := time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)
	for _, failAt := range []int{1, 2, 3, 4} {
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
	if !strings.Contains(output.String(), "transit:") {
		t.Fatalf("expected main() output to contain transit line, got %q", output.String())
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
