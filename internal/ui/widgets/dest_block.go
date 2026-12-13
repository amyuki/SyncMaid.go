package widgets

import (
	"fmt"

	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// DestEvents reports action requests triggered inside DestinationBlock.
type DestEvents struct {
	ToggleEdit   bool
	MoveUp       bool
	MoveDown     bool
	Duplicate    bool
	Remove       bool
	BrowseTarget bool
	OpenRegex    bool
	Changed      bool
}

// DestinationBlock renders one ordered destination card in either collapsed summary mode
// or expanded in-place editor mode.
func DestinationBlock(c *ui.Context, s *theme.Spec, idx int, total int, taskKind taskconfig.TaskKind, dd *state.DestDraft, expanded bool, canEdit bool, T func(string) string) DestEvents {
	var ev DestEvents
	if dd == nil {
		return ev
	}

	stratLabel := "ADD-ONLY"
	stratTone := kit.ToneAqua
	switch dd.Strategy {
	case taskconfig.Mirror:
		stratLabel = "MIRROR"
		stratTone = kit.ToneDanger
	case taskconfig.Move:
		stratLabel = "MOVE"
		stratTone = kit.ToneMove
	}

	showEditor := expanded && canEdit

	headBg := s.Colors.Surface
	headBorderB := float32(0)
	if showEditor {
		headBg = s.Colors.Subtle
		headBorderB = s.Geometry.BorderWidth
	}

	ui.Column(c).
		Key(dd.ID).
		WidthPercent(100).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Clip().
		Transition(s.Motion.LayoutShift).
		Children(func() {
			// Header (Summary bar + edit/reorder/delete actions)
			ui.Row(c).
				WidthPercent(100).
				Padding(s.Space(2), s.Space(3)).
				Background(headBg).
				BorderWidth(0, 0, headBorderB, 0).
				BorderColor(s.Colors.BorderHairline).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Gap(s.Space(2)).
				Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Grow(1).Basis(0).Children(func() {
						ui.Row(c).
							Padding(2, 6).
							Background(s.Colors.Canvas).
							Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
							Radius(s.Geometry.RadiusSM).
							Children(func() {
								ui.Text(c, fmt.Sprintf("%02d", idx+1)).
									Font(s.FontMono).
									FontFeatures("tnum").
									FontSize(11).
									Bold().
									TextColor(s.Colors.TextSecondary)
							})
						ui.Text(c, dd.Name).
							Font(s.FontSans).
							FontSize(12.5).
							Bold().
							TextColor(s.Colors.TextPrimary).
							SingleLine().
							Ellipsis("…")
						kit.Tag(c, s, stratLabel, stratTone, false)
						if dd.VerifyContents {
							kit.Tag(c, s, "SHA-256", kit.ToneSuccess, false)
						}
						if dd.RegexNeedsReview {
							kit.Tag(c, s, T("正则未复核"), kit.ToneWarn, false)
						}
						if dd.Strategy == taskconfig.Mirror && dd.RecycleSupportChecked && !dd.RecycleSupported {
							kit.Tag(c, s, T("卷不支持回收站"), kit.ToneWarn, false)
						}
						if !showEditor {
							ui.Text(c, destSummaryText(dd, T)).
								Font(s.FontMono).
								FontSize(11).
								TextColor(s.Colors.TextMuted).
								SingleLine().
								TruncateMiddle().
								Grow(1).
								Basis(0)
						}
					})
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(s.Space(1)).Children(func() {
						if dd.RegexNeedsReview {
							if kit.Button(c, s, T("复核正则"), kit.BtnSecondary, kit.ButtonOpts{Small: true, Disabled: !canEdit}).Clicked() {
								ev.OpenRegex = true
							}
						}
						editLabel := T("编辑")
						if showEditor {
							editLabel = T("收起")
						}
						if kit.Button(c, s, editLabel, kit.BtnSecondary, kit.ButtonOpts{Small: true, Disabled: !canEdit}).Clicked() {
							ev.ToggleEdit = true
						}
						if kit.Button(c, s, "↑", kit.BtnGhost, kit.ButtonOpts{Small: true, IconOnly: true, Disabled: !canEdit || idx == 0, Label: "Move Up"}).Clicked() {
							ev.MoveUp = true
						}
						if kit.Button(c, s, "↓", kit.BtnGhost, kit.ButtonOpts{Small: true, IconOnly: true, Disabled: !canEdit || idx >= total-1, Label: "Move Down"}).Clicked() {
							ev.MoveDown = true
						}
						if kit.Button(c, s, "⧉", kit.BtnGhost, kit.ButtonOpts{Small: true, IconOnly: true, Disabled: !canEdit, Label: "Duplicate"}).Clicked() {
							ev.Duplicate = true
						}
						if kit.Button(c, s, "✕", kit.BtnDangerOutline, kit.ButtonOpts{Small: true, IconOnly: true, Disabled: !canEdit, Label: "Remove"}).Clicked() {
							ev.Remove = true
						}
					})
				})

			if !showEditor {
				return
			}

			// Expanded In-Place Editor Body
			ui.Column(c).Key("dest-editor").WidthPercent(100).Padding(s.Space(3)).Gap(s.Space(2.5)).Transition(s.Motion.PanelCollapse).Children(func() {
				// Row 1: Dest name & Target path
				ui.Row(c).WidthPercent(100).Gap(s.Space(2.5)).AlignItems(ui.End).Children(func() {
					ui.Column(c).Width(180).Gap(s.Space(1)).Children(func() {
						kit.FieldLabel(c, s, T("目标名称"), "", "")
						if kit.TextInput(c, s, &dd.Name, kit.InputOpts{ReadOnly: !canEdit, Label: T("目标名称")}).Changed() {
							ev.Changed = true
						}
					})
					ui.Column(c).Grow(1).Basis(0).Gap(s.Space(1)).Children(func() {
						kit.FieldLabel(c, s, T("目标目录路径"), "", "")
						in, btn := kit.PathInput(c, s, &dd.TargetPath, T("浏览…"), !canEdit, false)
						in.Label(T("目标目录路径"))
						if in.Changed() {
							ev.Changed = true
						}
						if btn.Clicked() {
							ev.BrowseTarget = true
						}
					})
				})

				// Row 2: Strategy & Options
				ui.Row(c).WidthPercent(100).Gap(s.Space(3)).AlignItems(ui.End).Wrap().Children(func() {
					if taskKind == taskconfig.Sync {
						stratIdx := 0
						if dd.Strategy == taskconfig.Mirror {
							stratIdx = 1
						}
						ui.Column(c).Gap(s.Space(1)).Children(func() {
							kit.FieldLabel(c, s, T("同步策略"), "", "")
							seg := kit.Segmented(c, s, &stratIdx, []string{"Add-only", "Mirror"}, false, !canEdit, !canEdit)
							if seg.Changed() && canEdit {
								if stratIdx == 1 {
									dd.Strategy = taskconfig.Mirror
								} else {
									dd.Strategy = taskconfig.AddOnly
								}
								ev.Changed = true
							}
						})
					}

					ui.Row(c).Height(s.Geometry.ControlHeight).AlignItems(ui.Center).Children(func() {
						if kit.Switch(c, s, &dd.VerifyContents, T("SHA-256 写入校验")).Changed() {
							ev.Changed = true
						}
					})

					if dd.Strategy == taskconfig.Mirror {
						delOpts := []kit.SelectOption[taskconfig.DeleteMode]{
							{Value: taskconfig.Recycle, Label: T("移至回收站 (Recycle)")},
							{Value: taskconfig.Permanent, Label: T("永久删除 (Permanent)")},
						}
						ui.Column(c).Width(190).Gap(s.Space(1)).Children(func() {
							kit.FieldLabel(c, s, T("删除方式"), T("回收站与永久删除"), T("网络共享、移动盘及 FAT/exFAT 卷不支持回收站，运行时若选回收站会被安全拦截。"))
							if kit.Select(c, s, &dd.DeleteMode, delOpts, 190, false).Changed() {
								ev.Changed = true
							}
						})

						ui.Column(c).Gap(s.Space(1)).Children(func() {
							kit.FieldLabel(c, s, T("删前确认阈值"), T("Mirror 保护机制"), T("目标现存文件 ≥ 10 且待删占比 ≥ 阈值时弹出确认；0% 为关闭，源空始终禁止删。"))
							in := kit.NumberUnitInput(c, s, &dd.ThresholdPct, "%", 96, false)
							in.Label(T("删前确认阈值"))
							if in.Changed() {
								ev.Changed = true
							}
						})
					}

					if taskKind == taskconfig.Moving {
						ui.Row(c).Height(s.Geometry.ControlHeight).AlignItems(ui.Center).Children(func() {
							if kit.Switch(c, s, &dd.FlattenStructure, T("扁平化目录")).Changed() {
								ev.Changed = true
							}
						})
						colOpts := []kit.SelectOption[taskconfig.CollisionPolicy]{
							{Value: taskconfig.Skip, Label: T("冲突：跳过并保留源文件")},
							{Value: taskconfig.Suffix, Label: T("冲突：自动追加数字后缀")},
						}
						ui.Column(c).Width(210).Gap(s.Space(1)).Children(func() {
							kit.FieldLabel(c, s, T("重名策略"), T("Move 首匹配与冲突"), T("Move 按序号路由至首个匹配目标；即使后续跳过或失败，该文件仍归首个匹配目标所有。"))
							if kit.Select(c, s, &dd.CollisionPolicy, colOpts, 210, false).Changed() {
								ev.Changed = true
							}
						})
					}
				})

				// Row 3: FilterTree (locked to All when Mirror)
				if dd.Strategy == taskconfig.Mirror {
					kit.Strip(c, s, kit.ToneNeutral, func() {
						ui.Text(c, T("Mirror 策略固定匹配全部文件 [all]")).
							Font(s.FontMono).
							FontSize(11).
							TextColor(s.Colors.TextSecondary)
					}, nil)
				} else {
					if FilterTree(c, s, &dd.Filter, !canEdit, T) {
						ev.Changed = true
					}
				}
			})
		})
	return ev
}

func destSummaryText(dd *state.DestDraft, T func(string) string) string {
	path := dd.TargetPath
	if path == "" {
		path = "—"
	}
	filterDesc := T("全部文件")
	switch dd.Filter.Mode {
	case appcore.FilterNone:
		filterDesc = T("空规则")
	case appcore.FilterReadOnly:
		filterDesc = T("只读规则")
	case appcore.FilterGrouped:
		rows := 0
		for _, g := range dd.Filter.Groups {
			rows += len(g.Rows)
		}
		filterDesc = fmt.Sprintf("%d %s", rows, T("条规则"))
	}
	if dd.Strategy == taskconfig.Mirror {
		mode := T("回收站")
		if dd.DeleteMode == taskconfig.Permanent {
			mode = T("永久删除")
		}
		return fmt.Sprintf("%s · %s · %s%%", path, mode, dd.ThresholdPct)
	}
	return fmt.Sprintf("%s · %s", path, filterDesc)
}
