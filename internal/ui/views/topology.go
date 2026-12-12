package views

import (
	"fmt"

	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/ui/widgets"

	"github.com/egoist/mygo/ui"
)

func renderTopologyView(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	var tasks []taskconfig.Task
	if st.Library != nil {
		tasks = st.Library.Tasks
	}
	graph := state.BuildTopology(tasks)
	layers, edges := state.BuildTopologyLayers(tasks)

	ui.Scroll(c).WidthPercent(100).HeightPercent(100).Children(func() {
		ui.Column(c).WidthPercent(100).Padding(s.Space(4), s.Space(5)).Gap(s.Space(3.5)).Children(func() {
			kit.SectionBar(c, s, func() {
				ui.Text(c, act.tr("跨任务路径拓扑")).Font(s.FontSans).FontSize(15).Bold().TextColor(s.Colors.TextPrimary)
			}, func() {
				if len(graph.Cascades) > 0 {
					kit.Tag(c, s, fmt.Sprintf("%s %d", act.tr("级联链路"), len(graph.Cascades)), kit.ToneMove, false)
				}
			})

			// Visual relationship graph (click node -> navigate & select task)
			if len(layers) > 0 {
				kit.Card(c, s, act.tr("任务关系视图（点击节点跳转任务）"), fmt.Sprintf("%d LAYERS · %d LINKS", len(layers), len(edges)), func() {
					if clickedID := widgets.TopologyGraph(c, s, layers, edges, act.tr); clickedID != "" {
						if act.OnNavigate != nil {
							act.OnNavigate(state.NavTasks)
						}
						if act.OnSelectTask != nil {
							act.OnSelectTask(clickedID)
						}
					}
				})
			}

			for _, ch := range graph.Cascades {
				chain := ch
				kit.Strip(c, s, kit.ToneAqua, func() {
					text := fmt.Sprintf("[%s] → %s → [%s] → %s", chain.UpstreamName, chain.SharedPath, chain.DownstreamName, chain.DownstreamDest)
					ui.Text(c, text).Font(s.FontMono).FontSize(11.5).TextColor(s.Colors.TextPrimary)
				}, func() {
					if kit.Button(c, s, act.tr("打开上游任务"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnSelectTask != nil {
						act.OnNavigate(state.NavTasks)
						act.OnSelectTask(chain.UpstreamID)
					}
				})
			}

			if len(graph.Rows) == 0 {
				kit.Strip(c, s, kit.ToneNeutral, func() {
					ui.Text(c, act.tr("尚无跨任务路径映射")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextMuted)
				}, nil)
				return
			}

			ui.Column(c).
				WidthPercent(100).
				Background(s.Colors.Surface).
				Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
				Radius(s.Geometry.RadiusMD).
				Clip().
				Children(func() {
					ui.Row(c).
						WidthPercent(100).
						Padding(s.Space(2), s.Space(3)).
						Background(s.Colors.Subtle).
						BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
						BorderColor(s.Colors.BorderHairline).
						Children(func() {
							tableHeaderCell(c, s, act.tr("任务"), 160, false)
							tableHeaderCell(c, s, act.tr("源目录"), 0, false)
							tableHeaderCell(c, s, act.tr("目标目录"), 0, false)
							tableHeaderCell(c, s, act.tr("策略"), 96, false)
							tableHeaderCell(c, s, act.tr("关系状态"), 110, false)
						})

					for i, r := range graph.Rows {
						bg := s.Colors.Surface
						if r.CascadeRole != "" {
							bg = s.Colors.AquaSoft
						}
						borderB := s.Geometry.BorderWidth
						if i == len(graph.Rows)-1 {
							borderB = 0
						}
						ui.Row(c).
							WidthPercent(100).
							Padding(s.Space(2), s.Space(3)).
							Background(bg).
							BorderWidth(0, 0, borderB, 0).
							BorderColor(s.Colors.BorderHairline).
							AlignItems(ui.Center).
							Gap(s.Space(2)).
							Children(func() {
								ui.Text(c, r.TaskName).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.TextPrimary).Width(160).SingleLine().Ellipsis("…")
								ui.Text(c, r.SourcePath).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextSecondary).Grow(1).Basis(0).SingleLine().TruncateMiddle()
								ui.Text(c, r.TargetPath).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextSecondary).Grow(1).Basis(0).SingleLine().TruncateMiddle()
								ui.Row(c).Width(96).Children(func() {
									tone := kit.ToneNeutral
									if r.Strategy == taskconfig.Move {
										tone = kit.ToneMove
									} else if r.Strategy == taskconfig.Mirror {
										tone = kit.ToneDanger
									}
									kit.Tag(c, s, string(r.Strategy), tone, false)
								})
								ui.Row(c).Width(110).Children(func() {
									switch {
									case r.OverlapWarn:
										kit.Tag(c, s, act.tr("路径重叠"), kit.ToneDanger, false)
									case r.CascadeRole == "upstream":
										kit.Tag(c, s, act.tr("级联上游"), kit.ToneMove, false)
									case r.CascadeRole == "downstream":
										kit.Tag(c, s, act.tr("级联下游"), kit.ToneMove, false)
									case r.CascadeRole == "both":
										kit.Tag(c, s, act.tr("级联节点"), kit.ToneMove, false)
									default:
										kit.Tag(c, s, act.tr("路径独立"), kit.ToneSuccess, false)
									}
								})
							})
					}
				})
		})
	})
}
