# gpd – Google Play Developer CLI

**The fast, lightweight, zero-Ruby alternative to Fastlane for Google Play Console.**

[![Go Report Card](https://goreportcard.com/badge/github.com/dl-alexandre/Google-Play-Developer-CLI)](https://goreportcard.com/report/github.com/dl-alexandre/Google-Play-Developer-CLI)
[![Release](https://img.shields.io/github/v/release/dl-alexandre/Google-Play-Developer-CLI?color=green)](https://github.com/dl-alexandre/Google-Play-Developer-CLI/releases)
[![CI](https://github.com/dl-alexandre/Google-Play-Developer-CLI/actions/workflows/ci.yml/badge.svg)](https://github.com/dl-alexandre/Google-Play-Developer-CLI/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.24.0-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows-blue)](https://github.com/dl-alexandre/Google-Play-Developer-CLI/releases)
[![Downloads](https://img.shields.io/github/downloads/dl-alexandre/Google-Play-Developer-CLI/total)](https://github.com/dl-alexandre/Google-Play-Developer-CLI/releases)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Stars](https://img.shields.io/github/stars/dl-alexandre/Google-Play-Developer-CLI?style=social)](https://github.com/dl-alexandre/Google-Play-Developer-CLI)

- ⚡ **Sub-200ms cold start** — no Ruby VM bloat, instant even on slow CI runners
- 🖥️ **JSON-first output** — built for AI agents, scripts, and automation (predictable exit codes, no parsing HTML)
- 🔒 **Secure by default** — platform keystore + PII redaction, never leak service account keys
- ✅ **Full Play Console coverage** — publishing, reviews, analytics, vitals, monetization, integrity + 61+ commands
- 🛠️ **Cross-platform** — macOS, Linux, Windows via Homebrew, curl, or Go install

If Fastlane feels heavy/slow, gpd gives you the same power with a tiny footprint and modern DX.

**[Quick Install →](#quick-install)**

---

## gpd vs Fastlane

| Feature | gpd (Google-Play-Developer-CLI) | Fastlane (supply) |
|---------|----------------------------------|-------------------|
| Cold start time | <200ms | 2–10s+ (Ruby boot) |
| Runtime footprint | ~10–20 MB | 100+ MB + gems |
| Language / Deps | Go – single binary | Ruby + heavy dependencies |
| Output format | JSON-first, machine-readable | Human text + plugins |
| AI/Script friendliness | Designed for agents (exit codes, structured) | Requires parsing plugins |
| Credential security | Platform store + redaction | Manual JSON key handling |
| Play API coverage | Full (publishing, reviews, analytics, monetization, integrity…) | Good, but fragmented actions |
| Install size / ease | Homebrew / curl / go install | gem install + bundle |
| Windows support | Native | WSL or painful |

**Choose gpd when you want speed, security, and scriptability without the Ruby tax.**

---

## Quick Install

```bash
# macOS/Linux via Homebrew (10 seconds)
brew tap dl-alexandre/tap && brew install gpd

# OR macOS/Linux via curl
curl -fsSL https://raw.githubusercontent.com/dl-alexandre/Google-Play-Developer-CLI/main/install.sh | bash

# OR via Go
go install github.com/dl-alexandre/Google-Play-Developer-CLI/cmd/gpd@latest
```

**[View all installation options →](#installation)**

---

## Quick Start

```bash
# 1. Authenticate once (service account JSON)
gpd auth login --key service-account.json

# 2. Verify setup
gpd auth check --package com.example.app

# 3. Upload AAB to internal track – JSON output ready for scripts
gpd publish upload myapp.aab --package com.example.app --track internal --output json
```

**[Full auth guide →](#authentication)**

---

## Why gpd Over Fastlane?

<details>
<summary><b>Click to see why developers are switching</b></summary>

### Speed That Matters
- Cold start in <200ms vs Ruby's 2–10s boot time
- CI pipelines finish faster, saving compute costs
- Instant feedback during development

### Built for Modern Workflows
- JSON-first output designed for AI agents and automation
- Predictable exit codes for reliable scripting
- No browser-based auth interruptions

### Security-First Design
- Credentials stored in platform keychain (macOS Keychain, Linux Secret Service, Windows Credential Manager)
- Automatic PII redaction from all logs
- Service account keys never touch disk unencrypted

### Zero Dependencies
- Single static binary—no gemfile nightmares
- Works on Windows natively (no WSL required)
- Same behavior everywhere

### Full API Coverage
61+ commands covering:
- App publishing and release management
- Review monitoring and replies
- Android Vitals (crashes, ANRs)
- Monetization (IAPs, subscriptions)
- Play Integrity API
- Play Games Services
- Custom app publishing
- User permissions management

</details>

---

## AI Agent Integration

gpd is purpose-built for programmatic access by AI agents and automation:

```bash
# Example: Query reviews and get structured JSON for processing
gpd reviews list --package com.example.app --min-rating 1 --output json --pretty
```

### Agent skills pack

Installable ASC-style skills live under [`skills/`](skills/README.md). Point your agent at the skill folders (or copy/symlink them into your agent skills root):

| Skill | Path |
| --- | --- |
| Auth (service account, profiles, doctor/check) | [`skills/gpd-auth`](skills/gpd-auth/SKILL.md) |
| Release (validate, publish play, rollout) | [`skills/gpd-release`](skills/gpd-release/SKILL.md) |
| Reviews & vitals | [`skills/gpd-reviews-vitals`](skills/gpd-reviews-vitals/SKILL.md) |

See [`skills/README.md`](skills/README.md) for install notes. Prefer live `gpd <cmd> --help` over inventing flags.

**Key features for automation:**

- **Minified JSON by default** — single-line output for easy parsing
- **Predictable exit codes** — 0=success, 1-8=specific error types
- **Explicit flags** — no interactive prompts to hang scripts
- **No browser auth** — fully headless operation
- **Dry-run mode** — plan operations safely with `--dry-run`

### Sample JSON Output

```json
{
  "data": {
    "reviews": [
      {
        "reviewId": "12345",
        "authorName": "Jane D.",
        "comments": [{"text": "Great app!"}],
        "starRating": 5
      }
    ]
  },
  "error": null,
  "meta": {
    "durationMs": 145,
    "services": ["androidpublisher"],
    "nextPageToken": null,
    "warnings": []
  }
}
```

---

## Features

- **Fast**: Sub-200ms cold start, minimal memory usage
- **AI-Agent Friendly**: JSON-first output, predictable exit codes, explicit flags
- **Secure**: Platform-specific credential storage, comprehensive PII redaction
- **Cross-Platform**: Native macOS, Linux, and Windows support
- **Comprehensive**: Full API coverage for publishing, reviews, analytics, and monetization

---

## Installation

### Quick Install

```bash
# One-liner for macOS/Linux
brew tap dl-alexandre/tap && brew install gpd
```

### Homebrew (macOS/Linux)

```bash
brew tap dl-alexandre/tap
brew install gpd
```

### Install Script (macOS/Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/dl-alexandre/Google-Play-Developer-CLI/main/install.sh | bash
```

The install script downloads the release archive matching your OS/arch
(`gpd_<version>_<os>_<arch>.tar.gz`) and **requires SHA-256 verification** against
the release checksums file (`gpd_<version>_checksums.txt`, or `checksums.txt`).
If checksums cannot be downloaded or verified, install aborts unless you
explicitly opt out:

```bash
# Only if you understand the risk (e.g. air-gapped debug); not recommended
GPD_INSTALL_INSECURE=1 curl -fsSL https://raw.githubusercontent.com/dl-alexandre/Google-Play-Developer-CLI/main/install.sh | bash
```

### GitHub Actions (`setup-gpd`)

```yaml
- uses: dl-alexandre/Google-Play-Developer-CLI/.github/actions/setup-gpd@main
  with:
    version: v0.6.5   # pin for CI; use latest only for throwaway jobs
```

See [CI/CD integration](docs/examples/ci-cd-integration.md#install-gpd-in-ci-setup-gpd) for full examples.

### Go Install

```bash
go install github.com/dl-alexandre/Google-Play-Developer-CLI/cmd/gpd@latest
```

### Download Binary

Download the latest release from the [Releases](https://github.com/dl-alexandre/Google-Play-Developer-CLI/releases) page.

### Build from Source

```bash
git clone https://github.com/dl-alexandre/Google-Play-Developer-CLI.git
cd Google-Play-Developer-CLI
make build
```

---

## Authentication

Create a service account in Google Cloud Console with the Google Play Android Publisher API enabled, add it as a user in Play Console with access to the app, then choose one credential source:

```bash
# Option 1: Service account JSON in the environment
export GPD_SERVICE_ACCOUNT_KEY="$(cat /path/to/service-account.json)"

# Option 2: Save credentials from a key file
gpd auth login --key /path/to/service-account.json
gpd auth status

# Option 3: Application Default Credentials
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account.json
gpd auth status
```

### Verify Setup

```bash
# Check authentication status
gpd auth status

# Check permissions for a specific app
gpd auth check --package com.example.app

# Diagnose configuration issues
gpd config doctor
```

---

## Command Reference

### Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--package` | App package name | - |
| `--output` | Output format: json, table, markdown, csv, excel | table on TTY, json in pipes/CI (`GPD_DEFAULT_OUTPUT` overrides) |
| `--pretty` | Pretty print JSON output | false |
| `--timeout` | Network timeout | 30s |
| `--key-path` | Service account key file path | - |
| `--quiet` | Suppress stderr except errors | false |
| `-v, --verbose` | Enable verbose logging | false |
| `--profile` | Authentication profile name | - |
| `--store-tokens` | Token storage: auto, never, secure | auto |
| `--fields` | JSON field projection (comma-separated paths) | - |
| `--cache-dir` | Directory for temporary cache data (`GPD_CACHE_DIR`) | - |

Run `gpd version` to print version information.

### Command Namespaces

#### `gpd auth` - Authentication

```bash
gpd auth login ci --key sa.json               # Service account login and save the ci profile
gpd auth init ci --key sa.json                # Alias for auth login
gpd auth switch ci                            # Switch + persist active profile
gpd auth list                                 # List stored profiles
gpd auth status                               # Check authentication status
gpd auth check --package com.example.app      # Validate package API access
gpd auth logout                               # Clear session credentials
gpd auth doctor --refresh-check               # Sectioned auth diagnostics
gpd auth diagnose --refresh-check             # Alias for auth doctor
```

Profile resolution: `--profile` → `GPD_AUTH_PROFILE` → config `activeProfile` → `default`.

If your OAuth consent screen is in testing mode, refresh tokens can expire after 7 days and Google enforces a 100 refresh-token issuance cap per OAuth client. If you encounter repeated `invalid_grant` refresh failures, re-authenticate and revoke unused tokens in Google Cloud Console, or move the app to production.

More detail: [docs/auth-parity-guide.md](docs/auth-parity-guide.md).

#### `gpd config` - Configuration

```bash
gpd config init              # Initialize project configuration
gpd config doctor            # Diagnose configuration issues
gpd config path              # Show configuration file locations
gpd config get <key>         # Get a configuration value
gpd config set <key> <value> # Set a configuration value
gpd config completion bash   # Generate shell completions
```

#### `gpd apps` - App Discovery

```bash
# List apps in the developer account
gpd apps list

# Get app details by package
gpd apps get com.example.app
```

#### `gpd publish` - App Publishing

```bash
# Upload artifacts
gpd publish upload app.aab --package com.example.app

# List and inspect builds
gpd publish builds list --package ...
gpd publish builds get 123 --package ...
gpd publish builds expire 123 --package ... --confirm
gpd publish builds expire-all --package ... --confirm

# ASC beta-group compatibility workflow
gpd publish beta-groups list --package ...
gpd publish beta-groups get internal --package ...
gpd publish beta-groups add-testers internal --groups qa@example.com --package ...

# Create/update releases
gpd publish release --package ... --track internal --status draft
gpd publish release --package ... --track production --status inProgress --version-codes 123

# Release workflow mapping (ASC submit/versions parity)
gpd publish capabilities
# See docs/examples/release-workflow.md for the full workflow.

# Manage rollouts
gpd publish rollout --package ... --track production --percentage 10
gpd publish promote --package ... --from-track beta --to-track production
gpd publish halt --package ... --track production --confirm
gpd publish rollback --package ... --track production --confirm

# View status
gpd publish status --package ... --track production
gpd publish tracks --package ...
gpd publish capabilities

# Compare track state and monitor a rollout
gpd compare releases --packages com.example.app --packages com.example.other --track production
gpd monitor rollout --package com.example.app --track production --duration 2h --check-interval 10m

# Store listing
gpd publish listing update --package ... --locale en-US --title "My App"
gpd publish listing get --package ...
gpd publish listing delete --package ... --locale en-US --confirm
gpd publish listing delete --package ... --all --confirm

# Assets
gpd publish assets upload ./assets --package ...
gpd publish assets spec

# Testers
gpd publish testers list --package ... --track internal
gpd publish testers add --package ... --track internal --groups testers@example.com
gpd publish testers get --package ... --track internal
```

#### `gpd reviews` - Review Management

```bash
# List reviews with filtering
gpd reviews list --package ... --min-rating 1 --max-rating 3
gpd reviews list --package ... --include-review-text --scan-limit 200

# Reply to reviews
gpd reviews reply abc123 --package ... --text "Thank you!"
gpd reviews reply abc123 --package ... --template-file reply.txt

# Get a review
gpd reviews get abc123 --package ...

# Get the developer response for a review
gpd reviews response-get abc123 --package ...
```

#### `gpd purchases` - Purchase Verification

```bash
# Verify a purchase token
# Set PURCHASE_TOKEN to the token returned by your app first.
gpd purchases verify --package ... --token "$PURCHASE_TOKEN" --product-id sku123

# View capabilities
gpd purchases capabilities
```

#### `gpd analytics` - App Analytics

```bash
# Query analytics data (vitals metrics)
gpd analytics query --package ... --metrics crashRate --start-date 2024-01-01 --end-date 2024-01-31

# View capabilities
gpd analytics capabilities
```

#### `gpd vitals` - Android Vitals

```bash
# Query crash data
gpd vitals crashes --package ... --start-date 2024-01-01 --end-date 2024-01-31

# Query ANR data
gpd vitals anrs --package ... --start-date 2024-01-01 --end-date 2024-01-31

# View capabilities
gpd vitals capabilities
```

#### `gpd monetization` - In-App Products

```bash
# List products
gpd monetization products list --package ...

# Get product details
gpd monetization products get sku123 --package ...

# Create/update products
gpd monetization products create --package ... --product-id sku123 --type managed

# List subscriptions (read-only)
gpd monetization subscriptions list --package ...

# Manage offers
gpd monetization offers list sub123 base-plan-id --package ...
gpd monetization offers get sub123 base-plan-id offer123 --package ...

# Manage base plans
gpd monetization base-plans activate sub123 base-plan-id --package ...
gpd monetization base-plans deactivate sub123 base-plan-id --package ...
```

#### `gpd custom-app` - Custom App Publishing

The namespace is present in help, but the current CLI has no custom app
subcommands implemented.

#### `gpd games` - Play Games Services

```bash
# Show the operations exposed by this CLI build
gpd games capabilities

# These commands change player data or visibility.
gpd games achievements reset achievement-id
gpd games events reset event-id
gpd games scores reset leaderboard-id
gpd games players hide player-id --application-id application-id
gpd games players unhide player-id --application-id application-id
```

The `grouping` and `migrate` namespaces are also present in help, but the
current CLI has no subcommands implemented for them.

#### `gpd integrity` - Play Integrity API

```bash
# Set INTEGRITY_TOKEN to the value returned by your app before running.
gpd integrity decode "$INTEGRITY_TOKEN"
```

#### `gpd permissions` - Permissions Management

```bash
# Manage developer account users
gpd permissions users list
gpd permissions users add --email user@example.com --role viewer
gpd permissions users remove --email user@example.com

# Manage app-level permission grants
gpd permissions grants list --email user@example.com
gpd permissions grants add --package com.example.app --email user@example.com --grant CAN_REPLY_TO_REVIEWS
gpd permissions grants remove --package com.example.app --email user@example.com --grant CAN_REPLY_TO_REVIEWS

# List supported permission names
gpd permissions list
```

#### `gpd recovery` - App Recovery

```bash
# List recovery actions
gpd recovery list --package ...

# Create a recovery action
gpd recovery create --package com.example.app --type rollback --target 123 --reason "Replace the affected release"

# Deploy a draft recovery action by its numeric ID
gpd recovery deploy 123 --package com.example.app

# Cancel a recovery action
gpd recovery cancel 123 --package com.example.app --reason "Recovery no longer needed"
```

---

## Output Format

All commands output JSON with a consistent envelope structure:

```json
{
  "data": { ... },
  "error": null,
  "meta": {
    "noop": false,
    "durationMs": 150,
    "services": ["androidpublisher"],
    "nextPageToken": "...",
    "warnings": []
  }
}
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General API error |
| 2 | Authentication failure |
| 3 | Permission denied |
| 4 | Validation error |
| 5 | Rate limited |
| 6 | Network error |
| 7 | Not found |
| 8 | Conflict |

---

## Configuration

Configuration files are stored in OS-appropriate locations:

| OS | Config Directory | Cache Directory |
|----|------------------|-----------------|
| macOS | `~/Library/Application Support/gpd` | `~/Library/Caches/gpd` |
| Linux | `~/.config/gpd` | `~/.cache/gpd` |
| Windows | `%APPDATA%\gpd` | `%LOCALAPPDATA%\gpd` |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `GPD_SERVICE_ACCOUNT_KEY` | Service account JSON key content |
| `GPD_PACKAGE` | Default package name |
| `GPD_TIMEOUT` | Network timeout |
| `GOOGLE_APPLICATION_CREDENTIALS` | Path to service account key file |

---

## Shell Completion

Generate shell completion scripts:

```bash
# Bash
gpd config completion bash > /etc/bash_completion.d/gpd

# Zsh
gpd config completion zsh > "${fpath[1]}/_gpd"

# Fish
gpd config completion fish > ~/.config/fish/completions/gpd.fish
```

---

## Security

- Credentials are stored in platform-specific secure storage (Keychain, Secret Service, Credential Manager)
- PII is automatically redacted from logs
- Service account keys are never stored in configuration files
- All API communications use HTTPS with certificate validation

---

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

---

## Support

**⭐ Star this repo** if it saves you time in CI/CD pipelines.

**🐛 Open an issue** for bugs or feature requests.

**💙 Sponsor** if gpd helps your business—sponsors get priority support.

---

## Related Projects

- [App Store Connect CLI](https://github.com/ittybittyapps/appstoreconnect-cli) - Similar tool for iOS/macOS apps
- [fastlane](https://fastlane.tools/) - Automation for iOS and Android
- [gradle-play-publisher](https://github.com/Triple-T/gradle-play-publisher) - Gradle plugin for Android publishing

---

## App Store Connect CLI Parity

Coming from [App Store Connect CLI](https://github.com/rorkai/App-Store-Connect-CLI)? Start here:

- [docs/asc-parity.md](docs/asc-parity.md) — feature parity matrix (verified against live help)
- [docs/auth-parity-guide.md](docs/auth-parity-guide.md) — auth migration + profiles
- [docs/asc-workflow-mapping.md](docs/asc-workflow-mapping.md) — release/build/metadata workflows
- [docs/COMMANDS.md](docs/COMMANDS.md) — generated command taxonomy (`make generate-command-docs`)

High-level Play ship ergonomics:

```bash
gpd validate --package com.example.app --file ./app.aab --dry-run
gpd publish play ./app.aab --package com.example.app --track internal --dry-run
```

---

## License

MIT License - see [LICENSE](LICENSE) for details.
