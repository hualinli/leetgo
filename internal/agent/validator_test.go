package agent

import (
	"strings"
	"testing"
)

func TestValidateRangeSumQueries(t *testing.T) {
	validCases := []string{
		"2 1\r\n0 -10\r\n0 1\r\n",
		"1 1\n0\n0 0\n",
		"5 2\n1 -1000000000 1000000000 0 42\n0 4\n2 2",
	}
	for _, tc := range validCases {
		if err := ValidateProblemInput("range-sum-queries", tc); err != nil {
			t.Fatalf("expected valid input %q, got err = %v", tc, err)
		}
	}

	invalidCases := []struct {
		name  string
		slug  string
		input string
	}{
		{"generic whitespace only", "two-sum-sorted", "   \n\t "},
		{"generic nul byte", "two-sum-sorted", "1\x00\n"},
		{"empty", "range-sum-queries", ""},
		{"nul byte", "range-sum-queries", "1 1\n1\x00\n0 0"},
		{"too large", "range-sum-queries", strings.Repeat("1 ", MaxDiagnosticInputBytes)},
		{"leading zero in header", "range-sum-queries", "01 1\n1\n0 0"},
		{"octal ambiguity", "range-sum-queries", "1 1\n010\n0 0"},
		{"signed leading zero", "range-sum-queries", "1 1\n-08\n0 0"},
		{"leading zero in query", "range-sum-queries", "1 1\n1\n+00 0"},
		{"single line", "range-sum-queries", "1 1 2 0 0"},
		{"extra header field", "range-sum-queries", "2 1 1\n2\n0 1"},
		{"split array", "range-sum-queries", "2 1\n1\n2 0 1"},
		{"split query", "range-sum-queries", "2 2\n1 2\n0\n1 0 1"},
		{"n zero", "range-sum-queries", "0 1\n0 0"},
		{"q zero", "range-sum-queries", "1 0\n5"},
		{"token count mismatch", "range-sum-queries", "2 1\n1 2\n0 1 9"},
		{"value out of range", "range-sum-queries", "1 1\n1000000001\n0 0"},
		{"l > r", "range-sum-queries", "2 1\n1 2\n1 0"},
		{"r >= n", "range-sum-queries", "2 1\n1 2\n0 2"},
		{"negative l", "range-sum-queries", "2 1\n1 2\n-1 1"},
		{"non-integer", "range-sum-queries", "2 1\nabc 2\n0 1"},
	}
	for _, tc := range invalidCases {
		if err := ValidateProblemInput(tc.slug, tc.input); err == nil {
			t.Fatalf("case %s: expected validation error for %q", tc.name, tc.input)
		}
	}
}
