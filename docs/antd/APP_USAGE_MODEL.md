# 应用与组件使用模型（gpui kit 用户层真源）

> 声明式范式 **W1-W7** 规范单一归口 = `COMPONENT_DEV_MODE.md §2.1`；本文件所涉描述以彼为准（冲突以 DEV_MODE 为准）。

> 地位：**gpui UI kit 面向用户的使用层唯一真源**。约束两处代码：
> 1. `ui/application`：标准应用层（应用、窗口、生命周期、窗口控制）；
> 2. `ui/kit`：组件使用层（Widget、BuildContext、Stateless/Stateful、Element 树、组件构造器、`kit.NewApp` 糖）。
>
> 对标：**Flutter**（`runApp` / `WidgetsApp` / `StatelessWidget` / `StatefulWidget` / `State` / `Element` / `BuildContext` / `Theme` / `WindowOptions`）。窗口常用/高级功能对标 Flutter 桌面生态的 `window_manager` 常用面，平台能力以真窗实测与 `ui/application` 代码为准。
>
> 范围：**只覆盖 UI kit 组件库及其示例（`examples/kit/*`）**。engine / render / video 示例不在本模型内，不改。
>
> 状态注记（2026-11-21）：声明式重写（W1-W7，c16c060b）完成后，本文与
> [WIDGET_MODEL.md](./WIDGET_MODEL.md) v3 冲突处以 v3 + kit 代码为准；文中
> Instance/StateBase 残留示例仅历史参考。现状：divider 试点已按 DEV_MODE
> 单文件标准收敛（main.go/main_test.go/spec.json，22 审计用例，见 PROGRESS.md）。

---


> **地位/管什么**：kit **面向使用者的 API 形态/用法**唯一真源；干法→DEV_MODE，状态→PROGRESS，产品参数→docs/antd/<comp>.md。

## 0. 一句话目标

用户只 import `ui/kit`，就能完成：

1. 创建应用；
2. 创建/控制窗口（常用 + 高级）；
3. 使用官方组件；
4. 写自定义组件（无状态 / 有状态）；
5. 主题、字体、尺寸、方向、禁用、事件、生命周期全走默认路径；
6. 不 import `platform` / `embedder` / `rendering` / `scheduler`，也不手写窗口装配、事件循环、资源释放。

---

## 1. 用户最终写法（验收形态）

### 1.1 最小应用（hello 样板）

```go
package main

import "github.com/energye/gpui/ui/kit"

func main() {
    kit.RunApp(
        kit.AppConfig{Name: "hello"},
        kit.WindowOptions{Title: "Hello gpui", Width: 800, Height: 600},
        &Hello{},
    )
}

type Hello struct{}

func (h *Hello) Build(ctx kit.BuildContext) kit.Widget {
    return kit.Center(
        kit.Column(
            kit.Text("Hello gpui"),
            kit.Divider(kit.DividerProps{Children: "Section"}),
            kit.Text("只 import ui/kit 就能跑"),
        ),
    )
}
```

### 1.2 多窗口 + 窗口控制

```go
app := kit.NewApp(kit.AppConfig{Name: "demo"})
main := app.NewWindow(kit.WindowOptions{
    Title: "主窗", Width: 1200, Height: 800, Resizable: true,
}, &Home{})

main.SetTitle("新标题")
main.SetSize(1400, 900)
main.SetPosition(100, 80)
main.SetMinSize(800, 600)
main.SetFullscreen(true)
main.SetAlwaysOnTop(true)
main.OnCloseRequested(func() bool { return true }) // false = 拦截关闭

app.Run()
```

### 1.3 有状态自定义组件

```go
type Counter struct{}

func (c *Counter) CreateState() kit.State { return &counterState{} }

type counterState struct {
    kit.StateBase
    n int
}

func (s *counterState) Build(ctx kit.BuildContext) kit.Widget {
    return kit.Column(
        kit.Text(fmt.Sprintf("count = %d", s.n)),
        kit.GestureDetector(
            kit.GestureDetectorProps{OnTap: func() {
                s.SetState(func() { s.n++ })
            }},
            kit.Text("点我 +1"),
        ),
    )
}
```

### 1.4 主题 / 字体 / 全局配置

```go
app := kit.NewApp(kit.AppConfig{
    Name:     "demo",
    Theme:    theme.DefaultTokens(), // 默认可以不写
    Face:     kit.LoadSystemFace(14), // 默认自动加载；可覆盖
    Size:     kit.SizeMedium,
    Dir:      kit.DirLTR,
    Disabled: false,
    Motion:   kit.MotionOn,
})
app.SetTheme(darkTokens) // 全窗口重建 + 重绘
```

---

## 2. 对标 Flutter：逐项映射

| Flutter | gpui 目标 | 归属 |
| --- | --- | --- |
| `runApp(Widget app)` | `kit.RunApp(cfg, opts, widget)` | kit 糖 |
| `WidgetsApp` / `MaterialApp` | `kit.App`（主题/字体/尺寸/方向/禁用/生命周期） | kit |
| `Widget` | `kit.Widget`（标记接口，框架按类型分派） | kit |
| `StatelessWidget.build` | `Build(ctx BuildContext) Widget` | kit |
| `StatefulWidget.createState` | `CreateState() State` | kit |
| `State.build` / `setState` | `State.Build` / `State.SetState` | kit |
| `Element` | `kit.Element`（框架内部实现，公开只读接口） | kit |
| `BuildContext` | `kit.BuildContext`（Theme/Size/Disabled/Dir/Window/App） | kit |
| `Key` / `canUpdate` | `kit.Key` + 类型/Key 匹配 | kit |
| `RenderObjectWidget` | `kit.RenderWidget`（叶子组件适配） | kit |
| `Theme.of(context)` | `ctx.Theme()` | kit |
| `MediaQuery.of(context)` | `ctx.Window().Size()` / `ctx.Size()` / `ctx.Scale()` | kit + application |
| `WidgetsBindingObserver` | `App.OnReady/OnExit` + `Window.OnCloseRequested/OnResize/OnScale` | application |
| `GestureDetector` / `Listener` | `kit.GestureDetector` / `kit.Listener`（包 F0 behavior） | kit |
| Flutter 桌面 runner `WindowOptions` | `ui/application.WindowOptions` | application |
| `window_manager` 常用面 | `ui/application.Window` 控制方法 | application |
| `runWidget`（替换根） | `kit.Window.SetContent` | kit |

**Go 与 Dart 的差异（必须写进实现注释）：**

- Go 无继承，`Widget` 不能像 Dart 抽象类那样强制 `createElement`；`kit.Widget` 是**标记接口**，框架按 `RenderWidget → StatefulWidget → StatelessWidget` 顺序做类型分派。
- `StateBase` 嵌入提供 `SetState` / `Mounted` / `Context`；`InitState` / `Dispose` 通过可选接口识别，不强制。
- 第一版 Element 只支持**单子节点**（Stateless/Stateful 返回一个 Widget）；`Row/Column/Stack` 是多子叶子容器，由容器自己构建子节点。
- 第一版主题变更**全树重建**；后续用 `scope.Registry` 按 aspect 精细化（F0 已具备订阅底座）。

---

## 3. 分层与依赖（禁止循环）

```text
ui/kit                 用户层：Widget / BuildContext / Element / State / 组件构造器 / NewApp 糖
   │  import
   ▼
ui/application         标准应用层：App / Window / 生命周期 / 窗口控制 / 输入路由宿主
   │  import
   ▼
ui/embedder            每窗渲染管线（PipelineApp）
   │
   ▼
ui/platform            平台窗口（X11 / Wayland / Win32 / AppKit）
```

硬规矩：

- **`ui/application` 不 import `ui/kit`**；它只接受 `rendering.RenderObject` 作为内容根。
- **`ui/kit` 可以 import `ui/application`**；`kit.NewApp` / `kit.Window` 是包装层。
- 用户只 import `ui/kit`。`application` / `embedder` / `platform` / `rendering` / `scheduler` 是高级逃生口，文档标注，不出现在默认示例。
- kit 产品代码仍遵守 ARCHITECTURE 分层：L3 只 import `prim/behavior/scope` + `ui/theme`，不直调 render/gpu。Widget/Element 层属于 kit 内部，可 import `ui/application` / `ui/rendering` 作桥。

---

## 4. `ui/application` API 契约

### 4.1 App

```go
type Config struct {
    Name    string
    Backend platform.DisplayBackend

    // 应用级生命周期（可选）。
    OnReady func(*App)
    OnExit  func(*App)
    OnError func(error)

    // 默认清屏色（0–1）。
    ClearR, ClearG, ClearB, ClearA float64

    // 测试/嵌入注入（可选）。
    NewHost func(WindowOptions) (platform.Host, error)

    // 运行/测量选项（示例与验收用，产品默认零值）。
    WarmUp      bool
    MaxFrames   int64
    RunFor      time.Duration
    SnapshotPath string
}

func New(cfg Config) *App
func (a *App) NewWindow(opts WindowOptions) (*Window, error)
func (a *App) SpawnWindow(opts WindowOptions, root rendering.RenderObject) (*Window, error)
func (a *App) Run() error          // 主窗关闭 → 全退；OnReady/OnExit 在此驱动
func (a *App) Quit()
func (a *App) Close()
func (a *App) Windows() []*Window
func (a *App) WindowCount() int
func (a *App) Running() bool
func (a *App) Post(fn func())      // 投递到 UI 线程；跨 goroutine 唯一入口
```

### 4.2 WindowOptions

```go
type Point struct{ X, Y int }

type WindowOptions struct {
    Title        string
    Width, Height int
    Position     *Point
    MinWidth, MinHeight int
    MaxWidth, MaxHeight int
    Decorations  bool  // true=标准装饰；false/缺省=无框
    Resizable    bool
    Visible      *bool // nil=可见（默认）；false=先建后 Show
    Fullscreen   bool
    Maximized    bool
    // AlwaysOnTop 在创建后调用平台；不支持时走 Config.OnError，窗口不关。
    AlwaysOnTop  bool
}
```

### 4.3 Window

```go
type Window struct { ... }

// 内容：只挂一次稳定根；内容更新由 kit 层的稳定容器负责。
func (w *Window) SetRoot(root rendering.RenderObject) error
func (w *Window) Root() rendering.RenderObject
func (w *Window) Invalidate()                 // 请求下一帧（线程安全）
func (w *Window) ScheduleFrame()              // 同 Invalidate（保留旧名）

// 事件（UI 线程回调）。
func (w *Window) OnCloseRequested(fn func() bool) // false = 拦截；主窗拦截后不退出
func (w *Window) OnResize(fn func(width, height float64))
func (w *Window) OnScale(fn func(scale float64))
func (w *Window) OnKey(fn func(input.KeyEvent))
func (w *Window) OnPointer(fn func(input.PointerEvent))
func (w *Window) OnEvent(fn func(platform.Event)) // raw 逃生口

// 输入路由（kit 层安装；application 只做宿主）。
func (w *Window) SetInput(r *embedder.InputRouter)

// 常用窗口控制（转发 platform.WindowController；不支持时返回 ErrUnsupported）。
func (w *Window) SetTitle(string)
func (w *Window) Title() string
func (w *Window) SetSize(width, height int)
func (w *Window) Size() (width, height int)
func (w *Window) SetPosition(x, y int) error
func (w *Window) Position() (x, y int, ok bool) // ok=false：平台不支持查询（Wayland）
func (w *Window) SetMinSize(width, height int)
func (w *Window) SetMaxSize(width, height int)
func (w *Window) SetResizable(bool)
func (w *Window) IsResizable() bool
func (w *Window) SetDecorations(bool) error
func (w *Window) IsDecorated() bool
func (w *Window) SetFullscreen(bool)
func (w *Window) IsFullscreen() bool
func (w *Window) Maximize()
func (w *Window) Unmaximize()
func (w *Window) IsMaximized() bool
func (w *Window) Minimize()
func (w *Window) IsMinimized() bool
func (w *Window) Show() error
func (w *Window) Hide() error
func (w *Window) IsVisible() bool
func (w *Window) Focus() error
func (w *Window) IsFocused() bool
func (w *Window) SetAlwaysOnTop(bool) error
func (w *Window) RequestMove() error
func (w *Window) RequestResize(edge platform.WindowEdge) error
func (w *Window) SetCursor(cursor platform.Cursor)
func (w *Window) Close()
func (w *Window) Closed() bool

// 高级逃生口（默认路径不需要）。
func (w *Window) Platform() *platform.Window
func (w *Window) Pipeline() *embedder.PipelineApp
```

### 4.4 生命周期与线程

- `Run` 之前创建窗口只登记；`Run` 启动所有窗口循环并阻塞到全部退出。
- `OnReady` 在第一个窗口循环启动前调用；`OnExit` 在全部窗口关闭后调用；`OnError` 收第一个窗口循环错误和控制失败（如 `AlwaysOnTop` 不支持）。
- **UI 线程** = 窗口事件循环 goroutine。`SetState`、`SetContent`、主题切换必须在 UI 线程；跨线程用 `App.Post` / `Window.Invalidate`。
- 关闭顺序固定：停帧 → `WaitIdle` → 释放 present/surface → 关原生窗口（沿用现有 embedder/application 资源纪律）。

### 4.5 关闭拦截语义

| 平台事件 | 行为 |
| --- | --- |
| `EventCloseRequested` | 先调 `OnCloseRequested`；返回 true → 关闭窗口（主窗再 Quit）；返回 false → **忽略，窗口保持** |
| `EventClose`（已销毁） | 不可拦截；直接清理并退出对应循环 |
| 无回调 | 默认允许关闭（等价返回 true） |

> **P1 已打通**：`embedder.PipelineOptions.CloseRequested` 在 `EventCloseRequested` 上先问拦截器，返回 false 则循环不退出；application 把 `Window.OnCloseRequested` 接到该口。`EventClose` 不可拦截。默认 nil 保持旧行为（close-requested 退出），存量 embedder 示例不受影响。

---

## 5. `ui/kit` 使用层 API 契约

### 5.1 Widget

```go
// Widget 是 UI 描述的标记接口。框架按类型分派（内置容器优先）：
// 多子容器 → 单子容器 → RenderWidget → StatefulWidget → StatelessWidget。
type Widget interface{}

// StatelessWidget：用户最常写的组件。
type StatelessWidget interface {
    Widget
    Build(ctx BuildContext) Widget
}

// StatefulWidget：持有 State，跨重建保留数据。
type StatefulWidget interface {
    Widget
    CreateState() State
}

// RenderWidget：叶子组件（Text/Divider/Row/...）直接产渲染节点。
type RenderWidget interface {
    Widget
    Render(ctx BuildContext) rendering.RenderObject
}

// 函数式构造器（覆盖 90% 写法，避免用户记接口）。
func Stateless(build func(ctx BuildContext) Widget) Widget
func Stateful(create func() State) Widget

// Key：同类型 + 同 Key 才复用 Element。
type Key string
type KeyedWidget interface{ WidgetKey() Key }
```

### 5.2 State

```go
type State interface {
    Build(ctx BuildContext) Widget
    SetState(fn func())
}

// StateBase 嵌入即可获得 SetState/Mounted/Context。
type StateBase struct{ ... }
func (s *StateBase) SetState(fn func())
func (s *StateBase) Mounted() bool
func (s *StateBase) Context() BuildContext

// 可选生命周期（实现即调用，不强制）。
type StateWithInit interface{ InitState() }
type StateWithDispose interface{ Dispose() }
type StateWithUpdate interface{ DidUpdateWidget(old Widget) }
```

规则：

- `SetState` 只在 UI 线程调用；未挂载时静默（数据照改、树不动）。
- `SetState` 只重建该 State 的子树，不重建整棵树。
- `Build` 必须无副作用；不要在 Build 里 SetState（框架记录错误日志）。

### 5.3 Element（框架内部，公开只读）

```go
type Element interface {
    Widget() Widget
    BuildContext() BuildContext
    RenderObject() rendering.RenderObject
    MarkNeedsBuild()
    Mounted() bool
}
```

- 用户不实现 Element；自定义组件只实现 `Build` / `CreateState`。
- 五种 Element：`statelessElement`（Build → 子 Widget）、`statefulElement`（State 生命周期）、`renderElement`（叶子渲染节点）、`singleChildElement` / `multiChildElement`（内置容器），共享 `elementBase`。
- 更新规则（对标 Flutter `canUpdate`）：类型相同 + Key 相同 → 复用 Element 并 `Update`；否则卸载旧子树、挂新子树。
- 多子容器的 Keyed 子项可跨位置复用（按类型 + Key 查找）；无 Key 按位置匹配。
- 子元素重建产生新渲染节点时，沿祖先链只 `refreshRender`（重收子节点、不重建兄弟 Widget）；`SetState` 不重建整棵树。
- 第一版不支持 `GlobalKey` / `RepaintBoundary` / `InheritedWidget` 的全部语义；主题变更走全树重建。

### 5.4 BuildContext

```go
type BuildContext interface {
    Theme() theme.Tokens
    Size() SizeType
    Disabled() bool
    Dir() Direction
    Motion() MotionConfig
    Locale() string

    Face() Face
    Window() *Window
    App() *App
    ScheduleFrame()
    Invalidate()

    // 组件内部使用：把 kit 上下文投影成 scope.Ctx。
    // 约定：七个继承字段（Theme/Size/Disabled/Dir/Motion/Locale/Face）一律
    // 走上方访问器读取；ScopeCtx() 只用于 scope 独有字段（Variant、
    // PopupContainer、RenderEmpty 等）或把整份 scope 传给 Build* 构造器。
    ScopeCtx() ScopeCtx
}
```

### 5.5 App / Window 糖

```go
type AppConfig struct {
    Name     string
    Theme    theme.Tokens   // 零值 = theme.DefaultTokens()
    Face     text.Face      // 零值 = 自动系统字体
    Size     SizeType       // 默认 medium
    Dir      Direction      // 默认 ltr
    Disabled bool
    Motion   MotionConfig
    Locale   string
    Backend  platform.DisplayBackend
    OnReady func(*App)
    OnExit  func(*App)
    OnError func(error)
    // 测试/测量选项透传 application.Config
    ClearR, ClearG, ClearB, ClearA float64
    WarmUp bool
    MaxFrames int64
    RunFor time.Duration
    SnapshotPath string
}

func NewApp(cfg AppConfig) *App
func (a *App) NewWindow(opts WindowOptions, root Widget) (*Window, error)
func (a *App) Run() error
func (a *App) Quit()
func (a *App) Close()
func (a *App) SetTheme(t theme.Tokens)
func (a *App) Theme() theme.Tokens

// 一行式入口：创建 app + 主窗 + 内容 + Run。
func RunApp(cfg AppConfig, opts WindowOptions, root Widget) error

type Window struct { ... }
func (w *Window) SetContent(root Widget) error  // 可多次；内部重建 Element 树
func (w *Window) Content() Widget
func (w *Window) Invalidate()
func (w *Window) Close()

// 全部窗口控制转发（与 application.Window 同名同义）。
func (w *Window) SetTitle(string)
func (w *Window) SetSize(width, height int)
// ...（完整列表见 §6 矩阵）
func (w *Window) OnCloseRequested(fn func() bool)
func (w *Window) OnResize(fn func(width, height float64))
```

**稳定根策略：**

- `kit.Window` 在首次 `SetContent` 时创建一个稳定的 `rendering.RenderBox` 作为 application 根；
- Element 树把内容的渲染节点作为该容器的子节点；
- `SetContent` / `SetState` / 主题变更只替换/更新容器的子节点并 `MarkNeedsLayout`，**不重新建 pipeline**；
- `application.Window.SetRoot` 仍只允许一次（pipeline 根固定）；kit 层负责内容替换。
- **挂载后必须主动请求首帧**：pipeline 是 on-demand，初始 layout 不等于 present；`kit.Window` 在 `SetRoot` 成功后调用 `Invalidate()`，否则窗口会停在清屏色，直到鼠标/尺寸事件唤醒循环。
- **resize 保留滚动**：`kit.Window` 在主题/字体/尺寸/resize 重建前快照 `Scrollable` 偏移，重建后按序恢复；否则整树重建会把滚动页拉回顶部。
- **full recovery 不换绘制路径**：resize/recovery 只改变 present 的 clear/damage 策略；`packetPath` 与稳定帧一致走 retained packet，禁止 recovery 期间退回 packet-less live walk（否则同一文本在 full 帧和稳定帧中栅格不一致）。
- **不靠指针事件修帧**：静态窗必须由 resize 自身产出正确帧；鼠标 enter/move/click 只做输入语义，不得触发补偿性全量重画。
- **帧日志开关**：`GPUI_FRAME_DBG=1` 只读打印每帧 `host/scale/force/comp/recovery/packet/target` 与指针/键盘事件；`GPUI_FRAME_CAUSE=1` 额外打印每次 `ScheduleFrame` 的调用栈；两者都不改渲染行为。
- **指针事件按需出帧**：非控制节点上的 hover/move/click 不请求帧；`Scrollable` 只有滚动偏移真的变化（或有 fling）才请求帧，`kit.Window` 只在这种情况下 `Invalidate`。
- **静置零帧门禁（v2）**：hello/divider 的静置零帧断言走 `-spec-auto` 用例；旧 `-auto-only` JSON 通道已按 v2-only 标准删除（K27，2026-12-16）。

### 5.6 基础组件（Widget 构造器）

第一批必须提供（hello/Divider/迁移窗所需）：

| 类别 | 构造器 |
| --- | --- |
| 文本 | `Text(value string, opts ...TextOption) Widget`；`TextSize(px)` / `TextColor(c)` 选项 |
| 布局 | `Row(children ...Widget)`、`Column(...)`、`RowSpacing(spacing, ...)`、`ColumnSpacing(spacing, ...)`、`Stack(children ...Widget)`、`Positioned(left, top, child)`、`PositionedSize(left, top, width, height, child)`、`Padding(insets, child)`、`Center(child)`、`SizedBox(width, height, child)` |
| 装饰 | `DecoratedBox(spec, child)`、`Opacity(value, child)`、`ClipRRect(radius, child)` |
| 滚动 | `Viewport` / `Scrollable`（P5/P6，f0 迁移用） |
| 交互 | `GestureDetector(props, child)`（包装 F0 behavior） |
| 逃生口 | `CustomPaint(width, height, painter, boundary, child)`（f0 迁移用） |
| 官方组件 | `Typography` / `Icon`（P3 适配）；`Divider` 随 P5 组件任务；F2 起每个新组件默认带 Widget 构造器 |

规则：

- 每个构造器返回 `RenderWidget`；内部调用现有 `BuildX(ctx, props)`，把 `Instance.Node()` 作为渲染节点。
- 组件构造器不写绘制/布局算法；布局容器走 `prim` / `rendering` 的通用能力。
- `Row/Column/Stack` 需要底层 Flex/Stack 容器：在 `ui/rendering` 补通用 `RenderFlex` / `RenderStack`，`prim` 包一层，kit Widget 层再用；**不在示例层或组件层自写布局算法**。

---

## 6. 窗口常用/高级功能矩阵

| 组 | 能力 | API | 批次 | 平台备注 |
| --- | --- | --- | --- | --- |
| 常用 | 标题读写 | `Title/SetTitle` | P1 | 四平台 |
| 常用 | 尺寸读写 | `Size/SetSize` | P1 | Wayland min==max 钳位 |
| 常用 | 位置读写 | `Position/SetPosition` | P1 | Wayland ⛔ ErrUnsupported |
| 常用 | 最小/最大尺寸 | `SetMinSize/SetMaxSize` | P1 | 四平台 |
| 常用 | 可调 | `SetResizable` | P1 | 四平台 |
| 常用 | 装饰切换 | `SetDecorations` | P1 | Wayland 创建期 CSD 不可重建 |
| 常用 | 全屏 | `SetFullscreen/IsFullscreen` | P1 | 四平台 |
| 常用 | 最大化/最小化 | `Maximize/Unmaximize/Minimize/IsMaximized/IsMinimized` | P1 | Wayland 乐观跟踪 |
| 常用 | 显隐 | `Show/Hide/IsVisible` | P1 | Wayland 真实现 |
| 常用 | 焦点 | `Focus/IsFocused` | P1 | Wayland 查询=activated |
| 常用 | 置顶 | `SetAlwaysOnTop` | P1 | Wayland ⛔ |
| 常用 | 关闭 | `Close/OnCloseRequested` | P1 | 拦截语义见 §4.5 |
| 常用 | resize/scale 回调 | `OnResize/OnScale` | P1 | 四平台事件 |
| 常用 | 请求重绘 | `Invalidate` | P1 | 线程安全 |
| 高级 | 多窗口 | `App.NewWindow` 多次 | P2 | 主窗关闭退全 app；可加 `QuitOnMainClose` |
| 高级 | 无框拖动 | `RequestMove` | P2 | Wayland 无 serial 时 ErrUnsupported |
| 高级 | 边缘 resize | `RequestResize` | P2 | 同上 |
| 高级 | 光标形状/穿透 | `SetCursor/SetIgnoreCursorEvents` | P2 | X11 穿透未落地 |
| 高级 | IME | `Window.IME()` + 输入路由 | P2 | 四平台按现有能力 |
| 高级 | 剪贴板 | `Window.Clipboard()` | P2 | 四平台按现有能力 |
| 高级 | 拖放 | `StartDrag/StartDragTo` | P3 | Win32/AppKit 占位 |
| 高级 | 系统主题变化 | `OnThemeChanged` | P3 | 依赖 platform 事件 |
| 高级 | DPI/缩放 | `Scale` + `OnScale` | P2 | 四平台 |
| 高级 | 窗口透明/图标 | `WindowOptions.Transparent/Icon` | P3 | 平台差异大，后置 |

---

## 7. 主题 / 字体 / 尺寸 / 方向 / 禁用 / 动效

| 项 | 默认 | 传递 | 变更 |
| --- | --- | --- | --- |
| 主题 | `theme.DefaultTokens()` | `BuildContext.Theme()` → 组件 `scope.Ctx.Theme` | `App.SetTheme` → 全窗全树重建 + Invalidate |
| 字体 | 系统 UI 字体链 | `AppConfig.Face` → 组件 Label 的 Face | `App.SetFace` → 全树重建 |
| 尺寸 | medium | `AppConfig.Size` → `ctx.Size()` | `App.SetSize` → 全树重建 |
| 方向 | ltr | `AppConfig.Dir` → `ctx.Dir()` | `App.SetDir` → 全树重建 |
| 禁用 | false | `AppConfig.Disabled` → `ctx.Disabled()` | `App.SetDisabled` → 全树重建 |
| 动效 | 跟随系统 | `AppConfig.Motion` → `ctx.Motion()` | `App.SetMotion` → 全树重建 |
| 语言 | zh-CN | `AppConfig.Locale` → `ctx.Locale()` | `App.SetLocale` → 全树重建 |

第一版全部“全树重建”，先保证正确；后续用 `scope.Registry` 按 aspect 订阅，只刷依赖者（F0 地基已具备）。

**深色/紧凑种子缺口**：`ui/theme` 当前只有浅色种子；`App.SetTheme` 可以接收任意 `theme.Tokens`，但官方 dark 种子需另立任务补 `DarkTokens()`（不计入本轮使用层，但 Divider 三主题截图会依赖它）。

---

## 8. 事件 / 输入 / 焦点 / IME

- **默认链**：application 把平台事件送 `embedder.InputRouter`；kit Window 在创建时安装 router + `focus.Manager` + `overlay.State`；组件交互由 F0 behavior 的 `InteractiveRegion` 命中路径自动路由，用户不手写命中。
- **用户常用**：`Window.OnKey/OnPointer/OnResize/OnScale/OnCloseRequested`；组件级 `GestureDetector/Listener`。
- **高级**：`Window.OnEvent` raw 事件、`Window.IME()`、`Window.Clipboard()`。
- **线程**：所有回调在 UI 线程；跨线程改状态用 `App.Post`。
- **焦点**：Tab/Enter/Space/Esc 走 F0 focus 链；展示型组件不抢焦点。

---

## 9. 示例迁移

### 9.0 示例窗组成白名单（2026-11-18 起，硬）

所有 `examples/kit/<name>` 组件示例窗按 [`KIT_WINDOW_STANDARD`](./KIT_WINDOW_STANDARD.md) 重设计：

- 只允许出现当前被测组件；
- 只允许基础布局/装饰容器：`Row`、`Column`、`Stack`、`Positioned`、`Padding`、`SizedBox`、`Center`、`DecoratedBox`；
- 内容超出窗口时只加 `ScrollView`/`Viewport`；
- 段标题/描述/Go 用法用基础 `Text`，不用其它文本组件；
- 禁止其它组件参与包装、分组、提示、装饰或补位；
- 示例只调当前组件公开 API；缺基础能力先补 `ui/kit`；
- 存量示例窗全部按该白名单复审，旧「官网页形态/icon 样板」规则不再作为豁免依据。

### 9.1 顺序

| 批次 | 示例 | 验收 |
| --- | --- | --- |
| S1 | `examples/kit/hello`（已建，只用 ui/kit + theme） | 单窗 `-auto-only` 5s 自退绿；default/dark 截图入 testdata —— **已完成（2026-11-18）** |
| S2 | `examples/kit/divider`（按 KIT_WINDOW_STANDARD） | 旧制 8 段 + 探针 + Golden 完成；**2026-11-21 已按 DEV_MODE 重认证为 spec v2 双车道试点（`--audit`）** |
| S3 | `examples/kit/icon`、`typography` | 按 §9.0 白名单重设计；保留组件证据；基线走数值指纹自动对账 —— **已完成（2026-11-18）** |
| S4 | `examples/kit/f0-scope/layout/decor/content/interact/motion` | 按 §9.0 白名单重设计；六窗回归全绿 —— 待迁（仍 wrkit 壳） |

### 9.2 迁移边界

- **只换创建壳与摆位**：窗口创建、事件循环、资源释放、主题/字体、输入路由改走 kit；组件内容、探针、Golden 掩码、门禁数字不变。
- 需要与原来像素一致的地方用 `Stack + Positioned` 精确摆位；f0 的自定义绘制用 `CustomPaint` 逃生口，不把绘制逻辑搬进示例。
- 迁移后示例不得 import `platform/embedder/rendering/scheduler`（`wrkit/wrgate` 仅保留证据上报，且要通过 kit 提供的测量选项接线）。
- 每窗迁移后跑自动门禁；基线差异走数值指纹自动生成与对账（零截图零签字，DEV_MODE §6.8）。

---

## 10. 验收与门禁

### 10.1 单测（逐文件跑，禁止一次全量）

- `ui/application`：窗口创建/主窗语义/生命周期/关闭拦截/窗口控制转发/内容根/Post 线程投递。
- `ui/kit` Widget：Stateless/Stateful、Mount/Update/Unmount、SetState 只重建子树、Key 复用、主题变更重建、组件构造器更新。
- `ui/kit` 组件适配：Divider/Typography/Icon 的 Widget 构造器与 Props 一致。
- `-race`：SetState/Post/Invalidate 并发路径。

### 10.2 真窗

- hello：白底、内容、主题切换、点击计数、resize 回基线。
- divider：窗组成五件 + spec v2 双车道审计（headless + 真窗，DEV_MODE §9）。
- 迁移窗：原门禁全绿 + Golden 0。

### 10.3 门禁

- 用户层示例不得 import `platform/embedder/rendering/scheduler`（源码检查）。
- `ui/application` 不得 import `ui/kit`（依赖检查）。
- kit L3 组件不得直调 render/gpu（沿用现有 wiring 检查）。
- API 总账：每个新增公开 API 同步本文档 + PROGRESS；跑目录文档覆盖检查。
- 性能：静态窗 retained、paint 不涨、skip 只增；SetState 不得全树重建。

---

## 11. 分期与停点

| 阶段 | 内容 | 停点 |
| --- | --- | --- |
| P0 | 本文档（使用层真源） | **用户确认本文档** |
| P1 | `ui/application` 标准层：Config/WindowOptions/生命周期/关闭拦截/窗口控制/Post | API 签名确认 + 单测绿 |
| P2 | kit Widget/Element/BuildContext/Stateless/Stateful/State/Key + L1 Flex/Stack 容器 | **已实现，待确认**：Flex/Stack/Padding 在 ui/rendering，prim 包装；Widget 单测 7 例 + 容器单测 8 例 + race 绿 |
| P3 | kit.NewApp/Window + BuildContext.Window/App + 字体/主题/输入路由 + Typography/Icon/GestureDetector 适配 | **已实现，待确认**：App/Window 单测 8 例、适配单测、race 绿；Divider 适配随 P5 |
| P4 | `examples/kit/hello` | **已完成**：只 import ui/kit；单窗 auto-only（3 次点击 + resize 回 800×600 + dark 主题）；截图入 testdata |
| P5 | `examples/kit/divider` | 旧制完成；2026-11-21 起 divider 示例按 DEV_MODE spec v2 双车道验收 |
| P5 | Divider 组件 + `examples/kit/divider` | **已完成**：五段 + 12 参数 + 8 demo + 21 探针 + 三主题截图；验收转 spec v2（见 P5 上行） |
| P6 | 迁 icon/typography/f0 六窗 | typography 无壳迁移完成（2026-11-18，11/11 探针）；icon 白名单窗重设计完成（848 卡片入页，2026-11-18 滚动真窗验证+重播种见 `examples/kit/icon/README.md`）；f0 六窗待迁 |
| P7 | 高级窗口功能（多窗/拖放/IME/剪贴板/光标等） | 逐项真测 |

**Divider v2 试点已落**（2026-11-21）：实现与验收以 `examples/kit/divider/spec.json` + [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 为准；`divider.md` §1–§3 产品真值继续有效，§6 旧实现章冻结备查。

---

## 12. 已知缺口与风险

1. **关闭拦截**：需核查 embedder 是否在 `EventCloseRequested` 提前退出；若提前退出，P1 要先打通“可拦截”通道。
2. **内容替换**：application 根固定，kit 用稳定容器替换子节点；需要 rendering 提供子节点替换/清空 API（P2 补）。
3. **布局容器**：rendering 目前没有 Flex/Stack 容器，需 P2 补通用 `RenderFlex/RenderStack`；不能在例子/组件里自写布局算法。
4. **字体**：kit 需要系统字体加载入口，不能依赖 `examples/wrkit`；P3 补 `kit.LoadSystemFace`。
5. **深色种子**：`ui/theme` 只有浅色；三主题截图/换肤需另补。
6. **平台边界**：Wayland 的位置/焦点/置顶/装饰切换不可用；Win32/AppKit 占位，返回明确错误。
7. **Flutter 语义简化**：第一版单子节点 Element、无 GlobalKey/InheritedWidget 全语义、主题全树重建；文档与注释必须写清，避免用户误以为完整 Flutter。
8. **测量 API**：`WarmUp/MaxFrames/RunFor/SnapshotPath` 仍留在 Config，但文档标注“示例/验收用”，产品示例不出现。

---

## 13. 修订表

| 日期 | 修订 |
| --- | --- |
| 2026-11-18 | 初稿：确定对标 Flutter、application 标准层 + kit 糖、hello/Divider 先行迁移。 |
| 2026-11-18 | P1 落地：`ui/application` 增加生命周期、关闭拦截、常用窗口控制、`Post`/`Invalidate`、输入观察者；`embedder.PipelineOptions.CloseRequested` 打通可拦截关闭；application 单测 27 例 + race 绿。 |
| 2026-11-18 | P2 落地：`ui/rendering` 新增 `RenderFlex` / `RenderStack` / `RenderPadding` 与共享布局算法（prim 同名包装保留）；`ui/kit` 新增 Widget/Element/State/BuildContext 与 Text/Row/Column/Padding/Center/SizedBox/Stack/Positioned 构造器；Keyed 复用 + 子树刷新；Widget 单测 7 例、容器单测 8 例 + race 绿。 |
| 2026-11-18 | P3 落地：`kit.NewApp/NewWindow/RunApp` 包装 `ui/application`；`kit.Window` 稳定 `AbsoluteBox` 根 + Element 树 + 输入路由 + 主题/字体/尺寸/禁用/方向/动效/语言切换；`BuildContext` 接入 Window/App/Face；新增 `Icon`/`Typography`/`GestureDetector`/`Opacity`/`ClipRRect`/`DecoratedBox`/`CustomPaint` 适配；App/Window/适配单测 8 例 + race 绿；wiring 门禁由 anim_image 的 render 直引修复后转绿。 |
| 2026-11-18 | P4 落地：`examples/kit/hello` 只用 `ui/kit`；多脚本字体链修复 CJK 丢字；`ColumnMin/RowMin` 支持 MainAxisSize.min；单窗 auto-only 5s 自退（3 次点击、resize 回 800×600、dark 主题），default/dark 截图入 `testdata/`。 |
| 2026-11-18 | P4 修复首帧黑窗：`kit.Window` 挂载后主动 `Invalidate()`；pipeline on-demand 初始 layout 不自发 present。无操作开窗立即显示内容；单测 `TestWindowRequestsInitialFrame` + 单窗复验通过。 |
| 2026-11-18 | P5 落地：Divider 五段（props/state/render/theme/widget）+ 12 参数 + 无状态/无障碍；L1 新增 Rule 字重/ColorSplit；8 个非 debug demo 一窗 + ScrollView 滚轮/拖拽；auto-only 21 探针 + 像素 + native/GL Golden 0.0000%；三主题截图。 |
| 2026-11-18 | 修复 resize：滚动页重建后恢复 Scrollable 偏移（单测 `TestResizePreservesScroll`）；resize/recovery 统一走 retained packet（full 只改 present 策略），避免 packet-less full 帧造成的一次性粗字；新增 `GPUI_FRAME_DBG` 只读帧日志。 |
| 2026-11-21 | 旧制口径清理：§9 迁移批次按真况标完成态；验收改数值指纹自动对账（零截图零签字，DEV_MODE §6.8）；§11 分期停点的过目/签字停点退役；Divider 状态更新为 v2 试点重认证（spec.json + 双车道）。 |
