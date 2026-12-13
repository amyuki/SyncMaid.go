package views

import (
	"fmt"

	"syncmaid/internal/filefilter"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/ui/widgets"

	"github.com/egoist/mygo/ui"
)

func renderModalHost(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	if !st.Modal.Open() {
		return
	}
	open := true

	switch st.Modal.Kind {
	case state.ModalMirrorConfirm:
		el := kit.ModalDialog(c, s, &open, 540, kit.ToneDanger,
			act.tr("Mirror 大规模删前确认"), "WAITING CONFIRM",
			func() {
				widgets.MirrorDiffTable(c, s, st.Modal.MirrorPreview, act.tr)
			},
			func() {
				if kit.Button(c, s, act.tr("拒绝并中止"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnDeclineMirror != nil {
					act.OnDeclineMirror()
				}
				label := fmt.Sprintf("%s (%d)", act.tr("确认执行删除"), len(st.Modal.MirrorPreview.Paths))
				if kit.Button(c, s, label, kit.BtnDanger, kit.ButtonOpts{Small: true}).Clicked() && act.OnConfirmMirror != nil {
					act.OnConfirmMirror()
				}
			},
		)
		if el.Dismissed() && act.OnDeclineMirror != nil {
			act.OnDeclineMirror()
		}

	case state.ModalRegexReview:
		el := kit.ModalDialog(c, s, &open, 560, kit.ToneWarn,
			act.tr("旧版正则迁移人工复核"), string(filefilter.GoRegexpV1),
			func() {
				ui.Column(c).WidthPercent(100).Gap(s.Space(2.5)).Children(func() {
					kit.FieldLabel(c, s, act.tr("Go 正则表达式（默认 (?i)，\\ 自动转为 /）"), "", "")
					kit.TextInput(c, s, &st.Modal.RegexPattern, kit.InputOpts{Mono: true, Label: "RegexPattern"})

					kit.FieldLabel(c, s, act.tr("样本路径（每行 1 条，1-16 条）"), "", "")
					kit.TextInput(c, s, &st.Modal.RegexSamples, kit.InputOpts{Mono: true, Placeholder: `invoices\2026\Q4.pdf`, Label: "RegexSamples"})

					if st.Modal.RegexErr != "" {
						kit.Strip(c, s, kit.ToneDanger, func() {
							ui.Text(c, st.Modal.RegexErr).Font(s.FontMono).FontSize(11).TextColor(s.Colors.Danger)
						}, nil)
					}

					if prev := st.Modal.RegexPreview; prev != nil {
						cost := prev.Cost()
						ui.Text(c, fmt.Sprintf("AST/Inst: %d · Warnings: %d", cost.ProgramInstructions, len(prev.Warnings()))).
							Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(s.Colors.TextMuted)
						for _, smp := range prev.Samples() {
							tone := kit.ToneNeutral
							res := "NO MATCH"
							if smp.Matched {
								tone = kit.ToneSuccess
								res = "MATCHED"
							}
							ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, smp.NormalizedInput).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextPrimary).SingleLine().TruncateMiddle().Grow(1).Basis(0)
								kit.Tag(c, s, res, tone, false)
							})
						}
					}
				})
			},
			func() {
				if kit.Button(c, s, act.tr("取消"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() && act.OnDismissModal != nil {
					act.OnDismissModal()
				}
				if kit.Button(c, s, act.tr("运行样本预览"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnPreviewRegex != nil {
					act.OnPreviewRegex()
				}
				if kit.Button(c, s, act.tr("确认并保存签名"), kit.BtnPrimary, kit.ButtonOpts{Small: true, Disabled: st.Modal.RegexPreview == nil}).Clicked() && act.OnConfirmRegex != nil {
					act.OnConfirmRegex()
				}
			},
		)
		if el.Dismissed() && act.OnDismissModal != nil {
			act.OnDismissModal()
		}

	case state.ModalBackupRecovery:
		el := kit.ModalDialog(c, s, &open, 520, kit.ToneDanger,
			act.tr("配置损坏恢复 (.bak)"), "WRITE BLOCKED",
			func() {
				ui.Column(c).WidthPercent(100).Gap(s.Space(2)).Children(func() {
					kit.Strip(c, s, kit.ToneDanger, func() {
						ui.Text(c, act.tr("主任务配置不可读或已损坏，将先归档主文件为 .rejected-*，再还原有效 .bak 并清理过期正则确认。")).
							Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextPrimary)
					}, nil)
					if st.Modal.LoadErr != nil {
						if tasks, err := st.Modal.LoadErr.BackupTasks(); err == nil {
							ui.Text(c, fmt.Sprintf("%s: %d", act.tr("备份内任务数"), len(tasks))).Font(s.FontMono).FontSize(11.5).TextColor(s.Colors.TextSecondary)
						}
					}
				})
			},
			func() {
				if kit.Button(c, s, act.tr("取消"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnDismissModal != nil {
					act.OnDismissModal()
				}
				if kit.Button(c, s, act.tr("确认从 .bak 恢复"), kit.BtnDanger, kit.ButtonOpts{Small: true}).Clicked() && act.OnRecoverBackup != nil {
					act.OnRecoverBackup()
				}
			},
		)
		if el.Dismissed() && act.OnDismissModal != nil {
			act.OnDismissModal()
		}

	case state.ModalLegacyImport:
		imp := st.Modal.LegacyImport
		taskCount := 0
		issueCount := 0
		if imp != nil {
			taskCount = len(imp.Tasks)
			issueCount = len(imp.Issues)
		}
		el := kit.ModalDialog(c, s, &open, 520, kit.ToneAqua,
			act.tr("旧版配置导入预览"), fmt.Sprintf("%d TASKS", taskCount),
			func() {
				ui.Column(c).WidthPercent(100).Gap(s.Space(2)).Children(func() {
					ui.Text(c, act.tr("非手动触发器将自动转换为「手动」；原旧版配置文件不会被修改。")).
						Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextSecondary)
					if issueCount > 0 {
						kit.Strip(c, s, kit.ToneWarn, func() {
							ui.Text(c, fmt.Sprintf("%s: %d", act.tr("待处理或需复核问题"), issueCount)).Font(s.FontMono).FontSize(11.5).TextColor(s.Colors.Warning)
						}, nil)
					}
					if imp != nil {
						for _, t := range imp.Tasks {
							ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, t.Name).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.TextPrimary)
								kit.Tag(c, s, fmt.Sprintf("%s · %d %s", t.Kind, len(t.Destinations), act.tr("目标")), kit.ToneNeutral, false)
							})
						}
					}
				})
			},
			func() {
				if kit.Button(c, s, act.tr("取消"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnDismissModal != nil {
					act.OnDismissModal()
				}
				if kit.Button(c, s, act.tr("确认追加导入"), kit.BtnPrimary, kit.ButtonOpts{Small: true, Disabled: taskCount == 0}).Clicked() && act.OnConfirmImport != nil {
					act.OnConfirmImport()
				}
			},
		)
		if el.Dismissed() && act.OnDismissModal != nil {
			act.OnDismissModal()
		}

	case state.ModalConfirmDelete:
		el := kit.ModalDialog(c, s, &open, 420, kit.ToneDanger,
			act.tr("确认删除"), "",
			func() {
				ui.Text(c, fmt.Sprintf("%s「%s」？", act.tr("确认永久移除"), st.Modal.DeleteName)).
					Font(s.FontSans).FontSize(12.5).TextColor(s.Colors.TextPrimary)
			},
			func() {
				if kit.Button(c, s, act.tr("取消"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnDismissModal != nil {
					act.OnDismissModal()
				}
				if kit.Button(c, s, act.tr("确认删除"), kit.BtnDanger, kit.ButtonOpts{Small: true}).Clicked() && act.OnConfirmDelete != nil {
					act.OnConfirmDelete()
				}
			},
		)
		if el.Dismissed() && act.OnDismissModal != nil {
			act.OnDismissModal()
		}

	case state.ModalUnsavedGuard:
		el := kit.ModalDialog(c, s, &open, 440, kit.ToneWarn,
			act.tr("未保存更改"), "UNSAVED",
			func() {
				ui.Text(c, act.tr("当前任务存在未保存的修改，继续操作前请先保存或放弃修改。")).
					Font(s.FontSans).FontSize(12.5).TextColor(s.Colors.TextPrimary)
			},
			func() {
				if kit.Button(c, s, act.tr("取消"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() && act.OnDismissModal != nil {
					act.OnDismissModal()
				}
				if kit.Button(c, s, act.tr("放弃修改并继续"), kit.BtnDangerOutline, kit.ButtonOpts{Small: true}).Clicked() && act.OnUnsavedResolve != nil {
					act.OnUnsavedResolve(false)
				}
				if kit.Button(c, s, act.tr("保存并继续"), kit.BtnPrimary, kit.ButtonOpts{Small: true}).Clicked() && act.OnUnsavedResolve != nil {
					act.OnUnsavedResolve(true)
				}
			},
		)
		if el.Dismissed() && act.OnDismissModal != nil {
			act.OnDismissModal()
		}
	}
}
