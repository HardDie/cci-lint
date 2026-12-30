package gitdiff

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const devNull = "/dev/null"

// edit replaces oldN lines from line old on by newN lines, which start at line new.
// With oldN 0, the new lines stand before the line old.
type edit struct {
	old, oldN, new, newN int
}

// fileDiff is the part of a diff about one file.
type fileDiff struct {
	// oldName and newName are as written, prefixes included.
	oldName, newName string
	// target is the new name in a rename or copy, which has no prefix.
	target  string
	created bool
	deleted bool
	// binary means that the lines are not known.
	binary bool
	edits  []edit
	// texts has the lines of each of edits.
	texts []editText
}

// editText has the lines that an edit removes and adds, without "\n".
type editText struct {
	removed, added []string
}

// names returns what the new file may be called, best guess first.
func (d *fileDiff) names() []string {
	if d.target != "" {
		return []string{d.target}
	}

	oldTop, oldRest, oldOK := strings.Cut(d.oldName, "/")
	newTop, newRest, newOK := strings.Cut(d.newName, "/")

	prefixed := false

	switch {
	case !newOK:
	case d.oldName == devNull:
		prefixed = isGitPrefix(newTop)
	case oldOK && oldTop != newTop:
		// Two directories were compared: "diff -r project.orig project".
		prefixed = isGitPrefix(oldTop) && isGitPrefix(newTop) || oldRest == newRest
	}

	if prefixed {
		return []string{newRest, d.newName}
	}

	return []string{d.newName}
}

// isGitPrefix knows a/ and b/, and those of diff.mnemonicPrefix.
func isGitPrefix(s string) bool {
	switch s {
	case "a", "b", "c", "i", "o", "w":
		return true
	default:
		return false
	}
}

func (d *fileDiff) lines() []Range {
	var res []Range

	for _, e := range d.edits {
		if e.newN > 0 {
			res = append(res, Range{e.new, e.new + e.newN - 1})
		}
	}

	return res
}

// moveLines returns where lines of the old file are in the new one.
// Lines that the edits remove or replace are gone.
func moveLines(lines []Range, edits []edit) []Range {
	var res []Range

	i, first, shift := 0, 1, 0

	// keep handles the unchanged lines from first to last.
	keep := func(last int) {
		for ; i < len(lines); i++ {
			r := Range{max(lines[i].First, first), min(lines[i].Last, last)}
			if r.First <= r.Last {
				res = append(res, Range{r.First + shift, r.Last + shift})
			}

			if lines[i].Last > last {
				return // the rest of it may be behind the edit
			}
		}
	}

	for _, e := range edits {
		keep(e.old - 1)

		first = e.old + e.oldN
		shift += e.newN - e.oldN
	}

	if len(lines) > 0 {
		keep(max(first, lines[len(lines)-1].Last))
	}

	return res
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

type parser struct {
	lines []string
	next  int
	files []*fileDiff
	// cur is the last of files, or nil before the first one.
	cur *fileDiff
}

// parse reads a unified diff of git or diff -u. Text around the diffs is skipped, as in an email.
func parse(data string) ([]*fileDiff, error) {
	p := &parser{lines: strings.Split(strings.TrimSuffix(data, "\n"), "\n")}

	for p.next < len(p.lines) {
		line := strings.TrimSuffix(p.lines[p.next], "\r")
		p.next++

		if err := p.header(line); err != nil {
			return nil, fmt.Errorf("line %d: %w", p.next, err)
		}
	}

	return p.files, nil
}

func (p *parser) start() {
	p.cur = &fileDiff{}
	p.files = append(p.files, p.cur)
}

// header handles a line outside of hunks.
func (p *parser) header(line string) error {
	if names, ok := strings.CutPrefix(line, "diff --git "); ok {
		p.start()
		// Used when nothing better follows. Then the names are the same but for the prefix.
		if mid := len(names) / 2; len(names)%2 == 1 && names[mid] == ' ' {
			p.cur.oldName, p.cur.newName = unquote(names[:mid]), unquote(names[mid+1:])
		}

		return nil
	}

	if strings.HasPrefix(line, "@@@ ") {
		return errors.New("combined diffs of merges are not supported")
	}

	if m := hunkHeader.FindStringSubmatch(line); m != nil {
		if p.cur == nil {
			return errors.New("hunk without a file name")
		}

		return p.hunk(m)
	}

	if name, ok := strings.CutPrefix(line, "--- "); ok && p.next < len(p.lines) {
		newName, ok := strings.CutPrefix(strings.TrimSuffix(p.lines[p.next], "\r"), "+++ ")
		if !ok {
			return nil
		}

		p.next++

		// Without git there is no line before this one that starts a file.
		if p.cur == nil || len(p.cur.edits) > 0 {
			p.start()
		}

		p.cur.oldName, p.cur.newName = fileName(name), fileName(newName)
		p.cur.created = p.cur.created || p.cur.oldName == devNull
		p.cur.deleted = p.cur.deleted || p.cur.newName == devNull

		return nil
	}

	if p.cur == nil || len(p.cur.edits) > 0 {
		return nil
	}

	switch {
	case strings.HasPrefix(line, "new file mode "):
		p.cur.created = true
	case strings.HasPrefix(line, "deleted file mode "):
		p.cur.deleted = true
	case strings.HasPrefix(line, "rename to "):
		p.cur.target = unquote(strings.TrimPrefix(line, "rename to "))
	case strings.HasPrefix(line, "copy to "):
		p.cur.target = unquote(strings.TrimPrefix(line, "copy to "))
	case line == "GIT binary patch", strings.HasPrefix(line, "Binary files ") && strings.HasSuffix(line, " differ"):
		p.cur.binary = true
	}

	return nil
}

// hunk reads the lines of a hunk. The counts tell where it ends: a removed "-- x" looks like a header.
func (p *parser) hunk(m []string) error {
	var n [4]int // old line, old count, new line, new count

	for i, s := range m[1:] {
		n[i] = 1 // the count when absent

		if s != "" {
			v, err := strconv.Atoi(s)
			if err != nil {
				return err
			}

			n[i] = v
		}
	}

	oldLine, oldN, newLine, newN := n[0], n[1], n[2], n[3]

	// Only a file that is empty or absent has a line 0. "diff -N" does not name /dev/null.
	if oldLine == 0 && oldN == 0 {
		p.cur.created = true
	}

	// Without lines, the number is that of the line before.
	if oldN == 0 {
		oldLine++
	}

	if newN == 0 {
		newLine++
	}

	var (
		e    edit
		text editText
	)

	flush := func() {
		if e.oldN+e.newN > 0 {
			p.cur.edits = append(p.cur.edits, e)
			p.cur.texts = append(p.cur.texts, text)
		}

		e, text = edit{}, editText{}
	}

	change := func() {
		if e.oldN+e.newN == 0 {
			e.old, e.new = oldLine, newLine
		}
	}

	for oldN > 0 || newN > 0 {
		if p.next == len(p.lines) {
			return errors.New("the last hunk is cut off")
		}

		line := p.lines[p.next]
		p.next++

		kind := byte(' ') // some editors strip the space of an empty line
		if strings.TrimSuffix(line, "\r") != "" {
			kind = line[0]
		}

		switch kind {
		case '-':
			change()

			text.removed = append(text.removed, line[1:])
			e.oldN++
			oldLine++
			oldN--
		case '+':
			change()

			text.added = append(text.added, line[1:])
			e.newN++
			newLine++
			newN--
		case ' ':
			flush()

			oldLine++
			newLine++
			oldN--
			newN--
		case '\\': // "\ No newline at end of file"
		default:
			return errors.New("unexpected line in a hunk")
		}

		if oldN < 0 || newN < 0 {
			return errors.New("the hunk is longer than its header says")
		}
	}

	flush()

	return nil
}

// fileName reads the name in a "---" or "+++" line, which a tab and a date may follow.
func fileName(s string) string {
	if !strings.HasPrefix(s, `"`) {
		s, _, _ = strings.Cut(s, "\t")
	}

	return unquote(s)
}

var escapes = map[byte]byte{'a': '\a', 'b': '\b', 't': '\t', 'n': '\n', 'v': '\v', 'f': '\f', 'r': '\r'}

// unquote undoes the C quoting of git, where a byte may be "\303". Other names are kept.
func unquote(s string) string {
	if len(s) < 2 || s[0] != '"' {
		return s
	}

	var b strings.Builder

	for i := 1; i < len(s) && s[i] != '"'; i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}

		i++

		if i+3 <= len(s) {
			if v, err := strconv.ParseUint(s[i:i+3], 8, 8); err == nil {
				b.WriteByte(byte(v))

				i += 2

				continue
			}
		}

		c, ok := escapes[s[i]]
		if !ok {
			c = s[i] // a quote or a backslash
		}

		b.WriteByte(c)
	}

	return b.String()
}
