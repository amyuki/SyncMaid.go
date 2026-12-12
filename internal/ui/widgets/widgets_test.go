package widgets

import (
	"testing"
	"time"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

func identityT(s string) string { return s }

func TestWidgetsHeadless(t *testing.T) {
	spec := theme.NewSpec(false, theme.SwissLight(), theme.SwissSharpGeometry())
	draft := state.NewEmptyTaskDraft()
	draft.Name = "Docs Mirror"
	draft.AddDestination()

	snap := &appcore.LiveRunSnapshot{
		Active:           true,
		TaskName:         "Docs Mirror",
		CurrentDestIndex: 1,
		TotalDests:       2,
		CurrentDestName:  "NAS",
		CurrentPath:      `Assets\KeyVisual.psd`,
		Fraction:         0.5,
		ByteRateBps:      1024 * 1024 * 50,
		HasETA:           true,
		ETA:              14 * time.Second,
		Elapsed:          10 * time.Second,
	}

	preview := syncengine.MirrorPreview{
		Name:        "NAS",
		Target:      `\\NAS\Archive`,
		Mode:        taskconfig.Permanent,
		TargetFiles: 100,
		Threshold:   0.5,
		Paths:       []string{"a.txt", "b.txt"},
	}

	stopClicked := false
	tester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(spec.ToMyGoTheme())
		ui.Scroll(c).WidthPercent(100).HeightPercent(100).Children(func() {
			ui.Column(c).Padding(12).Gap(12).Children(func() {
				TaskRow(c, spec, TaskRowProps{
					Task:        taskconfig.Task{ID: "t1", Name: "Docs Mirror", Kind: taskconfig.Sync},
					Active:      true,
					Dirty:       true,
					TriggerText: "手动",
					T:           identityT,
				})
				if TelemetryBar(c, spec, snap, identityT) {
					stopClicked = true
				}
				TriggerControl(c, spec, draft, identityT)
				DestinationBlock(c, spec, 0, 1, draft.Kind, &draft.Destinations[0], identityT)
				MirrorDiffTable(c, spec, preview, identityT)
			})
		})
	}, 1000, 760)

	tester.Frame()
	if !tester.HasText("Docs Mirror") || !tester.HasText("Target 01") {
		t.Fatalf("expected TaskRow and DestinationBlock text")
	}
	if err := tester.Click("停止"); err != nil {
		t.Fatalf("click Stop in TelemetryBar: %v", err)
	}
	if !stopClicked {
		t.Fatalf("expected Stop click callback")
	}
}
