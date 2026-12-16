package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeSettingsDefaults(t *testing.T) {
	s := normalizeSettings(Settings{})
	if s.Theme != "system" {
		t.Errorf("theme: %q", s.Theme)
	}
	if s.FontSize != 11 {
		t.Errorf("font size: %d", s.FontSize)
	}
	if s.MinPasswordStrength != "off" {
		t.Errorf("min strength: %q", s.MinPasswordStrength)
	}
	if s.AutoLockMinutes != 0 {
		t.Errorf("autolock: %d", s.AutoLockMinutes)
	}
}

func TestNormalizeSettingsClamps(t *testing.T) {
	s := normalizeSettings(Settings{
		Theme:               "DARK",
		FontSize:            99,
		AutoLockMinutes:     7,
		MinPasswordStrength: "Good",
	})
	if s.Theme != "dark" {
		t.Errorf("theme: %q", s.Theme)
	}
	if s.FontSize != 11 {
		t.Errorf("invalid font size should fall back, got %d", s.FontSize)
	}
	if s.AutoLockMinutes != 0 {
		t.Errorf("invalid autolock should fall back, got %d", s.AutoLockMinutes)
	}
	if s.MinPasswordStrength != "good" {
		t.Errorf("min strength: %q", s.MinPasswordStrength)
	}
}

func TestSaveLoadSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	in := Settings{
		Theme:                "dark",
		ShowFilenameInTitle:  false,
		ShowToolbar:          true,
		ShowStatusBar:        false,
		FontFamily:           "Consolas",
		FontSize:             14,
		WordWrap:             false,
		ShowLineNumbers:      true,
		MarkdownHighlight:    false,
		AutoLockMinutes:      15,
		MinPasswordStrength:  "fair",
		ClearClipboardOnLock: true,
	}
	if err := saveSettingsTo(path, in); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	out, err := loadSettingsFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.Theme != "dark" || out.FontFamily != "Consolas" || out.FontSize != 14 {
		t.Errorf("appearance: %+v", out)
	}
	if out.ShowToolbar != true || out.ShowStatusBar != false || out.ShowFilenameInTitle != false {
		t.Errorf("chrome: %+v", out)
	}
	if out.WordWrap || !out.ShowLineNumbers || out.MarkdownHighlight {
		t.Errorf("editor: %+v", out)
	}
	if out.AutoLockMinutes != 15 || out.MinPasswordStrength != "fair" || !out.ClearClipboardOnLock {
		t.Errorf("security: %+v", out)
	}
}

func TestResolveFontFamily(t *testing.T) {
	installed := []string{"DejaVu Sans Mono", "Consolas", "Arial"}
	if got := resolveFontFamily("Consolas", installed); got != "Consolas" {
		t.Errorf("got %q", got)
	}
	if got := resolveFontFamily("NotAFont", installed); got == "" {
		t.Fatal("expected a fallback")
	}
	if got := resolveFontFamily("", nil); got != "TkFixedFont" {
		t.Errorf("no installed fonts: %q", got)
	}
}

func TestFontSizeWithZoom(t *testing.T) {
	if got := fontSizeWithZoom(11, 100); got != 11 {
		t.Errorf("100%%: %d", got)
	}
	if got := fontSizeWithZoom(11, 200); got != 22 {
		t.Errorf("200%%: %d", got)
	}
	if got := fontSizeWithZoom(11, 10); got < 8 {
		t.Errorf("too small: %d", got)
	}
}

func TestPasswordMeetsMinimumUsesSettings(t *testing.T) {
	s := normalizeSettings(Settings{MinPasswordStrength: "good"})
	if PasswordMeetsMinimum("abc", s.MinPasswordStrength) {
		t.Fatal("weak should fail good")
	}
}
