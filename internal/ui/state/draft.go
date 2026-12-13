package state

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"syncmaid/internal/appcore"
	"syncmaid/internal/filefilter"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
)

// TriggerKind enumerates the supported trigger configurations in the editor.
type TriggerKind uint8

const (
	TriggerManual TriggerKind = iota
	TriggerScheduled
	TriggerWatch
)

// DestDraft holds editable UI fields for a single destination.
type DestDraft struct {
	ID                     taskconfig.ID
	Name                   string
	TargetPath             string
	Strategy               taskconfig.Strategy
	DeleteMode             taskconfig.DeleteMode
	ThresholdPct           string
	VerifyContents         bool
	FlattenStructure       bool
	CollisionPolicy        taskconfig.CollisionPolicy
	Filter                 appcore.FilterEditor
	RawRules               []taskconfig.Rule
	HasUnknownFields       bool
	RegexNeedsReview       bool
	RecycleSupported       bool
	RecycleSupportChecked  bool
}

// TaskDraft holds editable UI fields for a task, isolated from persisted SavedTaskLibrary.
type TaskDraft struct {
	ID               taskconfig.ID
	IsNew            bool
	Name             string
	SourcePath       string
	Kind             taskconfig.TaskKind
	TriggerKind      TriggerKind
	CronExpr         string
	SettleSeconds    string
	Destinations     []DestDraft
	HasUnknownFields bool
	Dirty            bool
	ValidationErr    string
}

// NewEmptyTaskDraft creates a clean new Sync task draft ready for editing.
func NewEmptyTaskDraft() *TaskDraft {
	return &TaskDraft{
		ID:            taskconfig.NewID(),
		IsNew:         true,
		Name:          "",
		Kind:          taskconfig.Sync,
		TriggerKind:   TriggerManual,
		CronExpr:      "0 2 * * *",
		SettleSeconds: "10",
		Dirty:         true,
	}
}

// NewTaskDraftFromTask projects a persisted taskconfig.Task into a TaskDraft.
func NewTaskDraftFromTask(t taskconfig.Task, lib *appcore.SavedTaskLibrary) *TaskDraft {
	d := &TaskDraft{
		ID:               t.ID,
		IsNew:            false,
		Name:             t.Name,
		SourcePath:       t.SourcePath,
		Kind:             t.Kind,
		TriggerKind:      TriggerManual,
		CronExpr:         "0 2 * * *",
		SettleSeconds:    "10",
		HasUnknownFields: t.HasUnknownFields() || t.Trigger.HasUnknownFields(),
		Dirty:            false,
	}
	if d.Kind == "" {
		d.Kind = taskconfig.Sync
	}
	switch t.Trigger.Kind {
	case "scheduled":
		d.TriggerKind = TriggerScheduled
		if t.Trigger.CronExpression != nil {
			d.CronExpr = *t.Trigger.CronExpression
		}
	case "watch":
		d.TriggerKind = TriggerWatch
		if t.Trigger.SettleSeconds != nil {
			d.SettleSeconds = strconv.FormatInt(int64(*t.Trigger.SettleSeconds), 10)
		}
	}

	var reviewMap map[taskconfig.ID]syncengine.ReviewBundle
	if lib != nil {
		reviewMap = lib.Restored[t.ID]
	}

	for _, dest := range t.Destinations {
		fe := appcore.ProjectNativeFilter(dest.Filters)
		pct := strconv.Itoa(int(dest.MassDeleteThreshold * 100))
		if dest.MassDeleteThreshold == 0 && dest.Strategy == taskconfig.Mirror {
			pct = "0"
		}
		delMode := dest.DeleteMode
		if delMode == "" {
			delMode = taskconfig.Recycle
		}
		colPol := dest.CollisionPolicy
		if colPol == "" {
			colPol = taskconfig.Skip
		}
		dd := DestDraft{
			ID:               dest.ID,
			Name:             dest.Name,
			TargetPath:       dest.Target.Path,
			Strategy:         dest.Strategy,
			DeleteMode:       delMode,
			ThresholdPct:     pct,
			VerifyContents:   dest.VerifyContents,
			FlattenStructure: dest.FlattenStructure,
			CollisionPolicy:  colPol,
			Filter:           fe,
			RawRules:         slices.Clone(dest.Filters),
			HasUnknownFields: dest.HasUnknownFields() || dest.Target.HasUnknownFields(),
			RecycleSupported: true,
		}
		if dd.Strategy == "" {
			if d.Kind == taskconfig.Moving {
				dd.Strategy = taskconfig.Move
			} else {
				dd.Strategy = taskconfig.AddOnly
			}
		}
		if props, err := filefilter.Proposals(t, dest.ID); err == nil && len(props) > 0 {
			if b, ok := reviewMap[dest.ID]; !ok || b.Err != nil || len(b.Reviews) == 0 {
				dd.RegexNeedsReview = true
			}
		}
		d.Destinations = append(d.Destinations, dd)
	}
	return d
}

// CanSwitchKind reports whether switching between Sync and Move is allowed (only when 0 destinations).
func (d *TaskDraft) CanSwitchKind() bool {
	return d != nil && !d.HasUnknownFields && len(d.Destinations) == 0
}

// AddDestination appends a new default destination matching the task's kind.
func (d *TaskDraft) AddDestination() {
	if d == nil || d.HasUnknownFields {
		return
	}
	strat := taskconfig.AddOnly
	if d.Kind == taskconfig.Moving {
		strat = taskconfig.Move
	}
	d.Destinations = append(d.Destinations, DestDraft{
		ID:               taskconfig.NewID(),
		Name:             fmt.Sprintf("Target %02d", len(d.Destinations)+1),
		Strategy:         strat,
		DeleteMode:       taskconfig.Recycle,
		ThresholdPct:     "50",
		CollisionPolicy:  taskconfig.Skip,
		Filter:           appcore.FilterEditor{Mode: appcore.FilterAll},
		RecycleSupported: true,
	})
	d.Dirty = true
}

// RemoveDestination removes destination at idx.
func (d *TaskDraft) RemoveDestination(idx int) {
	if d == nil || d.HasUnknownFields || idx < 0 || idx >= len(d.Destinations) {
		return
	}
	d.Destinations = slices.Delete(d.Destinations, idx, idx+1)
	d.Dirty = true
}

// DuplicateDestination clones destination at idx right after itself with a fresh ID.
func (d *TaskDraft) DuplicateDestination(idx int) {
	if d == nil || d.HasUnknownFields || idx < 0 || idx >= len(d.Destinations) {
		return
	}
	orig := d.Destinations[idx]
	copyDest := orig
	copyDest.ID = taskconfig.NewID()
	copyDest.Name = strings.TrimSpace(orig.Name) + " (Copy)"
	copyDest.RawRules = slices.Clone(orig.RawRules)
	copyDest.Filter.Groups = slices.Clone(orig.Filter.Groups)
	d.Destinations = slices.Insert(d.Destinations, idx+1, copyDest)
	d.Dirty = true
}

// MoveDestination swaps destination idx by delta (-1 up, +1 down).
func (d *TaskDraft) MoveDestination(idx int, delta int) {
	if d == nil || d.HasUnknownFields {
		return
	}
	next := idx + delta
	if idx < 0 || idx >= len(d.Destinations) || next < 0 || next >= len(d.Destinations) {
		return
	}
	d.Destinations[idx], d.Destinations[next] = d.Destinations[next], d.Destinations[idx]
	d.Dirty = true
}

// SetDestStrategy updates destination strategy, enforcing Mirror -> [all] filter rule.
func (d *TaskDraft) SetDestStrategy(idx int, strat taskconfig.Strategy) {
	if d == nil || idx < 0 || idx >= len(d.Destinations) {
		return
	}
	dd := &d.Destinations[idx]
	if dd.HasUnknownFields {
		return
	}
	dd.Strategy = strat
	if strat == taskconfig.Mirror {
		dd.Filter = appcore.FilterEditor{Mode: appcore.FilterAll}
	}
	d.Dirty = true
}

// ToManualRequest compiles the draft into a syncengine.ManualTaskRequest for validation, preview, or saving.
func (d *TaskDraft) ToManualRequest() (syncengine.ManualTaskRequest, error) {
	if d == nil {
		return syncengine.ManualTaskRequest{}, fmt.Errorf("no active task draft")
	}
	trig := taskconfig.Trigger{Kind: "manual"}
	switch d.TriggerKind {
	case TriggerScheduled:
		expr := strings.TrimSpace(d.CronExpr)
		trig = taskconfig.Trigger{Kind: "scheduled", CronExpression: &expr}
	case TriggerWatch:
		sec, err := strconv.ParseInt(strings.TrimSpace(d.SettleSeconds), 10, 32)
		if err != nil {
			return syncengine.ManualTaskRequest{}, fmt.Errorf("invalid settle seconds: %w", err)
		}
		v := int32(sec)
		trig = taskconfig.Trigger{Kind: "watch", SettleSeconds: &v}
	}

	dests := make([]syncengine.ManualDestination, 0, len(d.Destinations))
	for _, dd := range d.Destinations {
		var rules []taskconfig.Rule
		if dd.Filter.Mode == appcore.FilterReadOnly {
			rules = slices.Clone(dd.RawRules)
		} else {
			var err error
			rules, err = dd.Filter.Rules()
			if err != nil {
				return syncengine.ManualTaskRequest{}, err
			}
		}
		pct, err := strconv.Atoi(strings.TrimSpace(dd.ThresholdPct))
		if err != nil {
			pct = 50
		}
		thresh := float64(pct) / 100.0
		if thresh < 0 || thresh > 1 {
			return syncengine.ManualTaskRequest{}, fmt.Errorf("threshold must be between 0%% and 100%%")
		}
		strat := dd.Strategy
		if d.Kind == taskconfig.Moving {
			strat = taskconfig.Move
		}
		dests = append(dests, syncengine.ManualDestination{
			ID:                     dd.ID,
			Name:                   strings.TrimSpace(dd.Name),
			Path:                   strings.TrimSpace(dd.TargetPath),
			Filters:                rules,
			Strategy:               strat,
			DeleteMode:             dd.DeleteMode,
			VerifyContents:         dd.VerifyContents,
			Flatten:                dd.FlattenStructure,
			Collision:              dd.CollisionPolicy,
			MassDeleteThreshold:    thresh,
			MassDeleteThresholdSet: strat == taskconfig.Mirror,
		})
	}

	return syncengine.ManualTaskRequest{
		Trigger:      trig,
		Kind:         d.Kind,
		Source:       strings.TrimSpace(d.SourcePath),
		Destinations: dests,
	}, nil
}

// Validate checks task layout, trigger parameters, and cross-task constraints via appcore.
func (d *TaskDraft) Validate(lib *appcore.SavedTaskLibrary) error {
	if d == nil {
		return fmt.Errorf("no draft")
	}
	if d.HasUnknownFields {
		return fmt.Errorf("task contains unknown fields and is read-only")
	}
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("task name is required")
	}
	q, err := d.ToManualRequest()
	if err != nil {
		return err
	}
	if err := appcore.ValidateTaskDraft(q); err != nil {
		return err
	}
	if lib != nil {
		saveID := d.ID
		if d.IsNew {
			saveID = ""
		}
		if _, _, err := lib.PrepareMultiple(saveID, strings.TrimSpace(d.Name), q); err != nil {
			return err
		}
	}
	return nil
}
