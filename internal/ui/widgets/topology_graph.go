package widgets

import (
	"fmt"

	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// TopologyGraph renders a layered Swiss relationship diagram with orthogonal cascade connectors
// and clickable task nodes. Returns the clicked TaskID (empty if none).
func TopologyGraph(c *ui.Context, s *theme.Spec, layers [][]state.TopologyNode, edges []state.TopologyEdge, T func(string) string) taskconfig.ID {
	if len(layers) == 0 {
		return ""
	}
	var clickedID taskconfig.ID

	nodeBoxes := map[taskconfig.ID]ui.Rect{}
	graphEl := ui.Row(c).
		WidthPercent(100).
		Padding(s.Space(3)).
		Background(s.Colors.Canvas).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Gap(s.Space(8)).
		AlignItems(ui.Center).
		DrawOver(func(p *ui.Painter, _ ui.Rect) {
			for _, e := range edges {
				fromRect, ok1 := nodeBoxes[e.FromID]
				toRect, ok2 := nodeBoxes[e.ToID]
				if !ok1 || !ok2 {
					continue
				}
				x1 := fromRect.X + fromRect.W
				y1 := fromRect.Y + fromRect.H/2
				x2 := toRect.X
				y2 := toRect.Y + toRect.H/2
				midX := (x1 + x2) / 2

				col := s.Colors.MoveAccent
				p.Line(x1, y1, midX, y1, 2, col)
				p.Line(midX, y1, midX, y2, 2, col)
				p.Line(midX, y2, x2-4, y2, 2, col)
				p.Fill(ui.Rect{X: x2 - 6, Y: y2 - 4, W: 6, H: 8}, col, 0)
			}
		})

	graphEl.Children(func() {
		for li, layer := range layers {
			ui.Column(c).
				Grow(1).
				Basis(0).
				Gap(s.Space(2.5)).
				Children(func() {
					ui.Text(c, fmt.Sprintf("LAYER %02d", li+1)).
						Font(s.FontMono).
						FontSize(10).
						FontWeight(600).
						TextColor(s.Colors.TextMuted)
					for _, node := range layer {
						n := node
						el := topologyNodeCard(c, s, n, T, func(r ui.Rect) {
							nodeBoxes[n.TaskID] = r
						})
						if el.Clicked() {
							clickedID = n.TaskID
						}
					}
				})
		}
	})

	return clickedID
}

func topologyNodeCard(c *ui.Context, s *theme.Spec, n state.TopologyNode, T func(string) string, onPaint func(ui.Rect)) ui.Element {
	accent := s.Colors.Aqua
	if n.OverlapWarn {
		accent = s.Colors.Danger
	} else if n.CascadeRole != "" {
		accent = s.Colors.MoveAccent
	}

	el := ui.ButtonBase(c).
		WidthPercent(100).
		Padding(s.Space(2.25), s.Space(2.5), s.Space(2.25), s.Space(3)).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderStrong).
		Radius(s.Geometry.RadiusMD).
		Cursor(ui.CursorPointer).
		Transition(s.Motion.ColorHover).
		Label(n.TaskName)

	if el.Hovered() {
		el.Background(s.Colors.Subtle).BorderColor(s.Colors.BrandPrimary)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if onPaint != nil {
			onPaint(r)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: s.Geometry.ActiveBarWidth, H: r.H}, accent, 0)
	})

	kindLbl := "SYNC"
	kindTone := kit.ToneNeutral
	if n.TaskKind == taskconfig.Moving {
		kindLbl = "MOVE"
		kindTone = kit.ToneMove
	}

	return el.Children(func() {
		ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(1.5)).Children(func() {
				ui.Text(c, n.TaskName).
					Font(s.FontSans).
					FontSize(12.5).
					Bold().
					TextColor(s.Colors.TextPrimary).
					SingleLine().
					Ellipsis("…").
					Grow(1).
					Basis(0)
				kit.Tag(c, s, fmt.Sprintf("%s · %d %s", kindLbl, n.DestCount, T("目标")), kindTone, false)
			})
			src := n.SourcePath
			if src == "" {
				src = "—"
			}
			ui.Text(c, src).
				Font(s.FontMono).
				FontSize(11).
				TextColor(s.Colors.TextMuted).
				SingleLine().
				TruncateMiddle()
		})
	})
}
