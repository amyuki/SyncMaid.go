package kit

import (
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// ButtonVariant selects the visual role of a Button.
type ButtonVariant uint8

const (
	BtnPrimary ButtonVariant = iota
	BtnSecondary
	BtnGhost
	BtnDanger
	BtnDangerOutline
)

// ButtonOpts configures optional Button behaviors and sizing.
type ButtonOpts struct {
	Small    bool
	IconOnly bool
	Disabled bool
	Tooltip  string
	Label    string
	Fill     bool
}

// Button renders a styled action button backed by MyGo's headless ui.ButtonBase.
func Button(c *ui.Context, s *theme.Spec, text string, variant ButtonVariant, opts ...ButtonOpts) ui.Element {
	var o ButtonOpts
	if len(opts) > 0 {
		o = opts[0]
	}

	el := ui.ButtonBase(c).
		Disabled(o.Disabled).
		Cursor(ui.CursorPointer).
		Radius(s.Geometry.RadiusMD).
		BorderWidth(s.Geometry.BorderWidth).
		AlignItems(ui.Center).
		Justify(ui.Center)

	if o.Small {
		el.Height(s.Geometry.ControlHeightSM)
		if o.IconOnly {
			el.Width(s.Geometry.ControlHeightSM).Padding(0)
		} else {
			el.Padding(0, s.Space(2.5))
		}
	} else {
		el.Height(s.Geometry.ControlHeight)
		if o.IconOnly {
			el.Width(s.Geometry.ControlHeight).Padding(0)
		} else {
			el.Padding(0, s.Space(3))
		}
	}
	if o.Fill {
		el.WidthPercent(100)
	}
	if o.Tooltip != "" {
		el.Tooltip(o.Tooltip)
	}
	a11yLabel := o.Label
	if a11yLabel == "" {
		a11yLabel = text
	}
	if a11yLabel != "" {
		el.Label(a11yLabel)
	}

	bg, border, fg := buttonColors(s, variant, el.Hovered(), el.Pressed())
	el.Background(bg).
		BorderColor(border).
		FocusRingColor(s.Colors.FocusRing).
		FocusRingOffset(2).
		Transition(s.Motion.ColorHover)

	fontSize := float32(12)
	if o.Small {
		fontSize = 11.5
	}

	el.Children(func() {
		ui.Text(c, text).
			Font(s.FontSans).
			FontSize(fontSize).
			FontWeight(600).
			TextColor(fg).
			SingleLine()
	})
	return el
}

func buttonColors(s *theme.Spec, variant ButtonVariant, hovered, pressed bool) (bg, border, fg ui.Color) {
	col := s.Colors
	switch variant {
	case BtnPrimary:
		bg = col.BrandPrimary
		if pressed {
			bg = col.BrandPrimaryPress
		} else if hovered {
			bg = col.BrandPrimaryHover
		}
		return bg, bg, col.BrandPrimaryText
	case BtnSecondary:
		bg = col.Surface
		if pressed {
			bg = col.Pressed
		} else if hovered {
			bg = col.Subtle
		}
		return bg, col.BorderStrong, col.TextPrimary
	case BtnGhost:
		bg = ui.Color{}
		if pressed {
			bg = col.Pressed
		} else if hovered {
			bg = col.Subtle
		}
		fg = col.TextSecondary
		if hovered || pressed {
			fg = col.TextPrimary
		}
		return bg, ui.Color{}, fg
	case BtnDanger:
		bg = col.Danger
		if pressed || hovered {
			bg = col.DangerHover
		}
		return bg, bg, ui.Hex("#FFFFFF")
	case BtnDangerOutline:
		bg = col.DangerSoft
		if pressed {
			bg = col.DangerBorder
		} else if hovered {
			bg = col.DangerSoft
		}
		return bg, col.DangerBorder, col.Danger
	default:
		return col.Surface, col.BorderStrong, col.TextPrimary
	}
}
