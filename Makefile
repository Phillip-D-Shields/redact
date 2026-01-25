# Variables
APP_NAME := redact
DIST_DIR := dist
README := README.md LICENSE.txt

# Phony targets
.PHONY: all clean windows-all macos-all linux

# Default: Build everything
all: clean windows-all macos-all linux
	@echo "✅ All platforms built and packaged in /$(DIST_DIR)"

clean:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)

# --- 1. Windows (Standard + ARM) ---
windows-all:
	@echo "📦 Building Windows (Intel & ARM)..."
	
	# Standard Windows (64-bit)
	@GOOS=windows GOARCH=amd64 go build -o $(DIST_DIR)/redact.exe
	@echo 'redact.exe watch .' > $(DIST_DIR)/start_watch_mode.bat
	@zip -j $(DIST_DIR)/redact_windows_intel.zip $(DIST_DIR)/redact.exe $(DIST_DIR)/start_watch_mode.bat $(README)
	
	# ARM Windows
	@GOOS=windows GOARCH=arm64 go build -o $(DIST_DIR)/redact.exe
	@zip -j $(DIST_DIR)/redact_windows_arm.zip $(DIST_DIR)/redact.exe $(DIST_DIR)/start_watch_mode.bat $(README)
	
	@rm $(DIST_DIR)/redact.exe $(DIST_DIR)/start_watch_mode.bat

# --- 2. macOS (Split: Intel & Silicon) ---
macos-all:
	@echo "🍎 Building macOS (Intel & Silicon)..."
	
	# Create the launcher script
	@echo '#!/bin/bash' > $(DIST_DIR)/Start_Redact.command
	@echo 'cd "$$(dirname "$$0")"' >> $(DIST_DIR)/Start_Redact.command
	@echo './redact watch .' >> $(DIST_DIR)/Start_Redact.command
	@chmod +x $(DIST_DIR)/Start_Redact.command

	# Mac Intel (AMD64)
	@GOOS=darwin GOARCH=amd64 go build -o $(DIST_DIR)/$(APP_NAME)
	@zip -j $(DIST_DIR)/redact_mac_intel.zip $(DIST_DIR)/$(APP_NAME) $(DIST_DIR)/Start_Redact.command $(README)
	
	# Mac Silicon (ARM64)
	@GOOS=darwin GOARCH=arm64 go build -o $(DIST_DIR)/$(APP_NAME)
	@zip -j $(DIST_DIR)/redact_mac_silicon.zip $(DIST_DIR)/$(APP_NAME) $(DIST_DIR)/Start_Redact.command $(README)
	
	@rm $(DIST_DIR)/$(APP_NAME) $(DIST_DIR)/Start_Redact.command

# --- 3. Linux (Standard) ---
linux:
	@echo "🐧 Building Linux..."
	@GOOS=linux GOARCH=amd64 go build -o $(DIST_DIR)/$(APP_NAME)
	@zip -j $(DIST_DIR)/redact_linux.zip $(DIST_DIR)/$(APP_NAME) $(README)
	@rm $(DIST_DIR)/$(APP_NAME)