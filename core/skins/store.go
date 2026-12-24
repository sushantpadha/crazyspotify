package skins

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

//go:embed builtin/*.yml
var builtinFS embed.FS

// builtinOrder is the order of the built-in skins in the menu and in list.
var builtinOrder = []string{"default", "grassland", "pastel", "phosphor"}

var builtins = sync.OnceValue(func() map[string]Skin {
	out := map[string]Skin{}
	for _, name := range builtinOrder {
		data, err := builtinFS.ReadFile("builtin/" + name + ".yml")
		if err == nil {
			var l Look
			var skipped []string
			if l, skipped, err = Parse(data); err == nil && len(skipped) > 0 {
				err = fmt.Errorf("skipped %v", skipped)
			}
			out[name] = Skin{Name: name, Builtin: true, Look: l}
		}
		if err != nil {
			panic("skins: built-in " + name + ": " + err.Error()) // a test keeps this from shipping
		}
	}
	return out
})

// Builtins lists the built-in skin names in menu order.
func Builtins() []string { return slices.Clone(builtinOrder) }

// Info is a row of List.
type Info struct {
	Name    string
	Builtin bool
	Linked  bool   // the file is a symlink, or so is its art file
	Err     string // why the file can't be used; "" when fine
}

// Dir is the skins directory, which may not exist yet.
func Dir() string { return utils.SkinsDir() }

func path(name string) string { return filepath.Join(Dir(), name+".yml") }

// List gives the built-in skins, then the user's by name. A broken file is
// listed with its error and hides no other.
func List() []Info {
	out := make([]Info, 0, len(builtinOrder))
	for _, n := range builtinOrder {
		out = append(out, Info{Name: n, Builtin: true})
	}
	entries, _ := os.ReadDir(Dir())
	var own []Info
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".yml")
		if !ok || !nameRe.MatchString(name) || builtins()[name].Builtin || name == "your-look" {
			continue
		}
		info := Info{Name: name}
		if s, err := Load(name); err != nil {
			info.Err = err.Error()
			info.Linked = isLink(path(name))
		} else {
			info.Linked = s.Linked
		}
		own = append(own, info)
	}
	sort.Slice(own, func(i, j int) bool { return own[i].Name < own[j].Name })
	return append(out, own...)
}

func isLink(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// Exists reports whether name is a built-in skin or a file in the skins
// directory, even a broken one.
func Exists(name string) bool {
	name, err := NormalizeName(name)
	if err != nil {
		return false
	}
	if _, ok := builtins()[name]; ok {
		return true
	}
	_, err = os.Lstat(path(name))
	return err == nil
}

// Load reads a built-in skin, or the file of that name, following symlinks.
func Load(name string) (Skin, error) {
	name, err := NormalizeName(name)
	if err != nil {
		return Skin{}, err
	}
	if s, ok := builtins()[name]; ok {
		return s, nil
	}
	p := path(name)
	l, skipped, err := parseFile(p)
	if err != nil {
		return Skin{}, cleanErr{fmt.Errorf("skin %s: %w", name, err)}
	}
	s := Skin{Name: name, Linked: isLink(p), Skipped: skipped, Look: l}
	if f := s.fileArt(); f != "" && isLink(filepath.Join(Dir(), f)) {
		s.Linked = true
	}
	return s, nil
}

// parseHook is called on each real parse, for tests.
var parseHook func()

// cached is a parsed skin file with the stat it was read under.
type cached struct {
	fi      os.FileInfo
	look    Look
	skipped []string
}

var (
	cacheMu sync.Mutex
	cache   = map[string]cached{}
)

// parseFile reads and parses the skin file at p, following links. The result
// is kept by path and reused while the file's mtime, size and identity (inode)
// stay the same, so stepping does not decode every packed image again.
func parseFile(p string) (Look, []string, error) {
	fi, statErr := os.Stat(p)
	if statErr == nil {
		cacheMu.Lock()
		c, ok := cache[p]
		cacheMu.Unlock()
		if ok && c.fi.ModTime().Equal(fi.ModTime()) && c.fi.Size() == fi.Size() && os.SameFile(c.fi, fi) {
			return copyLook(c.look), slices.Clone(c.skipped), nil
		}
	}
	data, err := art.ReadRegular(p, MaxBytes)
	if err != nil {
		return Look{}, nil, err
	}
	if parseHook != nil {
		parseHook()
	}
	l, skipped, err := Parse(data)
	if err != nil {
		return Look{}, nil, err
	}
	if statErr == nil {
		cacheMu.Lock()
		cache[p] = cached{fi: fi, look: copyLook(l), skipped: slices.Clone(skipped)}
		cacheMu.Unlock()
	}
	return l, skipped, nil
}

// copyLook copies the maps, so a caller can't change a cached look.
func copyLook(l Look) Look {
	l.ThemeColors = cloneMap(l.ThemeColors)
	return l
}

// cleanErr shows its error without control characters and still unwraps.
type cleanErr struct{ error }

func (e cleanErr) Error() string { return textutil.StripControl(e.error.Error()) }
func (e cleanErr) Unwrap() error { return e.error }

// fileArt is the art file the skin names in the skins directory, or "".
func (l Look) fileArt() string {
	if l.Art != nil || l.ArtFile == nil || isBuiltinArt(*l.ArtFile) {
		return ""
	}
	return *l.ArtFile
}

// Save writes l as <name>.yml, atomically. A symlink at that name is replaced
// and its target left alone. With the art cassette, own art is packed in.
func Save(name string, l Look) error {
	name, err := NormalizeName(name)
	if err != nil {
		return err
	}
	if _, ok := builtins()[name]; ok {
		return fmt.Errorf("%s is a built-in skin", name)
	}
	if l, err = packArt(l); err != nil {
		return err
	}
	data, err := Encode(l)
	if err != nil {
		return err
	}
	return writeFile(path(name), data)
}

func writeFile(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".skin-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p) // replaces a symlink, not its target
}

// Remove deletes a skin file. For a symlink only the link goes.
func Remove(name string) error {
	name, err := NormalizeName(name)
	if err != nil {
		return err
	}
	if _, ok := builtins()[name]; ok {
		return fmt.Errorf("%s is a built-in skin", name)
	}
	if err := os.Remove(path(name)); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no skin named %s", name)
	} else if err != nil {
		return err
	}
	return nil
}

// Import checks the file at src and saves a clean copy as name. An art file
// name is dropped, since the file did not come along. skipped names what was
// left out.
func Import(src, name string) (skipped []string, err error) {
	data, err := art.ReadRegular(src, MaxBytes)
	if err != nil {
		return nil, err
	}
	l, skipped, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if f := l.fileArt(); f != "" {
		skipped = append(skipped, fmt.Sprintf("ui.art_file %s: the file did not come along", f))
		l.ArtFile = nil
	}
	return skipped, Save(name, l)
}

// Export is the file to hand to someone else. Linked art is packed as it is
// now; linked reports that links were used, which break on another computer.
// It fails if the art can't be read.
func Export(name string) (data []byte, linked bool, err error) {
	s, err := Load(name)
	if err != nil {
		return nil, false, err
	}
	linked = s.Linked
	if f := s.fileArt(); f != "" {
		a, err := readArt(filepath.Join(Dir(), f))
		if err != nil {
			return nil, linked, fmt.Errorf("ui.art_file %s: %w", f, err)
		}
		s.Art, s.ArtFile = a, nil
	}
	data, err = Encode(s.Look)
	return data, linked, err
}

// readArt reads an art file from disk, checks it and packs it.
func readArt(p string) (*Art, error) {
	p, err := art.ExpandHome(p)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(p))
	limit, ok := art.Limit(ext)
	if !ok {
		return nil, errors.New("the file must be .png, .jpg, .txt or .ans")
	}
	body, err := art.ReadRegular(p, limit)
	if err != nil {
		return nil, err
	}
	if _, err := art.Decode(ext, body); err != nil {
		return nil, err
	}
	return &Art{Type: strings.Replace(ext[1:], "jpeg", "jpg", 1), Data: body}, nil
}

// packArt packs the art the look names, which comes from config.yml. With
// the art cassette, own art (a path, read as the app reads it, or a skin:
// reference) is packed, and art that can't be read is an error. With another
// cassette only a skin: reference is kept, packed, and dropped silently when
// unreadable: a plain path names a picture the user can't see, and must not
// be shared unknowingly.
func packArt(l Look) (Look, error) {
	if l.Art != nil || l.ArtFile == nil || isBuiltinArt(*l.ArtFile) {
		return l, nil
	}
	v := *l.ArtFile
	l.ArtFile = nil
	isArt := l.Cassette != nil && *l.Cassette == utils.CassetteArt
	ref, isRef := strings.CutPrefix(v, refPrefix)
	if !isArt && !isRef {
		return l, nil
	}
	var a *Art
	var err error
	if isRef {
		a, err = skinArt(ref)
	} else {
		a, err = readArt(v)
	}
	switch {
	case err == nil:
		l.Art = a
	case isArt:
		return l, fmt.Errorf("ui.art_file %s: %w", v, err)
	}
	return l, nil
}

const refPrefix = "skin:"

// skinArt is the packed art of a skin, or the bytes of the linked file.
func skinArt(name string) (*Art, error) {
	s, err := Load(name)
	if err != nil {
		return nil, err
	}
	if s.Art != nil {
		return s.Art, nil
	}
	if f := s.fileArt(); f != "" {
		return readArt(filepath.Join(Dir(), f))
	}
	return nil, fmt.Errorf("skin %s has no own art", s.Name)
}

// ResolveArt is the art for a `ui.art_file: skin:<name>` value.
func ResolveArt(value string) (art.File, error) {
	name, ok := strings.CutPrefix(value, refPrefix)
	if !ok {
		return art.File{}, fmt.Errorf("%q is not a skin: reference", value)
	}
	a, err := skinArt(name)
	if err != nil {
		return art.File{}, err
	}
	return art.Decode("."+a.Type, a.Data)
}
