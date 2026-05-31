package main

import (
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type noteData struct {
	uri   fyne.URI
	entry *widget.Entry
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

	tabs.CreateTab = func() *container.TabItem {
		entry := widget.NewMultiLineEntry()
		entry.SetMinRowsVisible(20)
		tab := container.NewTabItem("", entry)
		tabData[tab] = &noteData{uri: nil, entry: entry}
		return tab
	}

	getActiveData := func() *noteData {
		selected := tabs.Selected()
		if selected == nil {
			return nil
		}
		return tabData[selected]
	}

	addNoteTab := func(title string, data string, uri fyne.URI) {
		entry := widget.NewMultiLineEntry()
		entry.SetText(data)
		entry.SetMinRowsVisible(20)
		tab := container.NewTabItem(title, entry)
		tabData[tab] = &noteData{uri: uri, entry: entry}
		tabs.Append(tab)
		tabs.Select(tab)
	}

	// Add initial tab
	addNoteTab("New Note", "", nil)

	// Create Menu Items
	openItem := fyne.NewMenuItem("Open", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()

			data, err := io.ReadAll(reader)
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			addNoteTab(reader.URI().Name(), string(data), reader.URI())
		}, myWindow)
	})

	saveAction := func() {
		active := getActiveData()
		if active == nil {
			return
		}
		if active.uri == nil {
			dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
				if err != nil {
					dialog.ShowError(err, myWindow)
					return
				}
				if writer == nil {
					return
				}
				defer writer.Close()

				active.uri = writer.URI()
				tabs.Selected().Text = active.uri.Name()
				tabs.Refresh()

				_, err = writer.Write([]byte(active.entry.Text))
				if err != nil {
					dialog.ShowError(err, myWindow)
				}
			}, myWindow)
			return
		}

		writer, err := storage.Writer(active.uri)
		if err != nil {
			dialog.ShowError(err, myWindow)
			return
		}
		defer writer.Close()

		_, err = writer.Write([]byte(active.entry.Text))
		if err != nil {
			dialog.ShowError(err, myWindow)
		}
	}

	saveItem := fyne.NewMenuItem("Save", saveAction)

	saveAsItem := fyne.NewMenuItem("Save As", func() {
		active := getActiveData()
		if active == nil {
			return
		}
		dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			if writer == nil {
				return
			}
			defer writer.Close()

			active.uri = writer.URI()
			tabs.Selected().Text = active.uri.Name()
			tabs.Refresh()

			_, err = writer.Write([]byte(active.entry.Text))
			if err != nil {
				dialog.ShowError(err, myWindow)
			}
		}, myWindow)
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

	// Put toolbar at the top and tabs filling the rest of the window
	content := container.NewBorder(toolbar, nil, nil, nil, tabs)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(800, 600))
	myWindow.ShowAndRun()
}
