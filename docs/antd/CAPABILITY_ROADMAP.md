# 能力前置 / 阻塞登记 + 解决路线（唯一真源）

> 地位：**能力前置 / 阻塞 / 解决路线的唯一真源**；本文件管「缺什么能力、卡在哪、怎么解、排序」；不管：组件状态（→PROGRESS）、历史（→HISTORY）、干法（→DEV_MODE）。
> 权威级：以本文为准。
> 更新触发：能力登记变化 / 能力补齐 / 排序调整。

> **2026-12-07 差异四类归一（初版）**：永久白名单 [DIFF_WHITELIST.md](./DIFF_WHITELIST.md)、可执行待办 [DIFF_BACKLOG.md](./DIFF_BACKLOG.md)、方法与辅助 [DIFF_TRIAGE.md](./DIFF_TRIAGE.md)。白名单不排开发；待办只收 C11-A/真实缺口。

> 由 PROGRESS 迁出并扩展（2026-11-25）。任何组件依赖未建/未接线能力在此登记；spec 标「待回填(依赖X)」、PROGRESS 行打 ⛔。按 2026-11-25「趋近零差异」口径：这些是**必须清零**的前置项，不得以挂账充当差异。

## 能力前置 / 阻塞登记（2026-11-25 起维护）

> 用途：任何组件依赖但尚未建成/未接线的能力集中登记；续做者按 DEV_MODE §2.5.E 处理（spec 标「待回填（依赖X）」、行打 ⛔，禁止示例层绕/摆假交互）。能力补齐后按对应组件 spec 回补并重认证。

| 能力 / 主题 | 影响范围 | 状态（含证据） | 验收判据 |
| --- | --- | --- | --- |
| 全局 ctx 接线（size / variant / disabled / locale 被组件消费） | ConfigProvider 端到端 + 各输入/展示组件 | 🟡 **（2026-12-17 源码校正）**：已接 ctx.Disabled/Size/Variant 的组件 = auto_complete/button/cascader/color_model/color_picker/date_picker/form/icon_card/input_number/input/mentions/select/tag/time_picker/tree_select/typography/upload（17）；**未接 ctx.Disabled 级联（带 Disabled prop 但只读 props.Disabled）= calendar/card/checkbox/dropdown/float_button/icon/menu/pagination/popconfirm/radio/rate/segmented/slider/steps/switch/table/tabs/transfer/tree（19）**，其中官方 antd 6.5.1 `DisabledContext` 消费方有 checkbox/radio/switch/slider/rate/tree/transfer/float-button/tag/upload/tree-select/cascader/date-picker/input/input-number/mentions/select/color-picker/button/form/upload（kit 侧 tag 已接，checkbox/radio/switch/slider/rate/tree/transfer/float-button 未接）；locale 已接 19 文件（app/color_picker/date_engine/date_picker_range/date_picker/empty/form/list/mentions/pagination/popconfirm/qrcode/select/table/time_picker_range/time_picker/transfer/upload），**未接 ctx.Locale 的组件 = calendar/modal/tour（自用 props.Locale/LocaleName 不回退 ctx）** | 每受影响组件 V9 四主题 + ConfigProvider 组合窗 |
| 自定义绘制/动效节点进「真窗快照合成」 | BorderBeam 及未来动效/装饰叠加类 | ✔ **已修（2026-11-29）**：根因=保留层包只记录「自身内容在子之前」+子层，包住子节点+子之后后置自定义绘制的节点（BorderBeam 光带）不进帧包→present/RetainedSnapshot 缺失。修=`rendering.OverlayPainter` 钩子（appendNodeInner 子层后追加 overlay picture 层，同 viewport 滚动条 overlay 范式）。BorderBeam G-17 光带 Δ=0.282–0.290%（修复前 0）、reduced-motion 隐藏、overlay 层头less 单测；全窗回归绿 | 已验收（BorderBeam 🟩） |
| 官方对账工具 domtruth / typegen / seqgen / officialcheck | 全库「与官方一致」的自动化对账 | 🟡 部分（2026-12-17 源码校正）：`officialcheck` 已覆盖 50 个组件/167 份四主题映射（`examples/kit/*/testdata/officialcheck_*.json`），`officialrect` 全组件 triage；`domtruth`/`typegen`/`seqgen` 三子命令在 `scripts/spectools/main.go` 不存在（未建），官方源数据可用：`__snapshots__` 366 份 `.snap`（`domtruth` 输入）、`scripts/browserbase/node_modules/antd/*.d.ts`（antd 6.5.1，`typegen` 输入）、官方 `__tests__` 121 份含 fireEvent（`seqgen` 输入）；CSS 值层/结构树层/全属性 strict 未补齐 | 补 domtruth/typegen/seqgen 三子命令 + CSS 值层/结构树层/坐标归一 rect 层 + 其余组件映射 |
| Typography 富子节点/容器（Paragraph children：strong/code/link 内联混排 + ul/blockquote/pre + Typography wrapper） | Typography（basic/table demo）；未来富文本组件 | ✔ **已建（2026-11-29）**：引擎 rich-text 逐 run 内联 chrome（TextRun.Bg/Pad/Radius/Border→paint+record 双路）+ strong 权重；组件 `Segments` 内联混排（strong/code/mark/keyboard/underline·delete/type）+ 块子节点 `TypographyList/Quote/CodeBlock`。真窗 mark 金底 colorRatio 0.2143 实证逐 run chrome 入帧；四主题+fp+officialcheck 0 红 0 unmatched；Typography 转 🟩 | 已验收（Typography 🟩） |
| boxShadow 多层 elevation（FloatButton / 浮层卡片） | FloatButton 等 elevation 面 | ✔ 已建（2026-11-30）：FloatButton 3 层 boxShadowSecondary 近似（DrawRoundRectShadow×3）；Card 已有 elevation；FloatButton 转 🟩 | 已验收 |
| FloatButton.Group 菜单/受控 open 绝对浮层 + hover 触发 | FloatButton.Group（menu/controlled） | ✔ 已建（2026-11-30）：open 子项 Stack+Positioned 出流（不撑布局，RenderStack 命中按偏移先于 bounds）；hover 触发 GestureBox OnState 出入开合；click/受控一致 | 已验收（FB-ct2 组高≈40 实证） |
| FloatButton.BackTop 可见性/滚动宿主 | FloatButton.BackTop | ✔ 已建（2026-11-30）：AddScrollHandler 订阅页滚，`FloatButtonBackTopVisible` 滚<visibilityHeight 隐藏；点击 ScrollToTop；FB-bt2 阈值 facts | 已验收 |
| Input 家族剩余（Search enterButton 附加按钮/compact 边框/loading spinner、跨组件 compact/tooltip demos、advance-count、addon/align） | Input 家族（search/compact/tooltip/advance-count/align/addon） | ✔ 已建(2026-11-29)：advance-count(片1)+Space.Compact 边框合并(片2)+Search enterButton 真按钮/按钮 loading(片3)+无按钮 loading 真 spinner 转圈(片4, reduced-motion 冻结)；align=跨组件组合展示窗(各控件窗覆盖，非 Input 单件 API) | 官方对应 demo 1:1 + 收工门 |
| InputNumber stringMode 高精度字符串 | InputNumber（API 无 demo） | ✔ 已建（2026-11-29）：`StringMode`/`ValueStr`/`OnChangeStr`，big.Rat 承载，步进/钳制/精度十进制无 float 漂移；真窗 0.1+0.2=0.3 实证 + 单测；InputNumber 转 🟩 | 已验收 |
| 浮层内容控件插槽（Popover content/title 的 ReactNode 等价 Widget 槽） | Popover（control/hover-with-click demo）；后续 Dropdown/Menu 自定义内容 | 🟡 部分（2026-12-17 源码校正）：触发区 `Child Widget` 已有、内容槽 `ContentWidget Widget` 已建（`ui/kit/popover_props.go:21`、`popover_render.go:203 popupContentWidget`、`popover_state.go:86 measureContent`）；**仅 `Title` 仍为 `string`（`popover_props.go:17`），官方 `title?: React.ReactNode | RenderFunction`（`popover/index.tsx:34`）的标题 Widget 槽未建** | 标题 Widget 槽 + 浮层内命中/关闭链路 + 受影响组件 V9 |
| Popconfirm 异步关闭/promise 与 ReactNode icon 槽 | Popconfirm（async/promise/icon 自定义组件 demo）；未来确认类浮层 | ✔ **已建（2026-12-16 台账校正）**：`OnConfirmAsync func() <-chan struct{}`（`ui/kit/popconfirm_props.go:46`、`ui/kit/popconfirm_render.go:315` 加载态/完成后关闭）+ `IconWidget Widget`（`ui/kit/popconfirm_props.go:24`、`ui/kit/popconfirm_render.go:106,143,224` 离树测量 + 槽渲染）+ 单测 `popconfirm_async_test.go`、`popconfirm_placement_test.go:72 TestPopconfirmContentIconWidgets` | 已实现（保留 🟩 行维护） |
| Select 能力余项（弹层绝对定位/flip、虚拟滚动、optgroup/custom render/hide-selected/label-in-value/token、搜索选项高亮/IME） | Select（big-data/placement/optgroup/custom-* 等 demo） | 🟡 大部分（2026-12-17 源码校正）：PopupHost 出流+flip/shift、虚拟滚动、optgroup、labelInValue/token、搜索输入/高亮、清除、placement 已实现；**剩余 `optionRender` 未建**（官方 `select/index.en-US.md:98` 有该属性 + 2 demo，kit `select_props.go` 无任何 Widget 槽；AutoComplete 已有同款 `OptionRender func(SelectOption, int) Widget` 可复用）；**`hideSelected` 不是官方属性**（antd 6.5.1 源码无此字段，`select/demo/hide-selected.tsx` 是宿主自行过滤 options，kit 已有 `TestSelectHideSelectedHostFiltered` 验证），原表述系旧账误记；`tagRender`/`labelRender`/`popupRender` 属 DIFF-005 平台声明差异；IME 宿主承载 | 官方对应 demo 1:1 + 受影响窗重认证 |
| AutoComplete 余项（富文本 label / optionRender / IME） | AutoComplete | ✔ 已收口（2026-11-27）：overlay flip（PopupHost 出流）+ 虚拟滚动 + onFocus/onBlur/onInputKeyDown/popupRender（Widget 插槽）已实现，四主题双车道+fp+officialcheck 全绿，转 🟩；余为已声明差异（DIFF-003 平台机制 / DIFF-004 富文本 Node label 文本+Extra 等价、optionRender 宿主插槽、dataSource 官方弃用 / DIFF-005 IME 宿主） | 官方读数 0 红/0 unmatched + 🟩 行维护；optionRender 若后续组件需要则随 Widget 插槽能力轮补 |
| 挂账真源（原 wave/href/RTL/异步/拖拽汇总已废止） | 多组件功能差异（分散 DIFF） | —（2026-12-07 废止汇总）：wave 已落地；不再维护全局挂账池，逐项以各组件 `spec.json` 的 differences/gaps 为唯一真源；href/RTL/拖拽/异步校验按组件 DIFF 各自跟踪 | 逐条 DIFF 清 + 受影响组件重认证 |
| Select 搜索输入（ShowSearch 真键入/过滤/方向键/IME） | Select（search 卡）、组合窗 | ✔ 已建（2026-12-07 校正）：ShowSearch 真键入/过滤/↑↓/Enter/active 高亮；IME 组字宿主承载 | 键入过滤真生效 + 方向键导航 + 空态联动（0 红/0 unmatched） |
| 静态方法宿主 message / modal / notification（G1/G2） | App、ConfigProvider.holderRender | ✔ 已建（2026-12-07 校正）：AppController.Message/Notification/Modal/Success/Info/Warning；holderRender 已接线 | 依赖就绪后回补 + 组合窗 |



### 2026-12-08 差异清零共享能力立项（7 项，执行计划见 [COMPONENT_DIFF_CLEAR_PLAN.md](./COMPONENT_DIFF_CLEAR_PLAN.md)）

> 状态真源在本表；工作包/顺序/复用边界见执行计划。均为「一次建设、多组件复用」，禁止组件内重复实现。

| 能力 | 影响范围 | 状态（含证据） | 验收判据 |
| --- | --- | --- | --- |
| A1 component-token（F6）覆盖框架 | button/badge/alert/table/descriptions/statistic/calendar/skeleton/timeline/image/icon/theme/avatar | ✔ **已接（2026-12-16 巡检）**：框架 `ui/theme/component_tokens.go`（ComponentTokenSet/WithComponentTokens/Lookup+Number/Color/String/Padding）+ 11 组件消费（Alert/Avatar/Badge/Button/Calendar/Descriptions/Image/Skeleton/Statistic/Table/Timeline，共 54 处调用）；官方 antd 6.5.1 `theme/interface/components.ts` ComponentTokenMap 无 Icon/Theme 条目（Icon 仅文档表、无 style token），故 icon/theme 无组件 token 可接 | 已巡检（组件级 token 单测 + ConfigProvider 组合窗由既有门禁覆盖） |
| A2 ConfigProvider 级联契约补齐 | ConfigProvider/Form/PopupHost/虚拟列表/target 容器 | 🟡 大部分（2026-12-17 源码校正）：Components token 下发、Virtual→Select/Tree/TreeSelect、PopupMatchWidth→Select/AutoComplete/TreeSelect（`tree_select_render.go:138`，单测 `TestTreeSelectPopupMatchWidthScope`）、PopupOverflow 全弹层、Form size/variant/disabled/validateMessages 级联已接；官方 antd 6.5.1 中 `popupMatchSelectWidth` 仅 Select/AutoComplete/TreeSelect 存在（Cascader/DatePicker/TimePicker 无该属性，原计划「4 picker」系误记）；**TargetContainer/PopupContainer 在 `config_provider.go:57-61` 仅透传写入 scope.Ctx，全仓零组件消费**（官方 `getPopupContainer/getTargetContainer` 属 DOM 挂载点，按 DIFF-002 平台声明差异保留）；**renderEmpty 只接了 Empty/List/Select 三处（`empty_widget.go:72`、`list_render.go:166`、`select_render.go:787`），官方 antd 消费方还有 table/tree-select/cascader/transfer/mentions（kit 侧这五组件仍用自拼空态文案，未读 ctx.RenderEmpty）** | provider 字段消费链单测 + 组合窗 + 全窗回归 |
| A3 统一 locale 语言包 | locale/calendar/config-provider/DateEngine/ColorPicker | 🟩 72 个官方 antd 语言包（`ui/kit/locale_data.json` go:embed，203 键/en）；Form.defaultValidateMessages 全表映射 `${label}`→`${name}`；DateEngine/ColorPicker 私有表改读统一表；单测覆盖全 tag+占位替换，locale 窗四主题审计/指纹绿 | 语言包表驱动单测 + locale 组合窗 |
| A4 响应式断点观察器 | layout/avatar/descriptions/pagination | 🟩 已收口：`responsive.go` Breakpoint/ScreenMap/ScreensOf/MatchScreen/MatchScreenInt/BreakpointBelow；`Window.Screens/Breakpoint` + 断点跨越单次重建（替代 media query）；Avatar SizeMap、Descriptions ColumnMap、Pagination responsive、Sider Breakpoint 消费 | 断点单测 + 窗口尺寸变化真窗断言 |
| A5 Sortable 拖拽内核 | tag/form list/list | ✔ **已接（2026-12-16 校正）**：`behavior.Sortable` 已接 Table（`table_state.go:50`）、Upload（`upload_kit_widget.go:45`）、Tree（`tree_render.go:43`）、Form List（`form_state.go:554`）；Tag `draggable` 与 List `drag-sorting*` 官方 demo 系 `@dnd-kit` 第三方组合（`examples/kit/tag/spec.json:1417`、`examples/kit/list/spec.json:514` demoCoverage 声明，不做组件 API），无组件层接线需求 | 已校正（既有拖拽单测覆盖） |
| A6 Popup align/pointAtCenter 共享扩展 | tooltip/popover/popconfirm | 🟩 已收口：`PopupArrowBoxPoint` 共享（对齐/点对齐，pointAtCenter 指向锚点中心）；Tooltip/Popover/Popconfirm 属性+paint 消费，单测+三组件四主题审计/指纹+全窗回归绿 | 四向 align/点对齐单测 + 三组件真窗 |
| A7 ImagePreviewOverlay 抽取 | image/upload | 🟩 已抽成 `ImagePreviewOverlay` 无状态共享壳，Image 已委托（几何/行为不变）；Upload 禁图纪律无位图通道，仅保留 OnPreview 回调 | Image/Upload 共用预览单测 + 真窗 |

### 2026-12-16 冗余清理与收敛优化立项（执行计划见 [COMPONENT_CONVERGENCE_PLAN.md](./COMPONENT_CONVERGENCE_PLAN.md)）

> 功能缺口清零后的维护期任务：删重复副本、并多入口、补齐共享 owner 接线与旧账校正；纯结构收敛不改行为与公开 API。本表能力缺口状态仍以本文件上表为准，收敛轮只按计划 §8 台账推进。

## 解决路线（标准方案 + 排序，2026-11-25）

> 口径：趋近零差异。以下为每个能力前置的标准做法（参照 Flutter/Skia/antd），落地前须先读对应上游源码核对（upstream-standard-verify），并走「缺口补齐/全局校准」单列轮 + 受影响组件 V9。

### P0 ① 全局 ctx 接线（size/variant/locale/disabled/dir… → 组件消费）
- 参照：antd context「prop ?? ConfigProvider ?? default」；Flutter `Theme.of/MediaQuery` + 显式 widget 参数覆盖。
- 步骤：kit 统一 resolver（EffectiveSize/Variant/Disabled/Locale）+ `LocaleText` 文案表；各组件 Build 套 resolver；去组件内硬编码文案。
- 验收：每组件 headless 事实/几何断言（provider 下生效）+ ConfigProvider 组合窗；每组件 V9 四主题。
- **进展（2026-11-25，第 2 批）**：Input / Select / InputNumber / AutoComplete / Mentions / Cascader / TreeSelect / DatePicker / TimePicker / ColorPicker 十控件经共享 `inputScope(ctx,size,variant,variantSet,disabled)`（`ui/kit/input_scope.go`）落地「显式 > ctx > 默认」；无 Provider 时 ctx 默认 medium/outlined/not-disabled = 组件默认，故为无回归 no-op。headless 断言 `input_family_scope_test.go`（9 控件 size 随 ctx + 显式 props 胜）。**第 3 批（2026-11-25）**：补 Input 子件 TextArea/Search/Password/OTP 接 ctx（Group 布局壳 N/A），同一 `input_family_scope_test.go` 增 `TestInputFamilySubWidgetsScope` 断言；input 组件 V9 四主题全绿。**第 4 批（2026-11-25）locale**：List/Transfer 空态与占位文案改走 `LocaleText(lang)`（lang=ctx.Locale，默认 zh 文案不变→fp Δ=0），补 `Transfer.itemUnit/itemsUnit` 表键；`TestLocaleCtx*` 断言；list/transfer V9 四主题全绿。**第 5 批（2026-11-25）size**：Button/Switch 经共享 `scopeSize(ctx,explicit)` 接 ctx.Size（显式>ctx>默认；Button 三档、Switch 仅 small/medium，ctx large→medium）；`TestButtonSwitchSizeScope` 断言；button/switch V9 四主题全绿。**第 6 批（2026-11-25）size**：RadioGroup button-style 的 `group.Size` 经 `scopeSize(ctx)` 接 ctx.Size（button 面高度三档；plain radio 圆点固定不受影响）；`TestRadioButtonSizeScope` 断言；radio V9 四主题全绿。尺寸档（Button/Switch/Radio）至此完整。**组合窗真窗实测（2026-11-25）**：config-provider 窗新增「消费者实测」卡，用真组件包 ConfigProvider 断言 size 几何档 / variant 底色 / locale 文案 / disabled 点击零变化，`--audit` 四主题全绿；顺带修真缺陷 Button 不消费 `ctx.Disabled`（buttonState.scopeProps 补 `p.Disabled||ctx.Disabled()`）。剩余见上表。

**AutoComplete 下拉能力（2026-11-25 第2步）**：一层分组 `options` 嵌套 + 行右侧 `Extra` + `onSearch` 动态供数 + `filterOption` + `notFoundContent` + `defaultActiveFirstOption` + `popupMatchSelectWidth` + ↑↓/Enter/Esc 键盘 + allowClear 已落 **AutoComplete 组件层**（真窗四主题绿）；certain/uncertain-category 官方卡已入窗。**Select 侧 optgroup/custom render 仍随上表「Select 能力余项」待回填**（AutoComplete 分组渲染为其首份实现，非 Select 副本）。

**Mentions 收口（2026-11-27）**：@ 触发建议 + 实时过滤 + 键盘 ↑↓/Enter 插入/Esc + 触发框聚焦 + 选后替换 token 已落组件层；补 filterOption/validateSearch/notFoundContent（Empty SIMPLE 面板）/loading（async 行）/onFocus·onBlur·onPopupScroll/静态 MentionsGetMentions；官方 4 卡（size/status/variant/async）进窗 + 官方 form demo 落组合验证窗（Form×Mentions，getMentions 校验）；余 DIFF-003 平台 / DIFF-006 autoSize / DIFF-007 prefix 数组 / DIFF-008 onResize / DIFF-009 loading 静态圆弧+async 资产。

**Cascader 运行期交互（2026-11-25）**：点击开合/展开列/选中 onChanged→SetState 重建已修复并真窗四主题验证（ca#4 点击后 rect 184×104 证弹层挂载）；官方读数 8 demo 生成（trigger 184×32/尺寸档对上）。余 →〔2026-12-07 校正：multiple/search/lazy 已实现（`cascader_render.go` Multiple/ShowSearch/LoadData）；剩余 placement/custom-render/style-class。〕

**TreeSelect 运行期交互（2026-11-25）**：点击开合/展开 switcher/勾选/单选关闭 onChanged→SetState 重建已修复并真窗四主题验证；官方读数 9 demo 生成（trigger 32 对上）。余 →〔2026-12-07 校正：showSearch/lazy/虚拟滚动/出流 flip 已实现；剩余 maxCount/placement/custom-render/style-class。〕

**DatePicker 运行期交互（2026-11-25）**：开合/选日期 onChanged→SetState 重建已修复并真窗四主题验证（B-dp1 加几何证明面板挂载）；官方读数 9 demo 生成（trigger 32 对上）。余 →〔2026-12-07 校正：RangePicker/showTime/presets/multiple/mode/月份导航/locale 已实现；剩余 web-only/CSS 声明差异。〕

**TimePicker 运行期交互（2026-11-25）**：开合 onChanged→SetState 重建已修复并真窗四主题验证（B-tp1 加几何证明面板挂载）；官方读数 8 demo 生成（trigger 32/40 对上）。余 →〔2026-12-07 校正：Range/disabledTime/changeOnScroll/order/locale 已实现；剩余 web-only/CSS 声明差异。〕

**ColorPicker 收口（2026-11-28）**：渐变 stop 编辑器（点条新增/拖手柄/拖出删除）+ 面板 operation（mode Segmented 单色/渐变 + 清除）+ 颜色文本输入（HEX/RGB/HSB/alpha，键入/步进/失焦提交）+ format 点击循环 + RTL 镜像 + onChangeComplete；官方读数四主题 0 红；余 取色器吸管（平台）/Color 方法表/web 专属/面板绘制近似为声明差异。

**Upload 收口（2026-11-28）**：9 官方卡 + 11 夹具；几何按主题分档对齐官方 6.5.1 DOM（按钮 32/28、行距 30/24、照片墙 102/89.25、拖拽区外高 187.14/146.33）；locale zh/en（ResolveUploadLocale）+ RTL 镜像 + 悬停动作；四主题双车道+fp+RTL 车道全绿；officialcheck 四主题各 12 行 0 红 0 unmatched。余声明差异：禁图预览/缩略（仅 OnPreview 回调）、web 宿主事件（拖入/Paste 注入）、拖拽排序/裁剪/OSS 直传、locale 仅 zh/en。

**Tooltip 收口（2026-11-28）**：非数据录入弹层首个迁 F4 PopupHost——12 向 placement + 视口 flip/shift（右缘水平翻转、贴底竖直翻转真窗断言）；箭头 16×16 菱形、气泡距触发区 12、悬停 enter/leave 延时走窗口 ticker；读数管线补「悬停开弹层」通道（bundle 卡内 getPopupContainer + motion:false、read_demo `--hover`、styletruth `--hover`、officialcheck computed-style 层），四主题官方读数各 12 行 0 红 0 unmatched。Popover/Popconfirm/Dropdown/Menu 仍在 in-tree 叠层，按同一模板逐件迁。

**Popover 收口（2026-11-28）**：复用 Tooltip 的 F4 PopupHost 出流模板（12 向 + flip/shift），气泡尺寸只算自身；普通/线框两套官方内距（innerPadding 12；线框标题 5/4×16、内容 12×16，compact 4/3×8、8×8、标题底 1px 分隔线）；箭头 16×16、间距 12、enter/leave delay 托管；四主题 officialcheck 各 18 行 0 红 0 unmatched。余声明差异：align/pointAtCenter、web 专属、classNames、动效/locale、内容控件插槽（已登记上表）。

**Popconfirm 收口（2026-11-28）**：复用 PopupHost 出流模板（12 向 + flip/shift）；几何按官方读数（容器 12/8、图标块 22/16×22/20、描述距 4、消息距 8/4、按钮 24/21 圆角 4 内边距 7/间距 8/4、箭头 16 距 12）；气泡内容 GestureBox 路由确认/取消命中，外点关闭；locale 默认文案（确定/取消）。四主题 officialcheck 各 16 行 0 红 0 unmatched。余声明差异：align/pointAtCenter、web 专属、classNames、动效/locale、异步关闭+内容控件（已登记上表）。

**Dropdown 收口（2026-11-28）**：菜单迁 PopupHost 出流（12 向 + flip/shift，**菜单偏移 4**，min-width=触发区宽）；菜单/项几何按官方读数（padding 4/radius 8；项高 32/28、纵内距 5/4、横 12、圆角 4；图标 14/12+间距 8/4；箭头 16）；图标实绘、危险/禁用项、菜单项命中与外点关闭真窗通过；hover 延时 0.15/0.1 托管，**指针移入菜单保持打开**（`PopupEntry.OnHoverInside` + 窗口 PointerMove 通知）。四主题 officialcheck 各 13 行 0 红 0 unmatched。余声明差异：子菜单/extra（依赖 Menu）、web 专属/contextMenu、classNames、动效/locale。

**Menu 收口（2026-11-28）**：三模式几何按官方读数重排（顶部导航 46/40.25、内嵌 40/35 + 缩进 24（组标题 8+24×depth、组内 48）+ 组标题 38/28、垂直 40/35）；**子菜单浮层迁 PopupHost**（顶部下开/垂直右开，朝向侧 padding 8/4、内层圆角 8、组标题 38/28、条目 40/35/外距 4/左内距 28/24/圆角 4、间隙 0），指针移入浮层保持；图标实绘、选中/组标题配色按 token。四主题 officialcheck 各 24 行 0 红 0 unmatched。余声明差异：水平 overflow/折叠（hover 收纳 + inlineCollapsed）、web 专属、classNames、动效/locale、item 渲染面（extra/href，已登记上表）。

### P0 ★ F4 数据录入弹层 overlay-portal 能力（弹层 flip/placement/视口自适应）

> 2026-11-25 调研结论：**基础已备、缺采用**——不是从零造 F4。

- **现状（已具备）**：`ui/overlay` 有完整 placement/flip（`Placement`/`Resolve`+`FlipPlacement`，`ResolveOptions{Flip,Shift,ViewportW/H,Gap}` 默认开 flip+shift）+ `Entry`（携带 Child RenderObject、X/Y/W/H 命中）+ `State`（`Insert/Remove`、`HitTestStack` overlay-first、`Paint` 由 embedder 在 `walkPresentTree` 里 `ov.Paint(pc)` 绘制出流）+ `FocusLock`；`behavior.OverlayTrigger` 封装 open/outside/Esc。
- **真实架构（2026-11-25 复核修正）**：kit 现有弹层（Tooltip/Popover/Popconfirm/Dropdown/Menu）**并非**走 `overlay.State` 出流 band，而是 in-tree 的 `renderWithChildren` 叠层（`kit/element.go:475/482/559`，AbsoluteBox 在组件自身 render tree 内绝对定位）；**Modal/Drawer 走的是专门的「全窗宿主」`ModalHost`（`ui/kit/modal_host_*.go`，页面根渲染 `ViewportW/H` 全窗 paint）**。即 kit 层没有"通用弹层宿主"给下拉复用；`overlay.State` band 目前基本未被 kit 组件使用。**2026-11-28 补**：Modal 的 Esc 拦截经共享件 `Window.AddKeyHandler`（顶层优先、true 吞掉、之后才到 OnKey 观察者）落地，Drawer 可直接复用同一条按键拦截通道。
- **缺口**：数据录入弹层（Select/AutoComplete/Mentions/Cascader/TreeSelect/DatePicker/TimePicker/ColorPicker）在组件内部 in-flow AbsoluteBox（弹层恒贴下方、撑高组件、被父裁剪、无 flip/placement）。
- **标准做法（对齐 Flutter OverlayEntry / antd rc-trigger）**：两条路二选一——
  - **(A) 通用弹层宿主（对齐 ModalHost 范式，推荐)**：建一个窗口级 `PopupHost`（页面根、全窗），每个打开的下拉把弹层 RenderObject 交给 host，host 用 `overlay.Resolve(triggerWindowRect, ow, oh, Placement, {ViewportW/H,Gap,Flip,Shift})` 定位并出流绘制；组件 `Size()` 只算 trigger；命中/外点/Esc 走 host。与 Modal/Drawer 同构，复用其全窗宿主经验。
  - **(B) 采用 `overlay.State` band**：把弹层作为 `overlay.Entry.Child` Insert，embedder 已会 `ov.Paint`；但 kit 目前无先例、且需打通组件→State 句柄。
  1. 触发器 window-space rect 取 `TrackedRect`；视口尺寸由 Window/Host 查询。
  2. hit-test/outside/Esc 走 overlay-first `HitTestStack` + `OverlayTrigger`；关闭/重建 Remove entry、内容变 NeedsPaint。
- **必改的测试基建（关键约束）**：audit `specprobe` 目前只读主 root 的 `kit.TrackedRects(root)`（`uitest/run.go:126/220/301/387`）——出流弹层元素不在主 root，**必须让 audit 同时扫描弹层宿主/overlay band 的子树**（新增 rect 收集通道），否则所有弹层元素断言看不到=全假红。
- **影响面/门禁**：触基座（overlay 使用面）+ 8 个组件 + uitest → **全示例 build + 全窗回归（仅隔离环境）+ 受影响组件 V9 重认证（含已绿 Tooltip/Popover/Dropdown/Menu/Modal/Drawer/Message 共用面）+ fp 全量重基线**。
- **风险**：出流裁剪/命中/滚动跟随（弹层需随触发框滚动重定位）/多弹层 z 序/审计改造，跨面大。**须独立能力轮 + 分组件迁移（先 1 个代表件 Select）+ 每步回归**，禁止在一个尾巴批次里一把梭。
- **验收**：每组件弹层 flip 真窗断言（底部空间不足→翻到触发上方，相对 Y<0）+ 视口内不裁剪 + outside/Esc 关 + 官方 placement/flip demo 读数对账。
- **进展（2026-11-26 第 1 步 foundation + 第 2 步基座 + 第 3 步首个组件）**：`kit.PopupHost`（全窗 in-tree 宿主，多子 renderWithChildren + `overlay.Resolve` placement/flip/shift）+ `kit.PopupEntry` + `kit.ResolvePopupPlacement` + `rendering.AbsoluteBox.Passthrough` + `kit.PopupRegistry`（`Window.Popups()`）已建并单测；**AutoComplete 已迁出流**（页根 `Stack(doc.Page, PopupHost)`，触发框 paint 回填绝对锚点，开/关/过滤事件里 `Set/Clear` 登记弹层，`Size()` 只算 trigger；B-ac1 断言 `popup_count==1`/`popup.h==96` 证弹层真登记出流；四主题 headless/真窗 failed=0、fp Δ=0、全回归 87 窗 0 失败）= 首个 F4 出流弹层组件样板。**已迁 6/8**：AutoComplete + TimePicker + DatePicker + ColorPicker + Cascader + TreeSelect（面板出流可翻转，`popup_count`/`popup.h` 真窗断言）；Cascader/TreeSelect 弹层出流后 P-INK 由「弹层文字色」重校为「触发框 colorBorder」（V9）。**剩余（下一步）**：Mentions/Select 照模板迁移 + 滚动跟随重定位 + 多弹层 z 序 + 其余 placement 方向（当前 Bottom+竖直 flip）。**纠错（2026-11-26）**：真窗断言暴露弹层假绿（锚点滚动错位/无外点关/审计 CloseOverlays no-op/default-open 不渲染），已在 AutoComplete + TimePicker + DatePicker + ColorPicker + Cascader + TreeSelect 全部修全（6/6）——布局后锚点捕获（AbsRenderRect）+ 外点关闭（window.dismissOutsidePopups）+ 每用例清残留（DismissAllPopups）+ 弹层 TrackedRect 审计定位 + 真窗几何 `below+size+in_view` 断言；Cascader/TreeSelect default-open 静态开卡改关闭（出流只在交互时登记）。flip-above 真窗 above 断言已补（AutoComplete 滚动贴底→弹层翻上方+in_view）。**Mentions 也已迁出流**（第 7 个数据录入弹层，B-men1 真窗几何 below+in_view）。 **Tooltip/Popover/Popconfirm/Dropdown/Menu 已迁出流（2026-11-28）**：12 向 placement + flip/shift（Dropdown 偏移 4、Menu 下开/右开间隙 0）+ 箭头/延时/气泡内命中 + 指针移入弹层保持，四主题读数 0 红。F4 弹层族（非数据录入）迁移完成；数据录入族剩 Select/Mentions（另列）。〔2026-12-07 校正：Select/Mentions 已迁出流，F4 数据录入族全完成。〕

### P1 ③ 官方对账工具（domtruth/typegen/seqgen + 每轮 officialcheck）
- 现状：`ingest/specgen/validate/coverage/styletruth/browserbase` 已有；domtruth/typegen/seqgen 未建。**2026-11-26 落地 `officialrect`（全组件 triage：尺寸 h/间距硬判 + 宽度 info）与 `officialcheck` v2（anchor 直比 + dx 间距 + text 精确选择）：33 组件 triage、10 组件 37 条检查 0 红；triage 候选 8 条待定性。〔2026-12-07 校正：officialcheck 映射已覆盖 50 组件/167 份四主题文件；officialrect 全组件 triage；domtruth/typegen/seqgen 仍缺。〕**
- 步骤：① domtruth：官方 `__snapshots__`→结构断言；② typegen：`.d.ts`→Props 核对；③ seqgen：官方 tests→when[]；④ 新门 `officialcheck`：styletruth(computed/token)+browserbase(rect)+domtruth(struct) 与我方 Resolve/TrackedRects/节点树逐条 diff。
- 验收：每个 🟩 组件 officialcheck 0 红；每轮/大改基线强制跑。
- 过渡（officialcheck CSS/struct 层未补齐前）：按 [COMPONENT_1TO1_VERIFY.md](./COMPONENT_1TO1_VERIFY.md) 模板逐组件跑 `styletruth`/`browserbase`，结果 **0 红/0 unmatched** 才算收工；未跑的 🟩 按 PROGRESS 口径提示计「待复核」。**已落地**：`spectools officialcheck` v0（rect 尺寸层）——读 `official_dom_<theme>.json` + 每组件 `officialcheck_<theme>.json` 映射，逐条比对官方 rect 尺寸 vs 我方声明值，出 checked/matched/unmatched/red/ok 判定（AutoComplete 首目标 0 红）。

### P1 ★ 正确性机器门（L0–L3 + 组合；2026-11-26 立项）

- 问题：窗上显示正确 = 外观/组合/交互每个细节都正确；用例只覆盖已知点。已实证四类错（黑底/无字模/键入不重画/占位双画）都没有门能抓。
- 方案（详规见 [CORRECTNESS_GATES.md](./CORRECTNESS_GATES.md)）：L0 绘制归属（单一所有者/双画/覆盖）｜L1 布局与可见性不变式｜L2 官方真值全属性对账｜L3 交互末端与状态法则 + 组合矩阵。
- 现状：**L1 v0 已接**——真窗 `--audit` 自动跑 `uitest.ScanVisual`（text-invisible / rect-zero，报告 JSON `lint` 段，覆盖率计数）；`GPUI_LINT_STRICT=1` 可按组件开阻断。首扫清单与逐组件清账见 PROGRESS「正确性机器门」。
- 阶段：A 本轮（v0 + 首扫 + 计划入册）→ B 绘制归属 + 布局守恒 → C officialcheck 全属性 → D 状态法则 + 组合矩阵 → E 全组件 strict。**D 起步（2026-11-27）**：组合验证窗 `examples/kit/composition/` v0——20 输入同屏/焦点保值/弹层互斥与外点不吞/双弹层锚定；未覆盖项列扩展队列（真源 §2）。

### P1 ✔ 组件 auto-height 缺陷（Alert / Timeline，2026-11-26 已修复）

- 证据：去掉示例层兜高（`SizedBox(w,h)` 手算高度）后暴露真实塌陷——Alert（无描述）根高 **16**（官方文字行 25.14）、Timeline 根高 **44**（官方 192）。此前被示例硬编码高度长期掩盖（同 Button 方形兜底类）。
- 影响：两组件"块级 auto 高度"语义不成立；示例不敢用 auto。
- 步骤：最小复现（去掉兜高即现）→ 对齐 Flutter/antd：根容器高度=内容（文本行高来自 token、padding 计入）→ 修后把对应示例改为只定宽 → V9 四主题 + fp 重基线 + officialrect triage 归零。
- 验收：Alert/Timeline officialrect 高度差归零；示例不再手算高度；全窗回归绿。
- **结果（2026-11-26）**：根因两层——`RenderFlex` flex 子项无交叉轴预测量（交叉=0）；Alert 边框不占尺寸、Timeline 未用官方行距。已修：flex 预测量 + `RenderBox.MinContentH` + Alert 边框 + Timeline minHeight 48。实测 40/97.14/192=官方；officialcheck 映射 0 红；示例只定宽；V9 四主题+fp 重基线+全窗回归绿。残留：Timeline v6 head-span 内部结构未追平（外高已对齐）。

### P2 ② 动效/自定义绘制节点真窗快照（引擎）✔ 已修（2026-11-29）
- 证据：BorderBeam 该节点实测快照不含其绘制（红填充 ratio=0；动效 Δ=0）。
- 参照：Flutter `RenderProxyBox/RenderCustomPaint` + `RenderRepaintBoundary.toImage()`（快照须含节点自身绘制）。
- 步骤：隔离环境最小复现 → 读 layer_build/present/snapshot 管线定位（录制回放是否漏 live/custom paint）→ 对齐 Flutter 让动效/叠加节点进快照（Volatile 也进，或补 toImage 等价）。
- 影响/门禁：core → 全窗回归（隔离环境）；验收：BorderBeam G-17 可判 + reduced-motion 隐藏 + fp 冻结；28 窗 fp 不回归。
- **结果（2026-11-29）**：根因=保留层包只表达「自身内容（子之前）+子层」，`RenderBorderBeam` 的「子之后后置自定义绘制（光带）」无层可落→帧包缺失（headless 单测证实 overlay 修复后多一张 picture 层且 ops>0）。修复=引擎 `rendering.OverlayPainter` 接口 + `addOverlayPicture`（appendNodeInner 子层后追加 overlay picture，同 viewport 滚动条 overlay 范式）；`RenderBorderBeam.OverlayPaint()` 暴露光带、reduced-motion 返 nil。实测 G-17 Δ=0.282–0.290%（修复前 0）、reduced-motion 隐藏、16 窗 fp 不回归（引擎改动仅作用于 OverlayPainter 节点=BorderBeam）。BorderBeam 转 🟩。

### P3 ④ 功能挂账（逐能力一轮）
- wave ✔ 已落地（2026-12-07：Button/Checkbox/Radio/Switch 复用 wavePaint）。
- href：桌面无 `<a>` → 宿主打开 URL 回调（平台映射）。
- RTL：Flutter Directionality/TextDirection → 扩到全部布局/绘制 + 文本 bidi。
- 异步校验 ✔ 已落地（Form AsyncValidator + validating 态，2026-12-07 校正）。
- 拖拽：Flutter Draggable/DragTarget → `ui/rendering` 拖放原语（Table 独立 pan 先例）。
- 静态方法 ✔ 已落地（2026-12-07：AppController.Message/Notification/Modal/Success/Info/Warning）。
- 每条：单能力轮 + Flutter 源码核对 + 影响面 + 受影响组件 V9 + 组合/真窗验收，清对应 DIFF。

### C11-A 功能化（伴随上述，缩小 differences）
- 参照 GLOSSARY §4：classNames/styles→类型化样式面、ReactNode→Widget 插槽、tabIndex→focusable、剪贴板 MIME→clipboard 类型、getPopupContainer→浮层挂载、aria→a11y 面。
- 判据：去掉该 API 用户能否感知差异；Flutter 对应物是什么。答不出→C11-B 保留平台 diff。
- 影响：跨组件大改（typed styles/插槽面）→ 全局校准单列轮 + 每组件 V9。
