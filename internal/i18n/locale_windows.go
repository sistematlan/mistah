//go:build windows

package i18n

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procGetUserDefaultLocaleName = kernel32.NewProc("GetUserDefaultLocaleName")
)

// detectOSLocale queries Win32 GetUserDefaultLocaleName (e.g. "es-MX", "en-US")
// because Windows cmd.exe and PowerShell do not populate POSIX $LANG/$LC_ALL.
func detectOSLocale() string {
	// LOCALE_NAME_MAX_LENGTH = 85 UTF-16 code units
	buf := make([]uint16, 85)
	ret, _, _ := procGetUserDefaultLocaleName.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if ret == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}
