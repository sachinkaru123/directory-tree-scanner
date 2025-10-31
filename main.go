package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"github.com/common-nighthawk/go-figure"
)

var (
	root     string
	needSize bool
	output   strings.Builder
)

func inputPath() {
	reader := bufio.NewReader(os.Stdin)

	// figure.NewFigure("Directory Scanner", "doom" , true).Print()
	figure.NewFigure("Directory Scanner", "mini", true).Print()
	
	fmt.Println("Enter Your Directory Path:")
	input, _ := reader.ReadString('\n')
	root = strings.TrimSpace(input)

	if _, err := os.Stat(root); os.IsNotExist(err) {
		fmt.Println("❌ Path does not exist. Try again.\n")
		inputPath()
		return
	}

	fmt.Println("Do you need file sizes? (yes/no)")
	resp, _ := reader.ReadString('\n')
	needSize = strings.TrimSpace(strings.ToLower(resp)) == "yes"
}

func main() {
	inputPath()
	fmt.Println("Scanning:", root)
	fmt.Println("--------------------------------")

	output.WriteString(fmt.Sprintf("Directory Tree for: %s\n\n", root))
	printTree(root, "", needSize)

	fmt.Println(output.String())

	fmt.Println("--------------------------------")
	fmt.Println("Do you want to save this directory map as a text file? (yes/no)")
	reader := bufio.NewReader(os.Stdin)
	saveResp, _ := reader.ReadString('\n')
	if strings.TrimSpace(strings.ToLower(saveResp)) == "yes" {
		saveToFile()
	}
}

func printTree(path string, indent string, showSize bool) {
	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(indent, "Error reading:", path, "-", err)
		return
	}

	for i, entry := range entries {
		isLast := i == len(entries)-1
		prefix := "├── "
		nextIndent := indent + "│   "
		if isLast {
			prefix = "└── "
			nextIndent = indent + "    "
		}

		fullPath := filepath.Join(path, entry.Name())

		if entry.IsDir() {
			line := fmt.Sprintf("%s%s📁 %s\n", indent, prefix, entry.Name())
			fmt.Print(line)
			output.WriteString(line)
			printTree(fullPath, nextIndent, showSize)
		} else {
			sizeStr := ""
			if showSize {
				info, err := entry.Info()
				if err == nil {
					sizeStr = fmt.Sprintf(" (%s)", formatSize(info.Size()))
				}
			}
			line := fmt.Sprintf("%s%s📄 %s%s\n", indent, prefix, entry.Name(), sizeStr)
			fmt.Print(line)
			output.WriteString(line)
		}
	}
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

// saveToFile writes the output to a .txt document
func saveToFile() {
	fileName := "directory_map.txt"
	err := os.WriteFile(filepath.Join(root, fileName), []byte(output.String()), 0644)
	if err != nil {
		fmt.Println("❌ Error saving file:", err)
		return
	}
	fmt.Printf("✅ Directory map saved successfully as: %s\n", filepath.Join(root, fileName))
}

//Sachin Karunarathna