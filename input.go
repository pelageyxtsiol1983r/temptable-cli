package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Spec is a range read from a single input line.
type Spec struct {
	From float64
	To   float64
	Step float64
}

// ParseSpec scans one line shaped like "from to step".
func ParseSpec(r io.Reader) (Spec, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return Spec{}, err
		}
		return Spec{}, fmt.Errorf("empty spec: expected \"from to step\"")
	}
	fields := strings.Fields(scanner.Text())
	if len(fields) != 3 {
		return Spec{}, fmt.Errorf("expected 3 fields, got %d", len(fields))
	}
	values := make([]float64, 3)
	for i, field := range fields {
		value, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return Spec{}, fmt.Errorf("field %d: %w", i+1, err)
		}
		values[i] = value
	}
	return Spec{From: values[0], To: values[1], Step: values[2]}, nil
}
