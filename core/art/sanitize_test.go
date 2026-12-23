package art

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

var sgrSeq = regexp.MustCompile("\x1b\\[[0-9;]*m")

// drawn draws src and checks what every drawing must hold: the slot's size, a
// reset at the end of each row, and nothing but text and SGR.
func drawn(t *testing.T, src string, cols, rows int) []string {
	t.Helper()
	out := ParseText([]byte(src)).Draw(cols, rows, false)
	if !utf8.ValidString(out) {
		t.Fatalf("not UTF-8: %q", out)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != rows {
		t.Fatalf("%q: %d rows, want %d", src, len(lines), rows)
	}
	for i, l := range lines {
		if !strings.HasSuffix(l, "\x1b[0m") {
			t.Fatalf("row %d has no reset: %q", i, l)
		}
		if w, wc := ansi.StringWidth(l), ansi.StringWidthWc(l); w != cols || wc != cols {
			t.Fatalf("row %d is %d/%d cells, want %d: %q", i, w, wc, cols, l)
		}
		for _, r := range sgrSeq.ReplaceAllString(l, "") {
			if r < 0x20 || r >= 0x7f && r < 0xa0 {
				t.Fatalf("row %d keeps control %U: %q", i, r, l)
			}
		}
		lines[i] = sgrSeq.ReplaceAllString(l, "")
	}
	return lines
}

// text is the visible text, without the padding.
func text(t *testing.T, src string) string {
	t.Helper()
	var out []string
	for _, l := range drawn(t, src, 40, 6) {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func TestTextDropsHostileSequences(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"cursor moves":        {"a\x1b[2Ab\x1b[10;10Hc\x1b[5Cd\x1b[se\x1b[uf", "abcdef"},
		"clear screen":        {"a\x1b[2J\x1b[3J\x1b[Kb\x1bcc", "abc"},
		"modes":               {"a\x1b[?1049h\x1b[?25lb\x1b[>4;2m\x1b[1 qc", "abc"},
		"OSC 52":              {"a\x1b]52;c;aGVsbG8=\x07b", "ab"},
		"OSC 8":               {"\x1b]8;;http://evil.example\x1b\\link\x1b]8;;\x1b\\", "link"},
		"title":               {"a\x1b]0;pwned\x07b\x1b]2;pwned\x1b\\c", "abc"},
		"DCS":                 {"a\x1bPq#0;2;0;0;0\x07~~\x1b\\b", "ab"},
		"APC":                 {"a\x1b_Ga=T,f=100;AAAA\x1b\\b", "ab"},
		"PM and SOS":          {"a\x1b^x\x1b\\b\x1bXy\x1b\\c", "abc"},
		"C1 as UTF-8":         {"a\u009b2Jb\u009d52;c;x\u009cc\u0090q\u009cd\u009f_\u009ce\u0085f", "abcdef"},
		"C1 as raw bytes":     {"a\x9b2Jb\x9d52;c;x\x9cc\x90q\x9cd", "abcd"},
		"C0 and DEL":          {"a\x00\x07\x08\x0b\x0c\x0e\x0f\x7fb", "ab"},
		"charset and others":  {"a\x1b(0b\x1b#8c\x1b7d\x1b8e\x1b=f", "abcdef"},
		"cut off CSI":         {"ab\x1b[38;2;1", "ab"},
		"cut off OSC":         {"ab\x1b]52;c;aGVsbG8", "ab"},
		"cut off DCS":         {"ab\x1bPxyz\n\nmore", "ab"},
		"lone ESC at end":     {"ab\x1b", "ab"},
		"ESC ends a string":   {"a\x1b]0;x\x1b[31mb", "ab"},
		"bidi and zero width": {"a\u202eb\u2066c\u200bd\u200de\ufefff\u00adg\u2028h", "abcdefgh"},
		"marks and joiners":   {"a\u0301b\ufe0fc\U000e0041d", "abcd"},
		"private use":         {"a\U0010eeeeb\ue000c", "abc"},
		"prepended marks":     {"a\u0d4eb\U000111c2\u0d4e", "ab"},
		"invalid UTF-8":       {"a\xffb\xc3c", "a?b?c"},
		"byte order mark":     {"\ufeffab", "ab"},
		"SAUCE record":        {"ab\r\n\x1aSAUCE00title", "ab"},
		"CRLF":                {"ab\r\ncd\r\n", "ab\ncd"},
	} {
		if got := text(t, tc.in); got != tc.want {
			t.Errorf("%s: %q gave %q, want %q", name, tc.in, got, tc.want)
		}
	}
}

func TestTextKeepsColours(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"basic":            {"\x1b[31mx", "\x1b[0;31mx"},
		"bright and back":  {"\x1b[97;104mx", "\x1b[0;97;104mx"},
		"256":              {"\x1b[38;5;200mx", "\x1b[0;38;5;200mx"},
		"truecolor":        {"\x1b[1;38;2;1;2;3;48;2;4;5;6mx", "\x1b[0;1;38;2;1;2;3;48;2;4;5;6mx"},
		"colon form":       {"\x1b[38:2::1:2:3;48:5:7mx", "\x1b[0;38;2;1;2;3;48;5;7mx"},
		"attributes off":   {"\x1b[1;4;7m\x1b[22;24mx", "\x1b[0;7mx"},
		"empty is a reset": {"\x1b[31m\x1b[mx", "x"},
	} {
		out := ParseText([]byte(tc.in)).Draw(1, 1, false)
		if want := tc.want + "\x1b[0m"; out != want && out != "\x1b[0m"+want {
			t.Errorf("%s: %q, want %q", name, out, want)
		}
	}
}

func TestTextRefusesInsaneParameters(t *testing.T) {
	for _, in := range []string{
		"\x1b[99999999999999999999mx", "\x1b[38;5;999mx", "\x1b[31;1000mx",
		"\x1b[" + strings.Repeat("1;", 5000) + "31mx", "\x1b[38;2;1mx", "\x1b[38mx",
	} {
		if out := ParseText([]byte(in)).Draw(1, 1, false); out != "x\x1b[0m" {
			t.Errorf("%.40q: %q", in, out)
		}
	}
}

func TestTextColourCarriesOverRows(t *testing.T) {
	rows := strings.Split(ParseText([]byte("\x1b[32mab\ncd")).Draw(2, 2, false), "\n")
	if rows[1] != "\x1b[0;32mcd\x1b[0m" {
		t.Fatalf("second row %q", rows[1])
	}
}

func TestTextCropsAndPads(t *testing.T) {
	long := strings.Repeat("0123456789", 100)
	got := drawn(t, strings.Repeat(long+"\n", 500), 8, 3)
	if got[0] != "01234567" || got[2] != "01234567" {
		t.Fatalf("not cropped from the top left: %q", got)
	}
	// Smaller art is centred as one block.
	got = drawn(t, "ab\nc", 6, 4)
	if want := []string{"      ", "  ab  ", "  c   ", "      "}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", got)
	}
	// A wide rune on the edge is left out, not split.
	got = drawn(t, "abc漢字", 4, 1)
	if got[0] != "abc " {
		t.Fatalf("got %q", got)
	}
	drawn(t, "漢字漢字漢字\n한글\n🎵🎶x\n🇩🇪👍🏽\n\u1100\u1161\u11a8\n👨‍👩‍👧\n☂️1️⃣", 7, 8)
}

func TestTextTabs(t *testing.T) {
	got := drawn(t, "a\tb\n\tc", 12, 2)
	if got[0] != " a       b  " || got[1] != "         c  " {
		t.Fatalf("got %q", got)
	}
}

func TestTextEmpty(t *testing.T) {
	for _, in := range []string{"", "\n\n  \n", "\x1b]0;x\x07", "\x1b[31m"} {
		if !ParseText([]byte(in)).Empty() {
			t.Errorf("%q is not empty", in)
		}
	}
	if ParseText([]byte("\x1b[41m  ")).Empty() {
		t.Error("a coloured background is something to show")
	}
}

func FuzzParseText(f *testing.F) {
	for _, s := range []string{"\x1b[31mab\ncd", "\x1b]52;c;x\x07", "\x9b2J漢\t\u200d🇩🇪", "a\x1b"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) { drawn(t, string(b), 9, 4) })
}

// Underline colour is not drawn, but its arguments must not be read as
// attributes of their own.
func TestTextSkipsUnderlineColour(t *testing.T) {
	for in, want := range map[string]string{
		"\x1b[4;58;5;196mx":         "\x1b[0;4mx",
		"\x1b[31;58;2;0;0;0mx":      "\x1b[0;31mx",
		"\x1b[58;2;1;2;3;1mx":       "\x1b[0;1mx",
		"\x1b[31;58:2::1:2:3;59mx":  "\x1b[0;31mx",
		"\x1b[31;58:5:5mx":          "\x1b[0;31mx",
		"\x1b[31m\x1b[0;58;5mx":     "\x1b[0;31mx",
		"\x1b[31m\x1b[0;58;2;1;2mx": "\x1b[0;31mx",
		"\x1b[31m\x1b[0;58mx":       "\x1b[0;31mx",
	} {
		if out := ParseText([]byte(in)).Draw(1, 1, false); out != want+"\x1b[0m" {
			t.Errorf("%q: %q, want %q", in, out, want)
		}
	}
}
