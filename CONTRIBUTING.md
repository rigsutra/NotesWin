# Contributing to NotesWin

Thanks for your interest in contributing! NotesWin is a small, native Windows
notes app written in Go with [lxn/walk](https://github.com/lxn/walk).
Contributions of all kinds are welcome — bug reports, features, docs, and code.

## Ways to contribute

- **Report a bug** — open an issue using the Bug Report template.
- **Suggest a feature** — open an issue using the Feature Request template.
- **Send a pull request** — fix a bug or build a feature (see below).
- **Improve the docs** — typos and clarifications are valid PRs too.

## Development setup

You'll need (Windows only — `walk` uses native Win32 controls):

- **Go 1.24+**
- **A C compiler (gcc / MinGW)** — `walk` uses cgo. [MSYS2](https://www.msys2.org/) works well.
- **The `rsrc` tool** (only if you change the icon or manifest):
  `go install github.com/akavel/rsrc@latest`

Clone and build:

```powershell
git clone https://github.com/rigsutra/NotesWin.git
cd NotesWin

go run .                                              # run from source
go test ./...                                         # run tests
go build -ldflags="-s -w -H=windowsgui" -o "NotesWin.exe" .   # release build
```

> `walk` requires the embedded application manifest (`rsrc.syso`) to start. It's
> committed to the repo. If you change `notes.manifest` or `Icon.ico`, regenerate
> it:
>
> ```powershell
> go run gen_ico.go                                          # regenerate Icon.ico
> rsrc -manifest notes.manifest -ico Icon.ico -o rsrc.syso   # rebuild resource
> ```

## Project layout

| Path             | Purpose                                                      |
| ---------------- | ------------------------------------------------------------ |
| `main.go`        | UI: window, menu, toolbar, tabs, dark theme, file handlers   |
| `notes.go`       | Pure file helpers (`readNote`, `writeNote`, `toCRLF`)        |
| `main_test.go`   | Unit tests for the file helpers                              |
| `notes.manifest` | Win32 manifest (Common Controls v6 + DPI awareness)          |
| `gen_ico.go`     | Standalone generator for `Icon.ico` (`//go:build ignore`)    |
| `rsrc.syso`      | Compiled resource (manifest + icon) linked into the exe      |

## Pull request guidelines

1. **Fork** the repo and create a branch from `main`
   (e.g. `git checkout -b fix/save-crash`).
2. Keep changes focused — one logical change per PR.
3. **Run `go test ./...` and `gofmt -w .`** before committing. CI/reviewers
   expect formatted, passing code.
4. Add or update tests for any behavior change. Logic that can be unit-tested
   lives in `notes.go`-style pure functions — prefer putting testable logic there
   rather than inside UI callbacks.
5. Write a clear PR description: what changed and why. Link the issue it closes
   (`Closes #123`).
6. By submitting a PR you agree your contribution is licensed under the project's
   [MIT License](LICENSE).

## Coding style

- Standard Go style — `gofmt` is the source of truth.
- Match the surrounding code's naming and comment density.
- Keep the binary small: avoid pulling in heavy dependencies. Staying native and
  lightweight (a few MB) is a core goal of this project.

## Reporting security issues

Please **do not** open a public issue for security vulnerabilities. Instead,
email the maintainer at ashishsingh92003@gmail.com with details.

Happy hacking! 🗒️
