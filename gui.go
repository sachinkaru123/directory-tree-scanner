package main

import (
	"fmt"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func runGUI() {
	a := app.New()
	w := a.NewWindow("Directory Tree Scanner")
	w.Resize(fyne.NewSize(900, 700))

	pathEntry := widget.NewEntry()
	pathEntry.SetPlaceHolder("Path to directory")

	fileSizeCheck := widget.NewCheck("Show File Sizes", nil)

	// --- Advanced Options ---

	// Max Depth
	maxDepthEntry := widget.NewEntry()
	maxDepthEntry.SetPlaceHolder("0 for unlimited")
	maxDepthEntry.Validator = func(s string) error {
		if s == "" {
			return nil
		}
		_, err := fmt.Sscanf(s, "%d", new(int))
		return err
	}

	// Exclude Categories
	excludeLibraries := widget.NewCheck("Exclude Libraries (node_modules, vendor, .venv)", nil)
	excludeBuild := widget.NewCheck("Exclude Build (dist, build, bin)", nil)
	excludeCache := widget.NewCheck("Exclude Cache (.cache, .next, .vite)", nil)
	excludeLogs := widget.NewCheck("Exclude Logs (logs, storage)", nil)
	excludeSystem := widget.NewCheck("Exclude System (.DS_Store, Thumbs.db)", nil)

	// Default checks? Maybe libraries and system? Let's leave unchecked by default primarily.
	excludeLibraries.Checked = true
	excludeSystem.Checked = true

	excludesContainer := container.NewVBox(
		excludeLibraries,
		excludeBuild,
		excludeCache,
		excludeLogs,
		excludeSystem,
	)

	advancedOptions := widget.NewAccordion(
		widget.NewAccordionItem("More Options", container.NewVBox(
			widget.NewLabel("Max Depth (Levels to scan):"),
			maxDepthEntry,
			widget.NewLabel("Exclude Folders:"),
			excludesContainer,
		)),
	)
	// ------------------------

	// We use RichText for colorful output
	resultText := widget.NewRichText()
	resultText.Wrapping = fyne.TextWrapOff
	resultText.Scroll = container.ScrollBoth // Enable scrolling if needed inside too

	scrollContainer := container.NewScroll(resultText)

	saveBtn := widget.NewButton("Save to File", func() {})
	saveBtn.Disable()

	var currentResult string // Store the plain text result for saving

	scanBtn := widget.NewButton("Scan Directory", func() {
		root := pathEntry.Text
		if root == "" {
			dialog.ShowError(fmt.Errorf("please enter a directory path"), w)
			return
		}

		// Prepare excludes list
		var excludes []string
		if excludeLibraries.Checked {
			excludes = append(excludes, "node_modules", "vendor", ".venv")
		}
		if excludeBuild.Checked {
			excludes = append(excludes, "dist", "build", "bin")
		}
		if excludeCache.Checked {
			excludes = append(excludes, ".cache", ".next", ".vite")
		}
		if excludeLogs.Checked {
			excludes = append(excludes, "logs", "storage")
		}
		if excludeSystem.Checked {
			excludes = append(excludes, ".DS_Store", "Thumbs.db")
		}

		// Parse Max Depth
		maxDepth := 0
		if maxDepthEntry.Text != "" {
			fmt.Sscanf(maxDepthEntry.Text, "%d", &maxDepth)
		}

		// Show loading...
		resultText.Segments = []widget.RichTextSegment{
			&widget.TextSegment{Text: "Scanning... please wait.", Style: widget.RichTextStyle{Inline: true}},
		}
		resultText.Refresh()
		saveBtn.Disable()

		// Run in goroutine to not block UI
		go func() {
			res, err := GetDirectoryTree(root, fileSizeCheck.Checked, excludes, maxDepth)
			if err != nil {
				dialog.ShowError(err, w)
				resultText.Segments = []widget.RichTextSegment{
					&widget.TextSegment{
						Text:  "Error: " + err.Error(),
						Style: widget.RichTextStyle{ColorName: theme.ColorNameError, Inline: true},
					},
				}
				resultText.Refresh()
				return
			}
			currentResult = res

			// Parse and colorize the result
			segments := parseOutputToSegments(res)
			resultText.Segments = segments
			resultText.Refresh()

			saveBtn.Enable()
		}()
	})

	browseBtn := widget.NewButton("Browse", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if uri != nil {
				pathEntry.SetText(uri.Path())
			}
		}, w)
	})

	saveBtn.OnTapped = func() {
		if currentResult == "" {
			return
		}

		dlg := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if writer != nil {
				defer writer.Close()
				_, err := writer.Write([]byte(currentResult))
				if err != nil {
					dialog.ShowError(err, w)
				} else {
					dialog.ShowInformation("Saved", "File saved successfully", w)
				}
			}
		}, w)

		dlg.SetFileName("directory_tree.txt")
		if pathEntry.Text != "" {
			uri := storage.NewFileURI(pathEntry.Text)
			listableURI, err := storage.ListerForURI(uri)
			if err == nil {
				dlg.SetLocation(listableURI)
			}
		}

		dlg.Show()
	}

	// Footer
	u, _ := url.Parse("https://github.com/sachinkaru123")
	link := widget.NewHyperlink("github.com/sachinkaru123", u)
	link.Alignment = fyne.TextAlignCenter

	footer := container.NewCenter(container.NewHBox(
		widget.NewLabel("Developed by :"),
		link,
	))

	// Bottom area (Save button + Footer)
	bottomArea := container.NewVBox(
		saveBtn,
		footer,
	)

	inputContainer := container.NewBorder(
		nil, nil,
		browseBtn,
		nil,
		pathEntry,
	)

	topContainer := container.NewVBox(
		widget.NewLabel("Select Directory:"),
		inputContainer,
		fileSizeCheck,
		advancedOptions, // Add accordion here
		scanBtn,
	)

	content := container.NewBorder(
		topContainer,
		bottomArea,
		nil,
		nil,
		scrollContainer,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

// parseOutputToSegments converts the plain text tree into colorful RichText segments
func parseOutputToSegments(input string) []widget.RichTextSegment {
	var segments []widget.RichTextSegment
	lines := strings.Split(input, "\n")

	for _, line := range lines {
		if line == "" {
			// Even empty lines should be respected
			segments = append(segments, &widget.TextSegment{Text: "\n", Style: widget.RichTextStyle{Inline: true}})
			continue
		}

		// Fallback style
		style := widget.RichTextStyle{
			TextStyle: fyne.TextStyle{Monospace: true},
			Inline:    true,
		}

		// Check if it's a directory
		if idx := strings.Index(line, "📁"); idx != -1 {
			// Directory line
			prefix := line[:idx]  // The tree structure
			content := line[idx:] // The 📁 and name

			// Segment 1: Tree structure (Gray/Dim)
			s1 := &widget.TextSegment{
				Text: prefix,
				Style: widget.RichTextStyle{
					TextStyle: fyne.TextStyle{Monospace: true},
					ColorName: theme.ColorNameDisabled,
					Inline:    true,
				},
			}
			// Segment 2: Directory Name (Primary/Bold)
			s2 := &widget.TextSegment{
				Text: content + "\n",
				Style: widget.RichTextStyle{
					TextStyle: fyne.TextStyle{Monospace: true, Bold: true},
					ColorName: theme.ColorNamePrimary,
					Inline:    true,
				},
			}
			segments = append(segments, s1, s2)
			continue
		}

		// Check if it's a file
		if idx := strings.Index(line, "📄"); idx != -1 {
			// File line
			prefix := line[:idx]
			content := line[idx:]

			s1 := &widget.TextSegment{
				Text: prefix,
				Style: widget.RichTextStyle{
					TextStyle: fyne.TextStyle{Monospace: true},
					ColorName: theme.ColorNameDisabled,
					Inline:    true,
				},
			}
			s2 := &widget.TextSegment{
				Text: content + "\n",
				Style: widget.RichTextStyle{
					TextStyle: fyne.TextStyle{Monospace: true},
					ColorName: theme.ColorNameForeground,
					Inline:    true,
				},
			}
			segments = append(segments, s1, s2)
			continue
		}

		// Fallback for other lines
		seg := &widget.TextSegment{
			Text:  line + "\n",
			Style: style,
		}
		segments = append(segments, seg)
	}

	return segments
}

// Custom widget renderer logic is handled by Fyne internally for RichText
