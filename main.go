package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Define flags
	useCLI := flag.Bool("cli", false, "Use CLI mode instead of GUI")
	help := flag.Bool("help", false, "Show help")

	flag.Parse()

	if *help {
		fmt.Println("Directory Tree Scanner")
		fmt.Println("Usage:")
		fmt.Println("  scanner [flags]")
		fmt.Println("")
		fmt.Println("Flags:")
		flag.PrintDefaults()
		return
	}

	if *useCLI {
		// Verify runCLI exists (it is in cli.go)
		runCLI()
	} else {
		// Default to GUI (in gui.go)
		// Set env var to ensure Fyne works correctly if needed, though usually automatic
		os.Setenv("FYNE_THEME", "dark") // Optional preference
		runGUI()
	}
}
