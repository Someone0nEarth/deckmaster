package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/muesli/streamdeck"
)

// renderDirVariable names the folder the widget sheets are written to, for
// looking at the widgets without a device. Unset, the images are only drawn.
const renderDirVariable = "DECKMASTER_RENDER_DIR"

const (
	sheetScale   = 2
	sheetSpacing = 16
)

// the key size and DPI of each Stream Deck model, as the streamdeck library
// reports them; only the Plus has a touch screen
var (
	plusDevice = streamdeck.Device{
		Pixels: 120, DPI: 180,
		ScreenWidth: 800, ScreenHeight: 100, ScreenSegments: 4, ScreenDPI: 184,
	}
	originalDevice = streamdeck.Device{Pixels: 72, DPI: 124}
	miniDevice     = streamdeck.Device{Pixels: 80, DPI: 138}
	xlDevice       = streamdeck.Device{Pixels: 96, DPI: 166}
)

var usageFillColor = color.RGBA{0x16, 0xda, 0x92, 0xff}

func TestWidgetImages_RenderAtEveryDeviceSize(t *testing.T) {
	brightnessIcon := loadTestIcon(t, "decks/assets/lightmode_white.png")
	windowIcon := loadTestIcon(t, "decks/assets/go-next.png")

	keyDevices := []streamdeck.Device{originalDevice, miniDevice, xlDevice, plusDevice}

	t.Run("top on the Plus", func(t *testing.T) {
		bounds := keyBounds(plusDevice)
		values := []struct {
			value float64
			label string
		}{{7, "CPU"}, {29, "MEM"}, {0, "CPU"}, {60, "CPU"}, {100, "MEM"}}

		var row []image.Image
		for _, usage := range values {
			row = append(row, topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, usage.value, usage.label, DefaultColor, usageFillColor))
		}
		writeSheet(t, "top-plus-key", [][]image.Image{row}, bounds)
	})

	t.Run("top on smaller keys", func(t *testing.T) {
		var rows [][]image.Image
		for _, device := range []streamdeck.Device{originalDevice, miniDevice, xlDevice} {
			bounds := keyBounds(device)
			rows = append(rows, []image.Image{
				topImage(bounds, defaultTileMargin(bounds), device.DPI, 7, "CPU", DefaultColor, usageFillColor),
				topImage(bounds, defaultTileMargin(bounds), device.DPI, 29, "MEM", DefaultColor, usageFillColor),
				topImage(bounds, defaultTileMargin(bounds), device.DPI, 100, "CPU", DefaultColor, usageFillColor),
			})
		}
		writeSheet(t, "top-small-keys", rows, image.Rectangle{})
	})

	t.Run("top on a segment", func(t *testing.T) {
		bounds := segmentBounds(plusDevice)
		row := []image.Image{
			topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 7, "CPU", DefaultColor, usageFillColor),
			topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 29, "MEM", DefaultColor, usageFillColor),
			topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 100, "CPU", DefaultColor, usageFillColor),
		}
		writeSheet(t, "top-segment", [][]image.Image{row}, bounds)
	})

	t.Run("brightness on a segment", func(t *testing.T) {
		device := plusDevice
		variants := []*BrightnessWidget{
			testBrightnessWidget(&device, brightnessIcon, "", 60, true, true),
			testBrightnessWidget(&device, brightnessIcon, "", 0, true, true),
			testBrightnessWidget(&device, brightnessIcon, "", 100, true, true),
			testBrightnessWidget(&device, brightnessIcon, "Deck", 60, true, true),
			testBrightnessWidget(&device, brightnessIcon, "", 60, false, true),
			testBrightnessWidget(&device, brightnessIcon, "", 60, true, false),
		}

		var row []image.Image
		for _, widget := range variants {
			widget.screenSegmentIndex = new(uint8)
			row = append(row, widget.updateScreenSegment())
		}
		writeSheet(t, "brightness-segment", [][]image.Image{row}, segmentBounds(device))
	})

	t.Run("brightness on keys", func(t *testing.T) {
		var row []image.Image
		for _, device := range keyDevices {
			row = append(row, testBrightnessWidget(&device, brightnessIcon, "", 60, true, true).updateButton())
		}
		writeSheet(t, "brightness-keys", [][]image.Image{row}, image.Rectangle{})
	})

	t.Run("recent window on a segment", func(t *testing.T) {
		device := plusDevice
		segment := uint8(3)
		titles := []string{"Infinitary", "deckmaster – Mozilla Firefox", "Übersicht über Änderungen"}

		var row []image.Image
		for _, title := range titles {
			widget := testRecentWindowWidget(t, &device, &segment, true)
			row = append(row, windowImage(t, widget, Window{Name: title, Icon: windowIcon}))
		}
		row = append(row, windowImage(t, testRecentWindowWidget(t, &device, &segment, false), Window{Name: titles[0], Icon: windowIcon}))

		unavailable, err := testRecentWindowWidget(t, &device, &segment, true).unavailableImage()
		if err != nil {
			t.Fatal(err)
		}
		row = append(row, unavailable)

		writeSheet(t, "recent-window-segment", [][]image.Image{row}, segmentBounds(device))
	})

	t.Run("recent window on keys", func(t *testing.T) {
		titles := []string{"Infinitary", "deckmaster – Mozilla Firefox"}

		var rows [][]image.Image
		for _, title := range titles {
			var row []image.Image
			for _, device := range keyDevices {
				widget := testRecentWindowWidget(t, &device, nil, true)
				row = append(row, windowImage(t, widget, Window{Name: title, Icon: windowIcon}))
			}
			rows = append(rows, row)
		}
		writeSheet(t, "recent-window-keys", rows, image.Rectangle{})
	})
}

func testBrightnessWidget(device *streamdeck.Device, icon image.Image, label string, percent uint8, showBar, showPercentage bool) *BrightnessWidget {
	return &BrightnessWidget{
		ButtonWidget: &ButtonWidget{
			BaseWidget: NewBaseWidget(device, "", 0, nil, nil, nil, nil),
			icon:       icon,
			label:      label,
			color:      DefaultColor,
		},
		brightness:     percent,
		showBar:        showBar,
		showPercentage: showPercentage,
	}
}

func testRecentWindowWidget(t *testing.T, device *streamdeck.Device, segment *uint8, showTitle bool) *RecentWindowWidget {
	t.Helper()

	unavailableIcon, err := png.Decode(bytes.NewReader(windowUnavailableIcon))
	if err != nil {
		t.Fatal(err)
	}

	return &RecentWindowWidget{
		ButtonWidget: &ButtonWidget{
			BaseWidget: NewBaseWidget(device, "", 0, nil, nil, segment, nil),
			color:      DefaultColor,
		},
		showTitle:       showTitle,
		unavailableIcon: unavailableIcon,
	}
}

func windowImage(t *testing.T, widget *RecentWindowWidget, window Window) image.Image {
	t.Helper()

	img, err := widget.windowImage(window)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func loadTestIcon(t *testing.T, path string) image.Image {
	t.Helper()

	icon, err := loadImage(path)
	if err != nil {
		t.Fatal(err)
	}
	return icon
}

func keyBounds(device streamdeck.Device) image.Rectangle {
	return image.Rect(0, 0, int(device.Pixels), int(device.Pixels))
}

func segmentBounds(device streamdeck.Device) image.Rectangle {
	return image.Rect(0, 0, int(device.ScreenSegmentWidth()), int(device.ScreenSegmentHeight()))
}

// writeSheet lays out rows of images on black, as the device shows them, and
// writes the sheet enlarged into the render folder. Each image must have the
// size given, unless that is empty.
func writeSheet(t *testing.T, name string, rows [][]image.Image, size image.Rectangle) {
	t.Helper()

	width, height := 0, 0
	for _, row := range rows {
		rowWidth, rowHeight := 0, 0
		for _, img := range row {
			if !size.Empty() && img.Bounds().Size() != size.Size() {
				t.Fatalf("%s: image is %v, want %v", name, img.Bounds().Size(), size.Size())
			}
			rowWidth += img.Bounds().Dx() + sheetSpacing
			rowHeight = max(rowHeight, img.Bounds().Dy())
		}
		width = max(width, rowWidth+sheetSpacing)
		height += rowHeight + sheetSpacing
	}
	height += sheetSpacing

	directory := os.Getenv(renderDirVariable)
	if directory == "" {
		return
	}

	sheet := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	top := sheetSpacing
	for _, row := range rows {
		left, rowHeight := sheetSpacing, 0
		for _, img := range row {
			draw.Draw(sheet, img.Bounds().Add(image.Pt(left, top)), img, img.Bounds().Min, draw.Over)
			left += img.Bounds().Dx() + sheetSpacing
			rowHeight = max(rowHeight, img.Bounds().Dy())
		}
		top += rowHeight + sheetSpacing
	}

	file, err := os.Create(filepath.Join(directory, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close() //nolint:errcheck

	if err := png.Encode(file, enlarge(sheet, sheetScale)); err != nil {
		t.Fatal(err)
	}
}

// enlarge scales an image up by repeating pixels, so single pixels stay visible.
func enlarge(img *image.RGBA, factor int) *image.RGBA {
	bounds := img.Bounds()
	enlarged := image.NewRGBA(image.Rect(0, 0, bounds.Dx()*factor, bounds.Dy()*factor))
	for y := 0; y < enlarged.Bounds().Dy(); y++ {
		for x := 0; x < enlarged.Bounds().Dx(); x++ {
			enlarged.SetRGBA(x, y, img.RGBAAt(bounds.Min.X+x/factor, bounds.Min.Y+y/factor))
		}
	}
	return enlarged
}

// whiteBounds returns the smallest rectangle around the pixels within region
// that are near white in every channel: the inside of white text and bars,
// without their smoothed edges.
func whiteBounds(img image.Image, region image.Rectangle) image.Rectangle {
	var found image.Rectangle
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			red, green, blue, _ := img.At(x, y).RGBA()
			if red > 0xe600 && green > 0xe600 && blue > 0xe600 {
				found = found.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return found
}

// solidIcon returns a square icon of one color.
func solidIcon(size int, iconColor color.Color) image.Image {
	icon := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(icon, icon.Bounds(), image.NewUniform(iconColor), image.Point{}, draw.Src)
	return icon
}
