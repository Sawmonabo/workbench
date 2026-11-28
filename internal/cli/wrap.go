package cli

import (
	"os"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Sawmonabo/workbench/internal/display"
)

// This file is the one rule for where text breaks when it is fitted to a
// width: only at a space between two words. A word is never broken at a
// hyphen or anywhere else inside it; a path is one word, with the spaces in
// its names (see joinPaths); an arrow is one word with the words on each
// side of it where they fit a line, so a change such as 1.5.7_1 → 1.6.0
// stays on one line (see joinArrows); and a fix line is one command, which a
// person copies or types as one (see fixCommandLines). A word wider than the
// line is kept whole or broken as the output needs (see longWord).

// longWord is what a wrap does with a word wider than its line.
type longWord int

const (
	// keepLong leaves the word whole past the width, in printed output: the
	// terminal shows the rest on its next row and copies the two rows as one
	// line, so a copied path or command stays whole, as fmt(1) keeps a long
	// word whole on a line of its own.
	keepLong longWord = iota
	// breakLong breaks the word after the last slash that fits, else at the
	// width, in a full-screen view, whose lines never pass its edge.
	breakLong
)

// writeText writes prose word-wrapped to width under indent (wrapLines).
func writeText(b *strings.Builder, width, indent int, text string) {
	for _, line := range wrapLines(text, width, indent) {
		b.WriteString(line + "\n")
	}
}

// wrapLines is text word-wrapped to width under indent, with the glyphs the
// terminal shows and each line's trailing spaces trimmed; each line of text
// starts a line, a word longer than the line is broken (breakLong), and the
// line is never narrower than one cell.
func wrapLines(text string, width, indent int) []string {
	pad := strings.Repeat(" ", indent)
	lines := proseLines(text, max(width-indent, 1), breakLong)
	for i, line := range lines {
		lines[i] = strings.TrimRight(pad+line, " ")
	}
	return lines
}

// labelledLines is value beside head, a label as it is drawn: value wraps to
// the room past head, at least least cells, each line after the first under
// the first's value; a word longer than the room is broken (breakLong).
func labelledLines(head, value string, width, least int) []string {
	return under(head, wrapLines(value, max(width-ansi.StringWidth(head), least), 0))
}

// writeBold is writeText in bold.
func writeBold(b *strings.Builder, width, indent int, text string) {
	writeStyled(b, width, indent, text, bold)
}

// writeFaint is writeText for secondary notes.
func writeFaint(b *strings.Builder, width, indent int, text string) {
	writeStyled(b, width, indent, text, faint)
}

// writeStyled wraps text like writeText and styles each line, so a wrapped
// note never carries a style across a line break.
func writeStyled(b *strings.Builder, width, indent int, text string, style lipgloss.Style) {
	for _, line := range wrapLines(text, width, indent) {
		if line != "" {
			line = style.Render(line)
		}
		b.WriteString(line + "\n")
	}
}

// hanging is text after lead, word-wrapped to width with each line after the
// first under the first's text, at least 10 cells of it, a word wider than
// that treated as long says. In printed output (keepLong) a line that no
// lead stands before, a result line in plain output, which draws no mark,
// and that does not fit width goes on markHang cells in, under where its
// text stands after a mark, so a line it goes on to never starts where the
// next line does.
func hanging(lead, text string, width int, long longWord) []string {
	unmarked := lead == "" && long == keepLong
	if unmarked {
		if whole := proseLines(text, max(width, 1), long); len(whole) == 1 {
			return []string{strings.TrimRight(whole[0], " ")}
		}
		lead = strings.Repeat(" ", markHang)
	}
	room := max(width-ansi.StringWidth(lead), 10)
	if lead == "" {
		room = max(width, 1)
	}
	lines := proseLines(text, room, long)
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	lines = under(lead, lines)
	if unmarked && len(lines) > 0 {
		lines[0] = lines[0][markHang:]
	}
	return lines
}

// markHang is the cells a result line's mark and the space after it take.
const markHang = 2

// fixCommandLines is command after lead, a fix line, which a person copies
// or types as one command. Printed output (keepLong) writes it whole on one
// line, as shells and command-line tools print a command: the terminal shows
// the rest on its next row and copies the two rows as one line. A
// full-screen view (breakLong), whose rows the terminal copies as lines of
// their own, breaks it as continuedLines does, each line after the first
// under the first's text, at least 10 cells of it.
func fixCommandLines(lead, command string, width int, long longWord) []string {
	command = glyphs.text.Replace(command)
	if long == keepLong {
		return []string{lead + command}
	}
	room := max(width-ansi.StringWidth(lead), 10)
	return continuedLines(lead, commandWords(command), room, max(width, 10))
}

// continuedLines is words, a command's, after lead in lines a shell reads
// back as that one command: each line it goes on from ends in a backslash, a
// shell's line continuation. It breaks between two words, ending the line in
// " \" and starting the next under lead, room cells after it; a word wider
// than that is cut inside (see cutCommandWord) and goes on at the next line's
// first column, flush cells wide, since a shell joins the two halves of a
// word only when nothing comes between them.
func continuedLines(lead string, words []word, room, flush int) []string {
	pad := strings.Repeat(" ", ansi.StringWidth(lead))
	var lines []string
	line, used, limit := lead, 0, room
	for i, w := range words {
		text, cells := w.text, ansi.StringWidth(w.text)
		end := 2 // the " \" a line that goes on ends with
		if i == len(words)-1 {
			end = 0
		}
		space := ansi.StringWidth(w.space)
		if used > 0 && used+space+cells+end > limit {
			lines = append(lines, line+" \\")
			line, used, limit = pad, 0, room
		}
		if used > 0 {
			line, used = line+w.space, used+space
		}
		for used+cells+end > limit {
			head, rest, ok := cutCommandWord(text, limit-used)
			if !ok {
				break // a word with nowhere to cut it stays whole past the edge
			}
			lines = append(lines, line+head)
			line, used, limit = "", 0, flush
			text, cells = rest, ansi.StringWidth(rest)
		}
		line, used = line+text, used+cells
	}
	return append(lines, line)
}

// cutCommandWord cuts the shell word text so its head, with the backslash
// that continues it, fits in room cells, and a shell joins head and rest
// back into text: inside '…' or $'…' quotes the head closes them before its
// backslash and the rest opens them again, and it never cuts inside a
// character or after a backslash that escapes the next one. It cuts after
// the last slash that fits, else as late as fits, else after the first
// character; ok is false when text has nowhere to cut it.
func cutCommandWord(text string, room int) (head, rest string, ok bool) {
	states := quoteStates(text)
	var cuts []int // where text may be cut, in order
	for i := 1; i < len(text); i++ {
		if utf8.RuneStart(text[i]) && !states[i].escaped {
			cuts = append(cuts, i)
		}
	}
	split := func(at int) (string, string) {
		switch states[at].state {
		case singleQuoted:
			return text[:at] + `'\`, "'" + text[at:]
		case ansiCQuoted:
			return text[:at] + `'\`, "$'" + text[at:]
		case bare, doubleQuoted: // a shell joins a word at a backslash and a newline here
		}
		return text[:at] + `\`, text[at:]
	}
	if len(cuts) == 0 {
		return text, "", false
	}
	best, slash := cuts[0], 0
	for _, at := range cuts {
		if head, _ := split(at); ansi.StringWidth(head) > room {
			break
		}
		best = at
		if text[at-1] == '/' {
			slash = at
		}
	}
	if slash > 0 {
		best = slash
	}
	head, rest = split(best)
	return head, rest, true
}

// under is lines after lead: the first beside it, the rest under the first.
func under(lead string, lines []string) []string {
	pad := strings.Repeat(" ", ansi.StringWidth(lead))
	for i := range lines {
		if i == 0 {
			lines[i] = lead + lines[i]
		} else {
			lines[i] = pad + lines[i]
		}
	}
	return lines
}

// proseLines is text in the terminal's glyphs, each of its lines wrapped to
// room on its own (see fitWords), a path in it kept as one word (joinPaths)
// and an arrow with the words beside it (joinArrows).
func proseLines(text string, room int, long longWord) []string {
	var lines []string
	for paragraph := range strings.SplitSeq(glyphs.text.Replace(text), "\n") {
		words := joinArrows(joinPaths(spacedWords(paragraph)), room)
		lines = append(lines, fitWords(words, room, long)...)
	}
	return lines
}

// joinArrows joins each arrow in words, → or the -> that stands for it in
// ASCII, with the words on each side of it where the three fit in room, so
// a change from one version to another stays on one line. Where they do not,
// the arrow stays with the word before it, else with the word after it,
// whichever fits, so a word too wide for the line beside an arrow, such as a
// long path, still starts a line of its own.
func joinArrows(words []word, room int) []word {
	fits := func(text string) bool { return ansi.StringWidth(text) <= room }
	joined := make([]word, 0, len(words))
	for i := 0; i < len(words); i++ {
		arrow := words[i]
		if arrow.text != "→" && arrow.text != "->" {
			joined = append(joined, arrow)
			continue
		}
		before, after := "", ""
		if n := len(joined); n > 0 {
			before = joined[n-1].text + arrow.space + arrow.text
		}
		if i+1 < len(words) {
			after = arrow.text + words[i+1].space + words[i+1].text
		}
		switch {
		case before != "" && after != "" && fits(before+words[i+1].space+words[i+1].text):
			joined[len(joined)-1].text = before + words[i+1].space + words[i+1].text
			i++
		case before != "" && fits(before):
			joined[len(joined)-1].text = before
		case after != "" && fits(after):
			joined = append(joined, word{space: arrow.space, text: after})
			i++
		default:
			joined = append(joined, arrow)
		}
	}
	return joined
}

// word is one run of text a wrap never breaks inside, with the spaces before
// it, which a line break drops.
type word struct{ space, text string }

// spacedWords splits text at its spaces.
func spacedWords(text string) []word {
	var words []word
	for text != "" {
		rest := strings.TrimLeft(text, " ")
		space := text[:len(text)-len(rest)]
		end := strings.IndexByte(rest, ' ')
		if end < 0 {
			end = len(rest)
		}
		words = append(words, word{space: space, text: rest[:end]})
		text = rest[end:]
	}
	return words
}

// commandWords splits command into the words a shell reads: at each space
// outside quotes and not after a backslash (see quoteStates), as operation's
// shellWord writes a word.
func commandWords(command string) []word {
	var words []word
	states := quoteStates(command)
	start, space := 0, 0 // where the word being read and the spaces before it start
	for i := 0; i < len(command); i++ {
		if command[i] != ' ' || states[i].state != bare || states[i].escaped {
			continue
		}
		if i > start {
			words = append(words, word{space: command[space:start], text: command[start:i]})
			space = i
		}
		start = i + 1
	}
	if start < len(command) {
		words = append(words, word{space: command[space:start], text: command[start:]})
	}
	return words
}

// quoting is the quotes a shell reads a byte of a command in.
type quoting int

const (
	bare quoting = iota
	singleQuoted
	ansiCQuoted // $'…'
	doubleQuoted
)

// quoteState is how a shell reads a byte of a command: in which quotes, and
// whether a backslash before it escapes it.
type quoteState struct {
	state   quoting
	escaped bool
}

// quoteStates is how a POSIX shell reads each byte of command, and the end
// after it: a backslash escapes the next character outside '…', a quote
// opens or closes its quotes outside the others, and $' opens ANSI-C quotes.
func quoteStates(command string) []quoteState {
	states := make([]quoteState, len(command)+1)
	state, escaped := bare, false
	for i := 0; i < len(command); i++ {
		states[i] = quoteState{state: state, escaped: escaped}
		c := command[i]
		switch {
		case escaped:
			escaped = false
		case c == '\\' && state != singleQuoted:
			escaped = true
		case c == '\'' && state == bare:
			state = singleQuoted
			if i > 0 && command[i-1] == '$' && !states[i-1].escaped {
				state = ansiCQuoted
			}
		case c == '\'' && (state == singleQuoted || state == ansiCQuoted):
			state = bare
		case c == '"' && state == bare:
			state = doubleQuoted
		case c == '"' && state == doubleQuoted:
			state = bare
		}
	}
	states[len(command)] = quoteState{state: state, escaped: escaped}
	return states
}

// fitWords packs words into lines of at most room cells, breaking only
// between two words and dropping the spaces at a break; the text's leading
// spaces stay. A word wider than room starts a line of its own and is kept
// whole past room or broken (cutWord), as long says. Text with no word is one
// empty line.
func fitWords(words []word, room int, long longWord) []string {
	var lines []string
	line, used := "", 0
	for i, w := range words {
		space, text := w.space, w.text
		if line == "" && i > 0 {
			space = ""
		}
		cells := ansi.StringWidth(text)
		if line != "" && used+ansi.StringWidth(space)+cells > room {
			lines = append(lines, line)
			line, used, space = "", 0, ""
		}
		for long == breakLong && used+ansi.StringWidth(space)+cells > room {
			head, rest := cutWord(text, room-used-ansi.StringWidth(space))
			lines = append(lines, line+space+head)
			line, used, space, text = "", 0, "", rest
			cells = ansi.StringWidth(text)
		}
		line += space + text
		used += ansi.StringWidth(space) + cells
	}
	return append(lines, line)
}

// cutWord is the head of text that fits in room cells, cut after the last
// slash in it that leaves something before it, else after as many cells as
// fit (at least one character), and the rest.
func cutWord(text string, room int) (head, rest string) {
	fits := ansi.Strip(ansi.Truncate(text, max(room, 1), ""))
	cells := ansi.StringWidth(fits)
	if slash := strings.LastIndexByte(fits, '/'); slash > 0 {
		cells = ansi.StringWidth(fits[:slash+1])
	}
	if cells == 0 { // the first character is wider than room
		_, cells = ansi.FirstGraphemeCluster(ansi.Strip(text), ansi.GraphemeWidth)
	}
	return ansi.Cut(text, 0, cells), ansi.Cut(text, cells, ansi.StringWidth(text))
}

// pathReach is how many words after a path's word joinPaths reads as more of
// it: a name in a path may hold that many spaces.
const pathReach = 4

// joinPaths joins each path in words into one word, with the spaces in its
// names. A path starts at a word that begins with ~/ or /, after any opening
// bracket or quote, as display.Path writes one and as an error names one; a
// space after it is part of it when the name it would then hold exists in
// the path's folder (see pathName), so the text after a path is never read
// as more of it. A path ends at a word ending in a closing mark (,;:.)]'"`).
func joinPaths(words []word) []word {
	home, homeRead := "", false
	expand := func(path string) string {
		if !homeRead {
			home, homeRead = display.Home(), true
		}
		return expandHome(home, path)
	}
	joined := make([]word, 0, len(words))
	path := "" // the path the last joined word ends inside, "" when none
	for i := 0; i < len(words); i++ {
		if path != "" {
			if n, next := pathName(path, words[i:], expand); n > 0 {
				last := &joined[len(joined)-1]
				for _, w := range words[i : i+n] {
					last.text += w.space + w.text
				}
				path, i = next, i+n-1
				continue
			}
		}
		joined = append(joined, words[i])
		path = pathStart(words[i].text)
	}
	return joined
}

// pathStart is the path text begins, "" when it begins none or the path ends
// with it: text after any opening bracket or quote, when that starts with ~/
// or / and text does not end in a closing mark.
func pathStart(text string) string {
	path := strings.TrimLeft(text, `(["'`+"`")
	if !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, "/") ||
		strings.TrimRight(path, closingMarks) != path {
		return ""
	}
	return path
}

// closingMarks end a path: what may follow one in a sentence.
const closingMarks = `,;:.)]'"` + "`"

// pathName reads words, which follow path, as more of it: n is how many of
// them, the fewest whose joined text with path names an entry that exists,
// up to the first slash or closing mark in the last, none when no such entry
// exists within pathReach words or before a word that holds a slash; next
// is the path after them, "" when it ends there.
func pathName(path string, words []word, expand func(string) string) (n int, next string) {
	name := path
	for n = 1; n <= min(pathReach, len(words)); n++ {
		w := words[n-1]
		part, _, slash := strings.Cut(w.text, "/")
		trimmed := strings.TrimRight(part, closingMarks)
		if _, err := os.Lstat(expand(name + w.space + trimmed)); err == nil {
			if strings.TrimRight(w.text, closingMarks) != w.text {
				return n, "" // the path ends with this word
			}
			return n, name + w.space + w.text
		}
		if slash || trimmed != part {
			break
		}
		name += w.space + w.text
	}
	return 0, ""
}

// expandHome is path with a leading ~ written out as home; any other path,
// and every path when home is empty, as it is.
func expandHome(home, path string) string {
	if home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return home + "/" + rest
	}
	return path
}
