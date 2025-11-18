#!/bin/bash

# Quick Start Script for CLI Tool
# This script helps you get started with the CLI tool quickly

set -e

echo "🚀 CLI Tool Quick Start"
echo "======================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    echo "   Visit: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go is installed: $(go version)"
echo ""

# Install dependencies
echo "📦 Installing dependencies..."
go mod download
echo "✅ Dependencies installed!"
echo ""

# Build the binary
echo "🔨 Building CLI tool..."
go build -o cli-tool .
echo "✅ Build successful!"
echo ""

# Make it executable
chmod +x cli-tool

echo "🎉 Setup complete!"
echo ""
echo "Available commands:"
echo "  ./cli-tool --help      - Show help"
echo "  ./cli-tool tasks       - Launch task manager"
echo "  ./cli-tool dashboard   - Launch dashboard"
echo ""
echo "Or use Make:"
echo "  make tasks             - Launch task manager"
echo "  make dashboard         - Launch dashboard"
echo ""

# Ask user what they want to do
read -p "Would you like to try the task manager now? (y/n) " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Launching task manager..."
    echo ""
    ./cli-tool tasks
fi
