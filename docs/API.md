# AdvanceGG API Reference

Import path:

```go
import advancegg "github.com/GrandpaEJ/advancegg"
```

All public types below are re-exported from the top-level `advancegg` package.
The `internal/` packages are implementation details and cannot be imported by
users.

## Context Creation

```go
// Create a transparent canvas.
dc := advancegg.NewContext(width, height)

// Wrap an existing image.
dc := advancegg.NewContextForImage(img)
dc := advancegg.NewContextForRGBA(rgba)

// Pillow-style constructors.
dc = advancegg.CreateNew(width, height, backgroundColor)
dc = advancegg.CreateNewRGBA(width, height, r, g, b, a) // uint8 values
dc = advancegg.CreateNewRGB(width, height, r, g, b)     // uint8 values
dc = advancegg.CreateNewGrayscale(width, height, gray)  // uint8 value
dc = advancegg.CreateNewTransparent(width, height)
```

There is no separate DPI constructor. DPI is a font-rendering option; see
[Fonts](#fonts).

## Drawing

### Basic Shapes

```go
dc.DrawPoint(x, y, radius)
dc.DrawLine(x1, y1, x2, y2)
dc.DrawRectangle(x, y, width, height)
dc.DrawRoundedRectangle(x, y, width, height, radius)
dc.DrawCircle(x, y, radius)
dc.DrawEllipse(x, y, radiusX, radiusY)
dc.DrawArc(x, y, radius, startAngle, endAngle)
dc.DrawEllipticalArc(x, y, radiusX, radiusY, startAngle, endAngle)
dc.DrawPolygon(x, y, radius, sides)
dc.DrawRegularPolygon(sides, x, y, radius, rotation)
dc.DrawStar(x, y, outerRadius, innerRadius, points)
dc.DrawPieSlice(x, y, radius, startAngle, endAngle)
dc.DrawDonut(x, y, outerRadius, innerRadius)
```

All of these append to the current path. Call `Fill()` or `Stroke()` to render.

### Paths

```go
dc.MoveTo(x, y)
dc.LineTo(x, y)
dc.QuadraticTo(controlX, controlY, x, y)
dc.CubicTo(controlX1, controlY1, controlX2, controlY2, x, y)
dc.ClosePath()
dc.NewSubPath()
dc.ClearPath()

// Current point of the path, and whether one exists.
point, ok := dc.GetCurrentPoint()
```

### Path2D

`Path2D` is a reusable path object:

```go
path := advancegg.NewPath2D()
path.Rect(10, 10, 100, 50)
path.MoveTo(0, 0)
path.LineTo(100, 100)
path.QuadraticCurveTo(150, 0, 200, 100)
path.BezierCurveTo(210, 20, 260, 20, 280, 100)
path.Arc(100, 100, 50, 0, math.Pi, false)
path.ArcTo(x1, y1, x2, y2, radius)
path.Ellipse(x, y, radiusX, radiusY, rotation, startAngle, endAngle, counterclockwise)
path.ClosePath()
path.AddPath(other)

dc.DrawPath2D(path)
dc.FillPath2D(path)
dc.StrokePath2D(path)
dc.ClipPath2D(path)
inside := dc.IsPointInPath2D(path, x, y)
```

### Fill and Stroke

```go
dc.Fill()
dc.FillPreserve() // keep the path after filling
dc.Stroke()
dc.StrokePreserve() // keep the path after stroking

// Fill and stroke the same path: preserve after the first operation.
dc.FillPreserve()
dc.Stroke()
```

## Colors

### Color Setting

```go
// Float values in the 0..1 range.
dc.SetRGB(r, g, b)
dc.SetRGBA(r, g, b, a)

// Integer values in the 0..255 range.
dc.SetRGB255(r, g, b)
dc.SetRGBA255(r, g, b, a)

// Hex string: "#f00", "#ff0000", or "#ff000080".
dc.SetHexColor("#ff5733")

// Any image/color value.
dc.SetColor(color.RGBA{R: 255, A: 255})

// Professional color spaces.
dc.SetCMYK(c, m, y, k)
dc.SetHSV(h, s, v)
dc.SetHSL(h, s, l)
dc.SetLAB(l, a, b)
```

### Color Helpers

```go
c := advancegg.ColorFromHex("#667eea")   // color.RGBA
c = advancegg.ColorFromHex("#ff000080")  // alpha included

c = advancegg.NewColor(r, g, b, a)             // float 0..1
c = advancegg.NewColorFromRGBA255(r, g, b, a)  // uint8 0..255
```

### Gradients and Patterns

Gradients are context-independent constructors, not `Context` methods:

```go
gradient := advancegg.NewLinearGradient(x0, y0, x1, y1)
gradient.AddColorStop(0, advancegg.ColorFromHex("#667eea"))
gradient.AddColorStop(1, advancegg.ColorFromHex("#764ba2"))
dc.SetFillStyle(gradient)

radial := advancegg.NewRadialGradient(x0, y0, r0, x1, y1, r1)
radial.AddColorStop(0, color.White)
radial.AddColorStop(1, color.Black)
dc.SetFillStyle(radial)

conic := advancegg.NewConicGradient(centerX, centerY, degrees)

solid := advancegg.NewSolidPattern(color.RGBA{R: 255, A: 255})
texture := advancegg.NewSurfacePattern(img, advancegg.RepeatBoth)
```

Use `dc.SetStrokeStyle(...)` for stroked gradients and patterns.

### Line Styles

```go
dc.SetLineWidth(width)
dc.SetLineCap(advancegg.LineCapRound)  // LineCapButt, LineCapRound, LineCapSquare
dc.SetLineJoin(advancegg.LineJoinRound) // LineJoinRound, LineJoinBevel

dc.SetDash(5, 5, 2, 5) // variadic dash pattern
dc.SetDashOffset(offset)
```

`LineJoinMiter` is not implemented by the underlying rasterizer; use round or
bevel joins. Advanced stroke styles (gradient, dashed, tapered) are available
through `advancegg.NewStrokeStyle`, `advancegg.CreateDashedStroke`,
`advancegg.CreateGradientStroke`, and `advancegg.CreateTaperedStroke`.

## Text

### Drawing Text

```go
dc.DrawString("Hello", x, y)
dc.DrawStringAnchored("Centered", x, y, 0.5, 0.5)

dc.DrawStringWrapped(
    "Long text...",
    x, y,
    0.5, 0.5,          // anchor
    maxWidth,
    1.5,               // line spacing
    advancegg.AlignCenter,
)

dc.DrawTextBox("Text", x, y, width, height, advancegg.AlignLeft)
dc.DrawTextBoxAnchored("Text", x, y, ax, ay, width, height, advancegg.AlignCenter)
dc.DrawAlignedText("Text", x, y, width, advancegg.AlignRight, advancegg.AlignCenter)
```

### Fonts

```go
// Load a TTF or OTF file. Re-load with a different size to change size.
err := dc.LoadFontFace("font.ttf", 24)
err = dc.LoadTTFFace("font.ttf", 24)
err = dc.LoadOTFFace("font.otf", 24)
err = dc.LoadFontFaceFromBytes(fontData, 24)

// Custom truetype options, including DPI and hinting.
err = dc.LoadFontFaceWithOptions("font.ttf", &truetype.Options{
    Size: 24,
    DPI:  144,
})

// Reuse a font.Face directly.
dc.SetFontFace(face)

// Per-script fonts for mixed-script text.
err = dc.LoadScriptFont(advancegg.ScriptBengali, "NotoSansBengali-Regular.ttf", 24)
```

Package-level helpers:

```go
face, err := advancegg.LoadFontFace("font.ttf", 24)
face, err = advancegg.LoadTTFFace("font.ttf", 24)
face, err = advancegg.LoadOTFFace("font.otf", 24)
face, err = advancegg.ParseFontFace(fontData, 24)
face, err = advancegg.ParseFontFaceWithOptions(fontData, options)
format, err := advancegg.GetFontFormat("font.ttf")
```

### Measurement and Wrapping

```go
width, height := dc.MeasureString("text")
metrics := dc.MeasureTextMetrics("text")

lines := dc.WordWrap("long text", maxWidth)
width, height = dc.MeasureMultilineString(strings.Join(lines, "\n"), lineSpacing)

ascent, descent, lineGap := dc.GetFontMetrics()
w := dc.GetTextWidth("text")
h := dc.GetTextHeight("text")
lh := dc.GetLineHeight()
baseline := dc.GetBaseline()
```

### Emoji and Unicode

```go
dc.SetEnableAutoEmoji(true)  // default behavior for DrawString
dc.SetEmojiSize(32)

renderer := dc.GetEmojiRenderer()
err := renderer.LoadEmojiFont("NotoColorEmoji.ttf")

dc.DrawString("Hello 👋 World 🌍", x, y)
dc.DrawStringWithEmoji("Hello 👋", x, y)
```

Script shaping is handled automatically for supported scripts. Constants
include `ScriptLatin`, `ScriptArabic`, `ScriptHebrew`, `ScriptDevanagari`,
`ScriptThai`, `ScriptChinese`, `ScriptJapanese`, `ScriptKorean`,
`ScriptCyrillic`, `ScriptGreek`, and `ScriptBengali`. Direction constants:
`TextDirectionLTR`, `TextDirectionRTL`, `TextDirectionTTB`, `TextDirectionBTT`.

### Text on Path

```go
advancegg.DrawTextOnCircle(dc, "Circular", centerX, centerY, radius)
advancegg.DrawTextOnWave(dc, "Wave", startX, startY, endX, amplitude, frequency)
advancegg.DrawTextOnSpiral(dc, "Spiral", centerX, centerY, startRadius, endRadius, turns)
advancegg.DrawTextOnArc(dc, "Arc", centerX, centerY, radius, startAngle, endAngle)
advancegg.DrawTextOnBezier(dc, "Bezier", startX, startY, controlX, controlY, endX, endY)
```

## Transformations

```go
dc.Translate(dx, dy)
dc.Scale(sx, sy)
dc.ScaleAbout(sx, sy, aboutX, aboutY)
dc.Rotate(radians)
dc.RotateAbout(radians, aboutX, aboutY)
dc.Shear(shx, shy)
dc.ShearAbout(shx, shy, aboutX, aboutY)

tx, ty := dc.TransformPoint(x, y)
dc.InvertY()

// State stack.
dc.Push()
dc.Translate(100, 100)
dc.Rotate(math.Pi / 4)
dc.Pop()
```

Matrix helpers are package-level values: `advancegg.Identity`,
`advancegg.Translate`, `advancegg.Scale`, `advancegg.Rotate`,
`advancegg.Shear`. A `Matrix` has `Multiply`, `TransformPoint`, and
`TransformVector` methods.

## Images and Pixels

```go
img, err := advancegg.LoadImage("image.png")
img, err = advancegg.LoadPNG("image.png")

dc.DrawImage(img, x, y)                  // x, y are ints
dc.DrawImageAnchored(img, x, y, 0.5, 0.5)
current := dc.Image()

// ImageData is a pixel buffer.
data := dc.GetImageData()
region := dc.GetImageDataRegion(x, y, width, height)
dc.PutImageData(data)
dc.PutImageDataAt(region, x, y)
data = dc.CreateImageData(width, height)

pixel := data.GetPixel(x, y)
data.SetPixel(x, y, r, g, b, a)
data.FillRect(x, y, width, height, r, g, b, a)
data = data.Resize(width, height)
data.FlipHorizontal()
data.FlipVertical()
data.Rotate90()
data.ApplyKernel(kernel)
```

## Filters

Filters are functions over `image.Image`. Some return a `Filter` that must be
applied to an image; the rest are applied directly.

```go
// Direct filters.
out := advancegg.Grayscale(img)
out = advancegg.Invert(img)
out = advancegg.Sepia(img)
out = advancegg.Sharpen(img)
out = advancegg.EdgeDetection(img)
out = advancegg.Emboss(img)

// Parameterized filters.
out = advancegg.Brightness(1.2)(img)
out = advancegg.Contrast(1.1)(img)
out = advancegg.Blur(3)(img)
out = advancegg.Threshold(128)(img)
out = advancegg.Pixelate(8)(img)
out = advancegg.Noise(0.05)(img)
out = advancegg.Posterize(6)(img)
out = advancegg.Vignette(0.5)(img)

// Compose filters.
filtered := advancegg.Brightness(1.1)(img)
filtered = advancegg.Contrast(1.05)(filtered)
```

## Resizing

```go
out := advancegg.ResizeImage(img, width, height)
out = advancegg.ResizeImageFit(img, maxWidth, maxHeight)
out = advancegg.ResizeImageFill(img, width, height)
out = advancegg.ScaleImage(img, factor)

out = advancegg.ResizeImageWithAlgorithm(
    img, width, height, advancegg.ResizeLanczos,
)
```

Algorithms: `ResizeNearestNeighbor`, `ResizeBilinear`, `ResizeBicubic`,
`ResizeLanczos`. Note: bicubic and Lanczos currently fall back to bilinear.

## Clipping and Masks

```go
dc.DrawCircle(centerX, centerY, radius)
dc.Clip()

// Draw inside the clip.
dc.SetRGB(1, 0, 0)
dc.DrawRectangle(0, 0, width, height)
dc.Fill()

dc.ResetClip()
```

```go
// Build an alpha mask from a context.
maskCtx := advancegg.NewContext(width, height)
maskCtx.DrawCircle(centerX, centerY, radius)
maskCtx.Fill()
err := dc.SetMask(maskCtx.AsMask())

// Inspect or invert the mask.
mask := dc.AsMask()
dc.InvertMask()
```

## Layers

```go
dc.EnableLayers()
layer := dc.AddLayer("Background")
dc.SetActiveLayer(0)
dc.SetActiveLayerByName("Background")
active := dc.GetActiveLayer()
dc.CompositeToImage()
dc.DisableLayers()
```

Layer managers can also be used directly:

```go
lm := advancegg.NewLayerManager(width, height)
background := lm.AddLayer("Background")
lm.InsertLayer(0, "Overlay")
lm.MoveLayer(0, 1)
lm.RemoveLayer(1)
active = lm.GetActiveLayer()
composited := lm.Composite()
```

Blend modes include `BlendModeNormal`, `BlendModeMultiply`, `BlendModeScreen`,
`BlendModeOverlay`, `BlendModeSoftLight`, `BlendModeHardLight`,
`BlendModeColorDodge`, `BlendModeColorBurn`, `BlendModeDarken`,
`BlendModeLighten`, `BlendModeDifference`, `BlendModeExclusion`,
`BlendModeHue`, `BlendModeSaturation`, `BlendModeColor`, `BlendModeLuminosity`,
and the Porter-Duff modes (`BlendModeClear`, `BlendModeSource`, `BlendModeDest`,
`BlendModeSrcOver`, `BlendModeDstOver`, `BlendModeSrcIn`, `BlendModeDstIn`,
`BlendModeSrcOut`, `BlendModeDstOut`, `BlendModeSrcAtop`, `BlendModeDstAtop`,
`BlendModeXor`, `BlendModeAdd`).

## Batch Operations

```go
batch := advancegg.NewBatch()
batch.Add(advancegg.BatchCircle{
    X: x, Y: y, Radius: 10,
    Color: color.White, Fill: true,
})
batch.Execute(dc)
batch.Clear()

// Context shortcuts.
batch = dc.BeginBatch()
dc.BatchCircles(circles)
dc.BatchRectangles(rectangles)
dc.BatchLines(lines)
dc.BatchTexts(texts)
dc.BatchImages(images)
dc.ExecuteBatch(batch)
```

## Guides and Alignment

```go
dc.EnableGuides()
gm := dc.GetGuideManager()
guide := dc.AddGuide(position, advancegg.GuideHorizontal)
snappedX, snappedY := dc.SnapPoint(x, y)

gm = advancegg.NewGuideManager()
advancegg.AlignTargetsLeft(targets)
advancegg.AlignTargetsCenterHorizontal(targets)
advancegg.DistributeHorizontally(targets)
```

## DOM Object Model and Hit Testing

```go
doc := advancegg.NewDocument()
rect := advancegg.CreateRect(id, x, y, width, height)
doc.AddElement(rect)
doc.AddStyle(".card", advancegg.Style{Fill: color.White})
doc.ApplyStyles()
doc.Render(dc)

element := doc.GetElementByID("card")
elements := doc.GetElementsByClass("card")
```

```go
hit := advancegg.CreateHitTestCircle("ball", x, y, radius)
hitManager := advancegg.NewHitTestManager()
hitManager.AddObject(hit)
hits := hitManager.HitTest(x, y)
first := hitManager.HitTestFirst(x, y)
last := hitManager.HitTestLast(x, y)
```

Other hit-test shapes: `CreateHitTestRect`, `CreateHitTestEllipse`,
`CreateHitTestPolygon`, `CreateHitTestLine`, `CreateHitTestPath`.

## Animation

```go
animator := advancegg.NewAnimator(width, height, 30, 2*time.Second)
animator.AddFrame(frame)
err := animator.SaveGIF("output.gif")

// Easing functions map t in 0..1 to an eased value.
value := advancegg.AnimateProperty(0, 100, 0.5, advancegg.EaseInOut)
c := advancegg.AnimateColor(color.RGBA{A: 255}, color.RGBA{R: 255, G: 255, B: 255, A: 255}, 0.5, advancegg.EaseOut)
p := advancegg.AnimatePoint(start, end, 0.5, advancegg.EaseInOut)

// Sequence builder.
seq := advancegg.NewAnimationSequence()
seq.AddStep(500*time.Millisecond, func(t float64, ctx *advancegg.Context) {
    // draw the step using t
}, advancegg.EaseInOut)
animator = seq.Render(width, height, 30)

// Easing: EaseLinear, EaseIn, EaseOut, EaseInOut, EaseInCubic,
// EaseOutCubic, EaseInOutCubic, EaseBounce, EaseElastic.
```

Predefined animations: `FadeIn`, `FadeOut`, `SlideIn`, `AnimScale`,
`AnimRotate`, `Pulse`. GIF export is available through `dc.SaveGIF(...)`.

## ICC Color Management

```go
profile, err := advancegg.LoadICCProfile(iccData) // []byte
dc.SetColorProfile(profile)

converter := advancegg.NewColorConverter(sourceProfile, targetProfile)
dc.SetColorConverter(converter)

sRGB := advancegg.CreateSRGBProfile()
adobeRGB := advancegg.CreateAdobeRGBProfile()
```

## Export

```go
err := dc.SavePNG("output.png")
err = dc.SaveJPEG("output.jpg", 95) // quality 0..100
err = dc.SaveJPG("output.jpg", 95)
err = dc.SaveGIF("output.gif")
err = dc.SaveBMP("output.bmp")
err = dc.SaveTIFF("output.tiff")

var buf bytes.Buffer
err = dc.EncodePNG(&buf)
err = dc.EncodeJPG(&buf, &jpeg.Options{Quality: 95})
```

There is no PDF exporter.

Package-level save helpers are also available: `advancegg.SavePNG`,
`advancegg.SaveJPEG`, `advancegg.SaveGIF`, `advancegg.SaveBMP`,
`advancegg.SaveTIFF`.

## Constants

### Line Caps

```go
advancegg.LineCapButt
advancegg.LineCapRound
advancegg.LineCapSquare
```

### Line Joins

```go
advancegg.LineJoinRound
advancegg.LineJoinBevel
```

### Fill Rules

```go
advancegg.FillRuleWinding
advancegg.FillRuleEvenOdd
```

### Text Alignment

```go
advancegg.AlignLeft
advancegg.AlignCenter
advancegg.AlignRight

advancegg.SimpleAlignStart
advancegg.SimpleAlignCenter
advancegg.SimpleAlignEnd
```

### Repeat Modes

```go
advancegg.RepeatBoth
advancegg.RepeatX
advancegg.RepeatY
advancegg.RepeatNone
```

## Error Handling

Operations that touch the filesystem or parse input return errors:

```go
// Font loading.
if err := dc.LoadFontFace("font.ttf", 16); err != nil {
    log.Printf("failed to load font: %v", err)
}

// Image loading.
img, err := advancegg.LoadImage("image.png")
if err != nil {
    log.Printf("failed to load image: %v", err)
    return
}

// Saving.
if err := dc.SavePNG("output.png"); err != nil {
    log.Printf("failed to save PNG: %v", err)
}
```

Drawing, color, transform, clip, and layer calls do not return errors.

## Best Practices

### Performance

1. Reuse a `Context` when rendering multiple frames of the same size.
2. Batch many primitives with `BeginBatch` / `BatchCircles` instead of issuing
   one call at a time.
3. Pre-load fonts once at startup; re-loading a font per draw call is expensive.
4. Reuse `Path2D` objects for shapes that appear in multiple frames.
5. Choose PNG for graphics with sharp edges and JPEG for photographs.

### Memory

1. Drop references to large images when they are no longer needed.
2. Prefer `ResizeImageFit` / `ResizeImageFill` over manual scaling loops.
3. Avoid allocating a new context for every small drawing operation.

### Quality

1. Draw at the intended output resolution; AdvanceGG rasterizes with
   anti-aliasing but does not scale vector output after the fact.
2. Use `LoadFontFaceWithOptions` with a higher DPI when rendering for
   high-density output.
3. Keep line widths proportional to the output size.
