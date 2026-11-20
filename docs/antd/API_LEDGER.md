# 组件库域公开 API 总账（ui/kit + ui/rendering + ui/kit/specprobe + ui/kit/audit）

> **地位**：AGENTS.md「API 文档同步纪律」所指的**组件库域总账**——`ui/kit`、`ui/rendering`、
> `ui/kit/specprobe`、`ui/kit/audit` 四个包的公开 API 逐条记账（分类/签名/接线状态/来源 commit）。
> 机器校验：`apidoc` 目前只覆盖 render/engine 两域；ui 域机器覆盖列为阶段 2 工单（见文末），
> 未覆盖期间靠本表人工维护 + 评审抽查。
> 记账纪律：新增/改签名/删公开 API 必须同批更新本表；状态标注可溯源（文件:行号 + commit）。

## 1. 锚机制（2026-11-21，0034298b）

| API | 位置 | 签名 | 状态 | 备注 |
| --- | --- | --- | --- | --- |
| AnchorKind | ui/rendering/anchor.go | `type AnchorKind uint8`（None/Interactive/Passive） | ✅ 生产（divider 三形态锚声明 e54b3a02） | 纯元数据，无 paint/hit 行为变更 |
| Base.SetAnchor / AnchorName / AnchorKind | ui/rendering/anchor.go | 方法（Base 内嵌即可用） | ✅ 生产 | |
| rendering.SetAnchor | ui/rendering/anchor.go | `func SetAnchor(n RenderObject, name string, kind AnchorKind)` | ✅ 生产 | nil 安全 |
| rendering.AnchorOf | ui/rendering/anchor.go | `func AnchorOf(n RenderObject) (string, AnchorKind)` | ✅ 生产 | |
| rendering.AnchorHit | ui/rendering/anchor.go | `struct{Name,Kind,Index,Rect}` | ✅ 生产 | Index=同名 DFS 构建序 |
| rendering.CollectAnchors | ui/rendering/anchor.go | `func CollectAnchors(root RenderObject) []AnchorHit` | ✅ 生产 | 逻辑偏移累计=hit-test 同坐标系 |
| rendering.ResolveAnchorPoint | ui/rendering/anchor.go | `func ResolveAnchorPoint(hits, anchor, index, fx, fy) (Point, bool)` | ✅ 生产 | index=-1=末个；frac 钳制 |
| kit.TagAnchor | ui/kit/anchor.go | `func TagAnchor(n RenderObject, name string, kind AnchorKind) RenderObject` | ✅ 生产（divider Build 内声明） | Build 输出可组合 |
| kit.AnchorTarget | ui/kit/anchor.go | `struct{Anchor,Index,Frac *[2]float64}` | ✅ 生产 | Frac 指针防零值歧义（C6） |
| kit.ResolveTarget | ui/kit/anchor.go | `func ResolveTarget(root, t) (Point, Rect, bool)` | ✅ 原子验证（audit runner） | 真窗接线在阶段 2 |
| kit.AnchorHits | ui/kit/anchor.go | `func AnchorHits(root) []rendering.AnchorHit` | ✅ 原子验证 | |

## 2. 断言集 v2（2026-11-21，0034298b + MinDelta 1993a805）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| specprobe.AssertionV2 | ui/kit/specprobe/assert_v2.go | ✅ 原子验证（15 类断言单测） | exists/absent/count/geometry/centeredIn/sideIn/color/colorRatio/colorDelta/borderWidth/borderColor/text/focus/overlay/scroll |
| specprobe.EvalV2 | 同上 | ✅ 原子验证 | Skip 语义：无快照=Skip 不假绿；缺描边=FAIL |
| specprobe.EvalContext | 同上 | ✅ 原子验证 | Root/Anchors/Snapshot/Baseline/Tokens/Focused/Overlays/ScrollY |
| specprobe 采样助手 | ui/kit/specprobe/sample.go | ✅ 原子验证 | regionAvgColor/regionColorRatio/regionMeanAbsDelta/scanBorderWidth/scanBorderColor/collectText |
| AssertionV2.MinDelta | assert_v2.go | ✅ 原子验证 | hover/按压反馈必须变化（G-03/G-04） |
| specprobe.ScriptEngine 注入后重建 | script.go | ✅（重建洞修复） | pointer/key 后 rebuild Subject |

## 3. 审计执行器（2026-11-21，0034298b）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| audit.CaseFile/Structure/Section/Case/Op/Then/Exemption | ui/kit/audit/case.go | ✅ 原子验证（8 假驱动测试） | spec.json 用例块模型 |
| audit.Driver | ui/kit/audit/driver.go | ✅ 接口冻结 | 真窗实现=阶段 2 divider 试点 |
| audit.Runner/Report/CaseReport | ui/kit/audit/runner.go | ✅ 原子验证 | 退出码=用例失败数；内置清理；证据帧 |
| audit 模板 | ui/kit/audit/template.go | ✅ 原子验证 | toggle/overlay-dismiss/disabled-no-op/select-open-close |

## 4. locale 机制（2026-11-21，1993a805）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| kit.LocaleTable / RegisterLocale | ui/kit/locale.go | ✅ 原子验证（4 单测） | 线程安全 |
| kit.LocaleText | ui/kit/locale.go | ✅ 原子验证 | lang 表→zh-CN 兜底→key 可见；{占位}模板；文案逐字镜像 antd zh_CN/en_US |
| 内置表 builtinZhCN/builtinEnUS | ui/kit/locale.go | ✅ | 组件接线随 F1+ 组件落地 |

## 5. 主题动效 token（2026-11-21，1993a805）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| Tokens.MotionEaseOutCirc…MotionEaseOutQuint（8 条） | ui/theme/tokens.go | ✅ 生产（黄金值测试钉死 seed_ant_test.go） | antd seed.ts 原文逐字 |

## 6. 机器覆盖缺口（阶段 2 工单）

- `scripts/apidoc` 只扫 `render/`、`engine/` 两域；**ui/kit、ui/rendering、specprobe、audit 无机器覆盖**。
- 工单：apidoc 增加 `ui` 域扫描（kit+rendering 顶层符号 + specprobe/audit 导出面 vs 本表核对），非零退出=漏记账。
- 过渡期纪律：本表人工维护，评审抽查签名一致性。

## 修订表

| 日期 | 修订 |
| --- | --- |
| 2026-11-21 | 初版：收录锚机制/断言集 v2/audit/locale/easing token 五批公开 API（0034298b、1993a805、e54b3a02） |
