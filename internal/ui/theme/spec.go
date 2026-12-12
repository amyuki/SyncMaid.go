package theme

import "github.com/egoist/mygo/ui"

// ColorPalette defines all semantic colors used by SyncMaid UI controls.
type ColorPalette struct {
	Name string

	Canvas  ui.Color
	Surface ui.Color
	Subtle  ui.Color
	Hover   ui.Color
	Pressed ui.Color
	Inverse ui.Color

	BorderHairline ui.Color
	BorderStrong   ui.Color

	TextPrimary   ui.Color
	TextSecondary ui.Color
	TextMuted     ui.Color
	TextInverse   ui.Color

	BrandPrimary      ui.Color
	BrandPrimaryHover ui.Color
	BrandPrimaryPress ui.Color
	BrandPrimaryText  ui.Color
	Aqua              ui.Color
	AquaSoft          ui.Color
	AquaInk           ui.Color

	Danger       ui.Color
	DangerHover  ui.Color
	DangerSoft   ui.Color
	DangerBorder ui.Color

	Warning       ui.Color
	WarningSoft   ui.Color
	WarningBorder ui.Color

	Success       ui.Color
	SuccessSoft   ui.Color
	SuccessBorder ui.Color

	MoveAccent ui.Color
	MoveSoft   ui.Color
	MoveBorder ui.Color

	FocusRing ui.Color
	Scrim     ui.Color
	Shadow    ui.Color
}

// GeometrySpec defines corner radii, border widths, structural widths, and elevation behavior.
type GeometrySpec struct {
	Name string

	RadiusSM   float32
	RadiusMD   float32
	RadiusLG   float32
	RadiusPill float32

	BorderWidth    float32
	ActiveBarWidth float32

	ControlHeight   float32
	ControlHeightSM float32

	RailWidth     float32
	TaskListWidth float32
	TitleBarH     float32

	UseShadows bool
}

// Spec combines an orthogonal ColorPalette and GeometrySpec with typographic, spacing, and motion scales.
type Spec struct {
	Dark      bool
	Colors    ColorPalette
	Geometry  GeometrySpec
	Motion    MotionSpec
	FontSans  string
	FontMono  string
	SpaceUnit float32
}

// NewSpec constructs a complete Spec from any ColorPalette and GeometrySpec pair.
func NewSpec(dark bool, colors ColorPalette, geometry GeometrySpec) *Spec {
	return &Spec{
		Dark:      dark,
		Colors:    colors,
		Geometry:  geometry,
		Motion:    SwissMotion(),
		FontSans:  "Inter, Segoe UI, Microsoft YaHei UI",
		FontMono:  "JetBrains Mono, Cascadia Mono, Consolas",
		SpaceUnit: 4,
	}
}

// Space returns n * SpaceUnit in DIPs.
func (s *Spec) Space(n float32) float32 {
	if s == nil || s.SpaceUnit <= 0 {
		return n * 4
	}
	return n * s.SpaceUnit
}

// ToMyGoTheme converts Spec into a native MyGo ui.Theme for Context.SetTheme.
func (s *Spec) ToMyGoTheme() *ui.Theme {
	var t *ui.Theme
	if s.Dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	c := s.Colors
	g := s.Geometry
	t.Dark = s.Dark
	t.DisableAutoDimming = false
	t.Background = c.Canvas
	t.Surface = c.Surface
	t.SurfaceHover = c.Hover
	t.SurfacePressed = c.Pressed
	t.Border = c.BorderStrong
	t.Text = c.TextPrimary
	t.TextMuted = c.TextMuted
	t.Accent = c.BrandPrimary
	t.AccentHover = c.BrandPrimaryHover
	t.AccentPressed = c.BrandPrimaryPress
	t.AccentText = c.BrandPrimaryText
	t.InactiveAccent = c.AquaSoft
	t.Danger = c.Danger
	t.Warning = c.Warning
	t.Success = c.Success
	t.Selection = c.AquaSoft
	t.Focus = c.FocusRing
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Inverse = c.Inverse
	t.InverseText = c.TextInverse
	t.Radius = g.RadiusMD
	t.Spacing = s.SpaceUnit
	t.FontSize = 13
	t.Font = s.FontSans
	t.Scrollbar = c.BorderStrong.Alpha(0.55)
	t.ScrollbarWidth = 8
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 10,
		ThumbWidth: 6,
		Radius:     g.RadiusSM,
		Square:     g.RadiusSM == 0,
		Flush:      true,
		Thumb:      c.BorderStrong.Alpha(0.55),
		Hover:      c.BrandPrimary.Alpha(0.75),
		Active:     c.BrandPrimary,
	}
	return t
}
