package apps

import "github.com/sistematlan/mistah/internal/item"

// AssociatedData groups user-space caches and support/config directories
// belonging to an installed application so users can either clear its caches
// safely or wipe its leftover user data (AppCleaner style).
type AssociatedData struct {
	BundleID string
	Items    []item.Item
}

func (ad AssociatedData) SafeItems() []item.Item {
	var out []item.Item
	for _, it := range ad.Items {
		if it.Risk == item.RiskSafe {
			out = append(out, it)
		}
	}
	return out
}

func (ad AssociatedData) TotalBytes() int64 {
	return item.TotalBytes(ad.Items)
}

func (ad AssociatedData) SafeBytes() int64 {
	return item.TotalBytes(ad.SafeItems())
}

// FindAssociated inspects known per-user cache, log, state, container, and
// application-support locations for the given app. Never returns the .app
// binary itself or protected system/iCloud/Keychain paths.
func FindAssociated(a App) AssociatedData {
	return findAssociatedPlatform(a)
}
