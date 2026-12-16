package main

import (
	_ "embed"
	"fmt"
	"strings"

	. "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/themedetector"
	_ "modernc.org/tk9.0/themes/azure"
)

const iconSize = 18

//go:embed Icon.png
var appIconData []byte

//go:embed icons/new.svg
var iconNewData []byte

//go:embed icons/open.svg
var iconOpenData []byte

//go:embed icons/save.svg
var iconSaveData []byte

//go:embed icons/search.svg
var iconSearchData []byte

//go:embed icons/word-wrap.svg
var iconWordWrapData []byte

const (
	svgUndo        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 5.5 5.5a5.5 5.5 0 0 1-5.5 5.5H11"/></svg>`
	svgRedo        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 14 5-5-5-5"/><path d="M20 9H9.5A5.5 5.5 0 0 0 4 14.5A5.5 5.5 0 0 0 9.5 20H13"/></svg>`
	svgLock        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`
	svgSettings    = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 21v-7"/><path d="M4 10V3"/><path d="M12 21v-9"/><path d="M12 8V3"/><path d="M20 21v-5"/><path d="M20 12V3"/><path d="M2 14h4"/><path d="M10 8h4"/><path d="M18 16h4"/></svg>`
	svgLineNumbers = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="10" x2="21" y1="6" y2="6"/><line x1="10" x2="21" y1="12" y2="12"/><line x1="10" x2="21" y1="18" y2="18"/><path d="M4 6h1v4"/><path d="M4 10h2"/><path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"/></svg>`
	svgPreview     = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/></svg>`
	svgMoon        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>`
	svgSun         = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/></svg>`
	svgEye         = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg>`
	svgEyeOff      = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#202020" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/></svg>`
)

// ThemePalette is the semantic color set for classic Tk widgets (text, canvas)
// that Azure does not style.
type ThemePalette struct {
	EditorBg      string
	EditorFg      string
	Insert        string
	SelectBg      string
	SelectFg      string
	GutterBg      string
	GutterFg      string
	GutterCurrent string
	FoundBg       string
	FoundCurrent  string
	Surface       string
	Icon          string
	BadgeEnc      string
	BadgePlain    string
	BadgeNew      string
	Muted         string
	Heading       string
	CodeFg        string
	CodeBg        string
	Quote         string
	Link          string
	List          string
	Bold          string
	HR            string
}

var lightPalette = ThemePalette{
	EditorBg:      "#ffffff",
	EditorFg:      "#1f1f1f",
	Insert:        "#1f1f1f",
	SelectBg:      "#cce8ff",
	SelectFg:      "#000000",
	GutterBg:      "#f4f4f4",
	GutterFg:      "#888888",
	GutterCurrent: "#333333",
	FoundBg:       "#ffe082",
	FoundCurrent:  "#ffb300",
	Surface:       "#f5f5f5",
	Icon:          "#333333",
	BadgeEnc:      "#2e7d32",
	BadgePlain:    "#ef6c00",
	BadgeNew:      "#616161",
	Muted:         "#6b6b6b",
	Heading:       "#0550ae",
	CodeFg:        "#cf222e",
	CodeBg:        "#f6f8fa",
	Quote:         "#656d76",
	Link:          "#0969da",
	List:          "#0550ae",
	Bold:          "#1f1f1f",
	HR:            "#d0d7de",
}

var darkPalette = ThemePalette{
	EditorBg:      "#1e1e1e",
	EditorFg:      "#d4d4d4",
	Insert:        "#d4d4d4",
	SelectBg:      "#264f78",
	SelectFg:      "#ffffff",
	GutterBg:      "#252526",
	GutterFg:      "#858585",
	GutterCurrent: "#c6c6c6",
	FoundBg:       "#6b5b16",
	FoundCurrent:  "#b8860b",
	Surface:       "#2d2d2d",
	Icon:          "#e0e0e0",
	BadgeEnc:      "#81c784",
	BadgePlain:    "#ffb74d",
	BadgeNew:      "#bdbdbd",
	Muted:         "#9e9e9e",
	Heading:       "#79c0ff",
	CodeFg:        "#ff7b72",
	CodeBg:        "#161b22",
	Quote:         "#8b949e",
	Link:          "#58a6ff",
	List:          "#79c0ff",
	Bold:          "#e6edf3",
	HR:            "#30363d",
}

func detectSystemDark() bool {
	pref, err := themedetector.GetPreference()
	if err != nil {
		return false
	}
	return pref == themedetector.DarkTheme
}

func resolveThemeMode(pref string) string {
	switch strings.ToLower(strings.TrimSpace(pref)) {
	case "dark":
		return "dark"
	case "light":
		return "light"
	default:
		if detectSystemDark() {
			return "dark"
		}
		return "light"
	}
}

func recolorSVG(data []byte, color string, size int) []byte {
	s := string(data)
	s = strings.ReplaceAll(s, `stroke="#202020"`, fmt.Sprintf(`stroke="%s"`, color))
	s = strings.ReplaceAll(s, `width="24"`, fmt.Sprintf(`width="%d"`, size))
	s = strings.ReplaceAll(s, `height="24"`, fmt.Sprintf(`height="%d"`, size))
	return []byte(s)
}

func photoFromSVG(data []byte, color string) *Img {
	return NewPhoto(Data(recolorSVG(data, color, iconSize)))
}

func rebuildIcons() {
	c := app.palette.Icon
	app.iconNew = photoFromSVG(iconNewData, c)
	app.iconOpen = photoFromSVG(iconOpenData, c)
	app.iconSave = photoFromSVG(iconSaveData, c)
	app.iconUndo = photoFromSVG([]byte(svgUndo), c)
	app.iconRedo = photoFromSVG([]byte(svgRedo), c)
	app.iconFind = photoFromSVG(iconSearchData, c)
	app.iconWrap = photoFromSVG(iconWordWrapData, c)
	app.iconLines = photoFromSVG([]byte(svgLineNumbers), c)
	app.iconPreview = photoFromSVG([]byte(svgPreview), c)
	app.iconLock = photoFromSVG([]byte(svgLock), c)
	if app.dark {
		app.iconTheme = photoFromSVG([]byte(svgSun), c)
	} else {
		app.iconTheme = photoFromSVG([]byte(svgMoon), c)
	}
	app.iconSettings = photoFromSVG([]byte(svgSettings), c)
	app.iconEye = photoFromSVG([]byte(svgEye), c)
	app.iconEyeOff = photoFromSVG([]byte(svgEyeOff), c)
	applyToolbarIcons()
}

func applyToolbarIcons() {
	if app.btnNew != nil {
		app.btnNew.Configure(Image(app.iconNew))
	}
	if app.btnOpen != nil {
		app.btnOpen.Configure(Image(app.iconOpen))
	}
	if app.btnSave != nil {
		app.btnSave.Configure(Image(app.iconSave))
	}
	if app.btnUndo != nil {
		app.btnUndo.Configure(Image(app.iconUndo))
	}
	if app.btnRedo != nil {
		app.btnRedo.Configure(Image(app.iconRedo))
	}
	if app.btnFind != nil {
		app.btnFind.Configure(Image(app.iconFind))
	}
	if app.chkWrap != nil {
		app.chkWrap.Configure(Image(app.iconWrap))
	}
	if app.chkLines != nil {
		app.chkLines.Configure(Image(app.iconLines))
	}
	if app.chkPreview != nil {
		app.chkPreview.Configure(Image(app.iconPreview))
	}
	if app.btnLock != nil {
		app.btnLock.Configure(Image(app.iconLock))
	}
	if app.btnTheme != nil {
		app.btnTheme.Configure(Image(app.iconTheme))
	}
	if app.btnSettings != nil {
		app.btnSettings.Configure(Image(app.iconSettings))
	}
}

func configureToolbuttonStyle() {
	StyleConfigure("Toolbutton.TButton", Relief("flat"), Borderwidth(0), Padding("3"), Takefocus(0))
	StyleConfigure("Toolbutton", Takefocus(0))
}

func configureStatusStyles() {
	p := app.palette
	StyleConfigure("StatusEncrypted.TLabel", Foreground(p.BadgeEnc))
	StyleConfigure("StatusPlain.TLabel", Foreground(p.BadgePlain))
	StyleConfigure("StatusNew.TLabel", Foreground(p.BadgeNew))
	StyleConfigure("StatusMuted.TLabel", Foreground(p.Muted))
	StyleConfigure("StatusError.TLabel", Foreground("#c62828"))
}

func applyWidgetColors() {
	p := app.palette
	configureStatusStyles()
	if app.textWidget != nil {
		app.textWidget.Configure(
			Background(p.EditorBg),
			Foreground(p.EditorFg),
			Insertbackground(p.Insert),
			Selectbackground(p.SelectBg),
			Selectforeground(p.SelectFg),
			Highlightthickness(0),
			Relief("flat"),
			Borderwidth(0),
			Undo(true),
		)
		app.textWidget.TagConfigure("found", Background(p.FoundBg), Foreground(p.EditorFg))
		app.textWidget.TagConfigure("found_current", Background(p.FoundCurrent), Foreground("#000000"))
	}
	if app.gutter != nil {
		app.gutter.Configure(Background(p.GutterBg), Highlightthickness(0), Borderwidth(0))
		refreshGutter()
	}
	if app.previewWidget != nil {
		app.previewWidget.Configure(
			Background(p.EditorBg),
			Foreground(p.EditorFg),
			Insertbackground(p.Insert),
			Selectbackground(p.SelectBg),
			Selectforeground(p.SelectFg),
			Highlightthickness(0),
			Relief("flat"),
			Borderwidth(0),
		)
	}
	configureMarkdownTags()
	configurePreviewTags()
	updateStatusBar()
}

func applyThemeFromSettings() {
	mode := resolveThemeMode(app.settings.Theme)
	app.dark = mode == "dark"
	if app.dark {
		app.palette = darkPalette
		_ = ActivateTheme("azure dark")
	} else {
		app.palette = lightPalette
		_ = ActivateTheme("azure light")
	}
	configureToolbuttonStyle()
	rebuildIcons()
	applyWidgetColors()
}

func handleThemeToggle() {
	if app.dark {
		app.settings.Theme = "light"
	} else {
		app.settings.Theme = "dark"
	}
	saveSettings()
	applyThemeFromSettings()
}
