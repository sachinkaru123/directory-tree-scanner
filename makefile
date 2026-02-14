APP_NAME := directory-tree-scanner
VERSION := 1.0.0

.PHONY: all run clean deb windows

all: deb

run:
	go run .

deb:
	./build_deb.sh

windows:
	@echo "Building Windows exe..."
	@if ! command -v x86_64-w64-mingw32-gcc > /dev/null; then echo "Error: Windows cross-compiler not found. Please run: sudo apt install mingw-w64"; exit 1; fi
	@if ! command -v fyne > /dev/null && [ ! -f "$$(go env GOPATH)/bin/fyne" ]; then echo "Error: fyne tool not found. Please run: go install fyne.io/fyne/v2/cmd/fyne@latest"; exit 1; fi
	CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows GOARCH=amd64 $$(go env GOPATH)/bin/fyne package -os windows -icon icons/icon.png -name "$(APP_NAME)" --metadata CompanyName="Sachin" --metadata FileDescription="Directory Tree Scanner Application"

clean:
	rm -rf build dist $(APP_NAME).exe
