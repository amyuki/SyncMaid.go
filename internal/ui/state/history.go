package state

import (
	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
)

// HistoryEntry pairs a persisted or live RunRecord with deleted-task metadata.
type HistoryEntry struct {
	Record      appcore.RunRecord
	TaskDeleted bool
}

// FilteredHistory returns chronological run records matching HistoryFilterState,
// optionally prepending an active LiveRunSnapshot.
func FilteredHistory(data appcore.RunHistoryData, live *appcore.LiveRunSnapshot, filter HistoryFilterState, tasks []taskconfig.Task) []HistoryEntry {
	known := make(map[taskconfig.ID]bool, len(tasks))
	for _, t := range tasks {
		known[t.ID] = true
	}

	var raw []appcore.RunRecord
	if live != nil && live.Active {
		goals := make([]appcore.RunGoal, 0, len(live.Destinations))
		for _, d := range live.Destinations {
			goals = append(goals, appcore.RunGoal{
				ID:         d.ID,
				Name:       d.Name,
				TargetPath: d.TargetPath,
				Stage:      d.Result.Progress.Stage,
				State:      d.Result.State,
				Error:      d.Result.Error,
				Counts:     d.Result.Progress,
			})
		}
		raw = append(raw, appcore.RunRecord{
			ID:         "live",
			TaskID:     live.TaskID,
			Name:       live.TaskName,
			Kind:       live.Kind,
			Origin:     live.Origin,
			Started:    live.Started,
			Ended:      live.Ended,
			Outcome:    appcore.OutcomeRunning,
			Error:      live.Error,
			Goals:      goals,
		})
	}
	// data.Recent is chronological oldest->newest or newest->oldest; append in reverse if needed.
	for i := len(data.Recent) - 1; i >= 0; i-- {
		raw = append(raw, data.Recent[i])
	}

	out := make([]HistoryEntry, 0, len(raw))
	for _, r := range raw {
		if filter.TaskID != "" && r.TaskID != filter.TaskID {
			continue
		}
		switch filter.Category {
		case HistoryAbnormal:
			if r.Outcome == appcore.OutcomeSucceeded || r.Outcome == appcore.OutcomeRunning {
				continue
			}
		case HistoryAuto:
			if r.Origin == appcore.OriginManual {
				continue
			}
		}
		out = append(out, HistoryEntry{
			Record:      r,
			TaskDeleted: r.TaskID != "" && !known[r.TaskID],
		})
	}
	return out
}
