package widgets

import (
	"fmt"

	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// MirrorDiffTable renders the mass-delete threshold ratio bar and scrollable preview list.
func MirrorDiffTable(c *ui.Context, s *theme.Spec, p syncengine.MirrorPreview, T func(string) string) {
	deleteCount := len(p.Paths)
	ratio := 0.0
	if p.TargetFiles > 0 {
		ratio = float64(deleteCount) / float64(p.TargetFiles)
	}
	if ratio > 1 {
		ratio = 1
	}

	modeText := T("移至回收站")
	if p.Mode == taskconfig.Permanent {
		modeText = T("永久删除")
	}

	ui.Column(c).WidthPercent(100).Gap(s.Space(2)).Children(func() {
		ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, fmt.Sprintf("%s (%s)", p.Name, p.Target)).
				Font(s.FontSans).
				FontSize(12.5).
				Bold().
				TextColor(s.Colors.TextPrimary).
				SingleLine().
				TruncateMiddle().
				Grow(1).
				Basis(0)
			kit.Tag(c, s, modeText, kit.ToneDanger, false)
		})

		summary := fmt.Sprintf("%s %d / %d (%.0f%% ≥ %.0f%%) · %d %s",
			T("待删文件"),
			deleteCount,
			p.TargetFiles,
			ratio*100,
			p.Threshold*100,
			len(p.Dirs),
			T("空目录"),
		)
		ui.Text(c, summary).
			Font(s.FontMono).
			FontFeatures("tnum").
			FontSize(11.5).
			Bold().
			TextColor(s.Colors.Danger)

		kit.RazorProgress(c, s, ratio, true)

		ui.Scroll(c).
			WidthPercent(100).
			Height(180).
			Padding(s.Space(2)).
			Background(s.Colors.Canvas).
			Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
			Radius(s.Geometry.RadiusMD).
			Children(func() {
				ui.Column(c).WidthPercent(100).Gap(2).Children(func() {
					limit := len(p.Paths)
					if limit > 120 {
						limit = 120
					}
					for i := 0; i < limit; i++ {
						ui.Text(c, p.Paths[i]).
							Font(s.FontMono).
							FontSize(11).
							TextColor(s.Colors.TextSecondary).
							SingleLine().
							TruncateMiddle()
					}
					if len(p.Paths) > limit {
						ui.Text(c, fmt.Sprintf("… +%d %s", len(p.Paths)-limit, T("项"))).
							Font(s.FontMono).
							FontSize(11).
							TextColor(s.Colors.TextMuted)
					}
				})
			})
	})
}
