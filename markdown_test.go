package main

import (
	"strings"
	"testing"
)

func TestMarkdownHighlightHeadings(t *testing.T) {
	content := "# Title\n## Sub\nplain"
	ranges := markdownHighlightRanges(content)
	tags := map[string]int{}
	for _, r := range ranges {
		tags[r.Tag]++
		if r.End <= r.Start {
			t.Fatalf("invalid range %+v", r)
		}
	}
	if tags["md_h1"] != 1 || tags["md_h2"] != 1 {
		t.Fatalf("heading tags: %v", tags)
	}
}

func TestMarkdownHighlightCodeFence(t *testing.T) {
	content := "```\ncode line\n```\n# after"
	ranges := markdownHighlightRanges(content)
	var sawCode, sawHeading bool
	for _, r := range ranges {
		if r.Tag == "md_codeblock" {
			sawCode = true
		}
		if r.Tag == "md_h1" {
			sawHeading = true
		}
	}
	if !sawCode {
		t.Fatal("expected fenced code highlight")
	}
	if !sawHeading {
		t.Fatal("heading after fence should still highlight")
	}
}

func TestMarkdownHighlightInline(t *testing.T) {
	content := "this is **bold** and `code` and [link](https://example.com)"
	ranges := markdownHighlightRanges(content)
	found := map[string]bool{}
	for _, r := range ranges {
		found[r.Tag] = true
	}
	for _, tag := range []string{"md_bold", "md_code", "md_link"} {
		if !found[tag] {
			t.Errorf("missing %s in %v", tag, found)
		}
	}
}

func TestMarkdownPreviewBlocks(t *testing.T) {
	content := "# Hello\n\n- item **one**\n\n```\nblock\n```\n"
	segs := markdownPreviewSegments(content)
	var text strings.Builder
	var tags []string
	for _, s := range segs {
		text.WriteString(s.Text)
		if s.Tag != "" {
			tags = append(tags, s.Tag)
		}
	}
	out := text.String()
	if !strings.Contains(out, "Hello") || !strings.Contains(out, "• ") || !strings.Contains(out, "block") {
		t.Fatalf("preview text: %q", out)
	}
	joined := strings.Join(tags, ",")
	if !strings.Contains(joined, "pv_h1") || !strings.Contains(joined, "pv_list") || !strings.Contains(joined, "pv_code") {
		t.Fatalf("preview tags: %s", joined)
	}
}

func TestRuneIndexToTk(t *testing.T) {
	content := "ab\ncafé"
	if got := runeIndexToTk(content, 0); got != "1.0" {
		t.Errorf("0: %s", got)
	}
	if got := runeIndexToTk(content, 3); got != "2.0" {
		t.Errorf("3: %s", got)
	}
	// 'é' is a single rune at the end
	end := runeCount(content)
	got := runeIndexToTk(content, end)
	if !strings.HasPrefix(got, "2.") {
		t.Errorf("end: %s", got)
	}
}
