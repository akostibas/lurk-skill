// Package ui styles output for a person at a terminal. Piped output, which is
// what agents read, stays byte-for-byte plain: no color, no wrapping.
// Adapted from the work CLI's internal/ui.
package ui

import (
	"io"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// Style's zero value is plain output.
type Style struct {
	Color bool
	Width int // terminal columns; 0 = don't wrap
}

// For styles w only when it's a terminal; NO_COLOR keeps the wrapping but drops color.
func For(w io.Writer) Style {
	f, ok := w.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return Style{}
	}
	width, _, _ := term.GetSize(int(f.Fd()))
	if width <= 0 {
		width = 80 // a terminal that won't say still gets wrapped, not piped-style output
	}
	return Style{Color: os.Getenv("NO_COLOR") == "", Width: width}
}

// Stdout is For(os.Stdout), worked out once.
var Stdout = sync.OnceValue(func() Style { return For(os.Stdout) })

// Plain reports whether output is going somewhere other than a terminal.
func (s Style) Plain() bool { return s.Width <= 0 }

func (s Style) wrap(code, text string) string {
	if !s.Color || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

// Each color has one meaning: dim for metadata, accent for where, warn for
// what needs you.
func (s Style) Bold(t string) string   { return s.wrap("1", t) }
func (s Style) Dim(t string) string    { return s.wrap("2", t) }
func (s Style) Accent(t string) string { return s.wrap("36", t) }
func (s Style) Warn(t string) string   { return s.wrap("33", t) }

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// Width counts terminal columns, ignoring color codes.
func Width(t string) int { return runewidth.StringWidth(ansi.ReplaceAllString(t, "")) }

// Hang writes head then body, wrapping body to the terminal width with
// continuation lines indented by indent columns. Plain output is head+body as is.
func (s Style) Hang(head, body string, indent int) string {
	if s.Plain() {
		return head + body
	}
	pad := strings.Repeat(" ", indent)
	var out []string
	col := Width(head)
	line := head
	for i, para := range strings.Split(body, "\n") {
		if i > 0 {
			out = append(out, line)
			line, col = pad, indent
		}
		fresh := true // nothing of this paragraph on the line yet
		// Split on single spaces so a deliberate double space survives.
		for word := range strings.SplitSeq(para, " ") {
			w, sep := Width(word), 1
			if fresh {
				sep = 0
			}
			if col+sep+w > s.Width && col > indent {
				out = append(out, line)
				line, col, fresh, sep = pad, indent, true, 0
			}
			if fresh && word == "" && col == indent {
				continue // don't start a continuation line with a space
			}
			if sep == 1 {
				line += " "
				col++
			}
			line += word
			col += w
			fresh = false
		}
	}
	out = append(out, line)
	for i := range out {
		out[i] = strings.TrimRight(out[i], " ")
	}
	return strings.Join(out, "\n")
}
