package main

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/muesli/streamdeck"
)

var testIconColor = color.RGBA{0xff, 0, 0, 0xff}

// colorBounds returns the smallest rectangle around the pixels of one color.
func colorBounds(img image.Image, wanted color.Color) image.Rectangle {
	var found image.Rectangle
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if img.At(x, y) == wanted {
				found = found.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return found
}

func TestRecentWindowSegment_ShowsTheIconLeftAndTheNameBesideIt(t *testing.T) {
	device := plusDevice
	segment := uint8(3)
	widget := testRecentWindowWidget(t, &device, &segment, true)

	img := windowImage(t, widget, Window{Name: "Infinitary", Icon: solidIcon(64, testIconColor)})

	icon := colorBounds(img, testIconColor)
	name := whiteBounds(img, img.Bounds())
	if icon.Empty() || name.Empty() {
		t.Fatalf("icon %v, name %v", icon, name)
	}
	if icon.Dy()*100 < img.Bounds().Dy()*70 {
		t.Errorf("icon is %d px tall", icon.Dy())
	}
	if name.Min.X <= icon.Max.X {
		t.Errorf("name %v does not start right of the icon %v", name, icon)
	}
}

func TestRecentWindowSegment_LongNameStaysInsideTheSegment(t *testing.T) {
	device := plusDevice
	segment := uint8(3)
	widget := testRecentWindowWidget(t, &device, &segment, true)

	img := windowImage(t, widget, Window{Name: "deckmaster – Mozilla Firefox", Icon: solidIcon(64, testIconColor)})

	bounds := img.Bounds()
	margin := bounds.Dy() / 18
	if name := whiteBounds(img, bounds); name.Empty() || name.Max.X > bounds.Max.X-margin {
		t.Errorf("name covers %v of a %v segment", name, bounds.Size())
	}
}

func TestRecentWindowKey_LongNameIsCutOffWithAnEllipsis(t *testing.T) {
	for _, device := range []streamdeck.Device{originalDevice, plusDevice} {
		widget := testRecentWindowWidget(t, &device, nil, true)
		title := "deckmaster – Mozilla Firefox"

		img := windowImage(t, widget, Window{Name: title, Icon: solidIcon(64, testIconColor)})

		if !strings.HasSuffix(widget.label, ellipsis) || !strings.HasPrefix(title, strings.TrimSuffix(widget.label, ellipsis)) {
			t.Errorf("%d px: label %q", device.Pixels, widget.label)
		}
		bounds := img.Bounds()
		if name := whiteBounds(img, bounds); name.Empty() || name.Min.X == bounds.Min.X || name.Max.X == bounds.Max.X {
			t.Errorf("%d px: name covers %v of a %v key", device.Pixels, name, bounds.Size())
		}
	}
}

func TestRecentWindowKey_ShortNameIsKeptWhole(t *testing.T) {
	device := originalDevice
	widget := testRecentWindowWidget(t, &device, nil, true)

	windowImage(t, widget, Window{Name: "Ptyxis", Icon: solidIcon(64, testIconColor)})

	if widget.label != "Ptyxis" {
		t.Errorf("label %q", widget.label)
	}
}
