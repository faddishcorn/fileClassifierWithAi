package gui

import (
	"fileClassifierWithAi/classifier"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 1. 번역 데이터 저장소 (Dictionary)
var translations = map[string]map[string]string{
	"KR": {
		"title":       "AI 스마트 파일 분류기",
		"apiKeyLabel": "API 키",
		"apiKeyPlace": "여기에 Gemini API 키를 입력하세요...",
		"dirLabel":    "정리할 폴더",
		"dirPlace":    "정리할 폴더 경로를 선택하세요",
		"promptLabel": "정리 규칙 (프롬프트)",
		"promptPlace": "예시: PDF는 '문서' 폴더로, JPG는 '사진' 폴더로 이동해줘.\n예시2: 과제 관련 파일들은 레포트라는 이름의 폴더로 다 넣어버려.\n예시3: 폴더들은 folders라는 새 폴더에 다 옮겨줘... 등등",
		"startBtn":    "정리 시작하기",
		"logsTitle":   "진행 로그:",
		"processing":  "🚀 파일 분석 및 정리 중...",
		"doneTitle":   "완료",
		"doneMsg":     "파일 정리가 완료되었습니다!",
		"errApi":      "API 키 오류",
		"errApiMsg":   "Gemini API 키를 입력해주세요.",
		"errDir":      "폴더 오류",
		"errDirMsg":   "정리할 대상 폴더를 선택해주세요.",
	},
	"EN": {
		"title":       "AI Smart File Classifier",
		"apiKeyLabel": "API Key",
		"apiKeyPlace": "Paste your Gemini API Key here...",
		"dirLabel":    "Target Dir",
		"dirPlace":    "Path to the folder you want to organize",
		"promptLabel": "Instruction",
		"promptPlace": "Example: Move PDFs to 'Documents' and JPGs to 'Images'.",
		"startBtn":    "Start Classification",
		"logsTitle":   "Process Logs:",
		"processing":  "🚀 Starting classification...",
		"doneTitle":   "Done",
		"doneMsg":     "File classification completed!",
		"errApi":      "API Key Missing",
		"errApiMsg":   "Please enter your Gemini API key.",
		"errDir":      "Directory Missing",
		"errDirMsg":   "Please select a target directory.",
	},
}

func ShowGui(app fyne.App) {
	// 기본 언어 설정 (한글)
	currentLang := "KR"

	win := app.NewWindow(translations[currentLang]["title"])
	win.Resize(fyne.NewSize(700, 650))

	// --- 위젯 생성 ---

	// 1. API Key
	apiKeyLabel := widget.NewLabel("")
	apiKeyEntry := widget.NewPasswordEntry()

	// 2. 폴더 선택
	dirLabel := widget.NewLabel("")
	dirEntry := widget.NewEntry()
	dirButton := widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			dirEntry.SetText(uri.Path())
		}, win)
	})
	dirContainer := container.NewBorder(nil, nil, nil, dirButton, dirEntry)

	// 3. 프롬프트
	promptLabel := widget.NewLabel("")
	promptEntry := widget.NewMultiLineEntry()
	promptEntry.SetMinRowsVisible(3)

	// 4. 로그 & 프로그레스 
	// 헤더 라벨
	logLabelHeader := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	logContent := widget.NewLabel("")
	logContent.Wrapping = fyne.TextWrapBreak            // 자동 줄바꿈
	logContent.TextStyle = fyne.TextStyle{Monospace: true}

	// 스크롤 컨테이너에 넣음
	logScroll := container.NewScroll(logContent)

	progressBar := widget.NewProgressBarInfinite()
	progressBar.Hide()

	// 5. 시작 버튼
	startButton := widget.NewButtonWithIcon("", theme.MediaPlayIcon(), nil)
	startButton.Importance = widget.HighImportance

	// --- 언어 변경 로직 ---
	updateUI := func() {
		t := translations[currentLang]

		win.SetTitle(t["title"])
		apiKeyLabel.SetText(t["apiKeyLabel"])
		apiKeyEntry.SetPlaceHolder(t["apiKeyPlace"])

		dirLabel.SetText(t["dirLabel"])
		dirEntry.SetPlaceHolder(t["dirPlace"])

		promptLabel.SetText(t["promptLabel"])
		promptEntry.SetPlaceHolder(t["promptPlace"])

		logLabelHeader.SetText(t["logsTitle"]) // 헤더 텍스트 변경
		startButton.SetText(t["startBtn"])
	}

	// 언어 선택 드롭다운
	langSelect := widget.NewSelect([]string{"한국어", "English"}, func(selected string) {
		if selected == "한국어" {
			currentLang = "KR"
		} else {
			currentLang = "EN"
		}
		updateUI()
	})
	langSelect.SetSelected("한국어")

	// --- 시작 버튼 로직 ---
	startButton.OnTapped = func() {
		t := translations[currentLang]

		if apiKeyEntry.Text == "" {
			dialog.ShowInformation(t["errApi"], t["errApiMsg"], win)
			return
		}
		if dirEntry.Text == "" {
			dialog.ShowInformation(t["errDir"], t["errDirMsg"], win)
			return
		}

		startButton.Disable()
		progressBar.Show()
		logContent.SetText(t["processing"] + "\n") // 초기화

		logChan := make(chan string)
		go classifier.ClassifyFiles(apiKeyEntry.Text, dirEntry.Text, promptEntry.Text, logChan)

		go func() {
			for logMsg := range logChan {
				// 기존 텍스트에 새 로그 추가
				newText := logContent.Text + logMsg + "\n"
				logContent.SetText(newText)

				// 스크롤을 맨 아래로 이동
				logScroll.ScrollToBottom()
			}
			progressBar.Hide()
			startButton.Enable()
			dialog.ShowInformation(t["doneTitle"], t["doneMsg"], win)
		}()
	}

	// --- 레이아웃 조립 ---

	updateUI()

	// 상단 헤더
	header := container.NewHBox(
		layout.NewSpacer(),
		widget.NewLabel("Language:"),
		langSelect,
	)

	// 입력 폼
	formContainer := container.NewVBox(
		header,
		widget.NewSeparator(),
		apiKeyLabel, apiKeyEntry,
		dirLabel, dirContainer,
		promptLabel, promptEntry,
		layout.NewSpacer(),
		container.NewPadded(startButton),
		progressBar,
		widget.NewSeparator(),
		logLabelHeader, // 제목 라벨
	)

	// 전체 배치 (로그 창이 남은 공간 차지)
	content := container.NewBorder(formContainer, nil, nil, nil, logScroll)
	win.SetContent(container.NewPadded(content))

	win.Show()
}