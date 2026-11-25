# 术语表 / 符号表（唯一真源）

> 地位：**术语/符号/口径的唯一真源**；本文件管：状态符号、1:1 口径、DIFF 编号、C11-A/B、门禁术语；不管：流程（→DEV_MODE）、状态（→PROGRESS）。
> 权威级：以本文为准（定义）。
> 更新触发：术语/口径/符号定义变更。

> 文档体系重构建立（2026-11-25）。状态符号、1:1 口径、DIFF 编号、能力/门禁术语**只在此定义**；其他文档一律引用本表，不在别处重新定义。

## 1. 组件状态符号（PROGRESS 行只用这 5 个）

| 符号 | 名称 | 含义 |
| --- | --- | --- |
| `⬜` | 未开 | 未动手（空目录=未建） |
| `🟡` | 进行中 | 有 WIP / 自动验收或官方读数未全绿（WIP 必须优先收口） |
| `🟨` | 待复核 | 自洽绿（旧口径 🟩）但无官方读数证据；补跑 0 红/0 unmatched 后转 🟩 |
| `🟩` | 绿（趋近零差异达标） | 机器门全绿（**含官方读数对账 0 红/0 unmatched**）+ roundgate/dockey 绿，且 `differences` 仅含 C11-B/平台真不可做 |
| `⛔` | 阻塞 | 依赖能力未建（登记于 CAPABILITY_ROADMAP，解除后回填） |

## 2. “1:1” 口径（2026-11-25 裁决：趋近零差异）

- **基准**：antd **6.5.1** 钉死。
- **达标定义**：外观数值容差内 + 能力语义一致 + `differences` **仅允许**：
  - `C11-B`（web 纯机制，桌面无对应物，见 §4），或
  - 平台真不可做（须给依据）。
- **不可接受**：把能力缺口（wave/href/RTL/异步校验/拖拽/全局 ctx 等）当差异长期挂账——它们属**必须清零**的能力前置（CAPABILITY_ROADMAP）。
- `🟩` 只表示“达标”，**不表示零差异**；官方一致以计算样式/rect/结构对账（非跨引擎逐像素）。
- **官方别名口径（2026-11-25）**：`back-top` 是官方 v6 已标 deprecated 的 `FloatButton.BackTop` 别名，按其官方口径并入 FloatButton.BackTop 验收，不单列文档/真窗；`qrcode` 目录是 `qr-code` 的别名，同此。

## 3. DIFF 编号

- 每组件内 `DIFF-00x` 自增；写入该组件 `spec.json.differences[]`，逐条含：`item / official / kit / why`。
- `why` 必须归入：`C11-B` / `平台` / `议题(待排期)`；`议题` 不得长期停留（进 CAPABILITY_ROADMAP）。
- api-audit 的 `diff:DIFF-xx` 必须在本组件 differences 中存在。

## 4. C11 二分（web 专属 API 处置）

- **C11-A 能力型（可功能化 → implemented）**：承载用户可感知外观/交互、只是 antd 用 CSS/HTML 表达者。做法=**类型化功能面**（typed Styles / Widget 插槽 / focusable / clipboard 类型 / 浮层挂载点 / a11y 面），**不实现 CSS/DOM**。
- **C11-B 机制型（平台差异）**：不承载独立能力、纯宿主机制（csp/prefixCls/data-*/DOM ref/CSS 级联/动画 play-state/wave CSS）。保持 diff 写依据。
- **判定铁律**：去掉该 API，用户能否感知差异？能→A；不能→B。再做“Flutter 对应物是什么？”（Theme/Container/FocusNode/ClipboardData…），答不出→B。

## 5. 能力 / 阻塞

- 组件依赖未建/未接线能力 → `spec.differences/gaps` 标「待回填（依赖 X）」；PROGRESS 行打 `⛔`；登记 `CAPABILITY_ROADMAP.md`。
- 能力补齐 → 按组件 spec 回补 → **重认证轮（V9）**。

## 6. 门禁 / 工具术语

| 术语 | 含义 |
| --- | --- |
| `-spec-auto` | headless 逻辑门（四主题） |
| `--audit` | 真窗审计（锚+frac 注入，退出码=失败数） |
| `-fp baseline/check` | 数值指纹：基线生成 / 对账（四主题 Δ=0） |
| `api-audit` | spec.api↔实现面三态（implemented/diff/absent；props-shell=红） |
| `coverage` / `validate` | spec 覆盖 / schema 校验 |
| `regression` | 全窗回归（真窗车道仅 `GPUI_REGRESSION_ISOLATED=1` 隔离环境） |
| `roundgate` | 校验最新轮次记录含四必填块（冗余复盘/根因与修复层/方案取舍/完美形态） |
| `dockey` | 文档体系门（见 README「文档门」） |
| V9 | 改已绿组件后的四主题重认证 |

## 7. 轮次与七步（引用 DEV_MODE）

- 六类轮次：新组件 / 缺口补齐 / 视觉对齐 / 性能整改 / 全局校准 / 基准升级（`COMPONENT_DEV_MODE §2.2`）。
- 七步：对标卡→用例先行(红)→实现→demo 窗→审计修绿→性能→回归·收敛·文档·提交（§2.3）。

## 8. 文档代号

`MP`=COMPONENT_MASTER_PLAN，`DM`=COMPONENT_DEV_MODE，`PROG`=PROGRESS，`LEDGER`=API_LEDGER，`CAP`=CAPABILITY_ROADMAP，`HIST`=HISTORY，`ISS`=ISSUES。

## 9. 声明式范式 W1-W7

- **单一定义锚**：`COMPONENT_DEV_MODE.md §2.1`（W1 不可变配置/W2 纯函数构建/W3 状态归 State/W4 渲染桥接/W5 元素树/W6 示例声明式/W7 单一范式）。其他文档涉及处一律引用此锚，不重复定义。
