package kit

import (
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// Card renders a Swiss-grid surface card with 1px hairline border and optional mono header.
func Card(c *ui.Context, s *theme.Spec, title string, meta string, body func()) ui.Element {
	return ui.Column(c).
		WidthPercent(100).
		Padding(s.Space(3.5)).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Gap(s.Space(3)).
		Children(func() {
			if title != "" || meta != "" {
				ui.Row(c).
					WidthPercent(100).
					Padding(0, 0, s.Space(1.5), 0).
					BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
					BorderColor(s.Colors.BorderHairline).
					AlignItems(ui.Center).
					Justify(ui.SpaceBetween).
					Children(func() {
						ui.Text(c, title).
							Font(s.FontMono).
							FontSize(10.5).
							FontWeight(600).
							TextColor(s.Colors.TextMuted).
							SingleLine()
						if meta != "" {
							ui.Text(c, meta).
								Font(s.FontMono).
								FontSize(10.5).
								TextColor(s.Colors.TextMuted).
								SingleLine()
						}
					})
			}
			body()
		})
}

// SectionBar renders a horizontal header divider with left title/badges and right actions.
func SectionBar(c *ui.Context, s *theme.Spec, left func(), right func()) ui.Element {
	return ui.Row(c).
		WidthPercent(100).
		Padding(0, 0, s.Space(2), 0).
		BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
		BorderColor(s.Colors.BorderHairline).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(s.Space(2.5)).
		Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Grow(1).Basis(0).Children(left)
			if right != nil {
				ui.Row(c).AlignItems(ui.Center).Gap(s.Space(1.5)).Shrink(0).Children(right)
			}
		})
}

// RailItem renders a navigation rail item with a 3px Aqua Splash active left bar.
func RailItem(c *ui.Context, s *theme.Spec, glyph string, label string, active bool) ui.Element {
	el := ui.ButtonBase(c).
		Key("rail-" + glyph).
		Width(60).
		Height(54).
		Radius(s.Geometry.RadiusSM).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Transition(s.Motion.ColorHover).
		Label(label)

	fg := s.Colors.TextMuted
	if active {
		el.Background(s.Colors.Surface)
		el.ZIndex(2)
		fg = s.Colors.TextPrimary
	} else if el.Hovered() {
		el.Background(s.Colors.Hover)
		fg = s.Colors.TextPrimary
	}

	el.Children(func() {
		if active {
			ui.Box(c).
				Key("rail-active-indicator").
				Absolute().
				Left(0).
				Top(6).
				Bottom(6).
				Width(s.Geometry.ActiveBarWidth).
				Background(s.Colors.Aqua).
				Transition(s.Motion.ActiveBarMatch("nav-rail"))
		}
		ui.Column(c).AlignItems(ui.Center).Justify(ui.Center).Gap(3).Children(func() {
			ui.Text(c, glyph).Font(s.FontMono).FontSize(18).TextColor(fg)
			ui.Text(c, label).Font(s.FontSans).FontSize(13).FontWeight(600).TextColor(fg).SingleLine()
		})
	})
	return el
}

// MetricCell describes one tabular KPI cell in MetricGrid.
type MetricCell struct {
	Label string
	Value string
	Tone  TagTone
	Help  string
}

// MetricGrid renders an equal-width Swiss numerical metric bar separated by 1px hairlines.
func MetricGrid(c *ui.Context, s *theme.Spec, cells []MetricCell) ui.Element {
	return ui.Row(c).
		WidthPercent(100).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Clip().
		Children(func() {
			for i, cell := range cells {
				borderR := float32(0)
				if i < len(cells)-1 {
					borderR = s.Geometry.BorderWidth
				}
				valColor := s.Colors.TextPrimary
				switch cell.Tone {
				case ToneSuccess:
					valColor = s.Colors.Success
				case ToneMove:
					valColor = s.Colors.MoveAccent
				case ToneDanger:
					valColor = s.Colors.Danger
				case ToneWarn:
					valColor = s.Colors.Warning
				case ToneAqua:
					valColor = s.Colors.BrandPrimary
				}
				ui.Column(c).
					Grow(1).
					Basis(0).
					Padding(s.Space(2.5), s.Space(3)).
					BorderWidth(0, borderR, 0, 0).
					BorderColor(s.Colors.BorderHairline).
					Gap(2).
					Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(s.Space(1)).Children(func() {
							ui.Text(c, cell.Label).
								Font(s.FontMono).
								FontSize(10).
								FontWeight(600).
								TextColor(s.Colors.TextMuted).
								SingleLine()
							if cell.Help != "" {
								HelpPopover(c, s, "metric:"+cell.Label, cell.Label, cell.Help)
							}
						})
						ui.Text(c, cell.Value).
							Font(s.FontMono).
							FontFeatures("tnum").
							FontSize(16).
							Bold().
							TextColor(valColor).
							SingleLine()
					})
			}
		})
}

// ModalDialog renders a centered modal dialog backed by ui.DialogBase.
func ModalDialog(c *ui.Context, s *theme.Spec, open *bool, width float32, accentTone TagTone, title string, badge string, body func(), footer func()) ui.Element {
	_, _, accent := toneColors(s, accentTone)
	if accentTone == ToneNeutral {
		accent = s.Colors.BorderStrong
	}
	return ui.DialogBase(c, open, func(backdrop ui.Element, panel ui.Element) {
		backdrop.Key("modal-backdrop").Background(s.Colors.Scrim).Transition(s.Motion.BackdropFade)
		panel.
			Key("modal-panel").
			Width(width).
			MaxWidthPercent(90).
			MaxHeightPercent(88).
			Background(s.Colors.Surface).
			BorderWidth(s.Geometry.BorderWidth).
			BorderColor(s.Colors.BorderStrong).
			Radius(s.Geometry.RadiusLG).
			Padding(s.Space(4)).
			Gap(s.Space(3)).
			Transition(s.Motion.OverlayFade).
			Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: s.Geometry.ActiveBarWidth}, accent, 0)
			})
		if s.Geometry.UseShadows {
			panel.Shadow(0, 14, 36, -6, s.Colors.Shadow)
		}
		panel.Children(func() {
			SectionBar(c, s, func() {
				ui.Text(c, title).Font(s.FontSans).FontSize(14).Bold().TextColor(s.Colors.TextPrimary)
			}, func() {
				if badge != "" {
					Tag(c, s, badge, accentTone, false)
				}
			})
			body()
			if footer != nil {
				ui.Row(c).
					WidthPercent(100).
					Padding(s.Space(2), 0, 0, 0).
					BorderWidth(s.Geometry.BorderWidth, 0, 0, 0).
					BorderColor(s.Colors.BorderHairline).
					Justify(ui.End).
					Gap(s.Space(2)).
					Children(footer)
			}
		})
	})
}
