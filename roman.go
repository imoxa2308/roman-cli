package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrOutOfRange reports an integer outside the supported 1..3999 range.
var ErrOutOfRange = errors.New("value out of range: 1..3999")

// ErrInvalidNumeral reports a string that is not a canonical Roman numeral.
var ErrInvalidNumeral = errors.New("invalid roman numeral")

type numeralPair struct {
	value  int
	symbol string
}

var numeralTable = []numeralPair{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

// ToRoman converts an integer in the range 1..3999 to its Roman numeral form.
func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%w: got %d", ErrOutOfRange, n)
	}
	var b strings.Builder
	for _, pair := range numeralTable {
		for n >= pair.value {
			b.WriteString(pair.symbol)
			n -= pair.value
		}
	}
	return b.String(), nil
}

// FromRoman parses a Roman numeral and returns its integer value. Only
// canonical subtractive forms are accepted, so "IIII" and "IC" are rejected.
func FromRoman(s string) (int, error) {
	clean := strings.ToUpper(strings.TrimSpace(s))
	if clean == "" {
		return 0, fmt.Errorf("%w: empty input", ErrInvalidNumeral)
	}
	total := 0
	rest := clean
	for _, pair := range numeralTable {
		for strings.HasPrefix(rest, pair.symbol) {
			total += pair.value
			rest = rest[len(pair.symbol):]
		}
	}
	if rest != "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidNumeral, s)
	}
	canonical, err := ToRoman(total)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidNumeral, s)
	}
	if canonical != clean {
		return 0, fmt.Errorf("%w: %q is not canonical", ErrInvalidNumeral, s)
	}
	return total, nil
}

// Convert routes a value to the requested direction, either "roman" or "int".
func Convert(value, direction string) (string, error) {
	switch direction {
	case "roman":
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return "", fmt.Errorf("not an integer: %q", value)
		}
		return ToRoman(n)
	case "int":
		n, err := FromRoman(value)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(n), nil
	default:
		return "", fmt.Errorf("unsupported direction %q", direction)
	}
}
