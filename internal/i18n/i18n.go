package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Lang is a 2-letter language code (ISO 639-1). We support "es" and "en".
type Lang string

const (
	LangES Lang = "es"
	LangEN Lang = "en"
)

var (
	mu       sync.RWMutex
	current  Lang
	resolved bool

	// osLocaleDetector queries the underlying operating system's UI locale
	// when POSIX env vars ($LC_ALL, $LANG) are unset or generic (e.g. "C.UTF-8"
	// on macOS terminals or empty on Windows PowerShell/cmd.exe).
	// Swappable in tests for deterministic assertions.
	osLocaleDetector = detectOSLocale
)

// Set forces the active language. Empty string falls back to autodetect.
func Set(l Lang) {
	mu.Lock()
	defer mu.Unlock()
	current = l
	resolved = l != ""
}

// ParseLocale maps a raw locale tag ("es_MX.UTF-8", "es-419", "en-US") to
// LangES or LangEN, returning ("", false) when neutral ("C", "C.UTF-8", "UTF-8", "")
// or unrecognized.
func ParseLocale(raw string) (Lang, bool) {
	v := strings.ToLower(strings.TrimSpace(raw))
	v = strings.Trim(v, `"'`)
	if v == "" || v == "c" || v == "posix" || v == "utf-8" || v == "utf8" ||
		strings.HasPrefix(v, "c.") || strings.HasPrefix(v, "posix.") {
		return "", false
	}
	// LANGUAGE can be colon-separated ("es_MX:es:en")
	if idx := strings.IndexByte(v, ':'); idx > 0 {
		v = v[:idx]
	}
	if v == "es" || strings.HasPrefix(v, "es_") || strings.HasPrefix(v, "es-") || strings.HasPrefix(v, "es.") {
		return LangES, true
	}
	if v == "en" || strings.HasPrefix(v, "en_") || strings.HasPrefix(v, "en-") || strings.HasPrefix(v, "en.") {
		return LangEN, true
	}
	return "", false
}

// Current returns the active language, resolving once if needed.
func Current() Lang {
	mu.RLock()
	if resolved {
		l := current
		mu.RUnlock()
		return l
	}
	mu.RUnlock()

	mu.Lock()
	defer mu.Unlock()
	if !resolved {
		current = detect()
		resolved = true
	}
	return current
}

// detect inspects environment variables first ($LC_ALL > $LC_MESSAGES > $LANGUAGE > $LANG),
// then falls back to the OS-native UI language (macOS AppleLanguages/AppleLocale,
// Windows GetUserDefaultLocaleName, Linux /etc/locale.conf), and finally English.
func detect() Lang {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		if l, ok := ParseLocale(os.Getenv(env)); ok {
			return l
		}
	}
	if osLocaleDetector != nil {
		if l, ok := ParseLocale(osLocaleDetector()); ok {
			return l
		}
	}
	return LangEN
}

// T returns the translation for key in the active language.
func T(key string, args ...any) string {
	return TIn(Current(), key, args...)
}

// TIn is T with an explicit language.
func TIn(l Lang, key string, args ...any) string {
	cat := catalog(l)
	if s, ok := cat[key]; ok {
		if len(args) > 0 {
			return fmt.Sprintf(s, args...)
		}
		return s
	}
	if l != LangEN {
		if s, ok := catalog(LangEN)[key]; ok {
			if len(args) > 0 {
				return fmt.Sprintf(s, args...)
			}
			return s
		}
	}
	return key
}

func catalog(l Lang) map[string]string {
	switch l {
	case LangES:
		return spanish
	case LangEN:
		return english
	default:
		return english
	}
}

func Has(l Lang, key string) bool {
	_, ok := catalog(l)[key]
	return ok
}

func Keys(l Lang) []string {
	cat := catalog(l)
	keys := make([]string, 0, len(cat))
	for k := range cat {
		keys = append(keys, k)
	}
	return keys
}
