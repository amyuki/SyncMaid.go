package views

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

func testActions() Actions {
	return Actions{
		T:      func(s string) string { return s },
		Lookup: func(s string) string { return s },
	}
}

func TestAllSevenPlatesHeadlessResponsive(t *testing.T) {
	spec := theme.NewSpec(false, theme.SwissLight(), theme.SwissSharpGeometry())
	st := state.NewAppState(`D:\Tools\SyncMaid\Data`, "v0.2.0")
	st.Library = &appcore.SavedTaskLibrary{
		Tasks: []taskconfig.Task{
			{
				ID:         "t1",
				Name:       "Workspace Mirror",
				Kind:       taskconfig.Sync,
				SourcePath: `D:\Work`,
				Trigger:    taskconfig.Trigger{Kind: "manual"},
				Destinations: []taskconfig.Destination{
					{ID: "d1", Name: "NAS", Target: taskconfig.Target{Kind: "local", Path: `\\NAS\Work`}, Strategy: taskconfig.Mirror, DeleteMode: taskconfig.Permanent, MassDeleteThreshold: 0.5},
				},
			},
		},
	}
	st.ForceSelectTask("t1")
	st.History = appcore.RunHistoryData{
		Recent: []appcore.RunRecord{
			{ID: "run1", TaskID: "t1", Name: "Workspace Mirror", Outcome: appcore.OutcomeFailed, Error: "access denied", Started: time.Now()},
		},
	}

	act := testActions()
	for _, size := range [][2]int{{1200, 760}, {960, 640}} {
		for _, nav := range []state.NavSection{state.NavTasks, state.NavHistory, state.NavTopology, state.NavSettings} {
			st.ActiveNav = nav
			tester := ui.NewTester(func(c *ui.Context) {
				RenderApp(c, spec, st, act)
			}, size[0], size[1])
			tester.Frame()
			if !tester.HasText("SyncMaid") {
				t.Fatalf("missing brand title at %dx%d nav=%d", size[0], size[1], nav)
			}
		}
	}

	// Plate 02 (LiveRun) + Plate 07 (Mirror Modal)
	st.ActiveNav = state.NavTasks
	st.LiveRun = &appcore.LiveRunSnapshot{
		Active:           true,
		TaskName:         "Workspace Mirror",
		CurrentDestIndex: 1,
		TotalDests:       1,
		CurrentDestName:  "NAS",
		Fraction:         0.4,
	}
	st.Modal = state.ModalState{
		Kind: state.ModalMirrorConfirm,
		MirrorPreview: syncengine.MirrorPreview{
			Name:        "NAS",
			Target:      `\\NAS\Work`,
			Mode:        taskconfig.Permanent,
			TargetFiles: 100,
			Threshold:   0.5,
			Paths:       []string{"old/a.txt"},
		},
	}
	tester := ui.NewTester(func(c *ui.Context) {
		RenderApp(c, spec, st, act)
	}, 1200, 760)
	tester.Frame()
	if !tester.HasText("WAITING CONFIRM") || !tester.HasText("old/a.txt") {
		t.Fatalf("expected Mirror confirmation modal content")
	}
}
