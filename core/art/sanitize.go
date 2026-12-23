package art

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// A text file is somebody else's bytes on the user's terminal, so it is not
// passed on. It is read into cells, and only the text and colours of those are
// written out again.

const (
	// More than any slot shows; the rest of a file is not kept.
	maxTextRows = 256
	maxTextCols = 256
	tabStop     = 8
	maxSGR      = 64 // bytes of parameters
)

// Text is a drawing read from a .txt or .ans file.
type Text struct{ lines [][]cell }

type cell struct {
	style string // SGR parameters after "0", "" for plain
	char  string
	width int
}

// ParseText keeps the printable characters, line breaks and SGR colours of
// data and drops everything else.
func ParseText(data []byte) *Text {
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	// The metadata record ANSI art editors append.
	for _, mark := range []string{"\x1aSAUCE00", "\x1aCOMNT"} {
		if i := bytes.Index(data, []byte(mark)); i >= 0 {
			data = data[:i]
		}
	}
	p := parser{data: data}
	p.run()
	lines := p.lines
	if p.row < maxTextRows {
		lines = append(lines, p.line)
	}
	for i, l := range lines {
		for len(l) > 0 && l[len(l)-1].char == " " && l[len(l)-1].style == "" {
			l = l[:len(l)-1]
		}
		lines[i] = l
	}
	for len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return &Text{lines}
}

// Empty reports that there is nothing to show.
func (t *Text) Empty() bool { return len(t.lines) == 0 }

// Draw crops the drawing to cols by rows from its top left, or centres it when
// it is smaller. Every row ends with a reset. The file has its own colours, so
// ramp changes nothing.
func (t *Text) Draw(cols, rows int, ramp bool) string {
	lines := t.lines[:min(rows, len(t.lines))]
	widest := 0
	for _, l := range lines {
		w := 0
		for _, c := range l {
			w += c.width
		}
		widest = max(widest, w)
	}
	left := max(0, (cols-widest)/2)
	top := max(0, (rows-len(lines))/2)

	out := make([]string, rows)
	for y := range out {
		var b strings.Builder
		used, style := 0, ""
		if i := y - top; i >= 0 && i < len(lines) {
			b.WriteString(strings.Repeat(" ", left))
			used = left
			for _, c := range lines[i] {
				if used+c.width > cols {
					break
				}
				if c.style != style {
					style = c.style
					b.WriteString("\x1b[0" + style + "m")
				}
				b.WriteString(c.char)
				used += c.width
			}
		}
		if style != "" && used < cols { // the padding is plain
			b.WriteString("\x1b[0m")
		}
		b.WriteString(strings.Repeat(" ", cols-used))
		b.WriteString("\x1b[0m")
		out[y] = b.String()
	}
	return strings.Join(out, "\n")
}

type parser struct {
	data  []byte
	i     int
	lines [][]cell
	line  []cell
	row   int
	col   int
	sgr   sgr
	style string
}

// next decodes the rune at i. A byte that is not UTF-8 reads as "?", or as
// the C1 control an 8-bit terminal would take it for.
func (p *parser) next() rune {
	r, n := utf8.DecodeRune(p.data[p.i:])
	if r == utf8.RuneError && n == 1 {
		if b := p.data[p.i]; b <= 0x9f {
			r = rune(b)
		} else {
			r = '?'
		}
	}
	p.i += n
	return r
}

func (p *parser) run() {
	for p.i < len(p.data) && p.row < maxTextRows {
		switch r := p.next(); r {
		case 0x1b:
			p.escape()
		case 0x9b:
			p.csi()
		case 0x9d:
			p.skipString(true)
		case 0x90, 0x98, 0x9e, 0x9f: // DCS, SOS, PM, APC
			p.skipString(false)
		case '\n':
			p.lines = append(p.lines, p.line)
			p.line, p.col = nil, 0
			p.row++
		case '\t':
			for range tabStop - p.col%tabStop {
				p.put(" ", 1)
			}
		default:
			p.char(r)
		}
	}
}

// escape reads what follows an ESC.
func (p *parser) escape() {
	if p.i >= len(p.data) {
		return
	}
	switch p.data[p.i] {
	case '[':
		p.i++
		p.csi()
	case ']':
		p.i++
		p.skipString(true)
	case 'P', 'X', '^', '_':
		p.i++
		p.skipString(false)
	default:
		for p.i < len(p.data) && p.data[p.i] >= 0x20 && p.data[p.i] <= 0x2f {
			p.i++
		}
		if p.i < len(p.data) && p.data[p.i] >= 0x30 && p.data[p.i] <= 0x7e {
			p.i++
		}
	}
}

// csi reads a control sequence. Only SGR has any effect.
func (p *parser) csi() {
	start := p.i
	for p.i < len(p.data) && p.data[p.i] >= 0x20 && p.data[p.i] <= 0x3f {
		p.i++
	}
	if p.i >= len(p.data) || p.data[p.i] < 0x40 || p.data[p.i] > 0x7e {
		return // cut off
	}
	if p.data[p.i] == 'm' && p.i-start <= maxSGR && p.sgr.apply(string(p.data[start:p.i])) {
		p.style = p.sgr.String()
	}
	p.i++
}

// skipString drops an OSC, DCS or similar string with its content. One with no
// end takes the rest of the file.
func (p *parser) skipString(bel bool) {
	for p.i < len(p.data) {
		switch p.data[p.i] {
		case 0x18, 0x1a: // CAN and SUB abort
			p.i++
			return
		case 0x07:
			if bel {
				p.i++
				return
			}
		case 0x1b:
			// ESC \ ends it; any other ESC starts a new sequence.
			if p.i+1 < len(p.data) && p.data[p.i+1] == '\\' {
				p.i += 2
			}
			return
		}
		if p.next() == 0x9c {
			return
		}
	}
}

// char adds r if it is a character whose width every terminal agrees on.
func (p *parser) char(r rune) {
	// IsGraphic leaves out controls, bidi and other format characters, and
	// private use. Marks and these ranges join their neighbours, which moves
	// the cells after them.
	if !unicode.IsGraphic(r) || unicode.IsMark(r) ||
		r >= 0x1160 && r <= 0x11ff || r >= 0xd7b0 && r <= 0xd7ff || // Hangul vowels and finals
		r >= 0x1f1e6 && r <= 0x1f1ff || r >= 0x1f3fb && r <= 0x1f3ff { // flags, skin tones
		return
	}
	s := string(r)
	w := ansi.StringWidth(s)
	if w == 0 {
		return
	}
	if ansi.StringWidthWc(s) != w {
		s, w = "?", 1
	}
	// A prepending character takes in whatever follows it, the padding too.
	if ansi.StringWidth(s+"a") != w+1 || ansi.StringWidthWc(s+"a") != w+1 {
		return
	}
	if n := len(p.line); n > 0 && ansi.StringWidth(p.line[n-1].char+s) != p.line[n-1].width+w {
		return
	}
	p.put(s, w)
}

func (p *parser) put(s string, w int) {
	if p.col+w > maxTextCols {
		p.col = maxTextCols // nothing later fits either
		return
	}
	p.line = append(p.line, cell{p.style, s, w})
	p.col += w
}

// sgr is the colours and attributes in force.
type sgr struct {
	attrs  [10]bool // by SGR number
	fg, bg string
}

// apply follows one SGR sequence. It reports false, changing nothing, for
// parameters that are not numbers up to 255.
func (s *sgr) apply(params string) bool {
	var nums []int
	for _, field := range strings.Split(params, ";") {
		sub := strings.Split(field, ":")
		// The colon form of an extended colour may name a colour space.
		if len(sub) == 6 && sub[1] == "2" && sub[2] == "" {
			sub = slices.Delete(sub, 2, 3)
		}
		// Other colon forms, such as underline shapes, are left out.
		if len(sub) > 1 && sub[0] != "38" && sub[0] != "48" {
			continue
		}
		for _, v := range sub {
			n := 0
			if v != "" {
				var err error
				if n, err = strconv.Atoi(v); err != nil || n < 0 || n > 255 {
					return false
				}
			}
			nums = append(nums, n)
		}
	}
	next := *s
	for i := 0; i < len(nums); i++ {
		switch n := nums[i]; {
		case n == 0:
			next = sgr{}
		case n <= 9 && n != 6:
			next.attrs[n] = true
		case n == 22:
			next.attrs[1], next.attrs[2] = false, false
		case n >= 23 && n <= 29 && n != 26:
			next.attrs[n-20] = false
		case n >= 30 && n <= 37, n >= 90 && n <= 97:
			next.fg = strconv.Itoa(n)
		case n >= 40 && n <= 47, n >= 100 && n <= 107:
			next.bg = strconv.Itoa(n)
		case n == 39:
			next.fg = ""
		case n == 49:
			next.bg = ""
		case n == 38 || n == 48 || n == 58: // 58, underline colour, is only skipped
			var size int
			if i+1 < len(nums) {
				size = map[int]int{5: 2, 2: 4}[nums[i+1]]
			}
			if size == 0 || i+size >= len(nums) {
				return false
			}
			parts := make([]string, size+1)
			for k := range parts {
				parts[k] = strconv.Itoa(nums[i+k])
			}
			switch n {
			case 38:
				next.fg = strings.Join(parts, ";")
			case 48:
				next.bg = strings.Join(parts, ";")
			}
			i += size
		}
	}
	*s = next
	return true
}

func (s sgr) String() string {
	var b strings.Builder
	for n, on := range s.attrs {
		if on {
			b.WriteString(";" + strconv.Itoa(n))
		}
	}
	for _, c := range []string{s.fg, s.bg} {
		if c != "" {
			b.WriteString(";" + c)
		}
	}
	return b.String()
}
