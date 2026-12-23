//go:build linux

package i18n

import (
	"os"
	"strings"
)

// detectOSLocale reads system-wide locale files on Linux when the current shell
// session (e.g. SSH or container) has LANG=C.UTF-8 or unset.
func detectOSLocale() string {
	for _, path := range []string{"/etc/locale.conf", "/etc/default/locale"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			for _, key := range []string{"LC_ALL=", "LC_MESSAGES=", "LANG="} {
				if strings.HasPrefix(line, key) {
					return strings.Trim(strings.TrimPrefix(line, key), `"' `)
				}
			}
		}
	}
	return ""
}
