package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"unicode"

	"github.com/flopp/go-findfont"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

var (
	ttfFont     *truetype.Font
	ttfThinFont *truetype.Font
	ttfBoldFont *truetype.Font
)

// maxPointSize returns the maximum point size we can use to fit text inside
// width and height, as well as the resulting text-width in pixels.
func maxPointSize(text string, c *freetype.Context, dpi uint, width, height int) (float64, int) {
	// never let the font size exceed the requested height
	fontsize := float64(height<<6) / float64(dpi) / (64.0 / 72.0)

	// offset initial loop iteration
	fontsize++

	// find the biggest matching font size for the requested width
	var actwidth int
	for actwidth = width + 1; actwidth > width; fontsize-- {
		c.SetFontSize(fontsize)

		textExtent, err := c.DrawString(text, freetype.Pt(0, 0))
		if err != nil {
			return 0, 0
		}

		actwidth = textExtent.X.Round()
	}

	return fontsize, actwidth
}

// ellipsis marks where a text was cut off to fit.
const ellipsis = "…"

// font sizes are measured at this size and scaled, since glyphs scale with it
const referenceFontSize = 100

// shadow under text drawn by drawCenteredText, premultiplied
var textShadowColor = color.RGBA{0, 0, 0, 128}

// ellipsize returns text, or the longest start of it followed by an ellipsis,
// that width reports to fit into maxWidth; an empty string when not even the
// ellipsis fits.
func ellipsize(text string, maxWidth int, width func(string) int) string {
	if width(text) <= maxWidth {
		return text
	}

	runes := []rune(text)
	for keep := len(runes) - 1; keep >= 0; keep-- {
		shortened := strings.TrimRightFunc(string(runes[:keep]), unicode.IsSpace) + ellipsis
		if width(shortened) <= maxWidth {
			return shortened
		}
	}
	return ""
}

func fontFace(ttf *truetype.Font, dpi uint, size float64) font.Face {
	return truetype.NewFace(ttf, &truetype.Options{Size: size, DPI: float64(dpi), Hinting: font.HintingFull})
}

// textWidth returns how many pixels wide texts are at the font size.
func textWidth(ttf *truetype.Font, dpi uint, size float64) func(string) int {
	face := fontFace(ttf, dpi, size)
	return func(text string) int {
		return font.MeasureString(face, text).Ceil()
	}
}

// fontSizeForGlyphs returns the font size at which the glyphs of text are
// height pixels tall, or less, so they are at most width pixels wide.
func fontSizeForGlyphs(ttf *truetype.Font, dpi uint, text string, height, width float64) float64 {
	bounds, _ := font.BoundString(fontFace(ttf, dpi, referenceFontSize), text)
	glyphHeight := float64(bounds.Max.Y-bounds.Min.Y) / 64
	glyphWidth := float64(bounds.Max.X-bounds.Min.X) / 64
	if glyphHeight <= 0 || glyphWidth <= 0 {
		return referenceFontSize
	}
	return referenceFontSize * math.Min(height/glyphHeight, width/glyphWidth)
}

// fitLine returns the text and the font size to draw it as a single line into
// a box of the given size: at the size whose line height fills the box,
// shrunk if the text is too wide, but not below minScale of that size, and
// cut off with an ellipsis if it still does not fit.
func fitLine(ttf *truetype.Font, dpi uint, text string, box image.Point, minScale float64) (string, float64) {
	metrics := fontFace(ttf, dpi, referenceFontSize).Metrics()
	lineHeight := float64(metrics.Ascent+metrics.Descent) / 64
	fullSize := referenceFontSize * float64(box.Y) / lineHeight
	minSize := fullSize * minScale

	size := fullSize
	if width := textWidth(ttf, dpi, size)(text); width > box.X {
		size = math.Max(minSize, size*float64(box.X)/float64(width))
	}
	// hinting keeps widths from scaling exactly with the size
	for size > minSize && textWidth(ttf, dpi, size)(text) > box.X {
		size = math.Max(minSize, size-0.25)
	}

	return ellipsize(text, box.X, textWidth(ttf, dpi, size)), size
}

// drawLine draws text left-aligned into box, centered vertically by the line
// height of the font, so texts with and without descenders sit alike.
func drawLine(img *image.RGBA, ttf *truetype.Font, dpi uint, size float64, text string, textColor color.Color, box image.Rectangle) {
	face := fontFace(ttf, dpi, size)
	metrics := face.Metrics()
	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(textColor),
		Face: face,
		Dot: fixed.Point26_6{
			X: fixed.I(box.Min.X),
			Y: fixed.I(box.Min.Y) + (fixed.I(box.Dy())-metrics.Ascent-metrics.Descent)/2 + metrics.Ascent,
		},
	}
	drawer.DrawString(text)
}

// drawCenteredText draws text with the middle of its glyphs at center, over a
// shadow offset by shadow pixels to the lower right, which keeps it readable
// on light backgrounds.
func drawCenteredText(img *image.RGBA, ttf *truetype.Font, dpi uint, size float64, text string, textColor color.Color, center image.Point, shadow int) {
	face := fontFace(ttf, dpi, size)
	bounds, _ := font.BoundString(face, text)
	origin := fixed.Point26_6{
		X: fixed.I(center.X) - (bounds.Min.X+bounds.Max.X)/2,
		Y: fixed.I(center.Y) - (bounds.Min.Y+bounds.Max.Y)/2,
	}

	drawer := font.Drawer{Dst: img, Face: face}
	if shadow > 0 {
		drawer.Src = image.NewUniform(textShadowColor)
		drawer.Dot = origin.Add(fixed.P(shadow, shadow))
		drawer.DrawString(text)
	}
	drawer.Src = image.NewUniform(textColor)
	drawer.Dot = origin
	drawer.DrawString(text)
}

func fontByName(font string) *truetype.Font {
	switch font {
	case "thin":
		return ttfThinFont
	case "regular":
		return ttfFont
	case "bold":
		return ttfBoldFont
	default:
		return ttfFont
	}
}

func ftContext(img *image.RGBA, ttf *truetype.Font, dpi uint, fontsize float64) *freetype.Context {
	c := freetype.NewContext()
	c.SetDPI(float64(dpi))
	c.SetFont(ttf)
	c.SetSrc(image.NewUniform(color.RGBA{0, 0, 0, 0}))
	c.SetDst(img)
	c.SetClip(img.Bounds())
	c.SetHinting(font.HintingFull)
	c.SetFontSize(fontsize)

	return c
}

func loadFont(name string) (*truetype.Font, error) {
	fontPath, err := findfont.Find(name)
	if err != nil {
		return nil, err
	}

	ttf, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, err
	}

	return freetype.ParseFont(ttf)
}

func init() {
	var err error
	ttfFont, err = loadFont("Roboto-Regular.ttf")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading font:", err)
		os.Exit(1)
	}

	ttfThinFont, err = loadFont("Roboto-Thin.ttf")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading font:", err)
		os.Exit(1)
	}

	ttfBoldFont, err = loadFont("Roboto-Bold.ttf")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading font:", err)
		os.Exit(1)
	}
}
