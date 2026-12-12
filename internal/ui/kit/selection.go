package kit

import (
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// Segmented renders a Swiss segmented switcher backed by ui.SegmentedBase.
func Segmented(c *ui.Context, s *theme.Spec, selected *int, labels []string, fill bool, disabled ...bool) ui.Element {
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.
		Background(s.Colors.Subtle).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Padding(2).
		Gap(2).
		Height(s.Geometry.ControlHeight).
		AlignItems(ui.Center)
	if fill {
		track.WidthPercent(100)
	}

	track.Children(func() {
		for i, lbl := range labels {
			seg := parts.Segment(i).
				Height(s.Geometry.ControlHeightSM - 2).
				Padding(0, s.Space(2.5)).
				Radius(s.Geometry.RadiusSM).
				Cursor(ui.CursorPointer).
				AlignItems(ui.Center).
				Justify(ui.Center)
			if fill {
				seg.Grow(1).Basis(0)
			}
			isDisabled := i < len(disabled) && disabled[i]
			seg.Disabled(isDisabled)

			active := *selected == i
			fg := s.Colors.TextSecondary
			if active {
				seg.Background(s.Colors.Surface).Border(s.Geometry.BorderWidth, s.Colors.BorderHairline)
				fg = s.Colors.TextPrimary
			} else if seg.Hovered() && !isDisabled {
				fg = s.Colors.TextPrimary
			}
			seg.Label(lbl).Children(func() {
				ui.Text(c, lbl).
					Font(s.FontSans).
					FontSize(11.5).
					FontWeight(600).
					TextColor(fg).
					SingleLine()
			})
		}
	})
	return track
}

// Switch renders a compact toggle switch backed by ui.SwitchBase.
func Switch(c *ui.Context, s *theme.Spec, on *bool, label string, a11yLabel ...string) ui.Element {
	sw := ui.SwitchBase(c, on).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Gap(s.Space(2))

	name := label
	if len(a11yLabel) > 0 && a11yLabel[0] != "" {
		name = a11yLabel[0]
	}
	if name != "" {
		sw.Label(name)
	}

	trackBg := s.Colors.Pressed
	trackBorder := s.Colors.BorderStrong
	thumbBg := s.Colors.Surface
	thumbBorder := s.Colors.BorderStrong
	justify := ui.Start
	if *on {
		trackBg = s.Colors.BrandPrimary
		trackBorder = s.Colors.BrandPrimary
		thumbBg = s.Colors.BrandPrimaryText
		thumbBorder = s.Colors.BrandPrimaryText
		justify = ui.End
	}

	sw.Children(func() {
		ui.Row(c).
			Width(32).
			Height(18).
			Padding(2).
			Background(trackBg).
			Border(s.Geometry.BorderWidth, trackBorder).
			Radius(s.Geometry.RadiusPill).
			AlignItems(ui.Center).
			Justify(justify).
			Children(func() {
				ui.Box(c).
					Size(12, 12).
					Background(thumbBg).
					Border(s.Geometry.BorderWidth, thumbBorder).
					Radius(s.Geometry.RadiusPill)
			})
		if label != "" {
			ui.Text(c, label).
				Font(s.FontSans).
				FontSize(12).
				TextColor(s.Colors.TextPrimary).
				SingleLine()
		}
	})
	return sw
}

// Checkbox renders a rectangular/rounded checkbox backed by ui.CheckboxBase.
func Checkbox(c *ui.Context, s *theme.Spec, checked *bool, label string) ui.Element {
	cb := ui.CheckboxBase(c, checked).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Gap(s.Space(1.75))
	if label != "" {
		cb.Label(label)
	}

	boxBg := s.Colors.Surface
	boxBorder := s.Colors.BorderStrong
	if *checked {
		boxBg = s.Colors.BrandPrimary
		boxBorder = s.Colors.BrandPrimary
	}

	cb.Children(func() {
		ui.Row(c).
			Size(15, 15).
			Background(boxBg).
			Border(s.Geometry.BorderWidth, boxBorder).
			Radius(s.Geometry.RadiusSM).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Children(func() {
				if *checked {
					ui.Text(c, "✓").
						Font(s.FontSans).
						FontSize(10).
						Bold().
						TextColor(s.Colors.BrandPrimaryText)
				}
			})
		if label != "" {
			ui.Text(c, label).
				Font(s.FontSans).
				FontSize(12).
				TextColor(s.Colors.TextPrimary).
				SingleLine()
		}
	})
	return cb
}

// SelectOption defines one entry in a Select dropdown.
type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// Select renders a dropdown selector backed by ui.SelectBase.
func Select[T comparable](c *ui.Context, s *theme.Spec, selected *T, options []SelectOption[T], width float32, small bool) ui.Element {
	sel := ui.SelectBase(c, selected)
	h := s.Geometry.ControlHeight
	fontSize := float32(12)
	if small {
		h = s.Geometry.ControlHeightSM
		fontSize = 11.5
	}

	currentLabel := ""
	for _, opt := range options {
		if opt.Value == *selected {
			currentLabel = opt.Label
			break
		}
	}

	trig := sel.Trigger.
		Height(h).
		Padding(0, s.Space(2.5)).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderStrong).
		Radius(s.Geometry.RadiusMD).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(s.Space(2))
	if width > 0 {
		trig.Width(width)
	} else {
		trig.WidthPercent(100)
	}
	if trig.Hovered() {
		trig.Background(s.Colors.Subtle)
	}
	if currentLabel != "" {
		trig.Label(currentLabel)
	}

	trig.Children(func() {
		ui.Text(c, currentLabel).
			Font(s.FontSans).
			FontSize(fontSize).
			TextColor(s.Colors.TextPrimary).
			SingleLine().
			Ellipsis("…").
			Grow(1).
			Basis(0)
		ui.Text(c, "▾").
			Font(s.FontMono).
			FontSize(10).
			TextColor(s.Colors.TextMuted)
	})

	sel.Popup(func(panel ui.Element) {
		panel.
			Background(s.Colors.Surface).
			Border(s.Geometry.BorderWidth, s.Colors.BorderStrong).
			Radius(s.Geometry.RadiusMD).
			Padding(s.Space(1)).
			Gap(2)
		if s.Geometry.UseShadows {
			panel.Shadow(0, 8, 20, -4, s.Colors.Shadow)
		}
		for _, opt := range options {
			item := sel.Item(opt.Value).
				Disabled(opt.Disabled).
				Padding(s.Space(1.5), s.Space(2.5)).
				Radius(s.Geometry.RadiusSM).
				Cursor(ui.CursorPointer).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween)

			fg := s.Colors.TextPrimary
			if opt.Disabled {
				fg = s.Colors.TextMuted
			}
			if item.Highlighted() {
				item.Background(s.Colors.AquaSoft)
				fg = s.Colors.AquaInk
			} else if opt.Value == *selected {
				item.Background(s.Colors.Subtle)
			}
			item.Label(opt.Label).Children(func() {
				ui.Text(c, opt.Label).
					Font(s.FontSans).
					FontSize(fontSize).
					TextColor(fg).
					SingleLine()
			})
		}
	})
	return trig
}
