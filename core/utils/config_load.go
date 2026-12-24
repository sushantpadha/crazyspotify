package utils

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// configField binds a dotted config key to a coercion into AppConfig. envAlways
// keys read an environment override even when config.yml omits them; the rest
// only do when the file sets them (daemon.cmd has no default).
type configField struct {
	key       string
	set       func(raw any) error
	envAlways bool
}

func strField(key string, dst *string) configField {
	return configField{key, func(raw any) error { *dst = toString(raw); return nil }, true}
}

func intField(key string, dst *int) configField {
	return configField{key, func(raw any) error {
		n, err := toInt(raw)
		if err == nil {
			*dst = n
		}
		return err
	}, true}
}

func boolField(key string, dst *bool) configField {
	return configField{key, func(raw any) error {
		b, err := toBool(raw)
		if err == nil {
			*dst = b
		}
		return err
	}, true}
}

func wordsField(key string, dst *[]string, envAlways bool) configField {
	return configField{key, func(raw any) error {
		v, err := toStrings(raw)
		if err == nil {
			*dst = v
		}
		return err
	}, envAlways}
}

func intsField(key string, dst *[]int) configField {
	return configField{key, func(raw any) error {
		v, err := toInts(raw)
		if err == nil {
			*dst = v
		}
		return err
	}, true}
}

func configFields(c *AppConfig) []configField {
	ts := &c.Auth.TokenStore
	ls := &c.Librespot
	return []configField{
		strField("log_level", &c.LogLevel),
		strField("auth.client_id", &c.Auth.ClientID),
		strField("auth.host", &c.Auth.Host),
		intField("auth.port", &c.Auth.Port),
		strField("auth.redirect-endpoint", &c.Auth.RedirectEndpoint),
		intField("auth.timeout", &c.Auth.Timeout),
		strField("auth.keyring.service", &c.Auth.Keyring.Service),
		strField("auth.keyring.key", &c.Auth.Keyring.Key),
		strField("auth.token-store.backend", &ts.Backend),
		strField("auth.token-store.key", &ts.Key),
		strField("auth.token-store.file.path", &ts.File.Path),
		wordsField("auth.token-store.command.get", &ts.Command.Get, true),
		wordsField("auth.token-store.command.set", &ts.Command.Set, true),
		intsField("auth.token-store.command.not-found-exit-codes", &ts.Command.NotFoundExitCodes),
		intField("auth.token-store.command.timeout", &ts.Command.Timeout),
		strField("librespot.host", &ls.Host),
		intField("librespot.port", &ls.Port),
		intField("librespot.timeout", &ls.Timeout),
		intField("librespot.retry-delay", &ls.RetryDelay),
		intField("librespot.max-retries", &ls.MaxRetries),
		intField("librespot.seek-step-ms", &ls.SeekStepMs),
		intField("librespot.volume-step", &ls.VolumeStep),
		wordsField("librespot.daemon.cmd", &ls.Daemon.Cmd, false),
		strField("librespot.daemon.log_level", &ls.Daemon.LogLevel),
		boolField("librespot.daemon.zeroconf_enabled", &ls.Daemon.ZeroconfEnabled),
		strField("librespot.daemon.audio_backend", &ls.Daemon.AudioBackend),
		boolField("history.enabled", &c.History.Enabled),
		intField("history.max_entries", &c.History.MaxEntries),
		boolField("session.resume", &c.Session.Resume),
		boolField("visualizer.enabled", &c.Visualizer.Enabled),
		intField("visualizer.fps", &c.Visualizer.FPS),
		strField("visualizer.color", &c.Visualizer.Color),
		boolField("cache.enabled", &c.Cache.Enabled),
		strField("cache.ttl", &c.Cache.TTL),
		boolField("lyrics.enabled", &c.Lyrics.Enabled),
		strField("lyrics.provider", &c.Lyrics.Provider),
		strField("lyrics.layout", &c.Lyrics.Layout),
		intField("lyrics.max_lines", &c.Lyrics.MaxLines),
		wordsField("hooks.on_track_change", &c.Hooks.OnTrackChange, true),
		strField("theme.name", &c.Theme.Name),
		strField("ui.cassette", &c.UI.Cassette),
		strField("ui.panel_width", &c.UI.PanelWidth),
		strField("ui.art_mode", &c.UI.ArtMode),
		strField("ui.art_file", &c.UI.ArtFile),
		strField("skins.dir", &c.Skins.Dir),
	}
}

// readConfigFile parses config.yml into flat lower-case dotted keys, as viper
// did. Maps are flattened; lists and scalars are leaves. A missing or empty
// file yields no keys.
func readConfigFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	var root any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	flat := map[string]any{}
	flatten("", root, flat)
	return flat, nil
}

func flatten(prefix string, v any, out map[string]any) {
	var m map[string]any
	switch t := v.(type) {
	case map[string]any:
		m = t
	case map[any]any:
		m = make(map[string]any, len(t))
		for k, val := range t {
			m[fmt.Sprint(k)] = val
		}
	default:
		if prefix != "" {
			out[prefix] = v
		}
		return
	}
	if prefix != "" && len(m) == 0 {
		return
	}
	for k, val := range m {
		key := strings.ToLower(k)
		if prefix != "" {
			key = prefix + "." + key
		}
		flatten(key, val, out)
	}
}

// envName maps a dotted key to its environment variable: upper-case, with `.`
// and `-` as `_`, no prefix.
func envName(key string) string {
	return strings.ToUpper(strings.NewReplacer(".", "_", "-", "_").Replace(key))
}

// applyConfig overlays file values, then environment overrides, on cfg. Empty
// environment values are ignored.
func applyConfig(cfg *AppConfig, file map[string]any) error {
	for _, f := range configFields(cfg) {
		raw, inFile := file[f.key]
		if inFile && raw != nil {
			if err := f.set(raw); err != nil {
				return fmt.Errorf("%s: %w", f.key, err)
			}
		}
		if f.envAlways || inFile {
			if env := os.Getenv(envName(f.key)); env != "" {
				if err := f.set(env); err != nil {
					return fmt.Errorf("%s: %w", f.key, err)
				}
			}
		}
	}
	// theme.colors has no scalar key: it is a free-form map from the file.
	// A null value stays as "" so normalizeThemeConfig can warn about it
	// (an unquoted `#8ec07c` is a YAML comment).
	for key, raw := range file {
		name, ok := strings.CutPrefix(key, "theme.colors.")
		if !ok {
			continue
		}
		if cfg.Theme.Colors == nil {
			cfg.Theme.Colors = map[string]string{}
		}
		cfg.Theme.Colors[name] = toString(raw)
	}
	return nil
}

func toString(raw any) string {
	switch v := raw.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return "0"
	default:
		return fmt.Sprint(v)
	}
}

func toInt(raw any) (int, error) {
	switch v := raw.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case uint64:
		return int(v), nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("invalid integer %v", v)
		}
		return int(v), nil
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0, nil
		}
		n, err := strconv.ParseInt(s, 0, 0)
		if err != nil {
			return 0, fmt.Errorf("invalid integer %q", v)
		}
		return int(n), nil
	}
	return 0, fmt.Errorf("invalid integer %v", raw)
}

func toBool(raw any) (bool, error) {
	switch v := raw.(type) {
	case bool:
		return v, nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return false, nil
		}
		b, err := strconv.ParseBool(s)
		if err != nil {
			return false, fmt.Errorf("invalid boolean %q", v)
		}
		return b, nil
	}
	n, err := toInt(raw)
	if err != nil {
		return false, fmt.Errorf("invalid boolean %v", raw)
	}
	return n != 0, nil
}

// toStrings turns a YAML list into argv, and a scalar string into shell words.
func toStrings(raw any) ([]string, error) {
	switch v := raw.(type) {
	case string:
		return splitShellWords(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			out = append(out, toString(e))
		}
		return out, nil
	}
	return []string{toString(raw)}, nil
}

// toInts turns a YAML list into ints, and a string into comma-separated ints.
func toInts(raw any) ([]int, error) {
	switch v := raw.(type) {
	case string:
		parts := strings.Split(v, ",")
		out := make([]int, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid integer %q", part)
			}
			out = append(out, n)
		}
		return out, nil
	case []any:
		out := make([]int, 0, len(v))
		for _, e := range v {
			n, err := toInt(e)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, nil
	}
	n, err := toInt(raw)
	if err != nil {
		return nil, err
	}
	return []int{n}, nil
}
