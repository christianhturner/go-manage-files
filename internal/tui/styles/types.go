package styles

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
)

type ColorRGBA struct {
	r uint8
	g uint8
	b uint8
	a float64
}

func (c ColorRGBA) ToLipglossColor() color.Color {
	co := color.RGBA{R: c.r, G: c.g, B: c.b, A: 255}
	return lipgloss.Alpha(co, c.a)
}

func ColorFromJSONNumber(r, g, b int, a float64) (*ColorRGBA, error) {
	if 0 > r || r > 255 {
		return nil, fmt.Errorf("red should be a value between 0 and 255, received %d", r)
	}
	if 0 > g || g > 255 {
		return nil, fmt.Errorf("green should be a value between 0 and 255, received %d", g)
	}
	if 0 > b || b > 255 {
		return nil, fmt.Errorf("blue should be a value between 0 and 255, received %d", b)
	}
	if 0 > a || a > 1 {
		return nil, fmt.Errorf("alpha should be a decimal value between 0 and 1, received %.2f", a)
	}
	return &ColorRGBA{uint8(r), uint8(g), uint8(b), a}, nil
}
