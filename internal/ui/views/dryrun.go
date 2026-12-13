package views

import (
	"fmt"
	"strings"

	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/ui/widgets"

	"github.com/egoist/mygo/ui"
)

func renderDryRunPanel(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions, sideBySide bool) {
	dr := &st.DryRun

	panel := ui.Scroll(c).Key("dry-run-panel").Background(s.Colors.Canvas)
	if sideBySide {
		panel.Grow(0.92).Basis(0).MinWidth(380).HeightPercent(100).
			BorderWidth(0, 0, 0, s.Geometry.BorderWidth).BorderColor(s.Colors.BorderHairline).
			Transition(s.Motion.SplitSide)
	} else {
		panel.WidthPercent(100).Height(320).
			BorderWidth(s.Geometry.BorderWidth, 0, 0, 0).BorderColor(s.Colors.BorderHairline).
			Transition(s.Motion.SplitBottom)
	}

	panel.Children(func() {
		ui.Column(c).WidthPercent(100).Padding(s.Space(3.5), s.Space(4)).Gap(s.Space(3)).Children(func() {
			kit.SectionBar(c, s, func() {
				ui.Text(c, act.tr("源目录过滤预览")).
					Font(s.FontSans).
					FontSize(14).
					Bold().
					TextColor(s.Colors.TextPrimary).
					SingleLine()
				if st.Draft != nil && st.Draft.Kind == taskconfig.Moving {
					kit.Tag(c, s, act.tr("MOVE 首匹配路由"), kit.ToneMove, false)
				}
			}, func() {
				if kit.Button(c, s, act.tr("重新扫描"), kit.BtnSecondary, kit.ButtonOpts{Small: true, Disabled: dr.Scanning}).Clicked() && act.OnRescanDryRun != nil {
					act.OnRescanDryRun()
				}
				if kit.Button(c, s, act.tr("关闭预览"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() && act.OnCloseDryRun != nil {
					act.OnCloseDryRun()
				}
			})

			if dr.Scanning {
				kit.RazorProgress(c, s, -1, false)
				ui.Text(c, act.tr("正在只读扫描源目录…")).Font(s.FontMono).FontSize(12).TextColor(s.Colors.TextMuted)
				return
			}

			if dr.Error != "" {
				kit.Strip(c, s, kit.ToneDanger, func() {
					ui.Text(c, dr.Error).Font(s.FontSans).FontSize(12).TextColor(s.Colors.Danger)
				}, nil)
				return
			}

			if dr.Preview == nil {
				return
			}

			if clickedExt := widgets.DryRunSummary(c, s, dr.Preview, dr.SelectedExt, act.tr); clickedExt != "" && act.OnToggleExtChip != nil {
				act.OnToggleExtChip(clickedExt)
			}

			// Search inside snapshot
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
				ui.Text(c, act.tr("快照路径检索")).Font(s.FontSans).FontSize(11.5).FontWeight(600).TextColor(s.Colors.TextSecondary).SingleLine()
				ui.Row(c).Grow(1).Basis(0).Children(func() {
					kit.TextInput(c, s, &dr.SearchQuery, kit.InputOpts{
						Mono:        true,
						Small:       true,
						Placeholder: act.tr("搜索相对路径…"),
						Label:       act.tr("快照路径检索"),
					})
				})
			})

			if strings.TrimSpace(dr.SearchQuery) != "" && dr.Preview.Snapshot != nil {
				matches, total := appcore.SearchSnapshotPaths(dr.Preview.Snapshot, dr.SearchQuery, 50)
				kit.Card(c, s, fmt.Sprintf("%s (%d)", act.tr("路径检索结果"), total), "", func() {
					if len(matches) == 0 {
						ui.Text(c, act.tr("无匹配路径")).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted)
						return
					}
					for _, m := range matches {
						ui.Text(c, m.Path).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextSecondary).SingleLine().TruncateMiddle()
					}
				})
			}

			// Per-destination match table
			if st.Draft != nil {
				ui.Column(c).
					WidthPercent(100).
					Background(s.Colors.Surface).
					Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
					Radius(s.Geometry.RadiusMD).
					Clip().
					Children(func() {
						ui.Row(c).
							WidthPercent(100).
							Padding(s.Space(1.75), s.Space(2.5)).
							Background(s.Colors.Subtle).
							BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
							BorderColor(s.Colors.BorderHairline).
							Children(func() {
								tableHeaderCell(c, s, "#", 30, false)
								tableHeaderCell(c, s, act.tr("目标名称"), 120, false)
								tableHeaderCell(c, s, act.tr("命中数"), 64, true)
								tableHeaderCell(c, s, act.tr("命中样本路径（最多 8 条）"), 0, false)
							})
						for i, dd := range st.Draft.Destinations {
							sel := dr.Preview.Targets[dd.ID]
							samples := strings.Join(sel.Samples, "  ·  ")
							if samples == "" {
								samples = "—"
							}
							ui.Row(c).
								WidthPercent(100).
								Padding(s.Space(1.75), s.Space(2.5)).
								BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
								BorderColor(s.Colors.BorderHairline).
								AlignItems(ui.Center).
								Gap(s.Space(1.5)).
								Children(func() {
									tableCellMono(c, s, fmt.Sprintf("%02d", i+1), 30, false, s.Colors.TextMuted)
									ui.Text(c, dd.Name).Font(s.FontSans).FontSize(11.5).Bold().TextColor(s.Colors.TextPrimary).Width(120).SingleLine().Ellipsis("…")
									tableCellMono(c, s, fmt.Sprintf("%d", sel.Count), 64, true, s.Colors.Success)
									ui.Text(c, samples).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextSecondary).Grow(1).Basis(0).SingleLine().TruncateMiddle()
								})
						}
						unmatchedSamples := strings.Join(dr.Preview.Unmatched.Samples, "  ·  ")
						if unmatchedSamples == "" {
							unmatchedSamples = "—"
						}
						ui.Row(c).
							WidthPercent(100).
							Padding(s.Space(1.75), s.Space(2.5)).
							AlignItems(ui.Center).
							Gap(s.Space(1.5)).
							Children(func() {
								tableCellMono(c, s, "—", 30, false, s.Colors.TextMuted)
								ui.Text(c, act.tr("未命中任何目标")).Font(s.FontSans).FontSize(11.5).TextColor(s.Colors.TextMuted).Width(120).SingleLine().Ellipsis("…")
								tableCellMono(c, s, fmt.Sprintf("%d", dr.Preview.Unmatched.Count), 64, true, s.Colors.TextMuted)
								ui.Text(c, unmatchedSamples).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted).Grow(1).Basis(0).SingleLine().TruncateMiddle()
							})
					})
			}
		})
	})
}
