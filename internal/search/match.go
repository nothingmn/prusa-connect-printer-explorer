// Package search holds the in-memory searchable set: one lower-cased haystack per
// record, the matcher FR-11 fixes, the five filters, the six sort keys and the
// page window.
//
// Nothing here knows where a record came from. The caller's visible set is applied
// when the table is built, never built into it.
package search

import "strings"

// Match answers whether one display name satisfies one query.
//
// A query with no '*' and no '?' is a case-insensitive substring of the whole
// name. A query with either is ONE glob over the whole name: '*' matches any run
// of characters including the folder separator, '?' matches exactly one, and the
// pattern is anchored at both ends because FR-11 says "over the whole display
// name". Never split on spaces, never AND the terms, never anchored to a word.
//
// A malformed pattern never errors and never silently matches nothing: '[', ']'
// and '\' are literal characters with no set syntax at all, an unclosed '[' is a
// literal '[', and a query of only '*' matches every row exactly as an empty query
// does.
func Match(name, query string) bool {
	return matchLowered(strings.ToLower(name), strings.ToLower(query))
}

// matchLowered is Match with both halves already folded, which is what the table
// does: it holds one lower-cased haystack and folds the query once per request.
func matchLowered(name, query string) bool {
	switch {
	case query == "":
		return true
	case query == "*":
		// A query of only '*' matches every row, and it is the one pattern the
		// fast paths below must not be asked to prove.
		return true
	case !strings.ContainsAny(query, "*?"):
		return strings.Contains(name, query)
	}

	// Two literal fast paths, each a whole-name implementation of the same glob
	// and worth about 2.3x: abc* is a prefix test and *abc is a suffix test.
	if prefix, ok := trailingStar(query); ok {
		return strings.HasPrefix(name, prefix)
	}

	if suffix, ok := leadingStar(query); ok {
		return strings.HasSuffix(name, suffix)
	}

	return glob(name, query)
}

// trailingStar reports whether the pattern is exactly one literal run followed by
// one star — abc* — and answers the literal run.
func trailingStar(pattern string) (string, bool) {
	if !strings.HasSuffix(pattern, "*") || strings.Count(pattern, "*") != 1 {
		return "", false
	}

	literal := pattern[:len(pattern)-1]
	if strings.ContainsAny(literal, "*?") {
		return "", false
	}

	return literal, true
}

// leadingStar reports whether the pattern is exactly one star followed by one
// literal run — *abc — and answers the literal run.
func leadingStar(pattern string) (string, bool) {
	if !strings.HasPrefix(pattern, "*") || strings.Count(pattern, "*") != 1 {
		return "", false
	}

	literal := pattern[1:]
	if strings.ContainsAny(literal, "*?") {
		return "", false
	}

	return literal, true
}

// glob is the whole-name matcher: one star matches any run of characters, one
// question mark matches exactly one, and everything else matches itself.
//
// It walks both strings once with a remembered star to backtrack to, so a pattern
// such as *a*b*c costs one pass rather than one recursion per candidate.
func glob(name, pattern string) bool {
	subject := []rune(name)
	matcher := []rune(pattern)

	var (
		at, patternAt   int
		star, restartAt int
	)

	star = -1

	for at < len(subject) {
		switch {
		case patternAt < len(matcher) && matcher[patternAt] == '*':
			star = patternAt
			restartAt = at
			patternAt++
		case patternAt < len(matcher) && (matcher[patternAt] == '?' || matcher[patternAt] == subject[at]):
			at++
			patternAt++
		case star >= 0:
			// The last star takes one more character and the pattern after it is
			// tried again from there.
			restartAt++
			at = restartAt
			patternAt = star + 1
		default:
			return false
		}
	}

	for patternAt < len(matcher) && matcher[patternAt] == '*' {
		patternAt++
	}

	return patternAt == len(matcher)
}

// WithoutFastPaths is the same matcher with the two prefix and suffix fast paths
// removed, exported so a test can prove the two forms agree on every record of a
// table (§15.1's TestFastPathsEquivalent). Nothing in the module calls it.
func WithoutFastPaths(name, query string) bool {
	subject := strings.ToLower(name)
	pattern := strings.ToLower(query)

	switch {
	case pattern == "" || pattern == "*":
		return true
	case !strings.ContainsAny(pattern, "*?"):
		return strings.Contains(subject, pattern)
	}

	return glob(subject, pattern)
}
