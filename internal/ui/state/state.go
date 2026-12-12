package state

import (
	"syncmaid/internal/appcore"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/taskstore"
	"syncmaid/internal/winutil"
)

// NavSection identifies the active top-level view in the left navigation rail.
type NavSection uint8

const (
	NavTasks NavSection = iota
	NavHistory
	NavTopology
	NavSettings
)

// AutoServiceMode describes the global Watch/Cron automation coordinator state.
type AutoServiceMode uint8

const (
	AutoServing AutoServiceMode = iota
	AutoPaused
	AutoStopped
)

// HistoryCategory filters run history entries.
type HistoryCategory uint8

const (
	HistoryAll HistoryCategory = iota
	HistoryAbnormal
	HistoryAuto
)

// HistoryFilterState tracks the active filters and selection in the History view.
type HistoryFilterState struct {
	Category      HistoryCategory
	TaskID        taskconfig.ID
	HighlightDest taskconfig.ID
	SelectedRunID taskconfig.ID
}

// DryRunState holds the read-only source snapshot preview state for the selected task.
type DryRunState struct {
	Active       bool
	Scanning     bool
	TaskID       taskconfig.ID
	TaskName     string
	Preview      *appcore.RoutePreview
	Error        string
	SearchQuery  string
	SearchLimit  int
	SelectedExt  string
}

// ToastState represents a transient status notification displayed at the bottom of the window.
type ToastState struct {
	Message string
	IsError bool
	IsWarn  bool
}

// AppState is the single source of truth owned exclusively by the UI main thread.
type AppState struct {
	// Immutable snapshots pushed from backend / workers
	Library       *appcore.SavedTaskLibrary
	LoadErr       *taskstore.LoadError
	History       appcore.RunHistoryData
	LiveRun       *appcore.LiveRunSnapshot
	BatchQueue    []taskconfig.ID
	AutoTriggers  AutoServiceMode
	Settings      winutil.CommonSettings
	SettingsErr   error
	LocaleTag     string
	StartupStatus winutil.StartupStatus
	StartupErr    error
	DataDir       string
	AppVersion    string

	// UI view & draft state
	ActiveNav          NavSection
	SelectedTaskID     taskconfig.ID
	Draft              *TaskDraft
	EditingTaskInfo    bool
	EditingDestID      taskconfig.ID
	DryRun             DryRunState
	HistoryFilter      HistoryFilterState
	MilestonesExpanded bool
	ThemeDark          bool
	GeometryModern     bool

	// Discriminated modal state & toast
	Modal ModalState
	Toast *ToastState
}

// NewAppState initializes default UI state with Swiss Light + 0px Sharp geometry.
func NewAppState(dataDir string, version string) *AppState {
	return &AppState{
		DataDir:        dataDir,
		AppVersion:     version,
		AutoTriggers:   AutoServing,
		ActiveNav:      NavTasks,
		DryRun:         DryRunState{SearchLimit: 50},
		ThemeDark:      false,
		GeometryModern: false,
	}
}

// SelectTask activates a saved task and projects it into Draft unless blocked by unsaved changes.
// Returns false if Draft has unsaved edits and an unsaved guard modal was opened.
func (s *AppState) SelectTask(id taskconfig.ID) bool {
	if s.Draft != nil && s.Draft.Dirty && s.Draft.ID != id {
		s.Modal = ModalState{
			Kind: ModalUnsavedGuard,
			Pending: PendingAction{
				Kind:   PendingSelectTask,
				TaskID: id,
			},
		}
		return false
	}
	return s.ForceSelectTask(id)
}

// ForceSelectTask switches to task id immediately, discarding any unsaved Draft.
func (s *AppState) ForceSelectTask(id taskconfig.ID) bool {
	s.SelectedTaskID = id
	s.EditingTaskInfo = false
	s.EditingDestID = ""
	if s.Library == nil || id == "" {
		s.Draft = nil
		return true
	}
	t, err := s.Library.Find(id)
	if err != nil {
		s.Draft = nil
		return false
	}
	s.Draft = NewTaskDraftFromTask(t, s.Library)
	return true
}

// StartNewTaskDraft prepares a fresh unsaved TaskDraft unless guarded by existing dirty edits.
func (s *AppState) StartNewTaskDraft() bool {
	if s.Draft != nil && s.Draft.Dirty {
		s.Modal = ModalState{
			Kind:    ModalUnsavedGuard,
			Pending: PendingAction{Kind: PendingNewTask},
		}
		return false
	}
	s.SelectedTaskID = ""
	s.Draft = NewEmptyTaskDraft()
	s.EditingTaskInfo = true
	s.EditingDestID = ""
	s.ActiveNav = NavTasks
	return true
}

// ExitEditMode closes any open in-place task/destination editors (e.g. when a run begins).
func (s *AppState) ExitEditMode() {
	s.EditingTaskInfo = false
	s.EditingDestID = ""
}

// IsLiveRunning reports whether any task execution is currently active.
func (s *AppState) IsLiveRunning() bool {
	return s.LiveRun != nil && s.LiveRun.Active
}

// IsTaskRunning reports whether the given task ID is currently executing.
func (s *AppState) IsTaskRunning(id taskconfig.ID) bool {
	return s.IsLiveRunning() && s.LiveRun.TaskID == id
}
