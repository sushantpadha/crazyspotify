package main

import "testing"

// The demo child must not inherit the developer's skins directory.
func TestWithoutEnvDropsSkinsDir(t *testing.T) {
	got := withoutEnv([]string{"A=1", "SKINS_DIR=/home/me/skins", "SKINS_DIRX=2"}, "SKINS_DIR")
	if len(got) != 2 || got[0] != "A=1" || got[1] != "SKINS_DIRX=2" {
		t.Fatalf("got %v", got)
	}
}
