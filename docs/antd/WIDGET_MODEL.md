# antd 组件实现模型（Go 声明式，Flutter 对齐）

> 声明式范式 **W1-W7** 规范单一归口 = `COMPONENT_DEV_MODE.md §2.1`；本文件所涉描述以彼为准（冲突以 DEV_MODE 为准）。

> **地位**：与 [`ARCHITECTURE.md`](./ARCHITECTURE.md) 一起构成新架构真源。本文是"动手手册"——每个组件都按本文的模子写。
> **版本：v3（2026-11-21 换代，声明式 W1-W7）**：v2 及更早的 Instance 命令式模型
> （`Mount/Update/Unmount/SetState + DirtyRelay`）**整体作废**（实现已删，见 c16c060b）；
> 范式规则以 [COMPONENT_MASTER_PLAN.md](COMPONENT_MASTER_PLAN.md) §2.1 为准，干法以
> [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 为准。
> **参照实现**：`ui/kit/divider_widget.go`（纯函数 Build）+ `divider_state.go`（State 归属）——
> 新组件照这个形状写。
> 前置：先读 `ARCHITECTURE.md` §0–§2。语言说明：Go 无继承、无 JSX，下面的
> `Widget/State/RenderObject` 都是"职责名"，不是要照抄 Dart 类名。


> **地位/管什么**：见 README 真源层级表；本文件**非组件产品真值**（产品真值→docs/antd/<comp>.md）。

## 1. 一个组件 = kit 包下多个文件（同属 package kit，不单建包）

```
ui/kit/
├── <前缀>_props.go    // Props + 默认值 + 别名换算（DividerSize 这类枚举）
├── <前缀>_state.go    // StatefulWidget/State（有状态才建；无状态组件没有这个文件）
├── <前缀>_render.go   // Build 的拼装实现（L1/L2 组合，纯函数）
├── <前缀>_theme.go    // Resolve：三级合并 + 状态取值（纯函数）
└── <前缀>_widget.go   // Widget 壳：不可变配置 + Render(ctx) 纯函数
```

产品包只许 `import` `internal/{prim,behavior,scope}` + `ui/theme` + `ui/rendering` 类型；
直调 `render`/`gpu`、自写定位算法、手抄焦点逻辑，一律打回。

## 2. Widget/Props（配置，对标 Widget：不可变，W1）

```go
// ButtonProps 是"这次调用长什么样"，值语义，创建后不许改；
// 更新 = Element 树拿到新 Widget 按差异重建（W5），不是原地改。
type ButtonProps struct {
    // 内容：文字优先 string，富内容用子 Props（对标 child/children，不许传"画好的图"）。
    Label string
    Icon  *IconProps // L1 基础件的 Props，不是画好的节点
    // 外观档位：原样抄 antd 枚举，不自创名字。
    Type    ButtonType    // primary|dashed|link|text|default（语法糖，见 Theme 段换算）
    Color   ButtonColor   // default|primary|danger|+预设色（antd 6.5.1 PresetColors）
    Variant ButtonVariant // outlined|dashed|solid|filled|text|link（auto=按 Type 推导）
    Size    SizeType      // small|medium|large
    Shape   ButtonShape   // default|circle|round
    Block   bool
    Ghost   bool
    Disabled bool
    Loading  LoadingProp // false | true | {delay, icon}（delay 到才转，不闪一下）
    // 行为回调：点一下干什么，只调回调，不在组件里做业务。
    OnClick func()
    // 样式逃生口：对标 classNames/styles，按语义节点（root/icon/content）分，不许整坨 style 盖掉主题。
    ClassNames map[string]string
    Styles     map[string]string
}

func DefaultButtonProps() ButtonProps { /* 默认值抄 antd：size=medium, ghost=false … */ }
```

规矩：新增参数先查 antd 官网 API 表，有才加；官网有、我们没有的，要么补上，要么单测 `Skip` 写清平台原因，不许静默少参数。

`type` 是语法糖（抄 `Button.tsx` 的 `ButtonTypeMap`）：`primary=[primary,solid]`、`dashed=[default,dashed]`、`link=[link,link]`、`text=[default,text]`；当 `color/variant` 显式给了，以后者为准。换算只许写在 Theme 段，不许散在 Render 段。

## 3. State（状态归 StatefulWidget.State，W3；Element 树驱动，W5）

```go
// WidgetState 是"当前处境"，不是"配置"：hover/pressed/focused/disabled/loading 全放这。
type WidgetState uint32
const (
    StateHover WidgetState = 1 << iota
    StatePressed
    StateFocused      // 只键盘焦点亮环，鼠标点不亮（:focus-visible）
    StateDisabled     // 全吞事件，焦点环不亮
    StateLoading
)

// 有状态组件 = Widget（不可变配置）+ State（活物）：
//   Widget 实现 Render(ctx) 纯函数（W2），State 持可变字段并暴露 SetState（W3）。
//   SetState 只标脏；重建由 Element 树统一驱动（W5）——组件不持有节点、不自管生命周期。
type buttonState struct {
    states    WidgetState
    loadingOn time.Time // delay 计时起点
}
func (s *buttonState) SetState(ctx BuildContext, changed WidgetState) { /* 标脏 → 重建 */ }
```

- **W1-W7 铁律**（细则见 MASTER_PLAN §2.1）：Widget 不可变；`Build(ctx)` 纯函数只读
  ctx/props/State，禁止改状态、禁止摸 RenderObject（W2/W4）；状态只活在 State 里（W3）；
  mount/update/rebuild/unmount 由 Element 树统一管理（W5）；示例层声明式组合（W6）；
  全库只有这一种范式（W7）。**`Mount/Update/Unmount/DirtyRelay` 等 Instance API 已废弃，
  代码里出现即打回。**
- 生命周期归属（谁管，不许自创）：Element 树统一管理挂载/更新/重建/卸载；组件不自建窗口、
  不自起常驻 goroutine（动效走 `ui/scheduler` 节拍；spin 类 State 自注册 ticker 是唯一例外形态）。
- 状态机（B 类通用，C/D/E 只加不减）：`idle→hover→pressed→idle`；`disabled` 全吞；`loading` 转且防重（点多少次只算一次）；`delay` 未到不转。
- 受控 vs 非受控（C 类）：值有 `Value` + `DefaultValue` + `OnChange` 三件（抄 `FormField`/`Input`）；外面给了 `Value` 就是受控（内部不改，只回调），没给就是非受控（内部存一份）。Render 段只读"当前值"（一个 `Value()` 函数），不问受控非受控。
- 拼写中不调回调（C 类铁律）：输入法拼写串（`composing`）只显示不算值，`Value()` 读提交值，`onChange` 只在提交时调一次。
- 下拉键盘（D 类）：关着时 Enter/Space/Down 开 → Up/Down 移 → Enter 定 → Esc 关；焦点一直在触发框，选项只高亮不抢焦点。
- 标签收起（C 类）：多选标签按 `maxTagCount` 收起 + 省略号，尾标签标收起数，读屏读全量。
- 表格包法（E 类）：分页条在外、视口在中、固定列钉视口两侧、虚拟只管体行；横滚头体同滚，固定列不动。
- 弹框宿主（F 类）：`App` 级 `ModalHost` 管栈层叠与销毁全部，命令式确认框只调它，不自建浮层栈。
- 校验时机（F 类）：`validateTrigger`（改时/失焦/提交）+ 异步防竞态（以后发为准，先到丢弃记日志）。
- 键盘（L2 给）：Tab 进得去、回车空格按得动、Esc 退得出；展示型（Tag、Card）不抢焦点。

## 4. Build/Render（布局绘制，对标 RenderObject：只拼，不画，W2/W4）

- Build 是纯函数：只读 ctx/props/State，返回子 Widget/RenderObject 树；同样的输入永远同样的树。
- 布局：横排竖排（`Flex`）、叠放（`Stack`）、撑满（`Block`=整宽）全用 L1；`gap="small"`=8 这类数字从主题间距来，不手写。
- 绘制：底、边、字、图标、波纹、转圈，全是 L1 基础件；Build 段里不许出现 `render.New*` 直调，缺能力先补 L1（无例外）。
- 合成：转圈、波纹、骨架闪光标独立重画（对标 `RepaintBoundary`）；静止底不动。loading 整钮 `opacity 0.65` 一次合成。
- 波纹（抄 `WaveEffect`）：点完才散开；颜色跟边框走、无边跟底色；字按钮链按钮/转圈/禁用/关波纹/省动效 = 无波纹。
- **定位登记（DEV_MODE §1#5，零侵入）**：组件实现**零测试代码**——定位由示例层
  `kit.TrackedRect(id, child)` 登记（fixtures 单源表逐实例包裹），审计经
  `uitest` 按 id 寻址；组件 Build 内不出现任何测试/登记调用。

## 5. Ctx（上下文，对标 InheritedWidget：显式传）

```go
// Ctx 是"往下流的东西"，Build/Layout/Paint 全透传，不读全局。
// 按 aspect 订阅（对标 InheritedModel）：只刷依赖字段，不是全树重跑。
// 版本规则：新增字段必须带缺省值，老组件不订阅就不刷；Ctx 建后只读，改就是造新的重跑 Build。
// 缺省表：Size=medium、Disabled=false、Dir=ltr、Motion=开、Locale=zh-CN、挂载点=当前位置、同宽=跟随、溢出=viewport、Variant=outlined。
```

- **Inherited 依赖登记（现状实现 `ui/kit/internal/scope/registry.go`）**：宿主持 `scope.Registry`；
  挂树时按组件实际读的 aspect 订阅；`SetCtx(next)` 内部走 `ChangedAspects` diff——**只通知订阅了
  变更 aspect 的节点**（对齐 `dependOnInheritedWidgetOfExactType` 只刷依赖者语义）。没被任何人订阅的
  aspect 变更零通知零重画。

`ConfigProvider`/`App`（F 类）就是"往 Ctx 里放东西"的组件；产品组件从 Build ctx 取。换肤、整树禁用、尺寸切换 = 换 Ctx 重跑 `Build`，组件代码不动。组件内置文案一律走 `kit.LocaleText(ctx.Locale, key, args...)`（表见 `ui/kit/locale.go`，逐字镜像 antd locale），**禁止硬编码文案**。

## 6. Theme（主题，对标 ButtonStyle：三级盖+按状态取）

```go
// StateResolver 按当前 WidgetState 取值（对标 WidgetStateProperty）。
type StateResolver[T any] interface { Resolve(s WidgetState) T }

// 三级合并（对标 style > themeStyleOf > defaultStyleOf）：这次 Props > Ctx 组件主题 > 全局种子。
// 合并点在 Resolve 内，调用方只传 Ctx 主题 + Props；ClassNames/Styles 逃生口同级合并，不盖主题结构。
func ResolveButton(theme ThemeTokens, p ButtonProps, s WidgetState) ResolvedButton
```

- 受控铁律（全件）：所有 `value/open/current/fileList` 受控只回调不回写，非受控才自改。
- 禁用铁律（全件，或逻辑）：`Ctx.Disabled` 整树禁用与 Props `Disabled` 是或关系，谁禁都禁；整树禁用漏一件即 FAIL。
- 尺寸/形态/动效优先级：单组件显式值优先于 Ctx 全局值；主题色值走三级合并；整树禁用走或逻辑。
- 拼写铁律（全输入框）：组字期显示不同步值，`onChange/onSearch` 只提交调。
- 键盘铁律（三类）：下拉类复用 Select 顺序；面板类开→方向移→Enter定→Esc关；弹窗类 Tab圈地+Esc+焦点进出；Message 无键盘不抢焦点。
- 全局种子（`ui/theme`）跟 antd 6.5.1 默认浅色逐项对数；悬停/按压派生色跟官网调色板对（`hover=palette[5]、active=palette[7]`）；缓动/时长 token 逐字镜像 seed.ts（黄金值测试钉死）。
- 焦点环全库统一：宽 3、色 `#91caff`、偏 1、只键盘亮、禁用不亮；各组件只写特例。
- 转圈图标：开口圆环、无圆点、走节拍真转。

## 7. 开工清单（按类勾，缺一个不开工）

- 通用（全类）：spec.json v2 三块（六源镜像+对标卡+用例块）+ 锚声明 + G 系列 12 条 + 官方 demo 全集分区。
- A 显示类：Props 表 + 拼装图 + Token 表；无障碍名字；一次性基线播种。
- B 交互类：A 的全部 + 状态机单测 + 键盘 + 焦点环 + 波纹/转圈 + 交互模板用例（toggle/press）。
- C 输入类：B 的全部 + 受控/非受控 + 校验 + 值变化回调证据 + 输入法占位（暂缓要 Skip 写清）。
- D 浮层类：触发件 + 十二方向/翻转/箭头/外点关/焦点锁/Esc + overlay 断言。
- E 结构类：排版拼装 + 长列表虚拟化（滚动帧率门禁）+ 组合联调。
- F 全局类：Ctx 读写 + 换肤/禁用/尺寸全局生效 + 整树回归 + locale 切换。

## 8. 组件骨架（标杆参照：divider，新组件照这个形状写）

```go
// widget 壳：不可变配置 + 纯函数 Render（divider_widget.go 原样参照）。
type dividerWidget struct{ props DividerProps }
func Divider(props DividerProps) Widget { return dividerWidget{props: props} }
func (w dividerWidget) Render(ctx BuildContext) rendering.RenderObject {
    p := w.props
    if p.Face == nil { p.Face = ctx.Face() }
    return BuildDividerNode(ctx.ScopeCtx(), p) // 纯函数拼装（divider_render.go）
}

// 有状态组件再加 <comp>_state.go：StatefulWidget.CreateState() → State 持可变字段 + SetState 标脏。
```

> 实现模式二选一（INSTANCE 实例模式 / STATE-COMPOSE 组合模式）判据与文件头标注见 [`ARCHITECTURE.md`](./ARCHITECTURE.md) §4.1；Ctx 归一化边界见同文 §4.2。

标杆验收看五样：纯函数 Build 了没（无 Instance 壳）、状态归 State 了没、三级主题走了没、
L1/L2 接了没（无直调 render/gpu、无自写定位）、锚+用例块齐了没。五样缺一样不开工下一个。

## 9. 测试（三层断言 + 一次性基线，DEV_MODE §10）

- 单测：Props 默认值（跟官网默认值逐项对）、`Resolve` 各状态值（跟官网调色板对）、状态机流转、受控/非受控（C 类）、约束矩阵。
- headless：`-spec-auto` 跑 L4 数值层（fact/geometry/token 断言，矩阵全格）。
- 真窗：`--audit` 跑用例块（G 系列 + S 系列，TrackedRect id+frac 定位，退出码=失败数）；失败自动落证据帧。
- 基线：数值指纹自动生成 + 对账（零截图零签字，DEV_MODE §6.8/§10）。
- 测试数据一律 `testdata/`，临时文件只许 `t.TempDir()`，不许硬编码本机路径、不许循环生成标准数据（AGENTS.md 硬规矩）。

## 10. 旧代码处理

v2 Instance 形态已删（c16c060b，W1-W7 达成）；Instance 绑定契约（原 KIT_FRAME_BINDING_PLAN）随之删除（2026-11-21 收敛）。
组件开工第一步是在 `ui/kit/<前缀>_*.go`（flat kit）按 §1–§9 建五段；`examples/kit/<短横线名>/` 只摆自己
（源码前缀下划线、真窗目录短横线，如 `float_button_*.go` ↔ `examples/kit/float-button/`）。
进度唯一认 `PROGRESS.md`，干法唯一认 `COMPONENT_DEV_MODE.md`。
