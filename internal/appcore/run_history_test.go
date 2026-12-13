package appcore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
)

func makeTestRunRecord(taskID taskconfig.ID, name string, started time.Time, finished bool) RunRecord {
	r := RunRecord{
		ID:         taskconfig.NewID(),
		TaskID:     taskID,
		Name:       name,
		Kind:       taskconfig.Sync,
		Origin:     OriginScheduled,
		SourcePath: `C:\Source`,
		Started:    started,
		Outcome:    OutcomeRunning,
		Goals: []RunGoal{
			{
				ID:         taskconfig.NewID(),
				Name:       "Dest",
				TargetPath: `D:\Target`,
				State:      syncengine.DestinationWaiting,
			},
		},
	}
	if finished {
		r.Ended = started.Add(2 * time.Second)
		r.Outcome = OutcomeSucceeded
		r.Goals[0].Started = started
		r.Goals[0].Ended = r.Ended
		r.Goals[0].State = syncengine.DestinationSucceeded
		r.Goals[0].Counts = syncengine.TransferProgress{Total: 1, Copied: 1, Bytes: 42}
	}
	return r
}

func TestRunHistoryAppendSkipsStatusFileUntilClose(t *testing.T) {
	dir := t.TempDir()
	h := LoadRunHistory(dir)
	if h.Err != nil {
		t.Fatal(h.Err)
	}

	publishCount := 0
	h.Publish = func(from, to string) error {
		publishCount++
		return os.Rename(from, to)
	}

	taskID := taskconfig.NewID()
	now := time.Unix(1700000000, 0)
	start := makeTestRunRecord(taskID, "Daily", now, false)
	if err := h.Put(start, []taskconfig.ID{taskID}); err != nil {
		t.Fatal(err)
	}
	end := makeTestRunRecord(taskID, "Daily", now, true)
	end.ID = start.ID
	if err := h.Put(end, []taskconfig.ID{taskID}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, TaskStatusFile)); !os.IsNotExist(err) {
		t.Fatalf("expected %s not to be written during normal Put, got err=%v", TaskStatusFile, err)
	}
	if publishCount != 0 {
		t.Fatalf("publishCount during Put = %d, want 0", publishCount)
	}

	raw, err := os.ReadFile(filepath.Join(dir, RunHistoryFile))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("history.jsonl lines = %d, want 2", len(lines))
	}

	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if publishCount != 1 {
		t.Fatalf("publishCount after first Close = %d, want 1", publishCount)
	}
	if _, err := os.Stat(filepath.Join(dir, TaskStatusFile)); err != nil {
		t.Fatalf("expected %s after Close: %v", TaskStatusFile, err)
	}

	// Second Close must be an idempotent no-op.
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if publishCount != 1 {
		t.Fatalf("publishCount after second Close = %d, want 1", publishCount)
	}
}

func TestRunHistoryCrashRecoveryPartialTrailingLine(t *testing.T) {
	dir := t.TempDir()
	h := LoadRunHistory(dir)
	taskID := taskconfig.NewID()
	now := time.Unix(1700000100, 0)
	rec := makeTestRunRecord(taskID, "CrashTest", now, false)
	if err := h.Put(rec, []taskconfig.ID{taskID}); err != nil {
		t.Fatal(err)
	}
	// Simulate process crash before Close() by closing handle directly without FlushStatus,
	// then appending a truncated JSON line without newline.
	if h.logFile != nil {
		_ = h.logFile.Close()
		h.logFile = nil
	}
	f, err := os.OpenFile(filepath.Join(dir, RunHistoryFile), os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"ID":"partial-crash","TaskID":`); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	reloaded := LoadRunHistory(dir)
	if reloaded.Err != nil {
		t.Fatalf("LoadRunHistory failed on partial trailing line: %v", reloaded.Err)
	}
	snap := reloaded.Snapshot()
	if len(snap.Recent) != 1 || snap.Recent[0].ID != rec.ID || snap.Recent[0].Outcome != OutcomeRunning {
		t.Fatalf("unexpected recovered Recent: %+v", snap.Recent)
	}
	if got, ok := snap.Latest[taskID]; !ok || got.ID != rec.ID {
		t.Fatalf("unexpected recovered Latest: %+v", snap.Latest)
	}

	// Subsequent Put must insert a newline before the new record so history.jsonl remains parseable.
	next := makeTestRunRecord(taskID, "CrashTest", now.Add(time.Minute), true)
	if err := reloaded.Put(next, []taskconfig.ID{taskID}); err != nil {
		t.Fatal(err)
	}
	_ = reloaded.Close()

	reloaded2 := LoadRunHistory(dir)
	if reloaded2.Err != nil {
		t.Fatalf("LoadRunHistory after recovery append failed: %v", reloaded2.Err)
	}
	snap2 := reloaded2.Snapshot()
	if len(snap2.Recent) != 2 {
		t.Fatalf("expected 2 valid records after recovery append, got %d", len(snap2.Recent))
	}
	if snap2.Latest[taskID].ID != next.ID {
		t.Fatalf("Latest[%s] = %s, want %s", taskID, snap2.Latest[taskID].ID, next.ID)
	}
}

func TestRunHistoryRolloverPrunesArchivesAndPreservesInfrequentLatest(t *testing.T) {
	dir := t.TempDir()
	h := LoadRunHistory(dir)
	h.MaxFileBytes = 1500
	h.MaxArchives = 3

	clock := time.Unix(1700001000, 0)
	h.Now = func() time.Time {
		clock = clock.Add(time.Second)
		return clock
	}

	taskInfrequent := taskconfig.NewID()
	taskNoisy := taskconfig.NewID()
	active := []taskconfig.ID{taskInfrequent, taskNoisy}

	infrequentRec := makeTestRunRecord(taskInfrequent, "Monthly", clock, true)
	if err := h.Put(infrequentRec, active); err != nil {
		t.Fatal(err)
	}

	var lastNoisy RunRecord
	for i := 0; i < 30; i++ {
		lastNoisy = makeTestRunRecord(taskNoisy, "EveryMinute", clock.Add(time.Duration(i)*time.Minute), true)
		if err := h.Put(lastNoisy, active); err != nil {
			t.Fatal(err)
		}
	}
	if h.logFile != nil {
		_ = h.logFile.Close()
		h.logFile = nil
	}

	archives, err := listHistoryArchives(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(archives) == 0 || len(archives) > 3 {
		t.Fatalf("archive count = %d (%v), want 1..3", len(archives), archives)
	}
	if _, err := os.Stat(filepath.Join(dir, TaskStatusFile)); err != nil {
		t.Fatalf("expected %s to be written during rollover: %v", TaskStatusFile, err)
	}

	// Simulate fresh app restart without calling Close().
	reloaded := LoadRunHistory(dir)
	if reloaded.Err != nil {
		t.Fatalf("LoadRunHistory failed: %v", reloaded.Err)
	}
	snap := reloaded.Snapshot()
	if got, ok := snap.Latest[taskInfrequent]; !ok || got.ID != infrequentRec.ID {
		t.Fatalf("infrequent task lost from Latest after archive pruning: got=(%v, %+v), want=%s", ok, got, infrequentRec.ID)
	}
	if got, ok := snap.Latest[taskNoisy]; !ok || got.ID != lastNoisy.ID {
		t.Fatalf("noisy task Latest = (%v, %s), want %s", ok, got.ID, lastNoisy.ID)
	}
	if len(snap.Recent) == 0 {
		t.Fatal("expected Recent to be populated from newest archive and active log")
	}
}

func TestRunHistoryLegacyMigration(t *testing.T) {
	dir := t.TempDir()
	legacyID := taskconfig.NewID()
	now := time.Unix(1700002000, 0)
	legacyRec := makeTestRunRecord(legacyID, "LegacyTask", now, true)
	legacyData := RunHistoryData{
		Version: 1,
		Latest:  map[taskconfig.ID]RunRecord{legacyID: legacyRec},
		Recent:  []RunRecord{legacyRec},
	}
	body, err := json.MarshalIndent(legacyData, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, legacyRunHistoryFile), body, 0o644); err != nil {
		t.Fatal(err)
	}

	h := LoadRunHistory(dir)
	if h.Err != nil {
		t.Fatalf("LoadRunHistory legacy failed: %v", h.Err)
	}

	// Append a new run for another task, then crash without Close();
	// reloading must still retain legacyRec until task_status.json is checkpointed.
	newID := taskconfig.NewID()
	newRec := makeTestRunRecord(newID, "NewTask", now.Add(time.Minute), true)
	if err := h.Put(newRec, []taskconfig.ID{legacyID, newID}); err != nil {
		t.Fatal(err)
	}
	if h.logFile != nil {
		_ = h.logFile.Close()
		h.logFile = nil
	}

	reloaded := LoadRunHistory(dir)
	if reloaded.Err != nil {
		t.Fatalf("LoadRunHistory post-legacy Put failed: %v", reloaded.Err)
	}
	snap := reloaded.Snapshot()
	if snap.Latest[legacyID].ID != legacyRec.ID || snap.Latest[newID].ID != newRec.ID {
		t.Fatalf("unexpected Latest after legacy migration + append: %+v", snap.Latest)
	}
	if len(snap.Recent) != 2 {
		t.Fatalf("Recent len = %d, want 2", len(snap.Recent))
	}
	if err := reloaded.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, TaskStatusFile)); err != nil {
		t.Fatalf("expected %s after Close: %v", TaskStatusFile, err)
	}
}
