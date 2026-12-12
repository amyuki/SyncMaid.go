package state

import (
	"testing"
	"time"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
)

func TestDraftLifecycleAndMirrorConstraint(t *testing.T) {
	d := NewEmptyTaskDraft()
	d.Name = "Docs"
	d.SourcePath = `D:\Source`
	d.AddDestination()
	if len(d.Destinations) != 1 {
		t.Fatalf("expected 1 destination")
	}
	if d.CanSwitchKind() {
		t.Fatalf("expected CanSwitchKind=false when destinations exist")
	}

	// Switch destination to Mirror -> forces FilterAll
	d.SetDestStrategy(0, taskconfig.Mirror)
	if d.Destinations[0].Filter.Mode != appcore.FilterAll {
		t.Fatalf("expected Mirror strategy to enforce FilterAll")
	}

	d.Destinations[0].TargetPath = `E:\Target`
	if err := d.Validate(nil); err != nil {
		t.Fatalf("expected valid draft, got %v", err)
	}

	// Duplicate and reorder
	d.DuplicateDestination(0)
	if len(d.Destinations) != 2 {
		t.Fatalf("expected 2 destinations after duplicate")
	}
	firstID := d.Destinations[0].ID
	d.MoveDestination(0, 1)
	if d.Destinations[1].ID != firstID {
		t.Fatalf("expected destination 0 to move to index 1")
	}
}

func TestUnsavedGuardAndMirrorModal(t *testing.T) {
	s := NewAppState(`D:\Data`, "v0.2.0")
	s.Draft = NewEmptyTaskDraft()
	s.Draft.Dirty = true

	if ok := s.SelectTask("other-id"); ok {
		t.Fatalf("expected SelectTask to block when Draft is dirty")
	}
	if s.Modal.Kind != ModalUnsavedGuard {
		t.Fatalf("expected ModalUnsavedGuard, got %v", s.Modal.Kind)
	}

	ch := make(chan error, 1)
	s.Modal = ModalState{
		Kind:        ModalMirrorConfirm,
		MirrorReply: ch,
	}
	s.Modal.DeclineMirror()
	if err := <-ch; err != syncengine.ErrMirrorDeclined {
		t.Fatalf("expected ErrMirrorDeclined, got %v", err)
	}
	if s.Modal.Open() {
		t.Fatalf("expected modal closed after DeclineMirror")
	}
}

func TestBuildTopologyDetectsCascade(t *testing.T) {
	tasks := []taskconfig.Task{
		{
			ID:         "t1",
			Name:       "Download Sort",
			Kind:       taskconfig.Moving,
			SourcePath: `C:\Downloads`,
			Destinations: []taskconfig.Destination{
				{ID: "d1", Name: "Stage", Target: taskconfig.Target{Kind: "local", Path: `E:\Staging\Photos`}, Strategy: taskconfig.Move},
			},
		},
		{
			ID:         "t2",
			Name:       "Cold Archive",
			Kind:       taskconfig.Sync,
			SourcePath: `E:\Staging\Photos`,
			Destinations: []taskconfig.Destination{
				{ID: "d2", Name: "NAS", Target: taskconfig.Target{Kind: "local", Path: `\\NAS\Cold`}, Strategy: taskconfig.AddOnly},
			},
		},
	}

	g := BuildTopology(tasks)
	if len(g.Cascades) != 1 {
		t.Fatalf("expected 1 cascade chain, got %d", len(g.Cascades))
	}
	if g.Cascades[0].UpstreamID != "t1" || g.Cascades[0].DownstreamID != "t2" {
		t.Fatalf("unexpected cascade endpoints: %+v", g.Cascades[0])
	}
	if g.Rows[0].CascadeRole != "upstream" || g.Rows[1].CascadeRole != "downstream" {
		t.Fatalf("unexpected row roles: %s / %s", g.Rows[0].CascadeRole, g.Rows[1].CascadeRole)
	}

	layers, edges := BuildTopologyLayers(tasks)
	if len(layers) != 2 || len(edges) != 1 {
		t.Fatalf("expected 2 layers and 1 edge, got %d layers and %d edges", len(layers), len(edges))
	}
	if layers[0][0].TaskID != "t1" || layers[1][0].TaskID != "t2" {
		t.Fatalf("unexpected layer assignment: %+v", layers)
	}
}

func TestEditModeTransitions(t *testing.T) {
	s := NewAppState(`D:\Data`, "v0.2.0")
	if !s.StartNewTaskDraft() || !s.EditingTaskInfo {
		t.Fatalf("expected StartNewTaskDraft to open EditingTaskInfo")
	}
	s.EditingDestID = "d1"
	s.ExitEditMode()
	if s.EditingTaskInfo || s.EditingDestID != "" {
		t.Fatalf("expected ExitEditMode to clear all in-place edit flags")
	}
}

func TestFilteredHistory(t *testing.T) {
	data := appcore.RunHistoryData{
		Recent: []appcore.RunRecord{
			{ID: "r1", TaskID: "t1", Outcome: appcore.OutcomeSucceeded, Origin: appcore.OriginManual, Started: time.Now()},
			{ID: "r2", TaskID: "deleted", Outcome: appcore.OutcomeFailed, Origin: appcore.OriginWatch, Started: time.Now()},
		},
	}
	tasks := []taskconfig.Task{{ID: "t1", Name: "T1"}}
	abnormal := FilteredHistory(data, nil, HistoryFilterState{Category: HistoryAbnormal}, tasks)
	if len(abnormal) != 1 || abnormal[0].Record.ID != "r2" || !abnormal[0].TaskDeleted {
		t.Fatalf("unexpected abnormal history result: %+v", abnormal)
	}
}
