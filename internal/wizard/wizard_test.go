package wizard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sistematlan/mistah/internal/item"
)

func fixtureInventory() Inventory {
	return Inventory{
		Caches: []item.Item{
			{Name: "npm", Tool: "npm", Path: "/x/npm", Bytes: 100, Risk: item.RiskSafe, Category: item.CategoryCache},
			{Name: "brew", Tool: "brew", Path: "/x/brew", Bytes: 200, Risk: item.RiskSafe, Category: item.CategoryCache},
			{Name: "xcode-derived", Tool: "xcode", Path: "/x/derived", Bytes: 400, Risk: item.RiskSafe, Category: item.CategoryCache},
			{Name: "xcode-archives", Tool: "xcode", Path: "/x/archives", Bytes: 900, Risk: item.RiskAskBefore, Category: item.CategoryCache},
			{Name: "docker", Tool: "docker", Path: "", Bytes: 1000, Risk: item.RiskSafe, Category: item.CategoryCache},
			{Name: "jb-old", Tool: "jetbrains", Path: "/x/jb", Bytes: 500, Risk: item.RiskAskBefore, Category: item.CategoryCache},
		},
		Orphans: []item.Item{
			{Name: "wpp-media", Path: "/x/wpp", Bytes: 800, Risk: item.RiskAskBefore, Category: item.CategoryOrphan},
			{Name: "docker-leftover", Path: "/x/docker-old", Bytes: 35000, Risk: item.RiskAskBefore, Category: item.CategoryOrphan},
		},
		Downloads: []item.Item{
			{Name: "old.sql", Path: "/x/old.sql", Bytes: 70, Risk: item.RiskAskBefore, Category: item.CategoryDownload},
			{Name: "App.dmg", Path: "/x/App.dmg", Bytes: 80, Risk: item.RiskSafe, Category: item.CategoryDownload},
		},
		System: []item.Item{
			{Name: "Spotify", Tool: "com.spotify.client", Path: "/x/spotify", Bytes: 300, Risk: item.RiskSafe, Category: item.CategorySystem},
			{Name: "TM Snapshots", Tool: "tm-snapshots", Path: "tmutil", Bytes: 0, Risk: item.RiskSafe, Category: item.CategorySystem},
			{Name: "Logs", Tool: "logs", Path: "/x/logs", Bytes: 150, Risk: item.RiskSafe, Category: item.CategorySystem},
			{Name: "Trash", Tool: "trash", Path: "/x/trash", Bytes: 600, Risk: item.RiskAskBefore, Category: item.CategorySystem},
		},
		Device: []item.Item{
			{Name: "ios-backup", Path: "/x/backup", Bytes: 9000, Risk: item.RiskAskBefore, Category: item.CategoryDevice},
			{Name: "ipsw", Path: "/x/firmware.ipsw", Bytes: 4000, Risk: item.RiskSafe, Category: item.CategoryDevice},
		},
		DevAdvanced: []item.Item{
			{Name: "old-sim", Path: "/x/sim", Bytes: 2000, Risk: item.RiskAskBefore, Category: item.CategoryCache},
		},
	}
}

func names(items []item.Item) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it.Name] = true
	}
	return m
}

func TestPlanFor_Light(t *testing.T) {
	inv := fixtureInventory()
	safe, review := PlanForSplit(LevelLight, inv)

	// safe: Spotify + npm + brew = 3 (TM snapshots, logs, xcode, docker deferred to Standard)
	if len(safe) != 3 {
		t.Fatalf("Light safe should yield 3 items, got %d: %v", len(safe), names(safe))
	}
	if len(review) != 1 || review[0].Name != "Trash" {
		t.Fatalf("Light review should be [Trash], got %v", names(review))
	}
	for _, it := range safe {
		if it.Risk != item.RiskSafe {
			t.Errorf("Light safe included non-safe item: %s", it.Name)
		}
		if it.Path == "" {
			t.Errorf("Light safe included path-less item: %s", it.Name)
		}
	}
}

func TestPlanFor_StandardNeverAutoDeletesRiskAskBefore(t *testing.T) {
	inv := fixtureInventory()
	safe, review := PlanForSplit(LevelStandard, inv)

	safeSet := names(safe)
	reviewSet := names(review)

	// Safe at Standard: Spotify, TM Snapshots, Logs, npm, brew, xcode-derived, docker
	for _, want := range []string{"Spotify", "TM Snapshots", "Logs", "npm", "brew", "xcode-derived", "docker"} {
		if !safeSet[want] {
			t.Errorf("Standard safe missing %q; got %v", want, safeSet)
		}
	}

	// RiskAskBefore items from Caches (jb-old, xcode-archives) MUST be routed to review!
	for _, wantReview := range []string{"Trash", "jb-old", "xcode-archives"} {
		if !reviewSet[wantReview] {
			t.Errorf("Standard review missing %q; got %v", wantReview, reviewSet)
		}
		if safeSet[wantReview] {
			t.Errorf("Standard safe leaked RiskAskBefore item %q!", wantReview)
		}
	}

	for _, it := range safe {
		if it.Risk != item.RiskSafe {
			t.Errorf("Standard safe leaked non-RiskSafe item %q", it.Name)
		}
	}
}

func TestPlanFor_DeepNeverAutoDeletesRiskAskBefore(t *testing.T) {
	inv := fixtureInventory()
	safe, review := PlanForSplit(LevelDeep, inv)

	safeNames := names(safe)
	reviewNames := names(review)

	for _, want := range []string{"Spotify", "TM Snapshots", "Logs", "npm", "brew", "xcode-derived", "docker", "App.dmg", "ipsw"} {
		if !safeNames[want] {
			t.Errorf("Deep safe missing %q; got %v", want, safeNames)
		}
	}
	for _, want := range []string{"Trash", "jb-old", "xcode-archives", "wpp-media", "docker-leftover", "old.sql", "ios-backup", "old-sim"} {
		if !reviewNames[want] {
			t.Errorf("Deep review missing %q; got %v", want, reviewNames)
		}
	}

	for _, it := range safe {
		if it.Risk != item.RiskSafe {
			t.Fatalf("Deep safe MUST NEVER contain non-RiskSafe item, found %q (%v)", it.Name, it.Risk)
		}
	}
}

func TestComputeTotals(t *testing.T) {
	inv := fixtureInventory()
	tot := ComputeTotals(inv)

	if tot.Light > tot.Standard {
		t.Errorf("Light (%d) should not exceed Standard (%d)", tot.Light, tot.Standard)
	}
	if tot.Standard > tot.Deep {
		t.Errorf("Standard (%d) should not exceed Deep (%d)", tot.Standard, tot.Deep)
	}

	if got := item.TotalBytes(PlanFor(LevelLight, inv)); tot.Light != got {
		t.Errorf("Light total = %d, PlanFor sum = %d", tot.Light, got)
	}
	if got := item.TotalBytes(PlanFor(LevelDeep, inv)); tot.Deep != got {
		t.Errorf("Deep total = %d, PlanFor sum = %d", tot.Deep, got)
	}
}

func TestPlanFor_UnknownLevel(t *testing.T) {
	inv := fixtureInventory()
	plan := PlanFor(Level(99), inv)
	if plan != nil {
		t.Errorf("unknown level should yield nil, got %d items", len(plan))
	}
}

func TestLevel_String(t *testing.T) {
	cases := map[Level]string{
		LevelLight:    "light",
		LevelStandard: "standard",
		LevelDeep:     "deep",
		Level(99):     "unknown",
	}
	for l, want := range cases {
		if got := l.String(); got != want {
			t.Errorf("Level(%d).String() = %q, want %q", l, got, want)
		}
	}
}

func TestPlanForSplit_Conservation(t *testing.T) {
	inv := fixtureInventory()
	for _, lvl := range []Level{LevelLight, LevelStandard, LevelDeep} {
		safe, review := PlanForSplit(lvl, inv)
		flat := PlanFor(lvl, inv)
		if got, want := len(safe)+len(review), len(flat); got != want {
			t.Errorf("%s: safe+review = %d, PlanFor = %d", lvl, got, want)
		}
	}
}

func TestDedupe_RemovesDuplicatePaths(t *testing.T) {
	in := []item.Item{
		{Name: "a", Path: "/x/a"},
		{Name: "a-dup", Path: "/x/a"},
		{Name: "b", Path: "/x/b"},
		{Name: "docker1", Path: ""},
		{Name: "docker2", Path: ""},
	}
	out := dedupe(in)
	if len(out) != 4 {
		t.Fatalf("expected 4 items after dedupe, got %d: %v", len(out), names(out))
	}
}

func TestWriteCoffeeHintIfEarned(t *testing.T) {
	var small bytes.Buffer
	WriteCoffeeHintIfEarned(&small, 500*1024*1024) // 500 MiB -> silent
	if small.Len() != 0 {
		t.Errorf("expected no coffee hint below 1 GiB, got %q", small.String())
	}

	var large bytes.Buffer
	WriteCoffeeHintIfEarned(&large, CoffeeHintThresholdBytes) // 1 GiB -> discreet link
	if !strings.Contains(large.String(), "buymeacoffee.com/sistematlan") {
		t.Errorf("expected coffee link at >= 1 GiB, got %q", large.String())
	}
}
