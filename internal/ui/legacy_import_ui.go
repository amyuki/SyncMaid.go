package ui

import (
	"encoding/json"
	"path/filepath"

	"syncmaid/internal/appcore"
	"syncmaid/internal/atomicfile"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/winutil"

	"github.com/egoist/mygo"
)

var e2eOpenDialogPath func() string

func (ctrl *Controller) pickAndPreviewLegacyTasks() {
	go func() {
		var paths []string
		if e2eOpenDialogPath != nil {
			if p := e2eOpenDialogPath(); p != "" {
				paths = []string{p}
			}
		}
		if len(paths) == 0 {
			defaultDir := ctrl.install.LegacyData
			if defaultDir == "" {
				defaultDir = ctrl.install.Directory
			}
			var err error
			paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent:      ctrl.win,
				Title:       ctrl.t("导入旧版 tasks.json"),
				DefaultPath: defaultDir,
				Filters:     []mygo.FileFilter{{Name: "tasks.json", Extensions: []string{"json"}}},
			})
			if err != nil || len(paths) == 0 {
				return
			}
		}
		imp, err := appcore.ReadLegacyImport(paths[0], ctrl.st.Library)
		ctrl.dispatch(func() {
			if err != nil {
				ctrl.setToast(err.Error(), true, false)
				return
			}
			ctrl.st.Modal = state.ModalState{
				Kind:         state.ModalLegacyImport,
				LegacyImport: imp,
			}
		})
	}()
}

func (ctrl *Controller) confirmLegacyImport() {
	imp := ctrl.st.Modal.LegacyImport
	if imp == nil || ctrl.st.Library == nil {
		ctrl.st.Modal = state.ModalState{}
		return
	}
	nextLib, err := ctrl.st.Library.AppendImport(imp)
	if err != nil {
		ctrl.setToast(err.Error(), true, false)
		return
	}
	ctrl.st.Library = nextLib
	ctrl.st.Modal = state.ModalState{}
	if len(imp.Tasks) > 0 {
		ctrl.st.ForceSelectTask(imp.Tasks[len(imp.Tasks)-1].ID)
	}
	ctrl.rebuildSchedulers()
	ctrl.setToast(ctrl.t("已导入旧版任务"), false, false)
}

func (ctrl *Controller) importLegacySettings() {
	go func() {
		defaultDir := ctrl.install.LegacyData
		if defaultDir == "" {
			defaultDir = ctrl.install.Directory
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      ctrl.win,
			Title:       ctrl.t("导入旧版 settings.json"),
			DefaultPath: defaultDir,
			Filters:     []mygo.FileFilter{{Name: "settings.json", Extensions: []string{"json"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ver, err := atomicfile.ReadRegular(paths[0], 64*1024)
		if err != nil {
			ctrl.dispatch(func() { ctrl.setToast(err.Error(), true, false) })
			return
		}
		if ver.Info == nil {
			ctrl.dispatch(func() { ctrl.setToast("settings.json not found", true, false) })
			return
		}
		var raw struct {
			CloseToTray    *bool `json:"close_to_tray"`
			StartMinimized *bool `json:"start_minimized"`
			ClosePascal    *bool `json:"CloseToTray"`
			StartPascal    *bool `json:"StartMinimized"`
		}
		if err := json.Unmarshal(ver.Data, &raw); err != nil {
			ctrl.dispatch(func() { ctrl.setToast(err.Error(), true, false) })
			return
		}
		ctrl.dispatch(func() {
			next := ctrl.st.Settings
			if raw.CloseToTray != nil {
				next.CloseToTray = *raw.CloseToTray
			} else if raw.ClosePascal != nil {
				next.CloseToTray = *raw.ClosePascal
			}
			if raw.StartMinimized != nil {
				next.StartMinimized = *raw.StartMinimized
			} else if raw.StartPascal != nil {
				next.StartMinimized = *raw.StartPascal
			}
			if ctrl.settingsStore != nil {
				if err := ctrl.settingsStore.Save(next); err != nil {
					ctrl.setToast(err.Error(), true, false)
					return
				}
				ctrl.st.Settings = ctrl.settingsStore.Value
			} else {
				ctrl.st.Settings = next
			}
			ctrl.setToast(ctrl.t("已导入旧版常规设置"), false, false)
		})
	}()
}

func (ctrl *Controller) openLegacyLog() {
	if ctrl.install.LegacyData == "" {
		return
	}
	logPath := filepath.Join(ctrl.install.LegacyData, "syncmaid.log")
	if ver, err := atomicfile.ReadRegular(logPath, 1<<20); err == nil && ver.Info != nil {
		_ = mygo.Shell.OpenPath(logPath)
		return
	}
	statusPath := filepath.Join(ctrl.install.LegacyData, "status.json")
	if ver, err := atomicfile.ReadRegular(statusPath, 1<<20); err == nil && ver.Info != nil {
		_ = mygo.Shell.OpenPath(statusPath)
		return
	}
	_ = winutil.PrepareDataDirectory(ctrl.install.Data)
	_ = mygo.Shell.OpenPath(ctrl.install.Directory)
}
