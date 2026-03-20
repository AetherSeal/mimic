#!/bin/bash

# ╔══════════════════════════════════════════════════════════════════╗
# ║                    Mimic Installation Script                    ║
# ║         AI Memory System for Coding Agents                     ║
# ╚══════════════════════════════════════════════════════════════════╝
#
# This script installs Mimic - an automatic memory system for AI coding agents.
# It handles everything: installing Go (if needed), building Mimic, and setup.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/aetherseal/mimic/main/install.sh | bash
#   OR
#   ./install.sh
#
# Requirements: git, curl (for download mode)
# OS Support: Linux, macOS, Windows (WSL recommended)
#

set -e

# ═══════════════════════════════════════════════════════════════════
# Configuration
# ═══════════════════════════════════════════════════════════════════

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MIMIC_REPO="${SCRIPT_DIR}"
INSTALL_DIR="${HOME}/.local/bin"
CONFIG_DIR="${HOME}/.mimic"
MIN_GO_VERSION="1.21"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m'

# ═══════════════════════════════════════════════════════════════════
# Utility Functions
# ═══════════════════════════════════════════════════════════════════

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
}

log_step() {
    echo -e "\n${BOLD}▸ $1${NC}"
}

spinner() {
    local pid=$1
    local delay=0.1
    local spin_chars='⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'
    while kill -0 $pid 2>/dev/null; do
        for char in $spin_chars; do
            echo -ne "\r${YELLOW}$char${NC} "
            sleep $delay
        done
    done
    wait $pid
    return $?
}

# ═══════════════════════════════════════════════════════════════════
# System Detection
# ═══════════════════════════════════════════════════════════════════

detect_os() {
    log_step "Detecting System"
    
    OS_TYPE=$(uname -s)
    ARCH=$(uname -m)
    
    case "$OS_TYPE" in
        Linux*)
            OS="linux"
            log_success "Linux detected"
            ;;
        Darwin*)
            OS="darwin"
            log_success "macOS detected"
            ;;
        MINGW*|MSYS*|CYGWIN*)
            OS="windows"
            log_success "Windows detected (WSL recommended)"
            ;;
        *)
            log_error "Unsupported OS: $OS_TYPE"
            exit 1
            ;;
    esac
    
    case "$ARCH" in
        x86_64|amd64)
            ARCH_DIR="amd64"
            ;;
        arm64|aarch64)
            ARCH_DIR="arm64"
            ;;
        *)
            log_warning "Unknown architecture: $ARCH, assuming x86_64"
            ARCH_DIR="amd64"
            ;;
    esac
    log_info "Architecture: $ARCH_DIR"
}

# ═══════════════════════════════════════════════════════════════════
# Go Installation
# ═══════════════════════════════════════════════════════════════════

check_go() {
    log_step "Checking Go Installation"
    
    if command -v go &> /dev/null; then
        GO_VERSION=$(go version 2>/dev/null | grep -oP 'go\d+\.\d+(\.\d+)?' | head -1)
        log_success "Go found: $GO_VERSION"
        
        # Check version
        GO_MAJOR=$(echo $GO_VERSION | grep -oP '\d+' | head -1)
        GO_MINOR=$(echo $GO_VERSION | grep -oP '\d+\.\d+' | head -1 | cut -d. -f2)
        
        if [ "$GO_MAJOR" -lt 1 ] || ([ "$GO_MAJOR" -eq 1 ] && [ "$GO_MINOR" -lt 21 ]); then
            log_warning "Go version is too old. Need 1.21+. Installing newer version..."
            install_go
        fi
    else
        log_warning "Go not found. Installing..."
        install_go
    fi
}

install_go() {
    log_info "Downloading Go ${MIN_GO_VERSION}+..."
    
    GO_VERSION="1.22.5"
    GO_FILE="go${GO_VERSION}.${OS}-${ARCH_DIR}.tar.gz"
    GO_URL="https://go.dev/dl/${GO_FILE}"
    TEMP_DIR=$(mktemp -d)
    
    # Download
    curl -fsSL "$GO_URL" -o "${TEMP_DIR}/${GO_FILE}" &
    spinner $!
    
    # Extract
    log_info "Extracting to ${HOME}/go..."
    mkdir -p "${HOME}/go"
    tar -xzf "${TEMP_DIR}/${GO_FILE}" -C "${HOME}/go"
    
    # Cleanup
    rm -rf "${TEMP_DIR}"
    
    # Set up environment
    export GOROOT="${HOME}/go/go"
    export GOPATH="${HOME}/go"
    export PATH="${GOROOT}/bin:${GOPATH}/bin:${PATH}"
    
    log_success "Go installed: $(go version)"
    
    # Add to shell profile
    add_go_to_profile
}

add_go_to_profile() {
    SHELL_RC=""
    case "$(basename "$SHELL")" in
        bash)
            SHELL_RC="${HOME}/.bashrc"
            ;;
        zsh)
            SHELL_RC="${HOME}/.zshrc"
            ;;
        fish)
            SHELL_RC="${HOME}/.config/fish/config.fish"
            ;;
        *)
            SHELL_RC="${HOME}/.profile"
            ;;
    esac
    
    GO_EXPORT="# Go installation for Mimic
export GOROOT=\"\${HOME}/go/go\"
export GOPATH=\"\${HOME}/go\"
export PATH=\"\${GOROOT}/bin:\${GOPATH}/bin:\${PATH}\""
    
    if [ -f "$SHELL_RC" ]; then
        if ! grep -q "GOROOT.*go/go" "$SHELL_RC" 2>/dev/null; then
            echo "" >> "$SHELL_RC"
            echo "$GO_EXPORT" >> "$SHELL_RC"
            log_success "Added Go to $SHELL_RC"
        fi
    fi
}

setup_go_env() {
    # Set up Go environment if not already set
    if [ -z "$GOROOT" ] || [ ! -d "$GOROOT" ]; then
        export GOROOT="${HOME}/go/go"
        export GOPATH="${HOME}/go"
        export PATH="${GOROOT}/bin:${GOPATH}/bin:${PATH}"
    fi
}

# ═══════════════════════════════════════════════════════════════════
# Mimic Build
# ═══════════════════════════════════════════════════════════════════

build_mimic() {
    log_step "Building Mimic"
    
    # Set up Go environment
    setup_go_env
    
    # Check if git is available
    if ! command -v git &> /dev/null; then
        log_warning "git not found. Some features may not work."
    fi
    
    # Clone or update repo
    if [ ! -d "$MIMIC_REPO/.git" ]; then
        log_info "Cloning Mimic repository..."
        # For download mode, we assume repo already exists
        if [ "$SCRIPT_DIR" != "$(pwd)" ]; then
            log_error "Please run this script from the Mimic directory"
            log_info "Or run: git clone https://github.com/aetherseal/mimic && cd mimic && ./install.sh"
            exit 1
        fi
    fi
    
    # Build
    log_info "Compiling Mimic..."
    mkdir -p bin
    
    if go build -o bin/mimic ./cmd/mimic; then
        log_success "Mimic built successfully"
    else
        log_error "Build failed. Please check the error above."
        exit 1
    fi
    
    # Make executable
    chmod +x bin/mimic
    log_success "Binary ready: bin/mimic"
}

# ═══════════════════════════════════════════════════════════════════
# Configuration Setup
# ═══════════════════════════════════════════════════════════════════

setup_config() {
    log_step "Setting Up Configuration"
    
    # Security: Create .mimic directory outside of git repo's tracked area
    # This ensures API keys stay local
    mkdir -p "$CONFIG_DIR"
    
    if [ -f "$CONFIG_DIR/mimic_config.json" ]; then
        log_success "Config already exists at $CONFIG_DIR/mimic_config.json"
        log_info "Config location: $CONFIG_DIR/mimic_config.json"
        
        # Check if it has a placeholder key
        if grep -q "YOUR_API_KEY_HERE" "$CONFIG_DIR/mimic_config.json" 2>/dev/null; then
            log_warning "⚠️  Your config still has placeholder API key!"
            echo ""
            echo "To add your API key:"
            echo "  1. Edit: nano $CONFIG_DIR/mimic_config.json"
            echo "  2. Replace 'YOUR_API_KEY_HERE' with your actual key"
            echo "  3. Get a free key at: https://console.groq.com/keys"
            echo ""
        fi
    else
        # Use example config as template
        if [ -f ".mimic/mimic_config.json.example" ]; then
            cp .mimic/mimic_config.json.example "$CONFIG_DIR/mimic_config.json"
            log_success "Created config from template at $CONFIG_DIR/mimic_config.json"
        else
            # Fallback: create minimal config
            cat > "$CONFIG_DIR/mimic_config.json" << 'EOF'
{
  "base_url": "https://api.groq.com/openai/v1",
  "model": "llama-3.1-8b-instant",
  "api_key": "YOUR_API_KEY_HERE",
  "db_path": "./.mimic/mimic.sqlite"
}
EOF
            log_success "Created minimal config at $CONFIG_DIR/mimic_config.json"
        fi
        
        echo ""
        echo -e "${YELLOW}⚠️  SECURITY: Add your API key!${NC}"
        echo "  1. Edit: nano $CONFIG_DIR/mimic_config.json"
        echo "  2. Replace 'YOUR_API_KEY_HERE' with your Groq API key"
        echo "  3. Get a free key at: https://console.groq.com/keys"
        echo ""
        echo "⚠️  IMPORTANT: Never commit $CONFIG_DIR to version control!"
        echo ""
    fi
    
    # Create data directory
    mkdir -p "$CONFIG_DIR"
    log_info "Data directory: $CONFIG_DIR"
}

# ═══════════════════════════════════════════════════════════════════
# OpenCode Setup
# ═══════════════════════════════════════════════════════════════════

setup_opencode() {
    log_step "OpenCode Integration"
    
    echo ""
    echo "Would you like to set up OpenCode integration? (recommended)"
    echo "  y) Yes, set up OpenCode"
    echo "  n) No, I'll set up later"
    echo ""
    read -p "Choice [y/n]: " -n 1 -r
    echo
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if [ -f "bin/mimic" ]; then
            log_info "Running: ./bin/mimic setup opencode"
            if ./bin/mimic setup opencode; then
                log_success "OpenCode integration complete!"
            else
                log_warning "OpenCode setup had issues. You can run './bin/mimic setup opencode' later."
            fi
        else
            log_warning "Mimic binary not found. Run './bin/mimic setup opencode' after building."
        fi
    else
        log_info "You can set up OpenCode later with: ./bin/mimic setup opencode"
    fi
}

# ═══════════════════════════════════════════════════════════════════
# Verification
# ═══════════════════════════════════════════════════════════════════

verify_install() {
    log_step "Verifying Installation"
    
    if [ -f "bin/mimic" ]; then
        log_success "Binary: bin/mimic"
        ./bin/mimic --version 2>/dev/null || ./bin/mimic --help 2>/dev/null | head -5 || true
    else
        log_error "Binary not found"
        return 1
    fi
    
    if [ -f "$CONFIG_DIR/mimic_config.json" ]; then
        log_success "Config: $CONFIG_DIR/mimic_config.json"
    fi
    
    return 0
}

# ═══════════════════════════════════════════════════════════════════
# Usage Instructions
# ═══════════════════════════════════════════════════════════════════

show_next_steps() {
    echo ""
    echo "╔════════════════════════════════════════════════════════════════╗"
    echo "║                    Installation Complete!                        ║"
    echo "╚════════════════════════════════════════════════════════════════╝"
    echo ""
    echo -e "${BOLD}Next Steps:${NC}"
    echo ""
    echo "1. ${BOLD}Get your free Groq API key${NC}"
    echo "   → https://console.groq.com/keys"
    echo ""
    echo "2. ${BOLD}Add API key to config${NC}"
    echo "   → Edit $CONFIG_DIR/mimic_config.json"
    echo "   → Replace 'YOUR_API_KEY_HERE' with your key"
    echo ""
    echo "3. ${BOLD}Start using Mimic${NC}"
    echo "   → From this directory: ./bin/mimic"
    echo "   → Or add to PATH: export PATH=\"\$(pwd)/bin:\$PATH\""
    echo ""
    echo -e "${BOLD}For OpenCode:${NC}"
    echo "   → Restart OpenCode to load Mimic"
    echo "   → Mimic tools will appear automatically"
    echo ""
    echo -e "${BOLD}Quick Test:${NC}"
    echo '   → ./bin/mimic'
    echo '   → Test with: mimic_save("test memory")'
    echo ""
    echo -e "${GREEN}Happy coding! 🎉${NC}"
    echo ""
}

# ═══════════════════════════════════════════════════════════════════
# Main
# ═══════════════════════════════════════════════════════════════════

main() {
    echo ""
    echo "╔══════════════════════════════════════════════════════════════════╗"
    echo "║                                                                ║"
    echo "║                    ${BOLD}Mimic Installer${NC}                      ║"
    echo "║              AI Memory for Coding Agents                       ║"
    echo "║                                                                ║"
    echo "╚══════════════════════════════════════════════════════════════════╝"
    echo ""
    
    # Check if running from Mimic directory
    if [ ! -f "go.mod" ]; then
        log_error "Please run this script from the Mimic directory"
        echo ""
        echo "Quick setup:"
        echo "  git clone https://github.com/acqme/mimic"
        echo "  cd mimic"
        echo "  ./install.sh"
        exit 1
    fi
    
    # Run installation steps
    detect_os
    check_go
    build_mimic
    setup_config
    
    if verify_install; then
        show_next_steps
        setup_opencode
    else
        log_error "Installation had issues. Please check the errors above."
        exit 1
    fi
}

# Run
main "$@"
