package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/adrg/xdg"
	. "modernc.org/tk9.0"
)

const settingsRelPath = "EncryptedNotepad2/config.json"

// Settings holds persisted user preferences.
type Settings struct {
	Theme                string `json:"theme"`
	ShowFilenameInTitle  bool   `json:"showFilenameInTitle"`
	ShowToolbar          bool   `json:"showToolbar"`
	ShowStatusBar        bool   `json:"showStatusBar"`
	FontFamily           string `json:"fontFamily"`
	FontSize             int    `json:"fontSize"`
	WordWrap             bool   `json:"wordWrap"`
	ShowLineNumbers      bool   `json:"showLineNumbers"`
	MarkdownHighlight    bool   `json:"markdownHighlight"`
	AutoLockMinutes      int    `json:"autoLockMinutes"`
	MinPasswordStrength  string `json:"minPasswordStrength"`
	ClearClipboardOnLock bool   `json:"clearClipboardOnLock"`
}

var settingsPathOverride string

func defaultSettings() Settings {
	return Settings{
		Theme:               "system",
		ShowFilenameInTitle: true,
		ShowToolbar:         true,
		ShowStatusBar:       true,
		FontFamily:          "",
		FontSize:            11,
		WordWrap:            true,
		ShowLineNumbers:     true,
		MarkdownHighlight:   true,
		AutoLockMinutes:     0,
		MinPasswordStrength: "off",
	}
}

func settingsPath() (string, error) {
	if settingsPathOverride != "" {
		return settingsPathOverride, nil
	}
	return xdg.ConfigFile(settingsRelPath)
}

func normalizeSettings(s Settings) Settings {
	d := defaultSettings()
	theme := strings.ToLower(strings.TrimSpace(s.Theme))
	switch theme {
	case "light", "dark", "system":
		d.Theme = theme
	}
	d.ShowFilenameInTitle = s.ShowFilenameInTitle
	d.ShowToolbar = s.ShowToolbar
	d.ShowStatusBar = s.ShowStatusBar
	d.FontFamily = strings.TrimSpace(s.FontFamily)
	if s.FontSize >= 8 && s.FontSize <= 36 {
		d.FontSize = s.FontSize
	}
	d.WordWrap = s.WordWrap
	d.ShowLineNumbers = s.ShowLineNumbers
	d.MarkdownHighlight = s.MarkdownHighlight
	switch s.AutoLockMinutes {
	case 0, 5, 10, 15, 30:
		d.AutoLockMinutes = s.AutoLockMinutes
	}
	min := strings.ToLower(strings.TrimSpace(s.MinPasswordStrength))
	switch min {
	case "off", "fair", "good", "strong":
		d.MinPasswordStrength = min
	}
	d.ClearClipboardOnLock = s.ClearClipboardOnLock
	return d
}

func loadSettings() Settings {
	path, err := settingsPath()
	if err != nil {
		return defaultSettings()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		s := defaultSettings()
		s.ShowToolbar = true
		s.ShowStatusBar = true
		s.ShowFilenameInTitle = true
		s.WordWrap = true
		s.ShowLineNumbers = true
		s.MarkdownHighlight = true
		return s
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings()
	}
	// Distinguishing missing bools from false: treat a completely empty
	// object as defaults. Any successfully decoded file is normalized.
	return normalizeSettings(s)
}

func loadSettingsFrom(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultSettings(), err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings(), err
	}
	return normalizeSettings(s), nil
}

func saveSettingsTo(path string, s Settings) error {
	s = normalizeSettings(s)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func saveSettings() {
	path, err := settingsPath()
	if err != nil {
		return
	}
	_ = saveSettingsTo(path, app.settings)
}

var curatedFonts = []string{
	"Cascadia Mono",
	"Cascadia Code",
	"Consolas",
	"Courier New",
	"DejaVu Sans Mono",
	"Liberation Mono",
	"Menlo",
	"Monaco",
	"Noto Sans Mono",
	"Source Code Pro",
	"Ubuntu Mono",
	"TkFixedFont",
}

func preferredDefaultFont() string {
	if runtime.GOOS == "windows" {
		return "Consolas"
	}
	return "DejaVu Sans Mono"
}

func resolveFontFamily(requested string, installed []string) string {
	have := map[string]string{}
	for _, f := range installed {
		have[strings.ToLower(f)] = f
	}
	try := []string{}
	if requested != "" {
		try = append(try, requested)
	}
	try = append(try, preferredDefaultFont())
	try = append(try, curatedFonts...)
	for _, name := range try {
		if name == "TkFixedFont" {
			return "TkFixedFont"
		}
		if actual, ok := have[strings.ToLower(name)]; ok {
			return actual
		}
	}
	return "TkFixedFont"
}

func fontSizeWithZoom(base, zoomPercent int) int {
	if base < 8 {
		base = 8
	}
	if zoomPercent < 50 {
		zoomPercent = 50
	}
	if zoomPercent > 300 {
		zoomPercent = 300
	}
	size := int(float64(base)*float64(zoomPercent)/100.0 + 0.5)
	if size < 8 {
		size = 8
	}
	if size > 48 {
		size = 48
	}
	return size
}

func applySettingsToUI() {
	app.wordWrapEnabled = app.settings.WordWrap
	app.lineNumbersOn = app.settings.ShowLineNumbers
	if app.wrapVar != nil {
		if app.wordWrapEnabled {
			app.wrapVar.Set(1)
		} else {
			app.wrapVar.Set(0)
		}
	}
	if app.linesVar != nil {
		if app.lineNumbersOn {
			app.linesVar.Set(1)
		} else {
			app.linesVar.Set(0)
		}
	}
	handleWordWrapToggle()
	setLineNumbersVisible(app.lineNumbersOn)
	applyEditorFont()
	setToolbarVisible(app.settings.ShowToolbar)
	setStatusBarVisible(app.settings.ShowStatusBar)
	scheduleMarkdownHighlight()
	scheduleAutoLock()
	updateWindowTitle()
	updateStatusBar()
}

func handleSettings() {
	s := app.settings
	dialog := Toplevel()
	dialog.WmTitle("Settings")
	WmTransient(dialog, App)
	dialog.SetResizable(false, false)

	root := dialog.TFrame(Padding("12 12 12 12"))
	Grid(root, Row(0), Column(0), Sticky("nsew"))
	GridColumnConfigure(dialog, 0, Weight(1))
	GridRowConfigure(dialog, 0, Weight(1))

	nb := root.TNotebook()
	Grid(nb, Row(0), Column(0), Sticky("nsew"))
	GridColumnConfigure(root, 0, Weight(1))
	GridRowConfigure(root, 0, Weight(1))

	appearance := nb.TFrame(Padding("12"))
	nb.Add(appearance, Txt("Appearance"))
	editorTab := nb.TFrame(Padding("12"))
	nb.Add(editorTab, Txt("Editor"))
	securityTab := nb.TFrame(Padding("12"))
	nb.Add(securityTab, Txt("Security"))

	// Appearance
	Grid(appearance.TLabel(Txt("Theme:")), Row(0), Column(0), Sticky("w"), Pady("0 8"))
	themeCombo := appearance.TCombobox(State("readonly"), Values([]string{"System", "Light", "Dark"}), Width(18))
	switch s.Theme {
	case "light":
		themeCombo.Current(1)
	case "dark":
		themeCombo.Current(2)
	default:
		themeCombo.Current(0)
	}
	Grid(themeCombo, Row(0), Column(1), Sticky("w"), Pady("0 8"), Padx("8 0"))

	titleVar := Variable(boolToInt(s.ShowFilenameInTitle))
	titleSw := appearance.TCheckbutton(Txt("Show filename in window title"), Style("Switch.TCheckbutton"), titleVar)
	Grid(titleSw, Row(1), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	tbVar := Variable(boolToInt(s.ShowToolbar))
	tbSw := appearance.TCheckbutton(Txt("Show toolbar"), Style("Switch.TCheckbutton"), tbVar)
	Grid(tbSw, Row(2), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	sbVar := Variable(boolToInt(s.ShowStatusBar))
	sbSw := appearance.TCheckbutton(Txt("Show status bar"), Style("Switch.TCheckbutton"), sbVar)
	Grid(sbSw, Row(3), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	// Editor
	Grid(editorTab.TLabel(Txt("Font family:")), Row(0), Column(0), Sticky("w"), Pady("0 8"))
	installed := FontFamilies()
	families := uniqueFonts(append(append([]string{}, curatedFonts...), installed...))
	sort.Slice(families, func(i, j int) bool { return strings.ToLower(families[i]) < strings.ToLower(families[j]) })
	fontCombo := editorTab.TCombobox(Values(families), Width(28))
	resolved := resolveFontFamily(s.FontFamily, installed)
	fontCombo.Configure(Textvariable(resolved))
	Grid(fontCombo, Row(0), Column(1), Sticky("w"), Pady("0 8"), Padx("8 0"))

	Grid(editorTab.TLabel(Txt("Font size:")), Row(1), Column(0), Sticky("w"), Pady("0 8"))
	sizeSpin := editorTab.TSpinbox(From(8), To(36), Increment(1), Width(6), Textvariable(itoa(s.FontSize)))
	Grid(sizeSpin, Row(1), Column(1), Sticky("w"), Pady("0 8"), Padx("8 0"))

	wrapVar := Variable(boolToInt(s.WordWrap))
	wrapSw := editorTab.TCheckbutton(Txt("Word wrap"), Style("Switch.TCheckbutton"), wrapVar)
	Grid(wrapSw, Row(2), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	lnVar := Variable(boolToInt(s.ShowLineNumbers))
	lnSw := editorTab.TCheckbutton(Txt("Show line numbers"), Style("Switch.TCheckbutton"), lnVar)
	Grid(lnSw, Row(3), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	mdVar := Variable(boolToInt(s.MarkdownHighlight))
	mdSw := editorTab.TCheckbutton(Txt("Markdown syntax highlighting"), Style("Switch.TCheckbutton"), mdVar)
	Grid(mdSw, Row(4), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	// Security
	Grid(securityTab.TLabel(Txt("Auto-lock after:")), Row(0), Column(0), Sticky("w"), Pady("0 8"))
	lockCombo := securityTab.TCombobox(State("readonly"), Values([]string{"Off", "5 minutes", "10 minutes", "15 minutes", "30 minutes"}), Width(18))
	switch s.AutoLockMinutes {
	case 5:
		lockCombo.Current(1)
	case 10:
		lockCombo.Current(2)
	case 15:
		lockCombo.Current(3)
	case 30:
		lockCombo.Current(4)
	default:
		lockCombo.Current(0)
	}
	Grid(lockCombo, Row(0), Column(1), Sticky("w"), Pady("0 8"), Padx("8 0"))

	Grid(securityTab.TLabel(Txt("Minimum password strength:")), Row(1), Column(0), Sticky("w"), Pady("0 8"))
	strCombo := securityTab.TCombobox(State("readonly"), Values([]string{"Off", "Fair", "Good", "Strong"}), Width(18))
	switch s.MinPasswordStrength {
	case "fair":
		strCombo.Current(1)
	case "good":
		strCombo.Current(2)
	case "strong":
		strCombo.Current(3)
	default:
		strCombo.Current(0)
	}
	Grid(strCombo, Row(1), Column(1), Sticky("w"), Pady("0 8"), Padx("8 0"))

	clipVar := Variable(boolToInt(s.ClearClipboardOnLock))
	clipSw := securityTab.TCheckbutton(Txt("Clear clipboard on lock and exit"), Style("Switch.TCheckbutton"), clipVar)
	Grid(clipSw, Row(2), Column(0), Columnspan(2), Sticky("w"), Pady("4"))

	btnFrame := root.TFrame()
	Grid(btnFrame, Row(1), Column(0), Sticky("e"), Pady("12 0"))

	closed := false
	onOK := func() {
		ns := app.settings
		switch themeCombo.Current(nil) {
		case "1":
			ns.Theme = "light"
		case "2":
			ns.Theme = "dark"
		default:
			ns.Theme = "system"
		}
		ns.ShowFilenameInTitle = varIsOn(titleVar)
		ns.ShowToolbar = varIsOn(tbVar)
		ns.ShowStatusBar = varIsOn(sbVar)
		ns.FontFamily = fontCombo.Textvariable()
		if n := atoi(sizeSpin.Textvariable()); n >= 8 && n <= 36 {
			ns.FontSize = n
		}
		ns.WordWrap = varIsOn(wrapVar)
		ns.ShowLineNumbers = varIsOn(lnVar)
		ns.MarkdownHighlight = varIsOn(mdVar)
		switch lockCombo.Current(nil) {
		case "1":
			ns.AutoLockMinutes = 5
		case "2":
			ns.AutoLockMinutes = 10
		case "3":
			ns.AutoLockMinutes = 15
		case "4":
			ns.AutoLockMinutes = 30
		default:
			ns.AutoLockMinutes = 0
		}
		switch strCombo.Current(nil) {
		case "1":
			ns.MinPasswordStrength = "fair"
		case "2":
			ns.MinPasswordStrength = "good"
		case "3":
			ns.MinPasswordStrength = "strong"
		default:
			ns.MinPasswordStrength = "off"
		}
		ns.ClearClipboardOnLock = varIsOn(clipVar)

		app.settings = normalizeSettings(ns)
		saveSettings()
		applyThemeFromSettings()
		applySettingsToUI()
		closed = true
		Destroy(dialog)
	}

	okBtn := btnFrame.TButton(Txt("OK"), Style("Accent.TButton"), Width(10), Command(onOK))
	Grid(okBtn, Row(0), Column(0), Padx("0 8"))
	cancelBtn := btnFrame.TButton(Txt("Cancel"), Width(10), Command(func() {
		Destroy(dialog)
	}))
	Grid(cancelBtn, Row(0), Column(1))

	Bind(dialog, "<Return>", Command(func(e *Event) { onOK() }))
	Bind(dialog, "<Escape>", Command(func(e *Event) { Destroy(dialog) }))

	dialog.Center()
	Grab(dialog)
	dialog.Wait()
	GrabRelease(dialog)
	_ = closed
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func varIsOn(v *VariableOpt) bool {
	if v == nil {
		return false
	}
	switch v.Get() {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func uniqueFonts(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range in {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		key := strings.ToLower(f)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, f)
	}
	return out
}

func itoa(n int) string {
	return strings.TrimSpace(strings.Replace(formatInt(n), "+", "", 1))
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func atoi(s string) int {
	n := 0
	sign := 1
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n * sign
}
