package main

import (
	"image"
	"image/color"
	"time"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
)

const (
	// how far a too long text gets shrunk before it starts to scroll
	tickerMinScale = 0.7
	tickerInterval = 100 * time.Millisecond
)

// tickerMotion describes how a text that is too wide for its frame scrolls.
type tickerMotion struct {
	pixelsPerSecond int
	// rest at either end, so the start and the end of the text can be read
	pause time.Duration
}

var defaultTickerMotion = tickerMotion{pixelsPerSecond: 30, pause: 1500 * time.Millisecond}

// offset returns how far a text, which is overflow pixels wider than its
// frame, is shifted to the left after the elapsed time: it rests, scrolls to
// its end, rests and scrolls back.
func (m tickerMotion) offset(overflow int, elapsed time.Duration) int {
	if overflow <= 0 {
		return 0
	}

	scrollDuration := time.Duration(overflow) * time.Second / time.Duration(m.pixelsPerSecond)
	position := elapsed % (2 * (m.pause + scrollDuration))
	scrolled := func(duration time.Duration) int {
		return int(duration * time.Duration(m.pixelsPerSecond) / time.Second)
	}

	switch {
	case position < m.pause:
		return 0
	case position < m.pause+scrollDuration:
		return scrolled(position - m.pause)
	case position < 2*m.pause+scrollDuration:
		return overflow
	default:
		return overflow - scrolled(position-2*m.pause-scrollDuration)
	}
}

// drawTicker draws a single line of text, vertically centered in bounds, and
// reports whether it scrolls and thus needs repainting. A text too wide for
// the biggest font size fitting the height is shrunk a little first.
func drawTicker(img *image.RGBA, bounds image.Rectangle, ttf *truetype.Font, text string, dpi uint, textColor color.Color, elapsed time.Duration) bool {
	if text == "" {
		return false
	}
	padding := bounds.Dx() / 25
	bounds.Min.X += padding
	bounds.Max.X -= padding

	textWidth := func(fontsize float64) int {
		extent, err := ftContext(img, ttf, dpi, fontsize).DrawString(text, freetype.Pt(0, 0))
		if err != nil {
			return 0
		}
		return extent.X.Ceil()
	}

	fontsize := float64(bounds.Dy()<<6) / float64(dpi) / (64.0 / 72.0)
	minFontsize := fontsize * tickerMinScale
	width := textWidth(fontsize)
	for width > bounds.Dx() && fontsize > minFontsize {
		fontsize--
		if fontsize < minFontsize {
			fontsize = minFontsize
		}
		width = textWidth(fontsize)
	}

	context := ftContext(img, ttf, dpi, fontsize)
	context.SetClip(bounds.Intersect(img.Bounds()))
	context.SetSrc(image.NewUniform(textColor))

	overflow := width - bounds.Dx()
	left := bounds.Min.X + (bounds.Dx()-width)/2
	if overflow > 0 {
		left = bounds.Min.X - defaultTickerMotion.offset(overflow, elapsed)
	}
	// same vertical placement as drawString
	textHeight := context.PointToFixed(fontsize).Round()
	baseline := bounds.Min.Y + bounds.Dy()/2 + int(float64(textHeight)/2.6)

	_, _ = context.DrawString(text, freetype.Pt(left, baseline))
	return overflow > 0
}
