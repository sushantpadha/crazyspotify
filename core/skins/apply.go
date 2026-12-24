package skins

import (
	"errors"
	"maps"
	"reflect"
	"sort"
	"strings"

	"github.com/sushantpadha/crazyspotify/core/settings"
	"github.com/sushantpadha/crazyspotify/core/state"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const stateName = "skins.json"

func init() { settings.BeforeReset(keepBeforeReset) }

// saved is skins.json. V versions this data inside the state envelope.
type saved struct {
	V       int    `json:"v"`
	Applied string `json:"applied,omitempty"` // "" is default
	OnYours bool   `json:"on_yours,omitempty"`
	Yours   *Look  `json:"yours,omitempty"`
	// Snap is the full look right after a skin was applied or adopted;
	// "changed" means the look now differs from it.
	Snap *Look `json:"snap,omitempty"`
	// Colors is the theme.colors a skin wrote, as against hand-written ones.
	// YoursColors is the same record, kept with your look.
	Colors      map[string]string `json:"colors,omitempty"`
	YoursColors map[string]string `json:"yours_colors,omitempty"`
}

func loadState() saved {
	s, _ := state.Load[saved](stateName)
	return s
}

func saveState(s saved) error {
	s.V = 1
	return state.Save(stateName, s)
}

// Status is what the menu's Skin row shows.
type Status struct {
	Name    string // the applied skin; "" when Yours
	Changed bool   // a setting differs from the skin's keys
	Yours   bool   // the look no skin set
}

// Label is the row text: name, `name (changed)` or `your look`.
func (s Status) Label() string {
	switch {
	case s.Yours:
		return YourLook
	case s.Changed:
		return s.Name + " (changed)"
	}
	return s.Name
}

// Current compares the full look in the config with the snapshot taken when
// the applied skin was applied or adopted, so keys the skin leaves out count.
// A skin whose file is gone, or no skin and a look that is not the default,
// is `your look`.
func Current() Status {
	st := loadState()
	if !st.OnYours && st.Applied != "" {
		if s, err := Load(st.Applied); err == nil {
			return Status{Name: s.Name, Changed: st.Snap == nil || !sameLook(*st.Snap, FromConfig(utils.GetConfig()))}
		}
		return Status{Yours: true}
	}
	if sameLook(FromConfig(utils.DefaultConfig()), FromConfig(utils.GetConfig())) {
		return Status{Name: "default"}
	}
	return Status{Yours: true}
}

func sameLook(a, b Look) bool { return reflect.DeepEqual(a, b) }

// target is the config view of l: the values to write, with an empty map or
// "" for a key to clear. full makes every absent key clear, to restore a look
// exactly. Art is applied as `skin:<name>`.
func target(l Look, name string, full bool) Look {
	t := l
	t.Art = nil
	if len(l.ThemeColors) == 0 && (full || l.ThemeName != nil) {
		t.ThemeColors = map[string]string{} // a theme without colours clears the old ones
	}
	switch {
	case l.Art != nil:
		t.ArtFile = ptr(refPrefix + name)
	case l.ArtFile != nil && !full && !isBuiltinArt(*l.ArtFile):
		t.ArtFile = ptr(refPrefix + name)
	case l.ArtFile == nil && (full || l.Cassette != nil):
		t.ArtFile = ptr("") // a cassette without art clears the old art; the art style shows covers
	}
	return t
}

// write puts t in the in-memory config, then in config.yml in one atomic
// edit. The memory change stands when the write fails.
func write(t Look) error {
	cfg := utils.GetConfig()
	if t.ThemeName != nil {
		cfg.Theme.Name = *t.ThemeName
	}
	if t.ThemeColors != nil {
		cfg.Theme.Colors = cloneMap(t.ThemeColors)
	}
	if t.Cassette != nil {
		cfg.UI.Cassette = *t.Cassette
	}
	if t.ArtFile != nil {
		cfg.UI.ArtFile = *t.ArtFile
	}
	if t.VizEnabled != nil {
		cfg.Visualizer.Enabled = *t.VizEnabled
	}
	if t.VizColor != nil {
		cfg.Visualizer.Color = *t.VizColor
	}
	if t.LyricsLayout != nil {
		cfg.Lyrics.Layout = *t.LyricsLayout
	}
	if t.LyricsMaxLines != nil {
		cfg.Lyrics.MaxLines = *t.LyricsMaxLines
	}
	utils.SetConfig(cfg)
	return settings.EditConfig(func(e settings.Editor) {
		if t.ThemeName != nil {
			e.Set("theme.name", *t.ThemeName)
		}
		if t.ThemeColors != nil {
			e.Remove("theme.colors")
			keys := make([]string, 0, len(t.ThemeColors))
			for k := range t.ThemeColors {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				e.Set("theme.colors."+k, t.ThemeColors[k])
			}
		}
		if t.Cassette != nil {
			e.Set("ui.cassette", *t.Cassette)
		}
		if t.ArtFile != nil {
			if *t.ArtFile == "" {
				e.Remove("ui.art_file")
			} else {
				e.Set("ui.art_file", *t.ArtFile)
			}
		}
		if t.VizEnabled != nil {
			e.Set("visualizer.enabled", *t.VizEnabled)
		}
		if t.VizColor != nil {
			e.Set("visualizer.color", *t.VizColor)
		}
		if t.LyricsLayout != nil {
			e.Set("lyrics.layout", *t.LyricsLayout)
		}
		if t.LyricsMaxLines != nil {
			e.Set("lyrics.max_lines", *t.LyricsMaxLines)
		}
	})
}

// unheldArt reports a hand-written ui.art_file path that no skin holds (Save
// packs it for the art cassette only) and that your look does not have either.
func unheldArt(st *saved) bool {
	v := utils.GetConfig().UI.ArtFile
	if v == "" || isBuiltinArt(v) || strings.HasPrefix(v, refPrefix) {
		return false
	}
	return st.Yours == nil || st.Yours.ArtFile == nil || *st.Yours.ArtFile != v
}

// leave stores the current look as your look when it is not a clean saved
// skin, or has art no skin holds, with the record of the colours a skin wrote.
func leave(st *saved) {
	if cur := Current(); cur.Yours || cur.Changed || unheldArt(st) {
		l := FromConfig(utils.GetConfig())
		st.Yours, st.YoursColors = &l, cloneMap(st.Colors)
	}
}

// snapshot makes the look now the clean state of the applied skin.
func snapshot(st *saved) {
	l := FromConfig(utils.GetConfig())
	st.Snap = &l
}

// Apply writes the skin's keys to config.yml in one atomic edit and to the
// running config. Keys the skin leaves out keep their value, except the
// exceptions in the spec. skipped is what the loader left out of the file.
func Apply(name string) (skipped []string, err error) {
	s, err := Load(name)
	if err != nil {
		return nil, err
	}
	st := loadState()
	leave(&st)
	t := target(s.Look, s.Name, false)
	werr := write(t)
	switch {
	case t.ThemeColors != nil:
		st.Colors = cloneMap(t.ThemeColors) // nil when the skin cleared them
	}
	st.Applied, st.OnYours = s.Name, false
	snapshot(&st)
	return s.Skipped, errors.Join(werr, saveState(st))
}

// ApplyYours brings your look back exactly, clearing the keys it did not have.
func ApplyYours() error {
	st := loadState()
	leave(&st)
	if st.Yours == nil {
		return errors.New("there is no look of yours to restore")
	}
	werr := write(target(*st.Yours, "", true))
	st.OnYours, st.Snap, st.Colors = true, nil, cloneMap(st.YoursColors)
	return errors.Join(werr, saveState(st))
}

// Adopt makes name the applied skin, after Save as skin saved the current
// look as it. It writes nothing but `ui.art_file: skin:<name>` when the saved
// skin has packed art: the look is already what the skin holds, and colours
// the user wrote stay theirs.
func Adopt(name string) error {
	s, err := Load(name)
	if err != nil {
		return err
	}
	var werr error
	if s.Art != nil {
		werr = write(Look{ArtFile: ptr(refPrefix + s.Name)})
	}
	st := loadState()
	st.Applied, st.OnYours = s.Name, false
	snapshot(&st)
	return errors.Join(werr, saveState(st))
}

// Step applies the skin dir (+1 or -1) away from the current one: the built-in
// skins, the user's by name, then your look when there is one. It wraps.
func Step(dir int) (skipped []string, err error) {
	var names []string
	for _, i := range List() {
		if i.Err == "" {
			names = append(names, i.Name)
		}
	}
	cur, st := Current(), loadState()
	if st.Yours != nil || cur.Yours || cur.Changed { // leaving a changed look stores it
		names = append(names, YourLook)
	}
	at := -1
	if cur.Yours {
		at = len(names) - 1
	} else {
		for i, n := range names {
			if n == cur.Name {
				at = i
			}
		}
	}
	next := names[((at+dir)%len(names)+len(names))%len(names)]
	if next == YourLook {
		return nil, ApplyYours()
	}
	return Apply(next)
}

// ColorsFromSkin reports whether theme.colors is what a skin wrote, by the
// record in the state, not by the skin's file. The Theme row drops these.
func ColorsFromSkin() bool {
	rec := loadState().Colors
	return len(rec) > 0 && maps.Equal(rec, utils.GetConfig().Theme.Colors)
}

// DropSkinColors clears theme.colors when they came from the applied skin.
func DropSkinColors() (dropped bool, err error) {
	if !ColorsFromSkin() {
		return false, nil
	}
	st := loadState()
	st.Colors = nil
	return true, errors.Join(write(Look{ThemeColors: map[string]string{}}), saveState(st))
}

// keepBeforeReset runs before settings.ResetAll: an unsaved look stays as
// your look, and the defaults it restores are the default skin. A clean skin
// or the default is not stored, so a second reset keeps the first.
func keepBeforeReset() {
	st := loadState()
	leave(&st)
	st.Applied, st.OnYours, st.Snap, st.Colors = "", false, nil, nil
	_ = saveState(st)
}
