package main

import (
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
)

// Dark theme colors.
var (
	colorBG   = walk.RGB(32, 32, 32)    // window / editor background
	colorText = walk.RGB(220, 220, 220) // editor text
)

// darkBrush returns a shared solid brush for dark backgrounds, created lazily
// once walk is initialized.
var sharedDarkBrush *walk.SolidColorBrush

func darkBrush() *walk.SolidColorBrush {
	if sharedDarkBrush == nil {
		sharedDarkBrush, _ = walk.NewSolidColorBrush(colorBG)
	}
	return sharedDarkBrush
}

// note holds the state for one open tab.
type note struct {
	page *walk.TabPage
	edit *walk.TextEdit
	path string // file on disk, empty if never saved
}

var (
	mw        *walk.MainWindow
	tabWidget *walk.TabWidget
	notes     = map[*walk.TabPage]*note{}
)

func main() {
	// Opt the whole process into dark mode (dark scrollbars, context menus,
	// tab strip). Must run before any window is created.
	enableAppDarkMode()

	if err := buildUI(); err != nil {
		log.Fatal(err)
	}

	// Dark title bar (Windows 10 1809+ / Windows 11) + dark-themed controls.
	enableDarkTitleBar(mw.Handle())
	setDarkControlTheme(tabWidget.Handle())

	// Start with one empty note.
	if err := addNote("New Note", "", ""); err != nil {
		log.Fatal(err)
	}

	mw.Run()
}

func buildUI() error {
	return MainWindow{
		AssignTo:   &mw,
		Title:      "Notes App",
		Icon:       appIcon(),
		Size:       Size{Width: 800, Height: 600},
		Background: SolidColorBrush{Color: colorBG},
		Layout:     VBox{MarginsZero: true},
		MenuItems: []MenuItem{
			Menu{
				Text: "&File",
				Items: []MenuItem{
					Action{Text: "&New", Shortcut: Shortcut{Modifiers: walk.ModControl, Key: walk.KeyN}, OnTriggered: func() { _ = addNote("New Note", "", "") }},
					Action{Text: "&Open...", Shortcut: Shortcut{Modifiers: walk.ModControl, Key: walk.KeyO}, OnTriggered: openNote},
					Action{Text: "&Save", Shortcut: Shortcut{Modifiers: walk.ModControl, Key: walk.KeyS}, OnTriggered: saveNote},
					Action{Text: "Save &As...", OnTriggered: saveNoteAs},
					Separator{},
					Action{Text: "&Close Tab", Shortcut: Shortcut{Modifiers: walk.ModControl, Key: walk.KeyW}, OnTriggered: closeActiveTab},
					Action{Text: "E&xit", OnTriggered: func() { mw.Close() }},
				},
			},
		},
		ToolBar: ToolBar{
			ButtonStyle: ToolBarButtonTextOnly,
			Items: []MenuItem{
				Action{Text: "New", OnTriggered: func() { _ = addNote("New Note", "", "") }},
				Action{Text: "Open", OnTriggered: openNote},
				Action{Text: "Save", OnTriggered: saveNote},
			},
		},
		Children: []Widget{
			TabWidget{AssignTo: &tabWidget},
		},
	}.Create()
}

// addNote creates a new tab with the given title and content, selects it, and
// records it in the notes map.
func addNote(title, content, path string) error {
	page, err := walk.NewTabPage()
	if err != nil {
		return err
	}
	page.SetTitle(title)
	if err := page.SetLayout(walk.NewVBoxLayout()); err != nil {
		return err
	}
	page.SetBackground(darkBrush())

	edit, err := walk.NewTextEditWithStyle(page, win.WS_VSCROLL)
	if err != nil {
		return err
	}
	edit.SetBackground(darkBrush())
	edit.SetTextColor(colorText)
	setDarkControlTheme(edit.Handle()) // dark scrollbar
	if err := edit.SetText(toCRLF(content)); err != nil {
		return err
	}

	notes[page] = &note{page: page, edit: edit, path: path}

	if err := tabWidget.Pages().Add(page); err != nil {
		return err
	}
	return tabWidget.SetCurrentIndex(tabWidget.Pages().Len() - 1)
}

// activeNote returns the note backing the currently selected tab, or nil.
func activeNote() *note {
	idx := tabWidget.CurrentIndex()
	if idx < 0 || idx >= tabWidget.Pages().Len() {
		return nil
	}
	return notes[tabWidget.Pages().At(idx)]
}

func openNote() {
	dlg := &walk.FileDialog{
		Title:  "Open Note",
		Filter: "Text Files (*.txt;*.md)|*.txt;*.md|All Files (*.*)|*.*",
	}
	ok, err := dlg.ShowOpen(mw)
	if err != nil {
		showError(err)
		return
	}
	if !ok { // user cancelled
		return
	}

	content, err := readNote(dlg.FilePath)
	if err != nil {
		showError(err)
		return
	}
	_ = addNote(filepath.Base(dlg.FilePath), content, dlg.FilePath)
}

func saveNote() {
	n := activeNote()
	if n == nil {
		return
	}
	if n.path == "" {
		saveNoteAs()
		return
	}
	if err := writeNote(n.path, n.edit.Text()); err != nil {
		showError(err)
	}
}

func saveNoteAs() {
	n := activeNote()
	if n == nil {
		return
	}
	dlg := &walk.FileDialog{
		Title:  "Save Note As",
		Filter: "Text Files (*.txt)|*.txt|All Files (*.*)|*.*",
	}
	ok, err := dlg.ShowSave(mw)
	if err != nil {
		showError(err)
		return
	}
	if !ok {
		return
	}

	path := dlg.FilePath
	if filepath.Ext(path) == "" {
		path += ".txt"
	}
	if err := writeNote(path, n.edit.Text()); err != nil {
		showError(err)
		return
	}
	n.path = path
	n.page.SetTitle(filepath.Base(path))
}

// closeActiveTab removes the selected tab and drops its backing note so the
// notes map doesn't retain closed tabs.
func closeActiveTab() {
	n := activeNote()
	if n == nil {
		return
	}
	tabWidget.Pages().Remove(n.page)
	delete(notes, n.page)
	n.page.Dispose()
}

func showError(err error) {
	walk.MsgBox(mw, "Error", err.Error(), walk.MsgBoxIconError)
}

// enableDarkTitleBar asks the desktop window manager to render the window's
// title bar in dark mode. Uses DwmSetWindowAttribute with
// DWMWA_USE_IMMERSIVE_DARK_MODE; the attribute id changed between Windows 10
// builds (19 before 20H1, 20 after), so we try both. Failure is harmless.
func enableDarkTitleBar(hwnd win.HWND) {
	proc := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	enabled := int32(1)
	for _, attr := range []uintptr{20, 19} {
		proc.Call(
			uintptr(hwnd),
			attr,
			uintptr(unsafe.Pointer(&enabled)),
			unsafe.Sizeof(enabled),
		)
	}
	// Force the non-client area (title bar) to repaint so the change shows.
	win.SetWindowPos(hwnd, 0, 0, 0, 0, 0,
		win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)
}

// enableAppDarkMode opts the process into dark mode via the undocumented
// uxtheme export SetPreferredAppMode (ordinal 135, Windows 10 1903+). This
// gives dark scrollbars, context menus and themed common controls. Best-effort.
func enableAppDarkMode() {
	ux := syscall.NewLazyDLL("uxtheme.dll")
	if p := ux.NewProc("#135"); p.Find() == nil {
		const forceDark = 2
		p.Call(uintptr(forceDark))
	}
	if p := ux.NewProc("#136"); p.Find() == nil { // FlushMenuThemes
		p.Call()
	}
}

// setDarkControlTheme applies the Explorer dark theme to a native control
// (e.g. the tab strip and its scrollbars). Best-effort; failure is harmless.
func setDarkControlTheme(hwnd win.HWND) {
	proc := syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
	name, _ := syscall.UTF16PtrFromString("DarkMode_Explorer")
	proc.Call(uintptr(hwnd), uintptr(unsafe.Pointer(name)), 0)
}

// appIcon loads Icon.ico next to the executable, if present. A missing icon is
// not fatal — the window simply uses the default.
func appIcon() *walk.Icon {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	icon, err := walk.NewIconFromFile(filepath.Join(filepath.Dir(exe), "Icon.ico"))
	if err != nil {
		return nil
	}
	return icon
}
