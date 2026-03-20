#!/bin/bash
#
# Pre-commit hook to prevent accidental secret commits
# Install by copying to: .git/hooks/pre-commit
# Or symlink: ln -s ../../pre-commit.sh .git/hooks/pre-commit
#

echo "🔒 Running security checks..."

# Colors
RED='\033[0;31m'
YELLOW='\033[1;33m'
GREEN='\033[0;32m'
NC='\033[0m'

# Check for API keys in config files
if grep -r "api_key" . --include="*.json" 2>/dev/null | grep -v "YOUR_API_KEY_HERE" | grep -v "example" | grep -v "mimic_config.json.example"; then
    echo -e "${RED}⚠️  WARNING: Potential API key found in config files!${NC}"
    echo "Please ensure you are not committing real API keys."
    echo "Use 'YOUR_API_KEY_HERE' as placeholder."
    echo ""
    echo "Files with potential keys:"
    grep -r "api_key" . --include="*.json" 2>/dev/null | grep -v "YOUR_API_KEY_HERE" | grep -v "example"
    echo ""
    read -p "Continue commit anyway? (y/N) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Commit aborted."
        exit 1
    fi
fi

# Check for .env files
if git diff --cached --name-only | grep -E "\.env" | grep -v "example" > /dev/null; then
    echo -e "${RED}⚠️  ERROR: Attempting to commit .env file!${NC}"
    echo "Environment files contain secrets and should not be committed."
    echo "Use .env.example instead."
    exit 1
fi

# Check for .mimic directory
if git diff --cached --name-only | grep -E "\.mimic/" | grep -v "example" > /dev/null; then
    echo -e "${RED}⚠️  ERROR: Attempting to commit .mimic directory!${NC}"
    echo "This directory contains API keys and should not be committed."
    exit 1
fi

echo -e "${GREEN}✅ Security checks passed!${NC}"
exit 0
