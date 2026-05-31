package main

import (
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Notes App")

	createWindow := func() {
		entry := widget.NewMultiLineEntry()
		entry.SetMinRowsVisible(20)

		var currentURI fyne.URI

		// Create Menu Items
		openItem := fyne.NewMenuItem("Open", func() {
			dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
				if err != nil {
					dialog.ShowError(err, myWindow)
					return
				}
				if reader == nil {
					// User cancelled the open dialog
					return
				}
				defer reader.Close()

				// Read the contents of the file
				data, err := io.ReadAll(reader)
				if err != nil {
					dialog.ShowError(err, myWindow)
					return
				}

				currentURI = reader.URI()

				// Set the text entry to the file contents
				entry.SetText(string(data))
			}, myWindow)
		})

		saveAction := func() {
			if currentURI == nil {
				dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
					if err != nil {
						dialog.ShowError(err, myWindow)
						return
					}
					if writer == nil {
						// User cancelled the save dialog
						return
					}
					defer writer.Close()

					currentURI = writer.URI()

					// Write the contents of the text entry to the selected file
					_, err = writer.Write([]byte(entry.Text))
					if err != nil {
						dialog.ShowError(err, myWindow)
					}
				}, myWindow)
				return
			}

			// Save to existing file
			writer, err := storage.Writer(currentURI)
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			defer writer.Close()

			_, err = writer.Write([]byte(entry.Text))
			if err != nil {
				dialog.ShowError(err, myWindow)
			}
		}

		saveItem := fyne.NewMenuItem("Save", saveAction)

		saveAsItem := fyne.NewMenuItem("Save As", func() {
			dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
				if err != nil {
					dialog.ShowError(err, myWindow)
					return
				}
				if writer == nil {
					// User cancelled the save dialog
					return
				}
				defer writer.Close()

				currentURI = writer.URI()

				// Write the contents of the text entry to the selected file
				_, err = writer.Write([]byte(entry.Text))
				if err != nil {
					dialog.ShowError(err, myWindow)
				}
			}, myWindow)
		})

		// Create a File Menu
		fileMenu := fyne.NewMenu("File", openItem, saveItem, saveAsItem)

		// Create the Main Menu and add the File Menu to it
		mainMenu := fyne.NewMainMenu(fileMenu)

		// Set the main menu for the window
		myWindow.SetMainMenu(mainMenu)

		// Set shortcut Ctrl+S (or Cmd+S)
		ctrlS := &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}
		myWindow.Canvas().AddShortcut(ctrlS, func(shortcut fyne.Shortcut) { saveAction() })

		myWindow.SetContent(container.NewStack(entry))

		myWindow.Resize(fyne.NewSize(600, 400))
	}

	createWindow()

	myWindow.ShowAndRun()
}
