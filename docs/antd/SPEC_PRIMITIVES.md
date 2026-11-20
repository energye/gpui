# spec 探针原语能力清单(SPEC_PRIMITIVES)

> **地位**:阶段 0 产出。spec.json 里的每条 `assert` / `probe` / `then` 表达式
> 只能引用本清单的原语;清单之外的写法 = schema 校验红。
> 引擎不支持的原语标 **NEW**,进引擎需求清单,先建原语再写 spec。
> 状态:**Available**(引擎已有,可直接用)/ **Adapter**(能力存在,缺统一入口)/ **NEW**(需新建)。
> 更新:2026-11-20(初版盘点,基于 examples/wrkit、ui/kit/internal/gate、divider evidence 现状)。
>
> **统一执行器已落(2026-11-20)**:`ui/kit/internal/specprobe`——表达式文法统一为
> **kind 前缀**:`fact:<key>.field` / `geometry:<node>.{size,width,width_ratio,height_ratio}` /
> `pixel:(x,y).{ink,color[.r|g|b|a]}` / `state:<bit>` / `a11y:{role,label,tab_stop,hit_defer}` /
> `token:<name>[.field]` / `structure:children` / `text:.{fontSize,weight,color,lines}`;
> `ink` 语义 = **alpha 覆盖**(透明=无墨);expect 支持 `a|b|c` 备选集与数值容差 1e-6;
> Snapshot 缺失时 pixel 类 **Skip**(不判红);组件以 Facts map + Semantics 喂 Subject
> (divider 已接线,specprobe_test.go 为接线模板)。下表「状态」按此更新:
> Adapter 17 条已由统一执行器覆盖,剩余 NEW = 行为驱动 6 条 + coverage 6 条 + 圆点检测 + 显示环境探测。

## 1. 几何探针(Geometry)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| node_size | `geometry(node).size == {w,h}` | 节点布局尺寸(±0.5px) | **Adapter** | 组件 headless:layout 后读 RenderObject.Size(divider evidence 已手写) |
| node_pos | `geometry(node).pos == {x,y}` | 节点在父/格内位置 | **Adapter** | 同上 |
| rail_ratio | `geometry(rail).width / container.width == r` | 轨宽占比(0.05/0.95 等) | **Adapter** | flex 布局后读子项宽 |
| margin_block | `geometry(root).margin.block == v` | 组件外边距 | **Adapter** | layout 后读 padding 实效 |
| vertical_metrics | `geometry(vertical).{height,offsetY,marginInline}` | 竖线三度量 | **Adapter** | divider 已实现,抽通用 |

## 2. 颜色探针(Color)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| line_color | `color(line) == token:colorSplit` | 线/边框色 == Token | **Adapter** | divider evidence 线色断言已有,抽通用 |
| title_color | `color(text) == token:colorTextHeading` | 文字色 == Token | **Adapter** | 同上(墨色统计) |
| bg_color | `color(bg) == #hex` | 背景色 | **Adapter** | 像素取样已有(CheckPixelProbes) |
| state_color | `color(node, state=hover) == token:...` | 状态色(hover/active/disabled) | **NEW** | 需合成 hover + 状态色探针(IconCard 五态机可参考) |
| token_value | `token:colorSplit == #hex` | Theme Token 值断言 | **Available** | ui/theme seed 直读(gate/token.go) |

## 3. 像素探针(Pixel)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| pixel_color | `pixel(x,y).rgb == {r,g,b}` | 单点颜色 | **Available** | CheckPixelProbes(wrkit/evidence.go) |
| ink_region | `ink(rect).px >= n` | 区域墨量 | **Available** | divider evidence inkPixels |
| pixel_no_ink | `pixel(rect).ink == 0` | 区域无墨(负断言:间隙/线外) | **Available** | CheckPixelProbes 变体 |
| pattern_dots | `pattern(rect).dots{diameter,gap} == {t,t}` | 圆点串几何(圆点半径/间距) | **NEW** | dotted 修复后可断;需点检测 |

## 4. 文字探针(Text)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| text_metrics | `text(node).{fontSize,weight} == {...}` | 字号/字重 | **Adapter** | 组件 props→Resolve 后可读;渲染度量已有(rendering.MeasureText) |
| text_color | `text(node).color == ...` | 文字色 | **Adapter** | 同上 |
| text_ink | `ink(text rect) >= n` | 文字墨量(渲染后) | **Available** | inkPixels |
| text_ellipsis | `text(node).lines == n` | 行数/省略 | **Adapter** | typography 已实现二分省略,抽通用 |

## 5. 结构探针(Structure)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| tree_shape | `tree(root).children == [rule, padding(rail, text, rail)]` | 渲染树形状(类型序列) | **Adapter** | RenderObject.Children 遍历(divider evidence 试过) |
| semantic_nodes | `semantic(node) == [root, rail-start, rail-end, inner-text]` | 语义节点存在性(spec.semanticDom) | **NEW** | 需语义节点命名:组件 build 时打语义名(spec 驱动) |

## 6. 状态探针(State)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| state_bits | `state(node).bits.has(hover\|pressed\|disabled)` | WidgetState 位 | **Adapter** | scope.WidgetState + 组件 States()(icon 已有);统一入口需建 |
| props_effective | `props(component).field == v` | 生效 props(resolve 后) | **Adapter** | ResolveXxx 函数直读 |
| dirty_class | `update(props).dirty == {layout,paint}` | 变更触发哪层重建 | **Available** | DirtyTable/DirtyClassOf(divider 已测) |

## 7. a11y 探针

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| role | `a11y(node).role == img\|separator\|""` | Role | **Adapter** | Role()(icon/divider 已有) |
| label | `a11y(node).label == v` | aria-label | **Adapter** | 同上 |
| tab_stop | `a11y(node).tabStop == false` | 不进 Tab | **Available** | TabStop() |
| hit_defer | `a11y(node).hitDefer == true` | 命中让位 | **Available** | HitDefer() |

## 8. 行为驱动原语(Behavior Driver)——**全 NEW,阶段 0 核心**

| 原语 | 表达式 | 语义 | 状态 | 缺口 |
| --- | --- | --- | --- | --- |
| set_props | `when: setProps {field:v}` | 变更组件 props 触发 Update/重建 | **NEW** | 矩阵页需按格动态改 props;kit Window 已有 SetContent,需格级 props 驱动 |
| pointer_inject | `when: pointer down/up/move/enter/leave @target` | 合成指针事件注入命中链 | **NEW** | kit Window.dispatchPointer 已有底层;需语义 target→坐标解析 + 事件序列执行器 |
| key_inject | `when: key <keysym>` | 合成键盘 | **NEW** | input.Route 可直达;缺剧本封装 |
| focus_inject | `when: focus <node>` | 焦点切换 | **NEW** | FocusManager 已有 |
| scroll_inject | `when: scroll dy @target` | 滚轮注入 | **NEW** | Scrollable.HandleInputPointer 已有底层 |
| wait | `waitFor: settled\|frames:n\|ms:n` | 等待稳定/帧数/时长 | **NEW** | pipeline FrameCounters 已有底层 |

> 行为驱动的底层管线全部存在(事件路由/焦点/滚动),缺的是 **spec 剧本执行器**:
> 读 behavior[].when 步骤 → 解析 target → 注入 → 采样 → 断言 then。这是 `-spec-auto` 的核心新建件。

## 9. Golden 原语

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| golden_cell | `golden: per-cell` | 逐格快照+双后端 diff=0 | **Adapter** | CompareGoldenPNG/GoldenRect 分段已有;需格→矩形映射(矩阵页自动产出) |
| golden_full | `golden: full` | 整窗快照 | **Available** | GrabLiveWindow + CompareGoldenPNG |
| golden_seed | 播种 | 首次入库+官网并排签字 | **Available** | SeedGoldenPNG |
| golden_env | 环境标记 | 报告带 backend(真机/隔离软渲染判定口径分离) | **Available** | GPUBackendName + WAYLAND_DISPLAY 探测 |

## 10. 性能门禁(Perf)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| fps_gate | `fps_interval >= 55` | 帧率门 | **Available** | wrkit JSON(fps_interval/p95/hitch) |
| p95_gate | `interval_p95 <= 22ms` | 帧间隔 p95 | **Available** | 同上 |
| rss_gate | `rss_slope <= budget` | 内存斜率 | **Available** | heapprof(rss_warmup 60s 口径) |
| cpu_gate | `cpu_pct_avg <= budget` | CPU 占用 | **Available** | 同上 |

## 11. 环境探针(Env)

| 原语 | 表达式 | 语义 | 状态 | 支撑点 |
| --- | --- | --- | --- | --- |
| backend | `env.backend == native\|gl\|wayland\|software` | 渲染后端 | **Available** | GPUBackendName |
| display | `env.display == real\|nested` | 真机桌面/隔离嵌套(决定 golden 判定口径:嵌套只跑逻辑+进程级) | **NEW** | WAYLAND_DISPLAY + 合成器进程探测 |

## 12. 覆盖原语(Coverage,spectools)

| 原语 | 语义 | 状态 | 说明 |
| --- | --- | --- | --- |
| api_coverage | 官方 API 行 vs spec.api[] 逐名对账 | **NEW** | spectools validate |
| demo_coverage | 官方 demo 文件 vs spec.demos[] 逐 id | **NEW** | 同上 |
| style_coverage | 官方样式规则条目 vs styleRules[](断言或 differences 引用) | **NEW** | 同上 |
| matrix_coverage | 矩阵展开格数 vs 窗口实渲染格数 | **NEW** | 窗报告 covered_cells |
| semantic_coverage | semanticDom 每节点有外观断言 | **NEW** | 同上 |
| docsync | 需求文档 md 对照表与 spec 一致 | **NEW** | 防 md/JSON 漂移 |

---

## 汇总

- **Available**:golden 全套、像素/墨量、性能门禁、Token 直读、环境后端、dirty 分类、a11y 基础 —— **直接可用**
- **Adapter(17 条)**:几何/颜色/文字/状态/结构/语义的探针——**能力存在,缺统一入口**,阶段 0 建 `spectools probe` 执行器统一实现(每条 1 个函数)
- **NEW(10 条)**:**行为驱动 6 条**(set_props/pointer/key/focus/scroll/wait)+ **覆盖 6 条** + 圆点检测 + 语义命名 + 环境显示探测 —— **-spec-auto 的核心新建件**

## 阶段 0 施工顺序(按依赖)

1. `spectools validate`(schema.json 已落)——先冻结 spec 形态
2. **统一探针执行器**(`spectools probe`):17 条 Adapter 原语统一实现(输入=组件渲染树+快照,输出=断言结果)
3. **行为剧本执行器**:`behavior[].when` 6 条 NEW 原语(矩阵页+事件注入)
4. **矩阵页生成器**:variants×matrix→格布局(自动,含格 id→矩形映射供 golden_cell)
5. `spectools coverage` 六条覆盖原语
6. Divider 试点:`spec.json` + 窗 `-spec-auto` 全链路跑通 → 模板定稿
