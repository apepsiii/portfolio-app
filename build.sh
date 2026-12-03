#!/bin/bash

# build.sh - Build NIBA Portfolio binary
# Usage: ./build.sh [platform]
# Platforms: linux, windows, darwin (default: linux)

set -e

PLATFORM="${1:-linux}"
ARCH="${2:-amd64}"
OUTPUT="portfolio"
STATIC_DIR="./static"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}═══════════════════════════════════════════════════${NC}"
echo -e "${GREEN}  NIBA Portfolio - Build Script${NC}"
echo -e "${GREEN}═══════════════════════════════════════════════════${NC}"
echo ""

# Set output extension
if [ "$PLATFORM" == "windows" ]; then
    OUTPUT="${OUTPUT}.exe"
fi

echo -e "${YELLOW}Platform:${NC}    $PLATFORM/$ARCH"
echo -e "${YELLOW}Output:${NC}      $OUTPUT"
echo ""

# Check if static directory exists
if [ ! -d "$STATIC_DIR" ]; then
    echo -e "${RED}✗ Error: static directory not found at $STATIC_DIR${NC}"
    exit 1
fi

# Clean previous builds
echo -e "${YELLOW}Cleaning previous builds...${NC}"
rm -rf dist/
mkdir -p dist/

echo -e "${YELLOW}Building...${NC}"

# Build command
if [ "$PLATFORM" == "linux" ]; then
    GOOS=linux GOARCH=$ARCH go build -ldflags="-s -w" -o "dist/${OUTPUT}" .
elif [ "$PLATFORM" == "darwin" ]; then
    GOOS=darwin GOARCH=$ARCH go build -ldflags="-s -w" -o "dist/${OUTPUT}" .
elif [ "$PLATFORM" == "windows" ]; then
    GOOS=windows GOARCH=$ARCH go build -ldflags="-s -w" -o "dist/${OUTPUT}" .
else
    echo -e "${RED}✗ Unknown platform: $PLATFORM${NC}"
    exit 1
fi

if [ $? -eq 0 ]; then
    echo ""
    echo -e "${GREEN}✓ Build successful!${NC}"
    echo ""
    echo -e "${GREEN}═══════════════════════════════════════════════════${NC}"
    echo -e "${GREEN}  Output: dist/${OUTPUT}${NC}"
    echo -e "${GREEN}═══════════════════════════════════════════════════${NC}"

    # Show file size
    SIZE=$(du -h "dist/${OUTPUT}" | cut -f1)
    echo -e "${YELLOW}Size:${NC} $SIZE"
    echo ""

    # Instructions
    echo -e "${YELLOW}Next steps:${NC}"
    echo ""
    if [ "$PLATFORM" == "linux" ]; then
        echo "  1. Upload to server:"
        echo "     scp dist/${OUTPUT} user@server:/opt/portfolio-app/"
        echo ""
        echo "  2. SSH to server and run:"
        echo "     cd /opt/portfolio-app"
        echo "     chmod +x ${OUTPUT}"
        echo "     sudo ./${OUTPUT}"
    elif [ "$PLATFORM" == "windows" ]; then
        echo "  1. Run locally:"
        echo "     ./${OUTPUT}"
    fi
    echo ""
else
    echo ""
    echo -e "${RED}✗ Build failed!${NC}"
    exit 1
fi
