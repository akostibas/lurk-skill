package ui

import (
	"bytes"
	"testing"
)

// Agents read piped output, so the plain style must change nothing.
func TestPlainIsIdentity(t *testing.T) {
	s := For(&bytes.Buffer{})
	if s != (Style{}) {
		t.Fatalf("non-terminal writer got %+v", s)
	}
	in := "a  b\nc"
	for name, got := range map[string]string{
		"Bold": s.Bold(in), "Dim": s.Dim(in), "Accent": s.Accent(in), "Warn": s.Warn(in),
		"Hang": s.Hang("[t] x: ", in, 4),
	} {
		want := in
		if name == "Hang" {
			want = "[t] x: " + in
		}
		if got != want {
			t.Errorf("%s changed plain text: %q", name, got)
		}
	}
}

func TestHang(t *testing.T) {
	s := Style{Width: 20}
	cases := []struct{ name, head, body, want string }{
		{"fits", "ab: ", "one two", "ab: one two"},
		{"wraps under indent", "ab: ", "one two three four five", "ab: one two three\n  four five"},
		{"keeps double space", "ab: ", "x  (note)", "ab: x  (note)"},
		{"no leading space after break", "ab: ", "aaaaaaaaaaaaa  bbbb", "ab: aaaaaaaaaaaaa\n  bbbb"},
		{"newlines indent", "ab: ", "one\ntwo", "ab: one\n  two"},
		{"long word overflows alone", "ab: ", "xxxxxxxxxxxxxxxxxxxxxxxx y", "ab:\n  xxxxxxxxxxxxxxxxxxxxxxxx\n  y"},
	}
	for _, c := range cases {
		if got := s.Hang(c.head, c.body, 2); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestWidthIgnoresColor(t *testing.T) {
	s := Style{Color: true, Width: 80}
	if w := Width(s.Bold("héllo")); w != 5 {
		t.Fatalf("Width = %d, want 5", w)
	}
}
