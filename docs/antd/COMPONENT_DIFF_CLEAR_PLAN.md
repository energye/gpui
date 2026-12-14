# 组件差异清零开发计划（立项）

> 地位：**差异清零工作包/顺序/复用边界唯一执行计划**；本文件管“剩余差异怎么分批做、先后顺序、禁止重复造什么”；不管能力定义（→[CAPABILITY_ROADMAP.md](./CAPABILITY_ROADMAP.md)）、差异分类方法（→[DIFF_TRIAGE.md](./DIFF_TRIAGE.md)）、组件状态（→[PROGRESS.md](./PROGRESS.md)）。
> 权威级：执行计划以本文为准；能力缺口定义/状态以 CAPABILITY_ROADMAP 为准；逐条差异原始清单以 [DIFF_BACKLOG.md](./DIFF_BACKLOG.md) 为准（本文件负责去重/去账后的执行分层）。
> 更新触发：每批开工/收工、共享能力状态变化、去账清单变化时同步。

## 1. 立项背景与基线（2026-12-08）

- 组件状态：74/74 交付行 `🟩`（自洽绿）；`动效/过渡` 类待办已清零。
- 差异台账：193 条（C11-A 32 + 真实缺口 161）。
- 源码逐条复核（65 组件，字段定义 + 渲染/状态消费链，不采信文档标注）结果：
  - **假账/误分类 22 条**：18 条源码已完整实现、4 条属 C11-B/平台；
  - **真实未完成 171 条**：104 条完全未实现 + 67 条部分实现；
  - 171 条中大量是同一共享能力的重复表述或已有能力的接线，不能按行逐个新写。
- 本计划的目标：把 171 条收敛为「7 个共享能力 + 组件专属 API + 接线复用 + 去账/非能力项」四层，按顺序清零，避免重复实现。

## 2. 判定与反冗余红线

1. **字段存在不等于实现**：必须有渲染/状态消费链；只有字段、注释或 spec 标注 = 未实现。
2. **示例层绕不算组件实现**：能力必须在组件层（`ui/kit/<comp>/` 或共享层）落地。
3. **先查 owner 再动手**：新代码前必须搜索共享层是否已有同类能力；已有就只做接线或扩展 owner，禁止组件内复制第二套。
4. **共享能力只建一次**：同一能力被 ≥2 个组件消费时，必须落到共享层（`ui/kit/internal/*`、`ui/rendering`、`ui/theme`、`ui/overlay`、`ui/kit` 共享件），组件只声明参数/接数据。
5. **完成后同步去账**：实现落地后同步删 `DIFF_BACKLOG` 行、删 `spec.differences` 对应条目、更新 `API_LEDGER` 与 `PROGRESS` 证据。

## 3. 工作包 A：共享能力一次建设（7 项，P0 先行）

状态真源：[CAPABILITY_ROADMAP.md](./CAPABILITY_ROADMAP.md)「2026-12-08 差异清零共享能力立项」；本表只列执行范围。

| ID | 共享能力 | 缺口（源码事实） | 复用消费者（台账行） | 建设落点 | 验收 |
| --- | --- | --- | --- | --- | --- |
| A1 | component-token（F6）覆盖框架 | `ui/theme/tokens.go:65-71` 仅全局 Tokens；`config_provider_props.go:22-24` 只收整包 Tokens，无 `components:{...}` | button、badge、alert、table、descriptions、statistic、calendar、skeleton、timeline、image、icon、theme、avatar 等约 14 行 | **🟩 已完成（2026-12-10）：`theme.ComponentTokenSet` + ConfigProvider `Components` + 数字/颜色/padding helper；Button pilot + Alert/Calendar/Descriptions/Skeleton/Statistic/Table/Timeline/Image/Avatar/Badge 已接入** | 框架单测 + Button token 单测；其余组件接入后补四主题门禁 |
| A2 | ConfigProvider 级联契约补齐 | `config_provider.go:31-69` 已注入 scope；`PopupMatchWidth/PopupOverflow/Virtual/RenderEmpty/HolderRender 已消费；PopupContainer/TargetContainer 平台 DOM 挂载；Warning 平台；AutoInsertSpace 已接（2026-12-10） | config-provider DIFF-004/005/009、form DIFF-010；affix/BackTop target、PopupHost 容器消费者 | `ui/kit/config_provider*.go` + `internal/scope` + `popup_host`/表单/虚拟列表接线 | provider 各字段有消费链单测；ConfigProvider 组合窗；全窗回归（共享层） |
| A3 | 统一 locale 语言包 ✅收口 2026-12-08 | `locale.go:26-125` 仅 zh/en 扁平表；DateEngine/ColorPicker 私有文案表 | locale DIFF-001/002、calendar DIFF-003、config-provider locale 部分 | `ui/kit/locale.go` + DateEngine/ColorPicker 私有表并入；支持注册表/深合并；官方 72 语言包 go:embed（`locale_data.json`） | 语言包表驱动单测 + locale 组合窗 + 四主题 |
| A4 | 响应式断点观察器 ✅收口 2026-12-08 | 仅 `grid_props.go:31-66` 断点表；`internal/util/util.go:11-14` 注明 responsiveObserver 未移植；Layout/Masonry/Steps/Table 各自 ad hoc | layout DIFF-001、avatar DIFF-007、descriptions DIFF-004、pagination DIFF-003（responsive） | `ui/kit/responsive.go` 统一断点/ScreenMap/MatchScreen + `Window.Screens/Breakpoint` + 断点跨越重建；Avatar/Descriptions/Pagination/Sider 消费 | 断点单测 + 组件断点档真窗 |
| A5 | Sortable 拖拽内核 🟩 完成 2026-12-10 | 只有拖拽回调 `interactive_region.go:64-77`；Table/Upload/Tree 各写一份重排逻辑 | tag draggable、form DIFF-012、list DIFF-002 | `behavior.Sortable` 索引内核 + `SortableMove`；Table 行/列、Upload、Tree 已收敛；Form.List 已接线并有拖拽示例；Tag/List 官方 demo 用 @dnd-kit 第三方，归非组件组合（2026-12-10 去账） | 拖拽单测 + 三组件真窗交互用例 |
| A6 | Popup align / pointAtCenter 共享扩展 | `overlay/placement.go:43-61,211-313` 已算箭头；`popup_chrome.go:23-81` 固定重算，Tooltip/Popover/Popconfirm 丢弃 Resolved 箭头 | tooltip DIFF-001、popover DIFF-001、popconfirm DIFF-001（3 行同义） | **🟩 已在 `PopupArrowBoxPoint` 统一实现 pointAtCenter，Tooltip/Popover/Popconfirm 加 typed 字段并消费；align 归 DIFF-002 web 面** | 单测 `TestPopupArrowPointAtCenter` + Tooltip TT-a4 真窗 |
| A7 | ImagePreviewOverlay 抽取 ✅收口 2026-12-08 | `image_widget.go:25-26,193-357` 已有完整预览；Upload 只有 `onPreview` 回调 | Upload 预览组合（原 upload DIFF-001 已归非组件演示，预览壳复用） | `ImagePreviewOverlay` 无状态共享壳已抽出并由 Image 委托；Upload 禁图纪律无位图通道，只保留 OnPreview 回调 | Image 预览共用单测 + 真窗 |

## 4. 工作包 B：组件专属 API 缺口（真缺，组件内实现）

### B1 大组件专属（约 18 项）

| 组件 | 必须新写的组件专属能力 | 可复用 owner（禁止重写） |
| --- | --- | --- |
| Button | Group（紧凑组）、loading delay、主按钮 linear-gradient typed 面 | SpaceCompact、ticker、`render.FillLinearGradient` |
| Table | 分页多位置、筛选/排序进阶（filterMode/filterSearch/filterOnClose/filterDropdownProps/showSorterTooltip）、typed scrollTo/onScroll | Pagination、PopupHost、Tree/tree_algo、ScrollView |
| Descriptions | 响应式列数 + span=filled/ScreenSize、item.labelStyle | Grid 断点、Flex 权重 |
| Radio | 纵向/block 布局、相邻边框 -1px 折叠、选项级 onChange/required | SpaceCompact、Flex、Badge |
| Calendar | 键盘/焦点导航 | FocusNode/FocusManager |
| Timeline | horizontal orientation/titleSpan、per-item placement/variant | Flex |
| Form | fields 受控、Item 级 preserve、scrollToFirstError/scrollToField、Form.List 拖拽 | 值仓、Window.ScrollToRect、Sortable |
| Statistic | Timer countup 启动路径（countdown 已有） | 既有 statistic ticker |

### B2 小组件专属（按组件）

- Alert：custom title Widget 槽（Action 已有 Widget）✅ 2026-12-08
- Checkbox：children Widget 组合槽、Group children + Grid span 布局 ✅ 2026-12-08
- Collapse：custom expandIcon ✅ 2026-12-08
- List：renderItem typed 槽、pagination/虚拟滚动/响应式 ✅ 2026-12-08
- Menu：item Widget/Extra 渲染槽 ✅ 2026-12-08
- Steps：iconRender ✅ 2026-12-08
- Drawer：多级/resizable ✅ 2026-12-09（push 位移 + 内缘拖拽手柄/maxSize/回调；DIFF-001 清）
- Dropdown：子菜单/嵌套/额外节点 ✅ 2026-12-09（一级子菜单 + extra 文本）
- Tabs：editable-card 增删 ✅ 2026-12-10（加号/关闭热点 + OnEdit + closeIcon/removeIcon/addIcon/hideAdd）；overflow/placement/自定义 bar ✅ 2026-12-10（more 折叠 + left/right + renderTabBar/tabBarExtraContent；余 DIFF-004 C11 平台面）
- Upload：裁剪、OSS 直传（业务接入）✅ 2026-12-10 去账（官方 demo 用 antd-img-crop / ali-oss 第三方与业务组合，不做组件 API）
- Watermark：onRemove、zIndex ✅ 2026-12-10（zIndex 负值下沉已接；onRemove/MutationObserver 归平台 C11）
- Input：OTP 函数分隔符/裁剪 ✅ 2026-12-09（SeparatorRender/SeparatorWidget + 粘贴/初始值 rune 裁剪；DIFF-007 清）
- InputNumber：bordered/classNames、formatter info 参数 🟡 2026-12-09（bordered/formatter info 已接；classNames C11 余）
- Layout：responsive breakpoint、custom trigger/zero-width ✅ 2026-12-09（响应式沿 A4；TriggerWidget/零宽浮动 trigger 已接；DIFF-003 清，classNames C11 余）
- Masonry：fresh 尺寸监听/自动高度测量 ✅ 2026-12-09（Height=0 自动测高 + Fresh Build 重测；DIFF-002 清）
- Mentions：autoSize、prefix 数组 ✅ 2026-12-09（AutoSize/MinRows/MaxRows + Prefixes string[]；DIFF-006/007 清）
- Pagination：classNames/itemRender/responsive ✅ 2026-12-09（itemRender Widget 槽；responsive A4；classNames C11 收窄）
- Slider：tooltip 平台面 typed 配置 ✅ 2026-12-09（autoAdjustOverflow 已接；getPopupContainer 平台差异）
- Switch：按压 inner 文字微移 ✅ 2026-12-10（默认 4 / small 2，活动行按压位移）
- Spin：custom indicator、包裹内容 child ✅ 2026-12-09（Indicator/Children 已接；fullscreen 近似保留）
- Splitter：collapsible、draggerIcon/doubleClick ✅ 2026-12-09（两侧折叠/恢复、Widget 图标、300ms 双击）
- Transfer：tree-transfer 组合（复用 Tree）、onScroll、selectionsIcon ✅ 2026-12-09（PanelRender+Tree 示例、OnScroll、SelectionsIcon）
- Progress：percentPosition/gapPlacement ✅ 2026-12-09（line 数值位置 + dashboard 缺口位置）
- ColorPicker：format 选择器下拉 ✅ 2026-12-09（面板内 HEX/HSB/RGB 下拉 + OnFormatChange）
- Rate：tooltips 浮层（复用 PopupHost）✅ 2026-12-09（每星 Tooltips 文本经 PopupHost 出流）
- Popover/Popconfirm/Tooltip：content/icon Widget 槽与 align（align 归 A6）✅ 2026-12-09（Popover ContentWidget、Popconfirm Content/Icon、Tooltip Content/Icon 已接；align 归 A6 完成）
- qr-code：Popover 为 demo 组合，不要做组件 API

## 5. 工作包 C：已有能力直接复用/接线（禁止新造）

| 已有能力 | owner | 消费项 |
| --- | --- | --- |
| RTL 镜像 | `internal/behavior/direction.go:20,24,33`；`behavior.go:160-171` | 13 条 RTL：只做组件采用；本地 `rtl()` 并回共享；手绘坐标用 `MirrorX` |
| Skeleton | `skeleton_state.go:14,33-46` | Card/Statistic loading 4 行：用 Skeleton 填充分支 |
| Tabs | `tabs_state.go:16`；`tabs_render.go:71-73,237-289` | Card tabs 2 行：Tabs 补 OnEdit/HideAdd，Card 只做薄适配 |
| Pagination | `pagination_props.go:36` `Align`；Table 已用 Pagination | Table/List 分页位置透传 |
| Tree | `tree_algo.go:30-63`；`tree_*` | Transfer tree-transfer、TreeSelect 字段映射 |
| PopupHost / PopupArrowBox | `popup_host.go`；`popup_chrome.go:23` | QrCode Popover、Upload 预览、Popover content、Tooltip/Popover/Popconfirm align |
| Grid / Flex / SpaceCompact | `grid_props.go:110-133`；`flex_props.go:54`；`space_compact.go:20` | 响应式断点、Button.Group、Radio 相邻边框、Tag Group wrap |
| ScrollToRect | `window.go:385` | Form scrollToFirstError |
| 拖拽回调 | `interactive_region.go:64-77` | Sortable 内核接入，组件不再自写拖拽状态机 |
| ImagePreviewOverlay | `image_widget.go:25-26,193-357` | Upload 预览 |

## 6. 工作包 D：去账与非能力项（先做，不写代码）

### D1 假账/误分类（22 条，删 backlog + 对应 spec.differences/API diff 标注）

- 已实现 18 条：Button preset 20 色（实际官方 13 色已全实现）、Badge href、Badge 包裹件、Tag href、Avatar RTL、Descriptions table fixed、Skeleton children 混合 ×2、Checkbox 勾笔、Divider dotted、Divider with-text rail、Splitter lazy、Affix 实时滚动、App ConfigProvider 级联、Empty RTL、Grid 响应式对象、Result 404/403/500 插画、Result RTL。
- 误分类 4 条：Tag target（平台）、Calendar component-token/style-class 演示（拆分为 C11-B/F6）、Rate icon inline 行盒（C11-B）、Flex component/flex 简写（C11-B）。

### D2 追加非组件项（从组件待办剔除/降级）

- Calendar 农历：官方 demo 用第三方 `lunar-typescript`；保留 `cellRender/fullCellRender` 业务注入，不做内置算法。
- Statistic CountUp：官方 demo 用第三方 `react-countup`；不做组件内置动画库。
- QrCode Popover：官方 demo 组合 `Popover` + `QRCode`；归组合窗，不做 QrCode API。
- Upload 预览弹层：官方 demo 组合 `Image` preview；保留 Upload `onPreview` 回调，预览壳归 A7。
- Icon / Divider 的 RTL「真窗镜像断言」：测试覆盖项，不是组件能力。
- Tag「Group flex wrap 待引擎能力」：`Flex.Wrap` 已存在，归布局接线。
- ConfigProvider `warning`：Web 开发期提示，不做桌面能力。

## 7. 执行波次与门禁

| 波次 | 内容 | 门禁 |
| --- | --- | --- |
| W1 去账（无代码） | D1/D2 清理 backlog/spec 差异/API 标注，更新统计与真源索引 | `spectools validate` + 相关组件 `api-audit` red=0；`dockey`/`roundgate` |
| W2 共享基建 | A1–A7；每个能力先出 owner 与消费者清单再实现 | `go build ./examples/...` + 全窗 `spectools regression`（共享层改动硬规）+ 各 owner 单测 |
| W3 大组件专属 | Button/Table/Descriptions/Radio/Timeline/Form/Statistic/Calendar | 每组件四主题 `-spec-auto`/`--audit`/`-fp` + api-audit/coverage + 全窗 build（组件专属文件不必全窗真窗） |
| W4 小组件与接线 | B2 + C 复用接线；按组件逐片提交 | 同上；纯接线也必须有真窗证据 |
| W5 复核 | 全库 backlog 重算、官方读数/差异报告、计划完成勾选 | 全库 `differences`/`gaps` 对账 0 红；`dockey`/`roundgate` |

**顺序原则**：先 W1 去账（防止按假账排期）→ W2 共享能力（避免组件重复造）→ W3/W4 组件专属与接线 → W5 复核。每个切片门禁绿后本地提交，不攒批。

## 8. 每项动工前/收工前检查（反冗余 DoD）

**动工前**：
1. 在 `ui/kit`/`ui/rendering`/`ui/overlay`/`ui/theme` 搜索同类能力；命中即只能接线/扩展 owner。
2. 明确本项属于 A（共享）/B（组件专属）/C（复用）/D（去账）哪一类；不得跨类重复实现。
3. 写下 owner 文件 + 消费者清单 + 复用证据（file:line）到轮次记录。

**收工前**：
1. 组件公开 API 有字段且有渲染/状态消费链（字段空壳 = 红）。
2. 删对应 backlog 行与 spec 差异；API_LEDGER/PROGRESS/HISTORY 同步。
3. 门禁按波次要求跑满；共享改动跑全窗回归。
4. 若发现同类能力已在别处实现，立即收敛到 owner，禁止保留第二套。

## 9. 状态总表（开工后逐项更新）

| 工作包 | 项数 | 状态 |
| --- | ---: | --- |
| A1–A7 共享能力 | 7 | 🟡 进行中（A3/A4/A6/A7 完成；A5 🟩 完成；A1 🟩 完成；A2 🟩 完成（RenderEmpty/AutoInsertSpace 已接，Container 平台）） |
| B1 大组件专属 | 约 18 | 🟩 本阶段片全部落地（2026-12-08 Button 片 Group/loading delay/linear-gradient；Table 片分页多位置 + 筛选 tree/search/onClose/sorter tooltip（filterDropdownProps 余）；Radio 片 orientation/vertical+block+-1px 折叠；Descriptions 片 span filled/响应式 span/item labelStyle；Statistic 片 countup 启动路径；Calendar 片键盘焦点导航；Timeline 片 horizontal/titleSpan/placement（variant 余）；Form 片 scrollToFirstError/List drag + fields 受控（defaultField 余）） |
| B2 小组件专属 | 约 25+ | 🟡 进行中（2026-12-08 W4 Alert custom title/icon + 对齐 styles；Checkbox children/Group span；Collapse custom expandIcon/extra；List renderItem/分页/虚拟/响应式；Steps iconRender；Menu item Label/Extra Widget；Drawer 多级/resizable（2026-12-09）；Input OTP 函数分隔符/裁剪（2026-12-09）；InputNumber bordered/formatter info（2026-12-09）；Layout 自定义 trigger/零宽（2026-12-09）；Masonry 自动测高/Fresh（2026-12-09）；Mentions autoSize/prefix 数组（2026-12-09）；Pagination itemRender（2026-12-09）；Slider tooltip autoAdjustOverflow（2026-12-09）；Spin custom indicator/包裹内容（2026-12-09）；Splitter collapsible/draggerIcon/doubleClick（2026-12-09）；Transfer tree-transfer/onScroll/selectionsIcon（2026-12-09）；Progress percentPosition/gapPlacement（2026-12-09）；ColorPicker format 选择器（2026-12-09）；Rate tooltips（2026-12-09）；Tabs editable-card（2026-12-10）；Switch 按压 inner 微移（2026-12-10）；Watermark zIndex（2026-12-10）；Tabs overflow/placement/自定义 bar（2026-12-10）；Tabs→Card（2026-12-10）；C11-A 平台面归位（2026-12-10，余 TreeSelect fieldNames/tagRender）） |
| C 接线复用 | 10 类 | 🟩 完成（2026-12-10：Skeleton→Card/Statistic loading、Tag Group wrap、Tabs→Card 已接；Pagination→List/Upload 预览/QrCode Popover/RTL/Sortable 等已核或经 W2/W3 接线） |
| D1 假账/误分类去账 | 22 行 | 🟩 已完成（2026-12-08：backlog 193→171；spec differences 已删；误分类 3 条并入白名单） |
| D2 追加非组件项剔除 | 7 类 | 🟩 已完成（2026-12-08：农历/CountUp/QrCode Popover/Upload 预览/icon-divider RTL 断言已移出组件待办；Tag Group wrap 改归 Flex.Wrap 接线） |
| W5 全库复核 | 1 | ⬜ 未开工 |
