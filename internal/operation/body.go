package operation

import (
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/Sawmonabo/workbench/internal/display"
)

// Line is one labeled line under a headline: the cause, or a topic a doctor
// check names in its own words.
type Line struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// Body is what stands under a headline (an [Error]'s, a [Component]'s, a
// [Warning]'s message or a [Result]'s summary): labeled lines, then the fix
// lines of a refusal or failure and the next lines of a success, each a
// command to type or, where no command exists, one short instruction. The
// text view draws it under the headline, the commands last; --json carries
// it as lines, fix and next, each absent when empty.
type Body struct {
	Lines []Line   `json:"lines,omitempty"`
	Fix   []string `json:"fix,omitempty"`
	Next  []string `json:"next,omitempty"`
}

// Part is a labeled line, a fix line or a next line, as [Fail], [Explain]
// and [Warn] take them.
type Part interface{ addTo(b *Body) }

func (l Line) addTo(b *Body) { b.Lines = append(b.Lines, l) }

// fixLine is one fix line of a [Body].
type fixLine string

func (f fixLine) addTo(b *Body) { b.Fix = append(b.Fix, string(f)) }

// nextLine is one next line of a [Body].
type nextLine string

func (n nextLine) addTo(b *Body) { b.Next = append(b.Next, string(n)) }

// CauseLabel labels the line that says why, when the headline does not.
const CauseLabel = "cause"

// Cause is the line that says why the headline holds, when it does not say
// so itself. It does not repeat the headline's path.
func Cause(text string) Line { return Line{Label: CauseLabel, Text: text} }

// Changed is the line that says what a refusal or failure changed, such as
// "nothing", when the headline does not say so itself.
func Changed(text string) Line { return Line{Label: "changed", Text: text} }

// Kept is the line that says what a refusal or failure left as it was, such
// as "the installed runtime", when the headline does not say so itself.
func Kept(text string) Line { return Line{Label: "kept", Text: text} }

// Outcome is the line that says what the headline leads to, such as a file
// Git will not commit, when the headline does not say so itself.
func Outcome(text string) Line { return Line{Label: "result", Text: text} }

// Fix is a fix line: the command of words, each written as one word a shell
// reads back as it (see shellWord).
func Fix(words ...string) Part { return fixLine(shellWords(words)) }

// FixPath is a fix line: the command of words, then path written from the
// home folder as one word a shell reads back (see shellHomePath).
func FixPath(path string, words ...string) Part {
	return fixLine(shellWords(words) + " " + shellHomePath(path))
}

// FixPaths is [FixPath] for a command that ends in several paths, each
// written as FixPath writes its one.
func FixPaths(words []string, paths ...string) Part {
	shown := make([]string, len(paths))
	for i, path := range paths {
		shown[i] = shellHomePath(path)
	}
	return fixLine(shellWords(words) + " " + strings.Join(shown, " "))
}

// FixText is a fix line already written: a command whose words are already
// shell words, such as one led by [Context.WorkbenchCommand], or, where no
// command exists, one short instruction ("move it aside").
func FixText(text string) Part { return fixLine(text) }

// NextText is a next line, what to type after a success, written as
// [FixText] writes a fix line: a command whose words are already shell
// words, or one short instruction ("open a new terminal").
func NextText(text string) Part { return nextLine(text) }

func shellWords(words []string) string {
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = shellWord(word)
	}
	return strings.Join(quoted, " ")
}

// shellHomePath is [Context.ShellPath] from the current user's home folder,
// as [display.Home] finds it, for a message made where no [Context] is at
// hand.
func shellHomePath(path string) string { return shellPath(display.Home(), path) }

// shellPath is path as one word a shell reads back, written from home as
// [Context.ShellPath] says. An empty home, or /, shortens nothing.
func shellPath(home, path string) string {
	if home != "" && filepath.Clean(home) != "/" && Within(home, path) {
		if relative, err := filepath.Rel(home, path); err == nil {
			if relative == "." {
				return "~"
			}
			return "~/" + shellWord(filepath.ToSlash(relative))
		}
	}
	return shellWord(path)
}

// shellSafe are the characters a POSIX shell reads as themselves anywhere in
// a word that does not start with them.
const shellSafe = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./,+@:"

// shellWord is s as one word a shell reads back as s: as it is when it holds
// only shellSafe characters, otherwise in single quotes (see shellQuote), and
// one holding a control character as $'...' with every byte outside printable
// ASCII written \xHH, so it stays on one line and prints no control
// character, which bash, zsh and ksh read.
func shellWord(s string) string {
	switch {
	case s != "" && strings.Trim(s, shellSafe) == "":
		return s
	case !strings.ContainsFunc(s, unicode.IsControl):
		return shellQuote(s)
	}
	var b strings.Builder
	b.WriteString("$'")
	for i := range len(s) {
		switch c := s[i]; {
		case c == '\\' || c == '\'':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < ' ' || c >= 0x7f:
			b.WriteString(`\x` + strconv.FormatUint(uint64(c)|0x100, 16)[1:])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Explain is the body parts make, in their order: the labeled lines, then
// the fix lines and the next lines.
func Explain(parts ...Part) Body {
	var b Body
	for _, part := range parts {
		part.addTo(&b)
	}
	return b
}

// With is b with the lines, fix lines and next lines of more after its own.
func (b Body) With(more Body) Body {
	return Body{
		Lines: append(append([]Line(nil), b.Lines...), more.Lines...),
		Fix:   append(append([]string(nil), b.Fix...), more.Fix...),
		Next:  append(append([]string(nil), b.Next...), more.Next...),
	}
}

// Empty reports a body with no line, no fix line and no next line.
func (b Body) Empty() bool { return len(b.Lines) == 0 && len(b.Fix) == 0 && len(b.Next) == 0 }

// Sentence is headline and b in one line, for a log, an error that wraps
// another, a filter's one line on standard error and a probe line: the
// headline, then after a colon each line (a cause by its text alone, any
// other line after its label), then "fix:" and the fix lines and "next:"
// and the next lines, each part set off by "; ". With no headline the lines
// stand alone.
func (b Body) Sentence(headline string) string {
	var said []string
	for _, line := range b.Lines {
		if line.Label == CauseLabel {
			said = append(said, line.Text)
		} else {
			said = append(said, line.Label+" "+line.Text)
		}
	}
	if len(b.Fix) > 0 {
		said = append(said, "fix: "+strings.Join(b.Fix, "; "))
	}
	if len(b.Next) > 0 {
		said = append(said, "next: "+strings.Join(b.Next, "; "))
	}
	switch {
	case len(said) == 0:
		return headline
	case headline == "":
		return strings.Join(said, "; ")
	}
	return headline + ": " + strings.Join(said, "; ")
}
