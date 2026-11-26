package globpatternmatchergo

import "testing"

func TestLiteralMatch(t *testing.T) {
	m := New([]string{"foo.txt"})
	if !m.Match("foo.txt", false) {
		t.Fatal("expected foo.txt to match")
	}
	if m.Match("bar.txt", false) {
		t.Fatal("expected bar.txt not to match")
	}
}

func TestUnanchoredMatchesAnyDepth(t *testing.T) {
	m := New([]string{"foo.txt"})
	if !m.Match("a/b/foo.txt", false) {
		t.Fatal("unanchored pattern should match at any depth")
	}
}

func TestAnchoredMatchesOnlyRoot(t *testing.T) {
	m := New([]string{"/foo.txt"})
	if !m.Match("foo.txt", false) {
		t.Fatal("anchored pattern should match at root")
	}
	if m.Match("a/foo.txt", false) {
		t.Fatal("anchored pattern should not match nested path")
	}
}

func TestSlashAnchorsPattern(t *testing.T) {
	m := New([]string{"a/b"})
	if !m.Match("a/b", false) {
		t.Fatal("expected a/b to match")
	}
	if m.Match("x/a/b", false) {
		t.Fatal("pattern containing a slash is root-anchored")
	}
}

func TestDirectoryOnly(t *testing.T) {
	m := New([]string{"build/"})
	if !m.Match("build", true) {
		t.Fatal("directory-only pattern should match a directory")
	}
	if m.Match("build", false) {
		t.Fatal("directory-only pattern should not match a file")
	}
}

func TestNegation(t *testing.T) {
	m := New([]string{"*.log", "!keep.log"})
	if !m.Match("a.log", false) {
		t.Fatal("expected a.log to be ignored")
	}
	if m.Match("keep.log", false) {
		t.Fatal("negation should un-ignore keep.log")
	}
}

func TestNegationOrderMatters(t *testing.T) {
	// Later patterns win, so this re-ignores keep.log.
	m := New([]string{"!keep.log", "*.log"})
	if !m.Match("keep.log", false) {
		t.Fatal("later pattern should override earlier negation")
	}
}

func TestStarWithinSegment(t *testing.T) {
	m := New([]string{"*.txt"})
	if !m.Match("notes.txt", false) {
		t.Fatal("expected notes.txt to match")
	}
	if m.Match("notes.md", false) {
		t.Fatal("expected notes.md not to match")
	}
}

func TestQuestionMark(t *testing.T) {
	m := New([]string{"file?.txt"})
	if !m.Match("file1.txt", false) {
		t.Fatal("expected file1.txt to match")
	}
	if m.Match("file12.txt", false) {
		t.Fatal("? should match exactly one character")
	}
}

func TestDoubleStarMatchesZeroOrMore(t *testing.T) {
	m := New([]string{"a/**/b"})
	if !m.Match("a/b", false) {
		t.Fatal("** should match zero segments")
	}
	if !m.Match("a/x/y/b", false) {
		t.Fatal("** should match multiple segments")
	}
}

func TestCommentsAndBlankLinesSkipped(t *testing.T) {
	m := New([]string{"# comment", "", "   ", "real.txt"})
	if len(m.patterns) != 1 {
		t.Fatalf("expected 1 compiled pattern, got %d", len(m.patterns))
	}
	if !m.Match("real.txt", false) {
		t.Fatal("expected real.txt to match")
	}
}

func TestEmptyPathDoesNotMatch(t *testing.T) {
	m := New([]string{"*"})
	if m.Match("", false) {
		t.Fatal("empty path should not match")
	}
}

func TestBareExclamationIgnored(t *testing.T) {
	m := New([]string{"!"})
	if len(m.patterns) != 0 {
		t.Fatalf("bare '!' should be ignored, got %d patterns", len(m.patterns))
	}
}

func TestStarMatchesEmpty(t *testing.T) {
	m := New([]string{"pre*post"})
	if !m.Match("prepost", false) {
		t.Fatal("* should match empty string")
	}
}

func TestNestedDirectoryOnly(t *testing.T) {
	m := New([]string{"src/build/"})
	if !m.Match("src/build", true) {
		t.Fatal("expected src/build directory to match")
	}
	if m.Match("other/src/build", true) {
		t.Fatal("anchored directory pattern should not match elsewhere")
	}
}
