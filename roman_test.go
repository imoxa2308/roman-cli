package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
		{14, "XIV"},
		{40, "XL"},
		{90, "XC"},
		{400, "CD"},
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

func TestFromRoman(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"I", 1},
		{"iv", 4},
		{"MCMLXXXVII", 1987},
		{"  MMMCMXCIX  ", 3999},
	}
	for _, tc := range cases {
		got, err := FromRoman(tc.in)
		if err != nil {
			t.Fatalf("FromRoman(%q) returned error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("FromRoman(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestFromRomanRejectsNonCanonical(t *testing.T) {
	for _, in := range []string{"", "IIII", "IC", "VX", "MMMM", "hello"} {
		if _, err := FromRoman(in); !errors.Is(err, ErrInvalidNumeral) {
			t.Errorf("FromRoman(%q) error = %v, want ErrInvalidNumeral", in, err)
		}
	}
}

func TestConvertRoundTrip(t *testing.T) {
	roman, err := Convert("1987", "roman")
	if err != nil || roman != "MCMLXXXVII" {
		t.Fatalf("Convert to roman = %q, %v", roman, err)
	}
	back, err := Convert(roman, "int")
	if err != nil || back != "1987" {
		t.Fatalf("Convert to int = %q, %v", back, err)
	}
}

func TestParseOptions(t *testing.T) {
	opts, err := parseOptions([]string{"1987", "--to", "roman"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if opts.value != "1987" || opts.direction != "roman" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestParseOptionsRejects(t *testing.T) {
	cases := [][]string{
		{},
		{"1987", "--to", "hex"},
		{"1987", "extra"},
		{"1987", "--bogus"},
	}
	for _, args := range cases {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("parseOptions(%v) expected error", args)
		}
	}
}

func TestRunPrintsResult(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"1987", "--to", "roman"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %s", code, stderr.String())
	}
	if got := stdout.String(); got != "MCMLXXXVII\n" {
		t.Fatalf("stdout = %q", got)
	}
}

func TestRunRemote(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req convertRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if req.Value != "1987" || req.Direction != "roman" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(convertResponse{Result: "MCMLXXXVII"})
	}))
	defer server.Close()

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"1987", "--to", "roman", "--remote", server.URL}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %s", code, stderr.String())
	}
	if got := stdout.String(); got != "MCMLXXXVII\n" {
		t.Fatalf("stdout = %q", got)
	}
}
