package widgets

import (
	"fmt"

	"syncmaid/internal/appcore"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// DryRunSummary renders the 4-cell scan metric grid and clickable extension filter chips.
// Returns the extension string clicked (empty if none).
func DryRunSummary(c *ui.Context, s *theme.Spec, p *appcore.RoutePreview, selectedExt string, T func(string) string) string {
	if p == nil {
		return ""
	}
	clickedExt := ""

	matchedTotal := p.SourceFiles - p.Unmatched.Count
	if matchedTotal < 0 {
		matchedTotal = 0
	}

	kit.MetricGrid(c, s, []kit.MetricCell{
		{Label: T("扫描文件"), Value: fmt.Sprintf("%d", p.SourceFiles)},
		{Label: T("目录 / 体积"), Value: fmt.Sprintf("%d · %s", p.FolderCount, appcore.FormatBytesHuman(p.TotalBytes))},
		{Label: T("已命中"), Value: fmt.Sprintf("%d", matchedTotal), Tone: kit.ToneSuccess},
		{
			Label: T("Move 竞争"),
			Value: fmt.Sprintf("%d", len(p.Contested)),
			Tone:  kit.ToneMove,
			Help:  T("同时被多个目标命中的文件，Move 时仅归序号最靠前的目标所有。"),
		},
	})

	if len(p.Extensions) > 0 {
		ui.Row(c).WidthPercent(100).Wrap().AlignItems(ui.Center).Gap(s.Space(1.5)).Children(func() {
			ui.Text(c, T("高频扩展名：")).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted).SingleLine()
			for _, ext := range p.Extensions {
				active := selectedExt == ext.Text
				bg := s.Colors.Surface
				border := s.Colors.BorderHairline
				fg := s.Colors.TextPrimary
				if active {
					bg = s.Colors.AquaSoft
					border = s.Colors.Aqua
					fg = s.Colors.AquaInk
				}
				btn := ui.ButtonBase(c).
					Height(24).
					Padding(0, s.Space(2)).
					Background(bg).
					Border(s.Geometry.BorderWidth, border).
					Radius(s.Geometry.RadiusPill).
					Cursor(ui.CursorPointer).
					AlignItems(ui.Center)
				label := fmt.Sprintf(".%s (%d)", ext.Text, ext.Count)
				btn.Label(label).Children(func() {
					ui.Text(c, label).Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(fg).SingleLine()
				})
				if btn.Clicked() {
					clickedExt = ext.Text
				}
			}
		})
	}
	return clickedExt
}
