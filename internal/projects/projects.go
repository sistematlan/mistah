package projects

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/item"
)

// regenerableArtifactRule defines a build/dependency directory inside a project
// that can be safely recreated (e.g. `npm install`, `cargo build`) when accompanied
// by its manifest file.
type regenerableArtifactRule struct {
	dirName  string
	manifest string // optional required sibling file to prove it's regenerable
	hint     string
}

var artifactRules = []regenerableArtifactRule{
	{dirName: "node_modules", manifest: "package.json", hint: "npm/pnpm/yarn install"},
	{dirName: "target", manifest: "Cargo.toml", hint: "cargo build"},
	{dirName: ".next", manifest: "package.json", hint: "next build"},
	{dirName: ".astro", manifest: "package.json", hint: "astro build"},
	{dirName: ".nuxt", manifest: "package.json", hint: "nuxt build"},
	{dirName: ".venv", manifest: "", hint: "python -m venv / uv sync"},
	{dirName: "vendor", manifest: "composer.json", hint: "composer install"},
}

// minStaleArtifactBytes filters out tiny artifact folders during inventory scans
// so the wizard only prompts for meaningful space savings (20 MiB default).
var minStaleArtifactBytes int64 = 20 * 1024 * 1024

// candidateWorkspaceNames lists common developer project roots in priority order.
var candidateWorkspaceNames = []string{
	"sourcecode",
	"Projects",
	"projects",
	"Developer",
	"Code",
	"code",
	"repos",
	"workspace",
	"src",
}

// ResolveDefaultRoot returns the first existing workspace folder under home,
// falling back to home/Projects (or "." if home is empty).
func ResolveDefaultRoot(home string) string {
	for _, dir := range DiscoverWorkspaceRoots(home) {
		return dir
	}
	if home != "" {
		return filepath.Join(home, "Projects")
	}
	return "."
}

// DiscoverWorkspaceRoots finds existing developer workspace directories under home.
func DiscoverWorkspaceRoots(home string) []string {
	if home == "" {
		return nil
	}
	var found []string
	seen := map[string]bool{}
	for _, name := range candidateWorkspaceNames {
		p := filepath.Join(home, name)
		info, err := os.Stat(p)
		if err != nil || !info.IsDir() {
			continue
		}
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		found = append(found, p)
	}
	return found
}

type Project struct {
	Name          string    `json:"name"`
	Path          string    `json:"path"`
	Bytes         int64     `json:"bytes"`
	ArtifactBytes int64     `json:"artifact_bytes"`
	HasGit        bool      `json:"has_git"`
	Remote        string    `json:"remote,omitempty"`
	LastCommit    time.Time `json:"last_commit,omitempty"`
	NoCommits     bool      `json:"no_commits,omitempty"`
}

func (p Project) HasGitStr() string {
	if p.HasGit {
		return i18n.T("projects.yes")
	}
	return i18n.T("projects.no")
}

func (p Project) LastCommitLabel() string {
	if !p.HasGit || p.NoCommits {
		return "—"
	}
	days := int(time.Since(p.LastCommit).Hours() / 24)
	if days == 0 {
		return i18n.T("ui.today")
	}
	if days < 365 {
		return p.LastCommit.Format("2006-01-02")
	}
	return p.LastCommit.Format("2006-01-02") + " ⚠"
}

func (p Project) ShortRemote() string {
	if p.Remote == "" {
		return "—"
	}
	r := p.Remote
	r = strings.TrimPrefix(r, "https://")
	r = strings.TrimPrefix(r, "git@")
	r = strings.ReplaceAll(r, ":", "/")
	if len(r) > 30 {
		return r[:27] + "..."
	}
	return r
}

func Scan(root string) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var dirs []os.DirEntry
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, e)
		}
	}

	list := make([]Project, len(dirs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	for i, e := range dirs {
		wg.Add(1)
		go func(idx int, entry os.DirEntry) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			path := filepath.Join(root, entry.Name())
			bytes, _ := disk.DirSize(path)
			artBytes := measureProjectArtifacts(path)

			p := Project{
				Name:          entry.Name(),
				Path:          path,
				Bytes:         bytes,
				ArtifactBytes: artBytes,
			}

			gitDir := filepath.Join(path, ".git")
			if _, err := os.Stat(gitDir); err == nil {
				p.HasGit = true
				p.Remote = gitRemote(path)
				p.LastCommit, p.NoCommits = lastCommit(path)
			}
			list[idx] = p
		}(i, e)
	}
	wg.Wait()

	sort.Slice(list, func(i, j int) bool { return list[i].Bytes > list[j].Bytes })
	return list, nil
}

func measureProjectArtifacts(projectPath string) int64 {
	var total int64
	for _, rule := range artifactRules {
		if rule.manifest != "" {
			if _, err := os.Stat(filepath.Join(projectPath, rule.manifest)); err != nil {
				continue
			}
		}
		artPath := filepath.Join(projectPath, rule.dirName)
		if info, err := os.Lstat(artPath); err == nil && info.IsDir() {
			sz, _ := disk.DirSize(artPath)
			total += sz
		}
	}
	return total
}

// ScanStaleArtifacts finds regenerable build/dependency folders (node_modules,
// target, .next, .astro, .venv, composer vendor) inside projects that have had
// no git commits (or directory modifications) for at least minInactiveDays.
//
// Fast-path design: checks O(1) directory existence BEFORE running git or
// walking disk trees, keeping idle overhead near zero on large workspaces.
func ScanStaleArtifacts(home string, minInactiveDays int) []item.Item {
	return ScanStaleArtifactsInRoots(DiscoverWorkspaceRoots(home), minInactiveDays)
}

func ScanStaleArtifactsInRoots(roots []string, minInactiveDays int) []item.Item {
	if minInactiveDays <= 0 {
		minInactiveDays = 45
	}
	cutoff := time.Now().Add(-time.Duration(minInactiveDays) * 24 * time.Hour)

	type candidate struct {
		projectName string
		projectPath string
		artDir      string
		artPath     string
		hint        string
	}
	var candidates []candidate

	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			projPath := filepath.Join(root, e.Name())
			for _, rule := range artifactRules {
				artPath := filepath.Join(projPath, rule.dirName)
				fi, err := os.Lstat(artPath)
				if err != nil || !fi.IsDir() {
					continue
				}
				if rule.manifest != "" {
					if _, err := os.Stat(filepath.Join(projPath, rule.manifest)); err != nil {
						continue
					}
				}
				candidates = append(candidates, candidate{
					projectName: e.Name(),
					projectPath: projPath,
					artDir:      rule.dirName,
					artPath:     artPath,
					hint:        rule.hint,
				})
			}
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// Cache project last-activity timestamp per projectPath so repos with
	// multiple artifact folders (e.g. node_modules + .next) run git once.
	activityCache := make(map[string]time.Time)
	var activityMu sync.Mutex

	projectLastActive := func(projPath string) time.Time {
		activityMu.Lock()
		if t, ok := activityCache[projPath]; ok {
			activityMu.Unlock()
			return t
		}
		activityMu.Unlock()

		var activeAt time.Time
		if _, err := os.Stat(filepath.Join(projPath, ".git")); err == nil {
			if t, noCommits := lastCommit(projPath); !noCommits {
				activeAt = t
			}
		}
		if activeAt.IsZero() {
			if fi, err := os.Stat(projPath); err == nil {
				activeAt = fi.ModTime()
			}
		}

		activityMu.Lock()
		activityCache[projPath] = activeAt
		activityMu.Unlock()
		return activeAt
	}

	var mu sync.Mutex
	var items []item.Item
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	for _, cand := range candidates {
		wg.Add(1)
		go func(c candidate) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			lastActive := projectLastActive(c.projectPath)
			if !lastActive.IsZero() && lastActive.After(cutoff) {
				return // Active project — leave its dependencies alone!
			}

			sz, _ := disk.DirSize(c.artPath)
			if sz < minStaleArtifactBytes {
				return
			}

			daysInactive := int(time.Since(lastActive).Hours() / 24)
			if lastActive.IsZero() {
				daysInactive = minInactiveDays
			}

			mu.Lock()
			items = append(items, item.Item{
				Name:       fmt.Sprintf("%s/%s", c.projectName, c.artDir),
				Tool:       "project-artifacts",
				Path:       c.artPath,
				Bytes:      sz,
				Category:   item.CategoryCache,
				Risk:       item.RiskAskBefore,
				Detail:     fmt.Sprintf("inactive %dd; regenerable via %s", daysInactive, c.hint),
				DetailKey:  "dev.project-artifact.detail",
				DetailArgs: []any{daysInactive, c.hint},
			})
			mu.Unlock()
		}(cand)
	}
	wg.Wait()

	sort.Slice(items, func(i, j int) bool { return items[i].Bytes > items[j].Bytes })
	return items
}

func gitRemote(path string) string {
	out, err := exec.Command("git", "-C", path, "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func lastCommit(path string) (time.Time, bool) {
	out, err := exec.Command("git", "-C", path, "log", "-1", "--format=%aI").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		return time.Time{}, true
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
	if err != nil {
		return time.Time{}, true
	}
	return t, false
}
