//go:build e2e && windows

package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestE2EStartupSingleInstanceTrayAndExit(t *testing.T) {
	inst := newE2EInstall(t)
	if _, err := os.Stat(inst.dataDir); !os.IsNotExist(err) {
		t.Fatalf("expected Data dir to be absent before first run, got %v", err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	for _, locked := range []string{
		inst.dataDir,
		filepath.Join(inst.dir, ".syncmaid-owner.lock"),
		filepath.Join(inst.dataDir, ".syncmaid-owner.lock"),
	} {
		if _, err := os.Stat(locked); err != nil {
			t.Fatalf("expected ownership path %s: %v", locked, err)
		}
	}

	img, w, h := c.capture(win.ID)
	if w < 760 || h < 480 || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
		t.Fatalf("unexpected captured window image %dx%d (%v)", w, h, img.Bounds())
	}

	gear := c.waitNode(win.ID, 5*time.Second, "settings nav button", func(n autoNode) bool {
		return n.Role == "button" && !n.disabled() && (n.Label == "设置" || n.Label == "Settings" || n.Label == "設定")
	})
	c.pressNode(win.ID, gear)
	c.selectOption(win.ID, "", "简体中文 (zh-Hans)")
	c.waitText(win.ID, "界面语言", 5*time.Second)
	c.waitText(win.ID, "关闭到托盘", 5*time.Second)

	closeSwitch := c.waitNode(win.ID, 5*time.Second, "close-to-tray switch", func(n autoNode) bool {
		return n.Role == "switch" && strings.HasPrefix(n.Label, "关闭窗口：") && !n.disabled()
	})
	c.pressNode(win.ID, closeSwitch)

	settingsPath := filepath.Join(inst.dataDir, "settings-go.json")
	waitUntil(t, 5*time.Second, "CloseToTray saved", func() bool {
		b, err := os.ReadFile(settingsPath)
		return err == nil && (strings.Contains(string(b), `"CloseToTray": true`) || strings.Contains(string(b), `"CloseToTray":true`))
	})

	// Verify Level 1 icon rail navigation across Tasks, Topology, and History.
	c.press(win.ID, "button", "拓扑")
	c.waitText(win.ID, "跨任务路径拓扑", 5*time.Second)
	c.press(win.ID, "button", "记录")
	c.waitText(win.ID, "暂无符合条件的运行记录", 5*time.Second)
	c.press(win.ID, "button", "任务")
	c.waitText(win.ID, "+ 新建", 5*time.Second)

	if err := sendWMClose(proc.pid(), "SyncMaid"); err != nil {
		t.Fatal(err)
	}
	c.waitWindow("SyncMaid", boolPtr(false), 10*time.Second)

	out, err := inst.runSecondInstance()
	if err != nil {
		t.Fatalf("second instance activation failed: %v\noutput:\n%s", err, out)
	}
	c.waitWindow("SyncMaid", boolPtr(true), 10*time.Second)

	c.quitApp(win.ID)

	// Re-launch on the same install directory to prove file locks and socket were released cleanly.
	proc2 := inst.start()
	win2 := proc2.client.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	proc2.client.idle(win2.ID)
	proc2.client.quitApp(win2.ID)
}

func TestE2ETaskLifecyclePreviewRestartSyncAndLogWindow(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "source")
	targetTxt := filepath.Join(inst.workDir, "target-txt")
	targetAll := filepath.Join(inst.workDir, "target-all")
	writeTestFile(t, filepath.Join(sourceDir, "notes.txt"), "hello")
	writeTestFile(t, filepath.Join(sourceDir, "sub", "keep.txt"), "nested")
	writeTestFile(t, filepath.Join(sourceDir, "photo.jpg"), "img")
	if err := os.MkdirAll(targetTxt, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(targetAll, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)
	c.waitText(win.ID, "+ 新建", 5*time.Second)

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "E2E Sync")
	c.setValue(win.ID, "源目录路径", sourceDir)

	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "TextOnly")
	c.setValue(win.ID, "目标目录路径", targetTxt)
	c.press(win.ID, "radio", "结构化规则")
	c.setValue(win.ID, "filter-rule-value", "txt")

	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "AllFiles")
	c.setValue(win.ID, "目标目录路径", targetAll)

	c.press(win.ID, "button", "扫描预览")
	c.waitText(win.ID, "源目录过滤预览", 10*time.Second)
	c.waitText(win.ID, "notes.txt", 10*time.Second)
	c.setValue(win.ID, "快照路径检索", "notes.txt")
	c.waitText(win.ID, "路径检索结果 (1)", 5*time.Second)
	c.setValue(win.ID, "快照路径检索", "")
	c.press(win.ID, "button", "关闭预览")
	c.waitNoText(win.ID, "源目录过滤预览", 5*time.Second)

	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.waitText(win.ID, "E2E Sync", 5*time.Second)

	// Full restart to verify tasks-go.json persistence.
	c.quitApp(win.ID)

	proc = inst.start()
	c = proc.client
	win = c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)
	c.waitText(win.ID, "E2E Sync", 5*time.Second)
	c.waitText(win.ID, "TextOnly", 5*time.Second)
	c.waitText(win.ID, "AllFiles", 5*time.Second)

	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)

	if got := readTestFile(t, filepath.Join(targetTxt, "notes.txt")); got != "hello" {
		t.Fatalf("notes.txt = %q", got)
	}
	if got := readTestFile(t, filepath.Join(targetTxt, "sub", "keep.txt")); got != "nested" {
		t.Fatalf("sub/keep.txt = %q", got)
	}
	assertNoFile(t, filepath.Join(targetTxt, "photo.jpg"))
	if got := readTestFile(t, filepath.Join(targetAll, "photo.jpg")); got != "img" {
		t.Fatalf("photo.jpg = %q", got)
	}
	if _, err := os.Stat(filepath.Join(inst.dataDir, "history.jsonl")); err != nil {
		t.Fatalf("history.jsonl missing: %v", err)
	}

	c.press(win.ID, "button", "上次运行：成功")
	c.waitText(win.ID, "打开记录文件", 5*time.Second)
	c.waitText(win.ID, "TextOnly", 5*time.Second)
	c.waitText(win.ID, "AllFiles", 5*time.Second)
	c.waitText(win.ID, "完成", 5*time.Second)

	c.quitApp(win.ID)
	if _, err := os.Stat(filepath.Join(inst.dataDir, "task_status.json")); err != nil {
		t.Fatalf("task_status.json missing after clean exit: %v", err)
	}
}

func TestE2EMirrorConfirmDeclineCloseAndDelete(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")
	inst.seedSettings(`{"CloseToTray":true,"StartMinimized":false}`)

	sourceDir := filepath.Join(inst.workDir, "source")
	targetPerm := filepath.Join(inst.workDir, "target-perm")
	targetRecycle := filepath.Join(inst.workDir, "target-recycle")
	writeTestFile(t, filepath.Join(sourceDir, "keep.txt"), "stay")
	writeTestFile(t, filepath.Join(targetPerm, "keep.txt"), "stay")
	extraPerm := filepath.Join(targetPerm, "extra-perm.txt")
	writeTestFile(t, extraPerm, "delete-me")
	writeTestFile(t, filepath.Join(targetRecycle, "keep.txt"), "stay")
	extraRecycle := filepath.Join(targetRecycle, "syncmaid-e2e-recycle.txt")
	writeTestFile(t, extraRecycle, "trash-me")
	for i := 1; i <= 8; i++ {
		writeTestFile(t, filepath.Join(targetPerm, fmt.Sprintf("extra-guard-%d.txt", i)), "guard")
		writeTestFile(t, filepath.Join(targetRecycle, fmt.Sprintf("extra-guard-%d.txt", i)), "guard")
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "E2E Mirror")
	c.setValue(win.ID, "源目录路径", sourceDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "PermDest")
	c.setValue(win.ID, "目标目录路径", targetPerm)
	c.press(win.ID, "radio", "Mirror")
	c.selectOption(win.ID, "移至回收站", "永久删除 (Permanent)")
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// 1) Decline via button.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.waitText(win.ID, "extra-perm.txt", 5*time.Second)
	c.press(win.ID, "button", "拒绝并中止")
	c.waitNoText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	if got := readTestFile(t, extraPerm); got != "delete-me" {
		t.Fatalf("declined file changed: %q", got)
	}

	// 2) Decline via WM_CLOSE before hiding to tray.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	if err := sendWMClose(proc.pid(), "SyncMaid"); err != nil {
		t.Fatal(err)
	}
	c.waitWindow("SyncMaid", boolPtr(false), 10*time.Second)
	if out, err := inst.runSecondInstance(); err != nil {
		t.Fatalf("activation after WM_CLOSE failed: %v\n%s", err, out)
	}
	c.waitWindow("SyncMaid", boolPtr(true), 10*time.Second)
	c.waitNoText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	if got := readTestFile(t, extraPerm); got != "delete-me" {
		t.Fatalf("WM_CLOSE did not decline removal: %q", got)
	}

	// 3) Confirm permanent removal.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.pressContains(win.ID, "button", "确认执行删除")
	c.waitNoText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)
	if got := readTestFile(t, filepath.Join(targetPerm, "keep.txt")); got != "stay" {
		t.Fatalf("keep.txt = %q", got)
	}
	assertNoFile(t, extraPerm)

	// 4) Real Windows Shell Recycle Bin deletion.
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "RecycleDest")
	c.setValue(win.ID, "目标目录路径", targetRecycle)
	c.press(win.ID, "radio", "Mirror")
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.waitText(win.ID, "移至回收站", 5*time.Second)
	c.waitText(win.ID, "syncmaid-e2e-recycle.txt", 5*time.Second)
	c.pressContains(win.ID, "button", "确认执行删除")
	c.waitNoText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)
	if got := readTestFile(t, filepath.Join(targetRecycle, "keep.txt")); got != "stay" {
		t.Fatalf("recycle keep.txt = %q", got)
	}
	assertNoFile(t, extraRecycle)

	c.quitApp(win.ID)
}

func TestE2EMoveRoutingSuffixAndStop(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "move-src")
	txtTarget := filepath.Join(inst.workDir, "move-txt")
	restTarget := filepath.Join(inst.workDir, "move-rest")
	writeTestFile(t, filepath.Join(sourceDir, "a.txt"), "from-source")
	writeTestFile(t, filepath.Join(sourceDir, "sub", "b.txt"), "nested")
	writeTestFile(t, filepath.Join(sourceDir, "other.bin"), "binary")
	writeTestFile(t, filepath.Join(txtTarget, "a.txt"), "already-here")
	if err := os.MkdirAll(restTarget, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "E2E Move")
	c.press(win.ID, "radio", "Move")
	c.setValue(win.ID, "源目录路径", sourceDir)

	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "Texts")
	c.setValue(win.ID, "目标目录路径", txtTarget)
	c.selectOption(win.ID, "跳过", "冲突：自动追加数字后缀")
	c.press(win.ID, "radio", "结构化规则")
	c.setValue(win.ID, "filter-rule-value", "txt")

	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "Rest")
	c.setValue(win.ID, "目标目录路径", restTarget)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)

	assertNoFile(t, filepath.Join(sourceDir, "a.txt"))
	assertNoFile(t, filepath.Join(sourceDir, "sub", "b.txt"))
	assertNoFile(t, filepath.Join(sourceDir, "other.bin"))
	if got := readTestFile(t, filepath.Join(txtTarget, "a.txt")); got != "already-here" {
		t.Fatalf("existing a.txt overwritten: %q", got)
	}
	if got := readTestFile(t, filepath.Join(txtTarget, "a (2).txt")); got != "from-source" {
		t.Fatalf("numbered suffix file = %q", got)
	}
	if got := readTestFile(t, filepath.Join(txtTarget, "sub", "b.txt")); got != "nested" {
		t.Fatalf("sub/b.txt = %q", got)
	}
	if got := readTestFile(t, filepath.Join(restTarget, "other.bin")); got != "binary" {
		t.Fatalf("other.bin = %q", got)
	}

	// Add a multi-file Sync task + a follow-up task and run batch to test Stop mid-run & queue clearing.
	stopSrc := filepath.Join(inst.workDir, "stop-src")
	stopDst := filepath.Join(inst.workDir, "stop-dst")
	afterSrc := filepath.Join(inst.workDir, "after-src")
	afterDst := filepath.Join(inst.workDir, "after-dst")
	stopPayload := strings.Repeat("syncmaid-stop-test-", 3400) // ~64 KB
	for i := 0; i < 1500; i++ {
		writeTestFile(t, filepath.Join(stopSrc, fmt.Sprintf("item-%04d.dat", i)), stopPayload)
	}
	writeTestFile(t, filepath.Join(afterSrc, "later.txt"), "later")
	if err := os.MkdirAll(stopDst, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(afterDst, 0o700); err != nil {
		t.Fatal(err)
	}

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "Batch Stop")
	c.setValue(win.ID, "源目录路径", stopSrc)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "StopDst")
	c.setValue(win.ID, "目标目录路径", stopDst)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "After Stop")
	c.setValue(win.ID, "源目录路径", afterSrc)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "AfterDst")
	c.setValue(win.ID, "目标目录路径", afterDst)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	c.press(win.ID, "button", "全部运行")
	c.press(win.ID, "button", "停止")
	c.waitNoText(win.ID, "停止", 15*time.Second)
	c.waitNode(win.ID, 10*time.Second, "enabled Run all button after stop", func(n autoNode) bool {
		return n.Role == "button" && n.Label == "全部运行" && !n.disabled()
	})

	assertNoFile(t, filepath.Join(afterDst, "later.txt"))
	assertNoTempFiles(t, txtTarget, restTarget, stopDst, afterDst)

	c.quitApp(win.ID)
}

func TestE2ERealWatchFilesTriggerAndPause(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "watch-src")
	targetDir := filepath.Join(inst.workDir, "watch-dst")
	writeTestFile(t, filepath.Join(sourceDir, "initial.txt"), "v1")
	if err := os.MkdirAll(targetDir, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "E2E Watch")
	c.press(win.ID, "radio", "监视")
	c.setValue(win.ID, "静默等待 (1-600s)", "1")
	c.setValue(win.ID, "源目录路径", sourceDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "WatchedTarget")
	c.setValue(win.ID, "目标目录路径", targetDir)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// Trigger real mygo.WatchFiles OS events after enrollment.
	writeTestFile(t, filepath.Join(sourceDir, "live.txt"), "live")
	writeTestFile(t, filepath.Join(sourceDir, "initial.txt"), "v2")
	waitUntil(t, 15*time.Second, "live WatchFiles sync", func() bool {
		b1, e1 := os.ReadFile(filepath.Join(targetDir, "live.txt"))
		b2, e2 := os.ReadFile(filepath.Join(targetDir, "initial.txt"))
		return e1 == nil && e2 == nil && string(b1) == "live" && string(b2) == "v2"
	})
	c.waitText(win.ID, "上次运行：成功", 10*time.Second)

	c.press(win.ID, "switch", "自动触发：运行中")
	c.waitText(win.ID, "自动触发：已暂停", 5*time.Second)
	writeTestFile(t, filepath.Join(sourceDir, "paused.txt"), "paused")
	time.Sleep(2500 * time.Millisecond)
	assertNoFile(t, filepath.Join(targetDir, "paused.txt"))

	c.press(win.ID, "switch", "自动触发：已暂停")
	c.waitText(win.ID, "自动触发：运行中", 5*time.Second)
	time.Sleep(300 * time.Millisecond)
	writeTestFile(t, filepath.Join(sourceDir, "resumed.txt"), "resumed")
	waitUntil(t, 15*time.Second, "resumed WatchFiles sync", func() bool {
		b1, e1 := os.ReadFile(filepath.Join(targetDir, "paused.txt"))
		b2, e2 := os.ReadFile(filepath.Join(targetDir, "resumed.txt"))
		return e1 == nil && e2 == nil && string(b1) == "paused" && string(b2) == "resumed"
	})

	c.quitApp(win.ID)
}

func TestE2ELanguageSwitchPersistenceAndBackupRecovery(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "recover-src")
	if err := os.MkdirAll(sourceDir, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	// Part A: Switch languages and verify Data/locale persistence across restart.
	c.press(win.ID, "button", "设置")
	c.selectOption(win.ID, "", "English (en)")
	c.waitText(win.ID, "Settings", 5*time.Second)
	c.waitText(win.ID, "Open Data Folder", 5*time.Second)
	localePath := filepath.Join(inst.dataDir, "locale")
	waitUntil(t, 5*time.Second, "Data/locale == en", func() bool {
		return strings.TrimSpace(readTestFile(t, localePath)) == "en"
	})

	c.selectOption(win.ID, "English", "日本語 (ja)")
	c.waitText(win.ID, "設定", 5*time.Second)
	waitUntil(t, 5*time.Second, "Data/locale == ja", func() bool {
		return strings.TrimSpace(readTestFile(t, localePath)) == "ja"
	})
	c.quitApp(win.ID)

	proc = inst.start()
	c = proc.client
	win = c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)
	c.waitText(win.ID, "設定", 5*time.Second)
	c.waitText(win.ID, "+ 新規", 5*time.Second)

	c.press(win.ID, "button", "設定")
	c.selectOption(win.ID, "日本語", "简体中文 (zh-Hans)")
	c.waitText(win.ID, "界面语言", 5*time.Second)
	c.waitText(win.ID, "打开 Data 目录", 5*time.Second)
	waitUntil(t, 5*time.Second, "Data/locale == zh-Hans", func() bool {
		return strings.TrimSpace(readTestFile(t, localePath)) == "zh-Hans"
	})
	gearCount := 0
	for _, n := range c.tree(win.ID) {
		if n.Role == "button" && n.Label == "设置" {
			gearCount++
		}
	}
	if gearCount != 1 {
		t.Fatalf("expected exactly 1 settings gear button while settings open, got %d", gearCount)
	}
	c.press(win.ID, "button", "任务")

	// Part B: Save twice to create tasks-go.json + tasks-go.json.bak, corrupt primary, recover via UI.
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "Recoverable")
	c.setValue(win.ID, "源目录路径", sourceDir)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.waitText(win.ID, "Recoverable", 5*time.Second)

	c.press(win.ID, "button", "编辑任务")
	c.setValue(win.ID, "任务名称", "Recoverable V2")
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.waitText(win.ID, "Recoverable V2", 5*time.Second)

	c.quitApp(win.ID)

	tasksPath := filepath.Join(inst.dataDir, "tasks-go.json")
	if _, err := os.Stat(tasksPath + ".bak"); err != nil {
		t.Fatalf("expected backup file %s.bak: %v", tasksPath, err)
	}
	const corruptBytes = "{corrupt-json"
	writeTestFile(t, tasksPath, corruptBytes)

	proc = inst.start("SYNCMAID_E2E_DIALOG_BUTTON=1")
	c = proc.client
	win = c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)
	c.waitText(win.ID, "tasks-go.json 读取或校验失败", 5*time.Second)
	c.press(win.ID, "button", "从 .bak 恢复…")
	c.waitText(win.ID, "配置损坏恢复 (.bak)", 5*time.Second)
	c.press(win.ID, "button", "确认从 .bak 恢复")
	c.waitNoText(win.ID, "配置损坏恢复 (.bak)", 10*time.Second)
	c.waitText(win.ID, "Recoverable", 5*time.Second)

	restored := readTestFile(t, tasksPath)
	var parsed any
	if err := json.Unmarshal([]byte(restored), &parsed); err != nil {
		t.Fatalf("recovered tasks-go.json invalid JSON: %v\n%s", err, restored)
	}
	if !strings.Contains(restored, "Recoverable") {
		t.Fatalf("recovered tasks-go.json missing task: %s", restored)
	}
	rejected, err := filepath.Glob(filepath.Join(inst.dataDir, "tasks-go.json.rejected-*"))
	if err != nil || len(rejected) != 1 || readTestFile(t, rejected[0]) != corruptBytes {
		t.Fatalf("expected rejected corrupt archive with original bytes, got %v err=%v", rejected, err)
	}

	c.quitApp(win.ID)
}

func TestE2ELegacyImportAndRegexMigration(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "legacy-src")
	targetDir := filepath.Join(inst.workDir, "legacy-dst")
	writeTestFile(t, filepath.Join(sourceDir, "match.txt"), "yes")
	writeTestFile(t, filepath.Join(sourceDir, "skip.bin"), "no")
	if err := os.MkdirAll(targetDir, 0o700); err != nil {
		t.Fatal(err)
	}

	legacyPath := filepath.Join(inst.workDir, "legacy-tasks.json")
	legacyPayload, err := json.Marshal([]map[string]any{{
		"Name":       "Legacy Regex Task",
		"SourcePath": sourceDir,
		"Trigger":    map[string]any{"kind": "watch", "SettleSeconds": 10},
		"Kind":       "Sync",
		"Destinations": []map[string]any{{
			"Name":     "RegexDest",
			"Target":   map[string]any{"kind": "local", "Path": targetDir},
			"Strategy": "AddOnly",
			"Filters":  []map[string]any{{"kind": "regex", "Pattern": `\.txt$`}},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, legacyPath, string(legacyPayload))

	proc := inst.start("SYNCMAID_E2E_OPEN_PATH=" + legacyPath)
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	c.press(win.ID, "button", "设置")
	c.press(win.ID, "button", "导入旧版任务配置…")
	c.waitText(win.ID, "旧版配置导入预览", 10*time.Second)
	c.waitText(win.ID, "Legacy Regex Task", 5*time.Second)
	c.press(win.ID, "button", "确认追加导入")
	c.waitNoText(win.ID, "旧版配置导入预览", 10*time.Second)
	c.press(win.ID, "button", "任务")
	c.waitText(win.ID, "Legacy Regex Task", 5*time.Second)
	c.waitText(win.ID, "手动", 5*time.Second)

	if got := readTestFile(t, legacyPath); got != string(legacyPayload) {
		t.Fatalf("legacy tasks.json was modified")
	}

	// Unconfirmed regex must block execution before migration.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：失败", 10*time.Second)
	assertNoFile(t, filepath.Join(targetDir, "match.txt"))

	c.press(win.ID, "button", "复核正则")
	c.waitText(win.ID, "旧版正则迁移人工复核", 5*time.Second)
	c.setValue(win.ID, "RegexSamples", "match.txt")
	c.press(win.ID, "button", "运行样本预览")
	c.waitText(win.ID, "MATCHED", 10*time.Second)
	c.press(win.ID, "button", "确认并保存签名")
	c.waitNoText(win.ID, "旧版正则迁移人工复核", 10*time.Second)

	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)
	if got := readTestFile(t, filepath.Join(targetDir, "match.txt")); got != "yes" {
		t.Fatalf("match.txt = %q", got)
	}
	assertNoFile(t, filepath.Join(targetDir, "skip.bin"))

	c.quitApp(win.ID)
}

func TestE2ELargeSourcePreviewProfileAndTopologyCascade(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	root := t.TempDir()
	sourceDir := filepath.Join(root, "BigSource")
	for i := 1; i <= 12; i++ {
		writeTestFile(t, filepath.Join(sourceDir, "Media", fmt.Sprintf("photo%02d.jpg", i)), "img")
	}
	for i := 1; i <= 10; i++ {
		writeTestFile(t, filepath.Join(sourceDir, "Docs", fmt.Sprintf("doc%02d.txt", i)), "doc")
	}
	for i := 1; i <= 4; i++ {
		writeTestFile(t, filepath.Join(sourceDir, fmt.Sprintf("note%02d.md", i)), "note")
	}

	mirrorDir := filepath.Join(root, "SMBMirror")
	for i := 1; i <= 15; i++ {
		writeTestFile(t, filepath.Join(mirrorDir, "OldA", fmt.Sprintf("old%02d.txt", i)), "stale-a")
	}
	for i := 1; i <= 10; i++ {
		writeTestFile(t, filepath.Join(mirrorDir, "OldB", fmt.Sprintf("bak%02d.txt", i)), "stale-b")
	}

	txtTargetDir := filepath.Join(root, "DocsOnlyTarget")
	cascadeDestDir := filepath.Join(root, "CascadeArchive")
	for _, dir := range []string{txtTargetDir, cascadeDestDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	// 1. Create "Big Mirror" Sync task with all-files Mirror destination.
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "Big Mirror")
	c.setValue(win.ID, "源目录路径", sourceDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "SMB Mirror")
	c.setValue(win.ID, "目标目录路径", mirrorDir)
	c.press(win.ID, "radio", "Mirror")
	c.selectOption(win.ID, "移至回收站", "永久删除 (Permanent)")
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// 2. Open Source Preview panel, inspect extension chips & instant search.
	c.press(win.ID, "button", "扫描预览")
	c.waitText(win.ID, "高频扩展名：", 10*time.Second)
	c.waitText(win.ID, ".jpg (12)", 5*time.Second)
	c.setValue(win.ID, "快照路径检索", "photo01")
	c.waitText(win.ID, "路径检索结果 (1)", 5*time.Second)
	c.waitText(win.ID, "Media/photo01.jpg", 5*time.Second)
	c.setValue(win.ID, "快照路径检索", "")

	// 3. Add a filtered Add-only target while preview is open, then close preview & save.
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "Docs Only")
	c.setValue(win.ID, "目标目录路径", txtTargetDir)
	c.press(win.ID, "radio", "结构化规则")
	c.setValue(win.ID, "filter-rule-value", "txt")
	c.press(win.ID, "button", "关闭预览")
	c.waitNoText(win.ID, "源目录过滤预览", 5*time.Second)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// 4. Mirror confirmation lists extra paths and declines cleanly.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "Mirror 大规模删前确认", 10*time.Second)
	c.waitText(win.ID, "OldA/old01.txt", 5*time.Second)
	c.press(win.ID, "button", "拒绝并中止")
	c.waitNoText(win.ID, "Mirror 大规模删前确认", 10*time.Second)

	// 5. Create downstream task sourced from mirrorDir & verify Topology view.
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "Downstream Sync")
	c.setValue(win.ID, "源目录路径", mirrorDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "Archive")
	c.setValue(win.ID, "目标目录路径", cascadeDestDir)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	c.press(win.ID, "button", "拓扑")
	c.waitText(win.ID, "级联链路 1", 5*time.Second)
	c.waitText(win.ID, "Big Mirror", 5*time.Second)
	c.waitText(win.ID, "SMBMirror", 5*time.Second)
	c.waitText(win.ID, "Downstream Sync", 5*time.Second)

	c.quitApp(win.ID)
}

func TestE2EExecutionProgressBannerAndHistoryAudit(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	sourceDir := filepath.Join(inst.workDir, "src")
	sourceDir2 := filepath.Join(inst.workDir, "src2")
	okTarget := filepath.Join(inst.workDir, "ok-target")
	missingTarget := filepath.Join(inst.workDir, "missing-target")
	writeTestFile(t, filepath.Join(sourceDir, "a.txt"), "alpha")
	writeTestFile(t, filepath.Join(sourceDir2, "b.txt"), "beta")
	if err := os.MkdirAll(okTarget, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	// Task 1: healthy sync
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "GoodSync")
	c.setValue(win.ID, "源目录路径", sourceDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "OkDest")
	c.setValue(win.ID, "目标目录路径", okTarget)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)

	// Task 2: target path does not exist -> fails cleanly and records error in history
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "FailSync")
	c.setValue(win.ID, "源目录路径", sourceDir2)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "BadDest")
	c.setValue(win.ID, "目标目录路径", missingTarget)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "上次运行：失败", 15*time.Second)

	// Click last-run strip on FailSync -> jumps to History view
	c.press(win.ID, "button", "上次运行：失败")
	c.waitText(win.ID, "打开记录文件", 5*time.Second)
	c.waitText(win.ID, "FailSync", 5*time.Second)
	c.waitText(win.ID, "目录不可访问", 5*time.Second)

	// Switch task filter to All Tasks so both GoodSync and FailSync are in scope
	c.selectOption(win.ID, "FailSync", "全部任务")
	c.waitText(win.ID, "GoodSync", 5*time.Second)

	// Abnormal filter isolates FailSync
	c.press(win.ID, "radio", "异常")
	c.waitNoText(win.ID, "GoodSync", 5*time.Second)
	c.waitText(win.ID, "FailSync", 5*time.Second)

	// All filter restores GoodSync
	c.press(win.ID, "radio", "全部")
	c.waitText(win.ID, "GoodSync", 5*time.Second)

	c.quitApp(win.ID)
}

func TestE2EEditCascadedTaskWhileDownstreamRuns(t *testing.T) {
	inst := newE2EInstall(t)
	inst.seedLocale("zh-Hans")

	srcA := filepath.Join(inst.workDir, "src-a")
	midDir := filepath.Join(inst.workDir, "mid-dir")
	dstB := filepath.Join(inst.workDir, "dst-b")
	writeTestFile(t, filepath.Join(srcA, "upstream.txt"), "up")
	payload := strings.Repeat("syncmaid-e2e-data-", 1792) // ~32 KB
	const fileCount = 900
	for i := 0; i < fileCount; i++ {
		writeTestFile(t, filepath.Join(midDir, fmt.Sprintf("batch-%03d.dat", i)), payload)
	}
	if err := os.MkdirAll(dstB, 0o700); err != nil {
		t.Fatal(err)
	}

	proc := inst.start()
	c := proc.client
	win := c.waitWindow("SyncMaid", boolPtr(true), 15*time.Second)
	c.idle(win.ID)

	// Create upstream task A (srcA -> midDir)
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "UpstreamA")
	c.setValue(win.ID, "源目录路径", srcA)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "MidTarget")
	c.setValue(win.ID, "目标目录路径", midDir)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// Create cascaded downstream task B (midDir -> dstB)
	c.press(win.ID, "button", "+ 新建")
	c.setValue(win.ID, "任务名称", "DownstreamB")
	c.setValue(win.ID, "源目录路径", midDir)
	c.press(win.ID, "button", "+ 添加目标")
	c.setValue(win.ID, "目标名称", "DstBTarget")
	c.setValue(win.ID, "目标目录路径", dstB)
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)

	// Start DownstreamB running; verify editing lock banner & disabled Edit button while running.
	c.press(win.ID, "button", "▶ 运行")
	c.waitText(win.ID, "停止", 10*time.Second)
	c.waitText(win.ID, "任务运行中，已锁定任务与目标编辑及保存。", 5*time.Second)
	c.waitNode(win.ID, 5*time.Second, "disabled edit button on running task", func(n autoNode) bool {
		return n.Role == "button" && n.Label == "编辑任务" && n.disabled()
	})

	// Wait for DownstreamB to finish, then edit UpstreamA and verify disk state + sync output.
	c.waitNoText(win.ID, "停止", 45*time.Second)
	c.waitText(win.ID, "上次运行：成功", 15*time.Second)

	c.pressContains(win.ID, "button", "UpstreamA")
	c.press(win.ID, "button", "编辑任务")
	c.setValue(win.ID, "任务名称", "UpstreamA-Edited")
	c.press(win.ID, "button", "保存任务")
	c.waitNoButton(win.ID, "保存任务", 10*time.Second)
	c.waitText(win.ID, "UpstreamA-Edited", 5*time.Second)

	tasksJSON, err := os.ReadFile(filepath.Join(inst.dataDir, "tasks-go.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tasksJSON), `"UpstreamA-Edited"`) {
		t.Fatalf("expected tasks-go.json to persist UpstreamA-Edited, got:\n%s", string(tasksJSON))
	}
	if got := readTestFile(t, filepath.Join(dstB, "batch-000.dat")); got != payload {
		t.Fatalf("downstream file content mismatch")
	}

	c.quitApp(win.ID)
}
