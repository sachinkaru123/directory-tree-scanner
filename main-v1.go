package main

import (
	"fmt"
	"os"
	"path/filepath"
)
var root string
var needSize bool
func inputPath(){
	fmt.Println("Enter Your Directory:")
	fmt.Scanln(&root)

	fmt.Println("You Entered:", root)

	fmt.Println("Do you need file sizes? (yes/no)")
	var response string
	fmt.Scanln(&response)
	needSize = (response == "yes")
}

func main() {
	inputPath()
	needSize = false
	fmt.Println("Scanning:", root)
	printTree(root, "", needSize)
}

func printTree(path string, indent string, needSize bool) {
	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(indent, "Error reading:", path, "-", err)
		fmt.Println("Enter Path Again:")
		fmt.Println("")
		main()
	}

	for i, entry := range entries {
		isLast := i == len(entries)-1

		// Tree branch symbol ├── or └──
		prefix := "├── "
		nextIndent := indent + "│   "
		if isLast {
			prefix = "└── "
			nextIndent = indent + "    "
		}

		fullPath := filepath.Join(path, entry.Name())

		if entry.IsDir() {
			fmt.Printf("%s%s📁 %s\n", indent, prefix, entry.Name())
			printTree(fullPath, nextIndent, needSize) // recursive call
		} else {
			fmt.Printf("%s%s📄 %s\n", indent, prefix, entry.Name())
		}
	}
}
