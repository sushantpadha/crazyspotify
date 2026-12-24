package art

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const maxTextBytes = 256 << 10

// File is what the user's own art file holds: a picture or a drawing in text.
type File struct {
	Image image.Image
	Text  *Text
}

// ReadFile loads a .png, .jpg, .txt or .ans file; a leading ~ is the home
// directory. Images have the same size limits as covers.
func ReadFile(path string) (file File, err error) {
	path, err = ExpandHome(path)
	if err != nil {
		return File{}, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	limit, ok := Limit(ext)
	if !ok {
		return File{}, errors.New("art: the file must be .png, .jpg, .txt or .ans")
	}
	body, err := ReadRegular(path, limit)
	if err != nil {
		return File{}, fmt.Errorf("art: %w", err)
	}
	return Decode(ext, body)
}

// ExpandHome turns a leading ~ into the home directory.
func ExpandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("art: %w", err)
	}
	return filepath.Join(home, path[1:]), nil
}

// Limit is the most bytes a file with this extension (".png") may hold, and
// whether the extension is one art accepts.
func Limit(ext string) (int, bool) {
	switch ext {
	case ".txt", ".ans":
		return maxTextBytes, true
	case ".png", ".jpg", ".jpeg":
		return maxBytes, true
	}
	return 0, false
}

// Decode turns the bytes of a .png, .jpg, .txt or .ans file into art, with
// the same limits as ReadFile.
func Decode(ext string, body []byte) (file File, err error) {
	limit, ok := Limit(ext)
	if !ok {
		return File{}, errors.New("art: the file must be .png, .jpg, .txt or .ans")
	}
	if len(body) > limit {
		return File{}, fmt.Errorf("art: larger than %d bytes", limit)
	}
	if limit == maxBytes {
		// A bad image must not take the app down.
		defer func() {
			if p := recover(); p != nil {
				file, err = File{}, fmt.Errorf("art: decode: %v", p)
			}
		}()
		img, err := decode(body)
		if err != nil {
			return File{}, err
		}
		return File{Image: img}, nil
	}
	text := ParseText(body)
	if text.Empty() {
		return File{}, errors.New("art: the file has no text to show")
	}
	return File{Text: text}, nil
}

// ReadRegular reads at most limit bytes of a regular file, following
// symlinks. A FIFO or a device is refused without waiting on it.
func ReadRegular(path string, limit int) ([]byte, error) {
	regular := func(info os.FileInfo, err error) error {
		switch {
		case err != nil:
			return err
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is not a regular file", path)
		case info.Size() > int64(limit):
			return fmt.Errorf("%s is larger than %d bytes", path, limit)
		}
		return nil
	}
	// Before opening, since opening some devices has effects.
	if err := regular(os.Stat(path)); err != nil {
		return nil, err
	}
	// Non-blocking in case the path changed into a FIFO in between.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := regular(f.Stat()); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit { // it grew, or its size was not the truth
		return nil, fmt.Errorf("%s is larger than %d bytes", path, limit)
	}
	return body, nil
}
