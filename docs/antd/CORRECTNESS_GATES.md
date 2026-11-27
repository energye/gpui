# 正确性机器门（Correctness Gates）

> 地位：组件"真正正确可用"的**验收面真源**（与 COMPONENT_DEV_MODE 的用例门并列）。
> 用例查"已知点"，本门查"任何窗口都必须成立、不依赖具体用例"的法则 + 官方真值对账 + 可感知末端。
> 只追加修订；状态账见 PROGRESS「正确性机器门」行，逐组件清账记录见 HISTORY。

## 0. 要解决的问题

窗上显示正确是**涌现结果**：外观（谁画了什么）＋布局/组合（几何守恒、层级、裁剪）＋交互/功能（事件、受控语义、末端效应）任一环错，画面就错。用一条条用例穷举只能覆盖"想得到的"。已实证的错类别（2026-11-26 修复轮）：

- 深色内填盖住组件白底（两处绘制同属性）；
- 编辑盒无字模 → 文字不落像素（绘制前提缺失）；
- OnChange 覆盖 Box 自身 sync → 键入不重画（数据链被截断）；
- 占位两处所有者 → 重影/加深（双画）。

四例都不是"用例没写"，而是**没有任何门在"不预设问题"的情况下检查它们**。

## 1. 四层门（L0–L3）

### L0 绘制归属（paint provenance）
- 法则：同一视觉属性（底/边框/文字/占位/焦点环/图标）只能有**一个所有者**；非显式声明浮层的节点不许覆盖他人；文字墨迹必须落在自身布局盒内。
- 机器面：采集一帧的绘制指令归属（节点 × 属性 × 区域），按法则判红（双画/覆盖/越界）。
- 现状：**v0 已落地（2026-11-26，Phase B 起步）**：视觉门对带 `OnPaint` 的节点做一次"探针绘制"（一次性 Recorder），经 `PaintChildAt` 观测钩子收集 **chrome 直画的分离标签**（`observed_labels` 计数），与树内文本同口径判可见性。实测覆盖增量：input 42 / select 23 / config-provider 3 个标签进入判定，0 新增 findings。
- 未覆盖：typography 的 5 条（attached 文本、位置正确、画面却无墨）——需 **record-pass 绘制归属 v1**（逐层记录 op 归属/陈旧缓存判定）才能定性为"被盖/缓存陈旧/坐标位移"；当前保持红报告、不豁免。

### L1 结构/布局/可见性不变式
- 法则：非空文本节点在可见区域必须有墨迹；TrackedRect 尺寸 >0；元素不越出视口/裁剪（滚动容器内按自身裁剪判）；容器约束/不重叠按组合契约判。
- 机器面（v0 已接）：真窗 `--audit` 结束自动跑 `uitest.ScanVisual`（`visual_lint.go`）：
  - `text-invisible`：文本节点可见区无墨迹行（被盖/等色/裁没）；
  - `rect-zero`：登记元素尺寸 ≤0；
  - 覆盖率三计数（walked/seen/judged）随报告落盘，防"少扫了还绿"。
- 覆盖边界（如实）：仅树内文本节点；chrome 直画标签归 L0。Transform 子树跳过并计数。
- 接入：报告面默认不阻断；`GPUI_LINT_STRICT=1` 时 findings 计入失败。逐组件清账后该组件开 strict。

### L2 官方真值对账（全属性）
- 法则：官方每个可定位元素的 位置/尺寸/颜色/边框/字号/层叠/可见性 ↔ 我方数值，容差内一致；判据 0 红 / 0 unmatched。
- 机器面：`spectools officialcheck`（现只做尺寸层）；Phase C 扩到位置归一化 + 计算样式（fg/bg/border/字体）+ 层叠/可见性。styletruth/browserbase 读数复用。
- 现状：7 弹层组件尺寸层 0 红；全组件全属性未建。

### L3 交互/功能末端 + 状态法则
- 法则：功能判定=用户可感知末端（剪贴板真写入、选中真回填、弹层真开合、受控真不回写、禁用真无副作用）；键盘路由/焦点/IME 组合各有"必须/必须不"不变式。
- 机器面：现有 `--audit` 注入用例 + C13 规则；补"状态法则"通用断言模板（受控/禁用/焦点各一组），Phase D 随组合矩阵铺开。
- 现状：分组件零散覆盖；未做统一模板。

## 2. 组合正确性（composition）

**现状（2026-11-27）：组合验证窗 v0 落地** —— `examples/kit/composition/`（独立类别）：
- 覆盖：20 个输入同屏独立编辑 + 焦点切换保值；AutoComplete/DatePicker 弹层**互斥与外点关闭不吞点击**；弹层锚定各自触发框；Switch/Checkbox/InputNumber 同屏。
- 机器证据：6 条真窗用例四主题 failed=0（`COMP-ind/retain/out/excl/scale` + 存在）、视觉 lint 0、fp 基线 Δ=0。
- **尚未覆盖（如实）**：Tab/Shift+Tab 焦点顺序、模态内焦点隔离、Table/Scroll 滚轮仲裁、动态增删后的焦点/弹层/滚动保持、100+ 实例规模性能、IME 组合输入。这些进入组合矩阵扩展队列（每次补一类不变量 + 一条真窗用例）。


组合窗独立成类（不占单组件真窗白名单）。机器面：
- 断言**关系**而非存在：A 在 B 下方/间距/层叠顺序/不遮挡触发框/弹层在最上层/滚动容器只滚自己；
- 组合矩阵（Phase D）：每组件 × {Row/Column/Stack/Scroll 容器、浮层叠层、Form、ConfigProvider size/variant/disabled scope、主题}；
- 事件仲裁不变式：同一手势只被一个消费者赢（tap/wheel/drag/focus 不双吃）。

## 3. 清账与接入流程（逐组件）

1. 跑 `go run ./examples/kit/<name> --audit -theme <t>`（已自动含 L1 v0），读 `lint` 段；
2. findings 分类 → 修**能力所在层**（禁示例层绕/禁补丁压现象）；
3. 复跑至 0 findings 四主题 → 打开该组件 strict（门禁阻断）；
4. 记 HISTORY 轮次 + PROGRESS 行；全组件清账完成后 `GPUI_LINT_STRICT=1` 进默认收工门。

## 4. 当前台账（2026-11-26 首扫）

| 层/法则 | 状态 | 证据 |
|---|---|---|
| L1 text-invisible / rect-zero | v0 已接（报告面） | 首扫结果见 §4.1 |
| L1 布局守恒（约束/溢出/重叠） | 未建 | Phase B 同期 |
| L0 绘制归属/单一所有者 | 未建 | Phase B（录制层采集） |
| L2 officialcheck 全属性 | 尺寸层已建；位置/样式/层叠未建 | Phase C |
| L3 状态法则模板 | 未建 | Phase D |
| 组合矩阵 | 未建 | Phase D |

### 4.1 首扫清单（2026-11-26，default 主题，v2 车道全组件窗）

> 口径：真窗 `--audit` 结束时自动扫描；`judged`=真正落像素判定的文本节点数，findings 逐条给出 rect/文本/底色-中心像素。
> 洪泛哨兵：>60% judged 同时无墨迹 → 归并为一条 `frame-suspect`（帧/坐标疑云，不当逐条缺陷）。

| 窗 | judged | findings | zero_rects | 条目（截断） |
| --- | --- | --- | --- | --- |
| config-provider | 16 | 2 | 0 | text-invisible: > rect=219,439,231,461 (+1) |
| table | 112 | 0 | 3 | rect-zero（布局塌陷） |
| typography | 29 | 5 | 0 | text-invisible: more rect=1145,425,1176,442 (+4) |

**覆盖范围**：69 个真窗审计车道窗（有 `RunReal` 接线）已扫；`border-beam`（⛔ 阻塞）本轮 exit≠0 未计；其余 17 窗（G 系列/legacy：anim-image/color-model/date-engine/f0-*/hello/modal-host/notice-queue/qrcode/spin_min/tour-mask/upload-semantics）无 `RunReal` 接线，lint 暂不覆盖（随真窗审计接线或重认证接入）。

**首扫分类（2026-11-26）**：

1. `config-provider` 2 条 —— **真实缺陷（P0）**：禁用实心按钮文字不可见（详见 §4.2）。
2. `typography` 5 条（more/展开/--William Shakespeare，右侧 x≥994）—— **待 Phase B 判定**：复测（含取帧泵一帧呈现）仍"白区无墨"；邻域探测出现 ±14~15px 墨迹，可能是旁边另一段文字而非同节点，不能据此定性。保持 red 报告、不做无依据豁免；由 L0 绘制归属（谁画了什么/是否被盖）给出结论。
3. `table` 3 个零尺寸（`tb-row-selection-custom#sel-1..3`）—— **已修（2026-11-26）**：自定义行选择单元格锚点包在自定义内容（未选中时空文本=0 尺寸）上 → 点击落空（禁用行用例假绿）且 custom 路径未接禁用。修复=锚点包成整格尺寸 + GestureBox Disabled 生效；table lint zero_rects 0、V9 四主题绿、fp Δ=0。
4. `date-picker` 首次扫描出现 112/112 全量无墨迹（已按洪泛哨兵归并）；最终口径重跑 0 findings —— 判定为**偶发陈旧帧**（K1 类），哨兵守门有效，继续观察。
5. **render/text 线 —— 已结案（2026-11-27，非合成缺陷）**：暗色正文「核心 #bb vs 单次合成 #dd」经隔离绘制实测澄清：`RenderText`（白 α0.85 / 底 #141414，fontSize 12/13/14/16）平铺到 CPU pixmap，**满覆盖核心像素峰值恒 = 216 (#d8)，与单次 α 合成理论 220 (#dc) 一致**，12~16px 无尺寸依赖。故**不存在「双重 alpha 合成」**；窗口里被 colorRatio 采到的 #bb(187) 是区域采样命中的**抗锯齿边/半覆盖像素**（tol15 只匹配边色，不匹配核心 #d8），属取色口径问题，非合成路径缺陷。处置：文本可见类断言沿用「校准 AA 边色 + min_ratio」即可表「有墨」，无需改合成；若要做「核心色」精确判，应改取**区域满覆盖峰值**而非区域占比。禁用字 α0.25 的中心≈245 同为 AA/尺寸覆盖率口径（禁用态文字几何本就更薄）。

**组合窗冒号 findings 已修（2026-11-27，引擎 max-width 语义修复）**：composition 新增 Form×Mentions 后 dark/dark-compact 各 2 条 `text-invisible`（Form label 冒号 ":"）。
- **根因（实测）**：`ui/rendering` 的 `RenderText.measureSize` 在 `MaxLines>0` 或 `Ellipsis` 时把文本盒宽**强制等于 MaxWidth**；Form label 给短标签设了 `TextMaxWidth(cap)+Ellipsis` → 短标签「Top coders」盒宽被撑到 120，尾随冒号被推到标签列之外、落进控件列并被输入框底盖住（探针实测冒号区全底色，墨迹偏移是相邻卡边框）。
- **修复层**：引擎文本度量改 CSS/Flutter max-width 语义——盒子收缩到内容宽、仅在换行/截断时填满 cap（`len(lines)>1 || IsOverflowed()`）；组件零改动。
- **验收**：`ui/rendering` 新增 `TestMeasureSize_MaxWidthShrinkToFit`（短/长/换行三态）；composition dark/dark-compact findings **2→0**；form/table/typography/composition 四主题审计复跑（typography 既有 5 条 L0 富子节点项不变）；四窗 fp Δ=0（form/composition/typography-compact 按引擎语义重基线）；全示例 build + 全窗 headless regression 88 窗 0 失败。

### 4.4 官方 rect 尺寸/位置对账扩面（2026-11-26，Phase C 起步）

- **工具**：
  - `spectools officialrect`（新）：全组件自动 **triage**——跑组件真窗 `--audit` 取我方 TrackedRect 读数（审计 JSON 新增 `rects`：页面坐标+节点文本），与官方 DOM 按文本保守配对（**全组件唯一 + 粒度相近**）；硬判=高度（tol 0.75）与同排内在间距（≤40px，tol 2.5）；宽度/大间距归 info（跨引擎字体、容器宽差异，不判红）。`--dump-rects` 落 `testdata/our_rects_<theme>.json`。
  - `spectools officialcheck` v2：checks 新增 `anchor` 模式（官方 vs 我方 rect 直比）与 `dx` 间距、`text`/`ref_text` 精确选元素（同 cls 多实例必需）；旧"声明值"模式不变。
- **覆盖**：33 个有官方读数组件全量 triage（default 主题）；保守配对 44 对；**映射 10 组件 / 37 条检查全 0 红 0 unmatched**（7 既有手工 + avatar/tag/typography 自动生成）；其余 23 组件无"文本唯一"对（switch/slider/avatar 图等无文案控件）→ 需 selector 级映射（Phase C 续）。
- **triage 8 条已定性（2026-11-26，含一次更正）**：
  - **statistic（63.7 vs 56）＝示例层硬编码高度**：`statCol` 把卡片包 `SizedBox(300, 22+2+32=56)`，压扁了内容（子树 22+4+37.71=63.71=官方）。修复=只定宽（`SizedBox(300,0)`），triage 复测 **0 红**、四主题 V9 绿。Flex 调试证明引擎按给定约束正常布局（此前"引擎缓存失效"判断**已更正**，见 HISTORY 更正轮）。
  - **alert / timeline ＝已修复（2026-11-26 组件轮）**：两层根因——①`RenderFlex` 对 flex>0 子项不做交叉轴预测量（交叉尺寸记 0）；②Alert 边框不占高度（38 vs 官方 40）、Timeline 未用官方行距真值。修复：flex 预测量（Flutter performLayout 语义）+ 通用 `RenderBox.MinContentH`（min-height 语义）+ Alert 边框计入高度 + Timeline item minHeight 48。实测 Alert **40/97.14**、Timeline **192**（=官方）；示例切只定宽；officialcheck 映射 3 条 0 红（alert#0=40、alert#4=97.14、tl#0=192）。
  - timeline（192 vs 178，旧值）：示例兜高致；真实组件缺陷见上。
  - typography Esc（23.78 vs 22）：官方富内联 `<kbd>`（padding/border 抬行盒），我方纯文本——已知 Typography 富内联缺口（⛔），非新缺陷。
  - result 4 条（Δ2~6）：容器级小差，待组件轮复测归零或定位。
  - 证据工具升级：lint 报告新增 `texts`/`all_texts`（页面坐标+可见矩形）；`kit.Text` 默认行高对齐 antd body `lineHeight`（face 原生值下零视觉变化）。
- **门禁定位**：officialcheck（含 anchor 检查）为**已映射组件**的硬门（0 红）；officialrect 为 triage 报告面（`--strict` 预留，清零后接）。

### 4.3 门覆盖外的形状语义（2026-11-26 用户报障）

- **现象**：`examples/kit/button` 全部按钮显示为正方形。根因：示例层 `btnCol` 曾把每个按钮包 `SizedBox(r.Height, r.Height)`（历史"方形兜底"），掩盖了 Button 自身 内容宽+内距 的真实宽度；组件层未坏（去掉后实测 100.1×32）。
- **为什么门没抓**：v0 法则只查"文字无墨迹 / 尺寸塌陷"，**自洽但语义错的形状**（宽=高的按钮）不违反它们；用例/指纹当时也自洽（期望值按方形写的），官方读数对账未覆盖按钮宽度——典型"自洽绿≠正确"。
- **补强**：Button spec 增宽度语义用例（非 icon/非 block 文字按钮 `w_min/w_max`，BT-w1）；**L1 新法则候选（Phase B）**：内容驱动尺寸元素不得等于最小方形约束（清单：Button/Avatar/Input 等按 spec 声明 width 语义），由组合/真值层兜底。
- **教训**：示例层"兜底/兜形"包装 = 掩盖组件真实外观，等同示例层绕洞；示例窗只许摆位与控制，不许改组件外观事实。
- **本轮落地（2026-11-26）**：①全示例扫描"等宽高 SizedBox 包内容组件"——除 QR/色块（本就方形）无更多兜形；②内容驱动尺寸断言入册：Button BT-w1 / Tag TAG-w1 / Checkbox CB-w1 / Segmented SG-w1（区间断言，正方形或塌缩必红）；③**官方 DOM rect 真值即抓到一层漏**：Tag 官方 45.36×**22**、我方 45.8×**20**（漏上下边框 2px）→ 组件层修正（height=lineHeight+2×borderWidth，文字内移 lineWidth）；tag 四主题重认证+fp 重基线绿。**这证 L2 官方 rect 层价值：Phase C 应把 rect 尺寸/位置从"7 弹层组件的 size 层"扩到全组件。**

### 4.2 首个真实缺陷（已修复，2026-11-26）

- **禁用实心按钮文字不可见**：config-provider 窗 Transfer 禁用动作按钮 ">"/"<"，文本矩形 12×22，画面底色 (244,244,244)、中心 (245–247,245–247)——启用态白字压在禁用灰底上。
- **根因**：`ui/kit/button_render.go` refresh 建文本用 `r.Face.Text`（启用态字色）；`faceNow()` 的 DisabledText 只在 hover/active 翻转的 `repaintState` 里应用，**初建 disabled 态从未生效**。
- **修复（组件层）**：初建字色改取 `in.faceNow().Text`（按当前活态面，含 disabled/hover/active）；未改主题/引擎。
- **验证**：config-provider lint findings 2→0；fp 差异检测命中两窗（config-provider 墨带 20→21、transfer 颜色网格 Δ287）→ 两窗 4 主题重基线 + check Δ=0；Button V9 四主题 headless/真窗 failed=0、fp 4 主题 Δ=0、api-audit red=0、coverage PASS；全示例 build + 全窗 headless regression 87/87 绿。
- **遗留观察——已结案（2026-11-27）**：暗色正文核心色 #bb 与单次 α 合成 #dd 的差异已定位为**取色口径/抗锯齿边色**，非 alpha 双重合成。证据：隔离 `RenderText` 绘制（白 α0.85 on #141414，12/13/14/16px）满覆盖核心峰值恒 216(#d8)≈理论 220(#dc)；#bb=187 为区域 colorRatio 命中的半覆盖边色。详见 §4.1 第 5 条。

## 5. 阶段计划

- **Phase A（本轮）**：L1 v0（text-invisible/rect-zero）落地 + 全窗首扫 + 计划入册；报告面，strict 按组件开。
- **Phase B**：L0 绘制归属（录制层采集：属性所有者/双画/覆盖）+ L1 布局守恒；先修首扫清单根因。
- **Phase C**：officialcheck 扩全属性（位置/样式/层叠），逐组件 0 红。
- **Phase D**：L3 状态法则模板 + 组合矩阵（每个组件至少 1 组合窗）。
- **Phase E**：全组件 strict + 四主题进默认收工门；legacy 车道窗随重认证接入。

## 6. 与人看的分工

- 机器：结构/几何/真值/末端（可数、可复现）。
- 人：审美观感（"好不好看"）与产品取舍；仍遵守禁图纪律（AI 侧证据一律数字）。