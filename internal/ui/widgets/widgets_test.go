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

	tasks := []taskconfig.Task{
		{
			ID:         "t1",
			Name:       "Upstream Move",
			Kind:       taskconfig.Moving,
			SourcePath: `C:\Downloads`,
			Destinations: []taskconfig.Destination{
				{ID: "d1", Name: "Stage", Target: taskconfig.Target{Kind: "local", Path: `E:\Stage`}, Strategy: taskconfig.Move},
			},
		},
		{
			ID:         "t2",
			Name:       "Downstream Sync",
			Kind:       taskconfig.Sync,
			SourcePath: `E:\Stage`,
			Destinations: []taskconfig.Destination{
				{ID: "d2", Name: "Cold", Target: taskconfig.Target{Kind: "local", Path: `\\NAS\Cold`}, Strategy: taskconfig.AddOnly},
			},
		},
	}
	layers, edges := state.BuildTopologyLayers(tasks)

	stopClicked := false
	expanded := false
	var clickedNode taskconfig.ID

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
				ev := DestinationBlock(c, spec, 0, 1, draft.Kind, &draft.Destinations[0], expanded, true, identityT)
				if ev.ToggleEdit {
					expanded = !expanded
				}
				MirrorDiffTable(c, spec, preview, identityT)
				if id := TopologyGraph(c, spec, layers, edges, identityT); id != "" {
					clickedNode = id
				}
			})
		})
	}, 1000, 900)

	tester.Frame()
	if !tester.HasText("Docs Mirror") || !tester.HasText("Target 01") {
		t.Fatalf("expected TaskRow and DestinationBlock text")
	}
	if tester.HasText("▶") {
		t.Fatalf("TaskRow must not render redundant triangle run button")
	}
	if err := tester.Click("编辑"); err != nil {
		t.Fatalf("click 编辑 on collapsed DestinationBlock: %v", err)
	}
	tester.Frame()
	if !expanded || !tester.HasText("目标目录路径") {
		t.Fatalf("expected DestinationBlock to expand in-place")
	}
	if err := tester.Click("停止"); err != nil {
		t.Fatalf("click Stop in TelemetryBar: %v", err)
	}
	if !stopClicked {
		t.Fatalf("expected Stop click callback")
	}
	if err := tester.Click("Downstream Sync"); err != nil {
		t.Fatalf("click TopologyGraph node: %v", err)
	}
	if clickedNode != "t2" {
		t.Fatalf("expected clickedNode=t2, got %q", clickedNode)
	}
}
