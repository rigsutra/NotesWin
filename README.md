# Notes App

A small, **native Windows** multi-tab notes editor built with
[lxn/walk](https://github.com/lxn/walk). It uses the operating system's built-in
controls, so the whole app is a single **~4.8 MB** executable with no runtime
dependencies.

> Previously this app was built with [Fyne](https://fyne.io/). Fyne bundles its
> own GPU renderer, font engine, and image codecs, which made the binary ~50 MB
> (≈24 MB stripped). To get under 10 MB it was rewritten on `walk`, which draws
> with native Win32 widgets and bundles nothing — hence the ~10x size drop.

## Features

- Multiple notes open at once in tabs (**Ctrl+N** new, **Ctrl+W** close tab)
- **Open** (**Ctrl+O**) and **Save** / **Save As** (**Ctrl+S**) via the native
  Windows file dialogs — which include a search box, so you can find files by name
- Word-wrapped multiline editing with a scrollbar
- Toolbar + File menu

## Requirements

| To...                     | You need                                                            |
| ------------------------- | ------------------------------------------------------------------- |
| **Run the built app**     | Just `Notes App.exe` (and `Icon.ico` beside it for the window icon). No install, no admin rights. |
| **Build from source**     | Go 1.24+ and a C compiler (gcc/MinGW — `walk` uses cgo).            |
| **Embed icon + manifest** | The `rsrc` tool: `go install github.com/akavel/rsrc@latest`         |

## Build

`walk` **requires an application manifest** (for Common Controls v6) or it will
crash on startup. The manifest and icon are compiled into the exe via a
`.syso` resource file, which `go build` links automatically.

```powershell
# 1. (Re)generate the icon — only needed if you change the icon design
go run gen_ico.go                         # writes Icon.ico

# 2. Embed the manifest + icon into a resource object (one-time, or after edits)
$env:PATH += ";$(go env GOPATH)\bin"
rsrc -manifest notes.manifest -ico Icon.ico -o rsrc.syso

# 3. Build a small, GUI-mode (no console window) executable
go build -ldflags="-s -w -H=windowsgui" -o "Notes App.exe" .
```

- `-s -w` strips debug symbols/DWARF (smaller binary).
- `-H=windowsgui` makes it a GUI app so no console window opens.

Run the tests with:

```powershell
go test ./...
```

## Install on Windows + pin to taskbar

1. Copy the exe (and icon) to a stable per-user Programs folder:

   ```powershell
   $destDir = Join-Path $env:LOCALAPPDATA "Programs\Notes App"
   New-Item -ItemType Directory -Force -Path $destDir | Out-Null
   Copy-Item "Notes App.exe","Icon.ico" -Destination $destDir -Force
   ```

2. Create a Start Menu shortcut (makes it searchable and pinnable):

   ```powershell
   $exe = Join-Path $destDir "Notes App.exe"
   $lnk = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Notes App.lnk"
   $ws  = New-Object -ComObject WScript.Shell
   $sc  = $ws.CreateShortcut($lnk)
   $sc.TargetPath       = $exe
   $sc.WorkingDirectory = $destDir
   $sc.IconLocation     = "$exe,0"
   $sc.Description       = "Notes App"
   $sc.Save()
   ```

3. **Pin to taskbar (manual final step):** press the Windows key, type
   **"Notes App"**, right-click the result → **Pin to taskbar**.

   > Windows does not allow apps/scripts to pin themselves to the taskbar, so
   > this last click is done by you. Everything before it is automated above.

### Uninstall

```powershell
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\Programs\Notes App"
Remove-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Notes App.lnk"
```

## Project layout

| Path              | Purpose                                                         |
| ----------------- | --------------------------------------------------------------- |
| `main.go`         | UI: window, menu, toolbar, tabs, file open/save handlers        |
| `notes.go`        | Pure file helpers (`readNote`, `writeNote`, `toCRLF`)           |
| `main_test.go`    | Unit tests for the file helpers                                 |
| `notes.manifest`  | Win32 manifest (Common Controls v6 + DPI awareness) — required  |
| `gen_ico.go`      | Standalone generator for `Icon.ico` (`//go:build ignore`)       |
| `Icon.ico`        | App icon                                                        |
| `rsrc.syso`       | Compiled resource (manifest + icon) linked into the exe         |
