<p align="center">
  <img src="./assets/SyncaWhite.png" alt="Synca Logo" width="600"/>
</p>

<p align="center">
  <b>Google Drive file synchronization for Linux and Windows</b><br/>
  Simple, lightweight, and open source — your Google Drive folders, right on your desktop
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-Released-green"/>
  <img src="https://img.shields.io/badge/license-MIT-green"/>
  <img src="https://img.shields.io/badge/go-1.26+-00ADD8"/>
  <img src="https://img.shields.io/badge/tauri-2.x-FFC131"/>
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20windows-lightgrey"/>
  <img src="https://github.com/bryanrafaelbueno/synca/actions/workflows/ci.yml/badge.svg"/>
</p>

## 📦 Download (Release)

👉 A compiled **version is already available on GitHub Releases**.

You can download ready-to-use builds for Linux and Windows without building from source:

➡️ https://github.com/bryanrafaelbueno/synca/releases

---

## 🎬 Demo

<p align="center">
  <a href="https://bryanrafaelbueno.github.io/Synca-website/assets/synca-demo.mp4">
    <img src="https://bryanrafaelbueno.github.io/Synca-website/assets/synca-demo.gif" alt="20-second Synca demo" width="560"/>
  </a>
</p>

A 20-second overview: pick a folder, sync it with Google Drive, and see storage, progress, and the last sync in the app. [Watch the MP4](https://bryanrafaelbueno.github.io/Synca-website/assets/synca-demo.mp4) · [Download v1.0.1](https://github.com/bryanrafaelbueno/Synca/releases/tag/v1.0.1)

---

## ✨ What is Synca?

**Synca** is a sync client that automatically connects your local folders to Google Drive.

It runs silently in the background (daemon), detects file changes, and keeps everything synchronized in real time.

💡 Ideal for anyone who wants their Drive folders available locally without a subscription, a browser tab, or a Synca account.

---

## 🚀 Features

- 🔄 Automatic synchronization (near real-time)
- 📂 Recursive folder monitoring
- ⚡ Low memory usage (Go + Tauri)
- 🔐 Secure Google login (OAuth2)
- 🧠 Intelligent conflict resolution
- 📡 Real-time communication (WebSocket)
- 🖥️ Lightweight native interface
- 🪟 Windows and Linux support

---

## 🧠 How it works


```

You save a file
↓
Synca detects the change
↓
Processes in background
↓
Uploads to Google Drive
↓
Interface updates automatically

```

---

## 📁 Project Structure

```

synca/
├── assets/                  # Logos and visual resources
├── bin/                     # Compiled daemon binaries
├── daemon/                  # Go backend (sync daemon)
│   ├── cmd/synca/           # CLI entrypoint
│   └── internal/            # Internal logic (watcher, sync, API)
├── desktop/                 # Desktop app (Tauri + React)
│   ├── ui/                  # React frontend (components, hooks, store)
│   ├── src-tauri/           # Tauri Rust backend (this name is required)
│   ├── index.html           # Vite entrypoint
│   ├── vite.config.ts       # Vite configuration
│   └── package.json         # Frontend dependencies
├── Makefile                 # Build, dev, and release commands
└── README.md

````

---

## 📦 Installation

### Arch Linux (AUR)

If you are using Arch Linux, you can install Synca via the AUR using a helper like `yay`:

```bash
yay -S synca-bin

or

yay -S synca
```

The bin downloads the AppImage and put on the /usr/bin/, more easy to install.

The synca one, automatically handle all dependencies, build the project from source, and set up the systemd user service.

---

### Manual Installation (From Source)

#### 1. Setup Environment
Ensure you have **Go**, **Rust**, and **Node.js** installed (see [Developer Guide](#-developer-guide--portability) for details).

```bash
git clone https://github.com/bryanrafaelbueno/synca
cd synca

# Configure credentials for development
# Release builds use the committed public OAuth client ID and embed the
# desktop client secret at compile time from the GOOGLE_CLIENT_SECRET
# Actions secret; development builds may override with a local .env file:
cp .env.example .env
# Edit .env and add your own GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET
# (optional for development). Google requires the client secret at its token
# endpoint even for desktop-app clients; the runtime value in .env wins over
# any value embedded at build time.

make setup
```

#### 2. Run in Development Mode
This will build the backend and start the frontend with hot-reload enabled.

```bash
make dev
```

#### 3. Setup Synchronization
1.  **Login**: Click **"Log in to Google Drive"** in the app.
2.  **Add Folders**: Use the **"+"** button in the sidebar to select local folders you want to sync.
3.  **Monitor**: Everything will now sync automatically in the background.

---

## 🖥️ Interface

<img width="1882" height="1011" alt="image" src="https://github.com/user-attachments/assets/43f39ece-8182-4c15-833d-c25428eaf677" />

---

## ⚙️ Configuration

File Location:
- **Linux**: `~/.config/synca/config.json`
- **Windows**: `%APPDATA%\synca\config.json` (e.g. `C:\Users\Username\AppData\Roaming\synca\config.json`)

The desktop app now exposes much of this configuration through the Settings page, including account details, language, proxy options, ignored folders, and startup behavior.

Example `config.json`:

```json
{
  "ws_addr": "localhost:7373",
  "watch_paths": [],
  "ignored_folders": [
    "node_modules",
    ".git"
  ],
  "proxy": {
    "mode": "system",
    "type": "socks",
    "host": "",
    "port": "8888",
    "username": "",
    "password": "",
    "insecure_skip_verify": true
  },
  "token_file": "/home/Username/.config/synca/token.json",
  "cred_file": "/home/Username/.config/synca/credentials.json",
  "conflict_dir": "/home/Username/.config/synca/conflicts",
  "log_level": "info"
}
```

---

## 🔄 Sync Modes

Synca supports flexible synchronization strategies configured per watched directory:

| Mode | Direction | Description |
| ---- | --------- | ----------- |
| **Two-Way** (`two_way`) | `Local ⇄ Drive` | Bidirectional sync. Local and remote changes are kept in full alignment. Conflicts are handled automatically. |
| **Upload Only** (`upload_only`) | `Local → Drive` | Unidirectional upload. Local events are mirrored to Google Drive. Remote changes are ignored. |
| **Download Only** (`download_only`) | `Drive → Local` | Unidirectional download. Remote files are synced to local disk. Local changes/deletions are ignored. |

---

## ⚔️ File Conflicts

When using **Two-Way** sync, conflicts are intelligently detected and resolved based on one of the following strategies:

| Strategy   | Behavior                    |
| ---------- | --------------------------- |
| KeepBoth   | Creates duplicate with modified timestamp (default) |
| NewerWins  | Retains the file with the most recent modification time |
| LocalWins  | Keeps the local version, overwriting remote |
| RemoteWins | Keeps the remote version, updating local disk |

---

## 🛠️ CLI

```bash
synca daemon
synca connect google-drive
synca watch ~/folder
synca status
```

---

## 🧱 Stack

* Backend: Go
* Watcher: fsnotify (inotify)
* Frontend: Tauri + React
* State: Zustand
* Communication: WebSocket

---

## 🤝 Contributing

1. Fork the project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 🛠️ Developer Guide & Portability

If you are setting up Synca on a new machine, follow this checklist to ensure you have everything needed to compile and run the project.

### 1. Core Prerequisites
The following compilers and runtimes must be installed on your system. CI pins the same versions; a mismatch is a release gate failure (see `scripts/check-versions.sh`):
- **Go 1.26+**: [Download Go](https://go.dev/dl/)
- **Rust 1.96.0** (pinned; newer stable may work but the pinned version is the CI baseline): [Install Rust](https://rustup.rs/)
- **Node.js 24 & NPM**: [Download Node.js](https://nodejs.org/)

### 2. System Dependencies (Linux)
Tauri requires several development headers. On Ubuntu/Debian, install them with:
```bash
sudo apt update
sudo apt install libwebkit2gtk-4.1-dev build-essential curl wget file libssl-dev libgtk-3-dev libayatana-appindicator3-dev librsvg2-dev
```

### 3. Build Tools
- **Linux**: `make`, `gcc`, `pkg-config`.
- **Windows**: Use **Git Bash** (recommended) or install `make` via [Chocolatey](https://chocolatey.org/) (`choco install make`).

### 4. Cross-platform Bundling
- **Windows Setup**: To build the `.exe` installer, you need **NSIS**.
- **Windows from Linux**: Install `mingw-w64` and `nsis` (`sudo apt install nsis mingw-w64`), and then run "rustup target add x86_64-pc-windows-gnu" to add the windows builder to rust.
- **AppImage**: Download [linuxdeploy](https://github.com/linuxdeploy/linuxdeploy) and add it to your PATH or a `tools/` folder.

---

## 🏗️ Quick Setup Checklist
1.  **Verify Environment**: Run `make check-deps` to see if anything is missing.
2.  **Install Dependencies**: Run `make setup`.
3.  **Run Dev Mode**: Run `make dev`.
4.  **Build Release**: Run `make release-linux` or `make release-windows`.

---

## 🧪 Running Tests

All test suites live in the repository and run exactly as CI does. From the project root:

```bash
make test
```

This runs the version-consistency contract check, the Go daemon tests (fmt, vet, unit, race), the Rust host gates (fmt, clippy, tests), and the frontend build with dependency audit. Individual layers:

```bash
make test-go          # daemon: gofmt, go vet, go test, go test -race
make test-rust        # desktop/src-tauri: cargo fmt, clippy -D warnings, cargo test
make test-frontend    # desktop: npm ci, npm run build, npm audit
make test-contracts   # scripts/check-versions.sh
```

Static analysis and vulnerability scans additionally run in CI: `staticcheck`, `govulncheck` (Go), `npm audit` (frontend), plus secret scanning (gitleaks), workflow lint (actionlint), and shellcheck.

---

## 📄 License

MIT © Synca Contributors

---

## ☕ Support the project
If this project helps you, consider supporting development: </br>
<a href="https://www.buymeacoffee.com/bryanrafaelbueno" target="_blank"><img src="https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png" alt="Buy Me A Coffee" style="height: 41px !important;width: 174px !important;box-shadow: 0px 3px 2px 0px rgba(190, 190, 190, 0.5) !important;-webkit-box-shadow: 0px 3px 2px 0px rgba(190, 190, 190, 0.5) !important;" ></a> </br>

---
<p align="center">
<a href="https://feitonobrasil.dev.br" aria-label="Feito no Brasil">
  <img src="https://selo.feitonobrasil.dev.br/pt-br/branco-colorido/1x.svg" alt="Feito no Brasil" width="250" height="120" loading="lazy" />
</a>

</p>
