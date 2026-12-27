package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/mem"
)

// TopWidget is a widget displaying the current CPU/MEM usage as a bar.
type TopWidget struct {
	*BaseWidget

	mode      string
	color     color.Color
	fillColor color.Color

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

	return &TopWidget{
		BaseWidget: bw,
		mode:       mode,
		color:      color,
		fillColor:  fillColor,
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

	return w.render(w.dev, topImage(w.getMaxImageSize(), w.dev.DPI, value, label, w.color, w.fillColor))
}

// topImage draws a usage value in percent with its label.
func topImage(bounds image.Rectangle, dpi uint, value float64, label string, textColor, fillColor color.Color) image.Image {
	width := bounds.Dx()
	height := bounds.Dy()

	margin := height / 18
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	draw.Draw(img,
		image.Rect(12, 6, width-12, height-18),
		&image.Uniform{textColor},
		image.Point{}, draw.Src)
	draw.Draw(img,
		image.Rect(13, 7, width-14, height-20),
		&image.Uniform{color.RGBA{0, 0, 0, 255}},
		image.Point{}, draw.Src)
	draw.Draw(img,
		image.Rect(14, 7+int(float64(height-26)*(1-value/100)), width-15, height-21),
		&image.Uniform{fillColor},
		image.Point{}, draw.Src)

	// draw percentage
	bounds = img.Bounds()
	bounds.Min.Y = 6
	bounds.Max.Y -= 18

	drawString(img,
		bounds,
		ttfFont,
		strconv.FormatInt(int64(value), 10),
		dpi,
		13,
		textColor,
		image.Pt(-1, -1))

	// draw description
	bounds = img.Bounds()
	bounds.Min.Y = height - 16
	bounds.Max.Y -= margin

	drawString(img,
		bounds,
		ttfFont,
		"% "+label,
		dpi,
		-1,
		textColor,
		image.Pt(-1, -1))

	return img
}
