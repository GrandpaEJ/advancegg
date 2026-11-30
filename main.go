// Package advancegg provides a simple API for rendering 2D graphics in pure Go.
// This is the main entry point that re-exports all functionality from internal/core.
package advancegg

// Re-export all public types and functions from the core package
import (
	"github.com/GrandpaEJ/advancegg/internal/advance"
	"github.com/GrandpaEJ/advancegg/internal/core"
)

// Context represents a 2D graphics context
type Context = core.Context

// Point represents a 2D point
type Point = core.Point

// Matrix represents a 2D transformation matrix
type Matrix = core.Matrix

// Path2D represents a 2D path that can be reused and manipulated
type Path2D = core.Path2D

// Color space types
type Color = core.Color
type CMYK = core.CMYK
type HSV = core.HSV
type HSL = core.HSL
type LAB = core.LAB
type XYZ = core.XYZ

// ImageData type for pixel manipulation
type ImageData = core.ImageData

// TextMetrics type for advanced text measurement
type TextMetrics = core.TextMetrics

// Pattern interface for fill and stroke patterns
type Pattern = core.Pattern

// Gradient interface for gradient patterns
type Gradient = core.Gradient

// Line cap styles
type LineCap = core.LineCap

const (
	LineCapRound  = core.LineCapRound
	LineCapButt   = core.LineCapButt
	LineCapSquare = core.LineCapSquare
)

// Line join styles
type LineJoin = core.LineJoin

const (
	LineJoinRound = core.LineJoinRound
	LineJoinBevel = core.LineJoinBevel
)

// Fill rules
type FillRule = core.FillRule

const (
	FillRuleWinding = core.FillRuleWinding
	FillRuleEvenOdd = core.FillRuleEvenOdd
)

// Alignment options
type Align = core.Align

const (
	AlignLeft   = core.AlignLeft
	AlignCenter = core.AlignCenter
	AlignRight  = core.AlignRight
)

// Repeat operations for patterns
type RepeatOp = core.RepeatOp

const (
	RepeatBoth = core.RepeatBoth
	RepeatX    = core.RepeatX
	RepeatY    = core.RepeatY
	RepeatNone = core.RepeatNone
)

// Context creation functions
var (
	NewContext         = core.NewContext
	NewContextForImage = core.NewContextForImage
	NewContextForRGBA  = core.NewContextForRGBA

	// New image creation functions (Pillow-style)
	CreateNew            = core.CreateNew
	CreateNewRGBA        = core.CreateNewRGBA
	CreateNewRGB         = core.CreateNewRGB
	CreateNewGrayscale   = core.CreateNewGrayscale
	CreateNewTransparent = core.CreateNewTransparent
)

// Path2D creation functions
var (
	NewPath2D         = core.NewPath2D
	NewPath2DFromPath = core.NewPath2DFromPath
)

// Pattern creation functions
var (
	NewSolidPattern   = core.NewSolidPattern
	NewLinearGradient = core.NewLinearGradient
	NewRadialGradient = core.NewRadialGradient
	NewConicGradient  = core.NewConicGradient
	NewSurfacePattern = core.NewSurfacePattern
)

// Utility functions
var (
	Radians      = core.Radians
	Degrees      = core.Degrees
	ColorFromHex = core.ColorFromHex
	LoadImage    = core.LoadImage
	LoadPNG      = core.LoadPNG
	LoadJPG      = core.LoadJPG
	LoadGIF      = core.LoadGIF
	LoadBMP      = core.LoadBMP
	LoadTIFF     = core.LoadTIFF
	LoadWebP     = core.LoadWebP
	SavePNG      = core.SavePNG
	SaveJPEG     = core.SaveJPEG
	SaveGIF      = core.SaveGIF
	SaveBMP      = core.SaveBMP
	SaveTIFF     = core.SaveTIFF
)

// Font loading functions
var (
	LoadFontFace             = core.LoadFontFace
	LoadTTFFace              = core.LoadTTFFace
	LoadOTFFace              = core.LoadOTFFace
	ParseFontFace            = core.ParseFontFace
	ParseFontFaceWithOptions = core.ParseFontFaceWithOptions
	GetFontFormat            = core.GetFontFormat
)

// Bezier curve functions
var (
	QuadraticBezier = core.QuadraticBezier
	CubicBezier     = core.CubicBezier
)

// Matrix functions
var (
	Identity  = core.Identity
	Translate = core.Translate
	Scale     = core.Scale
	Rotate    = core.Rotate
	Shear     = core.Shear
)

// Image resizing functions
// Also export algorithms/types for users
type ResizeAlgorithm = core.ResizeAlgorithm

const (
	ResizeNearestNeighbor = core.ResizeNearestNeighbor
	ResizeBilinear        = core.ResizeBilinear
	ResizeBicubic         = core.ResizeBicubic
	ResizeLanczos         = core.ResizeLanczos
)

var (
	ResizeImage              = core.ResizeImage
	ResizeImageFit           = core.ResizeImageFit
	ResizeImageFill          = core.ResizeImageFill
	ResizeImageWithAlgorithm = core.ResizeImageWithAlgorithm
	ScaleImage               = core.ScaleImage
)

// Image filter functions
var (
	Grayscale     = core.Grayscale
	Invert        = core.Invert
	Sepia         = core.Sepia
	Brightness    = core.Brightness
	Contrast      = core.Contrast
	Blur          = core.Blur
	Sharpen       = core.Sharpen
	Threshold     = core.Threshold
	Pixelate      = core.Pixelate
	Noise         = core.Noise
	EdgeDetection = core.EdgeDetection
	Emboss        = core.Emboss
	Posterize     = core.Posterize
	Vignette      = core.Vignette
)

// Color space functions
var (
	NewColor            = core.NewColor
	NewColorFromRGBA255 = core.NewColorFromRGBA255
)

// ImageData functions
var (
	NewImageData          = core.NewImageData
	NewImageDataFromImage = core.NewImageDataFromImage
)

// Layer system exports
type Layer = core.Layer
type LayerManager = core.LayerManager
type BlendMode = core.BlendMode

const (
	BlendModeNormal     = core.BlendModeNormal
	BlendModeMultiply   = core.BlendModeMultiply
	BlendModeScreen     = core.BlendModeScreen
	BlendModeOverlay    = core.BlendModeOverlay
	BlendModeSoftLight  = core.BlendModeSoftLight
	BlendModeHardLight  = core.BlendModeHardLight
	BlendModeColorDodge = core.BlendModeColorDodge
	BlendModeColorBurn  = core.BlendModeColorBurn
	BlendModeDarken     = core.BlendModeDarken
	BlendModeLighten    = core.BlendModeLighten
	BlendModeDifference = core.BlendModeDifference
	BlendModeExclusion  = core.BlendModeExclusion
	BlendModeHue        = core.BlendModeHue
	BlendModeSaturation = core.BlendModeSaturation
	BlendModeColor      = core.BlendModeColor
	BlendModeLuminosity = core.BlendModeLuminosity

	// Porter-Duff
	BlendModeClear   = core.BlendModeClear
	BlendModeSource  = core.BlendModeSource
	BlendModeDest    = core.BlendModeDest
	BlendModeSrcOver = core.BlendModeSrcOver
	BlendModeDstOver = core.BlendModeDstOver
	BlendModeSrcIn   = core.BlendModeSrcIn
	BlendModeDstIn   = core.BlendModeDstIn
	BlendModeSrcOut  = core.BlendModeSrcOut
	BlendModeDstOut  = core.BlendModeDstOut
	BlendModeSrcAtop = core.BlendModeSrcAtop
	BlendModeDstAtop = core.BlendModeDstAtop
	BlendModeXor     = core.BlendModeXor
	BlendModeAdd     = core.BlendModeAdd
)

var (
	NewLayerManager = core.NewLayerManager
)

// Non-destructive editing exports
type EditOperation = core.EditOperation
type EditStack = core.EditStack
type BrightnessOperation = core.BrightnessOperation
type ContrastOperation = core.ContrastOperation
type BlurOperation = core.BlurOperation
type CropOperation = core.CropOperation

var (
	NewEditStack = core.NewEditStack
)

// Batch operation exports
type Batch = core.Batch
type BatchOperation = core.BatchOperation
type BatchOpType = core.BatchOpType

const (
	BatchOpCircle    = core.BatchOpCircle
	BatchOpRectangle = core.BatchOpRectangle
	BatchOpLine      = core.BatchOpLine
	BatchOpText      = core.BatchOpText
	BatchOpImage     = core.BatchOpImage
	BatchOpPath      = core.BatchOpPath
)

type BatchCircle = core.BatchCircle
type BatchRectangle = core.BatchRectangle
type BatchLine = core.BatchLine
type BatchText = core.BatchText
type BatchImage = core.BatchImage

var (
	NewBatch = core.NewBatch
)

// Guides and alignment exports
type Guide = core.Guide
type GuideManager = core.GuideManager
type GuideType = core.GuideType
type GuideOrientation = core.GuideOrientation
type AlignmentTarget = core.AlignmentTarget
type Margins = core.Margins

const (
	GuideTypeManual   = core.GuideTypeManual
	GuideTypeGrid     = core.GuideTypeGrid
	GuideTypeCenter   = core.GuideTypeCenter
	GuideTypeBaseline = core.GuideTypeBaseline
	GuideTypeMargin   = core.GuideTypeMargin

	GuideHorizontal = core.GuideHorizontal
	GuideVertical   = core.GuideVertical
)

var (
	NewGuideManager = core.NewGuideManager

	// Alignment functions
	AlignTargetsLeft             = core.AlignTargetsLeft
	AlignTargetsRight            = core.AlignTargetsRight
	AlignTargetsTop              = core.AlignTargetsTop
	AlignTargetsBottom           = core.AlignTargetsBottom
	AlignTargetsCenterHorizontal = core.AlignTargetsCenterHorizontal
	AlignTargetsCenterVertical   = core.AlignTargetsCenterVertical
	DistributeHorizontally       = core.DistributeHorizontally
	DistributeVertically         = core.DistributeVertically
)

// Unicode shaping exports
type TextShaper = core.TextShaper
type ShapedText = core.ShapedText
type ShapedGlyph = core.ShapedGlyph
type TextDirection = core.TextDirection
type ScriptType = core.ScriptType

const (
	TextDirectionLTR = core.TextDirectionLTR
	TextDirectionRTL = core.TextDirectionRTL
	TextDirectionTTB = core.TextDirectionTTB
	TextDirectionBTT = core.TextDirectionBTT

	ScriptLatin      = core.ScriptLatin
	ScriptArabic     = core.ScriptArabic
	ScriptHebrew     = core.ScriptHebrew
	ScriptDevanagari = core.ScriptDevanagari
	ScriptThai       = core.ScriptThai
	ScriptChinese    = core.ScriptChinese
	ScriptJapanese   = core.ScriptJapanese
	ScriptKorean     = core.ScriptKorean
	ScriptCyrillic   = core.ScriptCyrillic
	ScriptGreek      = core.ScriptGreek
	ScriptBengali    = core.ScriptBengali
)

var (
	NewTextShaper = core.NewTextShaper
)

// Emoji rendering exports
type EmojiRenderer = core.EmojiRenderer
type EmojiInfo = core.EmojiInfo
type EmojiSequence = core.EmojiSequence

var (
	NewEmojiRenderer = core.NewEmojiRenderer
	IsEmoji          = core.IsEmoji
)

// ICC Color Profile exports
type ICCProfile = core.ICCProfile
type ColorConverter = core.ColorConverter
type XYZColor = core.XYZColor
type RenderingIntent = core.RenderingIntent
type DeviceClass = core.DeviceClass
type ColorSpace = core.ColorSpace

const (
	IntentPerceptual           = core.IntentPerceptual
	IntentRelativeColorimetric = core.IntentRelativeColorimetric
	IntentSaturation           = core.IntentSaturation
	IntentAbsoluteColorimetric = core.IntentAbsoluteColorimetric

	DeviceClassInput      = core.DeviceClassInput
	DeviceClassDisplay    = core.DeviceClassDisplay
	DeviceClassOutput     = core.DeviceClassOutput
	DeviceClassLink       = core.DeviceClassLink
	DeviceClassAbstract   = core.DeviceClassAbstract
	DeviceClassNamedColor = core.DeviceClassNamedColor

	ColorSpaceXYZ  = core.ColorSpaceXYZ
	ColorSpaceLab  = core.ColorSpaceLab
	ColorSpaceRGB  = core.ColorSpaceRGB
	ColorSpaceCMYK = core.ColorSpaceCMYK
	ColorSpaceGray = core.ColorSpaceGray
)

var (
	NewICCProfile         = core.NewICCProfile
	LoadICCProfile        = core.LoadICCProfile
	NewColorConverter     = core.NewColorConverter
	CreateSRGBProfile     = core.CreateSRGBProfile
	CreateAdobeRGBProfile = core.CreateAdobeRGBProfile
)

// Simple Text-on-Path exports
type SimpleTextOnPath = advance.SimpleTextOnPath
type SimpleTextAlignment = advance.SimpleTextAlignment

const (
	SimpleAlignStart  = advance.SimpleAlignStart
	SimpleAlignCenter = advance.SimpleAlignCenter
	SimpleAlignEnd    = advance.SimpleAlignEnd
)

var (
	NewSimpleTextOnPath      = advance.NewSimpleTextOnPath
	CreateSimpleCircularPath = advance.CreateSimpleCircularPath
	CreateSimpleWavePath     = advance.CreateSimpleWavePath
	CreateSimpleSpiralPath   = advance.CreateSimpleSpiralPath
	DrawTextOnCircle         = advance.DrawTextOnCircle
	DrawTextOnWave           = advance.DrawTextOnWave
	DrawTextOnSpiral         = advance.DrawTextOnSpiral
	DrawTextOnArc            = advance.DrawTextOnArc
	DrawTextOnBezier         = advance.DrawTextOnBezier
)

// Advanced Stroke exports
type StrokeStyle = core.StrokeStyle
type StrokeLineCap = core.StrokeLineCap
type StrokeLineJoin = core.StrokeLineJoin
type StrokeGradient = core.StrokeGradient
type StrokeGradientType = core.StrokeGradientType
type StrokeGradientStop = core.StrokeGradientStop
type StrokeTaper = core.StrokeTaper
type StrokeTaperType = core.StrokeTaperType

const (
	StrokeLineCapButt   = core.StrokeLineCapButt
	StrokeLineCapRound  = core.StrokeLineCapRound
	StrokeLineCapSquare = core.StrokeLineCapSquare

	StrokeLineJoinMiter = core.StrokeLineJoinMiter
	StrokeLineJoinRound = core.StrokeLineJoinRound
	StrokeLineJoinBevel = core.StrokeLineJoinBevel

	StrokeGradientLinear = core.StrokeGradientLinear
	StrokeGradientRadial = core.StrokeGradientRadial
	StrokeGradientConic  = core.StrokeGradientConic

	StrokeTaperLinear      = core.StrokeTaperLinear
	StrokeTaperExponential = core.StrokeTaperExponential
	StrokeTaperSinusoidal  = core.StrokeTaperSinusoidal
)

var (
	NewStrokeStyle       = core.NewStrokeStyle
	CreateDashedStroke   = core.CreateDashedStroke
	CreateGradientStroke = core.CreateGradientStroke
	CreateTaperedStroke  = core.CreateTaperedStroke
)

// Advanced Pattern exports from internal/advance
type AdvancedPattern = advance.Pattern
type LinearGradientPattern = advance.LinearGradientPattern
type RadialGradientPattern = advance.RadialGradientPattern
type CheckerboardPattern = advance.CheckerboardPattern
type StripePattern = advance.StripePattern
type PolkaDotPattern = advance.PolkaDotPattern
type NoisePattern = advance.NoisePattern
type WavePattern = advance.WavePattern
type AdvancedColorStop = advance.ColorStop
type TransformablePattern = advance.TransformablePattern
type PatternTransform = advance.PatternTransform

var (
	CreateLinearGradientPattern = advance.CreateLinearGradient
	CreateRadialGradientPattern = advance.CreateRadialGradient
	CreateCheckerboard          = advance.CreateCheckerboard
	CreateStripes               = advance.CreateStripes
	CreatePolkaDots             = advance.CreatePolkaDots
	PatternFill                 = advance.PatternFill
	NewTransformablePattern     = advance.NewTransformablePattern
	NewPatternTransform         = advance.NewPatternTransform
	WithTranslation             = advance.WithTranslation
	WithScale                   = advance.WithScale
	WithRotation                = advance.WithRotation
)

// CSS Filter exports from internal/advance
type CSSFilter = advance.CSSFilter
type FilterChain = advance.FilterChain
type BrightnessFilter = advance.BrightnessFilter
type ContrastFilter = advance.ContrastFilter
type SaturateFilter = advance.SaturateFilter
type HueRotateFilter = advance.HueRotateFilter
type InvertFilter = advance.InvertFilter
type OpacityFilter = advance.OpacityFilter
type BlurFilter = advance.BlurFilter
type SepiaFilter = advance.SepiaFilter

var (
	NewFilterChain = advance.NewFilterChain
	Instagram      = advance.Instagram
	Vintage        = advance.Vintage
	Dramatic       = advance.Dramatic
	BlackAndWhite  = advance.BlackAndWhite
	Warm           = advance.Warm
	Cool           = advance.Cool
)

// DOM-style Object Model exports
type Element = core.Element
type Shape = core.Shape
type Document = core.Document
type Style = core.Style
type RectShape = core.RectShape
type CircleShape = core.CircleShape
type LineShape = core.LineShape
type PathShape = core.PathShape
type TextShape = core.TextShape

var (
	NewDocument  = core.NewDocument
	NewElement   = core.NewElement
	CreateRect   = core.CreateRect
	CreateCircle = core.CreateCircle
	CreateLine   = core.CreateLine
	CreateText   = core.CreateText
)

// Hit Testing exports
type HitTestable = core.HitTestable
type HitTestManager = core.HitTestManager
type HitTestRect = core.HitTestRect
type HitTestCircle = core.HitTestCircle
type HitTestEllipse = core.HitTestEllipse
type HitTestPolygon = core.HitTestPolygon
type HitTestLine = core.HitTestLine
type HitTestPath = core.HitTestPath

var (
	NewHitTestManager    = core.NewHitTestManager
	CreateHitTestRect    = core.CreateHitTestRect
	CreateHitTestCircle  = core.CreateHitTestCircle
	CreateHitTestEllipse = core.CreateHitTestEllipse
	CreateHitTestPolygon = core.CreateHitTestPolygon
	CreateHitTestLine    = core.CreateHitTestLine
	CreateHitTestPath    = core.CreateHitTestPath
)

// Animation exports
type Animator = core.Animator
type AnimationFrame = core.AnimationFrame
type AnimationSequence = core.AnimationSequence
type AnimationStep = core.AnimationStep
type EasingFunc = core.EasingFunc

var (
	NewAnimator          = core.NewAnimator
	NewAnimationSequence = core.NewAnimationSequence
	AnimateProperty      = core.AnimateProperty
	AnimateColor         = core.AnimateColor
	AnimatePoint         = core.AnimatePoint

	// Easing functions
	EaseLinear     = core.EaseLinear
	EaseIn         = core.EaseIn
	EaseOut        = core.EaseOut
	EaseInOut      = core.EaseInOut
	EaseInCubic    = core.EaseInCubic
	EaseOutCubic   = core.EaseOutCubic
	EaseInOutCubic = core.EaseInOutCubic
	EaseBounce     = core.EaseBounce
	EaseElastic    = core.EaseElastic

	// Predefined animations
	FadeIn     = core.FadeIn
	FadeOut    = core.FadeOut
	SlideIn    = core.SlideIn
	AnimScale  = core.AnimScale
	AnimRotate = core.AnimRotate
	Pulse      = core.Pulse
)
