package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The release check: the real TUI starts against the demo fakes, draws one
// frame and exits 0.
func TestSmokeRendersOneFrame(t *testing.T) {
	bin := t.TempDir() + "/demo"
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-smoke").CombinedOutput()
	if err != nil {
		t.Fatalf("-smoke: %v\n%s", err, out)
	}
	for _, want := range []string{"CRAZYSPOTIFY", "toggle help"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("frame lacks %q:\n%s", want, out)
		}
	}
}
