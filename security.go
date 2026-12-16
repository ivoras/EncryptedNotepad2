package main

import (
	"fmt"
	"time"

	. "modernc.org/tk9.0"
)

func wipeBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func clearPassword() {
	wipeBytes(app.password)
	app.password = nil
}

func setPassword(password []byte) {
	clearPassword()
	app.password = password
}

func trimPasswordNewline(password []byte) []byte {
	if len(password) > 0 && password[len(password)-1] == '\n' {
		password[len(password)-1] = 0
		password = password[:len(password)-1]
	}
	return password
}

func noteActivity() {
	app.lastActivity = time.Now()
	scheduleAutoLock()
}

func scheduleAutoLock() {
	if app.lockAfterID != "" {
		TclAfterCancel(app.lockAfterID)
		app.lockAfterID = ""
	}
	mins := app.settings.AutoLockMinutes
	if mins <= 0 || app.locked {
		return
	}
	app.lockAfterID = TclAfter(time.Duration(mins)*time.Minute, func() {
		app.lockAfterID = ""
		handleAutoLock()
	})
}

func handleAutoLock() {
	if app.locked {
		return
	}
	if len(app.password) == 0 {
		// Untitled/plaintext buffers have no session password; skip rather
		// than encrypting (or losing) unsaved work.
		scheduleAutoLock()
		return
	}
	lockSession(false)
}

func handleLockNow() {
	if app.locked {
		return
	}
	lockSession(true)
}

func lockSession(interactive bool) {
	if app.locked {
		return
	}
	content := editorContent()
	if len(app.password) == 0 {
		if !interactive {
			return
		}
		if content == "" && app.currentFile == "" {
			showLockOverlay()
			app.locked = true
			updateWindowTitle()
			updateLeftStatus()
			return
		}
		pw := askPassword("Lock Document", "Set a password to lock this document:", true)
		if len(pw) == 0 {
			return
		}
		setPassword(pw)
	}
	encrypted, err := EncryptText(content, app.password)
	if err != nil {
		if interactive {
			MessageBox(Icon("error"), Title("Lock Error"), Msg(fmt.Sprintf("Failed to lock document: %v", err)))
		}
		return
	}
	app.lockSnapshot = encrypted
	app.lockWasModified = app.modified
	app.lockFile = app.currentFile
	app.locked = true
	hideFindBar()
	setEditorContent("")
	clearPassword()
	clearFindHighlights()
	clearMarkdownTags()
	if app.settings.ClearClipboardOnLock {
		ClipboardClear()
	}
	showLockOverlay()
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
}

func unlockSession(password []byte) bool {
	if !app.locked {
		return true
	}
	if app.lockSnapshot == "" {
		setPassword(password)
		app.locked = false
		hideLockOverlay()
		updateWindowTitle()
		updateLeftStatus()
		updateStatusBar()
		scheduleAutoLock()
		return true
	}
	plain, err := DecryptText(app.lockSnapshot, password)
	if err != nil {
		return false
	}
	setEditorContent(plain)
	setPassword(append([]byte(nil), password...))
	app.currentFile = app.lockFile
	app.modified = app.lockWasModified
	app.lockSnapshot = ""
	app.locked = false
	hideLockOverlay()
	app.textWidget.SetModified(false)
	updateWindowTitle()
	updateLeftStatus()
	updateStatusBar()
	scheduleMarkdownHighlight()
	refreshGutter()
	scheduleAutoLock()
	Focus(app.textWidget)
	return true
}

func createLockOverlay(parent *TFrameWidget) {
	app.lockOverlay = parent.TFrame(Padding("24"))
	inner := app.lockOverlay.TFrame()
	Grid(inner, Row(0), Column(0))
	GridColumnConfigure(app.lockOverlay, 0, Weight(1))
	GridRowConfigure(app.lockOverlay, 0, Weight(1))

	Grid(inner.TLabel(Txt("Document locked"), Font("TkHeadingFont")), Row(0), Column(0), Columnspan(2), Pady("0 8"))
	app.lockHint = inner.TLabel(Txt("Enter the password to unlock."), Style("StatusMuted.TLabel"))
	Grid(app.lockHint, Row(1), Column(0), Columnspan(2), Pady("0 12"))

	Grid(inner.TLabel(Txt("Password:")), Row(2), Column(0), Sticky("e"), Padx("0 8"))
	app.lockEntry = inner.TEntry(Width(28), Show("*"))
	Grid(app.lockEntry, Row(2), Column(1), Sticky("w"))

	btn := inner.TButton(Txt("Unlock"), Style("Accent.TButton"), Width(12), Command(func() {
		tryUnlockFromOverlay()
	}))
	Grid(btn, Row(3), Column(0), Columnspan(2), Pady("16 0"))

	Bind(app.lockEntry, "<Return>", Command(func(e *Event) { tryUnlockFromOverlay() }))
}

func tryUnlockFromOverlay() {
	if app.lockEntry == nil {
		return
	}
	pw := []byte(app.lockEntry.Textvariable())
	if len(pw) == 0 && app.lockSnapshot != "" {
		if app.lockHint != nil {
			app.lockHint.Configure(Txt("Password cannot be empty."), Style("StatusError.TLabel"))
		}
		return
	}
	if !unlockSession(pw) {
		wipeBytes(pw)
		app.lockEntry.Configure(Textvariable(""))
		if app.lockHint != nil {
			app.lockHint.Configure(Txt("Incorrect password."), Style("StatusError.TLabel"))
		}
		return
	}
	wipeBytes(pw)
	app.lockEntry.Configure(Textvariable(""))
	if app.lockHint != nil {
		app.lockHint.Configure(Txt("Enter the password to unlock."), Style("StatusMuted.TLabel"))
	}
}

func showLockOverlay() {
	if app.paned != nil {
		GridForget(app.paned.Window)
	}
	if app.lockOverlay != nil {
		Grid(app.lockOverlay, Row(0), Column(0), Sticky("nsew"))
		if app.lockEntry != nil {
			app.lockEntry.Configure(Textvariable(""))
			Focus(app.lockEntry)
		}
	}
}

func hideLockOverlay() {
	if app.lockOverlay != nil {
		GridForget(app.lockOverlay.Window)
	}
	if app.paned != nil {
		Grid(app.paned, Row(0), Column(0), Sticky("nsew"))
	}
}

func handleChangePassword() {
	if app.locked {
		return
	}
	if len(app.password) == 0 && app.currentFile == "" && editorContent() == "" {
		pw := askPassword("Set Password", "Enter a password to encrypt this document:", true)
		if len(pw) == 0 {
			return
		}
		setPassword(pw)
		updateBadge()
		return
	}
	if len(app.password) > 0 {
		old := askPassword("Current Password", "Enter the current password:", false)
		if len(old) == 0 {
			return
		}
		if string(old) != string(app.password) {
			wipeBytes(old)
			MessageBox(Icon("error"), Title("Change Password"), Msg("Current password is incorrect."))
			return
		}
		wipeBytes(old)
	}
	nw := askPassword("New Password", "Enter a new password to encrypt the file:", true)
	if len(nw) == 0 {
		return
	}
	setPassword(nw)
	if app.currentFile != "" {
		saveFile(app.currentFile, app.password)
	} else {
		app.modified = true
		updateWindowTitle()
		updateLeftStatus()
	}
	updateBadge()
}

// askPassword shows a modal password dialog. When confirm is true, a second
// field, strength meter, and minimum-strength check are used.
func askPassword(title, message string, confirm bool) []byte {
	dialog := Toplevel()
	dialog.WmTitle(title)
	WmTransient(dialog, App)
	dialog.SetResizable(false, false)

	var result []byte
	frame := dialog.TFrame(Padding("20"))
	Grid(frame, Row(0), Column(0), Sticky("nsew"))

	msgLabel := frame.TLabel(Txt(message))
	Grid(msgLabel, Row(0), Column(0), Columnspan(3), Sticky("w"), Pady("0 10"))

	Grid(frame.TLabel(Txt("Password:")), Row(1), Column(0), Sticky("e"), Padx("0 10"))
	passwordEntry := frame.TEntry(Width(30), Show("*"))
	Grid(passwordEntry, Row(1), Column(1), Sticky("w"))
	showing := false
	eyeBtn := frame.TButton(Image(app.iconEye), Style("Toolbutton.TButton"), Command(func() {}))
	toggleShow := func() {
		showing = !showing
		if showing {
			passwordEntry.Configure(Show(""))
			if app.iconEyeOff != nil {
				eyeBtn.Configure(Image(app.iconEyeOff))
			}
		} else {
			passwordEntry.Configure(Show("*"))
			if app.iconEye != nil {
				eyeBtn.Configure(Image(app.iconEye))
			}
		}
	}
	eyeBtn.Configure(Command(toggleShow))
	Grid(eyeBtn, Row(1), Column(2), Padx("4 0"))
	Tooltip(eyeBtn, "Show / hide password")

	var confirmEntry *TEntryWidget
	row := 2
	if confirm {
		Grid(frame.TLabel(Txt("Confirm:")), Row(row), Column(0), Sticky("e"), Padx("0 10"), Pady("6 0"))
		confirmEntry = frame.TEntry(Width(30), Show("*"))
		Grid(confirmEntry, Row(row), Column(1), Sticky("w"), Pady("6 0"))
		row++
	}

	meter := frame.TProgressbar(Orient("horizontal"), Mode("determinate"), Maximum(100), Value(0), Length(220))
	Grid(meter, Row(row), Column(1), Sticky("w"), Pady("8 0"))
	strengthLabel := frame.TLabel(Txt(""), Style("StatusMuted.TLabel"))
	Grid(strengthLabel, Row(row), Column(2), Sticky("w"), Padx("8 0"), Pady("8 0"))
	row++

	hint := frame.TLabel(Txt(""), Style("StatusError.TLabel"))
	Grid(hint, Row(row), Column(0), Columnspan(3), Sticky("w"), Pady("6 0"))
	row++

	updateMeter := func() {
		pw := passwordEntry.Textvariable()
		score := ScorePassword(pw)
		meter.Configure(Value(score.Percent))
		strengthLabel.Configure(Txt(score.Label))
		switch score.Rank {
		case passwordRankStrong:
			strengthLabel.Configure(Style("StatusEncrypted.TLabel"))
		case passwordRankGood:
			strengthLabel.Configure(Style("StatusEncrypted.TLabel"))
		case passwordRankFair:
			strengthLabel.Configure(Style("StatusPlain.TLabel"))
		default:
			strengthLabel.Configure(Style("StatusError.TLabel"))
		}
	}

	Bind(passwordEntry, "<KeyRelease>", Command(func(e *Event) { updateMeter() }))
	updateMeter()

	btnFrame := frame.TFrame()
	Grid(btnFrame, Row(row), Column(0), Columnspan(3), Pady("14 0"))

	okPressed := false
	onOK := func() {
		pwd := passwordEntry.Textvariable()
		if pwd == "" {
			hint.Configure(Txt("Password cannot be empty."))
			return
		}
		if confirm {
			if confirmEntry != nil && pwd != confirmEntry.Textvariable() {
				hint.Configure(Txt("Passwords do not match."))
				return
			}
			if !PasswordMeetsMinimum(pwd, app.settings.MinPasswordStrength) {
				hint.Configure(Txt(fmt.Sprintf("Password does not meet the minimum strength (%s).", app.settings.MinPasswordStrength)))
				return
			}
		}
		result = []byte(pwd)
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		okPressed = true
		Destroy(dialog)
	}

	okBtn := btnFrame.TButton(Txt("OK"), Style("Accent.TButton"), Width(10), Command(onOK))
	Grid(okBtn, Row(0), Column(0), Padx("0 5"))
	cancelBtn := btnFrame.TButton(Txt("Cancel"), Width(10), Command(func() {
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		Destroy(dialog)
	}))
	Grid(cancelBtn, Row(0), Column(1))

	Bind(dialog, "<Return>", Command(func(e *Event) { onOK() }))
	Bind(dialog, "<Escape>", Command(func(e *Event) {
		passwordEntry.Configure(Textvariable(""))
		if confirmEntry != nil {
			confirmEntry.Configure(Textvariable(""))
		}
		Destroy(dialog)
	}))

	dialog.Center()
	Focus(passwordEntry)
	Grab(dialog)
	dialog.Wait()
	GrabRelease(dialog)

	if okPressed {
		return result
	}
	return nil
}
