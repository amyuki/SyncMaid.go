package appcore

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"syncmaid/internal/atomicfile"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
)

const (
	RunHistoryFile       = "history.jsonl"
	TaskStatusFile       = "task_status.json"
	legacyRunHistoryFile = "run-history-go.json"
	historyArchivePrefix = "history-"
	historyArchiveSuffix = ".jsonl"
)

// RunHistoryStore persists run events as append-only rolling JSONL (Data/history.jsonl)
// and checkpoints per-task latest status (Data/task_status.json) only on rollover
// and clean shutdown. All methods are safe for concurrent use.
type RunHistoryStore struct {
	mu           sync.Mutex
	DataDir      string
	Path         string
	StatusPath   string
	Data         RunHistoryData
	Err          error
	MaxFileBytes int64
	MaxArchives  int
	Publish      func(string, string) error
	Now          func() time.Time

	logFile        *os.File
	logSize        int64
	needNewline    bool
	hasPartialTail bool
	truncateTo     int64
	statusDirty    bool
}

func LoadRunHistory(data string) *RunHistoryStore {
	h := &RunHistoryStore{
		DataDir:      data,
		Path:         filepath.Join(data, RunHistoryFile),
		StatusPath:   filepath.Join(data, TaskStatusFile),
		Data:         RunHistoryData{Version: 1, Latest: map[taskconfig.ID]RunRecord{}},
		MaxFileBytes: HistoryMaxFileBytes,
		MaxArchives:  HistoryMaxArchives,
	}
	if !filepath.IsAbs(h.Path) {
		h.Err = errors.New("运行记录需要绝对Data路径")
		return h
	}
	h.loadLocked()
	return h
}

func ValidateRunRecord(r RunRecord) error {
	if r.ID == "" || r.TaskID == "" || len(r.ID) > 64 || len(r.TaskID) > 64 || r.Started.IsZero() || len(r.Name) > 256 || len(r.SourcePath) > HistoryPathBytes || len(r.Error) > HistoryErrorBytes || len(r.Goals) > HistoryGoalLimit {
		return errors.New("运行记录字段无效或超限")
	}
	switch r.Outcome {
	case OutcomeRunning:
		if !r.Ended.IsZero() {
			return errors.New("开始记录含结束时间")
		}
	case OutcomeSucceeded, OutcomeFailed, OutcomeStopped:
		if r.Ended.IsZero() {
			return errors.New("结束记录缺失时间")
		}
	default:
		return errors.New("未知运行结果")
	}
	if r.Kind != taskconfig.Sync && r.Kind != taskconfig.Moving {
		return errors.New("未知任务类型")
	}
	if r.Origin != OriginManual && r.Origin != OriginWatch && r.Origin != OriginScheduled {
		return errors.New("未知触发来源")
	}
	for _, g := range r.Goals {
		if g.ID == "" || len(g.ID) > 64 || len(g.Name) > 256 || len(g.TargetPath) > HistoryPathBytes || len(g.Stage) > HistoryStageBytes || len(g.Error) > HistoryErrorBytes || g.Counts.Path != "" || g.Counts.Stage != "" {
			return errors.New("目标记录无效或超限")
		}
		switch g.State {
		case syncengine.DestinationWaiting, syncengine.DestinationRunning, syncengine.DestinationSucceeded, syncengine.DestinationIncomplete, syncengine.DestinationNoMatches, syncengine.DestinationFailed, syncengine.DestinationCanceled, syncengine.DestinationSkipped, syncengine.DestinationInterrupted:
		default:
			return errors.New("未知目标结果")
		}
		p := g.Counts
		if p.Total < 0 || p.Copied < 0 || p.Unchanged < 0 || p.Bytes < 0 || p.Moved < 0 || p.Removed < 0 || p.RemovedDirs < 0 || p.Deferred < 0 || p.Retained < 0 || p.Failed < 0 || p.Unmatched < 0 || p.SourceFiles < 0 {
			return errors.New("运行计数不能为负数")
		}
	}
	return nil
}

func ValidateRunHistory(d RunHistoryData) error {
	if d.Version != 1 || d.Latest == nil || len(d.Recent) > HistoryLimit {
		return errors.New("不支持的运行记录版本或条数")
	}
	for id, r := range d.Latest {
		if id != r.TaskID {
			return errors.New("运行记录任务ID不符")
		}
		if e := ValidateRunRecord(r); e != nil {
			return e
		}
	}
	for _, r := range d.Recent {
		if e := ValidateRunRecord(r); e != nil {
			return e
		}
	}
	return nil
}

func ValidateTaskStatus(s TaskStatusSnapshot) error {
	if s.Version != 1 || s.Latest == nil {
		return errors.New("不支持的任务状态快照版本")
	}
	for id, r := range s.Latest {
		if id != r.TaskID {
			return errors.New("任务状态快照ID不符")
		}
		if e := ValidateRunRecord(r); e != nil {
			return e
		}
	}
	return nil
}

func applyRunRecord(d *RunHistoryData, r RunRecord, active []taskconfig.ID) {
	if d.Latest == nil {
		d.Latest = map[taskconfig.ID]RunRecord{}
	}
	if active != nil {
		keep := make(map[taskconfig.ID]bool, len(active))
		for _, id := range active {
			keep[id] = true
		}
		for id := range d.Latest {
			if !keep[id] {
				delete(d.Latest, id)
			}
		}
	}
	d.Latest[r.TaskID] = r
	found := false
	for i, old := range d.Recent {
		if old.ID == r.ID {
			d.Recent[i] = r
			found = true
			break
		}
	}
	if !found {
		d.Recent = append(d.Recent, r)
	}
	if len(d.Recent) > HistoryLimit {
		d.Recent = d.Recent[len(d.Recent)-HistoryLimit:]
	}
}

func cloneRunHistoryData(d RunHistoryData) RunHistoryData {
	out := RunHistoryData{
		Version: 1,
		Latest:  make(map[taskconfig.ID]RunRecord, len(d.Latest)),
		Recent:  make([]RunRecord, len(d.Recent)),
	}
	for id, r := range d.Latest {
		r.Goals = append([]RunGoal(nil), r.Goals...)
		out.Latest[id] = r
	}
	for i, r := range d.Recent {
		r.Goals = append([]RunGoal(nil), r.Goals...)
		out.Recent[i] = r
	}
	return out
}

func (h *RunHistoryStore) loadLocked() {
	next := RunHistoryData{Version: 1, Latest: map[taskconfig.ID]RunRecord{}}
	dirty := false

	statusVer, err := atomicfile.ReadRegular(h.StatusPath, HistoryBytes)
	if err != nil {
		h.Err = err
		return
	}
	if statusVer.Info != nil {
		decoded, err := atomicfile.DecodeStrictJSONObject[TaskStatusSnapshot](statusVer.Data)
		if err == nil {
			err = ValidateTaskStatus(*decoded)
		}
		if err != nil {
			h.Err = fmt.Errorf("任务状态快照不可用，原文件保持不变: %w", err)
			return
		}
		maps.Copy(next.Latest, decoded.Latest)
	}

	archives, err := listHistoryArchives(h.DataDir)
	if err != nil {
		h.Err = err
		return
	}

	activeInfo, err := os.Lstat(h.Path)
	activeExists := true
	if errors.Is(err, os.ErrNotExist) {
		activeExists = false
	} else if err != nil {
		h.Err = err
		return
	} else if !atomicfile.IsRegularFile(activeInfo) {
		h.Err = fmt.Errorf("%s: non-regular file: %w", h.Path, errors.ErrUnsupported)
		return
	}

	if statusVer.Info == nil && len(archives) == 0 {
		legacyPath := filepath.Join(h.DataDir, legacyRunHistoryFile)
		legacyVer, err := atomicfile.ReadRegular(legacyPath, HistoryBytes)
		if err != nil {
			h.Err = err
			return
		}
		if legacyVer.Info != nil {
			decoded, err := atomicfile.DecodeStrictJSONObject[RunHistoryData](legacyVer.Data)
			if err == nil {
				err = ValidateRunHistory(*decoded)
			}
			if err != nil {
				h.Err = fmt.Errorf("运行记录不可用，原文件保持不变: %w", err)
				return
			}
			next = cloneRunHistoryData(*decoded)
			dirty = len(next.Latest) > 0
		}
	}

	if len(archives) > 0 {
		newest := filepath.Join(h.DataDir, archives[len(archives)-1])
		if _, _, _, _, err := replayHistoryFile(newest, &next); err != nil {
			h.Err = fmt.Errorf("历史归档不可用: %w", err)
			return
		}
	}

	var activeSize int64
	var needNewline bool
	var hasPartialTail bool
	var truncateTo int64
	if activeExists {
		replayed, trailingNoNL, partialTail, validEnd, err := replayHistoryFile(h.Path, &next)
		if err != nil {
			h.Err = fmt.Errorf("运行记录不可用，原文件保持不变: %w", err)
			return
		}
		activeSize = activeInfo.Size()
		if partialTail {
			activeSize = validEnd
			hasPartialTail = true
			truncateTo = validEnd
		}
		needNewline = trailingNoNL
		if replayed > 0 || (statusVer.Info == nil && len(next.Latest) > 0) {
			dirty = true
		}
	}

	h.Data = next
	h.logSize = activeSize
	h.needNewline = needNewline
	h.hasPartialTail = hasPartialTail
	h.truncateTo = truncateTo
	h.statusDirty = dirty
}

func replayHistoryFile(path string, dst *RunHistoryData) (replayed int, needNewline bool, hasPartialTail bool, validEnd int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false, false, 0, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return 0, false, false, 0, err
	}
	if !atomicfile.IsRegularFile(info) {
		return 0, false, false, 0, fmt.Errorf("%s: non-regular file: %w", path, errors.ErrUnsupported)
	}

	reader := bufio.NewReaderSize(f, 64*1024)
	var offset int64
	lastHasNewline := true
	for {
		raw, readErr := reader.ReadBytes('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return replayed, needNewline, hasPartialTail, validEnd, readErr
		}
		hasNewline := len(raw) > 0 && raw[len(raw)-1] == '\n'
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 {
			offset += int64(len(raw))
			if len(raw) > 0 {
				validEnd = offset
				lastHasNewline = hasNewline
			}
		} else {
			var decodeErr error
			if len(trimmed) > HistoryMaxLineBytes {
				decodeErr = errors.New("history line exceeds maximum size")
			} else {
				var rec *RunRecord
				rec, decodeErr = atomicfile.DecodeStrictJSONObject[RunRecord](trimmed)
				if decodeErr == nil {
					decodeErr = ValidateRunRecord(*rec)
				}
				if decodeErr == nil {
					applyRunRecord(dst, *rec, nil)
					replayed++
					offset += int64(len(raw))
					validEnd = offset
					lastHasNewline = hasNewline
				}
			}
			if decodeErr != nil {
				if isTrailingEOF(reader, readErr) {
					// Tolerate a truncated trailing line caused by a crash mid-append.
					hasPartialTail = true
					needNewline = validEnd > 0 && !lastHasNewline
					break
				}
				return replayed, false, false, 0, decodeErr
			}
		}
		if errors.Is(readErr, io.EOF) {
			needNewline = validEnd > 0 && !lastHasNewline
			break
		}
	}
	return replayed, needNewline, hasPartialTail, validEnd, nil
}

func isTrailingEOF(reader *bufio.Reader, readErr error) bool {
	if errors.Is(readErr, io.EOF) {
		return true
	}
	for {
		b, err := reader.ReadByte()
		if errors.Is(err, io.EOF) {
			return true
		}
		if err != nil {
			return false
		}
		if !bytes.ContainsRune([]byte(" \t\r\n"), rune(b)) {
			return false
		}
	}
}

func (h *RunHistoryStore) Put(r RunRecord, active []taskconfig.ID) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	applyRunRecord(&h.Data, r, active)
	h.statusDirty = true
	if h.Err != nil {
		return h.Err
	}

	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if len(line) > HistoryMaxLineBytes {
		return errors.New("单条运行记录超过限制，未写入历史文件，文件执行不受影响")
	}
	line = append(line, '\n')

	if h.logFile == nil {
		if err := h.openLogLocked(); err != nil {
			h.Err = err
			return err
		}
	}
	if h.needNewline {
		line = append([]byte{'\n'}, line...)
		h.needNewline = false
	}

	n, err := h.logFile.Write(line)
	h.logSize += int64(n)
	if err != nil {
		h.Err = fmt.Errorf("运行记录写入失败，文件执行不受影响: %w", err)
		return h.Err
	}
	if n != len(line) {
		h.Err = fmt.Errorf("运行记录写入不完整: %w", io.ErrShortWrite)
		return h.Err
	}

	if h.logSize >= h.maxFileBytes() {
		if err := h.rolloverLocked(); err != nil {
			h.Err = err
			return err
		}
	}
	return nil
}

func (h *RunHistoryStore) openLogLocked() error {
	info, err := os.Lstat(h.Path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && !atomicfile.IsRegularFile(info) {
		return fmt.Errorf("%s: non-regular file: %w", h.Path, errors.ErrUnsupported)
	}
	if h.hasPartialTail {
		tf, err := os.OpenFile(h.Path, os.O_RDWR, 0o644)
		if err != nil {
			return err
		}
		st, statErr := tf.Stat()
		if statErr != nil {
			_ = tf.Close()
			return statErr
		}
		if !atomicfile.IsRegularFile(st) {
			_ = tf.Close()
			return fmt.Errorf("%s: non-regular file: %w", h.Path, errors.ErrUnsupported)
		}
		truncErr := tf.Truncate(h.truncateTo)
		closeErr := tf.Close()
		if err := errors.Join(truncErr, closeErr); err != nil {
			return err
		}
		h.hasPartialTail = false
		h.truncateTo = 0
	}
	f, err := os.OpenFile(h.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil || !atomicfile.IsRegularFile(st) {
		_ = f.Close()
		if err != nil {
			return err
		}
		return fmt.Errorf("%s: non-regular file: %w", h.Path, errors.ErrUnsupported)
	}
	h.logFile = f
	h.logSize = st.Size()
	return nil
}

func (h *RunHistoryStore) rolloverLocked() error {
	// Persist task_status.json before rotating history.jsonl so low-frequency
	// tasks never lose their latest status if a crash happens mid-rollover.
	if err := h.flushStatusLocked(); err != nil {
		return err
	}
	if h.logFile != nil {
		if err := h.logFile.Close(); err != nil {
			h.logFile = nil
			return err
		}
		h.logFile = nil
	}
	archivePath, err := h.nextArchivePath()
	if err != nil {
		return err
	}
	if err := atomicfile.Replace(h.Path, archivePath, false); err != nil {
		return fmt.Errorf("运行记录切分失败: %w", err)
	}
	h.logSize = 0
	h.needNewline = false
	return h.pruneArchivesLocked()
}

func (h *RunHistoryStore) nextArchivePath() (string, error) {
	stamp := h.now().Local().Format("20060102-150405")
	for seq := 0; seq < 1000; seq++ {
		name := fmt.Sprintf("%s%s%s", historyArchivePrefix, stamp, historyArchiveSuffix)
		if seq > 0 {
			name = fmt.Sprintf("%s%s-%d%s", historyArchivePrefix, stamp, seq, historyArchiveSuffix)
		}
		candidate := filepath.Join(h.DataDir, name)
		_, err := os.Lstat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("无法生成唯一的运行记录归档文件名")
}

func (h *RunHistoryStore) pruneArchivesLocked() error {
	maxKeep := h.maxArchives()
	archives, err := listHistoryArchives(h.DataDir)
	if err != nil {
		return err
	}
	if len(archives) <= maxKeep {
		return nil
	}
	for _, name := range archives[:len(archives)-maxKeep] {
		if err := os.Remove(filepath.Join(h.DataDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (h *RunHistoryStore) FlushStatus() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.flushStatusLocked()
}

func (h *RunHistoryStore) flushStatusLocked() error {
	if h.Err != nil {
		return h.Err
	}
	if !h.statusDirty {
		return nil
	}
	snap := TaskStatusSnapshot{
		Version: 1,
		Latest:  cloneRunHistoryData(h.Data).Latest,
	}
	body, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if len(body) > HistoryBytes {
		return errors.New("任务状态快照超过4 MiB，未保存，文件执行不受影响")
	}
	if _, err := atomicfile.Publish(h.StatusPath, body, ".syncmaid-status-*.tmp", h.Publish); err != nil {
		h.Err = fmt.Errorf("任务状态快照保存失败，不会重试同步: %w", err)
		return h.Err
	}
	h.statusDirty = false
	return nil
}

func (h *RunHistoryStore) Close() error {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var closeErr error
	if h.logFile != nil {
		closeErr = h.logFile.Close()
		h.logFile = nil
	}
	flushErr := h.flushStatusLocked()
	return errors.Join(closeErr, flushErr)
}

func (h *RunHistoryStore) Reload() RunHistoryData {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.logFile != nil {
		_ = h.logFile.Close()
		h.logFile = nil
	}
	h.Err = nil
	h.loadLocked()
	return cloneRunHistoryData(h.Data)
}

func (h *RunHistoryStore) Snapshot() RunHistoryData {
	h.mu.Lock()
	defer h.mu.Unlock()
	return cloneRunHistoryData(h.Data)
}

func (h *RunHistoryStore) maxFileBytes() int64 {
	if h.MaxFileBytes > 0 {
		return h.MaxFileBytes
	}
	return HistoryMaxFileBytes
}

func (h *RunHistoryStore) maxArchives() int {
	if h.MaxArchives > 0 {
		return h.MaxArchives
	}
	return HistoryMaxArchives
}

func (h *RunHistoryStore) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func listHistoryArchives(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && isHistoryArchiveName(name) {
			out = append(out, name)
		}
	}
	slices.SortFunc(out, compareArchiveNames)
	return out, nil
}

func isHistoryArchiveName(name string) bool {
	if !strings.HasPrefix(name, historyArchivePrefix) || !strings.HasSuffix(name, historyArchiveSuffix) {
		return false
	}
	stem := strings.TrimSuffix(strings.TrimPrefix(name, historyArchivePrefix), historyArchiveSuffix)
	return len(stem) > 0
}

func parseArchiveStem(name string) (base string, seq int) {
	stem := strings.TrimSuffix(strings.TrimPrefix(name, historyArchivePrefix), historyArchiveSuffix)
	// Expected stem is "20060102-150405" or "20060102-150405-<seq>".
	if len(stem) > 16 && stem[15] == '-' {
		if n, err := strconv.Atoi(stem[16:]); err == nil {
			return stem[:15], n
		}
	}
	return stem, 0
}

func compareArchiveNames(a, b string) int {
	ba, sa := parseArchiveStem(a)
	bb, sb := parseArchiveStem(b)
	return cmp.Or(cmp.Compare(ba, bb), cmp.Compare(sa, sb), cmp.Compare(a, b))
}
