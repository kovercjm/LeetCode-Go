package validparentheses

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		s string
		want bool
	}{
		{"()", true},
		{"()[]{}", true},
		{"(]", false},
		{"([])", true},
		{"([)]", false},
		{"(", false},
		{")", false},
		{"}{", false},
		{"((()))", true},
		{"{[()]}", true},
		{"(()", false},
		{"())", false},
		{"[({})]{}", true},
	}
	for _, tc := range tests {
		if got := isValid(tc.s); got != tc.want {
			t.Errorf("isValid(%q) = %v; want %v", tc.s, got, tc.want)
		}
	}
}
