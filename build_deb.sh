#!/bin/bash
set -e

APP_NAME="directory-tree-scanner"
VERSION="1.0.0"
ARCH="amd64"
MAINTAINER="Sachin <sachin@example.com>"
DESCRIPTION="A directory tree scanner application with GUI and CLI modes."
ICON_PATH="icons/icon.png"

echo "Building $APP_NAME version $VERSION for $ARCH..."

# 1. Create build directory structure
BUILD_DIR="build/deb/$APP_NAME"
mkdir -p "$BUILD_DIR/DEBIAN"
mkdir -p "$BUILD_DIR/usr/local/bin"
mkdir -p "$BUILD_DIR/usr/share/applications"
mkdir -p "$BUILD_DIR/usr/share/pixmaps"

# 2. Compile the application
# We use standard go build instead of fyne package because we are placing files manually
# But we need CGO_ENABLED=1 for Fyne
export CGO_ENABLED=1
export GOARCH=amd64
go build -o "$BUILD_DIR/usr/local/bin/$APP_NAME" .

# 3. Copy Icon
cp "$ICON_PATH" "$BUILD_DIR/usr/share/pixmaps/$APP_NAME.png"

# 4. Create .desktop file
cat > "$BUILD_DIR/usr/share/applications/$APP_NAME.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Directory Tree Scanner
Comment=$DESCRIPTION
Exec=/usr/local/bin/$APP_NAME
Icon=$APP_NAME
Terminal=false
Categories=Utility;
EOF

# 5. Create control file
SIZE=$(du -s "$BUILD_DIR/usr" | cut -f1)

cat > "$BUILD_DIR/DEBIAN/control" <<EOF
Package: $APP_NAME
Version: $VERSION
Section: utils
Priority: optional
Architecture: $ARCH
Maintainer: $MAINTAINER
Description: $DESCRIPTION
Installed-Size: $SIZE
EOF

# 6. Build .deb package
mkdir -p dist
dpkg-deb --build "$BUILD_DIR" "dist/${APP_NAME}_${VERSION}_${ARCH}.deb"

echo "Package created at dist/${APP_NAME}_${VERSION}_${ARCH}.deb"
