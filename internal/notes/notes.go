package notes

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const vaultRelPath = "vaults/Abraxas/personal"

func vaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home dir: %w", err)
	}
	return filepath.Join(home, vaultRelPath), nil
}

// Today prints the path to today's daily note, creating it if missing.
func Today() (string, error) {
	vault, err := vaultPath()
	if err != nil {
		return "", err
	}

	today := time.Now().Format("2006-01-02")
	dailyDir := filepath.Join(vault, "dailies")
	notePath := filepath.Join(dailyDir, today+".md")

	if _, err := os.Stat(notePath); os.IsNotExist(err) {
		if err := os.MkdirAll(dailyDir, 0755); err != nil {
			return "", fmt.Errorf("creating dailies dir: %w", err)
		}

		content := fmt.Sprintf(`---
id: %s
aliases: []
tags:
  - daily-notes
---

# %s

## Inbox

## Notes

## Tasks
`, today, today)

		if err := os.WriteFile(notePath, []byte(content), 0644); err != nil {
			return "", fmt.Errorf("creating daily note: %w", err)
		}
		return fmt.Sprintf("Created: %s", notePath), nil
	}

	return notePath, nil
}

// New creates a new note in the specified area.
func New(title, area string, tags []string) (string, error) {
	vault, err := vaultPath()
	if err != nil {
		return "", err
	}

	// Map area flag to subdirectory
	subdir := "notes" // default
	switch area {
	case "area", "areas":
		subdir = "areas"
	case "inbox":
		subdir = "inbox"
	case "project", "projects":
		subdir = "projects"
	case "notes", "":
		subdir = "notes"
	}

	dir := filepath.Join(vault, subdir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("creating directory: %w", err)
	}

	slug := slugify(title)
	notePath := filepath.Join(dir, slug+".md")

	// Build tags YAML
	var tagLines string
	if len(tags) > 0 {
		var sb strings.Builder
		sb.WriteString("tags:\n")
		for _, t := range tags {
			sb.WriteString(fmt.Sprintf("  - %s\n", t))
		}
		tagLines = sb.String()
	} else {
		tagLines = "tags: []\n"
	}

	content := fmt.Sprintf(`---
id: %s
aliases: []
%s---

# %s
`, slug, tagLines, title)

	if err := os.WriteFile(notePath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("creating note: %w", err)
	}
	return fmt.Sprintf("Created: %s", notePath), nil
}

// List lists .md files in a vault subdirectory.
func List(subdir string) (string, error) {
	vault, err := vaultPath()
	if err != nil {
		return "", err
	}

	if subdir == "" {
		subdir = "notes"
	}

	dir := filepath.Join(vault, subdir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("reading directory %q: %w", subdir, err)
	}

	var sb strings.Builder
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".md") {
			sb.WriteString(e.Name())
			sb.WriteString("\n")
		}
	}

	if sb.Len() == 0 {
		return fmt.Sprintf("No .md files in %s/", subdir), nil
	}
	return sb.String(), nil
}

// Find greps for a query across the entire vault.
func Find(query string) (string, error) {
	vault, err := vaultPath()
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	err = filepath.Walk(vault, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if info.IsDir() {
			// Skip hidden directories
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		relPath, _ := filepath.Rel(vault, path)
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), strings.ToLower(query)) {
				sb.WriteString(fmt.Sprintf("%s:%d: %s\n", relPath, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("searching vault: %w", err)
	}

	if sb.Len() == 0 {
		return fmt.Sprintf("No matches for %q", query), nil
	}
	return sb.String(), nil
}

// Open opens a file in Obsidian.
func Open(title string) (string, error) {
	vault, err := vaultPath()
	if err != nil {
		return "", err
	}

	// Try to find the file
	var found string
	filepath.Walk(vault, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		name := strings.TrimSuffix(info.Name(), ".md")
		if strings.EqualFold(name, title) || strings.EqualFold(slugify(name), slugify(title)) {
			found = path
			return filepath.SkipAll
		}
		return nil
	})

	if found == "" {
		return "", fmt.Errorf("note %q not found in vault", title)
	}

	cmd := exec.Command("open", "-a", "Obsidian", found)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("opening in Obsidian: %w", err)
	}
	return fmt.Sprintf("Opened %s in Obsidian", found), nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	// Keep only alphanumeric and hyphens
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
