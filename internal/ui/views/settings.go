package views

import (
	"fmt"

	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/winutil"

	"github.com/egoist/mygo/ui"
)

func renderSettingsView(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	w, _ := c.Size()
	cols := 2
	if w < 1040 {
		cols = 1
	}

	ui.Scroll(c).WidthPercent(100).HeightPercent(100).Children(func() {
		ui.Column(c).WidthPercent(100).Padding(s.Space(4), s.Space(5)).Gap(s.Space(3.5)).Children(func() {
			kit.SectionBar(c, s, func() {
				ui.Text(c, act.tr("设置")).Font(s.FontSans).FontSize(15).Bold().TextColor(s.Colors.TextPrimary)
			}, func() {
				if st.AppVersion != "" {
					ui.Text(c, fmt.Sprintf("SyncMaid %s", st.AppVersion)).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted)
				}
			})

			if st.SettingsErr != nil {
				kit.Strip(c, s, kit.ToneDanger, func() {
					ui.Text(c, st.SettingsErr.Error()).Font(s.FontSans).FontSize(12).TextColor(s.Colors.Danger)
				}, nil)
			}

			ui.Grid(c).Columns(cols).Gap(s.Space(3.5)).WidthPercent(100).Children(func() {
				// Card 1: General, Language, Tray & Autostart
				kit.Card(c, s, act.tr("常规与托盘行为"), "settings-go.json / locale", func() {
					langOpts := []kit.SelectOption[string]{
						{Value: "", Label: act.tr("跟随系统")},
						{Value: "en", Label: "English (en)"},
						{Value: "ja", Label: "日本語 (ja)"},
						{Value: "zh-Hans", Label: "简体中文 (zh-Hans)"},
						{Value: "zh-Hant", Label: "繁體中文 (zh-Hant)"},
					}
					ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
						kit.FieldLabel(c, s, act.tr("界面语言"), "", "")
						loc := st.LocaleTag
						if kit.Select(c, s, &loc, langOpts, 0, false).Changed() && act.OnSetLocale != nil {
							act.OnSetLocale(loc)
						}
					})

					closeTrayLabel := act.tr("关闭到托盘")
					closeTrayA11y := act.tr("关闭窗口：") + closeTrayLabel
					if kit.Switch(c, s, &st.Settings.CloseToTray, closeTrayLabel, closeTrayA11y).Changed() && act.OnSaveSettings != nil {
						act.OnSaveSettings()
					}

					if kit.Switch(c, s, &st.Settings.StartMinimized, act.tr("启动时最小化到托盘")).Changed() && act.OnSaveSettings != nil {
						act.OnSaveSettings()
					}

					autoOn := st.StartupStatus == winutil.StartupRegistered
					autoDisabled := st.StartupStatus == winutil.StartupForeign
					ui.Row(c).
						WidthPercent(100).
						Padding(s.Space(2), 0, 0, 0).
						BorderWidth(s.Geometry.BorderWidth, 0, 0, 0).
						BorderColor(s.Colors.BorderHairline).
						AlignItems(ui.Center).
						Justify(ui.SpaceBetween).
						Children(func() {
							sw := kit.Switch(c, s, &autoOn, act.tr("Windows 开机自启动"))
							sw.Disabled(autoDisabled)
							if sw.Changed() && !autoDisabled && act.OnToggleAutostart != nil {
								act.OnToggleAutostart(autoOn)
							}
							tone := kit.ToneNeutral
							switch st.StartupStatus {
							case winutil.StartupRegistered:
								tone = kit.ToneSuccess
							case winutil.StartupDisabled, winutil.StartupForeign:
								tone = kit.ToneWarn
							}
							kit.Tag(c, s, string(st.StartupStatus), tone, false)
						})

					// Theme & Geometry quick controls
					ui.Row(c).
						WidthPercent(100).
						Padding(s.Space(2), 0, 0, 0).
						BorderWidth(s.Geometry.BorderWidth, 0, 0, 0).
						BorderColor(s.Colors.BorderHairline).
						AlignItems(ui.Center).
						Justify(ui.SpaceBetween).
						Wrap().
						Gap(s.Space(3)).
						Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
								ui.Text(c, act.tr("外观")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextSecondary).SingleLine()
								themeIdx := 0
								if st.ThemeDark {
									themeIdx = 1
								}
								if kit.Segmented(c, s, &themeIdx, []string{act.tr("浅色"), act.tr("暗色")}, false).Changed() && act.OnToggleTheme != nil {
									act.OnToggleTheme()
								}
							})
							ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
								ui.Text(c, act.tr("圆角")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextSecondary).SingleLine()
								geomIdx := 0
								if st.GeometryModern {
									geomIdx = 1
								}
								if kit.Segmented(c, s, &geomIdx, []string{"0px", "4px"}, false).Changed() && act.OnToggleGeometry != nil {
									act.OnToggleGeometry()
								}
							})
						})
				})

				// Card 2: Portable Data & Legacy Migration
				kit.Card(c, s, act.tr("便携数据与旧版迁移"), "Data/ · Legacy Rust", func() {
					ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
						kit.FieldLabel(c, s, act.tr("便携数据目录"), "", "")
						dataPath := st.DataDir
						_, openBtn := kit.PathInput(c, s, &dataPath, act.tr("打开目录"), true, false)
						// Enable open directory button even though input is readOnly:
						_ = openBtn
					})
					ui.Row(c).WidthPercent(100).Wrap().Gap(s.Space(2)).Children(func() {
						if kit.Button(c, s, act.tr("打开 Data 目录"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnOpenDataDir != nil {
							act.OnOpenDataDir()
						}
						if kit.Button(c, s, act.tr("重载任务与记录"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnReloadTasks != nil {
							act.OnReloadTasks()
						}
						if kit.Button(c, s, act.tr("重载常规设置"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnReloadSettings != nil {
							act.OnReloadSettings()
						}
					})

					ui.Row(c).
						WidthPercent(100).
						Padding(s.Space(2), 0, 0, 0).
						BorderWidth(s.Geometry.BorderWidth, 0, 0, 0).
						BorderColor(s.Colors.BorderHairline).
						Wrap().
						Gap(s.Space(2)).
						Children(func() {
							if kit.Button(c, s, act.tr("导入旧版任务配置…"), kit.BtnSecondary, kit.ButtonOpts{
								Small:    true,
								Disabled: st.LoadErr != nil,
							}).Clicked() && act.OnImportLegacyTasks != nil {
								act.OnImportLegacyTasks()
							}
							if kit.Button(c, s, act.tr("导入旧版 settings.json"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnImportLegacySetting != nil {
								act.OnImportLegacySetting()
							}
							if kit.Button(c, s, act.tr("查看旧版日志"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() && act.OnOpenLegacyLog != nil {
								act.OnOpenLegacyLog()
							}
						})
				})
			})
		})
	})
}
