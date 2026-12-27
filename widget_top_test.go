package main

import (
	"image"
	"image/color"
	"testing"

	"github.com/muesli/streamdeck"
)

var testFillColor = color.RGBA{0x16, 0xda, 0x92, 0xff}

// opaqueBounds returns the smallest rectangle around the pixels that are not
// fully transparent.
func opaqueBounds(img image.Image) image.Rectangle {
	var found image.Rectangle
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha > 0 {
				found = found.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return found
}

func TestTopImage_TileCoversTheAreaOfTheBackgroundTilesOnThePlus(t *testing.T) {
	img := topImage(keyBounds(plusDevice), defaultTileMargin(keyBounds(plusDevice)), plusDevice.DPI, 29, "MEM", DefaultColor, testFillColor)

	if tile := opaqueBounds(img); tile != image.Rect(7, 7, 113, 113) {
		t.Errorf("tile covers %v", tile)
	}
}

func TestTopImage_TileKeepsTheGivenMargin(t *testing.T) {
	img := topImage(keyBounds(plusDevice), 10, plusDevice.DPI, 29, "MEM", DefaultColor, testFillColor)

	if tile := opaqueBounds(img); tile != image.Rect(10, 10, 110, 110) {
		t.Errorf("tile covers %v", tile)
	}
}

func TestTopImage_TileIsCenteredAndFillsMostOfEveryKeySize(t *testing.T) {
	for _, device := range []streamdeck.Device{originalDevice, miniDevice, xlDevice, plusDevice} {
		size := int(device.Pixels)
		img := topImage(keyBounds(device), defaultTileMargin(keyBounds(device)), device.DPI, 29, "MEM", DefaultColor, testFillColor)

		tile := opaqueBounds(img)
		if tile.Min.X != size-tile.Max.X || tile.Min.Y != size-tile.Max.Y || tile.Min.X != tile.Min.Y {
			t.Errorf("%d px: tile %v is not centered", size, tile)
		}
		if tile.Dx()*100 < size*85 {
			t.Errorf("%d px: tile is %d px wide", size, tile.Dx())
		}
	}
}

func TestTopImage_TileSpansTheWidthOfATouchScreenSegment(t *testing.T) {
	bounds := segmentBounds(plusDevice)
	img := topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 29, "MEM", DefaultColor, testFillColor)

	if tile := opaqueBounds(img); tile != image.Rect(6, 6, 194, 94) {
		t.Errorf("tile covers %v of a %v segment", tile, bounds.Size())
	}
}

func TestTopImage_FillRisesFromTheBottomWithTheValue(t *testing.T) {
	bounds := keyBounds(plusDevice)
	empty := topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 0, "CPU", DefaultColor, testFillColor)
	half := topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 50, "CPU", DefaultColor, testFillColor)
	full := topImage(bounds, defaultTileMargin(bounds), plusDevice.DPI, 100, "CPU", DefaultColor, testFillColor)

	// a column beside the text, and a point in the lower and the upper half
	tile := opaqueBounds(half)
	x := tile.Min.X + tile.Dx()/10
	lower := tile.Min.Y + tile.Dy()*3/4
	upper := tile.Min.Y + tile.Dy()/4

	if empty.At(x, lower) == testFillColor {
		t.Error("empty tile is filled in its lower half")
	}
	if half.At(x, lower) != testFillColor || full.At(x, lower) != testFillColor {
		t.Error("half and full tiles are not filled in their lower half")
	}
	if half.At(x, upper) != empty.At(x, upper) {
		t.Error("half tile is filled in its upper half")
	}
	if full.At(x, upper) == empty.At(x, upper) {
		t.Error("full tile is not filled in its upper half")
	}
}

func TestTopImage_NumberAndLabelAreLargeAndApartOnEveryKeySize(t *testing.T) {
	for _, device := range []streamdeck.Device{originalDevice, miniDevice, xlDevice, plusDevice} {
		size := int(device.Pixels)
		img := topImage(keyBounds(device), defaultTileMargin(keyBounds(device)), device.DPI, 29, "MEM", DefaultColor, color.Transparent)
		tile := opaqueBounds(img)

		middle := tile.Min.Y + tile.Dy()*3/5
		number := whiteBounds(img, image.Rect(tile.Min.X, tile.Min.Y, tile.Max.X, middle))
		label := whiteBounds(img, image.Rect(tile.Min.X, middle, tile.Max.X, tile.Max.Y))

		if number.Dy()*100 < size*25 {
			t.Errorf("%d px: number is %d px tall", size, number.Dy())
		}
		if label.Dy()*10 < size {
			t.Errorf("%d px: label is %d px tall", size, label.Dy())
		}
		if label.Min.Y-number.Max.Y < size/20 {
			t.Errorf("%d px: number %v and label %v are too close", size, number, label)
		}
		if !label.In(tile.Inset(size / 30)) {
			t.Errorf("%d px: label %v reaches the edge of the tile %v", size, label, tile)
		}
	}
}
