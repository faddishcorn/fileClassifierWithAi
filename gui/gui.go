package gui

import (
	"fileClassifierWithAi/classifier"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ShowGui(app fyne.App) {
	win := app.NewWindow("File Classifier")
	win.Resize(fyne.NewSize(600, 400))

	apiKeyLabel := widget.NewLabel("Gemini API Key:")
	apiKeyEntry := widget.NewPasswordEntry()
	apiKeyEntry.SetPlaceHolder("Enter your API key...")

	dirLabel := widget.NewLabel("Target Directory:")
	dirEntry := widget.NewEntry()
	dirEntry.SetPlaceHolder("Select a directory...")
	dirButton := widget.NewButton("...", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			if uri == nil {
				return
			}
			dirEntry.SetText(uri.Path())
		}, win)
	})

	promptLabel := widget.NewLabel("Prompt:")
	promptEntry := widget.NewMultiLineEntry()
	promptEntry.SetPlaceHolder("Enter your classification prompt...")

	logLabel := widget.NewLabel("Logs:")
	logView := widget.NewMultiLineEntry()
	logView.Disable()

	startButton := widget.NewButton("Start Classification", func() {
		apiKey := apiKeyEntry.Text
		if apiKey == "" {
			dialog.ShowInformation("API Key Required", "Please enter your Gemini API key.", win)
			return
		}

		logView.SetText("")
		logChan := make(chan string)
		go classifier.ClassifyFiles(apiKey, dirEntry.Text, promptEntry.Text, logChan)

		go func() {
			for logMsg := range logChan {
				logView.SetText(logView.Text + logMsg + "\n")
			}
		}()
	})

	win.SetContent(container.NewBorder(
		container.NewVBox(
			apiKeyLabel,
			apiKeyEntry,
			dirLabel,
			container.NewBorder(nil, nil, nil, dirButton, dirEntry),
			promptLabel,
			promptEntry,
			startButton,
		),
		nil, nil, nil,
		container.NewVBox(
			logLabel,
			logView,
		),
	))

	win.Show()
}
