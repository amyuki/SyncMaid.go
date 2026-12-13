package widgets

import (
	"fmt"
	"time"

	"syncmaid/internal/appcore"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// TriggerControl renders trigger mode switching plus inline Cron / Watch settle configuration.
func TriggerControl(c *ui.Context, s *theme.Spec, draft *state.TaskDraft, T func(string) string) {
	if draft == nil {
		return
	}
	trigIdx := int(draft.TriggerKind)
	ui.Column(c).WidthPercent(100).Gap(s.Space(1.5)).Children(func() {
		kit.FieldLabel(c, s, T("触发方式"), "", "")
		seg := kit.Segmented(c, s, &trigIdx, []string{T("手动"), T("定时"), T("监视")}, true, draft.HasUnknownFields, draft.HasUnknownFields, draft.HasUnknownFields)
		if seg.Changed() && !draft.HasUnknownFields {
			draft.TriggerKind = state.TriggerKind(trigIdx)
			draft.Dirty = true
		}

		switch draft.TriggerKind {
		case state.TriggerScheduled:
			_, next, err := appcore.ParseScheduled(draft.CronExpr, time.Now())
			ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
				kit.FieldLabel(
					c, s,
					T("Cron 表达式 (5 段)"),
					T("Cron 5 段本地时间格式"),
					T("分 时 日 月 周（0-6，0=周日）。不支持秒、年、? 或 TZ=；休眠错过不补跑。"),
				)
				in := kit.TextInput(c, s, &draft.CronExpr, kit.InputOpts{
					Mono:     true,
					ReadOnly: draft.HasUnknownFields,
					HasError: err != nil,
					Label:    T("Cron 表达式 (5 段)"),
				})
				if in.Changed() {
					draft.Dirty = true
				}
				statusText := ""
				statusColor := s.Colors.TextMuted
				if err != nil {
					statusText = err.Error()
					statusColor = s.Colors.Danger
				} else {
					statusText = fmt.Sprintf("%s %s", T("下次执行："), next.Format("2006-01-02 15:04"))
				}
				ui.Text(c, statusText).
					Font(s.FontMono).
					FontFeatures("tnum").
					FontSize(11).
					TextColor(statusColor).
					SingleLine().
					Ellipsis("…")
			})

		case state.TriggerWatch:
			ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
				kit.FieldLabel(
					c, s,
					T("静默等待 (1-600s)"),
					T("目录监视防抖窗口"),
					T("连续变更会重置计时，仅在安静期结束后合并执行一次；网络共享每 5s 轮询。"),
				)
				in := kit.NumberUnitInput(c, s, &draft.SettleSeconds, "s", 132, false)
				in.Label(T("静默等待 (1-600s)"))
				if in.Changed() {
					draft.Dirty = true
				}
			})
		}
	})
}
