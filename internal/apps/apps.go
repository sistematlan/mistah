package apps

import (
	"time"

	"github.com/sistematlan/mistah/internal/i18n"
)

type App struct {
	Name         string
	Path         string
	Bytes        int64
	LastUsed     time.Time
	NeverUsed    bool
	DaysSinceUse int
}

func (a App) LastUsedLabel() string {
	if a.NeverUsed {
		return i18n.T("ui.never-used")
	}
	if a.DaysSinceUse == 0 {
		return i18n.T("ui.today")
	}
	if a.DaysSinceUse < 30 {
		return i18n.T("ui.days-ago", a.DaysSinceUse)
	}
	return a.LastUsed.Format("2006-01-02")
}
