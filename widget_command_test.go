package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeTestIcon(t *testing.T, path string, fill color.RGBA) {
	t.Helper()

	icon := image.NewRGBA(image.Rect(0, 0, 108, 108))
	for i := range icon.Pix {
		icon.Pix[i] = []uint8{fill.R, fill.G, fill.B, fill.A}[i%4]
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close() //nolint:errcheck
	if err := png.Encode(file, icon); err != nil {
		t.Fatal(err)
	}
}

func commandImage(t *testing.T, widget *CommandWidget) image.Image {
	t.Helper()

	img, err := widget.image()
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func hasColor(img image.Image, want color.RGBA) bool {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if color.RGBAModel.Convert(img.At(x, y)) == want {
				return true
			}
		}
	}
	return false
}

func TestCommandWidget_IconFollowsFirstOutputLine(t *testing.T) {
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	white := color.RGBA{255, 255, 255, 255}
	base := t.TempDir()
	writeTestIcon(t, filepath.Join(base, "red.png"), red)
	writeTestIcon(t, filepath.Join(base, "blue.png"), blue)
	output := filepath.Join(base, "output")

	device := plusDevice
	widget := NewCommandWidget(NewBaseWidget(&device, base, 0, nil, nil, nil, nil), WidgetConfig{
		Config: map[string]interface{}{"command": "cat '" + output + "'", "iconFromOutput": true},
	})

	steps := []struct {
		output             string
		red, blue, hasText bool
	}{
		{"red.png\nHeadset\n", true, false, true},
		{"blue.png\nBlaster\n", false, true, true},
		{"blue.png\n", false, true, false},
		{"\nHeadset\n", false, false, true},
	}
	for _, step := range steps {
		if err := os.WriteFile(output, []byte(step.output), 0o600); err != nil {
			t.Fatal(err)
		}
		img := commandImage(t, widget)
		if hasColor(img, red) != step.red || hasColor(img, blue) != step.blue || hasColor(img, white) != step.hasText {
			t.Errorf("output %q: red %t, blue %t, text %t", step.output, hasColor(img, red), hasColor(img, blue), hasColor(img, white))
		}
	}
}

func TestCommandWidget_WithoutOptionPathIsText(t *testing.T) {
	base := t.TempDir()
	red := color.RGBA{255, 0, 0, 255}
	writeTestIcon(t, filepath.Join(base, "red.png"), red)

	device := plusDevice
	widget := NewCommandWidget(NewBaseWidget(&device, base, 0, nil, nil, nil, nil), WidgetConfig{
		Config: map[string]interface{}{"command": "echo red.png"},
	})
	if hasColor(commandImage(t, widget), red) {
		t.Error("the image was drawn without the option")
	}
}
