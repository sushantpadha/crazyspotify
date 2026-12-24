package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const SpotifyClientIDHelpURL = "https://github.com/sushantpadha/crazyspotify?tab=readme-ov-file#first-run"

const (
	appConfigFileName           = "config.yml"
	spotifyClientIDPlaceholder  = "your_spotify_app_client_id"
	defaultAppConfigFileContent = "auth:\n  client_id: your_spotify_app_client_id\n" +
		"history:\n  enabled: true\n  max_entries: 500\n" +
		"session:\n  resume: true\n" +
		"visualizer:\n  enabled: true\n  fps: 20\n" +
		"lyrics:\n  provider: lrclib\n" +
		"theme:\n  name: default\n"

	minVisualizerFPS = 1
	maxVisualizerFPS = 30
)

// Token store backends select where crazyspotify keeps the Spotify OAuth token.
const (
	TokenStoreBackendKeyring = "keyring"
	TokenStoreBackendFile    = "file"
	TokenStoreBackendCommand = "command"

	defaultTokenStoreCommandTimeout = 10
	defaultTokenKey                 = "token-v2"
)

var supportedTokenStoreBackends = []string{
	TokenStoreBackendKeyring,
	TokenStoreBackendFile,
	TokenStoreBackendCommand,
}

// SupportedTokenStoreBackends lists the accepted auth.token-store.backend
// values, in the order they are documented. The copy keeps callers from
// changing validation text.
func SupportedTokenStoreBackends() []string {
	return append([]string(nil), supportedTokenStoreBackends...)
}

// NormalizeTokenStoreBackend lowercases the configured backend and falls back
// to the system keyring when it is unset.
func NormalizeTokenStoreBackend(backend string) string {
	backend = strings.ToLower(strings.TrimSpace(backend))
	if backend == "" {
		return TokenStoreBackendKeyring
	}
	return backend
}

var (
	config        AppConfig
	configLoadErr error
)

func GetConfig() AppConfig {
	return config
}

// SetConfig makes GetConfig return cfg and returns a func restoring the
// previous config. It is a test seam: tests call t.Cleanup(SetConfig(cfg)).
// Not safe for concurrent use or parallel tests.
func SetConfig(cfg AppConfig) (restore func()) {
	prev := config
	config = cfg
	configGen.Add(1)
	return func() { config = prev; configGen.Add(1) }
}

// configGen counts SetConfig swaps so caches built from the config can tell
// when they are stale.
var configGen atomic.Uint64

// ConfigGeneration changes every time SetConfig swaps the config.
func ConfigGeneration() uint64 { return configGen.Load() }

func init() {
	if isolateForTests() {
		config = getDefaultAppConfig()
		return
	}
	config, configLoadErr = LoadConfig()
	if configLoadErr != nil {
		config = getDefaultAppConfig()
	}
}

type AppConfig struct {
	LogLevel string `mapstructure:"log_level"`
	Auth     struct {
		ClientID         string `mapstructure:"client_id"`
		Host             string `mapstructure:"host"`
		Port             int    `mapstructure:"port"`
		RedirectEndpoint string `mapstructure:"redirect-endpoint"`
		Timeout          int    `mapstructure:"timeout"`
		Keyring          struct {
			Service string `mapstructure:"service"`
			Key     string `mapstructure:"key"`
		} `mapstructure:"keyring"`
		TokenStore struct {
			Backend string `mapstructure:"backend"`
			Key     string `mapstructure:"key"`
			File    struct {
				Path string `mapstructure:"path"`
			} `mapstructure:"file"`
			Command struct {
				Get               []string `mapstructure:"get"`
				Set               []string `mapstructure:"set"`
				NotFoundExitCodes []int    `mapstructure:"not-found-exit-codes"`
				Timeout           int      `mapstructure:"timeout"`
			} `mapstructure:"command"`
		} `mapstructure:"token-store"`
	} `mapstructure:"auth"`
	Librespot struct {
		Host       string `mapstructure:"host"`
		Port       int    `mapstructure:"port"`
		Timeout    int    `mapstructure:"timeout"`
		RetryDelay int    `mapstructure:"retry-delay"`
		MaxRetries int    `mapstructure:"max-retries"`
		SeekStepMs int    `mapstructure:"seek-step-ms"`
		VolumeStep int    `mapstructure:"volume-step"`
		Daemon     struct {
			Cmd             []string `mapstructure:"cmd"`
			LogLevel        string   `mapstructure:"log_level"`
			ZeroconfEnabled bool     `mapstructure:"zeroconf_enabled"`
			// AudioBackend: "" (auto: pulseaudio if `pactl info` works, else alsa), "alsa" or "pulseaudio".
			AudioBackend string `mapstructure:"audio_backend"`
		} `mapstructure:"daemon"`
	} `mapstructure:"librespot"`
	History struct {
		Enabled    bool `mapstructure:"enabled"`
		MaxEntries int  `mapstructure:"max_entries"`
	} `mapstructure:"history"`
	Session struct {
		Resume bool `mapstructure:"resume"`
	} `mapstructure:"session"`
	Visualizer struct {
		Enabled bool   `mapstructure:"enabled"`
		FPS     int    `mapstructure:"fps"`
		Color   string `mapstructure:"color"`
	} `mapstructure:"visualizer"`
	Lyrics struct {
		Enabled  bool   `mapstructure:"enabled"`
		Provider string `mapstructure:"provider"`
		Layout   string `mapstructure:"layout"`
		MaxLines int    `mapstructure:"max_lines"`
	} `mapstructure:"lyrics"`
	Cache struct {
		Enabled bool `mapstructure:"enabled"`
		// TTL is a Go duration string; CacheTTL() parses it, so a typo warns instead of failing the load.
		TTL string `mapstructure:"ttl"`
	} `mapstructure:"cache"`
	Hooks struct {
		OnTrackChange []string `mapstructure:"on_track_change"`
	} `mapstructure:"hooks"`
	Theme ThemeConfig `mapstructure:"theme"`
	UI    UIConfig    `mapstructure:"ui"`
	Skins struct {
		// Dir is the skins directory; "" means skins beside config.yml. Absolute after load.
		Dir string `mapstructure:"dir"`
	} `mapstructure:"skins"`
}

func (c AppConfig) SpotifyClientID() string {
	return strings.TrimSpace(c.Auth.ClientID)
}

// AuthTokenKey returns the key the token is stored under. auth.token-store.key
// is canonical; auth.keyring.key stays a deprecated fallback. The resolver
// carries the default so callers never see an empty key.
func (c AppConfig) AuthTokenKey() string {
	if key := strings.TrimSpace(c.Auth.TokenStore.Key); key != "" {
		return key
	}
	if key := strings.TrimSpace(c.Auth.Keyring.Key); key != "" {
		return key
	}
	return defaultTokenKey
}

const defaultCacheTTL = "6h"

// CacheTTL is cache.ttl, or the default when it is missing, unparsable or not positive.
func (c AppConfig) CacheTTL() time.Duration {
	if d, err := time.ParseDuration(strings.TrimSpace(c.Cache.TTL)); err == nil && d > 0 {
		return d
	}
	d, _ := time.ParseDuration(defaultCacheTTL)
	return d
}

// DefaultConfig is the built-in config before config.yml is applied.
func DefaultConfig() AppConfig { return getDefaultAppConfig() }

// ConfigPath is the config.yml path, without creating it.
func ConfigPath() string { return filepath.Join(getConfigDir(), appConfigFileName) }

func getDefaultAppConfig() AppConfig {
	cfg := AppConfig{}
	cfg.LogLevel = "ERROR"
	cfg.Auth.Host = "127.0.0.1"
	cfg.Auth.Port = 8287
	cfg.Auth.RedirectEndpoint = "/callback"
	cfg.Auth.Timeout = 30
	cfg.Auth.Keyring.Service = "spotify"
	cfg.Auth.TokenStore.Backend = TokenStoreBackendKeyring
	cfg.Auth.TokenStore.Command.Timeout = defaultTokenStoreCommandTimeout
	cfg.Librespot.Host = "127.0.0.1"
	cfg.Librespot.Port = 4040
	cfg.Librespot.Timeout = 180
	cfg.Librespot.RetryDelay = 100
	cfg.Librespot.MaxRetries = 3
	cfg.Librespot.SeekStepMs = 5000
	cfg.Librespot.VolumeStep = 20
	cfg.Librespot.Daemon.LogLevel = "ERROR"
	cfg.History.Enabled = true
	cfg.History.MaxEntries = 500
	cfg.Session.Resume = true
	cfg.Visualizer.Enabled = true
	cfg.Visualizer.FPS = 20
	cfg.Visualizer.Color = VizSolid
	cfg.Cache.Enabled = true
	cfg.Cache.TTL = defaultCacheTTL
	cfg.Lyrics.Enabled = false
	cfg.Lyrics.Provider = "lrclib"
	cfg.Lyrics.Layout = LyricsTruncate
	cfg.Lyrics.MaxLines = 0
	cfg.Theme.Name = ThemeDefault
	cfg.UI = UIConfig{Cassette: CassetteClassic, PanelWidth: PanelMedium, ArtMode: ArtAuto}
	return cfg
}

func LoadConfig() (AppConfig, error) {
	configDir, err := ensureAppConfigFile()
	if err != nil {
		return AppConfig{}, err
	}

	config := getDefaultAppConfig()
	file, err := readConfigFile(filepath.Join(configDir, appConfigFileName))
	if err != nil {
		return AppConfig{}, fmt.Errorf("failed to parse config: %w", err)
	}
	if err := applyConfig(&config, file); err != nil {
		return AppConfig{}, fmt.Errorf("failed to parse config: %w", err)
	}
	if d, err := time.ParseDuration(strings.TrimSpace(config.Cache.TTL)); err != nil || d <= 0 {
		warnConfig(fmt.Sprintf("invalid config value `cache.ttl: %s`; using %s", config.Cache.TTL, defaultCacheTTL))
	}
	config.Visualizer.FPS = min(max(config.Visualizer.FPS, minVisualizerFPS), maxVisualizerFPS)
	config.Theme = normalizeThemeConfig(config.Theme)
	config.UI = normalizeUIConfig(config.UI)
	config.Visualizer.Color = normalizeVisualizerColor(config.Visualizer.Color)
	config.Lyrics.Layout, config.Lyrics.MaxLines = normalizeLyricsConfig(config.Lyrics.Layout, config.Lyrics.MaxLines)
	config.Skins.Dir = normalizeSkinsDir(config.Skins.Dir)
	return config, nil
}

// ConfigLoadError is why config.yml could not be loaded, or nil. The defaults
// are in use when it is set.
func ConfigLoadError() error { return configLoadErr }

func ValidateStartupConfig() error {
	if configLoadErr != nil {
		return fmt.Errorf("failed to load config: %w", configLoadErr)
	}
	return validateStartupConfig(config)
}

func validateStartupConfig(cfg AppConfig) error {
	if clientID := cfg.SpotifyClientID(); clientID == "" || clientID == spotifyClientIDPlaceholder {
		return fmt.Errorf("missing required config value `auth.client_id`: put your Spotify app client ID in %s; see %s", filepath.Join(SafeGetConfigDir(), "config.yml"), SpotifyClientIDHelpURL)
	}
	return validateTokenStoreConfig(cfg)
}

func validateTokenStoreConfig(cfg AppConfig) error {
	store := cfg.Auth.TokenStore
	switch NormalizeTokenStoreBackend(store.Backend) {
	case TokenStoreBackendKeyring:
		return nil
	case TokenStoreBackendFile:
		return validateTokenFilePath(store.File.Path)
	case TokenStoreBackendCommand:
		if len(store.Command.Get) == 0 {
			return fmt.Errorf("missing required config value `auth.token-store.command.get` for the command token store")
		}
		if len(store.Command.Set) == 0 {
			return fmt.Errorf("missing required config value `auth.token-store.command.set` for the command token store")
		}
		// Authoritative startup check; NewCommandTokenStore repeats it for
		// programmatic callers.
		for _, code := range store.Command.NotFoundExitCodes {
			if code <= 0 {
				return fmt.Errorf(
					"invalid config value `auth.token-store.command.not-found-exit-codes`: %d; exit codes must be positive",
					code,
				)
			}
		}
		return nil
	default:
		return fmt.Errorf(
			"unsupported config value `auth.token-store.backend: %s`; supported backends: %s",
			store.Backend,
			strings.Join(SupportedTokenStoreBackends(), ", "),
		)
	}
}

func validateTokenFilePath(path string) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "~" || trimmed == "~/" {
		return fmt.Errorf(
			"invalid config value `auth.token-store.file.path: %s`; set a file path such as ~/token.json",
			trimmed,
		)
	}
	if strings.HasPrefix(trimmed, "~") && !strings.HasPrefix(trimmed, "~/") {
		return fmt.Errorf(
			"invalid config value `auth.token-store.file.path: %s`; only ~/ home expansion is supported",
			trimmed,
		)
	}
	if strings.HasSuffix(trimmed, "/") {
		return fmt.Errorf(
			"invalid config value `auth.token-store.file.path: %s`; the path must name a file, not a directory",
			trimmed,
		)
	}
	return nil
}

func ensureAppConfigFile() (string, error) {
	configDir := getConfigDir()
	if configDir == "" {
		return "", fmt.Errorf("failed to resolve user config directory")
	}
	if err := EnsureExists(configDir); err != nil {
		return "", err
	}

	configPath := filepath.Join(configDir, appConfigFileName)
	if _, err := os.Stat(configPath); err == nil {
		return configDir, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if err := os.WriteFile(configPath, []byte(defaultAppConfigFileContent), 0644); err != nil {
		return "", err
	}
	return configDir, nil
}

// ConfigDir reports the crazyspotify config directory without creating it.
func ConfigDir() string {
	return getConfigDir()
}

func getConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	configDir := filepath.Join(dir, "crazyspotify")
	return configDir
}

func SafeGetConfigDir() string {
	configDir := getConfigDir()
	EnsureExists(configDir)
	return configDir
}

// isolateForTests points the XDG dirs at a fresh temp dir when the
// binary is a test binary, so package-init config and logger loading never
// read or write the developer's real dirs. Tests that need a specific config
// still use SetConfig and t.Setenv. It reports whether it ran.
func isolateForTests() bool {
	if !testing.Testing() {
		return false
	}
	root, err := os.MkdirTemp("", "crazyspotify-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	os.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	os.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	os.Unsetenv("CRAZYSPOTIFY_STATE_DIR")
	os.Unsetenv("SKINS_DIR")
	return true
}
