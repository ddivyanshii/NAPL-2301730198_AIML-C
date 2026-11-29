package main

import (
	"errors"
	"math"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		name      string
		a, b      float64
		want      float64
		wantError error
	}{
		{name: "positive integers", a: 20, b: 4, want: 5},
		{name: "negative numerator", a: -15, b: 3, want: -5},
		{name: "decimal quotient", a: 7, b: 2, want: 3.5},
		{name: "division by zero", a: 10, b: 0, wantError: ErrDivideByZero},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := divide(tc.a, tc.b)
			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) {
					t.Fatalf("expected error %v, got %v", tc.wantError, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("divide(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestSquareRoot(t *testing.T) {
	tests := []struct {
		name      string
		input     float64
		want      float64
		wantError error
	}{
		{name: "perfect square", input: 36, want: 6},
		{name: "zero", input: 0, want: 0},
		{name: "negative input", input: -16, wantError: ErrNegativeSqrt},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := squareRoot(tc.input)
			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) {
					t.Fatalf("expected error %v, got %v", tc.wantError, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("squareRoot(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseNumber(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int
		wantErr bool
	}{
		{name: "valid positive", raw: "256", want: 256},
		{name: "valid negative with spaces", raw: "  -42  ", want: -42},
		{name: "empty string", raw: "", wantErr: true},
		{name: "whitespace only", raw: "   ", wantErr: true},
		{name: "non-numeric text", raw: "twelve", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseNumber(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("parseNumber(%q) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
}
