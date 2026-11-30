package core

import (
	"image"
	"image/color"
	imagedraw "image/draw"
	"math"
	"testing"
)

func TestDrawImageAtCompositesAlpha(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	imagedraw.Draw(dst, dst.Bounds(), &image.Uniform{color.RGBA{R: 255, A: 255}}, image.Point{}, imagedraw.Src)

	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.SetRGBA(0, 0, color.RGBA{G: 255, A: 255}) // rest is transparent

	dc := NewContext(4, 4)
	dc.drawImageAt(dst, src, 1, 1)

	if got, want := dst.RGBAAt(1, 1), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("opaque pixel = %v, want %v", got, want)
	}
	if got, want := dst.RGBAAt(2, 1), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("transparent source pixel overwrote destination: got %v, want %v", got, want)
	}
}

func TestSplitTextAndEmojiKeepsVariationSelector(t *testing.T) {
	er := &EmojiRenderer{}
	segments := er.splitTextAndEmoji("বাংলা ❤️")

	if len(segments) != 2 {
		t.Fatalf("segments = %d, want 2", len(segments))
	}
	emoji := segments[1]
	if !emoji.IsEmoji {
		t.Fatalf("last segment is not emoji: %+v", emoji)
	}
	if len(emoji.Sequence.Runes) != 2 {
		t.Fatalf("heart sequence runes = %d, want 2 (U+2764 U+FE0F)", len(emoji.Sequence.Runes))
	}
	if emoji.Sequence.Runes[0] != 0x2764 || emoji.Sequence.Runes[1] != 0xFE0F {
		t.Fatalf("sequence = %U, want U+2764 U+FE0F", emoji.Sequence.Runes)
	}
}

func TestMeasureStringUsesShapedAdvance(t *testing.T) {
	dc := NewContext(100, 100)
	if err := dc.LoadFontFace("../../assets/fonts/NotoSans-Regular.ttf", 24); err != nil {
		t.Fatal(err)
	}
	if err := dc.LoadScriptFont(ScriptBengali, "../../assets/fonts/NotoSansBengali-Regular.ttf", 24); err != nil {
		t.Fatal(err)
	}

	text := "Emoji-ও automatic detect হয়!"
	want := dc.textShaper.ShapeText(text).Width
	got, _ := dc.MeasureString(text)
	if math.Abs(got-want) > 0.01 {
		t.Fatalf("MeasureString = %.2f, shaped width = %.2f", got, want)
	}
}

func TestEmojiDoesNotPaintBlackBox(t *testing.T) {
	dc := NewContext(64, 64)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	if err := dc.LoadFontFace("../../assets/fonts/NotoSans-Regular.ttf", 28); err != nil {
		t.Fatal(err)
	}

	dc.SetRGB(0, 0, 0)
	dc.DrawString("🎉", 10, 40)

	top := int(40 - dc.fontHeight*0.85)
	r, g, b, a := dc.Image().At(10, top).RGBA()
	if r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
		t.Fatalf("emoji background pixel = rgba(%d,%d,%d,%d), want opaque white", r>>8, g>>8, b>>8, a>>8)
	}
}
