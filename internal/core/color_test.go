package core

import (
	"image/color"
	"testing"
)

func TestColorFromHex(t *testing.T) {
	tests := []struct {
		input string
		want  color.RGBA
	}{
		{"#ff0000", color.RGBA{255, 0, 0, 255}},
		{"ff0000", color.RGBA{255, 0, 0, 255}},
		{"#f00", color.RGBA{255, 0, 0, 255}},
		{"#00ff0080", color.RGBA{0, 255, 0, 128}},
		{"#abc", color.RGBA{170, 187, 204, 255}},
		{"#000000", color.RGBA{0, 0, 0, 255}},
		{"#ffffff", color.RGBA{255, 255, 255, 255}},
	}

	for _, tt := range tests {
		got := ColorFromHex(tt.input)
		if got != tt.want {
			t.Errorf("ColorFromHex(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestSetHexColorMatchesColorFromHex(t *testing.T) {
	dc := NewContext(10, 10)
	dc.SetHexColor("#3366cc80")

	fromHelper := ColorFromHex("#3366cc80")
	got := dc.color.(color.NRGBA)
	if got.R != fromHelper.R || got.G != fromHelper.G || got.B != fromHelper.B || got.A != fromHelper.A {
		t.Errorf("SetHexColor color = %v, ColorFromHex = %v", got, fromHelper)
	}
}
