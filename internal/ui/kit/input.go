package kit

import (
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// InputOpts configures optional input styling and behavior.
type InputOpts struct {
	Placeholder string
	ReadOnly    bool
	Mono        bool
	HasError    bool
	ErrorText   string
	Small       bool
	Label       string
}

// TextInput renders a single-line styled input built on ui.TextInputBase.
func TextInput(c *ui.Context, s *theme.Spec, value *string, opts ...InputOpts) ui.Element {
	var o InputOpts
	if len(opts) > 0 {
		o = opts[0]
	}

	h := s.Geometry.ControlHeight
	if o.Small {
		h = s.Geometry.ControlHeightSM
	}

	bg := s.Colors.Surface
	border := s.Colors.BorderStrong
	fg := s.Colors.TextPrimary
	if o.ReadOnly {
		bg = s.Colors.Subtle
		border = s.Colors.BorderHairline
		fg = s.Colors.TextSecondary
	}
	if o.HasError {
		bg = s.Colors.DangerSoft
		border = s.Colors.Danger
	}

	fontFamily := s.FontSans
	fontSize := float32(12)
	if o.Mono {
		fontFamily = s.FontMono
		fontSize = 11.5
	}

	el := ui.TextInputBase(c, value).
		Height(h).
		WidthPercent(100).
		Padding(0, s.Space(2.25)).
		Background(bg).
		Border(s.Geometry.BorderWidth, border).
		Radius(s.Geometry.RadiusMD).
		Font(fontFamily).
		FontSize(fontSize).
		TextColor(fg).
		ReadOnly(o.ReadOnly).
		FocusRingColor(s.Colors.FocusRing).
		FocusRingOffset(1)

	if o.Placeholder != "" {
		el.Placeholder(o.Placeholder)
	}
	if o.ErrorText != "" {
		el.Error(o.ErrorText)
	}
	if o.Label != "" {
		el.Label(o.Label)
	}
	if el.Focused() && !o.HasError && !o.ReadOnly {
		el.BorderColor(s.Colors.FocusRing)
	}
	return el
}

// PathInput renders a monospace path input joined with a browse action button.
// It returns (inputElement, browseButtonElement).
func PathInput(c *ui.Context, s *theme.Spec, path *string, browseLabel string, readOnly bool, hasError bool) (ui.Element, ui.Element) {
	var inEl, btnEl ui.Element
	ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Children(func() {
		inEl = ui.TextInputBase(c, path).
			Grow(1).
			Basis(0).
			Height(s.Geometry.ControlHeight).
			Padding(0, s.Space(2.25)).
			Font(s.FontMono).
			FontSize(11.5).
			ReadOnly(readOnly).
			Radius(s.Geometry.RadiusMD, 0, 0, s.Geometry.RadiusMD).
			BorderWidth(s.Geometry.BorderWidth)

		if readOnly {
			inEl.Background(s.Colors.Subtle).BorderColor(s.Colors.BorderHairline).TextColor(s.Colors.TextSecondary)
		} else if hasError {
			inEl.Background(s.Colors.DangerSoft).BorderColor(s.Colors.Danger).TextColor(s.Colors.TextPrimary)
		} else {
			inEl.Background(s.Colors.Surface).BorderColor(s.Colors.BorderStrong).TextColor(s.Colors.TextPrimary)
		}
		if inEl.Focused() && !readOnly && !hasError {
			inEl.BorderColor(s.Colors.FocusRing)
		}

		btnEl = ui.ButtonBase(c).
			Disabled(readOnly).
			Cursor(ui.CursorPointer).
			Height(s.Geometry.ControlHeight).
			Padding(0, s.Space(3)).
			BorderWidth(s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.BorderWidth, 0).
			BorderColor(s.Colors.BorderStrong).
			Radius(0, s.Geometry.RadiusMD, s.Geometry.RadiusMD, 0).
			AlignItems(ui.Center).
			Justify(ui.Center)

		btnBg := s.Colors.Surface
		if btnEl.Pressed() {
			btnBg = s.Colors.Pressed
		} else if btnEl.Hovered() {
			btnBg = s.Colors.Subtle
		}
		btnEl.Background(btnBg).Children(func() {
			ui.Text(c, browseLabel).
				Font(s.FontSans).
				FontSize(12).
				FontWeight(600).
				TextColor(s.Colors.TextPrimary).
				SingleLine()
		})
	})
	return inEl, btnEl
}

// NumberUnitInput renders a monospace numeric input paired with a unit badge (e.g. "s", "%").
func NumberUnitInput(c *ui.Context, s *theme.Spec, value *string, unit string, width float32, hasError bool) ui.Element {
	border := s.Colors.BorderStrong
	bg := s.Colors.Surface
	if hasError {
		border = s.Colors.Danger
		bg = s.Colors.DangerSoft
	}
	var inEl ui.Element
	ui.Row(c).
		Width(width).
		Height(s.Geometry.ControlHeight).
		Background(bg).
		Border(s.Geometry.BorderWidth, border).
		Radius(s.Geometry.RadiusMD).
		AlignItems(ui.Center).
		Clip().
		Children(func() {
			inEl = ui.TextInputBase(c, value).
				Grow(1).
				Basis(0).
				Height(s.Geometry.ControlHeight - 2).
				Padding(0, s.Space(2)).
				Font(s.FontMono).
				FontFeatures("tnum").
				FontSize(12).
				TextColor(s.Colors.TextPrimary)
			ui.Row(c).
				Height(s.Geometry.ControlHeight-2).
				Padding(0, s.Space(2)).
				Background(s.Colors.Subtle).
				BorderWidth(0, 0, 0, s.Geometry.BorderWidth).
				BorderColor(s.Colors.BorderHairline).
				AlignItems(ui.Center).
				Children(func() {
					ui.Text(c, unit).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted).SingleLine()
				})
		})
	return inEl
}

// FieldLabel renders a compact field title with an optional on-demand "?" help popover.
func FieldLabel(c *ui.Context, s *theme.Spec, label string, helpTitle string, helpBody string) {
	ui.Row(c).AlignItems(ui.Center).Gap(s.Space(1.25)).Children(func() {
		ui.Text(c, label).
			Font(s.FontSans).
			FontSize(11).
			FontWeight(600).
			TextColor(s.Colors.TextSecondary).
			SingleLine()
		if helpBody != "" {
			HelpPopover(c, s, label, helpTitle, helpBody)
		}
	})
}
