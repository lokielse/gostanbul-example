// Package validate normalizes and checks user input for bookmarks.
package validate

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxTitle is the longest title accepted, in characters.
const MaxTitle = 120

var (
	ErrURL   = errors.New("url must be an absolute http or https URL")
	ErrTitle = errors.New("title must be 1 to 120 characters")
	ErrTag   = errors.New("tags may only contain letters, digits and dashes")
)

// URL checks that raw is an absolute http(s) URL and returns it with a
// lower-case scheme and host.
func URL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", ErrURL
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", ErrURL
	}
	if u.Host == "" {
		return "", ErrURL
	}
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}

// Title trims s and checks its length.
func Title(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > MaxTitle {
		return "", ErrTitle
	}
	return s, nil
}

// Tags lower-cases, de-duplicates and sorts tags.
func Tags(tags []string) ([]string, error) {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		for _, r := range t {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' {
				return nil, ErrTag
			}
		}
		out = append(out, t)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
