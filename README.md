# 🌳 Directory Tree Scanner

A lightweight and interactive **Go CLI tool** that scans directories recursively and displays a beautifully formatted **tree structure** of all folders and files — with optional file sizes and export to text.

---

## 🧭 Overview

`Directory Tree Scanner` helps you visualize your entire filesystem structure directly from the terminal.  
It can show **file sizes**, **include hidden files**, and even **save the output as a text document** for documentation or sharing.

Perfect for developers who want to quickly inspect project layouts, generate structure maps, or clean up folder hierarchies.

---

## 🚀 Features

- 🗂️ **Recursive Scanning** – Automatically explores all folders and subfolders.  
- 📏 **Optional File Sizes** – Displays human-readable file sizes (B, KB, MB, GB).  
- 👀 **Supports Hidden Files** – Optionally include or exclude hidden files/folders.  
- 🧹 **.git Folder Cleaner (optional)** – Can remove `.git` directories if desired.  
- 💾 **Export Results** – Save the tree map as a `.txt` file.  
- ⚙️ **Cross-Platform** – Works on Linux, macOS, and Windows.  
- 🧠 **Simple, Fast, and Written in Go!**

---

## 🧰 Tech Stack

| Component | Description |
|------------|-------------|
| **Language** | Go (Golang) |
| **Packages** | `os`, `filepath`, `bufio`, `strings`, `fmt` |

---

## 📦 Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/sachinkaru123/directory-tree-scanner.git
   cd directory-tree-scanner

   * you can run directly with go run main.go

2. make build or you can directly
   * you must have go installed to your system:  go version go1.22.2
   * also you can install make package if using make

   make run
