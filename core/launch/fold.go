package launch

import (
	"slices"
	"strings"
	"unicode"
)

// plain spells accented Latin letters without the accent, so that "beyonce"
// finds "Beyoncé".
var plain = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"ç", "c", "ć", "c", "č", "c", "ď", "d", "đ", "d", "ð", "d",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ē", "e", "ė", "e", "ę", "e", "ě", "e",
	"ğ", "g", "ì", "i", "í", "i", "î", "i", "ï", "i", "ī", "i", "ı", "i", "ķ", "k", "ļ", "l", "ł", "l",
	"ñ", "n", "ń", "n", "ň", "n", "ņ", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ō", "o", "ő", "o",
	"ř", "r", "ś", "s", "š", "s", "ş", "s", "ș", "s", "ť", "t", "ţ", "t", "ț", "t",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ū", "u", "ů", "u", "ű", "u",
	"ý", "y", "ÿ", "y", "ź", "z", "ż", "z", "ž", "z", "æ", "ae", "œ", "oe", "ß", "ss", "þ", "th",
)

// fold is s as compared: lower case, no accents or apostrophes, and any other
// punctuation or emoji as one space. A name made only of those is kept as is.
func fold(s string) string {
	lower := strings.ToLower(strings.TrimSpace(s))
	out := strings.Map(func(r rune) rune {
		switch {
		case r == '\'' || r == '’' || r == '‘' || r == '`', r >= 0x300 && r <= 0x36f: // combining accents
			return -1
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) && r != 0xfe0f: // emoji style
			return r
		}
		return ' '
	}, plain.Replace(lower))
	if out = strings.Join(strings.Fields(out), " "); out == "" {
		return lower
	}
	return out
}

// holds reports whether each word of query starts a word of text, or whether
// query is some of its words without the gaps ("acdc" and "AC/DC").
func holds(text, query string) bool {
	q := fold(query)
	if !strings.ContainsFunc(q, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return strings.Contains(strings.ToLower(text), q) // an emoji, which fold drops from text
	}
	words := strings.Fields(fold(text))
	return startsAll(words, strings.Fields(q)) || joins(words, strings.ReplaceAll(q, " ", ""))
}

func startsAll(words, query []string) bool {
	for _, q := range query {
		if !slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, q) }) {
			return false
		}
	}
	return true
}

func joins(words []string, q string) bool {
	for i := range words {
		rest, ok := q, true
		for _, w := range words[i:] {
			if rest, ok = strings.CutPrefix(rest, w); !ok {
				break
			}
			if rest == "" {
				return true
			}
		}
	}
	return false
}
