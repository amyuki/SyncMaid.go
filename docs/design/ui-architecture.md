# SyncMaid 新版 UI 架构设计文档（MyGo v0.10.0）

对应视觉与交互规范：[ui-spec.html](ui-spec.html)  
设计原则：**Swiss International Typographic Style × Modern Utility Tool**、样式（色彩与几何圆角）与布局/控件彻底解耦、UI 线程单一状态所有权、无样式 `*Base` 原语组合、Clean-Room 独立构建。

---

## 1. 架构目标与核心约束

1. **严格维持 `main.go` 入口契约**：`internal/ui` 对外暴露的入口保持不变：
   ```go
   type Assets struct {
       Locales  embed.FS
       Icons    embed.FS
       AppIcon  []byte
       MygoJSON []byte
   }

   func Main(assets Assets) int
   ```
2. **渲染与副作用隔离（遵守 `AGENT.md`）**：所有 View / Widget 构建函数均为纯描述函数 `func(c *ui.Context, ...)`，严禁在渲染阶段执行文件 I/O、注册系统监听或启动后台协程；所有状态变更通过主线程事件分发或 `win.Update(func() { ... })` 完成。
3. **样式与布局/控件彻底解耦**：色彩（Light / Dark、Pantone 2027 Aqua Splash `14-4812` 色系）与几何形态（`0px` 瑞士直角 vs `4px` 现代微圆角）完全收拢于 `internal/ui/theme`；`kit`、`widgets`、`views` 严禁出现硬编码 HEX 色值或圆角像素。
4. **可测试性与低认知负担**：纯状态机与草稿投影放在零 UI 框架依赖的 `internal/ui/state`，可直接用标准 `go test` 测试；控件与界面可用 MyGo `ui.NewTester(view, w, h)` 进行无头布局与交互测试。

---

## 2. 六层单向依赖架构与目录结构

```mermaid
flowchart TD
    Main["main.go / assets.go (repo root)"] --> UI["internal/ui (Main & runtime 协调层)"]
    UI --> Views["internal/ui/views (7 组界面视图 + 窗口外壳)"]
    UI --> State["internal/ui/state (纯状态机 / Reducer / 草稿模型)"]
    UI --> Theme["internal/ui/theme (ColorPalette + GeometrySpec)"]
    Views --> Widgets["internal/ui/widgets (7 个业务复合控件)"]
    Views --> Kit["internal/ui/kit (样式解耦的基础控件库)"]
    Views --> State
    Views --> Theme
    Widgets --> Kit
    Widgets --> State
    Widgets --> Theme
    Kit --> Theme
    Kit --> MyGoBase["github.com/egoist/mygo/ui (*Base 无样式原语)"]
    State --> Core["internal/appcore, taskconfig, taskstore, filefilter, syncengine, winutil"]
```

### 2.1 包结构与依赖铁律

| 包路径 | 职责 | 允许导入 | 禁止导入 |
| --- | --- | --- | --- |
| `internal/ui/theme` | 色彩盘、几何 Token、字体与间距尺度、MyGo `ui.Theme` 桥接 | `github.com/egoist/mygo/ui` | `state`、`appcore`、任何业务包 |
| `internal/ui/state` | `AppState`、`TaskDraft`、`ModalState` 判别联合、拓扑计算、纯 Reducer | `appcore`、`taskconfig`、`taskstore`、`filefilter`、`syncengine`、`winutil` | `github.com/egoist/mygo`（零 UI 依赖） |
| `internal/ui/kit` | 基于 MyGo `*Base` 原语封装的可换肤基础控件、`HelpPopover`、`SwissTable`、`PathInput` | `mygo/ui`、`theme` | `state`、`appcore`、业务包 |
| `internal/ui/widgets` | 对应设计稿第 03 节的 7 个业务复合控件（通过 Props + 回调交互） | `mygo/ui`、`theme`、`kit`、`appcore`/`taskconfig`/`syncengine` 只读类型 | `runtime`、OS 文件/弹窗 I/O |
| `internal/ui/views` | 窗口标题栏、左导航轨、Plate 01–07 视图与弹窗宿主 | `mygo/ui`、`theme`、`kit`、`widgets`、`state` | `runtime`、后台并发与磁盘写入 |
| `internal/ui` (`runtime`) | `Main(assets)`、单实例锁、托盘、串行执行器、Watch/Cron 调度、文件选择器协程、`i18n` | 全部子包 + `github.com/egoist/mygo` + 后端全部包 | — |

---

## 3. 样式与布局/控件的解耦设计（`theme` & `kit`）

### 3.1 `ThemeSpec`：色彩与几何完全正交

将「颜色」与「几何/圆角/阴影」拆分为两个独立结构体组合为 `*theme.Spec`，使切换亮暗色主题与切换「瑞士直角 0px / 现代微圆角 4px」互不干扰。

```go
package theme

import "github.com/egoist/mygo/ui"

type ColorPalette struct {
    Name string

    // 画布与层级表面
    Canvas, Surface, Subtle, Hover, Pressed, Inverse ui.Color
    BorderHairline, BorderStrong                     ui.Color
    TextPrimary, TextSecondary, TextMuted, TextInv   ui.Color

    // Pantone 2027 Aqua Splash (14-4812) 与深青主交互 (17-5117)
    BrandPrimary, BrandPrimaryHover, BrandPrimaryPress, BrandPrimaryText ui.Color
    Aqua, AquaSoft, AquaInk                                              ui.Color

    // 语义色（源自 Pantone 互补 / 拆分互补 / 四分体色卡）
    Danger, DangerHover, DangerSoft, DangerBorder ui.Color // 16-1617
    Warning, WarningSoft, WarningBorder           ui.Color // 14-1026
    Success, SuccessSoft, SuccessBorder           ui.Color // 13-0331
    MoveAccent, MoveSoft, MoveBorder              ui.Color // 16-3823

    FocusRing, Scrim ui.Color
}

type GeometrySpec struct {
    Name           string
    RadiusSM       float32 // Swiss: 0, Modern: 3
    RadiusMD       float32 // Swiss: 0, Modern: 4
    RadiusLG       float32 // Swiss: 0, Modern: 6
    RadiusPill     float32 // Swiss: 0, Modern: 999
    BorderWidth    float32 // 1px
    ActiveBarWidth float32 // 3px (Aqua Splash 活跃边条)
    ControlHeight  float32 // 30px
    ControlHeightS float32 // 26px
    RailWidth      float32 // 68px
    TaskListWidth  float32 // 264px
    UseShadows     bool    // Swiss: false (纯 1px 描边), Modern: true
}

type Spec struct {
    Colors   ColorPalette
    Geometry GeometrySpec
    FontSans string  // "Inter, Segoe UI, Microsoft YaHei UI"
    FontMono string  // "JetBrains Mono, Cascadia Mono, Consolas"
    SpaceUnit float32 // 4px
}
```

预设构造函数与运行时切换：
- 色彩预设：`SwissLight()`（主画布 `#F6F8FA`、表面 `#FFFFFF`、主交互深青 `#286669`、高光 `#7EC8CC`）、`SwissDark()`（画布 `#0E1315`、表面 `#151C1F`、主交互 `#7EC8CC` 配深字 `#0E1315`）。
- 几何预设：`SwissSharpGeometry()`（全 `0px` 直角、`UseShadows: false`）、`ModernSoftGeometry()`（`3/4/6/999px`、`UseShadows: true`）。
- MyGo 原生桥接：`(s *Spec) ToMyGoTheme() ui.Theme` 将 `Colors`、`RadiusMD`、`FontSans`、`FocusRing` 与直角/平齐 `ScrollbarStyle` 注入 `c.SetTheme(&t)`，保证原生文本选区、滚动条、焦点环与自定义控件视觉一致。

### 3.2 `kit` 控件封装策略（基于 MyGo `*Base` 原语）

| `kit` 控件 | 底层 MyGo 原语 | 从 `*theme.Spec` 读取的样式契约 |
| --- | --- | --- |
| `kit.Button` (`Primary`/`Secondary`/`Ghost`/`Danger`) | `ui.ButtonBase` | `RadiusMD`、`ControlHeight`、`Hovered()`/`Pressed()`/`FocusVisible()` 动态查 `Spec.Colors` |
| `kit.TextInput` / `kit.PathInput` / `kit.NumberUnit` | `ui.TextInputBase` + `kit.Button` | `FontMono`（路径与数值）、`BorderStrong` / `Danger` 错误态、只读 `Subtle` 底色 |
| `kit.Segmented` | `ui.SegmentedBase` | 外框 `Subtle` + `RadiusMD`，激活段 `Surface` + `BorderHairline` + `RadiusSM` |
| `kit.Switch` / `kit.Checkbox` | `ui.SwitchBase` / `ui.CheckboxBase` | `RadiusPill` / `RadiusSM`、`BrandPrimary` 激活轨道 |
| `kit.Select` | `ui.SelectBase` + `ui.Overlay` | `Surface` + `ShadowOverlay`（依据 `Geometry.UseShadows` 决定用描边或阴影） |
| `kit.HelpPopover` (`?` 按钮) | `ui.PopoverBase` + `ui.Overlay` + `Attach` | 极简 `15x15` 圆形/方形 `?` 触发器；左边界固定 `3px` `Spec.Colors.Aqua` 指示条 |
| `kit.StatusTag` / `kit.RazorProgress` / `kit.Strip` | `ui.Row` / `ui.Box` + `Painter` | `FontFeatures("tnum")`、确定进度 `[0,1]` 与 `-1` 不确定态动画条 |
| `kit.SwissTable` | `ui.Table` / `ui.List`（虚拟化） | `Subtle` 表头、`BorderHairline` 1px 网格线、`AquaSoft` 选中行、右对齐等宽数字列 |

---

## 4. 核心状态机与并发边界（`state` & `runtime`）

### 4.1 `AppState`（UI 主线程独占）

```go
type NavSection uint8
const (
    NavTasks NavSection = iota
    NavHistory
    NavTopology
    NavSettings
)

type AppState struct {
    // 1. 后端不可变快照（由 runtime 推送）
    Library       *appcore.SavedTaskLibrary
    LoadErr       *taskstore.LoadError       // 非 nil 且不可用时触发损坏恢复界面
    History       appcore.RunHistoryData
    LiveRun       *appcore.LiveRunSnapshot   // nil 表示空闲
    BatchQueue    []taskconfig.ID
    AutoTriggers  AutoServiceMode            // Serving | Paused | Stopped
    Settings      winutil.CommonSettings
    SettingsErr   error
    LocaleTag     string                     // "", "en", "ja", "zh-Hans", "zh-Hant"
    StartupStatus winutil.StartupStatus
    DataDir       string

    // 2. UI 视图与编辑态
    ActiveNav       NavSection
    SelectedTaskID  taskconfig.ID
    Draft           *TaskDraft                // 含 FilterEditor 投影、Dirty 标记、校验错误
    EditingTaskInfo bool                      // 主工作区基础信息原地编辑展开态
    EditingDestID   taskconfig.ID             // 主工作区当前展开编辑的目标 ID
    DryRun          *DryRunState              // *appcore.RoutePreview + 搜索词 + 选中过滤芯片
    HistoryFilter   HistoryFilterState        // Category (All|Abnormal|Auto) + TaskID + SelectedRunID
    ThemeDark       bool
    GeometryModern  bool

    // 3. 单一模态判别联合（同一时刻至多一个阻断弹窗）
    Modal ModalState
    Toast *ToastState
}
```

### 4.2 `ModalState` 判别联合（消除布尔冲突）

| 模态类型 | 携带载荷 | 触发来源与退出行为 |
| --- | --- | --- |
| `ModalNone` | — | 无弹窗 |
| `ModalMirrorConfirm` | `syncengine.MirrorPreview` + `Reply chan<- error` | 运行线程阻塞等待；确认回传 `nil`，拒绝或关窗回传 `syncengine.ErrMirrorDeclined` |
| `ModalRegexReview` | `TaskID`, `DestID`, `filefilter.RegexSpec`, `*filefilter.RegexPreview`, `SamplesText` | 打开旧版正则任务复核；支持测试 1–16 条样本并保存 `filefilter.ReviewedRegex` |
| `ModalBackupRecovery` | `*taskstore.LoadError`（含 `CanRecover()`、`BackupTasks()`） | 主任务文件损坏/丢失且 `.bak` 有效；执行 `LoadError.Recover()` |
| `ModalLegacyImport` | `*appcore.LegacyImport` | 预览待导入任务与自动转为 `manual` 的提示，确认后调用 `Library.AppendImport` |
| `ModalConfirmDelete` | `TargetKind` (`Task` \| `Dest`), `ID`, `Name` | 删前二次确认；删除任务期间抑制自动触发 |
| `ModalUnsavedGuard` | `PendingAction`（切任务 / 启动运行 / 导入） | 草稿 `Dirty` 时拦截切换操作，提供「保存」「放弃」「取消」 |

### 4.3 并发时序与线程边界

```mermaid
sequenceDiagram
    participant UI as UI Main Thread (MyGo)
    participant Sched as Watch/Cron Scheduler
    participant Exec as Serial Run Worker
    participant Core as syncengine / appcore

    Sched->>Exec: Enqueue(TaskID, Origin)
    Exec->>Core: NewLiveRunTracker + ExecuteRecordedRun
    loop ~15-20Hz 或 Milestone 变更
        Core-->>Exec: DestinationResult
        Exec->>UI: win.Update(ApplyLiveSnapshot)
    end
    opt Mirror 达到删前阈值
        Core->>Exec: MirrorConfirmation(ctx, MirrorPreview)
        Exec->>UI: win.Update(Open ModalMirrorConfirm)
        Note over Exec: 阻塞等待 replyCh 或 ctx.Done()
        UI-->>Exec: replyCh <- nil / ErrMirrorDeclined
    end
    Core-->>Exec: MultipleResult + RunHistoryData
    Exec->>UI: win.Update(FinishRun + RefreshHistory)
```

1. **单实例与窗口生命周期**：启动时调用 `winutil.CurrentInstallation()`、`winutil.PrepareDataDirectory` 与 `winutil.AcquireOwnership`，失败时由 `winutil.RunStartup` 弹出原生 OS 错误提示退出；成功则启动 `winutil.StartActivation` 监听二次启动激活窗口，并通过 MyGo 包级单例 `mygo.App.WhenReady(...)` 创建主窗口并调用 `mygo.App.Run()` 进入主事件循环。
2. **自定义无边框标题栏**：窗口配置 `TitleBarHidden` + `HideWindowButtons: true` + `MinWidth: 960, MinHeight: 620`，保留 Windows 原生缩放阴影与圆角，自绘 `36px` 标题栏并绑定 `DragWindow()` 与最小化/最大化/关闭按钮。
3. **系统托盘与关闭策略**：通过 `mygo.NewTray` 注册左键恢复窗口及右键菜单（`显示主窗口`、`退出`）。关闭窗口时若 `CloseToTray == true` 仅隐藏主窗口（同时拒绝任何等待中的 `ModalMirrorConfirm` 以防静默挂起）；退出时取消上下文并等待串行执行器与监视器释放锁。
4. **节流与阻塞防卡死**：`mygo.Dialog.Open`（选目录 / 选 `tasks.json`）与 `ScanSourcePreview` 均在独立 goroutine 执行并通过 `win.Update` 回写状态；实时进度刷新按 60ms 节流并在里程碑/完成事件时强制立即刷新。

---

## 5. 视图映射与自定义控件契约（`widgets` & `views`）

| 设计稿模块 | Go 目标文件 | 核心输入 Props / 状态切片 | 关键交互与约束 |
| --- | --- | --- | --- |
| **Plate 01** 任务工作台 | `views/workbench.go` | `Library`, `SelectedTaskID`, `Draft`, `EditingTaskInfo`, `EditingDestID`, `LiveRun` | 三栏摘要优先工作台：左导航轨（68px，18px 图标 + 13px 正文号文字）；标题栏主色「全部运行」（浅色/暗色与 0px/4px 仅放设置页）；默认展现基础信息摘要 + 可点击跳转历史的上次运行条 + 折叠目标卡，支持原地展开编辑；运行中禁用编辑与保存；`UnknownFields` 锁定只读 |
| **Plate 02** 实时监控态 | `views/workbench.go` (Docked) | `LiveRunSnapshot`, `BatchQueue` | 顶部停靠 `TelemetryBar`，目标进度虚实表格 + 可折叠 200 条里程碑日志 |
| **Plate 03** 源目录过滤预览 | `views/dryrun.go` + `views/workbench.go` | `DryRunState` (`*appcore.RoutePreview`) | 开启预览时自动收起左侧任务列表列，主区左右/上下分栏联动（左/上：任务与规则编辑器；右/下：预览面板含「关闭预览」按钮）；改规则或调序即刻通过 `EvaluateSourceSnapshot` 内存重算，支持点击扩展名芯片快捷切换过滤 |
| **Plate 04** 运行记录与诊断 | `views/history.go` | `RunHistoryData`, `HistoryFilter` | `全部/异常/自动` 分段过滤 + 任务筛选 + `ClassifySyncError` 结构化提示 |
| **Plate 05** 跨任务级联拓扑 | `views/topology.go` | `Library.Tasks`, `state.BuildTopologyLayers` | 上方提供分层可视化关系图（`TopologyGraph` 正交连线 + 可点击任务节点跳转），下方保留路径映射表 |
| **Plate 06** 应用设置与迁移 | `views/settings.go` | `CommonSettings`, `StartupStatus`, `LocaleTag` | 5 语切换实时生效、`StartupApproved` 状态展示、便携 `Data/` 打开与重载、旧版导入 |
| **Plate 07** 门禁与恢复宿主 | `views/modals.go` | `ModalState`, `LoadErr` | `MirrorDiffTable`、正则样本测试器、`.bak` 损坏恢复阻断面板、`tasks.json` 导入预览 |

### 5.1 七个业务自定义控件（`internal/ui/widgets`）

1. `TaskRow`：渲染任务名、未保存黄点、`SYNC`/`MOVE` 标签、触发摘要、目标数、上次状态点与时间戳、左侧 `3px` Aqua Splash 激活条（移除重复的列表行内运行三角按钮，统一由标题栏「全部运行」与任务主区「运行」触发）。
2. `TriggerControl`：切换 `manual` / `scheduled` / `watch`；Cron 输入框内联调用 `appcore.ParseScheduled` 显示下次本地执行时间；Watch 绑定 `1–600s` 整数并配 `?` 气泡。
3. `DestinationBlock`：支持折叠摘要态与原地展开编辑态（运行中禁用编辑）；包含序号徽章（`01`、`02`）、上移/下移/复制/删除按钮、策略切换、校验/删除/冲突选项。
4. `FilterTree`：投影 `appcore.FilterEditor`（`FilterAll` / `FilterNone` / `FilterGrouped` / `FilterReadOnly`）；仅在非 `ReadOnly` 下允许增删改，遇到 `FilterReadOnly` 原样锁定并展示只读标签。
5. `TelemetryBar`：任务名、目标序号、阶段文案、等宽单行当前路径、`RazorProgress`、`142.8 MB/s · ETA`、`Stalled` / `WaitingConfirm` 警告色态与 `停止` 按钮。
6. `DryRunSummary`：4 格等宽指标网格（源文件、已匹配、未匹配、Move 竞争数）+ 可点击扩展名过滤芯片。
7. `MirrorDiffTable`：待删文件占比进度条（`312 / 480 · 65%`）+ 删除模式标签 + 按目录聚合/展开的虚拟化文件清单。
8. `TopologyGraph`：分层可点击任务节点图 + `ui.Painter` 正交连线，展示跨任务级联路径并支持点击节点直达对应任务。

### 5.2 响应式窗口断点

`w, _ := c.Size()`：
- 常规宽度（`w >= 1040`）：工作台保持三栏（`52px + 264px + 1fr`）；目标卡片表单使用 3 列网格。
- 紧凑宽度（`960 <= w < 1040`）：任务列表列收窄至 `228px`，部分 3 列表单折叠为 2 列，保证无水平滚动条溢出。

---

## 6. 国际化（`i18n`）与安全不变式检查表

1. **实时语言切换**：`runtime` 解析嵌入式 `locales/*.json`（`en`、`ja`、`zh-Hans`、`zh-Hant` 及系统区域回退）；所有后端事件 `appcore.LocalizedMessage` 与错误 `appcore.ClassifySyncError` 在渲染时通过 `lookup` 动态解析，切换语言立即重绘且不丢失运行日志。
2. **UI 边界安全不变式**：
   - **未保存草稿门禁**：`Draft.Dirty == true` 时拦截任务切换、手动运行与旧版导入，强制弹出 `ModalUnsavedGuard`。
   - **未知字段锁定**：`task.HasUnknownFields()` 或规则含未知成员时，UI 禁用编辑、运行与删除入口。
   - **零目标保护**：保存 0 个目标的任务合法，UI 明确标示为 `No-op`，不注册触发器。
   - **Mirror 与 Move 门禁**：选择 `Mirror` 时强制校验单一 `all` 规则并探测回收站支持；`Move` 任一目标正则未复核即阻断整条任务运行按钮，而 `Sync` 仅标示受影响目标。
   - **配置文件保护**：当 `LoadErr != nil` 时禁止一切写任务操作，仅允许通过 `ModalBackupRecovery` 归档损坏文件并从 `.bak` 还原。

---

## 7. 分阶段 Clean-Room 实施与验证计划

后续进入编码阶段时按以下独立可验证单元推进（全程不读取旧 `internal/ui` 代码）：

1. **Unit A（样式与基础控件层）**：实现 `internal/ui/theme` 与 `internal/ui/kit`，编写 `ui.NewTester` 无头渲染测试验证 Light/Dark、Swiss 0px/Modern 4px 切换与 `*Base` 控件交互。
2. **Unit B（纯状态机层）**：实现 `internal/ui/state`（`AppState`、Reducer、`TaskDraft`、`TopologyGraph`、`ModalState`），用标准 `go test ./internal/ui/state` 覆盖草稿脏检查、过滤器投影、级联拓扑与门禁状态流转。
3. **Unit C（业务控件与视图层）**：实现 `internal/ui/widgets` 与 `internal/ui/views` 全部 7 组界面，使用 `ui.NewTester` 验证 960px/1200px 断点无布局溢出。
4. **Unit D（运行时与 Clean-Room 切换）**：实现 `internal/ui`（`Main`、串行执行器、Watch/Cron 调度、托盘、对话框与 `i18n`），替换原有 `internal/ui` 实现并保留 `main.go` 接口签名。
5. **Unit E（全量门禁验证）**：执行 `go vet ./...`、`go test -count=1 ./...` 与 `go tool mygo build -skip-installer`，并手动启动可执行文件实测各视图与安全门禁。
