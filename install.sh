#!/usr/bin/env bash

# ╔══════════════════════════════════════════════════════════════════╗
# ║                    Mimic Installation Script                    ║
# ║         AI Memory System for Coding Agents                     ║
# ╚══════════════════════════════════════════════════════════════════╝
#
# This script installs Mimic - an automatic memory system for AI coding agents.
# Support for both pre-built binaries (fast) and building from source.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/AetherSeal/mimic/master/install.sh | bash
#
# OS Support: Linux, macOS, Windows (WSL recommended)

set -e

# ═══════════════════════════════════════════════════════════════════
# Colors & Formatting
# ═══════════════════════════════════════════════════════════════════

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[✓]${NC} $1"; }
log_warning() { echo -e "${YELLOW}[!]${NC} $1"; }
log_error() { echo -e "${RED}[✗]${NC} $1"; }
log_step() { echo -e "\n${BOLD}▸ $1${NC}"; }

# ═══════════════════════════════════════════════════════════════════
# Configuration & State
# ═══════════════════════════════════════════════════════════════════

REPO_URL="https://github.com/AetherSeal/mimic"
RAW_URL="https://raw.githubusercontent.com/AetherSeal/mimic/master"
MIN_GO_VERSION="1.21"

INSTALL_MODE="global"   # global | local
BUILD_MODE="binary"     # binary | source

OS=""
ARCH_DIR=""
BIN_DIR=""
CONFIG_DIR=""

# ═══════════════════════════════════════════════════════════════════
# Interactive Prompts
# ═══════════════════════════════════════════════════════════════════

prompt_options() {
    echo -e "\n${BOLD}Welcome to the Mimic Installer${NC}\n"

    # 1. Scope (Global vs Local)
    echo -e "${CYAN}1. Installation Scope${NC}"
    echo "   [G] Global (System-wide, recommended for general use)"
    echo "   [L] Local  (Current directory only, good for testing/project-specific)"
    read -p "   Choose scope [G/l]: " scope_choice < /dev/tty
    case "$scope_choice" in
        [Ll]* ) INSTALL_MODE="local";;
        * )     INSTALL_MODE="global";;
    esac

    # 2. Method (Binary vs Source)
    echo -e "\n${CYAN}2. Installation Method${NC}"
    echo "   [B] Pre-built Binary (Fast, no dependencies required)"
    echo "   [S] Build from Source (Advanced, requires Go)"
    read -p "   Choose method [B/s]: " method_choice < /dev/tty
    case "$method_choice" in
        [Ss]* ) BUILD_MODE="source";;
        * )     BUILD_MODE="binary";;
    esac

    # Set Paths based on choice
    if [ "$INSTALL_MODE" = "global" ]; then
        BIN_DIR="${HOME}/.local/bin"
        CONFIG_DIR="${HOME}/.mimic"
    else
        BIN_DIR="$(pwd)/.mimic/bin"
        CONFIG_DIR="$(pwd)/.mimic"
    fi
}

# ═══════════════════════════════════════════════════════════════════
# System Detection
# ═══════════════════════════════════════════════════════════════════

detect_os() {
    log_step "Detecting System"
    OS_TYPE=$(uname -s)
    ARCH=$(uname -m)

    case "$OS_TYPE" in
        Linux*)  OS="linux"; log_success "Linux detected" ;;
        Darwin*) OS="darwin"; log_success "macOS detected" ;;
        MINGW*|MSYS*|CYGWIN*) OS="windows"; log_success "Windows detected (WSL recommended)" ;;
        *) log_error "Unsupported OS: $OS_TYPE"; exit 1 ;;
    esac

    case "$ARCH" in
        x86_64|amd64) ARCH_DIR="amd64" ;;
        arm64|aarch64) ARCH_DIR="arm64" ;;
        *) log_warning "Unknown architecture: $ARCH, assuming x86_64"; ARCH_DIR="amd64" ;;
    esac
    log_info "Architecture: $ARCH_DIR"
}

# ═══════════════════════════════════════════════════════════════════
# Binary Installation
# ═══════════════════════════════════════════════════════════════════

install_binary() {
    log_step "Downloading Pre-built Binary"
    
    # Get latest release tag from GitHub API
    log_info "Fetching latest release version..."
    LATEST_TAG=$(curl -s "https://api.github.com/repos/AetherSeal/mimic/releases/latest" | grep -o '"tag_name": "[^"]*"' | cut -d'"' -f4 | head -n 1 || true)
    
    if [ -z "$LATEST_TAG" ]; then
        log_warning "Could not fetch latest release. This might be because no releases exist yet."
        echo "   Falling back to source build..."
        BUILD_MODE="source"
        install_source
        return
    fi
    
    log_info "Latest version: $LATEST_TAG"
    
    FILE_NAME="mimic-${OS}-${ARCH_DIR}"
    ARCHIVE_NAME="${FILE_NAME}.tar.gz"
    if [ "$OS" = "windows" ]; then
        ARCHIVE_NAME="${FILE_NAME}.zip"
    fi
    
    DOWNLOAD_URL="https://github.com/AetherSeal/mimic/releases/download/${LATEST_TAG}/${ARCHIVE_NAME}"
    
    TEMP_DIR=$(mktemp -d)
    log_info "Downloading from $DOWNLOAD_URL"
    
    if ! curl -fsSL -o "${TEMP_DIR}/${ARCHIVE_NAME}" "$DOWNLOAD_URL"; then
        log_error "Download failed. The release might not exist for your architecture."
        echo "   Falling back to source build..."
        rm -rf "$TEMP_DIR"
        BUILD_MODE="source"
        install_source
        return
    fi
    
    mkdir -p "$BIN_DIR"
    log_info "Extracting binary..."
    
    if [ "$OS" = "windows" ]; then
        unzip -q "${TEMP_DIR}/${ARCHIVE_NAME}" -d "${TEMP_DIR}"
        mv "${TEMP_DIR}/${FILE_NAME}.exe" "${BIN_DIR}/mimic.exe"
    else
        tar -xzf "${TEMP_DIR}/${ARCHIVE_NAME}" -C "${TEMP_DIR}"
        mv "${TEMP_DIR}/${FILE_NAME}" "${BIN_DIR}/mimic"
        chmod +x "${BIN_DIR}/mimic"
    fi
    
    rm -rf "$TEMP_DIR"
    log_success "Binary installed to $BIN_DIR/mimic"
}

# ═══════════════════════════════════════════════════════════════════
# Source Installation
# ═══════════════════════════════════════════════════════════════════

install_source() {
    log_step "Building from Source"
    
    # 1. Check Go
    if ! command -v go &> /dev/null; then
        log_warning "Go is not installed."
        read -p "   Would you like me to install Go automatically? [Y/n]: " install_go_choice < /dev/tty
        if [[ "$install_go_choice" =~ ^[Nn]$ ]]; then
            log_error "Go is required to build from source. Aborting."
            exit 1
        fi
        install_go_toolchain
    else
        GO_VERSION=$(go version 2>/dev/null | grep -oP 'go\d+\.\d+(\.\d+)?' | head -1)
        log_success "Go found: $GO_VERSION"
    fi

    # 2. Clone to Temp
    TEMP_REPO=$(mktemp -d)
    log_info "Cloning repository to temporary directory..."
    git clone -q "$REPO_URL.git" "$TEMP_REPO"
    
    # 3. Build
    log_info "Compiling Mimic..."
    cd "$TEMP_REPO"
    
    mkdir -p "$BIN_DIR"
    if go build -ldflags="-s -w" -o "${BIN_DIR}/mimic" ./cmd/mimic; then
        log_success "Mimic built successfully"
    else
        log_error "Build failed."
        rm -rf "$TEMP_REPO"
        exit 1
    fi
    
    chmod +x "${BIN_DIR}/mimic"
    
    # 4. Cleanup
    cd - > /dev/null
    rm -rf "$TEMP_REPO"
}

install_go_toolchain() {
    log_info "Downloading Go..."
    GO_VERSION="1.22.5"
    GO_FILE="go${GO_VERSION}.${OS}-${ARCH_DIR}.tar.gz"
    TEMP_DIR=$(mktemp -d)
    
    curl -fsSL "https://go.dev/dl/${GO_FILE}" -o "${TEMP_DIR}/${GO_FILE}"
    
    log_info "Extracting to ${HOME}/go..."
    mkdir -p "${HOME}/go"
    tar -xzf "${TEMP_DIR}/${GO_FILE}" -C "${HOME}/go"
    rm -rf "${TEMP_DIR}"
    
    export GOROOT="${HOME}/go/go"
    export GOPATH="${HOME}/go"
    export PATH="${GOROOT}/bin:${GOPATH}/bin:${PATH}"
    
    log_success "Go installed locally: $(go version)"
}

# ═══════════════════════════════════════════════════════════════════
# Configuration Setup
# ═══════════════════════════════════════════════════════════════════

setup_config() {
    log_step "Setting Up Configuration"
    
    mkdir -p "$CONFIG_DIR"
    
    if [ -f "$CONFIG_DIR/mimic_config.json" ]; then
        log_success "Config already exists at $CONFIG_DIR/mimic_config.json"
    else
        log_info "Creating initial configuration..."
        cat > "$CONFIG_DIR/mimic_config.json" << 'EOF'
{
  "base_url": "https://api.groq.com/openai/v1",
  "model": "llama-3.1-8b-instant",
  "api_key": "YOUR_API_KEY_HERE",
  "db_path": "./.mimic/mimic.sqlite"
}
EOF
        
        # In Local mode, make db_path relative correctly
        if [ "$INSTALL_MODE" = "local" ]; then
             sed -i 's|"db_path": "\./\.mimic/mimic\.sqlite"|"db_path": "\./\.mimic/mimic\.sqlite"|' "$CONFIG_DIR/mimic_config.json"
        else
             sed -i "s|\"db_path\": \"./.mimic/mimic.sqlite\"|\"db_path\": \"${CONFIG_DIR}/mimic.sqlite\"|" "$CONFIG_DIR/mimic_config.json"
        fi
        
        log_success "Config created at $CONFIG_DIR/mimic_config.json"
    fi
}

# ═══════════════════════════════════════════════════════════════════
# PATH Management (Global only)
# ═══════════════════════════════════════════════════════════════════

manage_path() {
    if [ "$INSTALL_MODE" != "global" ]; then return; fi
    
    log_step "Checking PATH"
    
    # Check if ~/.local/bin is in PATH
    if [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then
        log_warning "$BIN_DIR is not in your PATH."
        read -p "   Would you like me to automatically add it to your shell profile? [Y/n]: " add_path_choice < /dev/tty
        
        if [[ ! "$add_path_choice" =~ ^[Nn]$ ]]; then
            SHELL_RC=""
            case "$(basename "$SHELL")" in
                bash) SHELL_RC="${HOME}/.bashrc" ;;
                zsh)  SHELL_RC="${HOME}/.zshrc" ;;
                fish) SHELL_RC="${HOME}/.config/fish/config.fish" ;;
                *)    SHELL_RC="${HOME}/.profile" ;;
            esac
            
            if [ -f "$SHELL_RC" ]; then
                echo -e "\n# Added by Mimic Installer\nexport PATH=\"\$HOME/.local/bin:\$PATH\"" >> "$SHELL_RC"
                log_success "Added $BIN_DIR to $SHELL_RC"
                echo "   (Please run 'source $SHELL_RC' or restart your terminal to apply changes)"
            else
                log_warning "Could not auto-detect shell config. Please manually add:"
                echo "   export PATH=\"\$HOME/.local/bin:\$PATH\""
            fi
        else
            log_info "Skipping PATH modification. Please remember to add $BIN_DIR to your PATH manually."
        fi
    else
        log_success "$BIN_DIR is already in your PATH"
    fi
}

# ═══════════════════════════════════════════════════════════════════
# Main
# ═══════════════════════════════════════════════════════════════════

main() {
    prompt_options
    detect_os
    
    if [ "$BUILD_MODE" = "binary" ]; then
        install_binary
    else
        install_source
    fi
    
    setup_config
    manage_path
    
    echo -e "\n${GREEN}╔════════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${GREEN}║                    Installation Complete!                        ║${NC}"
    echo -e "${GREEN}╚════════════════════════════════════════════════════════════════╝${NC}\n"
    
    echo -e "\n${CYAN}3. AI Agent Integration${NC}"
    echo "   Would you like to auto-configure Mimic for your AI agent?"
    echo "   [O] OpenCode"
    echo "   [C] Claude Code"
    echo "   [S] Skip (I'll do it later)"
    read -p "   Choose agent [O/c/s]: " agent_choice < /dev/tty
    
    if [[ ! "$agent_choice" =~ ^[Ss]$ ]]; then
        echo ""
        if [ "$INSTALL_MODE" = "global" ]; then
            if [[ "$agent_choice" =~ ^[Cc]$ ]]; then
                "$BIN_DIR/mimic" setup claude-code --global
            else
                "$BIN_DIR/mimic" setup opencode --global
            fi
        else
            if [[ "$agent_choice" =~ ^[Cc]$ ]]; then
                "$BIN_DIR/mimic" setup claude-code --local
            else
                "$BIN_DIR/mimic" setup opencode --local
            fi
        fi
    fi
    
    echo -e "\n${BOLD}Next Steps:${NC}"
    echo "1. Get your free Groq API key: https://console.groq.com/keys"
    echo "2. Edit your config file: ${CYAN}nano $CONFIG_DIR/mimic_config.json${NC}"
    echo "3. Replace 'YOUR_API_KEY_HERE' with your actual key"
    
    if [ "$INSTALL_MODE" = "local" ]; then
        echo -e "\n${BOLD}To run Mimic locally in this folder:${NC}"
        echo "   ${CYAN}./.mimic/bin/mimic${NC}"
    else
        echo -e "\n${BOLD}To run Mimic anywhere:${NC}"
        echo "   ${CYAN}mimic${NC}"
    fi
    echo ""
}

main "$@"