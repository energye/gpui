# 组件库域公开 API 总账（ui/kit + ui/rendering + uitest）

> **地位**：AGENTS.md「API 文档同步纪律」所指的**组件库域总账**——`ui/kit`、
> `ui/rendering`、`uitest`（独立测试包）三处公开 API 逐条记账（分类/签名/接线
> 状态/来源 commit）。机器校验：`apidoc` 目前只覆盖 render/engine 两域；ui 域
> 机器覆盖列为阶段 2 工单，未覆盖期间靠本表人工维护 + 评审抽查。
> **零侵入归位（2026-11-21）**：测试机器（specprobe/audit）全部迁 `uitest/` 独立包；
> ui/kit 与 ui/rendering 不含测试专用 API；窗口注入/快照/滚动定位 = 窗口平台能力
> （生产语义，自动化/远程/无障碍共用）。


> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 元素测量（ui/kit/track.go，生产原语）

| API | 签名 | 状态 | 备注 |
| --- | --- | --- | --- |
| kit.TrackedRect | `func TrackedRect(name string, child Widget) Widget` | ✅ 生产（divider 窗 35 处登记） | 跨重建稳定 id；unmount 自动注销 |
| kit.TrackedRects | `func TrackedRects(root rendering.RenderObject) map[string]rendering.Rect` | ✅ 生产 | 偏移累计=hit-test 同坐标系 |
| kit.TrackedNodes / TrackedIDs / TrackedNode | 注册表读取 | ✅ 原子验证 | exists/count 前缀语义 |

## 2. 窗口平台能力（ui/application + ui/kit，生产语义）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| application.Window.Snapshot | ui/application/app.go | ✅ 原子验证（divider 真帧断言） | RetainedSnapshot 重放；非 UI 线程安全 |
| kit.Window.InjectPointer / InjectKey | ui/kit/window.go | ✅ 原子验证 | 宿主路由同构（router.Route） |
| kit.Window.ScrollToRect | ui/kit/window.go | ✅ 原子验证 | 视口外自动滚入全显示（V5） |
| kit.Window.PageScrollY / PageScrollable | ui/kit/window.go | ✅ 原子验证 | scroll 断言通道真值 |
| kit.Window.RootNode / HeadlessTree / HeadlessTreeWithTheme | ui/kit | ✅ 生产/原子验证 | 活树检查/无窗建树 |
| kit.WidgetState + State 位别名 | ui/kit/widget.go | ✅ 生产 | W3 状态位公开面 |

## 3. 测试机器（uitest 独立包，仅测试用）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| uitest/specprobe.AssertionV2 / EvalV2 / EvalContext | uitest/specprobe/assert_v2.go | ✅ 原子验证（15 类断言+L4） | Controller 供给模型（Rects/Texts/Facts） |
| uitest/specprobe sample 助手 | uitest/specprobe/sample.go | ✅ 原子验证 | 区域均色/色占比/帧差/扫描线/CollectText |
| uitest/specprobe.ResolveRect | uitest/specprobe | ✅ 原子验证 | id→rect 解析（驱动消费面） |
| uitest/audit.Runner / Report | uitest/audit/runner.go | ✅ 原子验证（8 假驱动测试） | 退出码=失败数；证据帧；豁免→warn |
| uitest/audit 模板 | uitest/audit/template.go | ✅ 原子验证 | toggle/overlay-dismiss/disabled-no-op/select-open-close/scroll-roundtrip |
| uitest.RunHeadless / RunReal / Controller | uitest/run.go | ✅ 原子验证（divider 试点双车道） | 通用入口：Controller=组件公开 API 面 |

## 4. 已删除（零侵入归位清退，git 历史可查）

| API | 原位置 | 去向 |
| --- | --- | --- |
| rendering.SetAnchor/AnchorOf/CollectAnchors/ResolveAnchorPoint/AnchorHit | ui/rendering/anchor.go | 删除——锚机制被 TrackedRect+uitest 寻址替代 |
| kit.TagAnchor/AnchorWidget/ResolveTarget/AnchorHits/AnchorTarget | ui/kit/anchor.go | 删除——同上（TargetRef 移入 uitest/audit） |
| ui/kit/specprobe / ui/kit/audit 两包 | ui/kit | 迁 uitest/（组件库零测试机器） |
| divider 组件内 TagAnchor 锚声明 | ui/kit/divider_render.go | 删除——组件实现零测试代码 |

## 5. locale + 主题动效 token（1993a805，不变）

| API | 位置 | 状态 |
| --- | --- | --- |
| kit.LocaleTable / RegisterLocale / LocaleText | ui/kit/locale.go | ✅ 原子验证（4 单测） |
| Tokens.MotionEaseOutCirc…MotionEaseOutQuint（8 条） | ui/theme/tokens.go | ✅ 生产（黄金值钉死） |

## 6. 机器覆盖缺口（阶段 2 工单）

- `scripts/apidoc` 只扫 `render/`、`engine/` 两域；**ui/kit、ui/rendering、uitest 无机器覆盖**。
- 工单：apidoc 增加 `ui` 域扫描（kit+rendering 顶层符号 + uitest 导出面 vs 本表核对），非零退出=漏记账。

## 修订表

| 日期 | 修订 |
| --- | --- |
| 2026-11-21 | 初版：收录锚机制/断言集 v2/audit/locale/easing token 五批公开 API（0034298b、1993a805、e54b3a02） |
| 2026-11-21 | **零侵入归位重写**：测试机器迁 uitest；rendering/kit 锚 API 清退；TrackedRect/窗口平台能力入账（本批） |
| 2026-11-23 | Slider v2（第二十一个 🟩）：kit slider 四件套 + behavior drag 通道（OnDragMove/OnDragEnd）+ uitest drag op（DragRef/injectDrag）+ spectools schema op.drag |


## 2026-11-23 修订（Slider v2 新组件闭环轮——第二十一个 🟩，F2 第六件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（slider_props/theme/render/state 新） | Slider 公开 API | SliderProps（Min/Max/Step/Value·ValueSet 三态受控/DefaultValue/Dots/Disabled/Width 显式轨道宽/OnChange/OnAfterChange/Styles.TrackColor·HandleColor/TrackID）；ResolveSlider 官方 slider/style/index.ts prepareComponentToken verbatim（handleSize=controlHeightLG/4=10/hover=controlHeightSM/2=12、railSize=4·dotSize=8·rootH=12 Fixed、handleLineWidth=lineWidth+1=2/hover+1.5、railBg=colorFillTertiary/trackBg=colorPrimaryBorder、disabled handle=FastColor onBackground 实色化）+SliderRange 归一化+SliderSnap 吸附（handle 中心对位 [handle/2,w-handle/2]→[min,max]→step 取整）+SliderHandleX 反算;SliderInstance 实例模式（rail/track/handle/dots 全 paint 面读活态零重建；OnTapAt 点击跳转+OnDragMove 拖动吸附+OnDragEnd 收尾三通道） |
| behavior | `ui/kit/internal/behavior`（interactive_region.go） | +`InteractiveRegion.OnDragMove`/`OnDragEnd`（导出字段） | press-drag 通道：按下期间每次 Move 带 region-local 命中点（OnDragMove）+ up/cancel 收尾一次（OnDragEnd）；nil-gated（未设的存量组件零行为变化）；与 OnTapAt 同一 local 空间（Rate 半区命中/Slider 吸附共用底层命中点） |
| uitest | `uitest/audit`（case.go） | +`DragRef`/`Op.Drag` | press-drag-release 操作（from→to TargetRef）；声明式用例拖动断言通道 |
| uitest | `uitest`（run.go） | +`genericRealDriver.injectDrag`（行为修订） | from→to 8 步插值，每步等一帧 present（拖动吸附按真实 move 序列驱动），up 走 down-time path |
| spectools | `scripts/spectools/schema.json` | +`op.drag`（from/to targetRef） | 声明式用例 schema 纳入 drag 操作 |
| kit 示例 | `examples/kit/slider`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第二十一个 🟩；官方对账 restyle red=0 unmatched=0；四主题 audit failed=0（default skipped=0；dark/compact/dark-compact 各 skipped=6=B-* theme 门控）；坑记档：spec 猜值必红第四度——点击中心 expect 160 实为 50（range 0..100，x=160→usable155/310=50%）、拖动终点 expect 192 实为 60；tap 的 mouseup 触发 onChangeComplete(=OnDragEnd) 一次（官方语义），after_count 按鼠标松开累计（B-sl1 tap 1 + B-sl2 drag 1 = 2） |



| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`StrokeRectBorder`（函数） | CSS border-box 内缩+绝对坐标物理网格对齐的直角/圆角边框描边（L3 crisp-border 原语；decor/icon_card 已切用） |
| rendering | `ui/rendering`（draw.go） | +`FillBorderBands`（函数） | 逐边边框填充带（设备像素对齐 + skip 四边——border-collapse 语义） |
| rendering | `ui/rendering`（layer_build.go） | viewport 层构建 +滚动条 overlay 层 | 非导出；视口右缘 10px 滑块/轨道（key=0 全矢量重放），修"滑块不显示" |
| rendering | `ui/rendering`（scrollable.go） | Scrollable +`handleScrollbarDrag`（非导出方法）+ thumbDrag/thumbGrabDY 字段（非导出） | 滑块拖拽+轨道点击跳转交互 |
| rendering | `ui/rendering`（viewport.go） | RenderViewport +builtScrollX/Y/builtScrollValid（非导出）；SetScrollOffset X 恒 0（行为修订） | 垂直视口水平偏移恒 0（Flutter 垂直 ScrollView 语义） |
| scene | `ui/scene`（layer.go） | ClipRectLayer +`FullAreaDamage` 字段 | 滚动位移帧全区域 damage 预测标记 |
| scene | `ui/scene`（textured.go） | +`snapTranslateX/Y`（非导出函数）；光栅期纯平移物理取整 | Flutter snapOffsetToPixel 语义 |
| prim | `ui/kit/internal/prim`（decor.go） | DecorSpec +`NoSides`/`FixedW`/`FixedH` 字段；边框分支改 FillBorderBands（直角） | 逐边边框 + 装饰盒尺寸钉住 |
| embedder | `ui/embedder`（pipeline_app.go） | PipelineApp +`RetainedSnapshotImage`/`CompositeSurfaceImage`（方法）；RetainedSnapshot 抽 replayComposite 共享闭包 | 内存读帧（V1 禁图证据通道）+ 滚动帧全区域 damage |
| application | `ui/application`（app.go） | Window +`SnapshotImage`/`CompositeSurfaceImage`（方法） | 透传 |
| kit | `ui/kit`（window.go） | Window +`SnapshotImage`/`CompositeSurfaceImage`（方法） | 透传 |
| uitest | `uitest/run.go` | Driver.SaveEvidence 语义改数字指纹 JSON；captureFrame 内存读帧 | 禁图硬规（用户裁决） |
| 示例框架 | `examples/internal/doc`（doc.go） | tableRow +lastRow 参数与 NoSides 摆边；API 行文本 | border-collapse 语义 |

行为修订（API 面零增删）：①`ui/rendering` 行盒语义切 CSS/Flutter（见 RENDER_API_CATALOG render/text 行 2026-11-21 注）；②字重链装族（同上）；③垂直视口 scrollX 恒 0；④光栅期纯平移物理取整。

## 2026-11-21 修订（typography v2 回归补齐轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（typography_theme.go） | ResolvedTypography：`Bold bool` **删除**，+`Weight text.FontWeight` | 字重真源接线：Title/Strong→600（antd fontWeightStrong=600，typography mixins getTitleStyle）；其余 0=face default。Bold 原字段零消费者，接口全量切换制一次切换 |
| kit | `ui/kit`（typography_widget.go/typography_state.go） | BuildTypography/applyResolved 接线 `SetFontWeight`（非导出调用面） | applyResolved 无条件双向往返（0=face default 是真实目标态，Strong true→false 必须去粗） |
| uitest | `uitest/run.go` | genericRealDriver.EvalContext/resolvePoint 锚矩形视口换算（行为修订，API 面零增删） | 布局树 Offset=页面坐标、Snapshot/指针注入=视口坐标——滚动后快照扫描与点击注入统一减 ScrollY（typography TY-r4 暴露的执行器洞） |

行为修订（API 面零增删）：①typography 窗内 Title/Strong 真切 600 字重（依赖既有字重链）；②uitest 真窗断言坐标系统一为视口系（headless ScrollY=0 不受影响）。

## 2026-11-21 修订（旧标准废止 + api-audit 执法轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 工具 | `scripts/spectools`（api_audit.go） | +`cmdAPIAudit`（api-audit 子命令） | spec.api 逐行 ↔ kit props 字段+消费链三态对账（C10）；props-shell=红不是 DIFF |
| 文档 | DEV_MODE §6.8/C9/C10/§9、MASTER_PLAN、AGENTS | API 实现面层第六真相源 + 两条规则 + 门禁执法行；旧验收制废止声明 | 计划层堵"镜像≠落实"假绿洞（typography 空壳实测入规） |

行为修订（API 面零增删）：旧验收制（-auto-only/PNG-Golden/探针）废止删除，历史组件一律 v2 重认证。

## 2026-11-21 修订（Flutter 语义口径轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（typography_props.go） | TypographyProps **删除** `ClassNames`/`Styles`（map） | web CSS 钩子照抄字段（C11 裁决）；原零消费空壳，语义结构样式经 token 直出 |
| kit | `ui/kit`（divider_props.go） | DividerProps **删除** `ClassNames`（map） | 同上；类型化 DividerStyles 保留（正确的 Flutter 语义覆盖面） |
| 工具 | `scripts/spectools`（api_audit.go） | api-audit diff 态承接 web-only 语义等价标注（DIFF-012） | divider api-audit red=0；typography 17 红=真欠账（Flutter 语义修复批次） |

## 2026-11-21 修订（divider 标绿轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| uitest | `uitest/fingerprint`（新包） | `Extract`/`WriteBaseline`/`LoadBaseline`/`Diff`/`CompareStyles`/`RectDiff`/`StyleRow`（色值网格/墨迹行带/基线对账/样式对账） | §10.1 数字证据提取器；位图只在管道内消化 |
| examples | `examples/kit/divider`（fp_restyle.go 新） | `-fp baseline/check/restyle` 三通道 | 我方回归基线+官方↔我方对账入口 |
| scripts | `scripts/browserbase/`（新） | entry_divider.jsx/bundle_divider.mjs/read_divider.mjs | 官方 demo esbuild 打包+playwright DOM 读数器（node_modules 不入库） |

## 2026-11-21 修订（typography 清红标绿轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（text.go/text_picture.go） | RenderText +`Italic` 字段/`SetItalic`/`IsOverflowed`；italicSkew 三路挂载（paint/record/paintRuns） | 合成斜体（Flutter fallback 口径 skew −0.25，advance 不变）+省略状态查询（Truncated+MaxWidth 自然宽双判定） |
| kit | `ui/kit`（typography_render.go 新） | buildTypographyRoot 组装根 + 操作符钮/展开钮/suffix 文本/Link 点击区 | Flutter 组合语义：chip=DecoratedBox 收缩、操作符=InteractiveRegion+antd 图标（copy/edit/check）、Copied 态切勾 |
| kit | `ui/kit`（typography_theme.go） | ChipBg/ChipBorder 对齐官方 getResetStyles 常量 + KbdBg 新字段 | rgba(150,150,150,0.1/0.06)+border rgba(100,100,100,0.2) |
| kit | `ui/kit`（typography_state.go） | TypographyInstance +root/lastEllipsed；Node() 返回组装根；applyExpansion/applyResolved MaxLines+Italic 双向同步 | 绑定 relay 打组装根 |
| uitest | `uitest/fingerprint`（lane.go 新） | `Lane`（通用基线车道：就绪等待+帧缓冲读回+基线/check） | divider fpRun 重构接入；typography 基线首采 31 墨带 Δ=0 |

## 2026-11-21 修订（typography 真窗交互对标轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（flex.go） | Flex.Layout 非 flex 子项 main 轴 **Unbounded** 测量（行为修订） | Flutter RenderFlex.performLayout 对齐：嵌套 Flex 收缩取自然宽，flex share 不被拉伸宽吃光（typography 操作符行实测） |
| behavior | `ui/kit/internal/behavior`（interactive_region.go） | InteractiveRegion.HitTest 区域语义修正（行为修订） | bounds 内命中一律归 region（Flutter GestureDetector）；嵌套 region 内层优先；纯 OnPaint 盒 bounds 自命中 |
| kit | `ui/kit`（typography_state.go） | 受控 ToggleExpand 的 OnExpand 改传目标态（行为修订） | antd onExpand info.expanded=点击后目标值 |

## 2026-11-21 修订（dark/compact 主题派生轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme`（seed.go 新） | `Seed` 类型 + `DefaultSeed()` | antd 6.5.1 seed.ts 逐字镜像（13 预设色+颜色/字体/线/动效/圆角/尺寸/控件/zIndex/开关种子） |
| theme | `ui/theme`（algorithm.go 新） | `DefaultAlgorithm(Seed) Tokens` / `DarkAlgorithm(Seed, Tokens) Tokens` / `CompactAlgorithm(Seed, Tokens) Tokens` | 官方派生流水线 1:1（themes/{default,dark,compact}/index.ts + shared/gen*.ts + util/alias.ts）；生产（DefaultTokens 经此派生，kit 全量消费） |
| theme | `ui/theme`（algorithm.go） | `DarkTokens()` / `CompactTokens()` / `DarkCompactTokens()` | 三套主题便捷入口（暗/紧凑/暗+紧凑叠加）；已验证待接线（组件暗色用例随各组件轮回填，theme_dark_test.go 消费断言绿） |
| theme | `ui/theme`（palette.go 新） | `GeneratePalette(Color, dark bool) [10]Color` + `PresetBaseColors` | @ant-design/colors generate() 1:1 移植（HSV 阶梯+暗色 darkColorMap 混色）；生产（genColorMap 消费）；PresetBaseColors 待 Tag 等组件消费；260 预设调色板值对官方 JSON 全匹配 |
| theme | `ui/theme`（fastcolor.go 新） | 内部 fc 颜色数学（不公开） | @ant-design/fast-color 等价（HSL/HSV 转换/lighten/darken/mix/setA/格式化，jsRound=Math.round 语义） |
| theme | `ui/theme`（tokens.go） | Tokens +`ColorShadow` +`ColorPrimaryBorderHover` 字段 | 官方 map token 补全（阴影派生源/暗色 primaryBgHover 源） |
| theme | `ui/theme`（tokens.go） | `DefaultTokens()` 硬编码字面量→算法派生（行为修订） | 单一实现收敛；全字段对官方 node 提取值 130/130 匹配；修正三处存量转录误差：colorSplit rgba(0,0,0,0.06)→rgba(5,5,5,0.06)（util/getAlphaColor 反解混合）、colorErrorBorder #ffa39e→#ffccc7（官方 errorColors[3]）、boxShadow 改官方多行原文格式；渲染像素零漂移（divider/typography fp Δ=0） |
| theme | `ui/theme`（testdata/） | tokens_{default,dark,compact,dark_compact}.json + seed.json | node 跑真实 antd 6.5.1 包提取（scripts/browserbase/extract_tokens.mjs，styletruth token 层首实例）；黄金值测试 algorithm_test.go 逐字段对账 |

## 2026-11-22 修订（官方对账工具通用化轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| scripts | `scripts/spectools`（styletruth.go 新） | `styletruth` 子命令（--tokens / --component [--theme/--demos/--profile/--width/--selector/--out]） | DEV_MODE §6.8 官方真值提取编排入口；token 层+DOM 计算样式读数层；产物落 testdata/official_dom_<theme>.json |
| scripts | `scripts/browserbase`（bundle_demo.mjs/read_demo.mjs 新） | 通用打包器（官方 index.md demo 目录解析+四主题）+ 通用读数器（generic 55 项 computed style+伪元素+结构树 / divider 旧契约+card 字段）+ chromium 缓存回退 | 任意组件官方侧数字真值；divider 专用版退役（bundle_divider/entry_divider/read_divider git rm） |
| kit示例 | `examples/kit/divider`（fp_restyle.go） | 卡感知配对（matchKey +card）+ 豁免按卡名/实例文本挂（marginExempt/titleColorExempt），删全局索引硬编码 | demo 顺序无关（官方序/旧序双跑 red=0/112 行实证）；DIFF-013/014 语义不变 |
| kit 示例 | `examples/kit/{divider,icon}/testdata` | official_dom_default.json（divider +dark） | 官方侧 DOM 读数真值入 testdata（对账可复跑，零截图） |

## 2026-11-22 修订（Icon v2 重认证轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（icon_props.go） | IconProps **删** ClassName/RegistryName（接口全量切换） | 零消费空壳（C9/C11：className=web CSS 钩子 DIFF-005；RegistryName 死字段）；全仓零引用实证 |
| kit | `ui/kit`（icon_registry.go） | NewIcon 作用域解析（lookupIconSourceScoped 新内部函数）；SetTwoToneColorGlobal/SetTwoToneColorsGlobal 直赋语义（行为修订） | IconfontOptions.Sources 消费（scriptUrl[] 序 last-wins，旧全局查找越界）；全局色空串清空 bug 修（官方 setTwoToneColor 直赋） |
| uitest | `uitest/audit`（runner.go） | CaseReport +`Assertions []AssertionEvidence`（逐断言 kind/value/ok/skip） | V2 报告明细必查落地：pass 用例也落证据值（旧报告仅 status 无法核读断言真求值） |
| uitest | `uitest`（run.go） | waitForPresents 新内部函数；injectHover/injectClick 改等呈现帧（行为修订） | 状态改变注入等 Presents（上屏可观测信号）而非 Frames（构建）——快照新鲜度 flake 根因修（DEV_MODE V13） |
| uitest | `uitest/fingerprint`（fingerprint.go） | WriteBaseline 自建目录 | 新组件首播种不再因目录缺失红 |
| scripts | `scripts/spectools`（api_audit.go） | Func./Options. 标注分支 + 多 props 文件主 struct 定位 | 函数型/配置结构型 API 消费链对账；多组件 props 文件（IconProps+IconCardProps）取含主 struct 者 |
| scripts | `scripts/spectools`（specgen.go） | 骨架键名 tokenDefaults/styleFns（camelCase 修） | 旧 snake_case 产物 schema 校验红 |
| kit 示例 | `examples/kit/icon` |窗 v2 重写（doc.Page 五件套+fixtures 单源 20+842+API 表 13 行+fp/restyle 车道）；specauto v1 退役 | 第三个 🟩 v2 组件；官方 DOM 对账 20 行 0 红（fp_restyle.go 新，嵌套 span 矩形去重） |

## 2026-11-22 修订（三家暗色/紧凑用例回填轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| uitest | `uitest`（run.go） | `ThemeTokens(name)` 新；`RunHeadless`/`RunReal` +themeName 参数（接口全量切换）；MoveOut/ScrollTo/Wheel 等呈现帧（行为修订，V13 扩全族） | 四主题车道；滚动/状态改变注入等 Presents（偏移变化判据，no-op 不等） |
| uitest | `uitest/audit`（case.go/runner.go） | Case +`Theme`；Runner +`Theme`；runCase given 前置先执行再取 colorDelta 基线（行为修订） | 用例主题门控；基线竞态根因修（given 前取基线读到滚动前帧） |
| uitest | `uitest/specprobe`（specprobe.go） | tokenField 硬编码白名单→反射通用映射（行为修订） | camelCase→Tokens 字段全量覆盖（旧白名单漏 fontSizeHeading*/marginXXS 致期望静默不解析） |
| kit 示例 | `examples/kit/{divider,typography,icon}` | -theme flag三车道通用 + fp 主题基线分文件；divider themeFor 手工覆盖**删除**（收敛算法派生） | 四象限×三主题：headless 12/12+真窗 12/12+fp 12/12 全绿 |
| kit 示例 | `examples/kit/*/spec.json` | G-08 主题用例 +9 + 暗色真窗像素 +3；23 处字面量期望 token 化；主题敏感像素用例 default 门控 | schema case.theme 字段（enum 含 default） |

## 2026-11-22 修订（Tag v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tag_props/tag_theme/tag_render/tag_state/tag_widget 新） | Tag/CheckableTag/CheckableTagGroup 全家族公开 API | TagProps（variant/color/closable/closeIcon/onClose prevent/disabled/href+OnLinkClick/Styles/MotionEntrance/TrackID）；CheckableTagProps 完全受控；GroupProps 单/多选×受控/非受控；ResolveTag/ResolveCheckableTag/GroupToggle/GroupChecked fact 面 |
| theme | `ui/theme`（algorithm.go） | `OnBackground`/`WithLightness`/`BlendAlphaColor` 公开 + Tokens +ColorInfoBg/ColorInfoBorder/ColorBorderDisabled | FastColor.onBackground 合成/HSL l=0.95 自定义色底/getAlphaColor 反解；三官方 map token 补全（黄金对账 133 字段） |
| kit | `ui/kit`（track.go） | `TrackNode`/`UntrackNode` 公开 | 测量原语 render 层面（组件内部锚：close 热区/Group 选项） |
| kit | `ui/kit`（window.go） | `Window.Rebuild` 公开 + pageScrollable 跳 detached | 宿主受控翻指针后刷 props 流（Flutter 宿主 setState 等价）；detached viewport 泄漏防护 |
| kit | `ui/kit`（widget.go/element.go/state.go/widgets_components.go） | renderChildUpdater 接口 + singleChildElement.refreshRender updater 分支 + StateWithUpdate.DidUpdateWidget(old,next)（签名全量切换）+ ScrollView.updateRenderChild | **viewport 持久化修复**：祖先刷新不再重建 viewport（scroll 状态存活+命中同步+Scrollable 不泄漏）；受控 props 流到 State |
| uitest | `uitest`（run.go） | WaitFor 通用 frames:N + ms:N（行为修订） | 旧只认 frames:30 其余落 3 帧——动画时长等待假红根因 |
| scripts | `scripts/spectools`（api_audit.go） | Struct.Field 通用标注面（props 文件任意导出 struct） | 组件家族多 Props 对账（Tag 四 struct；旧只认主 Props） |
| kit 示例 | `examples/kit/tag`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 + scroll_rebuild 回归守卫 | 第四个 🟩；官方对账 355 行 0 红 |

## 2026-11-22 修订（Badge v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（badge_props/theme/render/state 新） | Badge/Ribbon 公开 API | BadgeProps（count/dot/status/color/size/overflow/showZero/offset/title/text/Child+ChildW/H/Styles/Href+OnLinkClick）；RibbonProps（text/color/placement/Child）；ResolveBadge/ResolveRibbon fact 面 |
| kit | `ui/kit`（interactive_widget.go 新） | `Interactive` widget 原语 | GestureDetector 语义 widget 面（链接徽标/可点击件复用） |
| theme | `ui/theme`（algorithm.go） | `ParseCSSColor` 公开 | hex/rgb/rgba/hsl/hsla/hwb 全 CSS 色语法（FastColor 等价；官方 colorful hsl/hwb 真值） |
| kit 示例 | `examples/kit/badge`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第五个 🟩；官方对账 125 行 0 红 |

## 2026-11-22 修订（Avatar v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（avatar_props/theme/state 新） | Avatar/AvatarGroup 公开 API | AvatarProps（shape/size/sizeNum/icon/children/SrcBuf/gap/onError/Styles）；AvatarStyles（Bg/Color）；ResolveAvatar/AvatarTextScale/ResolveAvatarGroup；square radius=borderRadius token（不随数值尺寸变） |
| kit 示例 | `examples/kit/avatar`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第六个 🟩；官方对账 51 行 0 红；fixtures 精确镜像官方 demo |

## 2026-11-22 修订（Card v2 新组件闭环轮——第七个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`DrawRoundRectShadow`（函数） | Flutter 标准（Impeller spot 模型）圆角矩形投影门面：render.Canvas.DrawShadow 已在 Canvas 接口（P4.1），kit/组件侧由此统一走标准阴影，不再手写近似；elevation 逻辑像素、色传 0.25 spot 系数前值（黑 0.64→有效 0.16） |
| kit | `ui/kit`（card_props/theme/render/state 新） | Card/CardGrid 公开 API | CardProps（Title/Extra/ExtraHref/OnExtraClick/Actions/Bordered/Variant/Hoverable/Size/Type/Loading/Children/Body/Meta/W/H/Styles/TrackID）；CardMetaProps（Title/Description）；CardStyles（HeaderBg/BodyBg/BorderColor 类型化 C11）；CardGridProps；DefaultCardProps/DefaultCardGridProps；ResolveCard/ResolveCardGrid→ResolvedCard/ResolvedCardGrid；BuildCard(ctx,props,face)→CardInstance（Outer/Size/updateProps 实例模式） |
| kit | `ui/kit`（theme tokens） | +ColorFillAlter/ColorTextDescription/BoxShadowCard | alias 层三 token（algorithm.go applyAlias），officialMap 黄金对账同步进三字段 |
| kit 示例 | `examples/kit/card`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第七个 🟩；官方对账 22 行 0 红（variant×type 签名匹配）；fixtures 11 card+3 grid 单源 |
| kit | `ui/kit`（widgets_components.go） | −SpaceBetween（未接线删除） | 本轮曾为 card head 新增，render 实例模式后零消费者，按实现冗余删除 |

## 2026-11-22 修订（Empty v2 新组件闭环轮——第八个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`ParseSVGPath`（函数） | render.ParseSVGPath 薄转发：组件内置矢量插图（path-d verbatim）直绘通道，无位图回程 |
| kit | `ui/kit`（empty_props/theme/image/widget 新） | Empty 公开 API | EmptyProps（Image 内置矢量枚举/Description/DescriptionSet/Footer/Styles/TrackID）；EmptyStyles（RootBg/RootRadius/ImageHeight/DescriptionColor/FooterMarginTop）；EmptyImageDefault/EmptyImageSimple 常量；ResolveEmpty；内置插图 painter（path-d verbatim+包级缓存） |
| kit | `ui/kit`（theme tokens） | +OpacityImage | seed opacityImage=1（官方黄金对账进 officialMap） |
| kit 示例 | `examples/kit/empty`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第八个 🟩；官方对账 12 行 0 红 0 unmatched |

## 2026-11-22 修订（Result v2 新组件闭环轮——第九个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（result_props/theme/image/illustrations/widget 新） | Result 公开 API | ResultProps（Status 七态/Icon/Title/SubTitle/Extra/Children/Styles/TrackID）；ResultStyles（IconColor）；ResultStatus* 七常量；ResolveResult+resultImageFit；404/500/403 插画 tsx verbatim 矢量数据（160 glyph）+painter |
| kit | `ui/kit`（widgets.go） | +`TextLineHeight`（TextOption） | 显式 CSS 行高倍率（heading 面 Result title 等；LabelProps.LineMult 透传） |
| kit | `ui/kit`（theme tokens） | +LineHeightHeading1/2/3 | genFontSizes heights[4..6]（heading 阶梯行高；官方黄金对账进 officialMap） |
| kit 示例 | `examples/kit/result`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第九个 🟩；官方对账 33 行 0 红 0 unmatched |

## 2026-11-22 修订（Statistic v2 新组件闭环轮——第十个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（statistic_props/theme/widget 新） | Statistic/StatisticTimer 公开 API | StatisticProps（Value any/Precision 三态/GroupSeparator/DecimalSeparator/Prefix/Suffix/Formatter/loading/Styles）；StatisticTimerProps（ValueMs/Format date-engine token HH/mm/ss/D/H/m/s/Type countdown·countup/RunningSet 演示冻结/OnFinish/OnChange）；FormatStatisticValue/FormatStatisticTimer；ResolveStatistic |
| kit 示例 | `examples/kit/statistic`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十个 🟩；官方对账 26 行 0 红（段式配对含 skeleton 段计数） |

## 2026-11-22 修订（Descriptions v2 新组件闭环轮——第十一个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（descriptions_props/theme/widget 新） | Descriptions 公开 API | DescriptionsProps（Title/Extra/Bordered/Column/Layout/Size/Colon 三态/Items/Styles/TrackID）；DescriptionsItem（Label/Content/ContentWidget/Span）；ResolveDescriptions+splitDescriptionsRows；等分 flex 行=官方 table fixed 像素等价 |
| kit 示例 | `examples/kit/descriptions`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十一个 🟩；官方对账 42 行 0 红（段式配对） |

## 2026-11-22 修订（Timeline v2 新组件闭环轮——第十二个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（timeline_props/theme/widget 新） | Timeline 公开 API | TimelineProps（Mode 三态/Pending/PendingDot/Reverse/Items）；TimelineItem（Color 四态/Content/ContentWidget/Dot 图标名/Label/Loading）；ResolveTimeline+TimelineItemColor；head 列 Column flex（dot 固定+rail 吃满行高=官方 tail 语义） |
| kit 示例 | `examples/kit/timeline`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十二个 🟩；官方对账 10 行 0 红 0 unmatched |

## 2026-11-22 修订（Image v2 新组件闭环轮——第十三个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（image_props/theme/widget 新） | Image 公开 API | ImageProps（SrcBuf 内存缓冲/FallbackBuf/Width/Height/Alt→debug 消费/Placeholder 垫层/Preview 面挂账/Styles.Radius）；ResolveImage 尺寸推导；RenderImage 节点+error→fallback 链 |
| kit 示例 | `examples/kit/image`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十三个 🟩；官方对账 6 行 0 红 0 unmatched；缓冲程序生成（禁图资产落法） |

## 2026-11-22 修订（Alert v2 新组件闭环轮——第十四个 🟩，F1 展示批量收官）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（alert_props/theme/widget 新） | Alert 公开 API | AlertProps（Type 四态/Title/Description/ShowIcon/Icon/Closable/CloseText/Variant/Action/OnClose/Styles/TrackID）；AlertType*/AlertVariant* 常量；ResolveAlert 四态色映射+AlertDefaultIconName；close=Interactive 真交互+TrackedRect 独立锚 |
| kit 示例 | `examples/kit/alert`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十四个 🟩；官方对账 37 行 0 红（段式配对）；closable 点击真窗断言 |

## 2026-11-22 修订（K6 引擎洞根修轮——RenderBox tight child 约束 opt-in）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（box.go） | +`RenderBox.TightChild`（导出字段） | Layout 时 FixedW/H>0 对 child 传 tight(固定-pad) 约束（Flutter SizedBox tighten 语义）；opt-in（NewSizedBox 启用）——默认 loosened 保嵌套视口/滚动宿主可用空间语义 |
| kit | `ui/kit/alert_widget.go` | Alert root 切铺满 | section flex:1 + close 贴右缘（K6 通后官方块级语义达成） |

## 2026-11-22 修订（Rate v2 新组件闭环轮——第二十个 🟩，F2 第五件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（rate_props/theme/render/state 新） | Rate 公开 API | RateProps（Value/ValueSet 三态/DefaultValue/Count/AllowHalf/AllowClear·AllowClearSet/Disabled/CharacterIcon·CharacterText·CharacterIconsByIndex·CharacterTextsByIndex 四态字符面/Size 三档/OnChange/Styles.StarColor·StarBg）；ResolveRate 官方 prepareComponentToken verbatim（starSize=controlHeight*0.625 三档/starColor=yellow6=pal[5]/starBg=colorFillContent）+RateStarStep 半区命中解析+ColorHex/ColorRGBA 序列化门面；RateInstance 三层 opacity 活态（bg/active/左半 clip） |
| behavior | `ui/kit/internal/behavior` | +OnTapAt/HitPoint/ObserveTapAt | InteractiveRegion 命中点通道（arena-winning tap 携 region-local 命中点——组合面控件按坐标解析语义：Rate 半区命中/Slider 吸附共用）；ObserveTapAt 为 test 门面 |
| kit 示例 | `examples/kit/rate`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第二十个 🟩；官方对账 24 行 0 红 0 unmatched（starColor rgb(250,219,20) 同源/large 行盒 25.88=anticon inline line-box DIFF-007 豁免）；坑记档：Color fact 对非 token 期望须保留 Color 结构体（"#..." 期望被 resolveExpectValue 转 Color）/半透明 fill 色用 rgba 串（hex 丢 alpha）/per-theme 几何阶梯需 theme 门控（compact starSize 17.5 中心点击=星 4） |

## 2026-11-22 修订（Radio v2 新组件闭环轮——第十九个 🟩，F2 第四件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（radio_props/theme/render/state 新） | Radio 公开 API | RadioProps（Checked/CheckedSet 三态/DefaultChecked/Disabled/Label/Value/Button/BtnFirst·BtnLast 位次旗标/OnChange/Styles.DotColor·LabelColor）；RadioOption/RadioGroupProps（Options/Value·ValueSet/DefaultValue/Disabled/ButtonStyle outline·solid/OptionType default·button/Size 三档/OnChange）；ResolveRadio 官方 prepareComponentToken verbatim（radioSize=fontSizeLG、dotSize=-(4+lineWidth)*2 非 wireframe）+ResolveRadioButtonFace（三档高/圆角/内距+outline/solid 消费+位次圆角）；RadioInstance 实例模式（圆盒/圆点/按钮面读活态零重建）+radioGroupState selectOption 单值 |
| rendering | `ui/rendering/draw.go` | +FillRRectRadii/StrokeRRectRadii | per-corner 圆角 rrect 填充/描边门面（render.NewRRectRadii 薄转发——Radio.Button 组内首尾圆角语义；官方 border-start/End-radius 面） |
| theme | `ui/theme` | +ControlItemBgActiveDisabled | 官方 alias.ts:99=colorFill 派生；黄金对账进 officialMap（Radio.Button checked-disabled 底色） |
| kit 示例 | `examples/kit/radio`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十九个 🟩；官方对账 20 行 0 红 0 unmatched（large 首钮 TL/BL=8 radiusLG 读数；单选组合 icon 组合卡 DIFF-002 豁免）；checkbox 四主题指纹重播种（卡过滤修复后窗内容变化合法重播种）+冷缓存首跑栅格抖动复跑 3/3 绿放行记档 |

## 2026-11-22 修订（Checkbox v2 新组件闭环轮——第十八个 🟩，F2 第三件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（checkbox_props/theme/render/state 新） | Checkbox 公开 API | CheckboxProps（Checked/CheckedSet 三态/DefaultChecked/Indeterminate/Disabled/Label 文本等价/Value/OnChange/Styles.BoxBg·BoxBorderColor·LabelColor/TrackID）；CheckboxOption/CheckboxGroupProps（Options/Value·ValueSet/DefaultCheckedValues/Disabled/OnChange）；ResolveCheckbox 官方 genCheckboxStyle verbatim（box=controlInteractiveSize、勾笔 lineWidthBold、半选 fontSizeLG/2、文案 paddingXS、组列距 marginXS）+CheckMarkSegs 折线；CheckboxInstance 实例模式 + checkboxGroupState toggleOption 值列表（受控不落库） |
| kit 示例 | `examples/kit/checkbox`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十八个 🟩；官方对账 42 行 0 红 0 unmatched（勾笔 ::after 5.7×9.14/半选 8px 方块逐位）；坑记档：字符串替换改 fixture 时括号数错位静默失配（cb#7 活值镜像/cb#9 TrackID 两处）——python 批量改码必须核对替换命中数 |

## 2026-11-22 修订（Switch v2 新组件闭环轮——第十七个 🟩，F2 第二件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（switch_props/theme/render/state 新） | Switch 公开 API | SwitchProps（Checked/CheckedSet 三态受控+value 别名合并/DefaultChecked 三态+defaultValue 别名合并/CheckedChildren/UncheckedChildren 文本等价/Disabled/Loading mergedDisabled/Size medium+small（legacy default 同 medium）/OnChange/OnClick/Styles.TrackBg/TrackID）；SwitchSize* 常量；ResolveSwitch 官方 prepareComponentToken verbatim（trackHeight=fontSize×lineHeight、padding=2 固定、innerMin/Max=handle/2 与 handle+padding×3）+MeasureSwitchTrackWidth 单一来源；SwitchInstance 实例模式（region 五态机+状态解析油漆：轨道四态底/把手位/按压 -30% 拉伸/文字摆位活移零重建；loading 把手 spinner 静态油漆） |
| kit 示例 | `examples/kit/switch`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十七个 🟩；官方对账 42 行 0 红 0 unmatched（medium loading 图标根字号 14/small 9 DOM 实证）；样式类 demo antd-style 不可 bundle（Empty 轮同坑）走 demo 子集提取 |

## 2026-11-22 修订（Button v2 新组件闭环轮——第十五个 🟩，F2 开门件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（button_props/theme/render/state 新） | Button 公开 API | ButtonProps（Color 三主色/Variant 六态/Size 三档/Disabled/Loading/Block/Ghost/Icon/IconPlacement/AutoInsertSpace 三态/OnTap/Styles/TrackID）；ButtonVariant*/ButtonColor*/ButtonSize* 常量；ResolveButton color→三元组+variant 消费矩阵 verbatim；ButtonInstance（region 五态机+状态解析油漆零重建） |
| kit | `ui/kit`（theme tokens） | +PaddingContentHorizontal/PaddingContentVerticalSM/PaddingContentHorizontalLG/ColorTextLightSolid | 官方 alias 派生（sizeLG/sizeXS/colorWhite），黄金对账进 officialMap |
| kit 示例 | `examples/kit/button`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十五个 🟩；官方对账 25 行 0 红 0 unmatched（ghost 组合语义实证） |

## 2026-11-22 修订（Skeleton v2 新组件闭环轮——第十六个 🟩，F5 落地）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（skeleton_props/theme/render/state 新） | Skeleton 公开 API | SkeletonProps（Loading/Active/Avatar/Title 三态/Paragraph 三态/Round/TitleWidthPct/ParagraphRows/Children/Styles/TrackID）；SkeletonStyles（Bg）；ResolveSkeleton 官方 defaults verbatim；SkeletonInstance（avatar 圆+title 条+paragraph 行布局） |
| kit | `ui/kit`（theme tokens） | +ColorFillContent | 官方 alias colorFillSecondary 派生（黄金对账进 officialMap） |
| kit 示例 | `examples/kit/skeleton`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第十六个 🟩；loading 面解锁（Card/Statistic/Alert loading face 可接） |
