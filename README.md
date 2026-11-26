# glob_pattern_matcher_go

Matches file paths against gitignore-style glob patterns with negation,
directory-only, and root-anchored semantics.

```go
package main

import (
	"fmt"

	globpatternmatchergo "example/glob_pattern_matcher_go"
)

func main() {
	m := globpatternmatchergo.New([]string{
		"*.log",
		"!keep.log",
		"build/",
		"/secret.txt",
	})

	fmt.Println(m.Match("app.log", false))    // true
	fmt.Println(m.Match("keep.log", false))   // false
	fmt.Println(m.Match("build", true))       // true
	fmt.Println(m.Match("a/secret.txt", false)) // false
}
```

## Why this exists

Gitignore matching is easy to get almost right and hard to get exactly right.
The three rules that trip people up are negation ordering, the trailing slash
that restricts a rule to directories, and the leading slash that anchors a rule
to the root. This library encodes those three rules directly rather than
translating them into regular expressions, so the behaviour is easy to read in
the source. The trade-off is that it is not a full gitignore implementation:
character classes (`[abc]`) and escaped `!`/`#` are not supported. If you need
those, this is not the library for you.

## The awkward edge

A pattern that contains a slash anywhere except at the end is treated as
root-anchored. That means `a/b` matches `a/b` but not `x/a/b`, while a bare
`b` matches `b` at any depth. This mirrors gitignore and is the single most
surprising rule for callers who expect every pattern to be unanchored.

## API

- `New(patterns []string) *Matcher` — compile a list of gitignore-style lines.
- `(*Matcher).Match(path string, isDir bool) bool` — report whether `path` is
  ignored. `path` is relative, uses forward slashes, and `isDir` says whether
  it names a directory.

Empty lines, whitespace-only lines, and lines starting with `#` are skipped.
A line consisting of only `!` is also skipped.
