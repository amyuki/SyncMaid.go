package widgets

import (
	"slices"

	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// FilterTree renders appcore.FilterEditor (All / None / Grouped / ReadOnly) and returns true on mutation.
func FilterTree(c *ui.Context, s *theme.Spec, fe *appcore.FilterEditor, readOnly bool, T func(string) string) bool {
	if fe == nil {
		return false
	}
	changed := false

	if fe.Mode == appcore.FilterReadOnly {
		kit.Strip(c, s, kit.ToneWarn, func() {
			ui.Text(c, T("只读过滤规则（含正则或深层组合逻辑，已原样保留）")).
				Font(s.FontMono).
				FontSize(11).
				TextColor(s.Colors.Warning)
		}, nil)
		return false
	}

	modeIdx := 0
	switch fe.Mode {
	case appcore.FilterAll:
		modeIdx = 0
	case appcore.FilterNone:
		modeIdx = 1
	case appcore.FilterGrouped:
		modeIdx = 2
	}

	ui.Column(c).WidthPercent(100).Gap(s.Space(2)).Children(func() {
		ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			seg := kit.Segmented(c, s, &modeIdx, []string{T("全部文件"), T("空规则"), T("结构化规则")}, false, readOnly, readOnly, readOnly)
			if seg.Changed() && !readOnly {
				switch modeIdx {
				case 0:
					fe.Mode = appcore.FilterAll
				case 1:
					fe.Mode = appcore.FilterNone
				case 2:
					fe.Mode = appcore.FilterGrouped
					if len(fe.Groups) == 0 {
						fe.Groups = []appcore.FilterDraftGroup{
							{All: true, Rows: []taskconfig.Rule{taskconfig.ExtensionFilter("pdf")}},
						}
					}
				}
				changed = true
			}
			if fe.Mode == appcore.FilterGrouped && !readOnly {
				if kit.Button(c, s, T("+ 添加规则组"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() {
					fe.Groups = append(fe.Groups, appcore.FilterDraftGroup{
						All:  true,
						Rows: []taskconfig.Rule{taskconfig.ExtensionFilter("")},
					})
					changed = true
				}
			}
		})

		if fe.Mode != appcore.FilterGrouped {
			return
		}

		for gi := 0; gi < len(fe.Groups); gi++ {
			g := &fe.Groups[gi]
			ui.Column(c).
				WidthPercent(100).
				Padding(s.Space(2), s.Space(2.5)).
				Background(s.Colors.Canvas).
				BorderWidth(s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.ActiveBarWidth).
				BorderColor(s.Colors.BorderHairline).
				Radius(s.Geometry.RadiusMD).
				Gap(s.Space(1.5)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: s.Geometry.ActiveBarWidth, H: r.H}, s.Colors.BrandPrimary, 0)
				}).
				Children(func() {
					ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						combIdx := 0
						if g.All {
							combIdx = 1
						}
						seg := kit.Segmented(c, s, &combIdx, []string{"ANY OF (OR)", "ALL OF (AND)"}, false, readOnly, readOnly)
						if seg.Changed() && !readOnly {
							g.All = combIdx == 1
							changed = true
						}
						ui.Row(c).AlignItems(ui.Center).Gap(s.Space(1)).Children(func() {
							if !readOnly {
								if kit.Button(c, s, T("+ 条件"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() {
									g.Rows = append(g.Rows, taskconfig.ExtensionFilter(""))
									changed = true
								}
								if len(fe.Groups) > 1 {
									if kit.Button(c, s, "✕", kit.BtnGhost, kit.ButtonOpts{Small: true, IconOnly: true, Label: "Delete Group"}).Clicked() {
										fe.Groups = slices.Delete(fe.Groups, gi, gi+1)
										changed = true
									}
								}
							}
						})
					})

					for ri := 0; ri < len(g.Rows); ri++ {
						if filterRuleRow(c, s, &g.Rows[ri], readOnly, func() {
							g.Rows = slices.Delete(g.Rows, ri, ri+1)
							changed = true
						}) {
							changed = true
						}
					}
				})
		}
	})
	return changed
}

func filterRuleRow(c *ui.Context, s *theme.Spec, r *taskconfig.Rule, readOnly bool, onRemove func()) bool {
	changed := false
	isNot := r.Kind == "not" && r.Rule != nil
	leaf := r
	if isNot {
		leaf = r.Rule
	}

	kindOpts := []kit.SelectOption[string]{
		{Value: "extension", Label: "扩展名"},
		{Value: "path", Label: "路径前缀"},
		{Value: "wildcard", Label: "通配符"},
	}
	kindVal := leaf.Kind
	if kindVal != "extension" && kindVal != "path" && kindVal != "wildcard" {
		kindVal = "extension"
	}

	val := ""
	switch kindVal {
	case "extension":
		if leaf.Extension != nil {
			val = *leaf.Extension
		}
	case "path":
		if leaf.Prefix != nil {
			val = *leaf.Prefix
		}
	case "wildcard":
		if leaf.Pattern != nil {
			val = *leaf.Pattern
		}
	}

	ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Gap(s.Space(1.5)).Children(func() {
		notVariant := kit.BtnSecondary
		if isNot {
			notVariant = kit.BtnDangerOutline
		}
		if kit.Button(c, s, "NOT", notVariant, kit.ButtonOpts{Small: true, Disabled: readOnly}).Clicked() {
			if isNot {
				*r = leaf.Clone()
			} else {
				inner := leaf.Clone()
				*r = taskconfig.Rule{Kind: "not", Rule: &inner}
			}
			changed = true
		}

		if kit.Select(c, s, &kindVal, kindOpts, 106, true).Changed() && !readOnly {
			switch kindVal {
			case "extension":
				*leaf = taskconfig.ExtensionFilter(val)
			case "path":
				*leaf = taskconfig.PathFilter(val)
			case "wildcard":
				*leaf = taskconfig.WildcardFilter(val)
			}
			changed = true
		}

		if kit.TextInput(c, s, &val, kit.InputOpts{Mono: true, Small: true, ReadOnly: readOnly, Label: "filter-rule-value"}).Changed() {
			v := val
			switch kindVal {
			case "extension":
				leaf.Extension = &v
				leaf.Prefix = nil
				leaf.Pattern = nil
			case "path":
				leaf.Prefix = &v
				leaf.Extension = nil
				leaf.Pattern = nil
			case "wildcard":
				leaf.Pattern = &v
				leaf.Extension = nil
				leaf.Prefix = nil
			}
			changed = true
		}

		if !readOnly {
			if kit.Button(c, s, "✕", kit.BtnGhost, kit.ButtonOpts{Small: true, IconOnly: true, Label: "Remove Rule"}).Clicked() {
				onRemove()
			}
		}
	})
	return changed
}
