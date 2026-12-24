package skins

import (
	"errors"
	"maps"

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

// Current compares the config with the applied skin, on the keys the skin
// sets, after the exceptions.
func Current() Status {
	st := loadState()
	if !st.OnYours && st.Applied != "" {
		if s, err := Load(st.Applied); err == nil {
			return Status{Name: s.Name, Changed: !matches(target(s.Look, s.Name, false))}
		}
	}
	if d := builtins()["default"]; matches(target(d.Look, d.Name, false)) {
		return Status{Name: d.Name}
	}
	return Status{Yours: true}
}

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
	case l.ArtFile == nil && (full || (l.Cassette != nil && *l.Cassette == utils.CassetteArt)):
		t.ArtFile = ptr("") // art cassette without art shows covers
	}
	return t
}

// matches reports whether every key t sets is what the config holds.
func matches(t Look) bool {
	c := utils.GetConfig()
	eq := func(want *string, have string) bool { return want == nil || *want == have }
	switch {
	case t.ThemeColors != nil && !maps.Equal(t.ThemeColors, orEmpty(c.Theme.Colors)):
		return false
	case !eq(t.ThemeName, c.Theme.Name), !eq(t.Cassette, c.UI.Cassette), !eq(t.ArtFile, c.UI.ArtFile),
		!eq(t.VizColor, c.Visualizer.Color), !eq(t.LyricsLayout, c.Lyrics.Layout):
		return false
	case t.VizEnabled != nil && *t.VizEnabled != c.Visualizer.Enabled:
		return false
	case t.LyricsMaxLines != nil && *t.LyricsMaxLines != c.Lyrics.MaxLines:
		return false
	}
	return true
}

func orEmpty(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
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
			for k, v := range t.ThemeColors {
				e.Set("theme.colors."+k, v)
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

// leave stores the current look as your look when it is not a clean saved skin.
func leave(st *saved) {
	if cur := Current(); cur.Yours || cur.Changed {
		l := FromConfig(utils.GetConfig())
		st.Yours = &l
	}
}

// Apply writes the skin's keys to config.yml in one atomic edit and to the
// running config. Keys the skin leaves out keep their value, except the two
// exceptions in the spec. skipped is what the loader left out of the file.
func Apply(name string) (skipped []string, err error) {
	s, err := Load(name)
	if err != nil {
		return nil, err
	}
	st := loadState()
	leave(&st)
	werr := write(target(s.Look, s.Name, false))
	st.Applied, st.OnYours = s.Name, false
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
	st.OnYours = true
	return errors.Join(werr, saveState(st))
}

// Adopt makes name the applied skin, after Save as skin saved the current
// look as it. Art the look pointed at by path becomes `skin:<name>`.
func Adopt(name string) error {
	s, err := Load(name)
	if err != nil {
		return err
	}
	werr := write(target(s.Look, s.Name, false))
	st := loadState()
	st.Applied, st.OnYours = s.Name, false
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

// ColorsFromSkin reports whether theme.colors is what the applied skin set,
// as against colours the user wrote. The Theme row drops these.
func ColorsFromSkin() bool {
	st := loadState()
	if st.OnYours || st.Applied == "" {
		return false
	}
	s, err := Load(st.Applied)
	c := utils.GetConfig().Theme.Colors
	return err == nil && len(s.ThemeColors) > 0 && maps.Equal(s.ThemeColors, c)
}

// DropSkinColors clears theme.colors when they came from the applied skin.
func DropSkinColors() (dropped bool, err error) {
	if !ColorsFromSkin() {
		return false, nil
	}
	return true, write(Look{ThemeColors: map[string]string{}})
}

// keepBeforeReset runs before settings.ResetAll: the old look stays as your
// look, and the defaults it restores are the default skin.
func keepBeforeReset() {
	st := loadState()
	l := FromConfig(utils.GetConfig())
	st.Yours, st.Applied, st.OnYours = &l, "", false
	_ = saveState(st)
}
