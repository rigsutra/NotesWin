# NotesWin

A small, fast, **native Windows** notes app — multi-tab editing, dark theme, and
a single **~4.8 MB** executable with no runtime dependencies.

[![CI](https://github.com/rigsutra/NotesWin/actions/workflows/ci.yml/badge.svg)](https://github.com/rigsutra/NotesWin/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6.svg)](#)

> Built with Go and [lxn/walk](https://github.com/lxn/walk), which uses
> Windows' own UI controls. Nothing is bundled, so the app is tiny and feels
> native — no Electron, no embedded browser, no GPU renderer.

## Features

- 🗂️ **Multiple notes in tabs** — `Ctrl+N` new, `Ctrl+W` close
- 📂 **Open / Save / Save As** with the native file dialogs (which include a
  **search box**, so you can find files by name) — `Ctrl+O`, `Ctrl+S`
- 🌙 **Dark theme** throughout — title bar, menu, toolbar, tabs, and editor
- 🪶 **Tiny & native** — ~4.8 MB, single exe, no install required, no admin rights

## Install

Download `NotesWin.exe` from the [Releases](https://github.com/rigsutra/NotesWin/releases)
page and run it. That's it — no installer needed.

To make it appear in the Start Menu and pin it to the taskbar:

```powershell
# Copy to a per-user Programs folder
$destDir = Join-Path $env:LOCALAPPDATA "Programs\NotesWin"
New-Item -ItemType Directory -Force -Path $destDir | Out-Null
Copy-Item "NotesWin.exe" -Destination $destDir -Force

# Create a Start Menu shortcut
$exe = Join-Path $destDir "NotesWin.exe"
$lnk = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\NotesWin.lnk"
$ws  = New-Object -ComObject WScript.Shell
$sc  = $ws.CreateShortcut($lnk)
$sc.TargetPath = $exe; $sc.WorkingDirectory = $destDir
$sc.IconLocation = "$exe,0"; $sc.Save()
```

Then press the Windows key, type **"NotesWin"**, right-click → **Pin to taskbar**.
(Windows doesn't allow apps to pin themselves, so that final click is yours.)

## Build from source

Requires **Go 1.24+** and a **C compiler** (gcc / MinGW — `walk` uses cgo).

```powershell
git clone https://github.com/rigsutra/NotesWin.git
cd NotesWin

go run .                                                    # run from source
go test ./...                                               # run tests
go build -ldflags="-s -w -H=windowsgui" -o "NotesWin.exe" . # release build
```

- `-s -w` strips debug symbols (smaller binary).
- `-H=windowsgui` builds a GUI app, so no console window opens.

> `walk` needs an embedded application manifest to start; the compiled resource
> (`rsrc.syso`) is committed. If you change `notes.manifest` or the icon,
> regenerate it (needs `go install github.com/akavel/rsrc@latest`):
>
> ```powershell
> go run gen_ico.go
> rsrc -manifest notes.manifest -ico Icon.ico -o rsrc.syso
> ```

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for
setup, coding style, and the pull-request process, and note our
[Code of Conduct](CODE_OF_CONDUCT.md).

- 🐛 [Report a bug](https://github.com/rigsutra/NotesWin/issues/new?template=bug_report.md)
- ✨ [Request a feature](https://github.com/rigsutra/NotesWin/issues/new?template=feature_request.md)

A core goal is to **stay small and native** — please avoid heavy dependencies.

## Project layout

| Path             | Purpose                                                      |
| ---------------- | ------------------------------------------------------------ |
| `main.go`        | UI: window, menu, toolbar, tabs, dark theme, file handlers   |
| `notes.go`       | Pure file helpers (`readNote`, `writeNote`, `toCRLF`)        |
| `main_test.go`   | Unit tests for the file helpers                              |
| `notes.manifest` | Win32 manifest (Common Controls v6 + DPI awareness)          |
| `gen_ico.go`     | Standalone generator for `Icon.ico` (`//go:build ignore`)    |
| `rsrc.syso`      | Compiled resource (manifest + icon) linked into the exe      |

## Platform support

NotesWin is **Windows-only** by design — it uses native Win32 controls via
`walk`. macOS/Linux are not supported.

## License

[MIT](LICENSE) © 2026 Ashish Singh
