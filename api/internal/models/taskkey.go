package models

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// A task key: a capital letter, then up to five letters or digits ("WEB",
// "Q4"). A short id is the key, a dash and the number: "WEB-12".
var (
	taskKeyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,5}$`)
	taskRefRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]{0,5})-([0-9]{1,9})$`)
)

// ValidTaskKey says whether k (already in capitals) can be a task key.
func ValidTaskKey(k string) bool { return taskKeyRe.MatchString(k) }

// ParseTaskRef splits "web-12" into "WEB" and 12; ok is false for anything
// else.
func ParseTaskRef(s string) (key string, number int, ok bool) {
	m := taskRefRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return "", 0, false
	}
	return strings.ToUpper(m[1]), n, true
}

// TaskRef is a task's short id ("" when it has none yet).
func TaskRef(key string, number int) string {
	if key == "" || number <= 0 {
		return ""
	}
	return key + "-" + strconv.Itoa(number)
}

// TaskKeyFrom makes a key from a workspace's name: the initials of its words
// ("Web Site Launch" → "WSL"), or a one-word name's first three letters
// ("Orçamento" → "ORC"); accents dropped. A name with no letters: "T".
func TaskKeyFrom(name string) string {
	plain, _, _ := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), name)
	var words []string
	for _, w := range strings.FieldsFunc(plain, func(r rune) bool { return r >= 128 || (!unicode.IsLetter(r) && !unicode.IsDigit(r)) }) {
		if w != "" && unicode.IsLetter(rune(w[0])) {
			words = append(words, strings.ToUpper(w))
		}
	}
	var k string
	switch {
	case len(words) == 0:
		return "T"
	case len(words) == 1:
		k = words[0]
		if len(k) > 3 {
			k = k[:3]
		}
	default:
		for _, w := range words {
			if len(k) < 4 {
				k += w[:1]
			}
		}
	}
	return k
}

// FreeTaskKey is key, or — when one of taken already has it — key with 2,
// 3… after it (cut to fit), so one person's workspaces don't share a key.
func FreeTaskKey(key string, taken map[string]bool) string {
	if !taken[key] {
		return key
	}
	for i := 2; ; i++ {
		n := strconv.Itoa(i)
		base := key
		if len(base)+len(n) > 6 {
			base = base[:6-len(n)]
		}
		if !taken[base+n] {
			return base + n
		}
	}
}
