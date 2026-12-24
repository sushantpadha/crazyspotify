package skins

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"go.yaml.in/yaml/v3"
)

var errNoVersion = errors.New("not a skin file: it has no `skin: 1` line")

var artTypes = []string{"png", "jpg", "txt", "ans"}

type parser struct {
	l       Look
	skipped []string
}

func (p *parser) skip(format string, a ...any) {
	p.skipped = append(p.skipped, textutil.StripControl(fmt.Sprintf(format, a...)))
}

// Parse reads a skin file. Only known keys with valid values are taken; the
// rest is named in skipped. A missing, non-integer or newer `skin:` version,
// or a file that is not a YAML map, is an error. Skipped items and errors
// carry no control characters. It never panics on hostile input.
func Parse(data []byte) (l Look, skipped []string, err error) {
	defer func() {
		if err != nil {
			err = errors.New(textutil.StripControl(err.Error()))
		}
	}()
	defer func() {
		if r := recover(); r != nil {
			l, skipped, err = Look{}, nil, fmt.Errorf("not a skin file: %v", r)
		}
	}()
	if len(data) > MaxBytes {
		return Look{}, nil, fmt.Errorf("larger than %d bytes", MaxBytes)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Look{}, nil, fmt.Errorf("not valid YAML: %w", err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return Look{}, nil, errNoVersion
	}
	root := doc.Content[0]
	if hasAlias(root) {
		return Look{}, nil, errors.New("anchors and aliases are not allowed")
	}
	if root.Kind != yaml.MappingNode {
		return Look{}, nil, errors.New("not a YAML map")
	}
	p := &parser{}
	var verErr error
	seen := false
	p.section("", root, map[string]func(*yaml.Node){
		"skin": func(n *yaml.Node) {
			var v int
			seen = true
			if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!int" || n.Decode(&v) != nil || v < 1 {
				verErr = errors.New("not a skin file: `skin:` must be a whole number, the format version")
			} else if v > Version {
				verErr = fmt.Errorf("format version %d is newer than this build reads (%d)", v, Version)
			}
		},
		"theme": func(n *yaml.Node) {
			p.section("theme", n, map[string]func(*yaml.Node){
				"name":   func(n *yaml.Node) { p.themeName(n) },
				"colors": func(n *yaml.Node) { p.colors(n) },
			})
		},
		"ui": func(n *yaml.Node) {
			p.section("ui", n, map[string]func(*yaml.Node){
				"cassette": func(n *yaml.Node) { p.l.Cassette = p.oneOf("ui.cassette", n, utils.CassetteStyles) },
				"art_file": func(n *yaml.Node) { p.artFile(n) },
			})
		},
		"art": func(n *yaml.Node) { p.art(n) },
		"visualizer": func(n *yaml.Node) {
			p.section("visualizer", n, map[string]func(*yaml.Node){
				"enabled": func(n *yaml.Node) {
					var b bool
					if n.ShortTag() == "!!bool" && n.Decode(&b) == nil {
						p.l.VizEnabled = &b
					} else {
						p.skip("visualizer.enabled: must be true or false")
					}
				},
				"color": func(n *yaml.Node) { p.l.VizColor = p.oneOf("visualizer.color", n, utils.VisualizerColors) },
			})
		},
		"lyrics": func(n *yaml.Node) {
			p.section("lyrics", n, map[string]func(*yaml.Node){
				"layout": func(n *yaml.Node) { p.l.LyricsLayout = p.oneOf("lyrics.layout", n, utils.LyricsLayouts) },
				"max_lines": func(n *yaml.Node) {
					var v int
					if n.ShortTag() == "!!int" && n.Decode(&v) == nil && v >= 0 && v <= utils.MaxLyricsLines {
						p.l.LyricsMaxLines = &v
					} else {
						p.skip("lyrics.max_lines: must be a number from 0 to %d", utils.MaxLyricsLines)
					}
				},
			})
		},
	})
	if !seen {
		return Look{}, nil, errNoVersion
	}
	if verErr != nil {
		return Look{}, nil, verErr
	}
	return p.l, p.skipped, nil
}

func hasAlias(n *yaml.Node) bool {
	if n.Kind == yaml.AliasNode || n.Anchor != "" {
		return true
	}
	return slices.ContainsFunc(n.Content, hasAlias)
}

// section calls the handler of each known key of the map n; any other key is skipped.
func (p *parser) section(path string, n *yaml.Node, keys map[string]func(*yaml.Node)) {
	if n.Kind != yaml.MappingNode {
		p.skip("%s: must be a map", path)
		return
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		name := k.Value
		if path != "" {
			name = path + "." + k.Value
		}
		if h, ok := keys[k.Value]; ok && k.Kind == yaml.ScalarNode {
			h(v)
		} else {
			p.skip("unknown key `%s`", name)
		}
	}
}

func text(n *yaml.Node) (string, bool) {
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!str" {
		return "", false
	}
	return strings.TrimSpace(n.Value), true
}

// oneOf takes a lower-cased value from known.
func (p *parser) oneOf(key string, n *yaml.Node, known []string) *string {
	v, ok := text(n)
	v = strings.ToLower(v)
	if !ok || !slices.Contains(known, v) {
		p.skip("%s: must be one of %s", key, strings.Join(known, ", "))
		return nil
	}
	return &v
}

func (p *parser) themeName(n *yaml.Node) {
	p.l.ThemeName = p.oneOf("theme.name", n, utils.ThemeNames())
}

func (p *parser) colors(n *yaml.Node) {
	if n.Kind != yaml.MappingNode {
		p.skip("theme.colors: must be a map")
		return
	}
	colors := map[string]string{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := strings.ToLower(n.Content[i].Value)
		v, ok := text(n.Content[i+1])
		switch {
		case !slices.Contains(utils.ThemeColorKeys, key):
			p.skip("unknown key `theme.colors.%s`", n.Content[i].Value)
		case !ok || !utils.IsHexColor(v):
			p.skip("theme.colors.%s: want a quoted \"#rrggbb\"", key)
		default:
			colors[key] = strings.ToLower(v)
		}
	}
	if len(colors) > 0 {
		p.l.ThemeColors = colors
	}
}

// artFile takes a built-in piece or a bare file name in the skins directory.
func (p *parser) artFile(n *yaml.Node) {
	v, ok := text(n)
	switch {
	case ok && isBuiltinArt(v):
		v = strings.ToLower(v)
	case ok && bareArtName(v):
	default:
		p.skip("ui.art_file: must be a built-in piece (%s) or a file name in the skins directory, with no path", strings.Join(BuiltinArt, ", "))
		return
	}
	p.l.ArtFile = &v
}

// bareArtName allows a plain file name with an art extension: no path, no
// `..`, no hidden file.
func bareArtName(v string) bool {
	if len(v) > 100 || v == "" || v[0] == '.' || strings.Contains(v, "..") {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	dot := strings.LastIndex(v, ".")
	if dot < 0 {
		return false
	}
	_, ok := art.Limit(strings.ToLower(v[dot:]))
	return ok
}

func (p *parser) art(n *yaml.Node) {
	var typ, data string
	p.section("art", n, map[string]func(*yaml.Node){
		"type": func(n *yaml.Node) { typ, _ = text(n) },
		"data": func(n *yaml.Node) {
			if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" {
				data = n.Value
			}
		},
	})
	if n.Kind != yaml.MappingNode {
		return
	}
	a, err := newArt(strings.ToLower(typ), data)
	if err != nil {
		p.skip("art: %v", err)
		return
	}
	p.l.Art = a
}

// newArt decodes base64 data and checks it with the limits of core/art.
func newArt(typ, data string) (*Art, error) {
	if !slices.Contains(artTypes, typ) {
		return nil, errors.New("type must be png, jpg, txt or ans")
	}
	data = strings.Join(strings.Fields(data), "")
	body, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(body) == 0 {
		return nil, errors.New("data is not base64")
	}
	if _, err := art.Decode("."+typ, body); err != nil {
		return nil, err
	}
	return &Art{Type: typ, Data: body}, nil
}

// fileForm is the on-disk shape; empty sections are left out.
type fileForm struct {
	Skin       int         `yaml:"skin"`
	Theme      *themeForm  `yaml:"theme,omitempty"`
	UI         *uiForm     `yaml:"ui,omitempty"`
	Art        *artForm    `yaml:"art,omitempty"`
	Visualizer *vizForm    `yaml:"visualizer,omitempty"`
	Lyrics     *lyricsForm `yaml:"lyrics,omitempty"`
}

type themeForm struct {
	Name   *string           `yaml:"name,omitempty"`
	Colors map[string]string `yaml:"colors,omitempty"`
}

type uiForm struct {
	Cassette *string `yaml:"cassette,omitempty"`
	ArtFile  *string `yaml:"art_file,omitempty"`
}

type artForm struct {
	Type string `yaml:"type"`
	Data string `yaml:"data"`
}

type vizForm struct {
	Enabled *bool   `yaml:"enabled,omitempty"`
	Color   *string `yaml:"color,omitempty"`
}

type lyricsForm struct {
	Layout   *string `yaml:"layout,omitempty"`
	MaxLines *int    `yaml:"max_lines,omitempty"`
}

// Encode writes l as a skin file: a clean copy with only the known keys.
func Encode(l Look) ([]byte, error) {
	f := fileForm{Skin: Version}
	if l.ThemeName != nil || len(l.ThemeColors) > 0 {
		f.Theme = &themeForm{l.ThemeName, l.ThemeColors}
	}
	if l.Cassette != nil || l.ArtFile != nil {
		f.UI = &uiForm{l.Cassette, l.ArtFile}
	}
	if l.Art != nil {
		f.Art = &artForm{l.Art.Type, base64.StdEncoding.EncodeToString(l.Art.Data)}
	}
	if l.VizEnabled != nil || l.VizColor != nil {
		f.Visualizer = &vizForm{l.VizEnabled, l.VizColor}
	}
	if l.LyricsLayout != nil || l.LyricsMaxLines != nil {
		f.Lyrics = &lyricsForm{l.LyricsLayout, l.LyricsMaxLines}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > MaxBytes {
		return nil, fmt.Errorf("the skin is larger than %d bytes", MaxBytes)
	}
	return buf.Bytes(), nil
}
