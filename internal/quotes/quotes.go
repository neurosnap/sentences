// Package quotes distinguishes closing quotes from apostrophes in words.
package quotes

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// StartsSuffix reports whether an apostrophe introduces a word suffix, as in Jr.'s.
func StartsSuffix(s string) bool {
	r, n := utf8.DecodeRuneInString(s)
	switch r {
	case '\'', '’', 'ʼ', '＇':
		next, _ := utf8.DecodeRuneInString(s[n:])
		return unicode.IsLetter(next)
	}
	return false
}

// HasClosingSingleQuote also checks later quotes in the same word (Jr.'s.'[1]).
func HasClosingSingleQuote(s string) bool {
	for {
		i := strings.Index(s, ".'")
		if i < 0 {
			return false
		}
		s = s[i+1:]
		if !StartsSuffix(s) {
			return true
		}
	}
}
