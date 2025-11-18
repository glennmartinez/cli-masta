.PHONY: build run clean install help tasks dashboard

# Build the CLI tool
build:
	@echo "Building CLI tool..."
	@go build -o cli-tool .
	@echo "Build complete! Binary: ./cli-tool"

# Run the main help command
run: build
	@./cli-tool

# Run the task manager
tasks: build
	@./cli-tool tasks

# Run the dashboard
dashboard: build
	@./cli-tool dashboard

# Install dependencies
install:
	@echo "Installing dependencies..."
	@go mod download
	@echo "Dependencies installed!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f cli-tool
	@echo "Clean complete!"

# Install the binary to GOPATH/bin
install-bin: build
	@echo "Installing to $(GOPATH)/bin..."
	@cp cli-tool $(GOPATH)/bin/
	@echo "Installed! You can now run 'cli-tool' from anywhere."

# Display help
help:
	@echo "Available targets:"
	@echo "  build        - Build the CLI tool binary"
	@echo "  run          - Build and run the help command"
	@echo "  tasks        - Build and run the task manager"
	@echo "  dashboard    - Build and run the dashboard"
	@echo "  install      - Install Go dependencies"
	@echo "  clean        - Remove build artifacts"
	@echo "  install-bin  - Install binary to GOPATH/bin"
	@echo "  help         - Show this help message"

# Default target
.DEFAULT_GOAL := help
