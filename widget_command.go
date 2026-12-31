package main

import (
	"image"
	"image/color"
	"os/exec"
	"strings"
	"time"
)

// CommandWidget is a widget displaying the output of command(s).
type CommandWidget struct {
	*BaseWidget

	commands []string
	fonts    []string
	frames   []image.Rectangle
	colors   []color.Color

	iconFromOutput bool
	iconPath       string
	icon           image.Image
}

// NewCommandWidget returns a new CommandWidget.
func NewCommandWidget(bw *BaseWidget, opts WidgetConfig) *CommandWidget {
	bw.setInterval(time.Duration(opts.Interval)*time.Millisecond, time.Second)

	var commands, fonts, frameReps []string
	_ = ConfigValue(opts.Config["command"], &commands)
	_ = ConfigValue(opts.Config["font"], &fonts)
	_ = ConfigValue(opts.Config["layout"], &frameReps)
	var colors []color.Color
	_ = ConfigValue(opts.Config["color"], &colors)
	var iconFromOutput bool
	_ = ConfigValue(opts.Config["iconFromOutput"], &iconFromOutput)

	layout := NewLayout(bw.getMaxImageSize().Dx(), bw.getMaxImageSize().Dy())
	frames := layout.FormatLayout(frameReps, len(commands))

	for i := 0; i < len(commands); i++ {
		if len(fonts) < i+1 {
			fonts = append(fonts, "regular")
		}
		if len(colors) < i+1 {
			colors = append(colors, DefaultColor)
		}
	}

	return &CommandWidget{
		BaseWidget: bw,
		commands:   commands,
		fonts:      fonts,
		frames:     frames,
		colors:     colors,

		iconFromOutput: iconFromOutput,
	}
}

// Update renders the widget.
func (w *CommandWidget) Update() error {
	img, err := w.image()
	if err != nil {
		return err
	}
	return w.render(w.dev, img)
}

func (w *CommandWidget) image() (image.Image, error) {
	img := image.NewRGBA(w.getMaxImageSize())

	for i := 0; i < len(w.commands); i++ {
		str, err := runCommand(w.commands[i])
		if err != nil {
			return nil, err
		}
		if i == 0 && w.iconFromOutput {
			var iconPath string
			iconPath, str, _ = strings.Cut(str, "\n")
			if err := w.drawIcon(img, iconPath); err != nil {
				return nil, err
			}
		}
		font := fontByName(w.fonts[i])

		drawString(img,
			w.frames[i],
			font,
			str,
			w.dev.DPI,
			-1,
			w.colors[i],
			image.Pt(-1, -1))
	}
	return img, nil
}

func (w *CommandWidget) drawIcon(img *image.RGBA, path string) error {
	if path == "" {
		return nil
	}
	if path != w.iconPath {
		expanded, err := expandPath(w.base, path)
		if err != nil {
			return err
		}
		icon, err := loadImage(expanded)
		if err != nil {
			return err
		}
		w.icon = icon
		w.iconPath = path
	}

	height := img.Bounds().Dy()
	margin := height / 18
	return drawImageWithResizing(img, w.icon, height-margin*2, image.Pt(-1, -1))
}

func runCommand(command string) (string, error) {
	output, err := exec.Command("sh", "-c", command).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(output), "\n"), nil
}
