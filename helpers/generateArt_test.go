package helpers

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// Go runs tests from inside helpers/, but the banner path is relative to the root,
// so we move up one folder before any test runs
func TestMain(m *testing.M) {
	os.Chdir("..")
	os.Exit(m.Run()) // run all the tests and pass their result back to Go
}

// removes the spaces at the end of every row, so the expected art
// doesn't need invisible trailing spaces
func trimRows(s string) string {
	rows := strings.Split(s, "\n")
	for i, row := range rows {
		rows[i] = strings.TrimRight(row, " ")
	}
	return strings.Join(rows, "\n")
}

// calls GenerateArt and stops the test if it returns an error
// (t.Helper makes a failure point to the test that called us, not to this line)
func mustArt(t *testing.T, text, banner string) string {
	t.Helper()
	got, err := GenerateArt(text, banner)
	if err != nil {
		t.Fatalf("unexpected error for %q: %v", text, err)
	}
	return got
}

// compares the art with the expected rows from the audit
func checkArt(t *testing.T, text, banner string, rows []string) {
	t.Helper()
	expected := strings.Join(rows, "\n") + "\n" // every art row ends with a newline
	got := mustArt(t, text, banner)
	if trimRows(got) != expected {
		t.Errorf("wrong art\ngot:\n%s\nwant:\n%s", got, expected)
	}
}

// checks that the input is refused as the user's mistake (the handler answers 400)
func expectBadInput(t *testing.T, text, banner string) {
	t.Helper()
	_, err := GenerateArt(text, banner)
	if !errors.Is(err, ErrBadInput) {
		t.Errorf("text %q, banner %q: want ErrBadInput, got %v", text, banner, err)
	}
}

// ---- audit examples (raw strings, so the backslashes stay as they are) ----

func TestAuditDigitsAndQuestionMarks(t *testing.T) {
	checkArt(t, "123??", "standard", []string{
		`                     ___    ___`,
		` _   ____    _____  |__ \  |__ \`,
		`/ | |___ \  |___ /     ) |    ) |`,
		`| |   __) |   |_ \    / /    / /`,
		`| |  / __/   ___) |  |_|    |_|`,
		`|_| |_____| |____/   (_)    (_)`,
		``,
		``,
	})
}

func TestAuditShadow(t *testing.T) {
	checkArt(t, `$% "=`, "shadow", []string{
		`                        _|  _|`,
		`  _|   _|_|    _|       _|  _|`,
		`_|_|_| _|_|  _|                _|_|_|_|_|`,
		`_|_|       _|`,
		`  _|_|   _|  _|_|              _|_|_|_|_|`,
		`_|_|_| _|    _|_|`,
		`  _|`,
		``,
	})
}

func TestAuditThinkertoy(t *testing.T) {
	checkArt(t, "123 T/fs#R", "thinkertoy", []string{
		``,
		`  0    --  o-o        o-O-o     o  o-o      | |  o--o`,
		` /|   o  o    |         |      /   |       -O-O- |   |`,
		`o |     /   oo          |     o   -O-  o-o  | |  O-Oo`,
		`  |    /      |         |    /     |    \  -O-O- |  \`,
		`o-o-o o--o o-o          o   o      o   o-o  | |  o   o`,
		``,
		``,
	})
}

// the audit's two-line example. The second line has a backtick in its art,
// which doesn't fit in a raw string, so we test it by composition:
// two lines must give the same as the two single lines one after the other
func TestAuditTwoLines(t *testing.T) {
	got := mustArt(t, "{123}\n<Hello> (World)!", "standard")
	want := mustArt(t, "{123}", "standard") + mustArt(t, "<Hello> (World)!", "standard")
	if got != want {
		t.Errorf("two lines are not the two single lines one after the other")
	}
}

// ---- line breaks ----

func TestOnlyLineBreaks(t *testing.T) {
	// one blank line per line break, no extra one
	if got := mustArt(t, "\n", "standard"); got != "\n" {
		t.Errorf("one Enter: got %q, want %q", got, "\n")
	}
	if got := mustArt(t, "\n\n", "standard"); got != "\n\n" {
		t.Errorf("two Enters: got %q, want %q", got, "\n\n")
	}
}

func TestEmptyLineBetweenLines(t *testing.T) {
	got := mustArt(t, "a\n\nb", "standard")
	want := mustArt(t, "a", "standard") + "\n" + mustArt(t, "b", "standard")
	if got != want {
		t.Errorf("empty line between: got %q, want %q", got, want)
	}
}

// a real browser sends \r\n, it must give the same art as \n
func TestWindowsLineBreaks(t *testing.T) {
	if mustArt(t, "a\r\nb", "standard") != mustArt(t, "a\nb", "standard") {
		t.Errorf(`"\r\n" and "\n" give a different art`)
	}
}

// ---- the user's mistakes: all must be ErrBadInput (400) ----

func TestBadInput(t *testing.T) {
	expectBadInput(t, "", "standard")          // empty text
	expectBadInput(t, "hello", "nothing")      // unknown banner
	expectBadInput(t, "hello", "")             // no banner
	expectBadInput(t, "caf\u00e9", "shadow")   // é, outside the banner
	expectBadInput(t, "a\tb", "standard")      // tab
	expectBadInput(t, "ok\nbad é", "standard") // bad character on the second line
}

// ---- banner files ----

// a banner file that doesn't exist is a "not found" error (the handler answers 404)
func TestMissingBanner(t *testing.T) {
	_, err := LoadBanner("banner/nothing.txt")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("want a not-exist error, got %v", err)
	}
}

// a file that exists but isn't one of our banners fails the fingerprint check
// (an error that is not "not found", so the handler answers 500)
func TestModifiedBanner(t *testing.T) {
	path := t.TempDir() + "/fake.txt" // t.TempDir is a temporary folder, deleted after the test
	if err := os.WriteFile(path, []byte("not a banner"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadBanner(path)
	if err == nil {
		t.Fatal("want an error for a file that isn't one of our banners")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Errorf("a modified file should not look like a missing one")
	}
}
