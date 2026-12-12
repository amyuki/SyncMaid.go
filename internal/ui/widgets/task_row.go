package widgets

import (
	"fmt"

	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// TaskRowProps supplies display data for a single task list row.
type TaskRowProps struct {
	Task        taskconfig.Task
	Active      bool
	Dirty       bool
	Running     bool
	LastOutcome appcore.OutcomeState
	LastTime    string
	HasLastRun  bool
	TriggerText string
	T           func(string) string
}

// TaskRowEvents captures user interactions triggered inside a TaskRow.
type TaskRowEvents struct {
	Selected bool
}

// TaskRow renders a Swiss task list row with a 3px Aqua Splash active left edge.
func TaskRow(c *ui.Context, s *theme.Spec, p TaskRowProps) TaskRowEvents {
	var ev TaskRowEvents

	row := ui.ButtonBase(c).
		Key(p.Task.ID).
		WidthPercent(100).
		Padding(s.Space(2.5), s.Space(3)).
		BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
		BorderColor(s.Colors.BorderHairline).
		Cursor(ui.CursorPointer).
		Transition(s.Motion.ColorHover).
		Label(p.Task.Name)

	bg := s.Colors.Surface
	if p.Active || row.Hovered() {
		bg = s.Colors.Subtle
	}
	row.Background(bg)
	if p.Active {
		row.ZIndex(2)
	}

	kindText := "SYNC"
	kindTone := kit.ToneNeutral
	if p.Task.Kind == taskconfig.Moving {
		kindText = "MOVE"
		kindTone = kit.ToneMove
	}

	dotTone := kit.ToneNeutral
	if p.Running {
		dotTone = kit.ToneAqua
	} else if p.HasLastRun {
		switch p.LastOutcome {
		case appcore.OutcomeSucceeded:
			dotTone = kit.ToneSuccess
		case appcore.OutcomeFailed:
			dotTone = kit.ToneDanger
		case appcore.OutcomeStopped:
			dotTone = kit.ToneWarn
		}
	}

	row.Children(func() {
		if p.Active {
			ui.Box(c).
				Key("active-indicator").
				Absolute().
				Left(0).
				Top(0).
				Bottom(0).
				Width(s.Geometry.ActiveBarWidth).
				Background(s.Colors.Aqua).
				Transition(s.Motion.ActiveBarMatch("task-list"))
		}
		ui.Column(c).WidthPercent(100).Gap(s.Space(1.25)).Children(func() {
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(1.5)).Children(func() {
				ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Center).Gap(s.Space(1.5)).Children(func() {
					if p.Dirty {
						kit.StatusDot(c, s, kit.ToneWarn)
					}
					ui.Text(c, p.Task.Name).
						Font(s.FontSans).
						FontSize(12.5).
						FontWeight(600).
						TextColor(s.Colors.TextPrimary).
						SingleLine().
						Ellipsis("…")
				})
				kit.Tag(c, s, kindText, kindTone, false)
			})
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(1.5)).Children(func() {
				meta := fmt.Sprintf("%s · %d %s", p.TriggerText, len(p.Task.Destinations), p.T("目标"))
				ui.Text(c, meta).
					Font(s.FontSans).
					FontSize(11).
					TextColor(s.Colors.TextMuted).
					SingleLine().
					Ellipsis("…")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(s.Space(1.25)).Children(func() {
					kit.StatusDot(c, s, dotTone)
					timeLabel := "—"
					if p.Running {
						timeLabel = p.T("运行中")
					} else if p.HasLastRun && p.LastTime != "" {
						timeLabel = p.LastTime
					}
					ui.Text(c, timeLabel).
						Font(s.FontMono).
						FontFeatures("tnum").
						FontSize(11).
						TextColor(s.Colors.TextMuted).
						SingleLine()
				})
			})
		})
	})

	if row.Clicked() {
		ev.Selected = true
	}
	return ev
}
