package state

import (
	"syncmaid/internal/appcore"
	"syncmaid/internal/filefilter"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/taskstore"
)

// ModalKind discriminates the single active modal dialog at any moment.
type ModalKind uint8

const (
	ModalNone ModalKind = iota
	ModalMirrorConfirm
	ModalRegexReview
	ModalBackupRecovery
	ModalLegacyImport
	ModalConfirmDelete
	ModalUnsavedGuard
)

// PendingActionKind identifies the deferred user action intercepted by ModalUnsavedGuard.
type PendingActionKind uint8

const (
	PendingSelectTask PendingActionKind = iota
	PendingNewTask
	PendingRunTask
	PendingRunAll
	PendingImportLegacy
)

// PendingAction describes what happens after the user resolves ModalUnsavedGuard.
type PendingAction struct {
	Kind   PendingActionKind
	TaskID taskconfig.ID
}

// DeleteTargetKind identifies whether a delete confirmation targets a Task or Destination.
type DeleteTargetKind uint8

const (
	DeleteTask DeleteTargetKind = iota
	DeleteDestination
)

// ModalState is a discriminated union ensuring at most one modal dialog is active.
type ModalState struct {
	Kind ModalKind

	// ModalMirrorConfirm
	MirrorPreview syncengine.MirrorPreview
	MirrorReply   chan<- error

	// ModalRegexReview
	RegexTaskID  taskconfig.ID
	RegexDestID  taskconfig.ID
	RegexSpecs   []filefilter.RegexSpec
	RegexIdx     int
	RegexPattern string
	RegexSamples string
	RegexPreview *filefilter.RegexPreview
	RegexErr     string

	// ModalBackupRecovery
	LoadErr *taskstore.LoadError

	// ModalLegacyImport
	LegacyImport *appcore.LegacyImport

	// ModalConfirmDelete
	DeleteKind DeleteTargetKind
	DeleteID   taskconfig.ID
	DeleteIdx  int
	DeleteName string

	// ModalUnsavedGuard
	Pending PendingAction
}

// Open reports whether any modal dialog is active.
func (m ModalState) Open() bool {
	return m.Kind != ModalNone
}

// DeclineMirror closes an active Mirror confirmation dialog with ErrMirrorDeclined.
func (m *ModalState) DeclineMirror() {
	if m.Kind == ModalMirrorConfirm && m.MirrorReply != nil {
		select {
		case m.MirrorReply <- syncengine.ErrMirrorDeclined:
		default:
		}
		m.MirrorReply = nil
	}
	*m = ModalState{}
}

// ConfirmMirror accepts an active Mirror confirmation dialog.
func (m *ModalState) ConfirmMirror() {
	if m.Kind == ModalMirrorConfirm && m.MirrorReply != nil {
		select {
		case m.MirrorReply <- nil:
		default:
		}
		m.MirrorReply = nil
	}
	*m = ModalState{}
}
