package core

import "testing"

func TestVerCode(t *testing.T) {
	for v, want := range map[string]int{"1.20": 12000, "1.20.1": 12001, "1.21.11": 12111, "26.4.1": 260401, "26.1.99": 260199, "26.4": 260400} {
		if got := verCode(v); got != want {
			t.Errorf("%s: %d want %d", v, got, want)
		}
	}
}
