package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const skinUsage = `Usage: crazyspotify skin <command>
Commands:
  skin list             Show the skins directory and the skins
  skin import <file>    Check a skin file and copy it to the skins directory
  skin export <name>    Write <name>.yml to the current directory
  skin remove <name>    Delete a skin`

// skinEnv holds what the skin commands touch, so tests can replace it.
type skinEnv struct {
	in         io.Reader
	out, err   io.Writer
	isTerminal func() bool
	cwd        string
	warnings   []string // utils.ConfigWarnings(), printed before the command
	loadErr    error    // the config failed to load: nothing runs
}

func skinHandler(args []string) {
	cwd, _ := os.Getwd()
	env := skinEnv{in: os.Stdin, out: os.Stdout, err: os.Stderr, isTerminal: stdinIsTerminal, cwd: cwd,
		warnings: utils.ConfigWarnings(), loadErr: utils.ConfigLoadError()}
	if code := skinRun(env, args[1:]); code != 0 {
		os.Exit(code)
	}
}

func stdinIsTerminal() bool {
	return term.IsTerminal(os.Stdin.Fd()) // a mode check would take /dev/null for one
}

// skinRun runs a skin command and returns the exit code.
func skinRun(env skinEnv, args []string) int {
	for _, w := range env.warnings {
		fmt.Fprintln(env.err, "warning:", clean(w))
	}
	if env.loadErr != nil {
		fmt.Fprintln(env.err, "skin:", clean(env.loadErr.Error()))
		return 1
	}
	want := map[string]int{"list": 0, "import": 1, "export": 1, "remove": 1}
	n, ok := want[""]
	if len(args) > 0 {
		n, ok = want[args[0]]
	}
	if !ok || len(args)-1 != n {
		fmt.Fprintln(env.err, skinUsage)
		return 1
	}
	var err error
	switch args[0] {
	case "list":
		skinList(env)
	case "import":
		err = skinImport(env, args[1])
	case "export":
		err = skinExport(env, args[1])
	case "remove":
		err = skinRemove(env, args[1])
	}
	if err != nil {
		fmt.Fprintln(env.err, "skin "+args[0]+":", clean(err.Error()))
		return 1
	}
	return 0
}

// clean strips control characters from text that came from a file or a name.
func clean(s string) string { return textutil.StripControl(s) }

func skinList(env skinEnv) {
	fmt.Fprintln(env.out, clean(skins.Dir()))
	cur := skins.Current()
	infos := skins.List()
	width := len(skins.YourLook)
	for _, in := range infos {
		width = max(width, len(clean(in.Name)))
	}
	row := func(applied bool, name, note string) {
		mark := "  "
		if applied {
			mark = "* "
		}
		line := mark + textutil.PadRight(name, width)
		if note != "" {
			line += "  " + note
		}
		fmt.Fprintln(env.out, strings.TrimRight(line, " "))
	}
	for _, in := range infos {
		var notes []string
		applied := !cur.Yours && in.Name == cur.Name
		if in.Builtin {
			notes = append(notes, "built-in")
		}
		if applied && cur.Changed {
			notes = append(notes, "(changed)")
		}
		if in.Linked {
			notes = append(notes, "(linked)")
		}
		if in.Err != "" {
			notes = append(notes, "broken: "+clean(in.Err))
		}
		row(applied, clean(in.Name), strings.Join(notes, " "))
	}
	if cur.Yours {
		row(true, skins.YourLook, "")
	}
}

func skinImport(env skinEnv, src string) error {
	base := filepath.Base(src)
	name, err := skins.NormalizeName(strings.TrimSuffix(base, filepath.Ext(base)))
	if err != nil {
		return fmt.Errorf("%s: %w", clean(base), err)
	}
	for _, b := range skins.Builtins() {
		if b == name {
			return fmt.Errorf("%s is a built-in skin; rename the file", name)
		}
	}
	dest := filepath.Join(skins.Dir(), name+".yml")
	if skins.Exists(name) {
		if err := confirm(env, fmt.Sprintf("Replace the skin %s?", name)); err != nil {
			return err
		}
	}
	skipped, err := skins.Import(src, name)
	if err != nil {
		return err
	}
	for _, s := range skipped {
		fmt.Fprintln(env.out, "skipped:", clean(s))
	}
	fmt.Fprintln(env.out, "Wrote", clean(dest))
	return nil
}

func skinExport(env skinEnv, name string) error {
	name, err := skins.NormalizeName(name)
	if err != nil {
		return err
	}
	data, linked, err := skins.Export(name)
	if err != nil {
		return err
	}
	if linked {
		fmt.Fprintln(env.err, "warning: this skin uses links, and links break on another computer. The art was packed as it is now, so the file works but no longer follows the link.")
	}
	dest := filepath.Join(env.cwd, name+".yml")
	_, statErr := os.Lstat(dest)
	exists := statErr == nil
	if exists {
		if err := confirm(env, fmt.Sprintf("Replace %s?", clean(dest))); err != nil {
			return err
		}
	}
	if err := writeNoFollow(dest, data, exists); err != nil {
		return err
	}
	fmt.Fprintln(env.out, "Wrote", clean(dest))
	return nil
}

// writeNoFollow creates dest without following a symlink there. When replacing,
// a temp file is renamed over it, which swaps a link out and spares its target.
func writeNoFollow(dest string, data []byte, replace bool) error {
	if !replace {
		f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".skin-*.tmp")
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
	return os.Rename(tmp.Name(), dest)
}

func skinRemove(env skinEnv, name string) error {
	name, err := skins.NormalizeName(name)
	if err != nil {
		return err
	}
	if err := skins.Remove(name); err != nil {
		return err
	}
	fmt.Fprintln(env.out, "Removed", name)
	if utils.GetConfig().UI.ArtFile == "skin:"+name {
		fmt.Fprintf(env.out, "The current look uses art from %s. The record will show instead.\n", name)
	}
	return nil
}

var errNoTerminal = errors.New("nothing to ask on: stdin is not a terminal; remove the existing file first")

// confirm asks y/N and returns an error unless the answer is yes.
func confirm(env skinEnv, question string) error {
	if !env.isTerminal() {
		return errNoTerminal
	}
	fmt.Fprintf(env.out, "%s [y/N] ", question)
	line, _ := bufio.NewReader(env.in).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a == "y" || a == "yes" {
		return nil
	}
	return errors.New("not replaced")
}
