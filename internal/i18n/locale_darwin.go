//go:build darwin

package i18n

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func runDefaultsRead(key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "defaults", "read", "-g", key).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// detectOSLocale queries macOS user preferences when terminal $LANG is unset
// or generic ("C.UTF-8", "UTF-8"). Checks AppleLanguages first (UI language),
// then AppleLocale, bounded by a short timeout so restricted environments never stall.
func detectOSLocale() string {
	if out, err := runDefaultsRead("AppleLanguages"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			s := strings.TrimSpace(line)
			s = strings.Trim(s, `(),;"' `)
			if s != "" {
				return s
			}
		}
	}
	if out, err := runDefaultsRead("AppleLocale"); err == nil {
		return strings.TrimSpace(out)
	}
	return ""
}
