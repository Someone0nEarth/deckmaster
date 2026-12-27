package main

import (
	"image"
	"testing"
)

func TestBrightnessSegment_BarSpansTheWidthOfTheSegment(t *testing.T) {
	device := plusDevice
	widget := testBrightnessWidget(&device, solidIcon(64, testFillColor), "", 100, true, true)
	widget.screenSegmentIndex = new(uint8)

	img := widget.updateScreenSegment()

	bounds := img.Bounds()
	bottom := image.Rect(0, bounds.Dy()*4/5, bounds.Dx(), bounds.Dy())
	if bar := whiteBounds(img, bottom); bar.Dx()*100 < bounds.Dx()*90 {
		t.Errorf("bar covers %v of a %v segment", bar, bounds.Size())
	}
}

func TestBrightnessSegment_PercentageKeepsItsSizeWhileTheValueChanges(t *testing.T) {
	device := plusDevice
	var heights []int
	for _, percent := range []uint8{5, 60, 100} {
		widget := testBrightnessWidget(&device, nil, "", percent, false, true)
		widget.screenSegmentIndex = new(uint8)

		img := widget.updateScreenSegment()

		heights = append(heights, whiteBounds(img, img.Bounds()).Dy())
	}

	if heights[0] != heights[1] || heights[1] != heights[2] {
		t.Errorf("digits are %v px tall", heights)
	}
}
