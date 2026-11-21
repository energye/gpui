# 组件库域公开 API 总账（ui/kit + ui/rendering + uitest）

> **地位**：AGENTS.md「API 文档同步纪律」所指的**组件库域总账**——`ui/kit`、
> `ui/rendering`、`uitest`（独立测试包）三处公开 API 逐条记账（分类/签名/接线
> 状态/来源 commit）。机器校验：`apidoc` 目前只覆盖 render/engine 两域；ui 域
> 机器覆盖列为阶段 2 工单，未覆盖期间靠本表人工维护 + 评审抽查。
> **零侵入归位（2026-11-21）**：测试机器（specprobe/audit）全部迁 `uitest/` 独立包；
> ui/kit 与 ui/rendering 不含测试专用 API；窗口注入/快照/滚动定位 = 窗口平台能力
> （生产语义，自动化/远程/无障碍共用）。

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
