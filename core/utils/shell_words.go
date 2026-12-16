package utils

import (
	"fmt"
	"strings"
)

// splitShellWords splits value on unquoted whitespace. Single quotes keep
// their contents verbatim; double quotes keep whitespace and backslash escapes.
func splitShellWords(value string) ([]string, error) {
	var (
		words   []string
		current strings.Builder
		inWord  bool
		quote   rune
		escaped bool
	)

	for _, r := range value {
		switch {
		case escaped:
			current.WriteRune(r)
			inWord = true
			escaped = false
		case quote == '\'':
			if r == '\'' {
				quote = 0
			} else {
				current.WriteRune(r)
			}
		case quote == '"':
			switch r {
			case '"':
				quote = 0
			case '\\':
				escaped = true
			default:
				current.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
			inWord = true
		case r == '\\':
			escaped = true
			inWord = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inWord {
				words = append(words, current.String())
				current.Reset()
				inWord = false
			}
		default:
			current.WriteRune(r)
			inWord = true
		}
	}

	if escaped || quote != 0 {
		return nil, fmt.Errorf("unbalanced quotes or escape in %q", value)
	}
	if inWord {
		words = append(words, current.String())
	}
	return words, nil
}
