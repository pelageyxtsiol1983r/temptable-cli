package main

import (
	"errors"
	"fmt"
	"strings"
)

// ErrStep reports a non-positive increment.
var ErrStep = errors.New("step must be greater than zero")

// ErrRange reports a start value past the end value.
var ErrRange = errors.New("from must not exceed to")

// Row holds one converted pair.
type Row struct {
	Celsius    float64
	Fahrenheit float64
}

// Generate builds the table rows, inclusive of both endpoints.
func Generate(from, to, step float64) ([]Row, error) {
	if step <= 0 {
		return nil, ErrStep
	}
	if from > to {
		return nil, ErrRange
	}
	rows := make([]Row, 0, 16)
	for c := from; c <= to+1e-9; c += step {
		rows = append(rows, Row{Celsius: c, Fahrenheit: c*9/5 + 32})
	}
	return rows, nil
}

// Format renders rows as two aligned columns.
func Format(rows []Row, decimals int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%8s %10s\n", "Celsius", "Fahrenheit")
	for _, r := range rows {
		fmt.Fprintf(&b, "%8.*f %10.*f\n", decimals, r.Celsius, decimals, r.Fahrenheit)
	}
	return b.String()
}
