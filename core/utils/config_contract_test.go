package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// These tests pin LoadConfig's contract (file, then env, then defaults) so the
// config backend can change without changing behaviour.

func loadWithFile(t *testing.T, yml string) (AppConfig, error) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir := getConfigDir()
	if err := EnsureExists(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, appConfigFileName), []byte(yml), 0644); err != nil {
		t.Fatal(err)
	}
	return LoadConfig()
}

func mustLoad(t *testing.T, yml string) AppConfig {
	t.Helper()
	cfg, err := loadWithFile(t, yml)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	return cfg
}

const allKeysYAML = `
log_level: debug
auth:
  client_id: cid
  host: 0.0.0.0
  port: 9001
  redirect-endpoint: /cb
  timeout: 31
  keyring:
    service: svc
    key: kk
  token-store:
    backend: command
    key: tk
    file:
      path: ~/tok.json
    command:
      get: [pass, show, x]
      set: [pass, insert, x]
      not-found-exit-codes: [1, 3]
      timeout: 7
librespot:
  host: 10.0.0.1
  port: 4041
  timeout: 181
  retry-delay: 101
  max-retries: 4
  seek-step-ms: 4000
  volume-step: 10
  daemon:
    cmd: [daemon, --flag]
    log_level: info
    zeroconf_enabled: true
    audio_backend: alsa
history:
  enabled: false
  max_entries: 12
session:
  resume: false
visualizer:
  enabled: false
  fps: 10
  color: height
lyrics:
  enabled: true
  provider: other
  layout: wrap
  max_lines: 5
cache:
  enabled: false
  ttl: 2h
hooks:
  on_track_change: [notify-send, --, "{title}"]
theme:
  name: gruvbox
  colors:
    accent: "#8EC07C"
ui:
  cassette: classic
  panel_width: wide
  art_mode: blocks
  art_file: cd
`

func TestLoadConfigEveryKeyFromYAML(t *testing.T) {
	cfg := mustLoad(t, allKeysYAML)
	var want AppConfig
	want.LogLevel = "debug"
	want.Auth.ClientID = "cid"
	want.Auth.Host = "0.0.0.0"
	want.Auth.Port = 9001
	want.Auth.RedirectEndpoint = "/cb"
	want.Auth.Timeout = 31
	want.Auth.Keyring.Service = "svc"
	want.Auth.Keyring.Key = "kk"
	want.Auth.TokenStore.Backend = "command"
	want.Auth.TokenStore.Key = "tk"
	want.Auth.TokenStore.File.Path = "~/tok.json"
	want.Auth.TokenStore.Command.Get = []string{"pass", "show", "x"}
	want.Auth.TokenStore.Command.Set = []string{"pass", "insert", "x"}
	want.Auth.TokenStore.Command.NotFoundExitCodes = []int{1, 3}
	want.Auth.TokenStore.Command.Timeout = 7
	want.Librespot.Host = "10.0.0.1"
	want.Librespot.Port = 4041
	want.Librespot.Timeout = 181
	want.Librespot.RetryDelay = 101
	want.Librespot.MaxRetries = 4
	want.Librespot.SeekStepMs = 4000
	want.Librespot.VolumeStep = 10
	want.Librespot.Daemon.Cmd = []string{"daemon", "--flag"}
	want.Librespot.Daemon.LogLevel = "info"
	want.Librespot.Daemon.ZeroconfEnabled = true
	want.Librespot.Daemon.AudioBackend = "alsa"
	want.History.MaxEntries = 12
	want.Visualizer.FPS = 10
	want.Visualizer.Color = "height"
	want.Lyrics.Enabled = true
	want.Lyrics.Provider = "other"
	want.Lyrics.Layout = "wrap"
	want.Lyrics.MaxLines = 5
	want.Cache.TTL = "2h"
	want.Hooks.OnTrackChange = []string{"notify-send", "--", "{title}"}
	want.Theme = ThemeConfig{Name: "gruvbox", Colors: map[string]string{"accent": "#8ec07c"}}
	want.UI = UIConfig{Cassette: "classic", PanelWidth: "wide", ArtMode: "blocks", ArtFile: "cd"}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("config mismatch\n got: %#v\nwant: %#v", cfg, want)
	}
}

func TestLoadConfigEveryKeyFromEnv(t *testing.T) {
	env := map[string]string{
		"LOG_LEVEL":                                     "debug",
		"AUTH_CLIENT_ID":                                "cid",
		"AUTH_HOST":                                     "0.0.0.0",
		"AUTH_PORT":                                     "9001",
		"AUTH_REDIRECT_ENDPOINT":                        "/cb",
		"AUTH_TIMEOUT":                                  "31",
		"AUTH_KEYRING_SERVICE":                          "svc",
		"AUTH_KEYRING_KEY":                              "kk",
		"AUTH_TOKEN_STORE_BACKEND":                      "command",
		"AUTH_TOKEN_STORE_KEY":                          "tk",
		"AUTH_TOKEN_STORE_FILE_PATH":                    "~/tok.json",
		"AUTH_TOKEN_STORE_COMMAND_GET":                  `pass show "a b"`,
		"AUTH_TOKEN_STORE_COMMAND_SET":                  "pass insert",
		"AUTH_TOKEN_STORE_COMMAND_NOT_FOUND_EXIT_CODES": "1, 3",
		"AUTH_TOKEN_STORE_COMMAND_TIMEOUT":              "7",
		"LIBRESPOT_HOST":                                "10.0.0.1",
		"LIBRESPOT_PORT":                                "4041",
		"LIBRESPOT_TIMEOUT":                             "181",
		"LIBRESPOT_RETRY_DELAY":                         "101",
		"LIBRESPOT_MAX_RETRIES":                         "4",
		"LIBRESPOT_SEEK_STEP_MS":                        "4000",
		"LIBRESPOT_VOLUME_STEP":                         "10",
		"LIBRESPOT_DAEMON_LOG_LEVEL":                    "info",
		"LIBRESPOT_DAEMON_ZEROCONF_ENABLED":             "true",
		"LIBRESPOT_DAEMON_AUDIO_BACKEND":                "alsa",
		"HISTORY_ENABLED":                               "false",
		"HISTORY_MAX_ENTRIES":                           "12",
		"SESSION_RESUME":                                "false",
		"VISUALIZER_ENABLED":                            "false",
		"VISUALIZER_FPS":                                "10",
		"VISUALIZER_COLOR":                              "height",
		"CACHE_ENABLED":                                 "false",
		"CACHE_TTL":                                     "2h",
		"LYRICS_ENABLED":                                "true",
		"LYRICS_PROVIDER":                               "other",
		"LYRICS_LAYOUT":                                 "wrap",
		"LYRICS_MAX_LINES":                              "5",
		"HOOKS_ON_TRACK_CHANGE":                         `notify-send -- "{title}"`,
		"THEME_NAME":                                    "gruvbox",
		"UI_CASSETTE":                                   "classic",
		"UI_PANEL_WIDTH":                                "wide",
		"UI_ART_MODE":                                   "blocks",
		"UI_ART_FILE":                                   "cd",
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for k, v := range env {
		t.Setenv(k, v)
	}
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	var want AppConfig
	want.LogLevel = "debug"
	want.Auth.ClientID = "cid"
	want.Auth.Host = "0.0.0.0"
	want.Auth.Port = 9001
	want.Auth.RedirectEndpoint = "/cb"
	want.Auth.Timeout = 31
	want.Auth.Keyring.Service = "svc"
	want.Auth.Keyring.Key = "kk"
	want.Auth.TokenStore.Backend = "command"
	want.Auth.TokenStore.Key = "tk"
	want.Auth.TokenStore.File.Path = "~/tok.json"
	want.Auth.TokenStore.Command.Get = []string{"pass", "show", "a b"}
	want.Auth.TokenStore.Command.Set = []string{"pass", "insert"}
	want.Auth.TokenStore.Command.NotFoundExitCodes = []int{1, 3}
	want.Auth.TokenStore.Command.Timeout = 7
	want.Librespot.Host = "10.0.0.1"
	want.Librespot.Port = 4041
	want.Librespot.Timeout = 181
	want.Librespot.RetryDelay = 101
	want.Librespot.MaxRetries = 4
	want.Librespot.SeekStepMs = 4000
	want.Librespot.VolumeStep = 10
	want.Librespot.Daemon.LogLevel = "info"
	want.Librespot.Daemon.ZeroconfEnabled = true
	want.Librespot.Daemon.AudioBackend = "alsa"
	want.History.MaxEntries = 12
	want.Visualizer.FPS = 10
	want.Visualizer.Color = "height"
	want.Lyrics.Enabled = true
	want.Lyrics.Provider = "other"
	want.Lyrics.Layout = "wrap"
	want.Lyrics.MaxLines = 5
	want.Cache.TTL = "2h"
	want.Hooks.OnTrackChange = []string{"notify-send", "--", "{title}"}
	want.Theme = ThemeConfig{Name: "gruvbox"}
	want.UI = UIConfig{Cassette: "classic", PanelWidth: "wide", ArtMode: "blocks", ArtFile: "cd"}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("config mismatch\n got: %#v\nwant: %#v", cfg, want)
	}
}

func TestLoadConfigEnvBeatsFileBeatsDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir := getConfigDir()
	_ = EnsureExists(dir)
	_ = os.WriteFile(filepath.Join(dir, appConfigFileName), []byte("auth:\n  port: 1111\n  host: filehost\nlibrespot:\n  port: 2222\n"), 0644)
	t.Setenv("AUTH_PORT", "3333")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.Port != 3333 || cfg.Auth.Host != "filehost" || cfg.Librespot.Port != 2222 || cfg.Librespot.Host != "127.0.0.1" {
		t.Fatalf("precedence wrong: %+v %+v", cfg.Auth, cfg.Librespot)
	}
}

func TestLoadConfigEmptyEnvIsIgnored(t *testing.T) {
	t.Setenv("AUTH_PORT", "")
	t.Setenv("LOG_LEVEL", "")
	cfg := mustLoad(t, "auth:\n  port: 1111\nlog_level: warn\n")
	if cfg.Auth.Port != 1111 || cfg.LogLevel != "warn" {
		t.Fatalf("empty env overrode file: %d %q", cfg.Auth.Port, cfg.LogLevel)
	}
}

func TestLoadConfigEnvOverridesKeyOnlyInFile(t *testing.T) {
	t.Setenv("LIBRESPOT_DAEMON_CMD", "other --x")
	cfg := mustLoad(t, "librespot:\n  daemon:\n    cmd: [mine]\n")
	if got := strings.Join(cfg.Librespot.Daemon.Cmd, " "); got != "other --x" {
		t.Fatalf("daemon.cmd = %q", got)
	}
}

func TestLoadConfigEnvIgnoredForKeyWithoutDefaultOrFile(t *testing.T) {
	t.Setenv("LIBRESPOT_DAEMON_CMD", "other --x")
	cfg := mustLoad(t, "auth:\n  client_id: x\n")
	if len(cfg.Librespot.Daemon.Cmd) != 0 {
		t.Fatalf("daemon.cmd = %v, want unset", cfg.Librespot.Daemon.Cmd)
	}
}

func TestLoadConfigKeysAreCaseInsensitive(t *testing.T) {
	cfg := mustLoad(t, "Auth:\n  Client_ID: up\n  PORT: 5\nLibrespot:\n  Daemon:\n    Log_Level: warn\n")
	if cfg.Auth.ClientID != "up" || cfg.Auth.Port != 5 || cfg.Librespot.Daemon.LogLevel != "warn" {
		t.Fatalf("case-insensitive keys not applied: %+v", cfg.Auth)
	}
}

func TestLoadConfigWeakTypesAndSliceForms(t *testing.T) {
	cfg := mustLoad(t, `
auth:
  port: "9000"
  token-store:
    command:
      not-found-exit-codes: 4
history:
  enabled: "false"
  max_entries: 7.0
hooks:
  on_track_change: "notify-send -- x"
`)
	if cfg.Auth.Port != 9000 || cfg.History.Enabled || cfg.History.MaxEntries != 7 {
		t.Fatalf("weak scalar decode wrong: %+v %+v", cfg.Auth.Port, cfg.History)
	}
	if !reflect.DeepEqual(cfg.Auth.TokenStore.Command.NotFoundExitCodes, []int{4}) {
		t.Fatalf("exit codes = %v", cfg.Auth.TokenStore.Command.NotFoundExitCodes)
	}
	if !reflect.DeepEqual(cfg.Hooks.OnTrackChange, []string{"notify-send", "--", "x"}) {
		t.Fatalf("hooks = %v", cfg.Hooks.OnTrackChange)
	}
}

func TestLoadConfigUnknownKeysIgnored(t *testing.T) {
	cfg := mustLoad(t, "mystery: 1\nauth:\n  client_id: x\n  nope: [1]\n")
	if cfg.Auth.ClientID != "x" {
		t.Fatal("known key lost next to unknown keys")
	}
}

func TestLoadConfigEmptyAndCommentOnlyFileUseDefaults(t *testing.T) {
	for _, yml := range []string{"", "# nothing\n"} {
		cfg := mustLoad(t, yml)
		def := getDefaultAppConfig()
		if !reflect.DeepEqual(cfg, def) {
			t.Fatalf("file %q: got %+v want defaults", yml, cfg)
		}
	}
}

func TestLoadConfigDefaultsMatchDefaultConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := getDefaultAppConfig()
	want.Auth.ClientID = spotifyClientIDPlaceholder
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v want %+v", cfg, want)
	}
}

func TestLoadConfigMalformedYAMLErrors(t *testing.T) {
	if _, err := loadWithFile(t, "auth: [unclosed\n"); err == nil {
		t.Fatal("want error for malformed YAML")
	}
}

func TestLoadConfigBadTypesError(t *testing.T) {
	for _, yml := range []string{"auth:\n  port: abc\n", "history:\n  enabled: maybe\n"} {
		if _, err := loadWithFile(t, yml); err == nil {
			t.Fatalf("want error for %q", yml)
		}
	}
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_NOT_FOUND_EXIT_CODES", "1,x")
	if _, err := loadWithFile(t, ""); err == nil {
		t.Fatal("want error for bad exit code env")
	}
}

func TestLoadConfigNullSectionKeepsDefaults(t *testing.T) {
	cfg := mustLoad(t, "auth:\nlibrespot:\n  port:\n")
	if cfg.Auth.Port != 8287 || cfg.Librespot.Port != 4040 {
		t.Fatalf("null values changed defaults: %d %d", cfg.Auth.Port, cfg.Librespot.Port)
	}
}

func TestLoadConfigInvalidCacheTTLWarns(t *testing.T) {
	ConfigWarnings()
	cfg := mustLoad(t, "cache:\n  ttl: nonsense\n")
	w := strings.Join(ConfigWarnings(), "\n")
	if !strings.Contains(w, "cache.ttl") || cfg.CacheTTL().Hours() != 6 {
		t.Fatalf("warnings = %q ttl = %v", w, cfg.CacheTTL())
	}
}
