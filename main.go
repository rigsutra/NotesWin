package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
)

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
	if err := buildUI(); err != nil {
		log.Fatal(err)
	}

	// Start with one empty note.
	if err := addNote("New Note", "", ""); err != nil {
		log.Fatal(err)
	}

	mw.Run()
}

func buildUI() error {
	return MainWindow{
		AssignTo: &mw,
		Title:    "Notes App",
		Icon:     appIcon(),
		Size:     Size{Width: 800, Height: 600},
		Layout:   VBox{MarginsZero: true},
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

	edit, err := walk.NewTextEditWithStyle(page, win.WS_VSCROLL)
	if err != nil {
		return err
	}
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
