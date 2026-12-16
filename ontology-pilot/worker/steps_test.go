package main

import "testing"

func TestCheck(t *testing.T) {
	for name, c := range map[string]struct {
		raw, expected string
		correct       bool
	}{
		"right number":       {`["[{\"count\":45}]"]`, "45", true},
		"wrong number":       {`["[{\"count\":44}]"]`, "45", false},
		"right name":         {`["[{\"name\":\"Laptops\",\"revenue\":706630.0}]"]`, "Laptops", true},
		"only in second row": {`["[{\"name\":\"Phones\"},{\"name\":\"Laptops\"}]"]`, "Laptops", false},
		"no rows":            {`["[]"]`, "45", false},
		"no answer":          {`null`, "45", false},
	} {
		if _, got := check([]byte(c.raw), c.expected); got != c.correct {
			t.Errorf("%s: got %v, want %v", name, got, c.correct)
		}
	}
}
