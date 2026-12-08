// Package textfilter censors filtered words and phrases in text players write
package textfilter

import (
	"strings"
	"unicode"
)

// Filter replaces filtered words and phrases with asterisks. Its zero value, or one made from no
// entries, filters nothing.
type Filter struct {
	// phrases holds each filtered entry as its lowercased words, indexed by its first word; a
	// single word is a phrase of one
	phrases map[string][][]string
	size    int
}

// Size is how many entries the filter matches
func (f *Filter) Size() int {
	if f == nil {
		return 0
	}
	return f.size
}

// New makes a filter for the given entries, each a word or a phrase of several words. Matching
// ignores case and is by whole word: with "bad" filtered, "Bad" is censored but "badge" is not.
// A phrase matches its words in order with anything that isn't a letter or digit between them, so
// "two words" also catches "Two  words" and "two-words", but not "two other words".
func New(entries []string) *Filter {
	f := &Filter{phrases: make(map[string][][]string, len(entries))}
	for _, entry := range entries {
		words := splitWords(strings.ToLower(entry))
		if len(words) == 0 {
			continue
		}
		f.phrases[words[0]] = append(f.phrases[words[0]], words)
		f.size++
	}
	return f
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

func splitWords(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
}

// span is where a word is in a text, as rune indexes
type span struct{ start, end int }

// Filter returns text with every letter and digit of each filtered word and phrase replaced by an
// asterisk; everything else, such as the spaces between a phrase's words, is left as it is
func (f *Filter) Filter(text string) string {
	if f == nil || len(f.phrases) == 0 {
		return text
	}

	runes := []rune(text)
	var spans []span
	var words []string
	for i := 0; i < len(runes); {
		if !isWordRune(runes[i]) {
			i++
			continue
		}
		start := i
		for i < len(runes) && isWordRune(runes[i]) {
			i++
		}
		spans = append(spans, span{start, i})
		words = append(words, strings.ToLower(string(runes[start:i])))
	}

	// Every word covered by any match is censored, so overlapping matches all count
	censored := make([]bool, len(words))
	matched := false
	for i, word := range words {
		for _, phrase := range f.phrases[word] {
			if matchesAt(words, i, phrase) {
				matched = true
				for j := i; j < i+len(phrase); j++ {
					censored[j] = true
				}
			}
		}
	}
	if !matched {
		return text // unchanged to the byte, even where it isn't valid UTF-8
	}

	for i, s := range spans {
		if censored[i] {
			for j := s.start; j < s.end; j++ {
				runes[j] = '*'
			}
		}
	}
	return string(runes)
}

func matchesAt(words []string, i int, phrase []string) bool {
	if i+len(phrase) > len(words) {
		return false
	}
	for j, w := range phrase {
		if words[i+j] != w {
			return false
		}
	}
	return true
}
