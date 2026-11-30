package calc

import (
	"errors"
	"testing"
)

func TestEval(t *testing.T) {
	cases := map[string]float64{
		"1+2":           3,
		"2 + 3 * 4":     14,
		"(2 + 3) * 4":   20,
		"10 / 4":        2.5,
		"-3 + 5":        2,
		"2 * -(1 + 1)":  -4,
		"1.5 * 2 - 0.5": 2.5,
	}
	for expr, want := range cases {
		got, err := Eval(expr)
		if err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		if got != want {
			t.Errorf("Eval(%q) = %v, want %v", expr, got, want)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	for _, expr := range []string{"", "1 +", "(1 + 2", "1 2", "abc"} {
		if _, err := Eval(expr); err == nil {
			t.Errorf("Eval(%q): want an error", expr)
		}
	}
	if _, err := Eval("1 / 0"); !errors.Is(err, ErrDivisionByZero) {
		t.Errorf("Eval(1 / 0): got %v, want ErrDivisionByZero", err)
	}
}
