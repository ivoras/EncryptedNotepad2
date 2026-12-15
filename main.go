package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	. "modernc.org/tk9.0"
	_ "modernc.org/tk9.0/themes/azure"
)

//go:embed Icon.png
var appIconData []byte

//go:embed icons/new.svg
var iconNewData []byte

//go:embed icons/open.svg
var iconOpenData []byte

//go:embed icons/save.svg
var iconSaveData []byte

//go:embed icons/save-as.svg
var iconSaveAsData []byte

//go:embed icons/cut.svg
var iconCutData []byte

//go:embed icons/copy.svg
var iconCopyData []byte

//go:embed icons/paste.svg
var iconPasteData []byte

//go:embed icons/select-all.svg
var iconSelectAllData []byte

//go:embed icons/search.svg
var iconSearchData []byte

//go:embed icons/word-wrap.svg
var iconWordWrapData []byte

//go:embed icons/about.svg
var iconAboutData []byte

//go:embed icons/exit.svg
var iconExitData []byte

const (
	AppName    = "Encrypted Notepad 2"
	AppVersion = "0.6"
)

const (
	pgpMessageHeader = "-----BEGIN PGP MESSAGE-----"
	statusTextFormat = "Ln %s, Col %s | Lines: %s"
	defaultFontName  = "{Segoe UI} 9"
)

// AppState holds the application state
type AppState struct {
	currentFile     string
	password        []byte // wiped when cleared; avoid string so memory can be zeroed
	modified        bool
	wordWrapEnabled bool
	textWidget      *TextWidget
	hscroll         *TScrollbarWidget
	statusLabel     *TLabelWidget
	leftLabel       *TLabelWidget
	findEntry       *TEntryWidget
}

var app AppState
var colorSystemButtonFace = "SystemButtonFace"

// wipeBytes overwrites b with zeros so the password does not linger in memory.
func wipeBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func clearPassword() {
	wipeBytes(app.password)
	app.password = nil
}

// setPassword replaces the session password, wiping any previous value first.
func setPassword(password []byte) {
	clearPassword()
	app.password = password
}

// trimPasswordNewline removes a trailing newline (if present) and zeros the trimmed byte.
func trimPasswordNewline(password []byte) []byte {
	if len(password) > 0 && password[len(password)-1] == '\n' {
		password[len(password)-1] = 0
		password = password[:len(password)-1]
	}
	return password
}

func main() {
	if runtime.GOOS == "linux" {
		colorSystemButtonFace = "GhostWhite"
	}
	// Set window title and size
	App.WmTitle(fmt.Sprintf("%s v%s", AppName, AppVersion))
	ActivateTheme("azure light")
	App.Configure(Width("80c"), Height("50c"), Background(colorSystemButtonFace))

	// Set application icon (embedded in executable)
	appIcon := NewPhoto(Data(appIconData))
	App.IconPhoto(appIcon)

	// Configure default app font (in order of preference)
	StyleConfigure(".", Font(defaultFontName))
	StyleConfigure("TButton", Font(defaultFontName))
	StyleConfigure("TLabel", Font(defaultFontName))

	// Create toolbar
	createToolbar()

	// Create main frame for text editor (minimal padding, spacing from toolbar handled by toolbar)
	mainFrame := TFrame(Padding("0"))
	Grid(mainFrame, Row(1), Column(0), Sticky("nsew"))

	// Create text editor with scrollbar
	createTextEditor(mainFrame)

	// Create status bar
	createStatusBar()

	// Configure grid weights for resizing
	GridColumnConfigure(App, 0, Weight(1))
	GridRowConfigure(App, 0, Weight(0)) // Toolbar row - fixed height
	GridRowConfigure(App, 1, Weight(1)) // Editor row - expands

	// Set up keyboard bindings
	setupKeyboardBindings()

	// Set up text change tracking
	setupTextChangeTracking()

	// Update status bar initially
	updateStatusBar()

	// Set up window close handler
	WmProtocol(App, "WM_DELETE_WINDOW", Command(handleExit))

	// Focus the editor after the window is mapped. A synchronous Focus() before
	// App.Wait() is lost on Windows (Wait deiconifies/centers; toolbar buttons
	// would otherwise take first focus).
	focusEditor := func() {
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

	App.Wait()
}

func createToolbar() {
	// Configure flat toolbar button style (transparent background).
	// Takefocus(0) keeps startup/Tab focus on the editor / find box, not icons.
	StyleConfigure("Toolbutton.TButton", Relief("flat"), Borderwidth(0), Padding("4"), Takefocus(0))
	StyleConfigure("Toolbutton", Takefocus(0))
	// Configure TFrame and TLabel background to match system
	StyleConfigure("TFrame", Background(colorSystemButtonFace))
	StyleConfigure("TLabel", Background(colorSystemButtonFace))

	// Load icons (embedded in executable)
	iconNew := NewPhoto(Data(iconNewData))
	iconOpen := NewPhoto(Data(iconOpenData))
	iconSave := NewPhoto(Data(iconSaveData))
	iconSaveAs := NewPhoto(Data(iconSaveAsData))
	iconCut := NewPhoto(Data(iconCutData))
	iconCopy := NewPhoto(Data(iconCopyData))
	iconPaste := NewPhoto(Data(iconPasteData))
	iconSelectAll := NewPhoto(Data(iconSelectAllData))
	iconFind := NewPhoto(Data(iconSearchData))
	iconWordWrap := NewPhoto(Data(iconWordWrapData))
	iconAbout := NewPhoto(Data(iconAboutData))
	iconExit := NewPhoto(Data(iconExitData))

	// Create outer toolbar container (full width, for centering)
	toolbarContainer := TFrame(Padding("2 2 2 8"))
	Grid(toolbarContainer, Row(0), Column(0), Sticky("ew"))

	// Create inner toolbar frame for buttons (will be centered)
	toolbar := toolbarContainer.TFrame()
	Grid(toolbar, Row(0), Column(1)) // Column 1 is the center

	// Configure container columns for centering (left and right spacers with equal weight)
	GridColumnConfigure(toolbarContainer, 0, Weight(1)) // Left spacer
	GridColumnConfigure(toolbarContainer, 1, Weight(0)) // Center (toolbar)
	GridColumnConfigure(toolbarContainer, 2, Weight(1)) // Right spacer

	col := 0

	// === File Section ===
	newBtn := toolbar.TButton(Image(iconNew), Style("Toolbutton.TButton"), Command(handleNew))
	Grid(newBtn, Row(0), Column(col), Padx("2"))
	Tooltip(newBtn, "New (Ctrl+N)")
	col++

	openBtn := toolbar.TButton(Image(iconOpen), Style("Toolbutton.TButton"), Command(handleOpen))
	Grid(openBtn, Row(0), Column(col), Padx("2"))
	Tooltip(openBtn, "Open (Ctrl+O)")
	col++

	saveBtn := toolbar.TButton(Image(iconSave), Style("Toolbutton.TButton"), Command(handleSave))
	Grid(saveBtn, Row(0), Column(col), Padx("2"))
	Tooltip(saveBtn, "Save (Ctrl+S)")
	col++

	saveAsBtn := toolbar.TButton(Image(iconSaveAs), Style("Toolbutton.TButton"), Command(handleSaveAs))
	Grid(saveAsBtn, Row(0), Column(col), Padx("2"))
	Tooltip(saveAsBtn, "Save As (Ctrl+Shift+S)")
	col++

	// Separator
	sep1 := toolbar.TSeparator(Orient("vertical"))
	Grid(sep1, Row(0), Column(col), Sticky("ns"), Padx("8 8"))
	col++

	// === Edit Section ===
	cutBtn := toolbar.TButton(Image(iconCut), Style("Toolbutton.TButton"), Command(handleCut))
	Grid(cutBtn, Row(0), Column(col), Padx("2"))
	Tooltip(cutBtn, "Cut (Ctrl+X)")
	col++

	copyBtn := toolbar.TButton(Image(iconCopy), Style("Toolbutton.TButton"), Command(handleCopy))
	Grid(copyBtn, Row(0), Column(col), Padx("2"))
	Tooltip(copyBtn, "Copy (Ctrl+C)")
	col++

	pasteBtn := toolbar.TButton(Image(iconPaste), Style("Toolbutton.TButton"), Command(handlePaste))
	Grid(pasteBtn, Row(0), Column(col), Padx("2"))
	Tooltip(pasteBtn, "Paste (Ctrl+V)")
	col++

	selectAllBtn := toolbar.TButton(Image(iconSelectAll), Style("Toolbutton.TButton"), Command(handleSelectAll))
	Grid(selectAllBtn, Row(0), Column(col), Padx("2"))
	Tooltip(selectAllBtn, "Select All (Ctrl+A)")
	col++

	findBtn := toolbar.TButton(Image(iconFind), Style("Toolbutton.TButton"), Command(handleFindFocus))
	Grid(findBtn, Row(0), Column(col), Padx("2"))
	Tooltip(findBtn, "Find (Ctrl+F)")
	col++

	// Separator
	sep2 := toolbar.TSeparator(Orient("vertical"))
	Grid(sep2, Row(0), Column(col), Sticky("ns"), Padx("8 8"))
	col++

	// === View Section ===
	// Word wrap toggle button (default: enabled)
	wordWrapVar := Variable(true)
	app.wordWrapEnabled = true
	wordWrapBtn := toolbar.TCheckbutton(
		Image(iconWordWrap),
		Style("Toolbutton"),
		Variable(wordWrapVar),
		Command(func() {
			app.wordWrapEnabled = !app.wordWrapEnabled
			handleWordWrapToggle()
		}),
	)
	wordWrapBtn.WidgetState("selected") // Start selected (word wrap enabled)
	Grid(wordWrapBtn, Row(0), Column(col), Padx("2"))
	Tooltip(wordWrapBtn, "Toggle Word Wrap")
	col++

	// Separator
	sep3 := toolbar.TSeparator(Orient("vertical"))
	Grid(sep3, Row(0), Column(col), Sticky("ns"), Padx("8 8"))
	col++

	// === Help Section ===
	aboutBtn := toolbar.TButton(Image(iconAbout), Style("Toolbutton.TButton"), Command(handleAbout))
	Grid(aboutBtn, Row(0), Column(col), Padx("2"))
	Tooltip(aboutBtn, "About")
	col++

	// Separator before Exit
	sep4 := toolbar.TSeparator(Orient("vertical"))
	Grid(sep4, Row(0), Column(col), Sticky("ns"), Padx("8 8"))
	col++

	// Exit button
	exitBtn := toolbar.TButton(Image(iconExit), Style("Toolbutton.TButton"), Command(handleExit))
	Grid(exitBtn, Row(0), Column(col), Padx("2"))
	Tooltip(exitBtn, "Exit (Ctrl+Q)")
}

func setupKeyboardBindings() {
	// Keyboard bindings for common actions
	Bind(App, "<Control-n>", Command(func(e *Event) { handleNew() }))
	Bind(App, "<Control-o>", Command(func(e *Event) { handleOpen() }))
	Bind(App, "<Control-s>", Command(func(e *Event) { handleSave() }))
	Bind(App, "<Control-Shift-S>", Command(func(e *Event) { handleSaveAs() }))
	Bind(App, "<Control-f>", Command(func(e *Event) { handleFindFocus() }))
	Bind(App, "<Control-q>", Command(func(e *Event) { handleExit() }))
}

func createTextEditor(parent *TFrameWidget) {
	// Create frame for text and scrollbar
	textFrame := parent.TFrame()
	Grid(textFrame, Row(0), Column(0), Sticky("nsew"))
	GridColumnConfigure(parent, 0, Weight(1))
	GridRowConfigure(parent, 0, Weight(1))

	// Create vertical scrollbar
	vscroll := textFrame.TScrollbar(Orient("vertical"))
	Grid(vscroll, Row(0), Column(1), Sticky("ns"))

	// Create horizontal scrollbar (stored in app for toggling visibility)
	app.hscroll = textFrame.TScrollbar(Orient("horizontal"))
	// Don't grid the horizontal scrollbar initially - word wrap is enabled by default

	// Create text widget
	// Link scrollbars bidirectionally:
	// - Yscrollcommand/Xscrollcommand: text widget updates scrollbar position
	// - Scrollbar Command: scrollbar controls text widget view
	app.textWidget = textFrame.Text(
		Wrap("word"),
		Undo(true),
		Font("TkFixedFont"),
		Width(80),
		Height(25),
		Takefocus(1),
		Yscrollcommand(func(e *Event) { e.ScrollSet(vscroll) }),
		Xscrollcommand(func(e *Event) { e.ScrollSet(app.hscroll) }),
	)
	Grid(app.textWidget, Row(0), Column(0), Sticky("nsew"))

	// Set white background (like input boxes) - configure after creation to override theme
	app.textWidget.Configure(Background("#ffffff"))

	// Configure a custom "found" tag for search highlighting that remains visible without focus
	app.textWidget.TagConfigure("found", Background("#ffff00")) // Yellow highlight

	// Connect scrollbars to control text widget scrolling
	vscroll.Configure(Command(func(e *Event) { e.Yview(app.textWidget) }))
	app.hscroll.Configure(Command(func(e *Event) { e.Xview(app.textWidget) }))

	// Configure grid weights for text frame
	GridColumnConfigure(textFrame, 0, Weight(1))
	GridRowConfigure(textFrame, 0, Weight(1))
}

func createStatusBar() {
	statusFrame := TFrame(Padding("4 2 6 2"))

	Grid(statusFrame, Row(2), Column(0), Sticky("ew"))

	// Left side - modified indicator and filename
	app.leftLabel = statusFrame.TLabel(Txt("Ready"))
	Grid(app.leftLabel, Row(0), Column(0), Sticky("w"))

	// Center - Find edit box with placeholder
	app.findEntry = statusFrame.TEntry(Width(25), Font(defaultFontName), Textvariable(""), Placeholder("Find..."))
	Grid(app.findEntry, Row(0), Column(1))

	// Bind Enter key to perform search when find entry is focused
	Bind(app.findEntry, "<Return>", Command(func(e *Event) {
		handleFindNext(false)
	}))

	// Right side - line numbers
	app.statusLabel = statusFrame.TLabel(Txt(fmt.Sprintf(statusTextFormat, "1", "1", "1")))
	Grid(app.statusLabel, Row(0), Column(2), Sticky("e"))

	GridColumnConfigure(statusFrame, 0, Weight(1))
	GridColumnConfigure(statusFrame, 1, Weight(0))
	GridColumnConfigure(statusFrame, 2, Weight(1))
}

func clearSearchHighlight() {
	if app.textWidget != nil {
		app.textWidget.TagRemove("found", "1.0", "end")
	}
}

func setupTextChangeTracking() {
	// Bind to <<Modified>> virtual event - fires only when text actually changes
	Bind(app.textWidget, "<<Modified>>", Command(func(e *Event) {
		// Check if the widget's modified flag is set
		if app.textWidget.Modified() {
			if !app.modified {
				app.modified = true
				updateWindowTitle()
				updateLeftStatus()
			}
			// Clear search highlight when text changes
			clearSearchHighlight()
			// Reset the widget's modified flag so the event fires again on next change
			app.textWidget.SetModified(false)
		}
	}))

	// Bind to key release for updating cursor position in status bar
	Bind(app.textWidget, "<KeyRelease>", Command(func(e *Event) {
		updateStatusBar()
	}))

	// Bind to mouse clicks to update cursor position in status bar
	Bind(app.textWidget, "<ButtonRelease-1>", Command(func(e *Event) {
		updateStatusBar()
	}))
}

func updateStatusBar() {
	if app.textWidget == nil || app.statusLabel == nil {
		return
	}

	// Get current cursor position
	index := app.textWidget.Index("insert")
	parts := strings.Split(index, ".")
	line := "1"
	col := "1"
	if len(parts) >= 2 {
		line = parts[0]
		// Column is 0-based in Tk, display as 1-based
		colNum := 0
		fmt.Sscanf(parts[1], "%d", &colNum)
		col = fmt.Sprintf("%d", colNum+1)
	}

	// Count total lines
	endIndex := app.textWidget.Index("end-1c")
	endParts := strings.Split(endIndex, ".")
	totalLines := "1"
	if len(endParts) >= 1 {
		totalLines = endParts[0]
	}

	// Update status label
	statusText := fmt.Sprintf(statusTextFormat, line, col, totalLines)
	app.statusLabel.Configure(Txt(statusText))
}

func updateLeftStatus() {
	if app.leftLabel == nil {
		return
	}

	var status string
	if app.modified {
		status = "● Modified"
	} else {
		status = "Ready"
	}

	if app.currentFile != "" {
		status = status + " - " + filepath.Base(app.currentFile)
	}

	app.leftLabel.Configure(Txt(status))
}

func updateWindowTitle() {
	title := AppName
	if app.currentFile != "" {
		title = filepath.Base(app.currentFile) + " - " + AppName
	}
	if app.modified {
		title = "*" + title
	}
	App.WmTitle(title)
}

// File operations

func handleNew() {
	if app.modified {
		if !confirmDiscard() {
			return
		}
	}

	app.textWidget.Delete("1.0", "end")
	app.currentFile = ""
	clearPassword()
	app.modified = false
	app.textWidget.SetModified(false) // Reset widget's internal modified state
	// Position cursor at line 1, column 1
	app.textWidget.MarkSet("insert", "1.0")
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
}

func handleOpen() {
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
	filename := files[0]

	// Read the file
	data, err := os.ReadFile(filename)
	if err != nil {
		MessageBox(Icon("error"), Title("Error"), Msg(fmt.Sprintf("Failed to read file: %v", err)))
		return
	}

	content := string(data)

	// Check if file contains PGP message header
	if strings.HasPrefix(strings.TrimSpace(content), pgpMessageHeader) {
		// Encrypted file - ask for password and decrypt
		password := trimPasswordNewline(askPassword("Enter Password", "Enter the password to decrypt the file:", false))
		if len(password) == 0 {
			return
		}

		// Decrypt the content
		plaintext, err := DecryptText(content, password)
		if err != nil {
			wipeBytes(password)
			MessageBox(Icon("error"), Title("Decryption Error"), Msg(fmt.Sprintf("Failed to decrypt file: %v\n\nMake sure you entered the correct password.", err)))
			return
		}

		// Set the text
		app.textWidget.Delete("1.0", "end")
		app.textWidget.Insert("1.0", plaintext)
		app.currentFile = filename
		setPassword(password)
	} else {
		// Plain text file - open directly without decryption
		app.textWidget.Delete("1.0", "end")
		app.textWidget.Insert("1.0", content)
		app.currentFile = filename
		clearPassword() // No password for plain text files
	}

	app.modified = false
	app.textWidget.SetModified(false) // Reset widget's internal modified state
	// Position cursor at line 1, column 1
	app.textWidget.MarkSet("insert", "1.0")
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
}

func handleSave() {
	if app.currentFile == "" {
		handleSaveAs()
		return
	}

	// If we don't have a password yet, ask for one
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
	filename := GetSaveFile(
		Filetypes("{{Encrypted Files} {.asc}} {{All Files} {*}}"),
		Title("Save Encrypted File As"),
		Defaultextension(".asc"),
	)
	if filename == "" {
		return
	}

	// Ensure .asc extension
	if !strings.HasSuffix(strings.ToLower(filename), ".asc") {
		filename += ".asc"
	}

	// Always ask for a new password on Save As
	password := askPassword("Set Password", "Enter a password to encrypt the file:", true)
	if len(password) == 0 {
		return
	}

	app.currentFile = filename
	setPassword(password)
	saveFile(filename, app.password)
}

func saveFile(filename string, password []byte) {
	// Get the text content
	contentParts := app.textWidget.Get("1.0", "end-1c")
	content := ""
	if len(contentParts) > 0 {
		content = contentParts[0]
	}

	// Encrypt the content
	encrypted, err := EncryptText(content, password)
	if err != nil {
		MessageBox(Icon("error"), Title("Encryption Error"), Msg(fmt.Sprintf("Failed to encrypt: %v", err)))
		return
	}

	// Write to file
	err = os.WriteFile(filename, []byte(encrypted), 0644)
	if err != nil {
		MessageBox(Icon("error"), Title("Error"), Msg(fmt.Sprintf("Failed to write file: %v", err)))
		return
	}

	app.modified = false
	app.textWidget.SetModified(false) // Reset widget's internal modified state
	updateWindowTitle()
	updateLeftStatus()
}

// Password dialog using TEntry with Show("*") for password masking.
// Returns a mutable []byte copy so callers can wipe it; clears the entry widgets before closing.

func askPassword(title, message string, confirm bool) []byte {
	// Create a toplevel dialog
	dialog := Toplevel()
	dialog.WmTitle(title)
	dialog.Configure(Background(colorSystemButtonFace))
	WmTransient(dialog, App)
	dialog.SetResizable(false, false)

	var result []byte

	// Main frame
	frame := dialog.TFrame(Padding("20"))
	Grid(frame, Row(0), Column(0), Sticky("nsew"))

	// Message label
	msgLabel := frame.TLabel(Txt(message))
	Grid(msgLabel, Row(0), Column(0), Columnspan(2), Sticky("w"), Pady("0 10"))

	// Password entry using TEntry with masking
	pwdLabel := frame.TLabel(Txt("Password:"))
	Grid(pwdLabel, Row(1), Column(0), Sticky("e"), Padx("0 10"))
	passwordEntry := frame.TEntry(Width(30), Show("*"), Font(defaultFontName), Textvariable(""))
	Grid(passwordEntry, Row(1), Column(1), Sticky("w"))

	// Confirm password entry (if needed)
	var confirmEntry *TEntryWidget
	if confirm {
		confirmLabel := frame.TLabel(Txt("Confirm Password:"))
		Grid(confirmLabel, Row(2), Column(0), Sticky("e"), Padx("0 10"), Pady("5 0"))
		confirmEntry = frame.TEntry(Width(30), Show("*"), Font(defaultFontName), Textvariable(""))
		Grid(confirmEntry, Row(2), Column(1), Sticky("w"), Pady("5 0"))
	}

	// Button frame
	btnFrame := frame.TFrame()
	Grid(btnFrame, Row(3), Column(0), Columnspan(2), Pady("15 0"))

	okPressed := false

	onOK := func() {
		pwd := passwordEntry.Textvariable()
		if pwd == "" {
			MessageBox(Icon("warning"), Title("Warning"), Msg("Password cannot be empty."))
			return
		}
		if confirm && confirmEntry != nil {
			confirmPwd := confirmEntry.Textvariable()
			if pwd != confirmPwd {
				MessageBox(Icon("warning"), Title("Warning"), Msg("Passwords do not match."))
				return
			}
		}
		result = []byte(pwd)
		// Clear entry widgets so the password is not left in the UI variables
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		okPressed = true
		Destroy(dialog)
	}

	okBtn := btnFrame.TButton(Txt("OK"), Width(10), Command(onOK))
	Grid(okBtn, Row(0), Column(0), Padx("0 5"))

	cancelBtn := btnFrame.TButton(Txt("Cancel"), Width(10), Command(func() {
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		Destroy(dialog)
	}))
	Grid(cancelBtn, Row(0), Column(1))

	// Bind Enter key to OK
	Bind(dialog, "<Return>", Command(func(e *Event) {
		onOK()
	}))

	// Bind Escape key to Cancel
	Bind(dialog, "<Escape>", Command(func(e *Event) {
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		Destroy(dialog)
	}))

	// Center the dialog on screen
	dialog.Center()

	// Focus the password entry
	Focus(passwordEntry)

	// Make dialog modal
	Grab(dialog)
	dialog.Wait()
	GrabRelease(dialog)

	if okPressed {
		return result
	}
	return nil
}

// Confirm discard changes dialog

func confirmDiscard() bool {
	response := MessageBox(
		Icon("question"),
		Title("Unsaved Changes"),
		Msg("You have unsaved changes. Do you want to discard them?"),
		Type("yesno"),
	)
	return response == "yes"
}

// Edit operations

func handleCut() {
	app.textWidget.Cut()
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
}

func handleCopy() {
	app.textWidget.Copy()
}

func handlePaste() {
	app.textWidget.Paste()
	app.modified = true
	updateWindowTitle()
	updateLeftStatus()
}

func handleSelectAll() {
	app.textWidget.SelectAll()
}

func handleFindFocus() {
	if app.findEntry != nil {
		Focus(app.findEntry)
	}
}

func handleFindNext(fromStart bool) {
	if app.findEntry == nil || app.textWidget == nil {
		return
	}

	searchText := app.findEntry.Textvariable()
	if searchText == "" {
		return
	}

	// Get the full text content
	contentParts := app.textWidget.Get("1.0", "end-1c")
	content := ""
	if len(contentParts) > 0 {
		content = contentParts[0]
	}

	// Convert both to lowercase for case-insensitive search
	contentLower := strings.ToLower(content)
	searchLower := strings.ToLower(searchText)

	// Determine start position for search
	var startCharIndex int
	if fromStart {
		startCharIndex = 0
	} else {
		// Get current cursor position and convert to character index
		insertIndex := app.textWidget.Index("insert")
		startCharIndex = textIndexToCharIndex(content, insertIndex) + 1
	}
	// Clamp so we never slice past the end (empty doc / cursor at EOF used to panic)
	if startCharIndex < 0 {
		startCharIndex = 0
	}
	if startCharIndex > len(contentLower) {
		startCharIndex = len(contentLower)
	}

	// Search for the text starting from startCharIndex
	foundPos := strings.Index(contentLower[startCharIndex:], searchLower)

	if foundPos == -1 {
		if fromStart {
			// Already searched from start, text not found
			MessageBox(Icon("info"), Title("Find"), Msg(fmt.Sprintf("Cannot find \"%s\"", searchText)))
		} else {
			// Ask if user wants to wrap around
			response := MessageBox(
				Icon("question"),
				Title("Find"),
				Msg(fmt.Sprintf("Cannot find \"%s\" from current position.\n\nDo you want to search from the beginning?", searchText)),
				Type("yesno"),
			)
			if response == "yes" {
				handleFindNext(true)
			}
		}
		return
	}

	// Calculate actual position in original text
	actualPos := startCharIndex + foundPos

	// Convert character index to Tk text index (line.column)
	startIndex := charIndexToTextIndex(content, actualPos)
	endIndex := charIndexToTextIndex(content, actualPos+len(searchText))

	// Remove any existing search highlight
	app.textWidget.TagRemove("found", "1.0", "end")

	// Move cursor to the found position and highlight the text
	app.textWidget.MarkSet("insert", startIndex)
	app.textWidget.TagAdd("found", startIndex, endIndex)

	// Make sure the found text is visible
	app.textWidget.See(startIndex)

	// Keep focus on the find entry so user can continue searching
	// The "found" tag highlight remains visible without focus

	// Update status bar
	updateStatusBar()
}

// textIndexToCharIndex converts a Tk text index (line.column) to a byte index in content.
func textIndexToCharIndex(content string, tkIndex string) int {
	parts := strings.Split(tkIndex, ".")
	if len(parts) != 2 {
		return 0
	}

	var line, col int
	fmt.Sscanf(parts[0], "%d", &line)
	fmt.Sscanf(parts[1], "%d", &col)
	if line < 1 {
		line = 1
	}
	if col < 0 {
		col = 0
	}

	currentLine := 1
	lineStart := 0
	for i := 0; i < len(content); i++ {
		if currentLine == line {
			idx := lineStart + col
			if idx > len(content) {
				return len(content)
			}
			return idx
		}
		if content[i] == '\n' {
			currentLine++
			lineStart = i + 1
		}
	}

	if currentLine == line {
		idx := lineStart + col
		if idx > len(content) {
			return len(content)
		}
		return idx
	}

	return len(content)
}

// charIndexToTextIndex converts a character index to a Tk text index (line.column)
func charIndexToTextIndex(content string, charIndex int) string {
	if charIndex < 0 {
		charIndex = 0
	}
	if charIndex > len(content) {
		charIndex = len(content)
	}

	line := 1
	col := 0
	for i := 0; i < charIndex && i < len(content); i++ {
		if content[i] == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}

	return fmt.Sprintf("%d.%d", line, col)
}

// View operations

func handleWordWrapToggle() {
	if app.wordWrapEnabled {
		// Enable word wrap, hide horizontal scrollbar
		app.textWidget.Configure(Wrap("word"))
		GridForget(app.hscroll.Window)
	} else {
		// Disable word wrap, show horizontal scrollbar
		app.textWidget.Configure(Wrap("none"))
		Grid(app.hscroll, Row(1), Column(0), Sticky("ew"))
	}
}

// About dialog

func handleAbout() {
	aboutText := fmt.Sprintf(`%s
Version %s

A secure text editor that encrypts files using OpenPGP algorithms.

Files are encrypted with AES-256 and stored in
the standard OpenPGP ASCII-armored format (.asc),
compatible with other OpenPGP tools.

© 2024-2026 Ivan Voras <ivoras@gmail.com> - Licensed under GPLv3 with additional terms.`, AppName, AppVersion)

	MessageBox(
		Icon("info"),
		Title("About "+AppName),
		Msg(aboutText),
	)
}

// Exit handler

func handleExit() {
	if app.modified {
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
				// Save was cancelled or failed
				return
			}
		case "cancel":
			return
		}
	}
	clearPassword()
	Destroy(App)
}
