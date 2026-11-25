# 组件 1:1 复刻完整性验证模板（Button 样板）

> 地位：**组件 1:1 复刻"怎么验才算完整"的方法模板**（参考/方法，非单一真源）；本文件管"四面完整性验证的可执行步骤 + 判定标准 + 样板结果"，不管：干法流程（→COMPONENT_DEV_MODE）、状态（→PROGRESS）、产品真值（→docs/antd/<comp>.md）、机器规格（→spec.json）。
> 权威级：方法参考（依 DEV_MODE §2.4 四象限 / §6.8 六源对账）。
> 更新触发：验证方法/工具/判定标准变更；新组件按此补齐验证后回填样板。

## 0. 为什么要这份模板
`-fp check` 是**我方自比（不回归）**、`--audit` 是我方用例自洽——二者都**不等于"和官方 1:1"**（DEV_MODE §2.5.F）。本模板把"1:1 完整性"拆成**四象限 + demo 清单**，每面都用**官方真值当基准做数值 diff**，杜绝"一直错但一直绿"。Button 作首个样板。

## 1. 官方真值采集（机器，禁截图）
```bash
export GOROOT=/home/yanghy/app/energy/go; export PATH=$GOROOT/bin:$PATH
# token 层（4 主题 535 token）
go run ./scripts/spectools styletruth --tokens
# 官方 DOM 计算样式（挑核心 demo，规避缺依赖的 demo）
go run ./scripts/spectools styletruth --component button \
    --demos basic,size,danger,ghost,disabled,loading --theme default
#   → examples/kit/button/testdata/official_dom_default.json（每元素 computed：bg/color/border/height/padding/font/radius...）
# 官方 API/结构：ingest 即时提取 + __snapshots__
go run ./scripts/spectools ingest --component button
```

## 2. 我方真值
- 值面：`Resolve<Comp>(seed, props)` 的几何/色（`ui/kit/<comp>_theme.go`）。
- 画/布局面：真窗帧（禁图，取数值指纹）+ `kit.TrackedRects` 矩形表。
- 交互面：`--audit` 真窗注入断言。

## 3. 四面 diff（每面都要"对官方"，不是自比）
| 象限 | 官方真值 | 我方 | 判定 |
|---|---|---|---|
| API 面 | official api 逐行 | `spectools api-audit` 三态 | implemented / diff(**必挂 DIFF-x 或补实现**) / absent(**0**)；props 空壳=红 |
| 视觉形态 | styletruth computed（bg/color/border/height/padding/font/radius）+ DOM rect | Resolve 值 + TrackedRects | 逐项数值 diff（容差内=对齐；超=缺陷，定位 file:line） |
| 交互行为 | 官方行为（click/hover/active/disabled/loading/keyboard/focus/浮层） | `--audit` 真窗注入用例 | 每个交互都要有真窗断言；缺=未覆盖 |
| 动态效果 | 官方动效 | 逐帧差（D2） | 有动画逐帧差为真；静止零差 |
| demo 清单 | 官方 demo 全集 | 真窗入窗分区 | 逐个标注 已对齐 / 缺失(该做没做) / 不适用+理由 |

## 4. Button 样板实测结果（2026-11-25，default 主题）
- **API**：official 25 行 → **implemented 15 / diff 10 / absent 0**。diff 清单：`href,danger,htmlType,classNames,prefixCls,componentToken,wave,loadingIcon,shape,target`（各挂 DIFF-002/005/006/007）。→ 完整性未达 1:1（10 项未做）。
- **视觉**：height(32/40/24)、paddingInline(15/15/7)、fontSize(14/16)、fontWeight400、primary #1677ff、danger #ff4d4f、disabled bg rgba(0,0,0,.04)/text rgba(0,0,0,.25)、default bg #fff、link/ghost 色 ——**均与官方 computed 一致**。
  - **缺陷（已修 2026-11-25）**：默认/medium 圆角曾=8px、官方=6px（`ui/kit/button_theme.go` 由 `seed.RadiusLG` 改为 `seed.Radius`；large=8 / small=4 不变）。已重基线 6 个复用窗 fp（button/config-provider/form/masonry/table/transfer）+ button V9 四主题全绿。根因：`-fp` 自比把 8px 固化进基线、永久查不出——正是必须对官方 computed 对账的原因。
  - 未静态对账：hover/active 态色（computed 不取 :hover；需交互注入或源码核对）。
- **demo 清单**：官方 **23** 个 demo；入窗 7 个功能分区（语法糖/危险/幽灵/禁用/加载/尺寸/预设色）。缺失（该做没做，部分挂 DIFF）：`block、icon、icon-placement、color-variant、multiple、chinese-space、chinese-chars-loading、custom-disabled-bg、legacy-group` 等；`wave/component-token/linear-gradient/style-class/debug-*` 属 DIFF/不适用。
- **交互自动化（补强 2026-11-25）**：语法糖段新增 hover 反馈真窗（primary/default，colorDelta 22.346%/10.758%）、不可用段新增 disabled-no-op 真窗（primary/default，colorDelta 0.000 零变化）；原有点击回调/滚轮/静止零差已具。仍缺：active/press、键盘/focus、loading 旋转逐帧差。
- **动效**：`wave` 波纹 DIFF-007 未做；`loading` 的 spin 旋转是否逐帧差为真待核。

## 5. 判定与收口
- 达标 = 四面全绿 + demo 清单无"该做没做"（不适用须写理由）；任何差异必须 **DIFF 编号**（且登记在 spec.differences）或**补齐实现**。
- 修改共享组件（如 Button 被 6 窗复用：button/config-provider/form/masonry/table/transfer）→ 改后 **受影响窗 fp 重基线 + 全 V9**，重基线须记录为"有意变更"。
- 门禁命令见 DEV_MODE §2.5.D；本模板只补"对官方 1:1"这一层（默认每轮不跑的 styletruth/browserbase 对账在此显式执行）。

## 6. 复用方式（新组件）
复制 §1–§3 步骤到新组件；填 §4 样板表；把差异列成 DIFF 或修掉；达标才可标"1:1 复刻完成"（不同于 `🟩` 的"自洽"）。
