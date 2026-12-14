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
	// scroll speed in pixels per second
	tickerSpeed = 30
	// how long the text rests at either end
	tickerPause = 1500 * time.Millisecond
	// time between two repaints of a scrolling text
	tickerInterval = 100 * time.Millisecond
)

// tickerOffset returns how far a text, which is overflow pixels wider than its
// frame, is shifted to the left after the elapsed time: it rests, scrolls to
// its end, rests and scrolls back.
func tickerOffset(overflow int, elapsed time.Duration) int {
	if overflow <= 0 {
		return 0
	}

	move := time.Duration(overflow) * time.Second / tickerSpeed
	t := elapsed % (2 * (tickerPause + move))

	switch {
	case t < tickerPause:
		return 0
	case t < tickerPause+move:
		return int((t - tickerPause) * tickerSpeed / time.Second)
	case t < 2*tickerPause+move:
		return overflow
	default:
		return overflow - int((t-2*tickerPause-move)*tickerSpeed/time.Second)
	}
}

// drawTicker draws a single line of text, vertically centered in bounds. It
// uses the biggest font size fitting the height. A text too wide for that is
// shrunk a little; if it still does not fit, it scrolls back and forth over
// time. Returns true if the text scrolls and thus needs to be repainted.
func drawTicker(img *image.RGBA, bounds image.Rectangle, ttf *truetype.Font, text string, dpi uint, col color.Color, elapsed time.Duration) bool {
	if text == "" {
		return false
	}
	// keep the text off the edges
	pad := bounds.Dx() / 25
	bounds.Min.X += pad
	bounds.Max.X -= pad

	measure := func(fontsize float64) int {
		extent, err := ftContext(img, ttf, dpi, fontsize).DrawString(text, freetype.Pt(0, 0))
		if err != nil {
			return 0
		}
		return extent.X.Ceil()
	}

	// biggest size for the height, then shrink to fit the width
	fontsize := float64(bounds.Dy()<<6) / float64(dpi) / (64.0 / 72.0)
	minsize := fontsize * tickerMinScale
	width := measure(fontsize)
	for width > bounds.Dx() && fontsize > minsize {
		fontsize--
		if fontsize < minsize {
			fontsize = minsize
		}
		width = measure(fontsize)
	}

	c := ftContext(img, ttf, dpi, fontsize)
	c.SetClip(bounds.Intersect(img.Bounds()))
	c.SetSrc(image.NewUniform(col))

	overflow := width - bounds.Dx()
	x := bounds.Min.X + (bounds.Dx()-width)/2 // centered
	if overflow > 0 {
		x = bounds.Min.X - tickerOffset(overflow, elapsed)
	}
	actheight := c.PointToFixed(fontsize).Round()
	y := bounds.Min.Y + bounds.Dy()/2 + int(float64(actheight)/2.6)

	_, _ = c.DrawString(text, freetype.Pt(x, y))
	return overflow > 0
}
