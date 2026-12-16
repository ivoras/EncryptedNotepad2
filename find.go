package main

import (
	"fmt"
	"time"

	. "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/eval"
)

func createFindBar() {
	app.findBar = TFrame(Padding("6 4 6 4"))
	// Hidden until Ctrl+F / Ctrl+H.

	Grid(app.findBar.TLabel(Txt("Find:")), Row(0), Column(0), Padx("0 6"))
	app.findEntry = app.findBar.TEntry(Width(28), Placeholder("Find..."))
	Grid(app.findEntry, Row(0), Column(1), Padx("0 6"))

	prevBtn := app.findBar.TButton(Txt("Prev"), Width(6), Command(func() { handleFindStep(false) }))
	Grid(prevBtn, Row(0), Column(2), Padx("2"))
	nextBtn := app.findBar.TButton(Txt("Next"), Width(6), Command(func() { handleFindStep(true) }))
	Grid(nextBtn, Row(0), Column(3), Padx("2"))

	app.findCountLabel = app.findBar.TLabel(Txt(""), Style("StatusMuted.TLabel"), Width(14))
	Grid(app.findCountLabel, Row(0), Column(4), Padx("8 4"))

	app.findCaseVar = Variable(0)
	caseBtn := app.findBar.TCheckbutton(Txt("Aa"), app.findCaseVar, Command(func() {
		app.findCaseOn = varIsOn(app.findCaseVar)
		highlightAllFinds()
	}))
	Grid(caseBtn, Row(0), Column(5), Padx("2"))
	Tooltip(caseBtn, "Case sensitive")

	app.findRegexVar = Variable(0)
	rxBtn := app.findBar.TCheckbutton(Txt(".*"), app.findRegexVar, Command(func() {
		app.findRegexOn = varIsOn(app.findRegexVar)
		highlightAllFinds()
	}))
	Grid(rxBtn, Row(0), Column(6), Padx("2"))
	Tooltip(rxBtn, "Regular expression")

	closeBtn := app.findBar.TButton(Txt("×"), Width(3), Command(hideFindBar))
	Grid(closeBtn, Row(0), Column(7), Padx("8 0"))

	app.replaceRow = app.findBar.TFrame()
	Grid(app.replaceRow.TLabel(Txt("Replace:")), Row(0), Column(0), Padx("0 6"))
	app.replaceEntry = app.replaceRow.TEntry(Width(28), Placeholder("Replace with..."))
	Grid(app.replaceEntry, Row(0), Column(1), Padx("0 6"))
	repBtn := app.replaceRow.TButton(Txt("Replace"), Width(10), Command(handleReplaceOne))
	Grid(repBtn, Row(0), Column(2), Padx("2"))
	repAllBtn := app.replaceRow.TButton(Txt("Replace All"), Width(12), Command(handleReplaceAll))
	Grid(repAllBtn, Row(0), Column(3), Padx("2"))

	Bind(app.findEntry, "<Return>", Command(func(e *Event) { handleFindStep(true) }))
	Bind(app.findEntry, "<Shift-Return>", Command(func(e *Event) { handleFindStep(false) }))
	Bind(app.findEntry, "<Escape>", Command(func(e *Event) { hideFindBar() }))
	Bind(app.findEntry, "<KeyRelease>", Command(func(e *Event) { scheduleFindHighlight() }))
	Bind(app.replaceEntry, "<Return>", Command(func(e *Event) { handleReplaceOne() }))
	Bind(app.replaceEntry, "<Escape>", Command(func(e *Event) { hideFindBar() }))
}

func showFindBar(replace bool) {
	if app.locked {
		return
	}
	app.findVisible = true
	app.replaceVisible = replace
	Grid(app.findBar, Row(1), Column(0), Sticky("ew"))
	if replace {
		Grid(app.replaceRow, Row(1), Column(0), Columnspan(8), Sticky("w"), Pady("4 0"))
	} else {
		GridForget(app.replaceRow.Window)
	}
	if sel := selectedText(); sel != "" && !containsNL(sel) {
		app.findEntry.Configure(Textvariable(sel))
	}
	Focus(app.findEntry)
	highlightAllFinds()
}

func hideFindBar() {
	app.findVisible = false
	app.replaceVisible = false
	if app.findBar != nil {
		GridForget(app.findBar.Window)
	}
	clearFindHighlights()
	if app.textWidget != nil {
		Focus(app.textWidget)
	}
}

func handleFindFocus() {
	showFindBar(false)
}

func handleReplaceFocus() {
	showFindBar(true)
}

func containsNL(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return true
		}
	}
	return false
}

func selectedText() string {
	if app.textWidget == nil {
		return ""
	}
	ranges := app.textWidget.TagRanges("sel")
	if len(ranges) < 2 {
		return ""
	}
	parts := app.textWidget.Get(ranges[0], ranges[1])
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func scheduleFindHighlight() {
	if app.findAfterID != "" {
		TclAfterCancel(app.findAfterID)
		app.findAfterID = ""
	}
	app.findAfterID = TclAfter(80*time.Millisecond, func() {
		app.findAfterID = ""
		highlightAllFinds()
	})
}

func clearFindHighlights() {
	if app.textWidget == nil {
		return
	}
	app.textWidget.TagRemove("found", "1.0", "end")
	app.textWidget.TagRemove("found_current", "1.0", "end")
	app.findStarts = nil
	app.findEnds = nil
	app.findIndex = -1
	if app.findCountLabel != nil {
		app.findCountLabel.Configure(Txt(""))
	}
}

func searchOnce(pattern, start, stop string, forward bool) (found, end string, err error) {
	if app.textWidget == nil || pattern == "" {
		return "", "", nil
	}
	_, _ = eval.Evalv("set", "::en2_search_count", "0")
	args := []string{app.textWidget.String(), "search", "-count", "::en2_search_count"}
	if forward {
		args = append(args, "-forwards")
	} else {
		args = append(args, "-backwards")
	}
	if !app.findCaseOn {
		args = append(args, "-nocase")
	}
	if app.findRegexOn {
		args = append(args, "-regexp")
	}
	args = append(args, "--", pattern, start)
	if stop != "" {
		args = append(args, stop)
	}
	found, err = eval.Evalv(args...)
	if err != nil {
		return "", "", err
	}
	if found == "" {
		return "", "", nil
	}
	countStr, _ := eval.Evalv("set", "::en2_search_count")
	count := atoi(countStr)
	if count < 1 {
		count = 1
	}
	end = app.textWidget.Index(fmt.Sprintf("%s + %d chars", found, count))
	return found, end, nil
}

func highlightAllFinds() {
	if app.textWidget == nil || !app.findVisible {
		return
	}
	clearFindHighlights()
	pattern := app.findEntry.Textvariable()
	if pattern == "" {
		app.findCountLabel.Configure(Txt(""))
		return
	}
	start := "1.0"
	for {
		found, end, err := searchOnce(pattern, start, "end", true)
		if err != nil {
			app.findCountLabel.Configure(Txt("Invalid regex"), Style("StatusError.TLabel"))
			return
		}
		if found == "" {
			break
		}
		app.findStarts = append(app.findStarts, found)
		app.findEnds = append(app.findEnds, end)
		app.textWidget.TagAdd("found", found, end)
		start = end
		if len(app.findStarts) > 20000 {
			break
		}
	}
	n := len(app.findStarts)
	if n == 0 {
		app.findCountLabel.Configure(Txt("No matches"), Style("StatusMuted.TLabel"))
		return
	}
	app.findIndex = 0
	markCurrentFind()
}

func markCurrentFind() {
	if app.textWidget == nil {
		return
	}
	app.textWidget.TagRemove("found_current", "1.0", "end")
	n := len(app.findStarts)
	if n == 0 || app.findIndex < 0 || app.findIndex >= n {
		if app.findCountLabel != nil {
			app.findCountLabel.Configure(Txt("No matches"), Style("StatusMuted.TLabel"))
		}
		return
	}
	start := app.findStarts[app.findIndex]
	end := app.findEnds[app.findIndex]
	app.textWidget.TagAdd("found_current", start, end)
	app.textWidget.MarkSet("insert", start)
	app.textWidget.See(start)
	if app.findCountLabel != nil {
		app.findCountLabel.Configure(Txt(fmt.Sprintf("%d of %d", app.findIndex+1, n)), Style("StatusMuted.TLabel"))
	}
	updateStatusBar()
}

func handleFindStep(forward bool) {
	if !app.findVisible {
		showFindBar(app.replaceVisible)
	}
	if len(app.findStarts) == 0 {
		highlightAllFinds()
	}
	n := len(app.findStarts)
	if n == 0 {
		return
	}
	if forward {
		app.findIndex = (app.findIndex + 1) % n
	} else {
		app.findIndex = (app.findIndex - 1 + n) % n
	}
	markCurrentFind()
}

func handleReplaceOne() {
	if app.locked || app.textWidget == nil {
		return
	}
	if !app.findVisible || !app.replaceVisible {
		showFindBar(true)
	}
	if len(app.findStarts) == 0 {
		highlightAllFinds()
	}
	if len(app.findStarts) == 0 || app.findIndex < 0 {
		return
	}
	replacement := app.replaceEntry.Textvariable()
	start := app.findStarts[app.findIndex]
	end := app.findEnds[app.findIndex]
	app.textWidget.Replace(start, end, replacement)
	app.modified = true
	highlightAllFinds()
	updateWindowTitle()
	updateLeftStatus()
	scheduleMarkdownHighlight()
	refreshGutter()
}

func handleReplaceAll() {
	if app.locked || app.textWidget == nil {
		return
	}
	if !app.findVisible || !app.replaceVisible {
		showFindBar(true)
	}
	highlightAllFinds()
	n := len(app.findStarts)
	if n == 0 {
		return
	}
	replacement := app.replaceEntry.Textvariable()
	for i := n - 1; i >= 0; i-- {
		app.textWidget.Replace(app.findStarts[i], app.findEnds[i], replacement)
	}
	app.modified = true
	highlightAllFinds()
	if app.findCountLabel != nil {
		app.findCountLabel.Configure(Txt(fmt.Sprintf("Replaced %d", n)), Style("StatusMuted.TLabel"))
	}
	updateWindowTitle()
	updateLeftStatus()
	scheduleMarkdownHighlight()
	refreshGutter()
}
