package main

import (
	"image"
	"image/color"
	"time"
)

// ButtonWidget is a simple widget displaying an icon and/or label.
type ButtonWidget struct {
	*BaseWidget

	icon     image.Image
	label    string
	fontsize float64
	color    color.Color
	flatten  bool
}

// NewButtonWidget returns a new ButtonWidget.
func NewButtonWidget(bw *BaseWidget, opts WidgetConfig) (*ButtonWidget, error) {
	bw.setInterval(time.Duration(opts.Interval)*time.Millisecond, 0)

	var icon, label string
	_ = ConfigValue(opts.Config["icon"], &icon)
	_ = ConfigValue(opts.Config["label"], &label)
	var fontsize float64
	_ = ConfigValue(opts.Config["fontsize"], &fontsize)
	var color color.Color
	_ = ConfigValue(opts.Config["color"], &color)
	var flatten bool
	_ = ConfigValue(opts.Config["flatten"], &flatten)

	if color == nil {
		color = DefaultColor
	}

	w := &ButtonWidget{
		BaseWidget: bw,
		label:      label,
		fontsize:   fontsize,
		color:      color,
		flatten:    flatten,
	}
	if icon != "" {
		if err := w.LoadImage(icon); err != nil {
			return nil, err
		}
	}

	return w, nil
}

// LoadImage loads an image from disk.
func (w *ButtonWidget) LoadImage(path string) error {
	path, err := expandPath(w.base, path)
	if err != nil {
		return err
	}
	icon, err := loadImage(path)
	if err != nil {
		return err
	}

	w.SetImage(icon)
	return nil
}

// SetImage updates the widget's icon.
func (w *ButtonWidget) SetImage(img image.Image) {
	w.icon = img
	if w.flatten {
		w.icon = flattenImage(w.icon, w.color)
	}
}

// Update renders the widget.
func (w *ButtonWidget) Update() error {
	img, err := w.image()
	if err != nil {
		return err
	}
	return w.render(w.dev, img)
}

// image draws the icon and the label.
func (w *ButtonWidget) image() (image.Image, error) {
	imageSize := w.getMaxImageSize()
	imageHeight := imageSize.Dy()
	imageWidth := imageSize.Dx()

	margin := imageHeight / 18
	height := imageHeight - (margin * 2)
	img := image.NewRGBA(image.Rect(0, 0, imageWidth, imageHeight))

	if w.label != "" {
		if w.icon != nil {
			err := drawImageWithResizing(img,
				w.icon,
				w.labeledIconSize(),
				image.Pt(-1, margin))

			if err != nil {
				return nil, err
			}
		}

		drawString(img,
			w.labelBounds(),
			ttfFont,
			w.label,
			w.dev.DPI,
			w.fontsize,
			w.color,
			image.Pt(-1, -1))
	} else if w.icon != nil {
		err := drawImageWithResizing(img,
			w.icon,
			height,
			image.Pt(-1, -1))

		if err != nil {
			return nil, err
		}
	}

	return img, nil
}

// labeledIconSize returns the size of the icon above a label.
func (w *ButtonWidget) labeledIconSize() int {
	imageHeight := w.getMaxImageSize().Dy()
	margin := imageHeight / 18
	return int((float64(imageHeight-(margin*2)) / 3.0) * 2.0)
}

// labelBounds returns where image draws the label: below the icon, or on the
// whole image without one.
func (w *ButtonWidget) labelBounds() image.Rectangle {
	imageSize := w.getMaxImageSize()
	margin := imageSize.Dy() / 18
	bounds := image.Rect(0, 0, imageSize.Dx(), imageSize.Dy())

	if w.icon != nil {
		bounds.Min.Y += w.labeledIconSize() + margin
		bounds.Max.Y -= margin
	}
	return bounds
}
