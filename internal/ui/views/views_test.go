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

func testActions(st *state.AppState) Actions {
	return Actions{
		T:      func(s string) string { return s },
		Lookup: func(s string) string { return s },
		OnNavigate: func(nav state.NavSection) {
			st.ActiveNav = nav
		},
		OnSelectTask: func(id taskconfig.ID) {
			st.SelectTask(id)
		},
		OnToggleEditTask: func() {
			if !st.IsLiveRunning() {
				st.EditingTaskInfo = !st.EditingTaskInfo
			}
		},
		OnToggleEditDest: func(destID taskconfig.ID) {
			if st.IsLiveRunning() {
				return
			}
			if st.EditingDestID == destID {
				st.EditingDestID = ""
			} else {
				st.EditingDestID = destID
			}
		},
		OnJumpToHistoryRun: func(taskID, runID taskconfig.ID) {
			st.HistoryFilter.TaskID = taskID
			st.HistoryFilter.SelectedRunID = runID
			st.ActiveNav = state.NavHistory
		},
		OnCloseDryRun: func() {
			st.DryRun.Active = false
		},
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
			{
				ID:         "t2",
				Name:       "Downstream Cold",
				Kind:       taskconfig.Sync,
				SourcePath: `\\NAS\Work`,
				Trigger:    taskconfig.Trigger{Kind: "manual"},
				Destinations: []taskconfig.Destination{
					{ID: "d2", Name: "Cold", Target: taskconfig.Target{Kind: "local", Path: `\\NAS\Cold`}, Strategy: taskconfig.AddOnly},
				},
			},
		},
	}
	st.ForceSelectTask("t1")
	st.History = appcore.RunHistoryData{
		Latest: map[taskconfig.ID]appcore.RunRecord{
			"t1": {ID: "run1", TaskID: "t1", Name: "Workspace Mirror", Outcome: appcore.OutcomeFailed, Error: "access denied", Started: time.Now()},
		},
		Recent: []appcore.RunRecord{
			{ID: "run1", TaskID: "t1", Name: "Workspace Mirror", Outcome: appcore.OutcomeFailed, Error: "access denied", Started: time.Now()},
		},
	}

	act := testActions(st)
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
			// Titlebar must NOT show 0px/4px buttons outside Settings
			if nav != state.NavSettings && (tester.HasText("0px") || tester.HasText("4px")) {
				t.Fatalf("titlebar must not contain theme/geometry toggles on nav=%d", nav)
			}
		}
	}

	// Summary-first + Last-run jump + In-place edit toggle + Topology click
	st.ActiveNav = state.NavTasks
	tester := ui.NewTester(func(c *ui.Context) {
		RenderApp(c, spec, st, act)
	}, 1200, 760)
	tester.Frame()

	if !tester.HasText("上次运行：失败") || !tester.HasText("查看记录 →") {
		t.Fatalf("expected last run result strip in summary-first workbench")
	}

	// Click 编辑任务 to toggle in-place task editor
	if err := tester.Click("编辑任务"); err != nil {
		t.Fatalf("click 编辑任务: %v", err)
	}
	tester.Frame()
	if !st.EditingTaskInfo || !tester.HasText("编辑任务基本信息") {
		t.Fatalf("expected in-place task info editor to open")
	}

	// Click 查看记录 → to jump to History with SelectedRunID
	if err := tester.Click("查看记录 →"); err != nil {
		t.Fatalf("click 查看记录 →: %v", err)
	}
	tester.Frame()
	if st.ActiveNav != state.NavHistory || st.HistoryFilter.SelectedRunID != "run1" {
		t.Fatalf("expected jump to NavHistory run1, got nav=%v run=%q", st.ActiveNav, st.HistoryFilter.SelectedRunID)
	}

	// Topology node click -> navigates to NavTasks and selects Downstream Cold
	st.ActiveNav = state.NavTopology
	tester.Frame()
	if err := tester.Click("Downstream Cold"); err != nil {
		t.Fatalf("click Topology node Downstream Cold: %v", err)
	}
	tester.Frame()
	if st.ActiveNav != state.NavTasks || st.SelectedTaskID != "t2" {
		t.Fatalf("expected topology click to select t2 in NavTasks, got nav=%v task=%q", st.ActiveNav, st.SelectedTaskID)
	}

	// Split-pane Dry-Run Preview stays mounted alongside Workbench and uses 关闭预览
	st.DryRun = state.DryRunState{
		Active:   true,
		TaskID:   "t1",
		TaskName: "Workspace Mirror",
		Preview: &appcore.RoutePreview{
			SourceFiles: 12,
			FolderCount: 3,
			TotalBytes:  1024,
		},
	}
	tester.Frame()
	if !tester.HasText("Downstream Cold") || !tester.HasText("源目录过滤预览") || !tester.HasText("关闭预览") {
		t.Fatalf("expected split-pane workbench + dry-run preview with 关闭预览")
	}
	if tester.HasText("返回编辑") {
		t.Fatalf("dry-run preview must not display 返回编辑")
	}
	if err := tester.Click("关闭预览"); err != nil {
		t.Fatalf("click 关闭预览: %v", err)
	}
	tester.Frame()
	if st.DryRun.Active {
		t.Fatalf("expected DryRun.Active=false after clicking 关闭预览")
	}

	// Plate 02 (LiveRun) locks editing + Plate 07 (Mirror Modal)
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
	tester.Frame()
	if !tester.HasText("WAITING CONFIRM") || !tester.HasText("任务运行中，已锁定任务与目标编辑及保存。") {
		t.Fatalf("expected Mirror confirmation modal and run-time edit lock banner")
	}
}
