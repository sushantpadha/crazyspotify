package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

type skinRig struct {
	t         *testing.T
	cwd       string
	in        string
	term      bool
	out, errw bytes.Buffer
}

func newSkinRig(t *testing.T) *skinRig {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state"))
	t.Cleanup(utils.SetConfig(utils.DefaultConfig()))
	cwd := filepath.Join(dir, "cwd")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	return &skinRig{t: t, cwd: cwd}
}

func (r *skinRig) run(args ...string) int {
	r.out.Reset()
	r.errw.Reset()
	env := skinEnv{in: strings.NewReader(r.in), out: &r.out, err: &r.errw, isTerminal: func() bool { return r.term }, cwd: r.cwd}
	return skinRun(env, args)
}

func (r *skinRig) write(p, body string) string {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
	return p
}

func (r *skinRig) own(name, body string) string {
	return r.write(filepath.Join(skins.Dir(), name+".yml"), body)
}

const mini = "skin: 1\ntheme:\n  name: gruvbox\n"

func TestSkinUsage(t *testing.T) {
	r := newSkinRig(t)
	for _, args := range [][]string{nil, {"bogus"}, {"import"}, {"export"}, {"remove", "a", "b"}, {"list", "x"}} {
		if code := r.run(args...); code != 1 || !strings.Contains(r.errw.String(), "Usage: crazyspotify skin") {
			t.Errorf("%v: code %d, stderr %q", args, code, r.errw.String())
		}
	}
}

func TestUsageNamesSkin(t *testing.T) {
	out := captureStdout(t, func() { printUsage() })
	if !strings.Contains(out, "skin") {
		t.Fatal(out)
	}
}

func TestSkinList(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", mini)
	r.own("bad", "skin: 9\n")
	target := r.write(filepath.Join(r.cwd, "real.yml"), mini)
	if err := os.Symlink(target, filepath.Join(skins.Dir(), "linked.yml")); err != nil {
		t.Fatal(err)
	}
	if code := r.run("list"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	lines := strings.Split(strings.TrimSpace(r.out.String()), "\n")
	if lines[0] != skins.Dir() {
		t.Fatalf("first line %q", lines[0])
	}
	out := r.out.String()
	for _, want := range []string{"* default", "built-in", "mine", "(linked)", "bad"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "your look") {
		t.Errorf("default look shown as yours:\n%s", out)
	}
}

func TestSkinListYourLookAndChanged(t *testing.T) {
	r := newSkinRig(t)
	cfg := utils.DefaultConfig()
	cfg.Theme.Name = "gruvbox"
	t.Cleanup(utils.SetConfig(cfg))
	r.run("list")
	if !strings.Contains(r.out.String(), "* your look") {
		t.Errorf("want your look marked:\n%s", r.out.String())
	}
	if strings.Contains(r.out.String(), "* default") {
		t.Errorf("default marked:\n%s", r.out.String())
	}
}

func TestSkinListStripsControl(t *testing.T) {
	r := newSkinRig(t)
	r.own("evil", "skin: 1\n\x1b]0;pwn\x07theme: [\n")
	r.run("list")
	if strings.ContainsAny(r.out.String(), "\x1b\x07") {
		t.Fatalf("control characters printed: %q", r.out.String())
	}
}

func TestSkinImport(t *testing.T) {
	r := newSkinRig(t)
	src := r.write(filepath.Join(r.cwd, "My Skin.yaml"), "skin: 1\ntheme:\n  name: gruvbox\nui:\n  art_file: pic.png\nbogus: 1\n")
	if code := r.run("import", src); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	dest := filepath.Join(skins.Dir(), "my-skin.yml")
	if _, err := os.Stat(dest); err != nil {
		t.Fatal(err)
	}
	out := r.out.String()
	if !strings.Contains(out, "pic.png") || !strings.Contains(out, dest) {
		t.Errorf("output:\n%s", out)
	}
}

func TestSkinImportRefusals(t *testing.T) {
	r := newSkinRig(t)
	if code := r.run("import", r.write(filepath.Join(r.cwd, "default.yml"), mini)); code != 1 || !strings.Contains(r.errw.String(), "built-in") {
		t.Errorf("built-in: %d %q", code, r.errw.String())
	}
	if code := r.run("import", r.write(filepath.Join(r.cwd, "bad name!.yml"), mini)); code != 1 {
		t.Errorf("bad name: %d", code)
	}
	if code := r.run("import", filepath.Join(r.cwd, "missing.yml")); code != 1 {
		t.Errorf("missing: %d", code)
	}
	if code := r.run("import", r.write(filepath.Join(r.cwd, "new.yml"), "skin: 9\n")); code != 1 {
		t.Errorf("newer: %d", code)
	}
	if _, err := os.Stat(skins.Dir()); err == nil {
		t.Error("skins dir created by refused imports")
	}
}

func TestSkinImportReplace(t *testing.T) {
	r := newSkinRig(t)
	dest := r.own("mine", mini)
	src := r.write(filepath.Join(r.cwd, "mine.yml"), "skin: 1\ntheme:\n  name: nord\n")

	r.term, r.in = false, ""
	if code := r.run("import", src); code != 1 || read(t, dest) != mini {
		t.Fatalf("no terminal: code %d, %q", code, read(t, dest))
	}
	r.term, r.in = true, "n\n"
	if code := r.run("import", src); code != 1 || read(t, dest) != mini {
		t.Fatalf("answer n: code %d", code)
	}
	if !strings.Contains(r.out.String(), "[y/N]") {
		t.Errorf("no prompt: %q", r.out.String())
	}
	r.term, r.in = true, "y\n"
	if code := r.run("import", src); code != 0 || !strings.Contains(read(t, dest), "nord") {
		t.Fatalf("answer y: code %d %q", code, r.errw.String())
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSkinExport(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", mini)
	if code := r.run("export", "Mine"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	if !strings.Contains(read(t, filepath.Join(r.cwd, "mine.yml")), "gruvbox") {
		t.Error("exported file wrong")
	}
	if r.errw.Len() != 0 {
		t.Errorf("unexpected warning %q", r.errw.String())
	}
	if code := r.run("export", "default"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	if code := r.run("export", "nope"); code != 1 {
		t.Errorf("missing skin: %d", code)
	}
}

func TestSkinExportDoesNotFollowSymlink(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", mini)
	victim := r.write(filepath.Join(r.cwd, "..", "victim"), "keep")
	if err := os.Symlink(victim, filepath.Join(r.cwd, "mine.yml")); err != nil {
		t.Fatal(err)
	}
	r.term, r.in = true, "y\n"
	if code := r.run("export", "mine"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	if read(t, victim) != "keep" {
		t.Fatal("wrote through the symlink")
	}
	if fi, _ := os.Lstat(filepath.Join(r.cwd, "mine.yml")); fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("link left in place")
	}
}

func TestSkinExportReplace(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", mini)
	dest := r.write(filepath.Join(r.cwd, "mine.yml"), "old")
	if code := r.run("export", "mine"); code != 1 || read(t, dest) != "old" {
		t.Fatalf("no terminal: %d", code)
	}
	r.term, r.in = true, "\n"
	if code := r.run("export", "mine"); code != 1 || read(t, dest) != "old" {
		t.Fatalf("empty answer: %d", code)
	}
	r.in = "yes\n"
	if code := r.run("export", "mine"); code != 0 || read(t, dest) == "old" {
		t.Fatalf("yes: %d", code)
	}
}

func TestSkinExportLinkedWarns(t *testing.T) {
	r := newSkinRig(t)
	target := r.write(filepath.Join(r.cwd, "real.yml"), mini)
	if err := os.MkdirAll(skins.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(skins.Dir(), "linked.yml")); err != nil {
		t.Fatal(err)
	}
	r.cwd = t.TempDir()
	if code := r.run("export", "linked"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	if !strings.Contains(r.errw.String(), "links break on another computer") || !strings.Contains(r.errw.String(), "packed") {
		t.Errorf("warning %q", r.errw.String())
	}
}

func TestSkinExportBrokenArtWritesNothing(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", "skin: 1\nui:\n  cassette: art\n  art_file: gone.png\n")
	if err := os.Symlink("/nonexistent", filepath.Join(skins.Dir(), "gone.png")); err != nil {
		t.Fatal(err)
	}
	if code := r.run("export", "mine"); code != 1 {
		t.Fatalf("code %d", code)
	}
	if _, err := os.Stat(filepath.Join(r.cwd, "mine.yml")); err == nil {
		t.Fatal("file written")
	}
}

func TestSkinRemove(t *testing.T) {
	r := newSkinRig(t)
	p := r.own("mine", mini)
	if code := r.run("remove", "Mine"); code != 0 {
		t.Fatal(code, r.errw.String())
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("still there")
	}
	if code := r.run("remove", "mine"); code != 1 {
		t.Errorf("missing: %d", code)
	}
	if code := r.run("remove", "default"); code != 1 || !strings.Contains(r.errw.String(), "built-in") {
		t.Errorf("built-in: %d %q", code, r.errw.String())
	}
}

func TestSkinRemoveLinkKeepsTarget(t *testing.T) {
	r := newSkinRig(t)
	target := r.write(filepath.Join(r.cwd, "real.yml"), mini)
	if err := os.MkdirAll(skins.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(skins.Dir(), "linked.yml")); err != nil {
		t.Fatal(err)
	}
	if code := r.run("remove", "linked"); code != 0 {
		t.Fatal(code)
	}
	if read(t, target) != mini {
		t.Fatal("target changed")
	}
}

func TestSkinRemoveSaysWhenArtInUse(t *testing.T) {
	r := newSkinRig(t)
	r.own("mine", mini)
	cfg := utils.DefaultConfig()
	cfg.UI.ArtFile = "skin:mine"
	t.Cleanup(utils.SetConfig(cfg))
	if code := r.run("remove", "mine"); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(r.out.String(), "record will show") {
		t.Errorf("output %q", r.out.String())
	}
}

func TestSkinPrintsConfigWarningsAndFailsOnBadConfig(t *testing.T) {
	r := newSkinRig(t)
	run := func(env skinEnv, args ...string) int {
		r.out.Reset()
		r.errw.Reset()
		env.in, env.out, env.err, env.isTerminal, env.cwd = strings.NewReader(""), &r.out, &r.errw, func() bool { return false }, r.cwd
		return skinRun(env, args)
	}
	if code := run(skinEnv{warnings: []string{"skins.dir \"x\" is not an absolute path\x1b[2J"}}, "list"); code != 0 {
		t.Fatalf("a warning is not fatal: %d", code)
	}
	if got := r.errw.String(); !strings.Contains(got, "skins.dir") || strings.Contains(got, "\x1b") {
		t.Fatalf("stderr = %q", got)
	}
	if code := run(skinEnv{loadErr: errors.New("failed to parse config: bad")}, "list"); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if got := r.errw.String(); !strings.Contains(got, "failed to parse config") || r.out.Len() != 0 {
		t.Fatalf("stderr %q stdout %q", got, r.out.String())
	}
}

func TestDevNullIsNoTerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	if stdinIsTerminal() {
		t.Error("/dev/null counts as a terminal")
	}
}
