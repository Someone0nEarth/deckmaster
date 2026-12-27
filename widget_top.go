package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/mem"
)

// TopWidget is a widget displaying the current CPU/MEM usage as a filled tile.
type TopWidget struct {
	*BaseWidget

	mode      string
	color     color.Color
	fillColor color.Color
	margin    int // around the tile in pixels, 0 for the default

	lastValue float64
}

// NewTopWidget returns a new TopWidget.
func NewTopWidget(bw *BaseWidget, opts WidgetConfig) *TopWidget {
	bw.setInterval(time.Duration(opts.Interval)*time.Millisecond, time.Second/2)

	var mode string
	_ = ConfigValue(opts.Config["mode"], &mode)
	var color, fillColor color.Color
	_ = ConfigValue(opts.Config["color"], &color)
	_ = ConfigValue(opts.Config["fillColor"], &fillColor)
	var margin int64
	_ = ConfigValue(opts.Config["margin"], &margin)

	return &TopWidget{
		BaseWidget: bw,
		mode:       mode,
		color:      color,
		fillColor:  fillColor,
		margin:     int(margin),
	}
}

// Update renders the widget.
func (w *TopWidget) Update() error {
	var value float64
	var label string

	switch w.mode {
	case "cpu":
		cpuUsage, err := cpu.Percent(0, false)
		if err != nil {
			return fmt.Errorf("can't retrieve CPU usage: %s", err)
		}

		value = cpuUsage[0]
		label = "CPU"

	case "memory":
		memory, err := mem.VirtualMemory()
		if err != nil {
			return fmt.Errorf("can't retrieve memory usage: %s", err)
		}
		value = memory.UsedPercent
		label = "MEM"

	default:
		return fmt.Errorf("unknown widget mode: %s", w.mode)
	}

	if w.lastValue == value {
		return nil
	}
	w.lastValue = value

	if w.color == nil {
		w.color = DefaultColor
	}
	if w.fillColor == nil {
		w.fillColor = color.RGBA{166, 155, 182, 255}
	}

	bounds := w.getMaxImageSize()
	margin := w.margin
	if margin <= 0 || 2*margin >= min(bounds.Dx(), bounds.Dy()) {
		margin = defaultTileMargin(bounds)
	}
	return w.render(w.dev, topImage(bounds, margin, w.dev.DPI, value, label, w.color, w.fillColor))
}

// the share of the tile's height each part takes, and of its width the text
// may take
const (
	tileCornerRadius = 0.15
	topNumberHeight  = 0.34
	topNumberCenter  = 0.40
	topLabelHeight   = 0.14
	topLabelCenter   = 0.80
	topTextWidth     = 0.84
)

// defaultTileMargin returns 1/18 of the image's smaller side, rounded rather
// than cut off, which gives a 120 px key a margin of 7 px.
func defaultTileMargin(bounds image.Rectangle) int {
	return int(math.Round(float64(min(bounds.Dx(), bounds.Dy())) / 18))
}

// topImage draws a usage value in percent as a graphite tile filled from the
// bottom, with the number above its label. Every measure follows from the
// image's size: a key gets a square tile, a touch screen segment one across its
// width.
func topImage(bounds image.Rectangle, margin int, dpi uint, value float64, label string, textColor, fillColor color.Color) image.Image {
	img := image.NewRGBA(bounds)

	size := min(bounds.Dx(), bounds.Dy())
	tile := bounds.Inset(margin)
	fillTop := float64(tile.Max.Y) - float64(tile.Dy())*math.Max(0, math.Min(value, 100))/100
	drawTile(img, tile, fillTop, fillColor)

	tileSize := float64(tile.Dy())
	shadow := max(1, size/60)
	centerX := tile.Min.X + tile.Dx()/2
	textWidth := float64(tile.Dx()) * topTextWidth

	number := strconv.FormatInt(int64(value), 10)
	numberSize := fontSizeForGlyphs(ttfBoldFont, dpi, number, tileSize*topNumberHeight, textWidth)
	drawCenteredText(img, ttfBoldFont, dpi, numberSize, number, textColor,
		image.Pt(centerX, tile.Min.Y+int(tileSize*topNumberCenter)), shadow)

	// both labels get the size of the wider one, so neighbouring keys match
	labelSize := min(
		fontSizeForGlyphs(ttfFont, dpi, "% CPU", tileSize*topLabelHeight, textWidth),
		fontSizeForGlyphs(ttfFont, dpi, "% MEM", tileSize*topLabelHeight, textWidth))
	drawCenteredText(img, ttfFont, dpi, labelSize, "% "+label, textColor,
		image.Pt(centerX, tile.Min.Y+int(tileSize*topLabelCenter)), shadow)

	return img
}

// the graphite of the tiles in a deck background: a dark base whose upper part
// is lightened by a gloss fading out downwards, and a light rim
var (
	tileBaseColor = color.RGBA{40, 43, 49, 255}
	tileHighlight = color.RGBA{255, 255, 255, 255}
)

const (
	tileGlossAlpha     = 0.43
	tileGlossExtent    = 0.6
	tileUpperRimAlpha  = 0.5
	tileLowerRimAlpha  = 0.12
	tileSamplesPerAxis = 4
)

// drawTile draws a graphite tile with rounded corners, filled with fillColor
// from fillTop down.
func drawTile(img *image.RGBA, tile image.Rectangle, fillTop float64, fillColor color.Color) {
	radius := float64(tile.Dy()) * tileCornerRadius
	rim := float64(max(1, tile.Dy()/50))
	inner := roundedRect{
		minX: float64(tile.Min.X) + rim, minY: float64(tile.Min.Y) + rim,
		maxX: float64(tile.Max.X) - rim, maxY: float64(tile.Max.Y) - rim,
		radius: radius - rim,
	}
	outer := roundedRect{
		minX: float64(tile.Min.X), minY: float64(tile.Min.Y),
		maxX: float64(tile.Max.X), maxY: float64(tile.Max.Y),
		radius: radius,
	}
	fill := color.RGBAModel.Convert(fillColor).(color.RGBA)

	for y := tile.Min.Y; y < tile.Max.Y; y++ {
		share := (float64(y-tile.Min.Y) + 0.5) / float64(tile.Dy())
		for x := tile.Min.X; x < tile.Max.X; x++ {
			coverage := outer.coverage(x, y)
			if coverage == 0 {
				continue
			}

			pixel := tileBaseColor
			if float64(y)+0.5 >= fillTop {
				pixel = fill
			}
			if share < tileGlossExtent {
				pixel = mix(pixel, tileHighlight, tileGlossAlpha*(1-share/tileGlossExtent))
			}
			if rimShare := (coverage - inner.coverage(x, y)) / coverage; rimShare > 0 {
				rimAlpha := tileLowerRimAlpha
				if share < 0.5 {
					rimAlpha = tileUpperRimAlpha
				}
				pixel = mix(pixel, tileHighlight, rimAlpha*rimShare)
			}

			img.SetRGBA(x, y, premultiply(pixel, coverage))
		}
	}
}

type roundedRect struct {
	minX, minY, maxX, maxY float64
	radius                 float64
}

// coverage returns the share of the pixel at x, y inside the rectangle, from
// a grid of samples, which smooths the corners.
func (r roundedRect) coverage(x, y int) float64 {
	inside := 0
	for sampleY := 0; sampleY < tileSamplesPerAxis; sampleY++ {
		for sampleX := 0; sampleX < tileSamplesPerAxis; sampleX++ {
			if r.contains(
				float64(x)+(float64(sampleX)+0.5)/tileSamplesPerAxis,
				float64(y)+(float64(sampleY)+0.5)/tileSamplesPerAxis) {
				inside++
			}
		}
	}
	return float64(inside) / (tileSamplesPerAxis * tileSamplesPerAxis)
}

func (r roundedRect) contains(x, y float64) bool {
	if x < r.minX || x > r.maxX || y < r.minY || y > r.maxY {
		return false
	}
	nearestX := math.Max(r.minX+r.radius, math.Min(x, r.maxX-r.radius))
	nearestY := math.Max(r.minY+r.radius, math.Min(y, r.maxY-r.radius))
	return (x-nearestX)*(x-nearestX)+(y-nearestY)*(y-nearestY) <= r.radius*r.radius
}

// mix returns base with share of overlay laid over it.
func mix(base, overlay color.RGBA, share float64) color.RGBA {
	channel := func(from, to uint8) uint8 {
		return uint8(math.Round(float64(from) + (float64(to)-float64(from))*share))
	}
	return color.RGBA{channel(base.R, overlay.R), channel(base.G, overlay.G), channel(base.B, overlay.B), 255}
}

// premultiply returns an opaque color at the given opacity, as image.RGBA
// stores it.
func premultiply(opaque color.RGBA, opacity float64) color.RGBA {
	channel := func(value uint8) uint8 {
		return uint8(math.Round(float64(value) * opacity))
	}
	return color.RGBA{channel(opaque.R), channel(opaque.G), channel(opaque.B), channel(255)}
}
