package main

import (
	"errors"
	"testing"
)

func TestToRoman(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{1, "I"},
		{4, "IV"},
		{9, "IX"},
		{40, "XL"},
		{1987, "MCMLXXXVII"},
		{3999, "MMMCMXCIX"},
	}
	for _, tc := range cases {
		got, err := ToRoman(tc.in)
		if err != nil {
			t.Fatalf("ToRoman(%d) returned error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("ToRoman(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestToRomanRejectsOutOfRange(t *testing.T) {
	for _, n := range []int{0, -3, 4000} {
		if _, err := ToRoman(n); !errors.Is(err, ErrOutOfRange) {
			t.Errorf("ToRoman(%d) error = %v, want ErrOutOfRange", n, err)
		}
	}
}

func TestFromRomanRejectsNonCanonical(t *testing.T) {
	for _, in := range []string{"", "IIII", "IC", "MMMM"} {
		if _, err := FromRoman(in); !errors.Is(err, ErrInvalidNumeral) {
			t.Errorf("FromRoman(%q) error = %v, want ErrInvalidNumeral", in, err)
		}
	}
}
