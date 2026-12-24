package skins

import (
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/textutil"
)

func TestParseFull(t *testing.T) {
	art := b64(pngBytes(t, 4, 4))
	l, skipped, err := Parse([]byte(`skin: 1
theme:
  name: Gruvbox
  colors: {accent: "#8EC07C"}
ui: {cassette: art, art_file: vinyl}
art: {type: png, data: ` + art + `}
visualizer: {enabled: false, color: gradient}
lyrics: {layout: wrap, max_lines: 0}
`))
	if err != nil || len(skipped) != 0 {
		t.Fatalf("err %v skipped %v", err, skipped)
	}
	if *l.ThemeName != "gruvbox" || l.ThemeColors["accent"] != "#8ec07c" || *l.Cassette != "art" || *l.ArtFile != "vinyl" {
		t.Fatalf("%+v", l)
	}
	if l.Art == nil || l.Art.Type != "png" || *l.VizEnabled || *l.VizColor != "gradient" || *l.LyricsLayout != "wrap" {
		t.Fatalf("%+v", l)
	}
	if l.LyricsMaxLines == nil || *l.LyricsMaxLines != 0 {
		t.Fatal("max_lines: 0 must be present, not absent")
	}
}

func TestParseAbsentIsNil(t *testing.T) {
	l, _, err := Parse([]byte("skin: 1\ntheme: {name: nord}\n"))
	if err != nil || l.Cassette != nil || l.VizEnabled != nil || l.LyricsMaxLines != nil || l.ThemeColors != nil || l.Art != nil {
		t.Fatalf("%+v %v", l, err)
	}
	if _, _, err := Parse(nil); err == nil {
		t.Fatal("an empty file is not a skin")
	}
}

func TestParseSkipsUnknownKeys(t *testing.T) {
	l, skipped, err := Parse([]byte(`skin: 1
auth: {client_id: x}
hooks: {on_track_change: [rm, -rf]}
ui: {panel_width: wide, cassette: minimal}
visualizer: {fps: 30}
lyrics: {enabled: true}
theme: {name: nord, colors: {nope: "#000000"}}
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"`auth`", "`hooks`", "`ui.panel_width`", "`visualizer.fps`", "`lyrics.enabled`", "`theme.colors.nope`"} {
		mustContain(t, skipped, k)
	}
	if *l.Cassette != "minimal" || *l.ThemeName != "nord" {
		t.Fatalf("good keys lost: %+v", l)
	}
}

func TestParseSkipsBadValues(t *testing.T) {
	l, skipped, err := Parse([]byte(`skin: 1
theme: {name: nope, colors: {accent: red, text: "#12345", muted: "#abcdef"}}
ui: {cassette: huge}
visualizer: {enabled: maybe, color: neon}
lyrics: {layout: sideways, max_lines: 51}
`))
	if err != nil {
		t.Fatal(err)
	}
	if l.ThemeName != nil || l.Cassette != nil || l.VizEnabled != nil || l.VizColor != nil || l.LyricsLayout != nil || l.LyricsMaxLines != nil {
		t.Fatalf("bad values kept: %+v", l)
	}
	if len(l.ThemeColors) != 1 || l.ThemeColors["muted"] != "#abcdef" {
		t.Fatalf("colors %v", l.ThemeColors)
	}
	if len(skipped) != 8 {
		t.Fatalf("skipped %d: %q", len(skipped), skipped)
	}
}

func TestParseUnquotedHexIsSkipped(t *testing.T) {
	l, skipped, err := Parse([]byte("skin: 1\ntheme:\n  colors:\n    accent: #8ec07c\n"))
	if err != nil || len(l.ThemeColors) != 0 || len(skipped) != 1 {
		t.Fatalf("%+v %q %v", l, skipped, err)
	}
}

func TestParseArtFile(t *testing.T) {
	for v, ok := range map[string]bool{
		"vinyl": true, "CD": true, "pic.png": true, "a_b-c.TXT": true, "x.jpg": true,
		"../x.png": false, "sub/x.png": false, "/etc/passwd": false, "..": false, "x.png/": false,
		".hidden.png": false, "x.exe": false, "noext": false, "skin:other": false, "~/x.png": false, "a..b.png": false,
		`c:\x.png`: false, "": false,
	} {
		l, skipped, err := Parse([]byte("skin: 1\nui:\n  art_file: '" + v + "'\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := l.ArtFile != nil; got != ok {
			t.Errorf("art_file %q kept=%v want %v (skipped %q)", v, got, ok, skipped)
		}
	}
}

func TestParseNewerVersion(t *testing.T) {
	if _, _, err := Parse([]byte("skin: 2\n")); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("err %v", err)
	}
}

func TestParseNeedsAVersion(t *testing.T) {
	for name, in := range map[string]string{
		"missing": "theme: {name: nord}\n", "word": "skin: soon\n", "float": "skin: 1.5\n",
		"zero": "skin: 0\n", "map": "skin: {a: b}\n", "empty": "", "comment": "# nothing\n",
	} {
		if l, _, err := Parse([]byte(in)); err == nil || !strings.Contains(err.Error(), "not a skin file") || l.ThemeName != nil {
			t.Errorf("%s: %+v %v", name, l, err)
		}
	}
}

func TestParseCleansControlCharacters(t *testing.T) {
	in := "skin: 1\n\"bo\\e[31mgus\\a\": 1\ntheme: {name: \"x\\e]0;pwn\\a\"}\nlyrics: {\"l\\e[2Jay\": 1}\n"
	_, skipped, err := Parse([]byte(in))
	if err != nil || len(skipped) < 3 {
		t.Fatalf("%q %v", skipped, err)
	}
	for _, sk := range skipped {
		if clean(sk) != sk {
			t.Errorf("control characters in %q", sk)
		}
	}
	_, _, err = Parse([]byte("skin: \"9\\e[2J\"\n"))
	if err == nil || clean(err.Error()) != err.Error() {
		t.Fatalf("%q", err)
	}
	_, _, err = Parse([]byte("a: \"x\\e[2J\"\n\tb"))
	if err == nil || clean(err.Error()) != err.Error() {
		t.Fatalf("%q", err)
	}
}

func TestParseHostile(t *testing.T) {
	bomb := "a: &a [x, x, x, x, x, x, x, x, x]\nb: &b [*a, *a, *a, *a, *a, *a, *a, *a, *a]\nc: &c [*b, *b, *b, *b, *b, *b, *b, *b, *b]\n" +
		"d: &d [*c, *c, *c, *c, *c, *c, *c, *c, *c]\ne: &e [*d, *d, *d, *d, *d, *d, *d, *d, *d]\nf: &f [*e, *e, *e, *e, *e, *e, *e, *e, *e]\ntheme: *f\n"
	for name, in := range map[string]string{
		"alias bomb":   bomb,
		"alias":        "theme: &t {name: nord}\nui: *t\n",
		"merge key":    "x: &x {name: nord}\ntheme: {<<: *x}\n",
		"list":         "- a\n- b\n",
		"scalar":       "hello\n",
		"binary":       "\x00\x01\x02\xff\xfe",
		"tab":          "theme:\n\tname: x\n",
		"deep":         strings.Repeat("[", 20000),
		"huge":         strings.Repeat("a: b\n", MaxBytes/4),
		"unclosed":     "theme: {name: ",
		"key is map":   "? {a: b}\n: c\n",
		"key is alias": "x: &k z\n*k : 1\n",
	} {
		l, _, err := Parse([]byte(in)) // must not panic or hang
		if err == nil && (l.ThemeName != nil || l.Cassette != nil) {
			t.Errorf("%s: took values from hostile input: %+v", name, l)
		}
		if name != "key is map" && err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestParseBadArt(t *testing.T) {
	big := pngBytes(t, 2001, 1)
	for name, a := range map[string]string{
		"bad base64":     "{type: png, data: '!!!not base64'}",
		"empty":          "{type: png, data: ''}",
		"not an image":   "{type: png, data: " + b64([]byte("hello")) + "}",
		"too many sides": "{type: png, data: " + b64(big) + "}",
		"bad type":       "{type: gif, data: " + b64(pngBytes(t, 2, 2)) + "}",
		"no type":        "{data: " + b64(pngBytes(t, 2, 2)) + "}",
		"blank text":     "{type: txt, data: " + b64([]byte("  \n ")) + "}",
		"oversized":      "{type: png, data: " + b64(make([]byte, 2<<20+1)) + "}",
		"not a map":      "[1, 2]",
	} {
		l, skipped, err := Parse([]byte("skin: 1\nart: " + a + "\n"))
		if err != nil || l.Art != nil || len(skipped) != 1 {
			t.Errorf("%s: art %v skipped %q err %v", name, l.Art, skipped, err)
		}
	}
	// Text art, wrapped base64 across lines.
	enc := b64([]byte("hello\nworld\n"))
	l, _, err := Parse([]byte("skin: 1\nart:\n  type: txt\n  data: |\n    " + enc[:8] + "\n    " + enc[8:] + "\n"))
	if err != nil || l.Art == nil || l.Art.Type != "txt" {
		t.Fatalf("%+v %v", l.Art, err)
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	in := Look{
		ThemeName: ptr("nord"), ThemeColors: map[string]string{"accent": "#8ec07c"}, Cassette: ptr("art"),
		Art: &Art{"png", pngBytes(t, 3, 3)}, VizEnabled: ptr(false), VizColor: ptr("height"),
		LyricsLayout: ptr("wide"), LyricsMaxLines: ptr(0),
	}
	data, err := Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	out, skipped, err := Parse(data)
	if err != nil || len(skipped) != 0 {
		t.Fatalf("%v %q\n%s", err, skipped, data)
	}
	if *out.ThemeName != "nord" || out.ThemeColors["accent"] != "#8ec07c" || !bytesEqual(out.Art.Data, in.Art.Data) || *out.LyricsMaxLines != 0 || *out.VizEnabled {
		t.Fatalf("%+v", out)
	}
	if data, _ := Encode(Look{}); string(data) != "skin: 1\n" {
		t.Fatalf("empty look: %q", data)
	}
}

func clean(s string) string { return textutil.StripControl(s) }

func bytesEqual(a, b []byte) bool { return string(a) == string(b) }
