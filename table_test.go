package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGenerateEndpoints(t *testing.T) {
	rows, err := Generate(0, 100, 10)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if len(rows) != 11 {
		t.Fatalf("expected 11 rows, got %d", len(rows))
	}
	if rows[0].Fahrenheit != 32 {
		t.Errorf("expected 32 at 0C, got %v", rows[0].Fahrenheit)
	}
	last := rows[len(rows)-1]
	if last.Celsius != 100 || last.Fahrenheit != 212 {
		t.Errorf("unexpected last row: %+v", last)
	}
}

func TestGenerateRejectsStep(t *testing.T) {
	if _, err := Generate(0, 10, 0); !errors.Is(err, ErrStep) {
		t.Errorf("expected ErrStep, got %v", err)
	}
}

func TestGenerateRejectsRange(t *testing.T) {
	if _, err := Generate(20, 10, 5); !errors.Is(err, ErrRange) {
		t.Errorf("expected ErrRange, got %v", err)
	}
}

func TestFormatColumns(t *testing.T) {
	out := Format([]Row{{Celsius: 0, Fahrenheit: 32}}, 1)
	if !strings.Contains(out, "Celsius") || !strings.Contains(out, "Fahrenheit") {
		t.Fatalf("missing header: %q", out)
	}
	if !strings.Contains(out, "32.0") {
		t.Errorf("missing converted value: %q", out)
	}
}

func TestParseSpecValid(t *testing.T) {
	spec, err := ParseSpec(strings.NewReader("-40 40 20\n"))
	if err != nil {
		t.Fatalf("ParseSpec returned error: %v", err)
	}
	if spec.From != -40 || spec.To != 40 || spec.Step != 20 {
		t.Errorf("unexpected spec: %+v", spec)
	}
}

func TestParseSpecWrongFields(t *testing.T) {
	if _, err := ParseSpec(strings.NewReader("0 100\n")); err == nil {
		t.Fatal("expected an error for a short spec")
	}
}

func TestParseSpecNonNumeric(t *testing.T) {
	if _, err := ParseSpec(strings.NewReader("0 hot 10\n")); err == nil {
		t.Fatal("expected an error for a non-numeric field")
	}
}

func TestRunFlags(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--from", "0", "--to", "20", "--step", "10", "--decimals", "0"}, strings.NewReader(""), &buf); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(buf.String(), "68") {
		t.Errorf("expected 68 in output, got %q", buf.String())
	}
}

func TestRunStdin(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--stdin", "--decimals", "2"}, strings.NewReader("0 10 5\n"), &buf); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(buf.String(), "50.00") {
		t.Errorf("expected 50.00 in output, got %q", buf.String())
	}
}

func TestRunBadDecimals(t *testing.T) {
	if err := run([]string{"--decimals", "9"}, strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error for out-of-range decimals")
	}
}
