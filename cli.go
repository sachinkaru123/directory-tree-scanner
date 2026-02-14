package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/common-nighthawk/go-figure"
)

func inputPath() (string, bool) {
	reader := bufio.NewReader(os.Stdin)

	// figure.NewFigure("Directory Scanner", "doom" , true).Print()
	figure.NewFigure("Directory Scanner", "mini", true).Print()

	var currentRoot string
	for {
		fmt.Println("Enter Your Directory Path:")
		input, _ := reader.ReadString('\n')
		currentRoot = strings.TrimSpace(input)

		if _, err := os.Stat(currentRoot); os.IsNotExist(err) {
			fmt.Println("❌ Path does not exist. Try again.\n")
			continue
		}
		break
	}

	fmt.Println("Do you need file sizes? (yes/no)")
	resp, _ := reader.ReadString('\n')
	needSize := strings.TrimSpace(strings.ToLower(resp)) == "yes"

	return currentRoot, needSize
}

func runCLI() {
	root, needSize := inputPath()
	fmt.Println("Scanning:", root)
	fmt.Println("--------------------------------")

	res, err := GetDirectoryTree(root, needSize, nil, 0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Print(res) // Print to console

	fmt.Println("--------------------------------")
	fmt.Println("Do you want to save this directory map as a text file? (yes/no)")
	reader := bufio.NewReader(os.Stdin)
	saveResp, _ := reader.ReadString('\n')
	if strings.TrimSpace(strings.ToLower(saveResp)) == "yes" {
		saveToFile(root, res)
	}
}

// saveToFile writes the output to a .txt document
func saveToFile(root, content string) {
	fileName := "directory_map.txt"
	err := os.WriteFile(filepath.Join(root, fileName), []byte(content), 0644)
	if err != nil {
		fmt.Println("❌ Error saving file:", err)
		return
	}
	fmt.Printf("✅ Directory map saved successfully as: %s\n", filepath.Join(root, fileName))
}

//Sachin Karunarathna
