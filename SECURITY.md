# Security Best Practices for Mimic

This document outlines security considerations for using Mimic.

## 🔐 Protecting Your API Key

### Where Your Key Is Stored

Your Groq API key is stored in:
- `~/.mimic/mimic_config.json` (default location)
- Or via environment variable: `MIMIC_API_KEY`

### Never Commit Secrets

| File | Safe to Commit? | Contains Secrets? |
|------|----------------|-------------------|
| `.mimic/mimic_config.json.example` | ✅ Yes | No (placeholder) |
| `.mimic/mimic_config.json` | ❌ No | Yes (API key) |
| `.env` | ❌ No | Yes (API key) |
| `.env.example` | ✅ Yes | No (placeholder) |
| `mimic.sqlite` | ❌ No | Your memory content |

### Using Environment Variables (Recommended)

Instead of storing the API key in config:

```bash
export MIMIC_API_KEY="gsk_xxxxx"
./mimic
```

Or in `.env` file:
```bash
MIMIC_API_KEY=gsk_xxxxx
```

⚠️ **Never commit `.env` to git!**

## 🛡️ Git Protection

Mimic's `.gitignore` automatically excludes:
- `.mimic/` directory
- `.env` files
- `bin/` directory

### Installing Pre-commit Hook

To prevent accidental secret commits:

```bash
# From project root
cp scripts/pre-commit.sh .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

The hook will warn you if you try to commit:
- Real API keys (not placeholders)
- `.env` files
- `.mimic/` directory contents

## 🔑 API Key Security

### Getting a Key

1. Go to [console.groq.com/keys](https://console.groq.com/keys)
2. Create account (free tier available)
3. Generate new API key
4. Copy and store securely

### Key Rotation

If your key is compromised:
1. Revoke the key in Groq console
2. Generate a new key
3. Update your config

## 📁 Data Privacy

### Local Storage

All Mimic data is stored locally:
- Config: `~/.mimic/mimic_config.json`
- Database: `~/.mimic/mimic.sqlite`

### What's Stored

- API key (encrypted in memory only)
- Memory content (title, tags, summaries)
- Timestamps

### Sharing Your Setup

If sharing your Mimic setup:
1. Never share `mimic_config.json`
2. Share `mimic_config.json.example` instead
3. Let users add their own API keys

## 🚨 If You Accidentally Commit Secrets

### Immediate Actions

1. **Revoke the key** at Groq console
2. **Generate a new key**
3. **Remove from git history**:
   ```bash
   git filter-branch --force --index-filter \
     'git rm --cached --ignore-unmatch .mimic/mimic_config.json' \
     --prune-empty --tag-name-filter cat -- --all
   ```
4. **Force push** (after backup):
   ```bash
   git push origin --force --all
   ```

### Prevention

- Always use `.gitignore`
- Use pre-commit hooks
- Never store real keys in example files
- Review changes before committing

## 📖 Additional Resources

- [Groq API Keys](https://console.groq.com/keys)
- [Git Security](https://git-scm.com/book/en/v2/Git-Internals-Environment-Variables)
- [OWASP Secrets Management](https://owasp.org/www-project-web-security-testing-guide/)
