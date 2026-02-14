package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GetDirectoryTree returns the directory tree as a string.
func GetDirectoryTree(root string, needSize bool, excludes []string, maxDepth int) (string, error) {
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Directory Tree for: %s\n\n", root))

	err := scanDir(root, "", needSize, &output, 0, maxDepth, excludes)
	if err != nil {
		return "", err
	}
	return output.String(), nil
}

func scanDir(path string, indent string, showSize bool, output *strings.Builder, currentDepth int, maxDepth int, excludes []string) error {
	// Check max depth (-1 or 0 means unlimited, but let's say 0 is unlimited for simplicity if user enters nothing,
	// actually standard is usually -1 for unlimited, or 0 being just root.
	// Let's assume input 0 = unlimited for now from UI? Or handle in UI.
	// Let's implement: MaxDepth > 0 means limit.
	if maxDepth > 0 && currentDepth >= maxDepth {
		return nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		output.WriteString(fmt.Sprintf("%s Error reading: %s - %v\n", indent, path, err))
		return nil // Continue scanning other parts even if one fails
	}

	for i, entry := range entries {
		// Check excludes
		if isExcluded(entry.Name(), excludes) {
			continue
		}

		isLast := i == len(entries)-1
		prefix := "├── "
		nextIndent := indent + "│   "
		if isLast {
			prefix = "└── "
			nextIndent = indent + "    "
		}

		if entry.IsDir() {
			line := fmt.Sprintf("%s%s📁 %s\n", indent, prefix, entry.Name())
			output.WriteString(line)
			fullPath := filepath.Join(path, entry.Name())
			scanDir(fullPath, nextIndent, showSize, output, currentDepth+1, maxDepth, excludes)
		} else {
			sizeStr := ""
			if showSize {
				info, err := entry.Info()
				if err == nil {
					sizeStr = fmt.Sprintf(" (%s)", formatSize(info.Size()))
				}
			}
			line := fmt.Sprintf("%s%s📄 %s%s\n", indent, prefix, entry.Name(), sizeStr)
			output.WriteString(line)
		}
	}
	return nil
}

func isExcluded(name string, excludes []string) bool {
	for _, ex := range excludes {
		if ex == name {
			return true
		}
	}
	return false
}

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
