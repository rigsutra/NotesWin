package main

import (
	"io"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"
)

type noteData struct {
	uri   fyne.URI
	entry *widget.Entry
	tab   *container.TabItem
}

// readNote loads a file from disk, returning a tab title (the base file name)
// and the file's contents.
func readNote(path string) (title, content string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	return filepath.Base(path), string(data), nil
}

// applySavedURI records the destination a note was saved to and retitles the
// note's own tab. It deliberately uses the note's stored tab rather than the
// currently selected tab, so saving still targets the right tab even if the
// user switched tabs while a save dialog was open.
func applySavedURI(n *noteData, uri fyne.URI) {
	n.uri = uri
	n.tab.Text = uri.Name()
}

func main() {
	myApp := app.New()

	// Optionally load app icon from the generated Icon.png
	if icon, err := fyne.LoadResourceFromPath("Icon.png"); err == nil {
		myApp.SetIcon(icon)
	}

	myWindow := myApp.NewWindow("Notes App")

	tabs := container.NewDocTabs()
	tabData := make(map[*container.TabItem]*noteData)

	// newNoteTab builds an editor tab and registers it in tabData.
	newNoteTab := func(title, data string, uri fyne.URI) *container.TabItem {
		entry := widget.NewMultiLineEntry()
		entry.Wrapping = fyne.TextWrapWord
		entry.SetPlaceHolder("Type your notes here...")
		if data != "" {
			entry.SetText(data)
		}

		tab := container.NewTabItem(title, container.NewPadded(entry))
		tabData[tab] = &noteData{uri: uri, entry: entry, tab: tab}
		return tab
	}

	// Used by the DocTabs "+" button.
	tabs.CreateTab = func() *container.TabItem {
		return newNoteTab("New Note", "", nil)
	}

	// Drop the backing data when a tab is closed so tabData doesn't grow
	// unbounded and leak the entry behind every closed tab.
	tabs.CloseIntercept = func(tab *container.TabItem) {
		delete(tabData, tab)
		tabs.Remove(tab)
	}

	getActiveData := func() *noteData {
		selected := tabs.Selected()
		if selected == nil {
			return nil
		}
		return tabData[selected]
	}

	addNoteTab := func(title, data string, uri fyne.URI) {
		tab := newNoteTab(title, data, uri)
		tabs.Append(tab)
		tabs.Select(tab)
	}

	// Add initial tab
	addNoteTab("New Note", "", nil)

	// Create Menu Items
	openItem := fyne.NewMenuItem("Open", func() {
		// Use the native OS file picker: unlike Fyne's built-in dialog it has
		// a search box, so a file can be found by typing its name. The picker
		// blocks, so run it off the UI goroutine and marshal results back with
		// fyne.Do.
		go func() {
			path, err := zenity.SelectFile(
				zenity.Title("Open Note"),
				zenity.FileFilters{
					{Name: "Text files", Patterns: []string{"*.txt", "*.md"}, CaseFold: true},
					{Name: "All files", Patterns: []string{"*"}},
				},
			)
			if err == zenity.ErrCanceled || path == "" {
				return
			}
			if err != nil {
				fyne.Do(func() { dialog.ShowError(err, myWindow) })
				return
			}

			title, content, err := readNote(path)
			if err != nil {
				fyne.Do(func() { dialog.ShowError(err, myWindow) })
				return
			}

			uri := storage.NewFileURI(path)
			fyne.Do(func() { addNoteTab(title, content, uri) })
		}()
	})

	// writeNote writes the note's text via writer and surfaces any error.
	writeNote := func(active *noteData, writer io.WriteCloser) {
		defer writer.Close()
		if _, err := writer.Write([]byte(active.entry.Text)); err != nil {
			dialog.ShowError(err, myWindow)
		}
	}

	// saveAs prompts for a destination, then writes and re-titles the tab.
	saveAs := func(active *noteData) {
		dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			if writer == nil {
				return
			}
			applySavedURI(active, writer.URI())
			tabs.Refresh()
			writeNote(active, writer)
		}, myWindow)
	}

	saveAction := func() {
		active := getActiveData()
		if active == nil {
			return
		}
		if active.uri == nil {
			saveAs(active)
			return
		}

		writer, err := storage.Writer(active.uri)
		if err != nil {
			dialog.ShowError(err, myWindow)
			return
		}
		writeNote(active, writer)
	}

	saveItem := fyne.NewMenuItem("Save", saveAction)

	saveAsItem := fyne.NewMenuItem("Save As", func() {
		if active := getActiveData(); active != nil {
			saveAs(active)
		}
	})

	// Create a modern toolbar
	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.DocumentCreateIcon(), func() {
			addNoteTab("New Note", "", nil)
		}),
		widget.NewToolbarAction(theme.FolderOpenIcon(), func() {
			openItem.Action()
		}),
		widget.NewToolbarAction(theme.DocumentSaveIcon(), func() {
			saveAction()
		}),
	)

	fileMenu := fyne.NewMenu("File", openItem, saveItem, saveAsItem)
	mainMenu := fyne.NewMainMenu(fileMenu)
	myWindow.SetMainMenu(mainMenu)

	ctrlS := &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}
	myWindow.Canvas().AddShortcut(ctrlS, func(shortcut fyne.Shortcut) { saveAction() })

	// Put toolbar at the top and tabs filling the rest of the window.
	topBar := container.NewVBox(toolbar, widget.NewSeparator())

	// The tab bar spans the full width (flush under the separator); the editor
	// inside each tab is already padded in newNoteTab, so no extra wrapper here
	// — wrapping the whole DocTabs would inset the tab bar and double-pad text.
	content := container.NewBorder(topBar, nil, nil, nil, tabs)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(800, 600))
	myWindow.ShowAndRun()
}
