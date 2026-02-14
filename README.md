# Directory Tree Scanner

A simple directory scanner built with Golang. It can be run as a CLI tool or a GUI application.

## Prerequisites

To build and run this application on Linux, you need GCC and the requested development headers for Fyne/OpenGL.

Run the following command to install them:

```bash
sudo apt-get install gcc libgl1-mesa-dev xorg-dev
```

## Installation

```bash
# Clone the repo
git clone <repo-url>
cd directory-tree-scanner

# Install dependencies
go mod tidy
```

## Usage

### Run GUI (Default)
```bash
make run
# OR
go run .
```

### Run CLI
```bash
make cli
# OR
go run . -cli
```

### Build Executable
```bash
make build
./scanner
```

### Package Application (Linux)
Creates a standalone executable with icon.
```bash
make package
```
