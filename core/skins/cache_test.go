package skins

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadCachesByFileStat(t *testing.T) {
	setup(t, "")
	art := b64(pngBytes(t, 4, 4))
	p := writeSkin(t, "a", "theme: {name: mono}\nart: {type: png, data: "+art+"}\n")
	var n atomic.Int32
	parseHook = func() { n.Add(1) }
	t.Cleanup(func() { parseHook = nil })

	for range 5 {
		if _, err := Load("a"); err != nil {
			t.Fatal(err)
		}
	}
	if n.Load() != 1 {
		t.Fatalf("parsed %d times", n.Load())
	}
	// Editing in place, same size, same mtime: the change is still noticed once
	// the mtime moves.
	fi, _ := os.Stat(p)
	os.WriteFile(p, []byte("skin: 1\ntheme: {name: nord}\nart: {type: png, data: "+art+"}\n"), 0o644)
	os.Chtimes(p, time.Time{}, fi.ModTime().Add(time.Second))
	s, _ := Load("a")
	if *s.ThemeName != "nord" || n.Load() != 2 {
		t.Fatalf("%v parsed %d", *s.ThemeName, n.Load())
	}
	// Replaced by a rename with the same size and mtime: the inode differs.
	fi, _ = os.Stat(p)
	tmp := p + ".new"
	os.WriteFile(tmp, []byte("skin: 1\ntheme: {name: mono}\nart: {type: png, data: "+art+"}\n"), 0o644)
	os.Chtimes(tmp, time.Time{}, fi.ModTime())
	os.Rename(tmp, p)
	if s, _ = Load("a"); *s.ThemeName != "mono" {
		t.Fatalf("a replaced file was not noticed: %v", *s.ThemeName)
	}
	// A caller changing what Load returned does not reach the cache.
	s.ThemeColors = map[string]string{"accent": "#000000"}
	s.Skipped = append(s.Skipped, "x")
	if s2, _ := Load("a"); len(s2.ThemeColors) != 0 || len(s2.Skipped) != 0 {
		t.Fatal("cache shared with a caller")
	}
}

func TestLoadCacheIsConcurrencySafe(t *testing.T) {
	setup(t, "")
	writeSkin(t, "a", "theme: {name: nord}\n")
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if i == 0 {
					writeFile(path("a"), []byte("skin: 1\ntheme: {name: nord}\n")) // atomic, as Save does
				}
				if _, err := Load("a"); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
