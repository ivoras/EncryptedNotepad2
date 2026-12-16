package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	. "modernc.org/tk9.0"
)

const (
	AppName    = "Encrypted Notepad 2"
	AppVersion = "0.7"
)

const pgpMessageHeader = "-----BEGIN PGP MESSAGE-----"

// AppState holds the application state.
type AppState struct {
	currentFile string
	password    []byte
	modified    bool
	locked      bool

	wordWrapEnabled bool
	lineNumbersOn   bool
	previewOn       bool
	findVisible     bool
	replaceVisible  bool
	findCaseOn      bool
	findRegexOn     bool
	dark            bool

	settings Settings
	palette  ThemePalette

	textWidget    *TextWidget
	gutter        *CanvasWidget
	hscroll       *TScrollbarWidget
	vscroll       *TScrollbarWidget
	editorPane    *TFrameWidget
	previewPane   *TFrameWidget
	previewWidget *TextWidget
	paned         *TPanedwindowWidget
	workspace     *TFrameWidget
	lockOverlay   *TFrameWidget
	lockEntry     *TEntryWidget
	lockHint      *TLabelWidget

	toolbar     *TFrameWidget
	findBar     *TFrameWidget
	replaceRow  *TFrameWidget
	statusFrame *TFrameWidget

	findEntry      *TEntryWidget
	replaceEntry   *TEntryWidget
	findCountLabel *TLabelWidget
	findIndex      int
	findStarts     []string
	findEnds       []string

	statusBadge *TLabelWidget
	leftLabel   *TLabelWidget
	statusLabel *TLabelWidget
	zoomLabel   *TLabelWidget

	wrapVar      *VariableOpt
	linesVar     *VariableOpt
	previewVar   *VariableOpt
	findCaseVar  *VariableOpt
	findRegexVar *VariableOpt

	btnNew, btnOpen, btnSave, btnUndo, btnRedo, btnFind *TButtonWidget
	btnLock, btnTheme, btnSettings                      *TButtonWidget
	chkWrap, chkLines, chkPreview                       *TCheckbuttonWidget

	iconNew, iconOpen, iconSave, iconUndo, iconRedo, iconFind           *Img
	iconWrap, iconLines, iconPreview, iconLock, iconTheme, iconSettings *Img
	iconEye, iconEyeOff                                                 *Img

	zoomPercent  int
	resolvedFont string

	lastActivity  time.Time
	lockAfterID   string
	mdAfterID     string
	gutterAfterID string
	findAfterID   string

	lockSnapshot    string
	lockWasModified bool
	lockFile        string
}

var app AppState

func main() {
	app.settings = loadSettings()
	app.zoomPercent = 100
	app.wordWrapEnabled = app.settings.WordWrap
	app.lineNumbersOn = app.settings.ShowLineNumbers
	app.lastActivity = time.Now()

	_ = InitializeExtension("eval")
	_ = InitializeExtension("autoscroll")
	_ = InitializeExtension("themedetector")

	App.WmTitle(fmt.Sprintf("%s v%s", AppName, AppVersion))
	App.Configure(Width("90c"), Height("52c"))
	applyThemeFromSettings()

	appIcon := NewPhoto(Data(appIconData))
	App.IconPhoto(appIcon)

	app.wrapVar = Variable(boolToInt(app.settings.WordWrap))
	app.linesVar = Variable(boolToInt(app.settings.ShowLineNumbers))
	app.previewVar = Variable(0)

	createMenu()
	createToolbar()
	createFindBar()
	createWorkspace()
	createStatusBar()

	GridColumnConfigure(App, 0, Weight(1))
	GridRowConfigure(App, 0, Weight(0))
	GridRowConfigure(App, 1, Weight(0))
	GridRowConfigure(App, 2, Weight(1))
	GridRowConfigure(App, 3, Weight(0))

	setupKeyboardBindings()
	setupTextChangeTracking()
	applyWidgetColors()
	applySettingsToUI()
	updateStatusBar()

	WmProtocol(App, "WM_DELETE_WINDOW", Command(handleExit))

	focusEditor := func() {
		if app.locked {
			if app.lockEntry != nil {
				Focus(app.lockEntry)
			}
			return
		}
		if app.textWidget != nil {
			Focus(app.textWidget)
		}
	}
	initialFocusDone := false
	Bind(App, "<Map>", Command(func(e *Event) {
		if initialFocusDone {
			return
		}
		initialFocusDone = true
		focusEditor()
	}))
	TclAfterIdle(focusEditor)
	TclAfter(100*time.Millisecond, focusEditor)

	Bind(App, "<KeyPress>", Command(func(e *Event) { noteActivity() }))
	Bind(App, "<ButtonPress>", Command(func(e *Event) { noteActivity() }))

	maybeOpenCLIFile()
	App.Wait()
}

func createMenu() {
	menuBar := Menu()

	fileMenu := menuBar.Menu(Tearoff(false))
	fileMenu.AddCommand(Lbl("New"), Accelerator("Ctrl+N"), Underline(0), Command(handleNew))
	fileMenu.AddCommand(Lbl("Open..."), Accelerator("Ctrl+O"), Underline(0), Command(handleOpen))
	fileMenu.AddSeparator()
	fileMenu.AddCommand(Lbl("Save"), Accelerator("Ctrl+S"), Underline(0), Command(handleSave))
	fileMenu.AddCommand(Lbl("Save As..."), Accelerator("Ctrl+Shift+S"), Command(handleSaveAs))
	fileMenu.AddSeparator()
	fileMenu.AddCommand(Lbl("Exit"), Accelerator("Ctrl+Q"), Underline(1), Command(handleExit))
	menuBar.AddCascade(Lbl("File"), Underline(0), Mnu(fileMenu))

	editMenu := menuBar.Menu(Tearoff(false))
	editMenu.AddCommand(Lbl("Undo"), Accelerator("Ctrl+Z"), Command(handleUndo))
	editMenu.AddCommand(Lbl("Redo"), Accelerator("Ctrl+Y"), Command(handleRedo))
	editMenu.AddSeparator()
	editMenu.AddCommand(Lbl("Cut"), Accelerator("Ctrl+X"), Command(handleCut))
	editMenu.AddCommand(Lbl("Copy"), Accelerator("Ctrl+C"), Command(handleCopy))
	editMenu.AddCommand(Lbl("Paste"), Accelerator("Ctrl+V"), Command(handlePaste))
	editMenu.AddCommand(Lbl("Select All"), Accelerator("Ctrl+A"), Command(handleSelectAll))
	editMenu.AddSeparator()
	editMenu.AddCommand(Lbl("Find..."), Accelerator("Ctrl+F"), Command(handleFindFocus))
	editMenu.AddCommand(Lbl("Replace..."), Accelerator("Ctrl+H"), Command(handleReplaceFocus))
	editMenu.AddCommand(Lbl("Find Next"), Accelerator("F3"), Command(func() { handleFindStep(true) }))
	editMenu.AddCommand(Lbl("Find Previous"), Accelerator("Shift+F3"), Command(func() { handleFindStep(false) }))
	menuBar.AddCascade(Lbl("Edit"), Underline(0), Mnu(editMenu))

	viewMenu := menuBar.Menu(Tearoff(false))
	viewMenu.AddCheckbutton(Lbl("Word Wrap"), Command(func() {
		handleWordWrapToggle()
		saveSettings()
	}))
	viewMenu.EntryConfigure("end", app.wrapVar)
	viewMenu.AddCheckbutton(Lbl("Line Numbers"), Command(handleLineNumbersToggle))
	viewMenu.EntryConfigure("end", app.linesVar)
	viewMenu.AddCheckbutton(Lbl("Markdown Preview"), Accelerator("Ctrl+Shift+M"), Command(handlePreviewToggle))
	viewMenu.EntryConfigure("end", app.previewVar)
	viewMenu.AddSeparator()
	viewMenu.AddCommand(Lbl("Zoom In"), Accelerator("Ctrl++"), Command(func() { handleZoom(10) }))
	viewMenu.AddCommand(Lbl("Zoom Out"), Accelerator("Ctrl+-"), Command(func() { handleZoom(-10) }))
	viewMenu.AddCommand(Lbl("Reset Zoom"), Accelerator("Ctrl+0"), Command(handleZoomReset))
	viewMenu.AddSeparator()
	viewMenu.AddCommand(Lbl("Toggle Theme"), Command(handleThemeToggle))
	menuBar.AddCascade(Lbl("View"), Underline(0), Mnu(viewMenu))

	secMenu := menuBar.Menu(Tearoff(false))
	secMenu.AddCommand(Lbl("Lock Now"), Accelerator("Ctrl+L"), Command(handleLockNow))
	secMenu.AddCommand(Lbl("Change Password..."), Command(handleChangePassword))
	secMenu.AddSeparator()
	secMenu.AddCommand(Lbl("Settings..."), Command(handleSettings))
	menuBar.AddCascade(Lbl("Security"), Underline(0), Mnu(secMenu))

	helpMenu := menuBar.Menu(Tearoff(false))
	helpMenu.AddCommand(Lbl("About"), Command(handleAbout))
	menuBar.AddCascade(Lbl("Help"), Underline(0), Mnu(helpMenu))

	App.Configure(Mnu(menuBar))
}

func createToolbar() {
	configureToolbuttonStyle()
	app.toolbar = TFrame(Padding("6 4 6 6"))
	Grid(app.toolbar, Row(0), Column(0), Sticky("ew"))

	col := 0
	addBtn := func(img *Img, tip string, cmd func()) *TButtonWidget {
		btn := app.toolbar.TButton(Image(img), Style("Toolbutton.TButton"), Command(cmd))
		Grid(btn, Row(0), Column(col), Padx("1"))
		Tooltip(btn, tip)
		col++
		return btn
	}
	addSep := func() {
		sep := app.toolbar.TSeparator(Orient("vertical"))
		Grid(sep, Row(0), Column(col), Sticky("ns"), Padx("6 6"))
		col++
	}

	app.btnNew = addBtn(app.iconNew, "New (Ctrl+N)", handleNew)
	app.btnOpen = addBtn(app.iconOpen, "Open (Ctrl+O)", handleOpen)
	app.btnSave = addBtn(app.iconSave, "Save (Ctrl+S)", handleSave)
	addSep()
	app.btnUndo = addBtn(app.iconUndo, "Undo (Ctrl+Z)", handleUndo)
	app.btnRedo = addBtn(app.iconRedo, "Redo (Ctrl+Y)", handleRedo)
	app.btnFind = addBtn(app.iconFind, "Find (Ctrl+F)", handleFindFocus)
	addSep()

	app.chkWrap = app.toolbar.TCheckbutton(Image(app.iconWrap), Style("Toolbutton"), app.wrapVar, Command(func() {
		handleWordWrapToggle()
		saveSettings()
	}))
	Grid(app.chkWrap, Row(0), Column(col), Padx("1"))
	Tooltip(app.chkWrap, "Toggle Word Wrap")
	col++

	app.chkLines = app.toolbar.TCheckbutton(Image(app.iconLines), Style("Toolbutton"), app.linesVar, Command(handleLineNumbersToggle))
	Grid(app.chkLines, Row(0), Column(col), Padx("1"))
	Tooltip(app.chkLines, "Toggle Line Numbers")
	col++

	app.chkPreview = app.toolbar.TCheckbutton(Image(app.iconPreview), Style("Toolbutton"), app.previewVar, Command(handlePreviewToggle))
	Grid(app.chkPreview, Row(0), Column(col), Padx("1"))
	Tooltip(app.chkPreview, "Markdown Preview (Ctrl+Shift+M)")
	col++

	addSep()
	app.btnLock = addBtn(app.iconLock, "Lock Now (Ctrl+L)", handleLockNow)
	app.btnTheme = addBtn(app.iconTheme, "Toggle Theme", handleThemeToggle)
	app.btnSettings = addBtn(app.iconSettings, "Settings", handleSettings)
}

func setupKeyboardBindings() {
	bindKey := func(w any, seq string, fn func()) {
		Bind(w, seq, Command(func(e *Event) {
			fn()
			e.SetReturnCodeBreak()
		}))
	}
	bindApp := func(seq string, fn func()) {
		bindKey(App, seq, fn)
		if app.textWidget != nil {
			bindKey(app.textWidget, seq, fn)
		}
	}
	bindApp("<Control-n>", handleNew)
	bindApp("<Control-o>", handleOpen)
	bindApp("<Control-s>", handleSave)
	bindApp("<Control-Shift-S>", handleSaveAs)
	bindApp("<Control-f>", handleFindFocus)
	bindApp("<Control-h>", handleReplaceFocus)
	bindApp("<Control-q>", handleExit)
	bindApp("<Control-l>", handleLockNow)
	bindApp("<Control-z>", handleUndo)
	bindApp("<Control-y>", handleRedo)
	bindApp("<Control-Shift-Z>", handleRedo)
	bindApp("<Control-Shift-M>", func() {
		if app.previewVar != nil {
			if varIsOn(app.previewVar) {
				app.previewVar.Set(0)
			} else {
				app.previewVar.Set(1)
			}
		}
		handlePreviewToggle()
	})
	bindApp("<F3>", func() { handleFindStep(true) })
	bindApp("<Shift-F3>", func() { handleFindStep(false) })
	bindApp("<Control-plus>", func() { handleZoom(10) })
	bindApp("<Control-equal>", func() { handleZoom(10) })
	bindApp("<Control-minus>", func() { handleZoom(-10) })
	bindApp("<Control-Key-0>", handleZoomReset)
	Bind(App, "<Escape>", Command(func(e *Event) {
		if app.findVisible {
			hideFindBar()
			e.SetReturnCodeBreak()
		}
	}))
}

func handleNew() {
	if app.locked {
		return
	}
	if app.modified {
		if !confirmDiscard() {
			return
		}
	}
	setEditorContent("")
	app.currentFile = ""
	clearPassword()
	app.modified = false
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
	scheduleMarkdownHighlight()
	refreshGutter()
}

func handleOpen() {
	if app.locked {
		return
	}
	if app.modified {
		if !confirmDiscard() {
			return
		}
	}
	files := GetOpenFile(
		Filetypes("{{Encrypted Files} {.asc .pgp .gpg}} {{Text Files} {.txt}} {{All Files} {*}}"),
		Title("Open File"),
	)
	if len(files) == 0 || files[0] == "" {
		return
	}
	openFileFromPath(files[0])
}

func handleSave() {
	if app.locked {
		return
	}
	if app.currentFile == "" {
		handleSaveAs()
		return
	}
	if len(app.password) == 0 {
		password := askPassword("Set Password", "Enter a password to encrypt the file:", true)
		if len(password) == 0 {
			return
		}
		setPassword(password)
	}
	saveFile(app.currentFile, app.password)
}

func handleSaveAs() {
	if app.locked {
		return
	}
	filename := GetSaveFile(
		Filetypes("{{Encrypted Files} {.asc}} {{All Files} {*}}"),
		Title("Save Encrypted File As"),
		Defaultextension(".asc"),
	)
	if filename == "" {
		return
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".asc") {
		filename += ".asc"
	}
	password := askPassword("Set Password", "Enter a password to encrypt the file:", true)
	if len(password) == 0 {
		return
	}
	app.currentFile = filename
	setPassword(password)
	saveFile(filename, app.password)
}

func saveFile(filename string, password []byte) {
	content := editorContent()
	encrypted, err := EncryptText(content, password)
	if err != nil {
		MessageBox(Icon("error"), Title("Encryption Error"), Msg(fmt.Sprintf("Failed to encrypt: %v", err)))
		return
	}
	err = os.WriteFile(filename, []byte(encrypted), 0644)
	if err != nil {
		MessageBox(Icon("error"), Title("Error"), Msg(fmt.Sprintf("Failed to write file: %v", err)))
		return
	}
	app.modified = false
	if app.textWidget != nil {
		app.textWidget.SetModified(false)
	}
	updateWindowTitle()
	updateLeftStatus()
	updateBadge()
}

func confirmDiscard() bool {
	response := MessageBox(
		Icon("question"),
		Title("Unsaved Changes"),
		Msg("You have unsaved changes. Do you want to discard them?"),
		Type("yesno"),
	)
	return response == "yes"
}

func handleCut() {
	if app.locked || app.textWidget == nil {
		return
	}
	app.textWidget.Cut()
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
}

func handleCopy() {
	if app.textWidget == nil {
		return
	}
	app.textWidget.Copy()
}

func handlePaste() {
	if app.locked || app.textWidget == nil {
		return
	}
	app.textWidget.Paste()
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
}

func handleSelectAll() {
	if app.textWidget == nil {
		return
	}
	app.textWidget.SelectAll()
}

func handleAbout() {
	aboutText := fmt.Sprintf(`%s
Version %s

A secure text editor that encrypts files using OpenPGP algorithms.

Files are encrypted with AES-256 and stored in
the standard OpenPGP ASCII-armored format (.asc),
compatible with other OpenPGP tools.

© 2024-2026 Ivan Voras <ivoras@gmail.com> - Licensed under GPLv3 with additional terms.`, AppName, AppVersion)

	MessageBox(Icon("info"), Title("About "+AppName), Msg(aboutText))
}

func handleExit() {
	if app.locked && app.lockWasModified {
		response := MessageBox(
			Icon("question"),
			Title("Locked Document"),
			Msg("The document is locked and has unsaved changes. Exit anyway?"),
			Type("yesno"),
		)
		if response != "yes" {
			return
		}
	} else if !app.locked && app.modified {
		response := MessageBox(
			Icon("question"),
			Title("Unsaved Changes"),
			Msg("You have unsaved changes. Do you want to save before exiting?"),
			Type("yesnocancel"),
		)
		switch response {
		case "yes":
			handleSave()
			if app.modified {
				return
			}
		case "cancel":
			return
		}
	}
	if app.settings.ClearClipboardOnLock {
		ClipboardClear()
	}
	clearPassword()
	app.lockSnapshot = ""
	Destroy(App)
}
