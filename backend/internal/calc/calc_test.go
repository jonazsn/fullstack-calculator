package calc

import (
	"errors"
	"math"
	"testing"
)

func ptr(f float64) *float64 { return &f }

func TestCalculate(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		a    float64
		b    *float64
		want float64
		err  error
	}{
		{"add", Add, 2, ptr(3), 5, nil},
		{"subtract", Subtract, 2, ptr(5), -3, nil},
		{"multiply", Multiply, 4, ptr(2.5), 10, nil},
		{"divide", Divide, 9, ptr(3), 3, nil},
		{"divide by zero", Divide, 1, ptr(0), 0, ErrDivisionByZero},
		{"power", Power, 2, ptr(10), 1024, nil},
		{"power negative base fractional exp", Power, -8, ptr(0.5), 0, ErrNotFinite},
		{"zero to negative power", Power, 0, ptr(-1), 0, ErrNotFinite},
		{"sqrt", Sqrt, 81, nil, 9, nil},
		{"sqrt negative", Sqrt, -4, nil, 0, ErrNegativeSqrt},
		{"percentage", Percentage, 15, ptr(200), 30, nil},
		{"overflow", Multiply, math.MaxFloat64, ptr(10), 0, ErrNotFinite},
		{"missing b", Add, 1, nil, 0, ErrMissingOperand},
		{"unknown op", Operation("mod"), 1, ptr(1), 0, ErrInvalidOperation},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tc.op, tc.a, tc.b)
			if !errors.Is(err, tc.err) {
				t.Fatalf("error = %v, want %v", err, tc.err)
			}
			if err == nil && got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
