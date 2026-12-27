package main

import (
	"image"
	"strings"
	"testing"
	"unicode/utf8"
)

// tenPixelsPerCharacter measures every character as ten pixels wide.
func tenPixelsPerCharacter(text string) int {
	return utf8.RuneCountInString(text) * 10
}

func TestEllipsize_KeepsATextThatFits(t *testing.T) {
	if shortened := ellipsize("Infinitary", 100, tenPixelsPerCharacter); shortened != "Infinitary" {
		t.Errorf("got %q", shortened)
	}
}

func TestEllipsize_CutsALongTextToTheWidthAndMarksTheCut(t *testing.T) {
	if shortened := ellipsize("deckmaster – Mozilla Firefox", 100, tenPixelsPerCharacter); shortened != "deckmaste…" {
		t.Errorf("got %q", shortened)
	}
}

func TestEllipsize_DropsTheSpaceBeforeTheCut(t *testing.T) {
	if shortened := ellipsize("Übersicht über Änderungen", 110, tenPixelsPerCharacter); shortened != "Übersicht…" {
		t.Errorf("got %q", shortened)
	}
}

// tenPixelsPerByte measures every byte as ten pixels wide, so cutting a
// character apart would save width.
func tenPixelsPerByte(text string) int {
	return len(text) * 10
}

func TestEllipsize_KeepsEveryCharacterWhole(t *testing.T) {
	if shortened := ellipsize("abcÜdef", 70, tenPixelsPerByte); shortened != "abc…" {
		t.Errorf("got %q", shortened)
	}
}

func TestEllipsize_ReturnsNothingWhenNotEvenTheEllipsisFits(t *testing.T) {
	if shortened := ellipsize("Infinitary", 5, tenPixelsPerCharacter); shortened != "" {
		t.Errorf("got %q", shortened)
	}
}

func TestFitLine_KeepsTheFullSizeForATextThatFits(t *testing.T) {
	const dpi = 184
	const minScale = 0.6
	_, fullSize := fitLine(ttfFont, dpi, "Infinitary", image.Pt(10000, 40), minScale)

	text, size := fitLine(ttfFont, dpi, "Infinitary", image.Pt(textWidth(ttfFont, dpi, fullSize)("Infinitary"), 40), minScale)

	if text != "Infinitary" || size != fullSize {
		t.Errorf("got %q at %v, want the whole text at %v", text, size, fullSize)
	}
}

func TestFitLine_ShrinksATextSlightlyTooWide(t *testing.T) {
	const dpi = 184
	const minScale = 0.6
	_, fullSize := fitLine(ttfFont, dpi, "Infinitary", image.Pt(10000, 40), minScale)
	boxWidth := textWidth(ttfFont, dpi, fullSize)("Infinitary") * 9 / 10

	text, size := fitLine(ttfFont, dpi, "Infinitary", image.Pt(boxWidth, 40), minScale)

	if text != "Infinitary" {
		t.Errorf("got %q, want the whole text", text)
	}
	if size >= fullSize || size < fullSize*minScale {
		t.Errorf("got size %v, want it below %v and not below %v", size, fullSize, fullSize*minScale)
	}
	if width := textWidth(ttfFont, dpi, size)(text); width > boxWidth {
		t.Errorf("text is %d pixels wide, box %d", width, boxWidth)
	}
}

func TestFitLine_CutsATextMuchTooWideAtTheSmallestSize(t *testing.T) {
	const dpi = 184
	const minScale = 0.6
	_, fullSize := fitLine(ttfFont, dpi, "Infinitary", image.Pt(10000, 40), minScale)
	title := "deckmaster – Mozilla Firefox"
	boxWidth := textWidth(ttfFont, dpi, fullSize)(title) * 3 / 10

	text, size := fitLine(ttfFont, dpi, title, image.Pt(boxWidth, 40), minScale)

	if !strings.HasSuffix(text, ellipsis) || !strings.HasPrefix(title, strings.TrimSuffix(text, ellipsis)) {
		t.Errorf("got %q, want the start of the title and an ellipsis", text)
	}
	if size != fullSize*minScale {
		t.Errorf("got size %v, want %v", size, fullSize*minScale)
	}
	if width := textWidth(ttfFont, dpi, size)(text); width > boxWidth {
		t.Errorf("text is %d pixels wide, box %d", width, boxWidth)
	}
}
