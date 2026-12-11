package validanagram

import "testing"

func TestIsAnagram(t *testing.T) {
	for _, tc := range []struct {
		s, t string
		want bool
	}{
		{"anagram", "nagaram", true},
		{"rat", "car", false},
		{"a", "a", true},
		{"a", "b", false},
		{"a", "aa", false},
		{"ab", "ba", true},
		{"aab", "abb", false},
		{"zzza", "azzz", true},
		{"abc", "abd", false},
	} {
		if got := isAnagram(tc.s, tc.t); got != tc.want {
			t.Errorf("isAnagram(%q, %q) = %t; want %t", tc.s, tc.t, got, tc.want)
		}
	}
}
