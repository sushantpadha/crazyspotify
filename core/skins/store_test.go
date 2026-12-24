package skins

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
)

func TestNormalizeName(t *testing.T) {
	for in, want := range map[string]string{"Grass Land": "grass-land", " a_b-1 ": "a_b-1", "X": "x"} {
		if got, err := NormalizeName(in); err != nil || got != want {
			t.Errorf("%q -> %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "a/b", "../x", "a.b", "é", strings.Repeat("a", 33), "your look", "Your-Look", "a\x00b"} {
		if _, err := NormalizeName(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// A look can't be named "your look" and so can't take its place in the menu.
func TestYourLookNeverNamesAFile(t *testing.T) {
	setup(t, "")
	if err := Save(YourLook, Look{}); err == nil {
		t.Fatal("saved as your look")
	}
	writeSkin(t, "your-look", "skin: 1\n")
	for _, i := range List() {
		if i.Name == "your-look" {
			t.Fatal("listed")
		}
	}
}

func TestBuiltinDefaultMatchesConfig(t *testing.T) {
	d, err := Load("default")
	if err != nil || !d.Builtin {
		t.Fatal(err)
	}
	if got, want := FromConfig(utils.DefaultConfig()), d.Look; !reflect.DeepEqual(got, want) {
		t.Fatalf("default skin differs from DefaultConfig:\n%+v\n%+v", got, want)
	}
}

func TestBuiltinFilesMatchOrder(t *testing.T) {
	files, _ := builtinFS.ReadDir("builtin")
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimSuffix(f.Name(), ".yml"))
	}
	if len(got) != len(builtinOrder) {
		t.Fatalf("files %v, order %v", got, builtinOrder)
	}
	for _, n := range got {
		if _, ok := builtins()[n]; !ok {
			t.Errorf("%s is embedded but not in builtinOrder", n)
		}
	}
	if !reflect.DeepEqual(Builtins(), builtinOrder) {
		t.Fatal("Builtins() differs")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	setup(t, "")
	if _, err := os.Stat(Dir()); !os.IsNotExist(err) {
		t.Fatal("the directory exists before the first save")
	}
	l := Look{ThemeName: ptr("nord"), Cassette: ptr("minimal"), LyricsMaxLines: ptr(3)}
	if err := Save("My Skin", l); err != nil {
		t.Fatal(err)
	}
	s, err := Load("my-skin")
	if err != nil || s.Builtin || s.Linked || *s.ThemeName != "nord" || *s.LyricsMaxLines != 3 || s.VizColor != nil {
		t.Fatalf("%+v %v", s, err)
	}
	if !Exists("MY-SKIN") || Exists("other") || !Exists("default") {
		t.Fatal("Exists")
	}
	if entries, _ := os.ReadDir(Dir()); len(entries) != 1 {
		t.Fatalf("temp files left: %v", entries)
	}
	if err := Remove("my-skin"); err != nil || Exists("my-skin") {
		t.Fatal(err)
	}
	if err := Remove("my-skin"); err == nil {
		t.Fatal("removed twice")
	}
}

func TestBuiltinNamesRefused(t *testing.T) {
	setup(t, "")
	if err := Save("default", Look{}); err == nil {
		t.Fatal("saved over a built-in")
	}
	if err := Remove("default"); err == nil {
		t.Fatal("removed a built-in")
	}
	if _, err := os.Stat(Dir()); !os.IsNotExist(err) {
		t.Fatal("a refused save made the directory")
	}
	// A file named like a built-in never shadows it.
	writeSkin(t, "default", "theme: {name: nord}\n")
	if d, _ := Load("default"); *d.ThemeName != "default" {
		t.Fatal("file shadowed the built-in")
	}
}

func TestListOrderAndBrokenFiles(t *testing.T) {
	setup(t, "")
	writeSkin(t, "zeta", "skin: 1\n")
	writeSkin(t, "alpha", "skin: 1\n")
	writeSkin(t, "future", "skin: 9\n")
	writeSkin(t, "junk", "- 1\n- 2\n")
	writeSkin(t, "Bad Name", "skin: 1\n")
	os.WriteFile(filepath.Join(Dir(), "notes.txt"), []byte("x"), 0o644)
	os.Mkdir(filepath.Join(Dir(), "dir.yml"), 0o755)
	os.Symlink(filepath.Join(Dir(), "nowhere.yml"), filepath.Join(Dir(), "dangling.yml"))
	if err := syscall.Mkfifo(filepath.Join(Dir(), "pipe.yml"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan []Info)
	go func() { done <- List() }()
	var got []Info
	select {
	case got = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("List hangs on a FIFO")
	}
	var names []string
	bad := map[string]bool{}
	for _, i := range got {
		names = append(names, i.Name)
		bad[i.Name] = i.Err != ""
	}
	want := []string{"default", "grassland", "pastel", "phosphor", "alpha", "dangling", "dir", "future", "junk", "pipe", "zeta"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("names %v", names)
	}
	for _, n := range []string{"dangling", "dir", "future", "junk", "pipe"} {
		if !bad[n] {
			t.Errorf("%s has no error", n)
		}
	}
	if bad["alpha"] || bad["zeta"] || bad["default"] || !got[0].Builtin {
		t.Fatalf("good skins marked broken: %+v", got)
	}
}

func TestLoadRefusesNonRegularFiles(t *testing.T) {
	setup(t, "")
	writeSkin(t, "big", "skin: 1\n# "+strings.Repeat("x", MaxBytes))
	if _, err := Load("big"); err == nil {
		t.Fatal("4 MB+ file loaded")
	}
	if err := syscall.Mkfifo(filepath.Join(Dir(), "pipe.yml"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	go func() { _, err := Load("pipe"); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("FIFO loaded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Load hangs on a FIFO")
	}
	os.Mkdir(filepath.Join(Dir(), "d.yml"), 0o755)
	if _, err := Load("d"); err == nil {
		t.Fatal("directory loaded")
	}
	os.Symlink("/nonexistent/x.yml", filepath.Join(Dir(), "broken.yml"))
	if _, err := Load("broken"); err == nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("broken link: %v", err)
	}
	// A link to a device is not a regular file either.
	os.Symlink("/dev/zero", filepath.Join(Dir(), "zero.yml"))
	if _, err := Load("zero"); err == nil {
		t.Fatal("device loaded")
	}
}

func TestSymlinkedSkin(t *testing.T) {
	setup(t, "")
	target := filepath.Join(t.TempDir(), "dotfiles-skin.yml")
	os.WriteFile(target, []byte("skin: 1\ntheme: {name: dracula}\n"), 0o644)
	os.MkdirAll(Dir(), 0o755)
	link := filepath.Join(Dir(), "mine.yml")
	os.Symlink(target, link)
	s, err := Load("mine")
	if err != nil || !s.Linked || *s.ThemeName != "dracula" {
		t.Fatalf("%+v %v", s, err)
	}
	if l := List(); !l[len(builtinOrder)].Linked || l[len(builtinOrder)].Name != "mine" {
		t.Fatalf("%+v", l)
	}
	// Saving replaces the link and leaves the target alone.
	if err := Save("mine", Look{ThemeName: ptr("nord")}); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("link kept")
	}
	if !strings.Contains(read(t, target), "dracula") {
		t.Fatal("target changed")
	}
	// Remove takes only the link.
	os.Remove(link)
	os.Symlink(target, link)
	if err := Remove("mine"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal("target removed")
	}
}

func TestLinkedArt(t *testing.T) {
	setup(t, "")
	src := filepath.Join(t.TempDir(), "real.png")
	os.WriteFile(src, pngBytes(t, 5, 5), 0o644)
	os.MkdirAll(Dir(), 0o755)
	os.Symlink(src, filepath.Join(Dir(), "pic.png"))
	writeSkin(t, "linked", "ui: {cassette: art, art_file: pic.png}\n")
	s, err := Load("linked")
	if err != nil || !s.Linked {
		t.Fatalf("%+v %v", s, err)
	}
	f, err := ResolveArt("skin:linked")
	if err != nil || f.Image == nil {
		t.Fatalf("%+v %v", f, err)
	}
	data, linked, err := Export("linked")
	if err != nil || !linked {
		t.Fatalf("linked %v err %v", linked, err)
	}
	out, _, err := Parse(data)
	if err != nil || out.Art == nil || out.ArtFile != nil {
		t.Fatalf("export did not pack the art: %+v %v\n%s", out, err, data)
	}
	// Broken art: export fails, and ResolveArt says so.
	os.Remove(src)
	if data, _, err := Export("linked"); err == nil || data != nil {
		t.Fatalf("export of unreadable art: %v", err)
	}
	if _, err := ResolveArt("skin:linked"); err == nil {
		t.Fatal("resolved a broken link")
	}
}

func TestSavePacksOwnArt(t *testing.T) {
	setup(t, "")
	pic := filepath.Join(t.TempDir(), "mine.png")
	os.WriteFile(pic, pngBytes(t, 6, 6), 0o644)
	if err := Save("pic", Look{Cassette: ptr("art"), ArtFile: ptr(pic)}); err != nil {
		t.Fatal(err)
	}
	s, _ := Load("pic")
	if s.Art == nil || s.Art.Type != "png" || s.ArtFile != nil {
		t.Fatalf("%+v", s.Look)
	}
	// Through a skin: reference, then the skin itself can go.
	if err := Save("again", Look{Cassette: ptr("art"), ArtFile: ptr("skin:pic")}); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("again"); s.Art == nil {
		t.Fatal("not packed through the reference")
	}
	// A built-in piece stays a name; art with another cassette is dropped.
	Save("piece", Look{Cassette: ptr("art"), ArtFile: ptr("cd")})
	if s, _ := Load("piece"); s.Art != nil || *s.ArtFile != "cd" {
		t.Fatalf("%+v", s.Look)
	}
	Save("plain", Look{Cassette: ptr("classic"), ArtFile: ptr(pic)})
	if s, _ := Load("plain"); s.Art != nil || s.ArtFile != nil {
		t.Fatalf("%+v", s.Look)
	}
	// Unreadable art fails and writes nothing.
	if err := Save("gone", Look{Cassette: ptr("art"), ArtFile: ptr("/nonexistent/x.png")}); err == nil || Exists("gone") {
		t.Fatalf("saved with unreadable art: %v", err)
	}
	if err := Save("evil", Look{Cassette: ptr("art"), ArtFile: ptr("/etc/passwd")}); err == nil {
		t.Fatal("packed a non-art file")
	}
}

func TestImport(t *testing.T) {
	setup(t, "")
	src := filepath.Join(t.TempDir(), "in.yml")
	os.WriteFile(src, []byte("skin: 1\nauth: {client_id: x}\ntheme: {name: nord}\nui: {cassette: art, art_file: secret.png}\n"), 0o644)
	skipped, err := Import(src, "got")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, skipped, "auth")
	mustContain(t, skipped, "secret.png")
	body := read(t, filepath.Join(Dir(), "got.yml"))
	if strings.Contains(body, "auth") || strings.Contains(body, "secret.png") || !strings.Contains(body, "nord") {
		t.Fatalf("not a clean copy:\n%s", body)
	}
	os.WriteFile(src, []byte("skin: 5\n"), 0o644)
	if _, err := Import(src, "newer"); err == nil || Exists("newer") {
		t.Fatalf("imported a newer format: %v", err)
	}
	if _, err := Import(filepath.Join(t.TempDir(), "none.yml"), "x"); err == nil {
		t.Fatal("imported a missing file")
	}
}

func TestExportBuiltin(t *testing.T) {
	setup(t, "")
	data, linked, err := Export("default")
	if err != nil || linked || !strings.Contains(string(data), "name: default") {
		t.Fatalf("%q %v %v", data, linked, err)
	}
}

func TestHostileSkinFiles(t *testing.T) {
	setup(t, "")
	writeSkin(t, "evil", "skin: 1\nauth: {client_id: x}\nhooks: {on_track_change: [sh, -c, id]}\nui: {art_file: ../../etc/passwd, cassette: art}\ntheme: {name: nord}\n")
	s, err := Load("evil")
	if err != nil {
		t.Fatal(err)
	}
	if s.ArtFile != nil || *s.ThemeName != "nord" || len(s.Skipped) != 3 {
		t.Fatalf("%+v %q", s.Look, s.Skipped)
	}
	if _, err := Apply("evil"); err != nil {
		t.Fatal(err)
	}
	if cfg := utils.GetConfig(); len(cfg.Hooks.OnTrackChange) != 0 || cfg.Auth.ClientID != "" {
		t.Fatalf("a skin reached auth or hooks: %+v", cfg.Hooks)
	}
	if body := read(t, utils.ConfigPath()); strings.Contains(body, "hooks") || strings.Contains(body, "passwd") {
		t.Fatalf("config.yml:\n%s", body)
	}
}

// The table in the spec's "Built-in skins". Every built-in sets every look
// key, and none of them is skipped in part.
func TestBuiltinSkinsMatchTheSpec(t *testing.T) {
	if want := []string{"default", "grassland", "pastel", "phosphor"}; !reflect.DeepEqual(Builtins(), want) {
		t.Fatalf("order %v, want %v", Builtins(), want)
	}
	for name, want := range map[string]struct {
		theme, cassette, art, viz, layout string
	}{
		"default":   {"default", "classic", "", "solid", "truncate"},
		"grassland": {"overworld", "art", "block", "height", "wrap"},
		"pastel":    {"catppuccin", "art", "vinyl", "gradient", "wrap"},
		"phosphor":  {"green-screen", "minimal", "", "solid", "truncate"},
	} {
		s, err := Load(name)
		if err != nil || !s.Builtin || len(s.Skipped) > 0 {
			t.Errorf("%s: %v %v", name, err, s.Skipped)
			continue
		}
		l := s.Look
		if l.ThemeName == nil || l.Cassette == nil || l.VizEnabled == nil || l.VizColor == nil || l.LyricsLayout == nil || l.LyricsMaxLines == nil {
			t.Errorf("%s leaves a look key out: %+v", name, l)
			continue
		}
		art := ""
		if l.ArtFile != nil {
			art = *l.ArtFile
		}
		if *l.ThemeName != want.theme || *l.Cassette != want.cassette || art != want.art || *l.VizColor != want.viz ||
			*l.LyricsLayout != want.layout || !*l.VizEnabled || *l.LyricsMaxLines != 0 || l.ThemeColors != nil || l.Art != nil {
			t.Errorf("%s: got %+v", name, l)
		}
	}
}

// Applying each built-in leaves the config on that look, and the Current
// check names it.
func TestApplyEachBuiltin(t *testing.T) {
	for _, name := range Builtins() {
		t.Run(name, func(t *testing.T) {
			setup(t, "")
			if skipped, err := Apply(name); err != nil || len(skipped) > 0 {
				t.Fatalf("%v %v", err, skipped)
			}
			cfg := utils.GetConfig()
			if s, _ := Load(name); *s.ThemeName != cfg.Theme.Name || *s.Cassette != cfg.UI.Cassette {
				t.Fatalf("config %+v", cfg.UI)
			}
			if got := Current(); got.Name != name || got.Yours {
				t.Fatalf("current %+v", got)
			}
		})
	}
}
