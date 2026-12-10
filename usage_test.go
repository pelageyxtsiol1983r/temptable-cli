package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunUnknownFlag(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"--nope"}, strings.NewReader(""), &buf)
	if err == nil {
		t.Fatal("expected an error for an unknown flag")
	}
	if buf.Len() != 0 {
		t.Errorf("expected no table output, got %q", buf.String())
	}
}

func TestRunExtraArgument(t *testing.T) {
	if err := run([]string{"extra"}, strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error for a stray positional argument")
	}
}
