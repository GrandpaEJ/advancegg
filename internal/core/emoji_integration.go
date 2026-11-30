package core

import (
	"image"
	"image/draw"

	"golang.org/x/image/font"
)

// TextSegment represents a segment of text (either regular text or emoji)
type TextSegment struct {
	Text     string
	IsEmoji  bool
	Sequence EmojiSequence
	Width    float64
}

// splitTextAndEmoji splits text into alternating text and emoji segments.
func (er *EmojiRenderer) splitTextAndEmoji(text string) []TextSegment {
	var segments []TextSegment
	runes := []rune(text)
	i := 0

	for i < len(runes) {
		if IsEmoji(runes[i]) {
			sequence := er.extractEmojiSequence(runes, i)
			segments = append(segments, TextSegment{
				Text:     sequence.Text,
				IsEmoji:  true,
				Sequence: sequence,
			})
			i += len(sequence.Runes)
		} else {
			start := i
			for i < len(runes) && !IsEmoji(runes[i]) {
				i++
			}
			segments = append(segments, TextSegment{
				Text:    string(runes[start:i]),
				IsEmoji: false,
			})
		}
	}

	return segments
}

// containsEmoji reports whether text contains at least one emoji rune.
func containsEmoji(text string) bool {
	for _, r := range text {
		if IsEmoji(r) {
			return true
		}
	}
	return false
}

// textAdvance returns the shaped advance width of text. Shaping is required
// for complex scripts and for emoji-adjacent text positioning; freetype
// metrics are used only as a fallback.
func (dc *Context) textAdvance(text string) float64 {
	if dc.textShaper != nil && dc.textShaper.HasFont() {
		return dc.textShaper.ShapeText(text).Width
	}

	d := &font.Drawer{Face: dc.fontFace}
	return float64(d.MeasureString(text) >> 6)
}

// measureEmojiWidth calculates the width of an emoji at a given size
func measureEmojiWidth(sequence EmojiSequence, size float64) float64 {
	// Emoji width is typically equal to its height (square aspect ratio)
	return size
}

// alignEmojiBaseline aligns emoji image to text baseline
func alignEmojiBaseline(emojiImg *image.RGBA, textBaseline, emojiSize float64) (offsetX, offsetY float64) {
	// Emoji should be centered vertically around the text baseline
	// Typically emoji sits slightly above baseline
	offsetX = 0
	offsetY = -emojiSize * 0.85 // Adjust so emoji aligns with text
	return
}

// measureMixedString measures string width including emojis
func (dc *Context) measureMixedString(text string, emojiSize float64) (width, height float64) {
	renderer := dc.GetEmojiRenderer()
	segments := renderer.splitTextAndEmoji(text)
	totalWidth := 0.0
	maxHeight := dc.fontHeight

	for _, seg := range segments {
		if seg.IsEmoji {
			w := measureEmojiWidth(seg.Sequence, emojiSize)
			totalWidth += w
			if emojiSize > maxHeight {
				maxHeight = emojiSize
			}
		} else {
			totalWidth += dc.textAdvance(seg.Text)
		}
	}

	return totalWidth, maxHeight
}

// drawMixedString draws text with emoji support
func (dc *Context) drawMixedString(dst *image.RGBA, text string, x, y float64) {
	if !dc.enableAutoEmoji {
		// Fall back to regular text rendering
		dc.drawString(dst, text, x, y)
		return
	}

	renderer := dc.GetEmojiRenderer()
	segments := renderer.splitTextAndEmoji(text)
	currentX := x
	emojiSize := dc.fontHeight // Use font height as emoji size

	for _, seg := range segments {
		if seg.IsEmoji {
			// Render emoji
			emojiImg := renderer.RenderEmoji(seg.Sequence, emojiSize)
			if emojiImg != nil {
				_, offsetY := alignEmojiBaseline(emojiImg, y, emojiSize)
				dc.drawImageAt(dst, emojiImg, int(currentX), int(y+offsetY))
			}
			currentX += measureEmojiWidth(seg.Sequence, emojiSize)
		} else {
			// Render text
			dc.drawString(dst, seg.Text, currentX, y)
			// Advance by the shaped width so complex scripts and emoji stay aligned.
			currentX += dc.textAdvance(seg.Text)
		}
	}
}

// drawImageAt draws an image at a specific position, compositing alpha instead
// of overwriting the destination. Overwriting would turn transparent emoji
// pixels into black squares.
func (dc *Context) drawImageAt(dst *image.RGBA, src image.Image, x, y int) {
	bounds := src.Bounds()
	rect := image.Rect(x, y, x+bounds.Dx(), y+bounds.Dy())
	draw.Draw(dst, rect, src, bounds.Min, draw.Over)
}
