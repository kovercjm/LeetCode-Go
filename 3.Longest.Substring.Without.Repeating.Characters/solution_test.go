package longestsubstring

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		s string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"a", 1},
		{"abba", 2},
		{"dvdf", 3},
		{"tmmzuxt", 5},
		{" ", 1},
		{"a b!a", 4},
		{"0123456789", 10},
		{"abcdef", 6},
	}
	for _, tc := range tests {
		if got := lengthOfLongestSubstring(tc.s); got != tc.want {
			t.Errorf("lengthOfLongestSubstring(%q) = %d; want %d", tc.s, got, tc.want)
		}
	}
}
