# Claude Saver

Local token-compression helper for **claude.ai** — zero-cost setup for Windows and Chromium browsers.

## Quick Setup (Non-Tech Users)
1. **Windows Daemon:** Download `ClaudeSaver-Setup.exe` from [Releases](https://github.com/molong2822/claude-saver/releases/latest) and run it (installs to `%LOCALAPPDATA%\ClaudeSaver` and adds a Startup entry).
2. **Browser Extension:** Install from **Microsoft Edge Add-ons** or **Opera Add-ons** (add your store URLs once approved), or load `dist\claude-saver-extension.zip` unpacked during testing.

## Features
- Local Go daemon on `127.0.0.1:4949` with `/health`, `/stats`, and `/compress`
- Tier 2 compression: progress-bar trimming, near-duplicate timestamp collapsing, and stack-trace folding
- Dark popup UI with Claude orange (`#d97757`) status indicator and persistent Tier 1 / Tier 2 toggle

## Privacy
See [PRIVACY.md](PRIVACY.md).
