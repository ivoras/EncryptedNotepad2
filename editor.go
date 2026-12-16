package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	. "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/autoscroll"
	"modernc.org/tk9.0/extensions/eval"
)

func createWorkspace() {
	app.workspace = TFrame()
	Grid(app.workspace, Row(2), Column(0), Sticky("nsew"))
	GridColumnConfigure(app.workspace, 0, Weight(1))
	GridRowConfigure(app.workspace, 0, Weight(1))

	app.paned = app.workspace.TPanedwindow(Orient("horizontal"))
	Grid(app.paned, Row(0), Column(0), Sticky("nsew"))

	app.editorPane = app.paned.TFrame()
	app.paned.Add(app.editorPane.Window, Weight(3))
	createTextEditor(app.editorPane)

	app.previewPane = app.paned.TFrame(Padding("4 0 0 0"))
	createPreviewPane(app.previewPane)

	createLockOverlay(app.workspace)
}

func createPreviewPane(parent *TFrameWidget) {
	vscroll := parent.TScrollbar(Orient("vertical"))
	Grid(vscroll, Row(0), Column(1), Sticky("ns"))
	app.previewWidget = parent.Text(
		Wrap("word"),
		Undo(false),
		Width(40),
		Height(25),
		Takefocus(0),
		State("disabled"),
		Yscrollcommand(func(e *Event) { e.ScrollSet(vscroll) }),
	)
	Grid(app.previewWidget, Row(0), Column(0), Sticky("nsew"))
	vscroll.Configure(Command(func(e *Event) { e.Yview(app.previewWidget) }))
	GridColumnConfigure(parent, 0, Weight(1))
	GridRowConfigure(parent, 0, Weight(1))
	autoscroll.Autoscroll(vscroll.Window)
}

func createTextEditor(parent *TFrameWidget) {
	textFrame := parent.TFrame()
	Grid(textFrame, Row(0), Column(0), Sticky("nsew"))
	GridColumnConfigure(parent, 0, Weight(1))
	GridRowConfigure(parent, 0, Weight(1))

	app.gutter = textFrame.Canvas(
		Width(44),
		Highlightthickness(0),
		Borderwidth(0),
		Takefocus(0),
	)
	Grid(app.gutter, Row(0), Column(0), Sticky("ns"))

	app.vscroll = textFrame.TScrollbar(Orient("vertical"))
	Grid(app.vscroll, Row(0), Column(2), Sticky("ns"))

	app.hscroll = textFrame.TScrollbar(Orient("horizontal"))

	app.textWidget = textFrame.Text(
		Wrap("word"),
		Undo(true),
		Width(80),
		Height(25),
		Takefocus(1),
		Highlightthickness(0),
		Relief("flat"),
		Borderwidth(0),
		Yscrollcommand(func(e *Event) {
			e.ScrollSet(app.vscroll)
			scheduleGutterRefresh()
		}),
		Xscrollcommand(func(e *Event) { e.ScrollSet(app.hscroll) }),
	)
	Grid(app.textWidget, Row(0), Column(1), Sticky("nsew"))

	app.vscroll.Configure(Command(func(e *Event) {
		e.Yview(app.textWidget)
		scheduleGutterRefresh()
	}))
	app.hscroll.Configure(Command(func(e *Event) { e.Xview(app.textWidget) }))

	GridColumnConfigure(textFrame, 1, Weight(1))
	GridRowConfigure(textFrame, 0, Weight(1))
	autoscroll.Autoscroll(app.vscroll.Window)

	Bind(app.textWidget, "<Configure>", Command(func(e *Event) { scheduleGutterRefresh() }))
	Bind(app.textWidget, "<MouseWheel>", Command(func(e *Event) { scheduleGutterRefresh() }))
	Bind(app.gutter, "<Button-1>", Command(func(e *Event) {
		if app.textWidget != nil {
			Focus(app.textWidget)
		}
	}))
}

func createStatusBar() {
	app.statusFrame = TFrame(Padding("8 3 10 3"))
	Grid(app.statusFrame, Row(3), Column(0), Sticky("ew"))

	app.statusBadge = app.statusFrame.TLabel(Txt("New Document"), Style("StatusNew.TLabel"))
	Grid(app.statusBadge, Row(0), Column(0), Sticky("w"), Padx("0 10"))
	Tooltip(app.statusBadge, "No file open")

	app.leftLabel = app.statusFrame.TLabel(Txt("Ready"))
	Grid(app.leftLabel, Row(0), Column(1), Sticky("w"))

	app.statusLabel = app.statusFrame.TLabel(Txt("Ln 1, Col 1  ·  1 line  ·  0 words"))
	Grid(app.statusLabel, Row(0), Column(2), Sticky("e"), Padx("8 8"))

	app.zoomLabel = app.statusFrame.TLabel(Txt("100%"))
	Grid(app.zoomLabel, Row(0), Column(3), Sticky("e"))

	GridColumnConfigure(app.statusFrame, 1, Weight(1))
}

func setToolbarVisible(on bool) {
	if app.toolbar == nil {
		return
	}
	if on {
		Grid(app.toolbar, Row(0), Column(0), Sticky("ew"))
	} else {
		GridForget(app.toolbar.Window)
	}
}

func setStatusBarVisible(on bool) {
	if app.statusFrame == nil {
		return
	}
	if on {
		Grid(app.statusFrame, Row(3), Column(0), Sticky("ew"))
	} else {
		GridForget(app.statusFrame.Window)
	}
}

func setLineNumbersVisible(on bool) {
	app.lineNumbersOn = on
	if app.gutter == nil {
		return
	}
	if on {
		Grid(app.gutter, Row(0), Column(0), Sticky("ns"))
		refreshGutter()
	} else {
		GridForget(app.gutter.Window)
	}
}

func handleLineNumbersToggle() {
	on := true
	if app.linesVar != nil {
		on = varIsOn(app.linesVar)
	} else {
		on = !app.lineNumbersOn
	}
	app.settings.ShowLineNumbers = on
	saveSettings()
	setLineNumbersVisible(on)
}

func currentFontFamily() string {
	if app.resolvedFont != "" {
		return app.resolvedFont
	}
	installed := FontFamilies()
	app.resolvedFont = resolveFontFamily(app.settings.FontFamily, installed)
	return app.resolvedFont
}

func applyEditorFont() {
	app.resolvedFont = ""
	fam := currentFontFamily()
	size := fontSizeWithZoom(app.settings.FontSize, app.zoomPercent)
	if app.textWidget != nil {
		app.textWidget.Configure(Font(fam, size))
	}
	if app.previewWidget != nil {
		app.previewWidget.Configure(Font(fam, size))
	}
	configureMarkdownTags()
	configurePreviewTags()
	refreshGutter()
	if app.zoomLabel != nil {
		app.zoomLabel.Configure(Txt(fmt.Sprintf("%d%%", app.zoomPercent)))
	}
}

func handleZoom(delta int) {
	app.zoomPercent += delta
	if app.zoomPercent < 50 {
		app.zoomPercent = 50
	}
	if app.zoomPercent > 300 {
		app.zoomPercent = 300
	}
	applyEditorFont()
}

func handleZoomReset() {
	app.zoomPercent = 100
	applyEditorFont()
}

func handleWordWrapToggle() {
	if app.textWidget == nil {
		return
	}
	if app.wrapVar != nil {
		app.wordWrapEnabled = varIsOn(app.wrapVar)
	}
	if app.wordWrapEnabled {
		app.textWidget.Configure(Wrap("word"))
		if app.hscroll != nil {
			GridForget(app.hscroll.Window)
		}
	} else {
		app.textWidget.Configure(Wrap("none"))
		if app.hscroll != nil {
			Grid(app.hscroll, Row(1), Column(1), Sticky("ew"))
		}
	}
	app.settings.WordWrap = app.wordWrapEnabled
	refreshGutter()
}

func setupTextChangeTracking() {
	Bind(app.textWidget, "<<Modified>>", Command(func(e *Event) {
		if app.textWidget.Modified() {
			if !app.modified && !app.locked {
				app.modified = true
				updateWindowTitle()
				updateLeftStatus()
			}
			if app.findVisible {
				clearFindHighlights()
			}
			app.textWidget.SetModified(false)
			scheduleMarkdownHighlight()
			scheduleGutterRefresh()
		}
	}))
	Bind(app.textWidget, "<KeyRelease>", Command(func(e *Event) {
		noteActivity()
		updateStatusBar()
		scheduleGutterRefresh()
	}))
	Bind(app.textWidget, "<ButtonRelease-1>", Command(func(e *Event) {
		noteActivity()
		updateStatusBar()
		scheduleGutterRefresh()
	}))
	Bind(app.textWidget, "<Control-MouseWheel>", Command(func(e *Event) {
		if e.Delta > 0 {
			handleZoom(10)
		} else {
			handleZoom(-10)
		}
	}))
}

func scheduleGutterRefresh() {
	if app.gutterAfterID != "" {
		TclAfterCancel(app.gutterAfterID)
		app.gutterAfterID = ""
	}
	app.gutterAfterID = TclAfter(16*time.Millisecond, func() {
		app.gutterAfterID = ""
		refreshGutter()
	})
}

func parseLine(index string) int {
	parts := strings.Split(index, ".")
	if len(parts) == 0 {
		return 1
	}
	n, err := strconv.Atoi(parts[0])
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func parseCol(index string) int {
	parts := strings.Split(index, ".")
	if len(parts) < 2 {
		return 0
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func totalLineCount() int {
	if app.textWidget == nil {
		return 1
	}
	end := app.textWidget.Index("end-1c")
	return parseLine(end)
}

func refreshGutter() {
	if app.gutter == nil || app.textWidget == nil || !app.lineNumbersOn || app.locked {
		return
	}
	app.gutter.Delete("all")
	p := app.palette
	hStr := WinfoHeight(app.textWidget.Window)
	heightPx, _ := strconv.Atoi(hStr)
	if heightPx < 8 {
		return
	}
	total := totalLineCount()
	digits := len(strconv.Itoa(total))
	if digits < 3 {
		digits = 3
	}
	fam := currentFontFamily()
	size := fontSizeWithZoom(app.settings.FontSize, app.zoomPercent)
	gutterW := digits*size*2/3 + 16
	app.gutter.Configure(Width(gutterW))

	insertLine := parseLine(app.textWidget.Index("insert"))
	y := 0
	lastLogical := -1
	guard := 0
	for y < heightPx && guard < 4000 {
		guard++
		idx := app.textWidget.Index(fmt.Sprintf("@0,%d", y))
		logical := parseLine(idx)
		info, err := eval.Evalv(app.textWidget.String(), "dlineinfo", idx)
		if err != nil || strings.TrimSpace(info) == "" {
			break
		}
		parts := strings.Fields(info)
		if len(parts) < 4 {
			break
		}
		yPos, _ := strconv.Atoi(parts[1])
		lh, _ := strconv.Atoi(parts[3])
		if logical != lastLogical {
			fill := p.GutterFg
			if logical == insertLine {
				fill = p.GutterCurrent
			}
			app.gutter.CreateText(gutterW-6, yPos+2, Anchor("ne"), Txt(strconv.Itoa(logical)), Fill(fill), Font(fam, size))
			lastLogical = logical
		}
		if lh <= 0 {
			break
		}
		nextY := yPos + lh
		if nextY <= y {
			y += 14
		} else {
			y = nextY
		}
	}
}

func encryptionKind() string {
	if app.currentFile == "" {
		if len(app.password) > 0 {
			return "encrypted"
		}
		return "new"
	}
	ext := strings.ToLower(filepath.Ext(app.currentFile))
	if ext == ".asc" || ext == ".pgp" || ext == ".gpg" || len(app.password) > 0 {
		return "encrypted"
	}
	return "plaintext"
}

func updateStatusBar() {
	if app.textWidget == nil || app.statusLabel == nil {
		return
	}
	index := app.textWidget.Index("insert")
	line := parseLine(index)
	col := parseCol(index) + 1
	total := totalLineCount()
	content := app.textWidget.Text()
	words := 0
	if strings.TrimSpace(content) != "" {
		words = len(strings.Fields(content))
	}
	chars := utf8.RuneCountInString(content)
	lineWord := "lines"
	if total == 1 {
		lineWord = "line"
	}
	app.statusLabel.Configure(Txt(fmt.Sprintf("Ln %d, Col %d  ·  %d %s  ·  %d words  ·  %d chars", line, col, total, lineWord, words, chars)))
	if app.zoomLabel != nil {
		app.zoomLabel.Configure(Txt(fmt.Sprintf("%d%%", app.zoomPercent)))
	}
	updateLeftStatus()
	updateBadge()
}

func updateBadge() {
	if app.statusBadge == nil {
		return
	}
	switch encryptionKind() {
	case "encrypted":
		app.statusBadge.Configure(Txt("Encrypted (.asc)"), Style("StatusEncrypted.TLabel"))
		Tooltip(app.statusBadge, "OpenPGP ASCII-armored AES-256")
	case "plaintext":
		app.statusBadge.Configure(Txt("Plaintext"), Style("StatusPlain.TLabel"))
		Tooltip(app.statusBadge, "This file is stored unencrypted")
	default:
		app.statusBadge.Configure(Txt("New Document"), Style("StatusNew.TLabel"))
		Tooltip(app.statusBadge, "Not yet saved")
	}
}

func updateLeftStatus() {
	if app.leftLabel == nil {
		return
	}
	status := "Ready"
	if app.locked {
		status = "Locked"
	} else if app.modified {
		status = "● Modified"
	}
	if app.currentFile != "" {
		status = status + "  —  " + filepath.Base(app.currentFile)
	}
	app.leftLabel.Configure(Txt(status))
}

func updateWindowTitle() {
	title := AppName
	if app.settings.ShowFilenameInTitle && app.currentFile != "" {
		title = filepath.Base(app.currentFile) + " — " + AppName
	}
	if app.modified && !app.locked {
		title = "*" + title
	}
	if app.locked {
		title = "Locked — " + title
	}
	App.WmTitle(title)
}

func handleUndo() {
	if app.textWidget == nil || app.locked {
		return
	}
	_, _ = eval.Eval(app.textWidget.String() + " edit undo")
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
	scheduleMarkdownHighlight()
	refreshGutter()
}

func handleRedo() {
	if app.textWidget == nil || app.locked {
		return
	}
	_, _ = eval.Eval(app.textWidget.String() + " edit redo")
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
	scheduleMarkdownHighlight()
	refreshGutter()
}

func editorContent() string {
	if app.textWidget == nil {
		return ""
	}
	return app.textWidget.Text()
}

func setEditorContent(s string) {
	if app.textWidget == nil {
		return
	}
	app.textWidget.Delete("1.0", "end")
	if s != "" {
		app.textWidget.Insert("1.0", s)
	}
	app.textWidget.MarkSet("insert", "1.0")
	app.textWidget.SetModified(false)
	app.textWidget.EditReset()
}

func openFileFromPath(filename string) {
	if app.locked {
		return
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		MessageBox(Icon("error"), Title("Error"), Msg(fmt.Sprintf("Failed to read file: %v", err)))
		return
	}
	content := string(data)
	if strings.HasPrefix(strings.TrimSpace(content), pgpMessageHeader) {
		password := trimPasswordNewline(askPassword("Enter Password", "Enter the password to decrypt the file:", false))
		if len(password) == 0 {
			return
		}
		plaintext, err := DecryptText(content, password)
		if err != nil {
			wipeBytes(password)
			MessageBox(Icon("error"), Title("Decryption Error"), Msg(fmt.Sprintf("Failed to decrypt file: %v\n\nMake sure you entered the correct password.", err)))
			return
		}
		setEditorContent(plaintext)
		app.currentFile = filename
		setPassword(password)
	} else {
		setEditorContent(content)
		app.currentFile = filename
		clearPassword()
	}
	app.modified = false
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
	scheduleMarkdownHighlight()
	refreshGutter()
}

func maybeOpenCLIFile() {
	if len(os.Args) < 2 {
		return
	}
	arg := os.Args[1]
	if strings.HasPrefix(arg, "-") {
		return
	}
	openFileFromPath(arg)
}
