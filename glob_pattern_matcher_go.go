// Package globpatternmatchergo implements gitignore-style glob matching for file
// paths. It supports negation ("!pattern"), directory-only patterns (trailing
// "/"), and root-anchored patterns (leading "/").
//
// The matcher is intentionally independent of the filesystem: it answers the
// question "would this path be ignored?" given a list of patterns and a
// path string. Callers that need to walk a tree can consult the matcher for
// each candidate path.
package globpatternmatchergo

import (
	"strings"
)

// Matcher holds an ordered list of compiled patterns. Order matters: later
// patterns override earlier ones, which is what makes negation useful.
type Matcher struct {
	patterns []pattern
}

// pattern is one compiled ignore rule.
type pattern struct {
	// negate is true when the rule begins with '!'.
	negate bool
	// dirOnly is true when the rule ends with '/'.
	dirOnly bool
	// anchored is true when the rule contains a '/' anywhere other than a
	// trailing slash, or begins with '/'. Anchored rules match from the root
	// of the path; unanchored rules match any path segment.
	anchored bool
	// segments are the literal/glob segments of the pattern, with the
	// leading and trailing slashes stripped.
	segments []string
}

// New compiles patterns into a Matcher. Empty lines and lines that are only
// whitespace are skipped, matching gitignore behaviour. A line consisting of
// just '!' is also skipped because it cannot negate anything meaningful.
func New(patterns []string) *Matcher {
	m := &Matcher{}
	for _, raw := range patterns {
		p, ok := compile(raw)
		if !ok {
			continue
		}
		m.patterns = append(m.patterns, p)
	}
	return m
}

// compile turns one gitignore-style line into a pattern. The second return
// value is false when the line should be ignored entirely.
func compile(line string) (pattern, bool) {
	// Trim only trailing whitespace; leading whitespace is significant in
	// gitignore and we keep that behaviour rather than guessing.
	line = strings.TrimRight(line, " \t\r\n")
	if line == "" {
		return pattern{}, false
	}
	// A line starting with '#' is a comment.
	if strings.HasPrefix(line, "#") {
		return pattern{}, false
	}

	var p pattern
	if strings.HasPrefix(line, "!") {
		p.negate = true
		line = line[1:]
		if line == "" {
			return pattern{}, false
		}
	}

	if strings.HasSuffix(line, "/") {
		p.dirOnly = true
		line = strings.TrimSuffix(line, "/")
	}

	// A leading slash anchors the pattern to the root. A slash elsewhere
	// (except a trailing one we already removed) also anchors: gitignore
	// treats "foo/bar" as root-relative, while "foo" matches at any depth.
	if strings.HasPrefix(line, "/") {
		p.anchored = true
		line = strings.TrimPrefix(line, "/")
	} else if strings.Contains(line, "/") {
		p.anchored = true
	}

	if line == "" {
		return pattern{}, false
	}

	p.segments = strings.Split(line, "/")
	return p, true
}

// Match reports whether path is ignored by the matcher. The path is expected
// to use forward slashes and to be relative to the directory the patterns
// were collected from. isDir says whether the path names a directory; this
// matters for directory-only rules.
func (m *Matcher) Match(path string, isDir bool) bool {
	path = strings.Trim(path, "/")
	if path == "" {
		return false
	}
	parts := strings.Split(path, "/")
	ignored := false
	for _, p := range m.patterns {
		if p.matches(parts, isDir) {
			ignored = !p.negate
		}
	}
	return ignored
}

// matches reports whether a single compiled pattern matches the path parts.
func (p pattern) matches(parts []string, isDir bool) bool {
	if p.dirOnly && !isDir {
		return false
	}
	if len(p.segments) == 0 {
		return false
	}

	if p.anchored {
		return matchSegments(p.segments, parts)
	}

	// Unanchored: the pattern may match starting at any segment boundary.
	// A single-segment pattern such as "*.log" matches a file at any depth.
	for i := 0; i < len(parts); i++ {
		if matchSegments(p.segments, parts[i:]) {
			return true
		}
	}
	return false
}

// matchSegments matches a sequence of pattern segments against path segments,
// requiring the whole path to be consumed. '*' and '?' are supported inside a
// segment; '**' as a full segment matches zero or more path segments.
func matchSegments(pat, parts []string) bool {
	if len(pat) == 0 {
		return len(parts) == 0
	}

	if pat[0] == "**" {
		// '**' consumes zero or more segments. Try every split.
		for i := 0; i <= len(parts); i++ {
			if matchSegments(pat[1:], parts[i:]) {
				return true
			}
		}
		return false
	}

	if len(parts) == 0 {
		return false
	}
	if !matchSegment(pat[0], parts[0]) {
		return false
	}
	return matchSegments(pat[1:], parts[1:])
}

// matchSegment matches a single pattern segment against a single path segment
// using '*' (any run, including empty) and '?' (exactly one character).
// We implement a small backtracking matcher rather than pulling in a regexp
// dependency, so the library stays standard-library only and predictable.
func matchSegment(pat, s string) bool {
	// Iterative wildcard match with backtracking.
	pi, si := 0, 0
	star := -1
	starMatch := 0
	for si < len(s) {
		switch {
		case pi < len(pat) && (pat[pi] == '?' || pat[pi] == s[si]):
			pi++
			si++
		case pi < len(pat) && pat[pi] == '*':
			star = pi
			starMatch = si
			pi++
		case star != -1:
			pi = star + 1
			starMatch++
			si = starMatch
		default:
			return false
		}
	}
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	return pi == len(pat)
}
