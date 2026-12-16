# 组件库冗余清理与收敛优化计划（立项）

> 地位：**组件库冗余实现清理/收敛优化的工作包、顺序、台账与开工协议唯一执行计划**；本文件管「哪些重复实现要并、按什么顺序、怎么验、新会话怎么接」；不管：能力缺口（→[CAPABILITY_ROADMAP.md](./CAPABILITY_ROADMAP.md)）、差异分类（→[DIFF_TRIAGE.md](./DIFF_TRIAGE.md)）、组件状态（→[PROGRESS.md](./PROGRESS.md)）、开发干法（→[COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md)）。
> 权威级：执行计划与收敛台账（§8）以本文为准；能力缺口定义以 CAPABILITY_ROADMAP 为准；组件状态以 PROGRESS 为准。
> 更新触发：每片开工/收工、共享 helper 增删、台账条目状态变化时同步本文 §8/§9；新会话开工先读本文 §1/§2/§3/§6/§9。

## 1. 立项背景与基线（2026-12-16）

- **组件状态**：[PROGRESS.md](./PROGRESS.md) 当前态 74 🟩 / 0 🟨 / 0 🟡 / 0 ⬜ / 0 ⛔；[ISSUES.md](./ISSUES.md) 无未结跨线问题（K26–K31 已结案）；[DIFF_BACKLOG.md](./DIFF_BACKLOG.md) 去重待办 0 条；[COMPONENT_DIFF_CLEAR_PLAN.md](./COMPONENT_DIFF_CLEAR_PLAN.md) W1–W6 全 🟩。功能缺口清零后进入维护期，本轮目标是**实现层结构收敛**：删重复副本、并多入口、把已有共享 owner 接线补齐；**不改组件行为、几何、公开 API**。
- **代码规模基线（2026-12-16 实测）**：
  - `ui/kit` 顶层非测试文件 363 个 / 80,164 行（测试 172 个 / 17,726 行）
  - `ui/kit/internal/*`：behavior 1,683 / gate 165 / prim 5,203 / scope 945 / util 151 行
  - `ui/rendering` 非测试 52 个 / 18,552 行
  - `ui/kit` 中 `func (s *...) Dispose()` 76 个；`RemoveTicker`/`removeStateTicker` 引用 59 处；`UntrackNode` 7 处
  - Go 工具链 1.25.5（可用内置 `min`/`max`）
- **收敛依据**：
  - [AGENTS.md](../../AGENTS.md)「能力存留与删除依据」：删除依据=实现冗余（同一能力的重复副本 / 三支柱外死代码），**不以消费者数为准**；标准能力当前零消费者也必须保留。
  - [COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) §2.3.1：收敛=结构收敛（去重/并口/引擎最小化），性能优化属⑥单列；允许「无重复=零改动结案」；证据=file:line；禁止为收敛而收敛/过度抽象。
- **已建共享 owner（收敛优先接线到这些，不再新造）**：
  - `ui/kit/text_paint.go`：`paintKitText`/`paintKitTextCentered`/`paintKitGlyph`/`measureKitText`（:23/:32/:40/:49）
  - `ui/kit/state_shared.go`：`mountStateLocked`（:23）/`removeStateTicker`（:31）
  - `ui/kit/focus_sync.go`：`syncFocusRegistration`（:19）
  - `ui/kit/input_scope.go`：`inputScope`（:22）/`scopeSize`（:42）/`scopeInputProps`（:51）
  - `ui/kit/popup_control.go`：`setControlledPopupOpen`（:17）/`dismissPopupState`（:32）/`finishPopupWithSync`（:50）/`setAnimatedPopupOpen`（:66）
  - `ui/kit/popup_host.go`：`AbsRenderRectMounted`（:321）/`AbsRenderRect`（:338）
  - `ui/kit/internal/util`：`IsPresetColor`/`ToList`/`Capitalize`/`GroupKeysMap`/`EaseInOutCubic` 等
  - `ui/kit/internal/behavior`：`Sortable`、`InteractiveRegion`、`motion`
  - `ui/kit/internal/prim`：布局/装饰/内容原语
  - `ui/theme/component_tokens.go`：`ComponentTokenNumber`/`Color`/`String`/`Padding`、`LookupComponentToken`

## 2. 判定与红线

1. **收敛两问**（每项动工前必答，结论写入轮次记录并附 file:line）：
   - 是不是同一能力已有标准实现的重复副本？
   - 是否在「任意图形 / UI 组件库 / 2.5D 引擎」三支柱支撑需求内？
2. **只动实现，不动能力面**：公开 API 字段、查询口、控制动词、数据格式、组件行为/几何/视觉全部保持不变；收敛轮不做行为改动。
3. **禁止把「无消费者」当删除理由**：可删的只有重复副本与三支柱外死代码。
4. **禁止为收敛而收敛**：无重复即零改动结案（只写结论）；不硬造抽象。
5. **性能优化不在本轮**：单列性能整改轮（先量后改）。
6. **修复/收敛落在能力所在层**：共享能力进 `ui/kit` 共享件 / `ui/kit/internal/*` / `ui/rendering` / `ui/theme`；不在示例层绕、不在组件内造第二套。
7. **自动执行**：按 [AGENTS.md](../../AGENTS.md)「自动开发执行契约」连续推进——切片门禁绿即本地提交，只有不可逆/破坏、真实阻塞、产品取舍三类才停。
8. **门禁分档**（[COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) §2.3.2）：
   - 触及共享件/基座（`ui/kit` 共享件、`ui/kit/internal/*`、`ui/rendering`、`ui/theme`、`uitest` 等）→ `go build ./examples/...` + 全窗 `spectools regression --mode headless` + 受影响真窗（隔离环境 `GPUI_REGRESSION_ISOLATED=1`）；
   - 只落单一组件专属文件 → 该组件四主题 `-spec-auto`/`--audit`/`-fp check` + `api-audit` + `coverage`；
   - 纯文档/台账 → `tools/dockey.sh` + `tools/roundgate.sh` + `spectools validate`/`coverage`。

## 3. 工作包与波次

### 波次 C0：收敛台账（先建账，不改代码）

- 用 AST 函数体规范化哈希扫 `ui/kit/*.go`、`ui/kit/internal/*`、`ui/rendering/*.go`、`ui/theme/*.go`（非测试文件），按函数体分组输出同构副本清单（历史收敛轮同法：HISTORY 2026-12-07「收敛轮」body 哈希复核）。
- 每条入 §8 台账：能力名 / 现有实现 file:line / 重复份数 / 共享 owner 候选 / 处置（并·接线·保留）/ 归类（A 重复副本 / B 多入口 / C 共享接线 / D 台账校正）。
- 扫描脚本为一次性命令，放 `/tmp`，不入库探针。
- §8 已列 2026-12-16 源码核实的初版候选（C1–C5），AST 全量扫描用于补漏与确认，不替代逐条核实。

### 波次 C1：小工具重复副本（低风险先清）

2026-12-16 源码核实候选：

| 组 | 现有实现 | 说明 |
| --- | --- | --- |
| clamp | `ui/kit/badge_render.go:328 clampUnit`、`ui/rendering/opacity.go:60 clampUnit`；`ui/kit/color_model_convert.go:118 clamp01`、`ui/rendering/display_list.go:33 clamp01` | 同名同体跨包两份；注意包边界（kit 不能引 rendering 未导出函数），共享落点按能力归属定：同包内并单点或落 `ui/kit/internal/util` |
| min/max | `ui/kit/select_theme.go:67 minF`、`ui/kit/modal_host_render.go:134 maxFloat`、`ui/rendering/rule.go:187 maxFloat`、`ui/rendering/flex.go:593 maxInt` | Go 1.21+ 内置 `min`/`max` 直接替代，删包装函数 |
| pad2 | `ui/kit/calendar_widget.go:738 pad2Int`、`ui/kit/date_engine_format.go:156 pad2` | 同体两份，并单点 |
| itoa | `ui/kit/checkbox_state.go:270 itoaKit`、`ui/kit/input_family.go:515 itoaInt`、`ui/kit/input_number_theme.go:135 itoaFloat`/`:140 itoaTrim` | 纯整数版用 `strconv.Itoa` 替代；`itoaFloat`/`itoaTrim` 有格式语义，先核语义再定去留 |

### 波次 C2：文本测量重复样板

已有共享入口 `measureKitText`（`ui/kit/text_paint.go:49`，支持 weight、无 LineMult）。候选（2026-12-16 源码）：

| 位置 | 现状 | 备注 |
| --- | --- | --- |
| `ui/kit/breadcrumb_render.go:293` `BreadcrumbInstance.textWidth` | `prim.NewLabel(...).MeasureWidth` 直写 | 可并 `measureKitText` |
| `ui/kit/pagination_render.go:232` `PaginationInstance.measureText` | 同上 | 可并 |
| `ui/kit/date_picker_render.go:1424` `DatePickerInstance.measureText`、`ui/kit/time_picker_render.go:700` `TimePickerInstance.measureText` | `in.label(...).MeasureWidth` | 核对 label 缓存语义后再并 |
| `ui/kit/date_picker_render.go:1250` `measureLabel` | ScopeCtx + 颜色参数 | 核对是否等价 |
| `ui/kit/slider_render.go:278` `SliderInstance.measureText` | 带 `LineMult: in.ctx.Theme.LineHeight` | 与 `measureKitText` 有行高差；统一需扩参数或保留 wrapper 写明差异 |
| `ui/kit/transfer_render.go:564` `transferMeasureWidth`、`ui/kit/form_layout.go:26` `formMeasureText` | 用 `BuildContext`（`ctx.Theme()`/`ctx.Face()`） | 可加 `measureKitTextCtx` 最小重载或改走 `ctx.ScopeCtx()` |
| `ui/kit/auto_complete_render.go:703` `textWidth` | `len(rune)*fontSize*0.6` 估算 | 语义不同（估算 vs 真测量）；先确认是否影响右侧 Extra 对齐，**不得改变视觉**，否则保留并注释 |

### 波次 C3：Widget 测量样板

- `ui/kit/popconfirm_state.go:96 measurePopconfirmWidget` 与 `ui/kit/tooltip_state.go:96 measureTooltipWidget` 逐字同体（`newElementTreeFor(..., SizedBox(0,0,w))` + `Layout(MaxWidth 400, MaxHeight Unbounded)`）。
- 收进一个共享 helper（落 `ui/kit` 共享件，如 `state_shared.go` 或新建最小 `widget_measure.go`），两处调用；`measureWidgets` 两方法体相似但 setter 不同（`SetWidgetSizes` vs `SetContentSize`），保留各自方法，只并测量函数。

### 波次 C4：生命周期/焦点/scope 样板巡检

- `Dispose` 76 个 / `RemoveTicker`·`removeStateTicker` 59 处 / `UntrackNode` 7 处：AST 扫同构 body，核对仍各自写 ticker 移除/节点注销/`s.inst=nil` 样板的组件；已有 `removeStateTicker`（`state_shared.go:31`）的组件不重复收，未接的按 owner 接线。
- `syncFocusRegistration`（`focus_sync.go:19`）已收敛 6 处；巡检是否还有组件自写 FocusNode 迁移/autoFocus 样板。
- `inputScope`/`scopeInputProps`（`input_scope.go`）已接十控件 + Input 子件；巡检是否还有组件自写 size/variant/disabled cascade。
- `popup_control.go` 四入口已接 Tooltip/Popover/Popconfirm/Dropdown/Modal/Drawer；巡检 Select/Mentions/Cascader/TimeRange 等业务特化关闭是否仍有可复用公共骨架（只并结构，不并业务回调）。

### 波次 C5：共享 owner 接线补齐 + 台账校正

对照 [CAPABILITY_ROADMAP.md](./CAPABILITY_ROADMAP.md) 🟡 项的 2026-12-16 源码核验：

| 项 | 源码事实 | 处置 |
| --- | --- | --- |
| A5 Sortable 接线 | `behavior.Sortable` 已接 Table（`table_state.go:50`）、Upload（`upload_kit_widget.go:45`）、Tree（`tree_render.go:42`）、Form List（`form_state.go:554`）；Tag 拖拽 demo 未建（`examples/kit/tag/main.go:14` 注）、List 拖拽未接 | 按 owner 接线并补真窗证据（涉及行为新增的按能力/接线轮走 DEV_MODE 七步，不混纯结构收敛提交） |
| A1 component-token | 已有 11 个组件 theme 消费（alert/avatar/badge/button/calendar/descriptions/image_preview_overlay/skeleton/statistic/table/timeline） | 按 A1 名单巡检剩余组件接线 |
| A2 ConfigProvider 级联 | `ScopePopupMatchWidth`（`scope.go:47`）现仅 Select/AutoComplete 消费；Cascader/TreeSelect/DatePicker/TimePicker 未消费；`PopupContainer`/`TargetContainer`（`config_provider_props.go:52-54`）仅 provider 透传无消费方 | MatchWidth 按 owner 接线；容器挂载点按平台/C11 口径确认保留为声明差异或接最小消费 |
| 台账校正（D 类） | CAPABILITY_ROADMAP 第 27 行 Popconfirm 标「⬜ 未建」，但源码已实现 `OnConfirmAsync`（`popconfirm_props.go:46`、`popconfirm_render.go:328`）与 `IconWidget`（`popconfirm_state.go:90`、`popconfirm_render.go:106`）且有单测（`popconfirm_async_test.go`、`popconfirm_placement_test.go:72`）；A5 行「Form List 待接」已过期（`form_state.go:554`） | 更新登记状态与描述，删过期描述；只改台账不改代码 |
| 超范围项（不在本轮做） | Popover `Title` 仍为 `string`（`popover_props.go:17`），仅 `ContentWidget` 槽（`:21`） | 属能力补齐，另立能力轮；本轮只登记 |

## 4. 执行波次与门禁

| 波次 | 内容 | 门禁 |
| --- | --- | --- |
| C0 台账 | AST 同构扫描 + §8 台账确认/补漏 | 不改代码；台账条目带 file:line |
| C1 小工具 | clamp/min-max/pad2/itoa 副本合并 | 共享/多组件文件改动 → `go build ./examples/...` + 全窗 headless regression + 相关包单测逐文件跑 |
| C2 测量样板 | 文本测量收敛到 `measureKitText`/最小扩展 | 同上；触及绘制可见路径加受影响组件四主题 `-fp check` |
| C3 Widget 测量 | `measurePopconfirmWidget`/`measureTooltipWidget` 并一 | 全示例 build + 全窗 headless + Popconfirm/Tooltip 四主题 `--audit`/`-fp` |
| C4 生命周期巡检 | Dispose/ticker/focus/scope 样板接线 | 全窗回归（共享件） |
| C5 接线/台账 | Sortable/component-token/MatchWidth 接线 + CAPABILITY_ROADMAP 旧账校正 | 纯台账：`dockey`/`roundgate`/`validate`/`api-audit`；接线：全窗回归 + 受影响组件 V9 |

真窗全量回归仅在隔离环境执行（`GPUI_REGRESSION_ISOLATED=1`）；环境不可用按 [COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) 登记阻塞，不硬跑、不假绿。

## 5. 每项动工前/收工前检查（反冗余 DoD）

**动工前**：
1. grep 共享层找 owner（`text_paint.go`、`state_shared.go`、`focus_sync.go`、`input_scope.go`、`popup_control.go`、`popup_host.go`、`ui/kit/internal/*`、`ui/rendering`、`ui/theme`）；命中即只接线/扩展，不新造。
2. 归类 A 重复副本 / B 多入口 / C 共享接线 / D 台账校正，写入 §8。
3. 确认不改行为/公开 API；列出全部调用点（file:line）。

**收工前**：
1. 副本删除/合并 + 调用点更新；`gofmt`；相关单测逐文件跑绿。
2. 门禁按 §4 跑满（共享件改动禁止只跑单组件）。
3. 临时扫描脚本不入库（放 `/tmp`）。
4. 更新本文 §8/§9 + HISTORY 轮次记录（四必填：冗余复盘 / 根因与修复层 / 方案取舍 / 完美形态四象限；证据 file:line）。
5. 门禁绿即本地提交（只提交本人文件）。

## 6. 新会话开工协议（可照抄）

**A. 入口阅读顺序（按序）**
1. `AGENTS.md`（硬规则 + 自动开发执行契约）
2. `docs/antd/README.md` §1/§3（真源地图）
3. 本文 §1/§2/§3/§6/§9（收敛纪律、候选、开工协议、状态）
4. `docs/antd/COMPONENT_DEV_MODE.md` §2.3.1（收敛检查清单）+ §2.3.2（开工/收工检查单）
5. 本文 §9 状态总表：找第一个非 🟩 波次/条目，从 §8 对应行开工。

**B. 环境（Go 工具链不在默认 PATH）**
```bash
export GOROOT=/home/yanghy/app/energy/go GOPATH=/home/yanghy/app/gopath GOBIN=/home/yanghy/app/gopath/bin
export PATH=$PATH:$GOROOT/bin:$GOBIN
export LD_LIBRARY_PATH=$PWD/lib WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so
```

**C. 现状基线命令**
```bash
git status --short && git log --oneline -5
bash tools/roundgate.sh && bash tools/dockey.sh
go build ./examples/...
go run ./scripts/spectools regression --mode headless --report /tmp/regression-conv-headless.json
```

**D. 真窗回归（仅隔离环境）**
```bash
GPUI_REGRESSION_ISOLATED=1 go run ./scripts/spectools regression --mode real --report /tmp/regression-conv-rwgpu.json
GPUI_REGRESSION_ISOLATED=1 GPUI_BACKEND=go go run ./scripts/spectools regression --mode real --report /tmp/regression-conv-gwgpu.json
```

**E. 第一个动作（C0 若未做）**
- 写一次性 AST 扫描（`go/ast` 遍历 `ui/kit`、`ui/kit/internal/*`、`ui/rendering`、`ui/theme` 非测试文件，函数体规范化哈希分组，输出重复组），结果补进 §8 台账；脚本放 `/tmp` 不入库。
- §8 已有初版候选的，先逐条复核（file:line 仍成立、行为差异是否为零）再排优先级；按「C1 小工具 → C2/C3 测量样板 → C4 生命周期 → C5 接线/台账」顺序连续执行，每片门禁绿即本地提交。

## 7. 完成判定

- §8 台账所有「并/删/接线」项完成，证据 file:line 落账；保留项写明保留理由（行为差异/平台差异/无重复）。
- 无公开 API 变更（API_LEDGER 无未登记新增；如需导出 helper 先记 API_LEDGER）。
- 门禁全绿：全示例 build、全窗 headless regression、受影响组件四主题门禁、roundgate/dockey。
- §9 状态总表全 🟩；HISTORY 轮次记录齐全。

## 8. 收敛台账（2026-12-16 初版候选，开工后逐行更新）

| ID | 能力 | 现有实现(file:line) | 份数 | 共享 owner 候选 | 处置 | 归类 | 状态 |
| --- | --- | --- | ---: | --- | --- | --- | --- |
| C1-1 | clampUnit/clamp01 | `ui/kit/color_model_convert.go:118`（kit 唯一保留）、`ui/rendering/display_list.go:33`（rendering 唯一保留）；已删 `ui/kit/badge_render.go` 旧 clampUnit、`ui/rendering/opacity.go` 旧 clampUnit；调用点改 `clamp01`：`ui/kit/alert_widget.go:184`、`ui/kit/badge_render.go:317,320`、`ui/rendering/opacity.go:31,44,57`、`ui/rendering/boundary_cache.go:524` | 4→2（kit/rendering 各 1，跨包不可共享未导出函数） | 各包内单点 | 并 | A | ✅ 已收口 |
| C1-2 | minF/maxFloat/maxInt/stepsMaxInt | 已删包装：`ui/kit/select_theme.go` minF、`ui/kit/modal_host_render.go` maxFloat、`ui/rendering/rule.go` maxFloat、`ui/rendering/flex.go` maxInt、`ui/kit/steps_render.go:439` stepsMaxInt、`ui/kit/tour_render.go:589` maxInt（AST 扫描补漏 2 处）；调用改内置 `min`/`max`：`select_theme.go:45`、`tree_select_theme.go:42`、`upload_kit_widget.go:685,690`、`date_picker_render.go:1107`、`modal_host_render.go:76,83`、`rendering/rule.go:140`、`rendering/flex.go:521`、`steps_render.go:305,354,387`、`tour_render.go:225` | 6→0 | Go 内置 `min`/`max` | 删包装 | A | ✅ 已收口 |
| C1-3 | pad2/pad2Int | 保留 `ui/kit/date_engine_format.go:156 pad2`；已删 `ui/kit/calendar_widget.go` 旧 pad2Int，调用点 `calendar_widget.go:641` 改 `pad2` | 2→1 | 单点 `date_engine_format.go:156` | 并 | A | ✅ 已收口 |
| C1-4 | itoaKit/itoaInt/itoaFloat/itoaTrim | 已删 `ui/kit/checkbox_state.go` itoaKit、`ui/kit/input_family.go` itoaInt（调用点全改 `strconv.Itoa`：`checkbox_state.go:189,225`、`radio_state.go:184`、`list_state.go:86`、`timeline_widget.go:331`、`steps_state.go:55`、`input_family.go:318`、`select_render.go:652`、`image_progress.go:238`、`input_render.go:347,349`、`date_picker_range_render.go:335,918,920`、`cascader_render.go:755`、`date_picker_render.go:1120,1180,1231,1306,1320,1388-1403`、`pagination_render.go:98,105,387`、`progress_props.go:122`、`app_component.go:116`、`tree_select_render.go:811,813`、`spin_render.go:251`、`steps_render.go:565`）；`ui/kit/input_number_theme.go:106,115` 内联 `strconv.FormatFloat`，删 `itoaFloat`/`itoaTrim` | 4→0 | `strconv.Itoa` / `strconv.FormatFloat` | 删包装 | A | ✅ 已收口 |
| C2-1 | 文本测量（Breadcrumb/Pagination） | `ui/kit/breadcrumb_render.go:293 textWidth`、`ui/kit/pagination_render.go:232 measureText` 改调 `measureKitText`（`ui/kit/text_paint.go:49`） | 2→0 | `measureKitText` | 并 | A | ✅ 已收口 |
| C2-2 | 文本测量（Date/TimePicker/measureLabel） | `ui/kit/date_picker_render.go:1252 measureLabel`、`:1417 measureText`、`ui/kit/time_picker_render.go:691 measureText` 改调 `measureKitText`（Width 只取决于字号/字重/Face，color 参数不影响测宽；`label` 绘制保留） | 3→0 | `measureKitText` | 并 | A | ✅ 已收口 |
| C2-3 | 文本测量（Slider/Transfer/Form） | `ui/kit/slider_render.go:279 measureText`（LineMult 仅影响行高，单行测宽等价）、`ui/kit/transfer_render.go:564 transferMeasureWidth`（走 `ctx.ScopeCtx()`，weight 0 保持原无覆盖语义）、`ui/kit/form_layout.go:25 formMeasureText`（走 `ctx.ScopeCtx()`）改调 `measureKitText` | 3→0 | `measureKitText` | 并 | A | ✅ 已收口 |
| C2-4 | textWidth 估算 | `ui/kit/auto_complete_render.go:705 textWidth` 保留估算实现（改真测量会移动 Extra 右对齐位置、改变视觉），已加注释写明保留理由 | 1 | — | 保留（注明差异） | A | ✅ 已判定保留 |
| C3-1 | Widget 测量 | 新建 `ui/kit/widget_measure.go:21 measureDetachedWidget`（MaxWidth 400 / 无界高槽约束）；已删 `measurePopconfirmWidget`/`measureTooltipWidget`，调用改共享 helper：`popconfirm_state.go:88,91`、`tooltip_state.go:88,91`；`popover_state.go:86 measureContent` 同约束段一并接线（`:91`） | 3→0 | `ui/kit/widget_measure.go:21` | 并 | A | ✅ 已收口 |
| C4-1 | Dispose/ticker 样板 | 手写 `if x != nil { if ctx != nil && ctx.Window() != nil { ctx.Window().RemoveTicker(x) } x = nil }` 样板 24 处改为 `removeStateTicker`（`state_shared.go:31`，覆盖 checkbox/drawer/modal/popconfirm/popover/qrcode/radio/segmented/slider/statistic/switch/tag/tooltip/tree/border_beam/input_family/widgets_components 等）；kit 内 `removeStateTicker` 引用 20→46，裸 `RemoveTicker(` 36→10（剩余为 ticker 自身 Tick 停表、popup_host/popup_chrome 共享宿主与 motion_ticker 内部，非 state Dispose 样板） | 24→0（state 层） | `state_shared.go:31` | 接线 | A/C | ✅ 已收口 |
| C4-2 | 焦点/scope/弹层开合样板 | 新增 `focus_sync.go:58 unregisterFocusNode` / `:66 unregisterFocusNodeOn`，18 处手写 `mgr.Unregister` Dispose 样板改调用（`auto_complete_state.go:155`、`calendar_widget.go:546`、`checkbox_state.go:105`、`cascader_state.go:71`、`color_picker_state.go:83`、`date_picker_range_render.go:101`、`date_picker_state.go:72`、`input_number_state.go:80`、`input_state.go:123`、`mentions_state.go:98`、`pagination_state.go:104`、`radio_state.go:71`、`rate_state.go:80`、`segmented_state.go:115`、`select_state.go:77`、`slider_state.go:119`、`switch_state.go:114`、`time_picker_range_render.go:80`、`time_picker_state.go:71`、`tree_select_state.go:127`）；新增 `popup_control.go:104 advancePopupMotion`，Drawer/Modal/Tooltip/Popover/Popconfirm 五处 `advanceMotion` 同体 18 行改调用（`drawer_render.go:131`、`modal_render.go:85`、`tooltip_render.go:254`、`popover_render.go:278`、`popconfirm_render.go:305`）；新增 `popup_control.go:126 syncPopupKeyHandler`，Drawer/Modal `syncKeyHandler` 同体改调用（`drawer_state.go:69`、`modal_state.go:70`） | 18+5+2 | `focus_sync.go:58/66`、`popup_control.go:104/126` | 接线 | C | ✅ 已收口 |
| C5-1 | A5 Sortable 接线 | 已核：Table（`table_state.go:50`）/Upload（`upload_kit_widget.go:45`）/Tree（`tree_render.go:43`）/Form List（`form_state.go:554`）已接；Tag `draggable` 与 List `drag-sorting*` 官方 demo 为 `@dnd-kit` 第三方组合（`examples/kit/tag/spec.json:1417`、`examples/kit/list/spec.json:514` demoCoverage），无组件 API 接线需求 | 0（无需接线） | `behavior.Sortable` | 核对结案 | C | ✅ 已收口 |
| C5-2 | A1 component-token 巡检 | 已核：实际 11 组件消费（Alert/Avatar/Badge/Button/Calendar/Descriptions/Image/Skeleton/Statistic/Table/Timeline，共 54 处 `theme.ComponentToken*` 调用）；官方 antd 6.5.1 `theme/interface/components.ts` ComponentTokenMap 无 Icon/Theme 条目（Icon 仅文档表，无 style token），故 icon/theme 无组件 token 可接 | 11 组件已消费 | `ui/theme/component_tokens.go` | 巡检结案 | C | ✅ 已收口 |
| C5-3 | A2 MatchWidth 接线 | TreeSelect 接线：新增 `tree_select_render.go:138 popupWidth`/`:149 contentPopupWidth`，消费 `ScopePopupMatchWidth`（`:140`），list 渲染 `:241`/popup 登记 `:1034`/`NodeOverlayRects` `:1065` 改用 popupWidth；单测 `tree_select_render_test.go:149 TestTreeSelectPopupMatchWidthScope`。官方 antd 6.5.1 中 `popupMatchSelectWidth` 仅 Select/AutoComplete/TreeSelect 存在（Cascader/DatePicker/TimePicker 无该属性，原「4 picker」系误记已校正）；`PopupContainer`/`TargetContainer` 保留声明差异 DIFF-002 | 3（Select/AutoComplete 已有 + TreeSelect 新接） | `scope.go:47 ScopePopupMatchWidth` | 接线 | C | ✅ 已收口 |
| C5-4 | CAPABILITY_ROADMAP 旧账校正 | 已改：Popconfirm 行「⬜ 未建」→「✔ 已建（OnConfirmAsync/IconWidget 源码 + 单测）」；A1 行更新 11 组件消费 + Icon/Theme 无 token 事实；A2 行更新 TreeSelect 已接 + 上游只有 3 组件有 popupMatchSelectWidth；A5 行更新 Form List 已接 + Tag/List 第三方 dnd-kit 声明 | 4 | — | 改台账 | D | ✅ 已收口 |
| C0-1 | AST 同构扫描补漏（C2 波次已并） | 已删 `menuContainsStr`/`treeContainsStr`/`timeDisabled`，调用改标准库 `slices.Contains`（`menu_render.go:234` 等、`tree_render.go:146` 等、`tree_select_render.go:271` 等、`tree_algo.go:151`、`time_columns.go:149`、`tree_virtual_test.go:115`）；`sliderLerp`/`tourLerp` 并入共享 `ui/kit/math_shared.go:16 lerp`（rendering/border_beam.go:311 lerp 跨包不可共享，保留）；`ui/kit/internal/util/util.go:47 contains` 包内私有保留 | 4+2→0 | `slices.Contains` / `ui/kit/math_shared.go:16 lerp` | 并 | A | ✅ 已收口 |
| C0-2 | AST 同构扫描补漏（C4 波次已并） | `advanceMotion` 5 处已并（`popup_control.go:104 advancePopupMotion`，C4 提交）；`Dispose` 5 处已并（`popup_control.go:137 disposeAnimatedPopup`：`drawer_state.go:69`、`modal_state.go:70`、`popover_state.go:100`、`tooltip_state.go:102`、`popconfirm_state.go:102`）；`syncMotionTicker` 5 处已并 `syncKitMotionTicker` | 3+2+2→0 | `popup_control.go` | 并 | A | ✅ 已收口 |
| C0-3 | AST 同构扫描判定保留（非冗余） | 接口实现类同体：`Outer` 40 份、`childWidget` 20 份、`childWidgets` 18 份、`Size` 15 份、`IsOpen` 14 份、`motionOn` 11 份、`scopeProps` 10 份（`scopeInputProps` 已共享，各 state 仅取字段样板）、`notifyChanged` 10 份；`ui/kit/element.go` 5 种 element 的 `rebuild`/`mount`/`update`；`prim.go` 薄转发函数 | 多 | — | 保留（Go 无继承/接口方法必需/单行取值器） | D | ✅ 已判定保留 |

## 9. 状态总表（开工后逐项更新）

| 波次 | 项数 | 状态 |
| --- | ---: | --- |
| C0 收敛台账 | 1 | ✅ 已做（AST 同构扫描完成，补漏入 §8 C0-1/C0-2/C0-3） |
| C1 小工具重复副本 | 4 组 | ✅ 已收口（C1-1..C1-4 全并/删，门禁全绿） |
| C2 文本测量样板 | 4 组 | ✅ 已收口（C2-1..C2-3 并到 measureKitText，C2-4 保留并注明；C0-1 contains/lerp 同片收口） |
| C3 Widget 测量 | 1 组 | ✅ 已收口（measureDetachedWidget 单点，popconfirm/tooltip/popover 三处接线） |
| C4 生命周期/焦点/scope 巡检 | 2 类 | ✅ 已收口（ticker 移除接 removeStateTicker、焦点注销接 unregisterFocusNode*、弹层动效/按键接 popup_control；scopeInputProps 已全接无余量） |
| C5 共享接线/台账校正 | 4 项 | ✅ 已收口（MatchWidth 接 TreeSelect + 4 条台账校正；Sortable/component-token 巡检结案） |
| 真窗全量回归（隔离环境） | rwgpu+gwgpu | ✅ 已跑（2026-12-17：两后端各 92 窗 build_fail=0/run_fail=0/skipped=17/pass=true；`/tmp/regression-conv-rwgpu.json`、`/tmp/regression-conv-gwgpu.json`） |

## 10. 新会话开工话术（可直接粘贴）

```text
按 docs/antd/COMPONENT_CONVERGENCE_PLAN.md 立项执行组件库冗余清理与收敛优化任务。
先读 AGENTS.md、docs/antd/README.md §1/§3、docs/antd/COMPONENT_CONVERGENCE_PLAN.md §1/§2/§3/§6/§9、docs/antd/COMPONENT_DEV_MODE.md §2.3.1/§2.3.2，
再按 §6 环境与基线命令跑现状门禁（git status/log、roundgate/dockey、全示例 build、headless regression），从 §9 第一个非 🟩 波次（C0/C1）开工，按 §8 台账逐项过收敛两问并落 file:line 证据。
遵循 AGENTS.md 自动开发执行契约：切片门禁绿即本地提交，只在不可逆/破坏、真实阻塞、产品取舍三类停下；纯结构收敛不改行为与公开 API；共享件改动跑全量回归，真窗车道仅 GPUI_REGRESSION_ISOLATED=1 隔离环境。
```
