package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	. "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/eval"
)

// mdRange is a rune-offset highlight span in the editor document.
type mdRange struct {
	Start int
	End   int
	Tag   string
}

// mdSeg is a tagged fragment used by the Markdown preview renderer.
type mdSeg struct {
	Text string
	Tag  string
}

var (
	reHeading     = regexp.MustCompile(`^(#{1,6})[ \t]+(.+)$`)
	reHR          = regexp.MustCompile(`^\s{0,3}(-{3,}|\*{3,}|_{3,})\s*$`)
	reUL          = regexp.MustCompile(`^(\s*)([-*+])[ \t]+(.+)$`)
	reOL          = regexp.MustCompile(`^(\s*)(\d+)\.[ \t]+(.+)$`)
	reQuote       = regexp.MustCompile(`^>[ \t]?(.*)$`)
	reFence       = regexp.MustCompile("^```")
	reInlineCode  = regexp.MustCompile("`([^`]+)`")
	reLink        = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	reBoldStar    = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reBoldUnder   = regexp.MustCompile(`__(.+?)__`)
	reItalicStar  = regexp.MustCompile(`\*([^*]+)\*`)
	reItalicUnder = regexp.MustCompile(`_([^_]+)_`)
)

func runeCount(s string) int {
	return utf8.RuneCountInString(s)
}

func runeIndexToTk(content string, runeIndex int) string {
	line, col := 1, 0
	i := 0
	for _, r := range content {
		if i == runeIndex {
			return fmt.Sprintf("%d.%d", line, col)
		}
		if r == '\n' {
			line++
			col = 0
		} else {
			col++
		}
		i++
	}
	return fmt.Sprintf("%d.%d", line, col)
}

// markdownHighlightRanges returns editor highlight spans for content.
func markdownHighlightRanges(content string) []mdRange {
	var ranges []mdRange
	lines := strings.Split(content, "\n")
	inFence := false
	offset := 0
	for _, line := range lines {
		lineRunes := runeCount(line)
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: "md_codeblock"})
			offset += lineRunes + 1
			continue
		}
		if inFence {
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: "md_codeblock"})
			offset += lineRunes + 1
			continue
		}
		if m := reHeading.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			if level > 6 {
				level = 6
			}
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: fmt.Sprintf("md_h%d", level)})
			offset += lineRunes + 1
			continue
		}
		if reHR.MatchString(line) {
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: "md_hr"})
			offset += lineRunes + 1
			continue
		}
		if reUL.MatchString(line) || reOL.MatchString(line) {
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: "md_list"})
			ranges = append(ranges, inlineRanges(line, offset)...)
			offset += lineRunes + 1
			continue
		}
		if reQuote.MatchString(line) {
			ranges = append(ranges, mdRange{Start: offset, End: offset + lineRunes, Tag: "md_quote"})
			ranges = append(ranges, inlineRanges(line, offset)...)
			offset += lineRunes + 1
			continue
		}
		ranges = append(ranges, inlineRanges(line, offset)...)
		offset += lineRunes + 1
	}
	return ranges
}

func inlineRanges(line string, offset int) []mdRange {
	var ranges []mdRange
	occupied := map[int]bool{}
	mark := func(start, end int, tag string) {
		for i := start; i < end; i++ {
			if occupied[i] {
				return
			}
		}
		for i := start; i < end; i++ {
			occupied[i] = true
		}
		ranges = append(ranges, mdRange{Start: offset + start, End: offset + end, Tag: tag})
	}
	addMatches := func(re *regexp.Regexp, tag string) {
		idxs := re.FindAllStringIndex(line, -1)
		for _, idx := range idxs {
			// Convert byte offsets to rune offsets within the line.
			start := runeCount(line[:idx[0]])
			end := runeCount(line[:idx[1]])
			mark(start, end, tag)
		}
	}
	addMatches(reInlineCode, "md_code")
	addMatches(reLink, "md_link")
	addMatches(reBoldStar, "md_bold")
	addMatches(reBoldUnder, "md_bold")
	addMatches(reItalicStar, "md_italic")
	addMatches(reItalicUnder, "md_italic")
	return ranges
}

// markdownPreviewSegments converts Markdown into tagged preview fragments.
func markdownPreviewSegments(content string) []mdSeg {
	var segs []mdSeg
	lines := strings.Split(content, "\n")
	inFence := false
	var code []string
	flushCode := func() {
		if len(code) == 0 {
			return
		}
		segs = append(segs, mdSeg{Text: strings.Join(code, "\n") + "\n", Tag: "pv_code"})
		code = nil
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			if inFence {
				flushCode()
				inFence = false
			} else {
				inFence = true
			}
			continue
		}
		if inFence {
			code = append(code, line)
			continue
		}
		if m := reHeading.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			if level > 6 {
				level = 6
			}
			segs = append(segs, mdSeg{Text: m[2] + "\n", Tag: fmt.Sprintf("pv_h%d", level)})
			continue
		}
		if reHR.MatchString(line) {
			segs = append(segs, mdSeg{Text: "────────────────\n", Tag: "pv_hr"})
			continue
		}
		if m := reUL.FindStringSubmatch(line); m != nil {
			indent := strings.Repeat("  ", len(m[1])/2)
			segs = append(segs, mdSeg{Text: indent + "• ", Tag: "pv_list"})
			segs = append(segs, inlinePreviewSegs(m[3])...)
			segs = append(segs, mdSeg{Text: "\n", Tag: ""})
			continue
		}
		if m := reOL.FindStringSubmatch(line); m != nil {
			indent := strings.Repeat("  ", len(m[1])/2)
			segs = append(segs, mdSeg{Text: indent + m[2] + ". ", Tag: "pv_list"})
			segs = append(segs, inlinePreviewSegs(m[3])...)
			segs = append(segs, mdSeg{Text: "\n", Tag: ""})
			continue
		}
		if m := reQuote.FindStringSubmatch(line); m != nil {
			segs = append(segs, mdSeg{Text: "│ ", Tag: "pv_quote"})
			segs = append(segs, inlinePreviewSegs(m[1])...)
			segs = append(segs, mdSeg{Text: "\n", Tag: "pv_quote"})
			continue
		}
		if trimmed == "" {
			segs = append(segs, mdSeg{Text: "\n", Tag: ""})
			continue
		}
		segs = append(segs, inlinePreviewSegs(line)...)
		segs = append(segs, mdSeg{Text: "\n", Tag: ""})
	}
	flushCode()
	return segs
}

func inlinePreviewSegs(s string) []mdSeg {
	type span struct {
		start, end int
		tag        string
		text       string
	}
	var spans []span
	add := func(re *regexp.Regexp, tag string, group int) {
		for _, idx := range re.FindAllStringSubmatchIndex(s, -1) {
			if len(idx) < (group+1)*2 {
				continue
			}
			spans = append(spans, span{
				start: idx[0],
				end:   idx[1],
				tag:   tag,
				text:  s[idx[group*2]:idx[group*2+1]],
			})
		}
	}
	add(reInlineCode, "pv_code", 1)
	add(reLink, "pv_link", 1)
	add(reBoldStar, "pv_bold", 1)
	add(reBoldUnder, "pv_bold", 1)
	add(reItalicStar, "pv_italic", 1)
	add(reItalicUnder, "pv_italic", 1)
	// Sort by start, skip overlaps.
	for i := 0; i < len(spans); i++ {
		for j := i + 1; j < len(spans); j++ {
			if spans[j].start < spans[i].start {
				spans[i], spans[j] = spans[j], spans[i]
			}
		}
	}
	var out []mdSeg
	cursor := 0
	for _, sp := range spans {
		if sp.start < cursor {
			continue
		}
		if sp.start > cursor {
			out = append(out, mdSeg{Text: s[cursor:sp.start], Tag: ""})
		}
		out = append(out, mdSeg{Text: sp.text, Tag: sp.tag})
		cursor = sp.end
	}
	if cursor < len(s) {
		out = append(out, mdSeg{Text: s[cursor:], Tag: ""})
	}
	return out
}

var mdTagNames = []string{
	"md_h1", "md_h2", "md_h3", "md_h4", "md_h5", "md_h6",
	"md_bold", "md_italic", "md_code", "md_codeblock",
	"md_quote", "md_list", "md_link", "md_hr",
}

func configureMarkdownTags() {
	if app.textWidget == nil {
		return
	}
	p := app.palette
	fam := currentFontFamily()
	base := fontSizeWithZoom(app.settings.FontSize, app.zoomPercent)
	app.textWidget.TagConfigure("md_h1", Font(fam, base+8, "bold"), Foreground(p.Heading))
	app.textWidget.TagConfigure("md_h2", Font(fam, base+5, "bold"), Foreground(p.Heading))
	app.textWidget.TagConfigure("md_h3", Font(fam, base+3, "bold"), Foreground(p.Heading))
	app.textWidget.TagConfigure("md_h4", Font(fam, base+1, "bold"), Foreground(p.Heading))
	app.textWidget.TagConfigure("md_h5", Font(fam, base, "bold"), Foreground(p.Heading))
	app.textWidget.TagConfigure("md_h6", Font(fam, base, "bold"), Foreground(p.Muted))
	app.textWidget.TagConfigure("md_bold", Font(fam, base, "bold"), Foreground(p.Bold))
	app.textWidget.TagConfigure("md_italic", Font(fam, base, "italic"), Foreground(p.EditorFg))
	app.textWidget.TagConfigure("md_code", Font(fam, base), Foreground(p.CodeFg), Background(p.CodeBg))
	app.textWidget.TagConfigure("md_codeblock", Font(fam, base), Foreground(p.CodeFg), Background(p.CodeBg))
	app.textWidget.TagConfigure("md_quote", Foreground(p.Quote), Lmargin1("12"), Lmargin2("12"))
	app.textWidget.TagConfigure("md_list", Foreground(p.List))
	app.textWidget.TagConfigure("md_link", Foreground(p.Link), Underline(1))
	app.textWidget.TagConfigure("md_hr", Foreground(p.HR))
}

func configurePreviewTags() {
	if app.previewWidget == nil {
		return
	}
	p := app.palette
	fam := currentFontFamily()
	base := fontSizeWithZoom(app.settings.FontSize, app.zoomPercent)
	w := app.previewWidget
	w.TagConfigure("pv_h1", Font(fam, base+10, "bold"), Foreground(p.Heading), Spacing1("10"), Spacing3("6"))
	w.TagConfigure("pv_h2", Font(fam, base+7, "bold"), Foreground(p.Heading), Spacing1("8"), Spacing3("4"))
	w.TagConfigure("pv_h3", Font(fam, base+4, "bold"), Foreground(p.Heading), Spacing1("6"), Spacing3("3"))
	w.TagConfigure("pv_h4", Font(fam, base+2, "bold"), Foreground(p.Heading))
	w.TagConfigure("pv_h5", Font(fam, base, "bold"), Foreground(p.Heading))
	w.TagConfigure("pv_h6", Font(fam, base, "bold"), Foreground(p.Muted))
	w.TagConfigure("pv_bold", Font(fam, base, "bold"))
	w.TagConfigure("pv_italic", Font(fam, base, "italic"))
	w.TagConfigure("pv_code", Font(fam, base), Foreground(p.CodeFg), Background(p.CodeBg))
	w.TagConfigure("pv_quote", Foreground(p.Quote), Lmargin1("16"), Lmargin2("16"))
	w.TagConfigure("pv_list", Foreground(p.List), Lmargin1("8"))
	w.TagConfigure("pv_link", Foreground(p.Link), Underline(1))
	w.TagConfigure("pv_hr", Foreground(p.HR))
}

func clearMarkdownTags() {
	if app.textWidget == nil {
		return
	}
	for _, tag := range mdTagNames {
		app.textWidget.TagRemove(tag, "1.0", "end")
	}
}

func applyMarkdownHighlight() {
	if app.textWidget == nil {
		return
	}
	clearMarkdownTags()
	if !app.settings.MarkdownHighlight || app.locked {
		return
	}
	content := app.textWidget.Text()
	for _, r := range markdownHighlightRanges(content) {
		if r.End <= r.Start {
			continue
		}
		start := runeIndexToTk(content, r.Start)
		end := runeIndexToTk(content, r.End)
		app.textWidget.TagAdd(r.Tag, start, end)
	}
	_, _ = eval.Evalv(app.textWidget.String(), "tag", "raise", "found")
	_, _ = eval.Evalv(app.textWidget.String(), "tag", "raise", "found_current")
}

func scheduleMarkdownHighlight() {
	if app.mdAfterID != "" {
		TclAfterCancel(app.mdAfterID)
		app.mdAfterID = ""
	}
	app.mdAfterID = TclAfter(120*time.Millisecond, func() {
		app.mdAfterID = ""
		applyMarkdownHighlight()
		refreshMarkdownPreview()
	})
}

func refreshMarkdownPreview() {
	if app.previewWidget == nil || !app.previewOn || app.locked {
		return
	}
	content := ""
	if app.textWidget != nil {
		content = app.textWidget.Text()
	}
	app.previewWidget.Configure(State("normal"))
	app.previewWidget.Delete("1.0", "end")
	for _, seg := range markdownPreviewSegments(content) {
		if seg.Text == "" {
			continue
		}
		if seg.Tag == "" {
			app.previewWidget.Insert("end", seg.Text)
		} else {
			app.previewWidget.Insert("end", seg.Text, seg.Tag)
		}
	}
	app.previewWidget.Configure(State("disabled"))
}

func setPreviewVisible(on bool) {
	app.previewOn = on
	if app.previewVar != nil {
		if on {
			app.previewVar.Set(1)
		} else {
			app.previewVar.Set(0)
		}
	}
	if app.paned == nil || app.previewPane == nil {
		return
	}
	if on {
		app.paned.Add(app.previewPane.Window, Weight(2))
		refreshMarkdownPreview()
	} else {
		_, _ = eval.Evalv(app.paned.String(), "forget", app.previewPane.String())
	}
}

func handlePreviewToggle() {
	if app.locked {
		return
	}
	on := true
	if app.previewVar != nil {
		on = varIsOn(app.previewVar)
	} else {
		on = !app.previewOn
	}
	setPreviewVisible(on)
}
