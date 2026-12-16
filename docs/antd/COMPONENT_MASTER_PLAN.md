# 组件库开发总计划(首要目标)

> 声明式范式 **W1-W7** 规范单一归口 = `COMPONENT_DEV_MODE.md §2.1`；本文件所涉描述以彼为准（冲突以 DEV_MODE 为准）。

> **地位**:本计划管**总目标、官方六源镜像定义、组件清单、波次**。开发模式(立项/实现/
> 验收/回归的干法)一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 为唯一真源,
> 两处冲突以 DEV_MODE 为准;波次与逐组件状态以 `PROGRESS.md` 台账为准。
> 立项:2026-11-20;模式收编:2026-11-21(v1 spec 形态退役,见 §3/§8 换代波次)。spec 格式:**JSON**。

---


> **地位/管什么**：见 README 真源层级表；本文件**非组件产品真值**（产品真值→docs/antd/<comp>.md）。

## 1. 首要目标(一句话)

把全部 UI 组件做到 **与 antd 6.5.1 官方完全一样**(版本钉死,不随官方目录升级漂移;
外观逐项对齐官方(数值指纹容差内对账,§3)、能力语义 1:1 复刻),每个组件一份 **JSON spec** 完整记录其全部外观与功能,
每个组件 **一个独立真窗** 通过 **spec 全自动验证**——机器判 PASS/FAIL,**无人工签字环节**(基线=数值指纹自动生成与对账,§3)。

**"完全一样"由"无未声明的差异"定义**:任何做不到 1:1 的点必须写入 spec 的
`differences` 并给出原因;没有声明过的差异 = 缺陷。
**"100% 正确"的口径 = 全自动验收全绿**(spec↔官方完整形态(ingest 即时提取)双向对账全绿 +
四象限全绿(DEV_MODE §2.4) + `--audit` failed=0 + 性能四阈值达标)——门禁说了算,不靠人眼。

**范式硬要求(2026-11-20 起)**:组件设计与使用 **对齐 Flutter 声明式**——
Widget 是不可变配置、`Build(ctx)` 纯函数产出子 Widget 树、状态走
`StatefulWidget.State + SetState→rebuild`、示例层声明式组合;
**命令式 Instance 形态废弃,存量组件(Icon/Typography/Divider 及 G 大件)重写**(§3)。

---

**1:1 口径（2026-11-25 裁决：趋近零差异）**：`differences` **只允许**「C11-B（web 纯机制，桌面无对应物）」与「平台真不可做（给依据）」；能力缺口（wave/href/RTL/异步校验/拖拽/全局 ctx 等）**不得以挂账充当差异，必须按 CAPABILITY_ROADMAP 清零**。`🟩` 仅当差异集 ⊆ 上述两类。

## 2. "全部"的定义(官方六源镜像)

spec 的输入源 = **官方组件目录的全部信息面**,六个源缺一不可。
漏掉官方任何一条(一个 API、一个 demo、一条样式规则、一个语义节点、一条测试断言、
一个状态组合)= spec 不完整,覆盖校验红。

| # | 官方信息源 | 位置 | 镜像为 spec 的 |
| --- | --- | --- | --- |
| 1 | **API 全表** | `index.zh-CN.md` API 表(类型/默认值/版本/废弃标记逐行) | `spec.api[]`(逐行 1:1,含 deprecated) |
| 2 | **全部 demo** | `components/<name>/demo/*.tsx`(每个 demo = 官方认可的行为场景) | `spec.demos[]`(逐个场景:行为断言 + 外观快照) |
| 3 | **全部样式规则** | `components/<name>/style/index.ts`(每个类选择器、每条 CSS、每个 token,含伪类/子选择器/组合态) | `spec.styleRules[]` + `spec.tokens[]`(逐条映射为探针断言) |
| 4 | **Semantic DOM 全部** | `_semantic.tsx` / 语义化结构文档(root/rail/content 等内部节点) | `spec.semanticDom[]`(每个节点外观断言) |
| 5 | **官方测试全部** | `components/<name>/__tests__/*.test.tsx`(每条断言 = 官方定义的行为契约) | `spec.behavior[]`(逐条映射,或声明桌面不可验证+原因) |
| 6 | **状态空间全部** | 文档示例 + 样式态(hover/active/focus/disabled)× 参数空间 × 主题(light/dark/compact)× RTL | `spec.stateMatrix`(笛卡尔积 + 显式 exclude + 原因) |

**覆盖判定(机器校验,双向,漏即红)**:
- 六源由 `spectools ingest` **即时机器提取**（不落示例目录——示例目录唯一
  验收文件 = spec.json；2026-11-21 收敛）,作为对账基准——**对账的"官方侧"是
  机器提取的完整形态清单,不是人肉读文档**;
- spec ↔ 官方完整形态(**ingest 即时提取,不落示例目录——示例目录唯一验收文件
  = spec.json**)双向逐条对账:漏官方行=红、spec 冗余行=红、样式漏选择器=红;
- 全量盘点基线(2026-11-21 ingest 实测):API **2119** 行 / demo **1125** /
  选择器 **2538** / 组件 token **806** / 测试用例 **3074** / 动效 **85** / 语义节点 **258**。
- **官方别名目录(2026-11-25 声明)**：`back-top` 为 v6 已标 deprecated 的 `FloatButton.BackTop` 别名，
  `qrcode` 为 `qr-code` 别名；二者不单列产品文档/真窗，按其官方口径并入正式组件验收（见 GLOSSARY §2）。

### 2.1 声明式范式(硬,Flutter 对齐)

| 规则 | 要求 | 对应 Flutter |
| --- | --- | --- |
| W1 不可变配置 | Widget = 纯数据 struct,构造后不改;更新 = 新 Widget 传 `Update` | immutable Widget |
| W2 纯函数构建 | `Build(ctx)` 只读 ctx/props/State,返回子 Widget 树;禁止在 Build 里改状态/摸 RenderObject | build() |
| W3 状态归 State | 可变状态只存在于 `StatefulWidget.CreateState()` 的 State;`SetState` 触发标脏重建 | setState |
| W4 渲染桥接 | 组件只组合 Widget;RenderObject 仅经 RenderObjectWidget 桥接层创建,组件代码禁止直接持有/改节点 | RenderObjectWidget |
| W5 元素树驱动 | mount/update/rebuild/unmount 由 Element 树统一管理(既有 ui/kit/element.go) | Element |
| W6 示例声明式 | 示例 = `Build(ctx)` 返回 Widget 树 + `SetState` 更新;禁止示例里 new Instance/摸节点 | demo 组件 |
| W7 单一范式 | 全库只有声明式一种组件形态;命令式 Instance API(Mount/SetState/直接持节点)废弃 | — |

**存量判定(2026-11-20 复核)**:现有 Icon/Typography/Divider 均为
"声明式外壳 + 命令式 Instance 混合"(Instance/Mount/SetState/直接持节点),
大件 G1-G8 同为 Instance 形态——**全部不满足 W1-W7,按 §3 阶段 1 重写**。

---

## 3. spec JSON 规范(v2,2026-11-21 换代)

**位置**:**`examples/kit/<name>/spec.json`**(每组件一份,UTF-8,与该组件的
示例窗同目录——spec、窗、基线、需求文档四位一体)。
**schema 校验**:`scripts/spectools validate`(schema v2)。

**v2 = 一份 spec.json 三块**(v1 的 variants/matrix/assertions[]/behavior[] 形态
随试点重做退役,不留双轨):

1. **六源镜像块**:api/semanticDom/demos/styleRules/tokens/a11y/notes 逐条
   镜像官方完整形态(`spectools ingest` 即时提取),双向对账(§2);
2. **对标卡块**:状态矩阵/几何/交互规则/demo 覆盖表/缺口清单(DEV_MODE §3);
3. **用例块**:structure/sections/cases——target 用**定位锚 + frac 相对坐标**
   (铁律:禁绝对坐标,v1 `pixel:(x,y)` 原语废弃)、when 操作集、then 断言集
   (DEV_MODE §6.3)、交互模板、G 系列通用用例、豁免表(DEV_MODE §6)。

**基线角色(2026-11-21 定稿,2026-11-25 修正)**:基线 = **数值指纹**（我方真窗帧→分区色值网格/墨迹占比/TrackedRects 矩形表，数字自比回归）；**与官方一致另走官方读数对账**（getComputedStyle 计算样式/token + getBoundingClientRect 矩形 + DOM 树 ↔ 我方 Resolve/TrackedRects/节点树，0 红/0 unmatched）。全自动,**无截图、无人工签字**;日常门禁 = 三层可执行断言(DEV_MODE §10)。

**differences**:与官方差异声明(无声明差异=缺陷);每条必须带官方依据的原因。

**人类文档**:`docs/antd/<comp>.md` 保留叙述层(官方来源说明、桌面映射说明、
差异声明的展开),并在头部声明与 `spec.json` 的对应关系。
`spectools docsync` 校验 md 声明的对照表与 JSON 一致(防漂移)。

---

## 4. 开发驱动(spec 是开发与校验的共同输入)

开发流程(对标卡 → 用例先行 red → 实现 → 审计修绿 → 性能验证 → 回归 → 收尾,
七步闭环)与用例生成规则(G 系列/S 系列/补充维度/受控回调证据/豁免表/组合场景)
**一律按 [DEV_MODE](COMPONENT_DEV_MODE.md) §2.3/§6.7 执行**,本节不另立流程。

官方完整形态(`spectools ingest` 即时提取)是对标卡的提取源与双向对账基准;
spec 是实现的驱动源:用例先行让断言先红,实现只填引擎逻辑。

## 5. 验证流水线(每组件一个独立真窗)

### 5.1 窗口模式(按 DEV_MODE §9)

- **单窗审计**:`--audit`——用例为主(TrackedRect id+frac 定位),启发式兜底标 heuristic,
  每 case pass/fail/evidence,失败自动落前后证据帧,**退出码=用例失败数**;
- **headless 逻辑门禁**:`-spec-auto` 并存,跑 L4 数值层(fact/geometry/token);
- **基线**:数值指纹自动生成+对账(DEV_MODE §6.8/§10),无人工签字,
  日常门禁走三层可执行断言;
- 一窗一组件、白名单组成、retained 策略等窗硬规照旧(AGENTS.md);
  **组合验证窗独立类别**(DEV_MODE §6.7-6),不占组件真窗白名单口径。

### 5.2 门禁命令(统一)

```bash
go run ./examples/kit/<name> --audit               # 真窗审计,退出码=失败数(建成后)
go run ./examples/kit/<name> -spec-auto            # headless 逻辑门禁(L4)
scripts/spectools validate --spec examples/kit/<name>/spec.json   # schema v2
scripts/spectools coverage                          # spec↔官方完整形态双向对账总账
scripts/spectools regression                        # 全窗聚合回归(建成后)
```

无过渡期（2026-11-21 裁决）：旧验收制（`-auto-only` 门禁、PNG/Golden 基线、
探针/墨量验收）**已废止**，历史实现组件一律按 v2 重认证（重认证 = spec v2 三块 +
双车道 `--audit`/`-spec-auto` + api-audit 三态对账）；重认证前 = 未验收状态，
旧门禁绿不构成任何验收证据。

---

## 6. 底层修改全量回归(硬)

**触发条件**:组件开发过程中,凡修改组件库底层——`ui/theme`(seed/token)、
`ui/kit/internal/*`(prim/behavior/scope/gate)、`ui/rendering`、`render`、
`ui/scheduler`、`ui/platform` 交互路径——必须**全量回归所有已实现组件**:

1. **跑法**:`spectools regression` 全量(headless 车道全窗 spec-auto;
   真窗车道走隔离环境 `GPUI_REGRESSION_ISOLATED=1`,桌面红线)——
   每个 v2 已认证组件的 `--audit` failed=0 + `-spec-auto` 全绿;
   v2 重认证未完成的组件按未验收记账(旧验收已废止,不构成证据);
2. **判定**:任一组件的任一断言/格变红 = 底层改动打回(或修底层,
   或在该组件 spec `differences` 里声明为官方对齐的有意变更)——
   滚动位移帧由视口 clip 层 FullAreaDamage 发全区域 damage(露出区不漏);
3. **跳过清单**:GPU 设备类测试按桌面红线走隔离环境;
4. **记录**:回归结果(全部组件 × PASS/FAIL)随底层改动同批提交留痕。

> 依据:底层是全部组件的共同地基,token/布局/渲染语义的微调会静默改变
> 任意组件的任意格——全量是唯一可信的影响面判定。

## 7. 覆盖总账(全组件)

`scripts/spectools coverage` 输出全组件总账(消费 `spec/*.spec.json` + 真窗报告):

```
component      spec   api覆盖   demo覆盖   token覆盖  用例数   状态        指纹对账
divider        v2     12/12    9→10      3→5       23      PASS(🟩)    ✓(官方DOM读数112行0红)
typography     v2     42/42    10→15     2/2       40      PASS(🟩)    ✓(自基线Δ=0;官方读数对账待补)
icon           v2     11/18    5/5       0(产品固定) 31      PASS(🟩)    ✓(官方DOM读数20行0红+自基线Δ=0)
tag            v2     22/28    11/12     8/8       33      PASS(🟩)    ✓(官方DOM读数355行0红+四主题指纹Δ=0)
badge          v2     17/21    15/17     19/19     27      PASS(🟩)    ✓(官方DOM读数125行0红+四主题指纹Δ=0)
avatar         v2     17/20    6/9       12/12     17      PASS(🟩)    ✓(官方DOM读数51行0红+四主题指纹Δ=0)
card           v2     22/24    12→16     13→17     19      PASS(🟩)    ✓(官方DOM读数22行0红+四主题指纹Δ=0)
empty          v2     5/8      6/7       4/4       11      PASS(🟩)    ✓(官方DOM读数12行0红+四主题指纹Δ=0)
result         v2     7/9      10/11     4/10      14      PASS(🟩)    ✓(官方DOM读数33行0红+四主题指纹Δ=0)
statistic      v2     16/21    6/8       2/2       10      PASS(🟩)    ✓(官方DOM读数26行0红+四主题指纹Δ=0)
descriptions   v2     14/16    13/14     10/10     11      PASS(🟩)    ✓(官方DOM读数42行0红+四主题指纹Δ=0)
timeline       v2     17/20    5/16      5/9       11      PASS(🟩)    ✓(官方DOM读数10行0红+四主题指纹Δ=0)
image          v2     9/40     17/18     6/8       9       PASS(🟩)    ✓(官方DOM读数6行0红+四主题指纹Δ=0)
alert          v2     17/20    4/16      6/10      11      PASS(🟩)    ✓(官方DOM读数37行0红+四主题指纹Δ=0)
button         v2     22/26    22/23     25/69     12      PASS(🟩)    ✓(官方DOM读数25行0红+四主题指纹Δ=0；preset 13 色 ladder 已接入)
skeleton       v2     9/17     10/10     6/19      12      PASS(🟩)    ✓(四主题指纹Δ=0；独立子组件挂账 DIFF-003)
switch         v2     13/14    8/8       34/34     19      PASS(🟩)    ✓(官方DOM读数42行0红+四主题指纹Δ=0；children 图标组合挂账 DIFF-002)
checkbox       v2     20/22    12/12     23/23     18      PASS(🟩)    ✓(官方DOM读数42行0红+四主题指纹Δ=0；children 图标组合挂账 DIFF-002)
radio          v2     29/30    17/17     30/30     19      PASS(🟩)    ✓(官方DOM读数20行0红+四主题指纹Δ=0；图标组合挂账 DIFF-002/-1px 边框折叠 DIFF-010)
rate           v2     15/17    9/9       15/15     19      PASS(🟩)    ✓(官方DOM读数24行0红+四主题指纹Δ=0；tooltips F4/hover 预览挂账 DIFF-001/002)
slider         v2     32/32    15/16     13/21     10      PASS(🟩)    ✓(官方DOM读数restyle red=0+四主题指纹Δ=0；tooltip F4/range/vertical/marks/reverse 系挂账 DIFF-001..008)
```

（2026-11-23 Slider 闭环后实测；demo/token 覆盖 = 官方数→spec 镜像数，missing 均 0；icon api 18=官方 11+7 扩展；tag api 28=官方 22+6 扩展，demo 11/12=draggable C12 挂账）

> **修订（2026-11-23 对账工具修复轮）**：上表为历史快照，数字口径与当前 `spectools coverage` 实测存在系统差异，**最新数字一律以 `go run ./scripts/spectools coverage --dir examples/kit` 输出为准**（本轮实测 37/37 PASS）。本轮修正两处口径缺陷：①`apiTableNames` 按表块解析、跳过表头行（与 `parseMDTable` 同口径），此前把「属性/名称」等表头词误计为官方 prop（rate 因「属性」表头判红）；②新增 spec 侧表头伪行守卫，`spec.api` 出现表头词即红（防为迁就解析器而虚造行）。同轮清掉 button/skeleton/radio/checkbox 四家 spec 各 1 行表头伪行（`属性`×3、`名称`×1）。修正后 coverage 官方侧为「去重 prop 名集」口径（如 skeleton 11，与 ingest 行数 18 含子表重复行不同）；官方多表标题为「属性/参数」之外（如 icon 的「字段」表=svg 元素字段）不再计入组件 props。

- 总账进 CI 判定:已有组件 spec 不齐 = 红;新组件无 spec = 台账不得标绿
- 与 `PROGRESS.md` 的关系:台账记状态,总账记**验证完整性**,两者互链

---

### 7.1 全组件总账（roster · 唯一范围/顺序源）

> 74 行交付项 = 71 个官方组件 + Util/Theme/Locale 三个基座；官方目录 73 个中 `back-top`（deprecated → FloatButton.BackTop）与 `qrcode`（→ qr-code）为别名，已声明、不计行。
> 「类型」：comp=官方组件；infra=基座 API（无官方组件目录）；alias=官方别名。
> 「🟩 必备产物」：doc=产品文档、spec=spec.json v2、win=独立真窗 main.go、official=官方读数证据（`testdata/official_dom_*.json` + 0 红/0 unmatched）、unit=单测、declared=别名声明。
> 机器校验：`python3 tools/plancheck.py`（dockey 收工门内置）；设 `ANTD_COMPONENTS_DIR` 时额外对官方目录做完整性对账。

| 序 | 阶段 | 组件 | 类型 | 真窗目录 | 产品文档 | 🟩 必备产物 | 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| R01 | F1 | Icon | comp | icon | icon | doc+spec+win+official |  |
| R02 | F1 | Typography | comp | typography | typography | doc+spec+win+official |  |
| R03 | F1 | Divider | comp | divider | divider | doc+spec+win+official |  |
| R04 | F1 | Tag | comp | tag | tag | doc+spec+win+official |  |
| R05 | F1 | Badge | comp | badge | badge | doc+spec+win+official |  |
| R06 | F1 | Avatar | comp | avatar | avatar | doc+spec+win+official |  |
| R07 | F1 | Card | comp | card | card | doc+spec+win+official |  |
| R08 | F1 | Empty | comp | empty | empty | doc+spec+win+official |  |
| R09 | F1 | Result | comp | result | result | doc+spec+win+official |  |
| R10 | F1 | Statistic | comp | statistic | statistic | doc+spec+win+official |  |
| R11 | F1 | Descriptions | comp | descriptions | descriptions | doc+spec+win+official |  |
| R12 | F1 | Timeline | comp | timeline | timeline | doc+spec+win+official |  |
| R13 | F1 | Image | comp | image | image | doc+spec+win+official | 展示态一窗；预览浮层走 D 类另验 |
| R14 | F1 | Alert | comp | alert | alert | doc+spec+win+official |  |
| R15 | F2 | Button | comp | button | button | doc+spec+win+official |  |
| R16 | F2 | Switch | comp | switch | switch | doc+spec+win+official |  |
| R17 | F2 | Checkbox | comp | checkbox | checkbox | doc+spec+win+official |  |
| R18 | F2 | Radio | comp | radio | radio | doc+spec+win+official |  |
| R19 | F2 | Rate | comp | rate | rate | doc+spec+win+official |  |
| R20 | F2 | Slider | comp | slider | slider | doc+spec+win+official |  |
| R21 | F2 | Segmented | comp | segmented | segmented | doc+spec+win+official |  |
| R22 | F2 | FloatButton | comp | float-button | float-button | doc+spec+win+official | 含 FloatButton.BackTop（官方 back-top 别名） |
| R23 | F3 | Input | comp | input | input | doc+spec+win+official |  |
| R24 | F3 | InputNumber | comp | input-number | input-number | doc+spec+win+official |  |
| R25 | F3 | Select | comp | select | select | doc+spec+win+official |  |
| R26 | F3 | AutoComplete | comp | auto-complete | auto-complete | doc+spec+win+official |  |
| R27 | F3 | Mentions | comp | mentions | mentions | doc+spec+win+official |  |
| R28 | F3 | Cascader | comp | cascader | cascader | doc+spec+win+official |  |
| R29 | F3 | TreeSelect | comp | tree-select | tree-select | doc+spec+win+official |  |
| R30 | F3 | DatePicker | comp | date-picker | date-picker | doc+spec+win+official |  |
| R31 | F3 | TimePicker | comp | time-picker | time-picker | doc+spec+win+official |  |
| R32 | F3 | ColorPicker | comp | color-picker | color-picker | doc+spec+win+official |  |
| R33 | F3 | Upload | comp | upload | upload | doc+spec+win+official |  |
| R34 | F4 | Tooltip | comp | tooltip | tooltip | doc+spec+win+official |  |
| R35 | F4 | Popover | comp | popover | popover | doc+spec+win+official |  |
| R36 | F4 | Popconfirm | comp | popconfirm | popconfirm | doc+spec+win+official |  |
| R37 | F4 | Dropdown | comp | dropdown | dropdown | doc+spec+win+official |  |
| R38 | F4 | Menu | comp | menu | menu | doc+spec+win+official | 内嵌+弹层同一窗分段 |
| R39 | F4 | Modal | comp | modal | modal | doc+spec+win+official |  |
| R40 | F4 | Drawer | comp | drawer | drawer | doc+spec+win+official |  |
| R41 | F4 | Message | comp | message | message | doc+spec+win+official |  |
| R42 | F4 | Notification | comp | notification | notification | doc+spec+win+official |  |
| R43 | F4 | Tour | comp | tour | tour | doc+spec+win+official |  |
| R44 | F5 | Layout | comp | layout | layout | doc+spec+win+official |  |
| R45 | F5 | Grid | comp | grid | grid | doc+spec+win+official |  |
| R46 | F5 | Flex | comp | flex | flex | doc+spec+win+official |  |
| R47 | F5 | Space | comp | space | space | doc+spec+win+official |  |
| R48 | F5 | Splitter | comp | splitter | splitter | doc+spec+win+official |  |
| R49 | F5 | Affix | comp | affix | affix | doc+spec+win+official |  |
| R50 | F5 | Anchor | comp | anchor | anchor | doc+spec+win+official |  |
| R51 | F5 | Breadcrumb | comp | breadcrumb | breadcrumb | doc+spec+win+official |  |
| R52 | F5 | Pagination | comp | pagination | pagination | doc+spec+win+official |  |
| R53 | F5 | Steps | comp | steps | steps | doc+spec+win+official |  |
| R54 | F5 | Tabs | comp | tabs | tabs | doc+spec+win+official |  |
| R55 | F5 | Calendar | comp | calendar | calendar | doc+spec+win+official |  |
| R56 | F5 | Table | comp | table | table | doc+spec+win+official |  |
| R57 | F5 | List | comp | list | list | doc+spec+win+official |  |
| R58 | F5 | Tree | comp | tree | tree | doc+spec+win+official |  |
| R59 | F5 | Transfer | comp | transfer | transfer | doc+spec+win+official |  |
| R60 | F5 | Collapse | comp | collapse | collapse | doc+spec+win+official |  |
| R61 | F5 | Carousel | comp | carousel | carousel | doc+spec+win+official |  |
| R62 | F5 | Spin | comp | spin | spin | doc+spec+win+official |  |
| R63 | F5 | Skeleton | comp | skeleton | skeleton | doc+spec+win+official |  |
| R64 | F5 | Watermark | comp | watermark | watermark | doc+spec+win+official |  |
| R65 | F5 | Progress | comp | progress | progress | doc+spec+win+official |  |
| R66 | F5 | Masonry | comp | masonry | masonry | doc+spec+win+official |  |
| R67 | F5 | Form | comp | form | form | doc+spec+win+official | 联调窗 |
| R68 | F1 | QRCode | comp | qr-code | qr-code | doc+spec+win+official | 官方 qrcode 目录是别名 |
| R69 | F5 | BorderBeam | comp | border-beam | border-beam | doc+spec+win+official | 官方组件；引擎 P2 阻塞 |
| R70 | F6 | Util | infra | - | util | unit |  |
| R71 | F6 | ConfigProvider | comp | config-provider | config-provider | doc+spec+win+official | WIP：locale 余项 |
| R72 | F6 | App | comp | app | app | doc+spec+win+official | 官方组件；当前窗目录为空=未建 |
| R73 | F6 | Theme | infra | theme | - | win+unit | 基座 API；窗+单测 |
| R74 | F6 | Locale | infra | locale | - | win+unit | 基座 API；窗+单测 |
| R75 | F6 | back-top | alias | - | - | declared | 官方 v6 deprecated 别名 → FloatButton.BackTop |
| R76 | F6 | qrcode | alias | - | - | declared | 官方别名 → qr-code |

---

## 8. 分期与节奏

**模式换代波次(2026-11-21 立项,先行于组件批次)**:

| 阶段 | 内容 | 验收 |
| --- | --- | --- |
| **0 文档换代** | DEV_MODE 收编 + master plan/SPEC_PRIMITIVES/AGENTS.md/PROGRESS 对齐 | 单向真源,无双轨口径 |
| **1 缺口基建** | 锚机制/断言集 v2/审计执行器 `--audit`/全量回归脚本/G 系列生成器/locale 层/easing token + dark·compact seed | 各设施独立可验证 |
| **2 试点重认证** | divider spec v2 → `--audit` failed=0 + 四阈值 + 全窗回归 → 规则注册表复盘 → Typography 跟进（**☑ 两家已完成 2026-11-21，前两个 🟩，默认主题口径**；Icon 待重认证） | 试点定稿 |
| **2.6 主题派生轮** | dark/compact seed 派生（antd 6.5.1 theme 算法 1:1）+ 黄金值测试 + 全窗回归——**F1 铺开前置**（否则全窗 G-08 暗色用例 SKIP、四象限三主题口径不成立；2026-11-21 用户裁决提前） | **☑ 完成 2026-11-21**：三套算法可用，四套主题×130 token 官方全匹配，DefaultTokens 收敛算法派生 |
| **2.7 官方对账工具通用化** | browserbase 从 divider 专用改任意组件通用 + styletruth 落地（node 执行 antd style → CSS 计算值）——**Icon 重认证前置**（2026-11-21 用户裁决） | **☑ 完成 2026-11-22**：bundle_demo/read_demo 通用化（四主题+双 profile）+ spectools styletruth 编排 +卡感知对账顺序无关 + divider 专用版退役 |
| **3 单组件串行铺开** | 按 F 序逐组件跑七步闭环：一个组件「开发→自测用例→收敛→提交」完成后开下一个；组合场景窗随组件立项 | 每组件 DoD + 独立本地提交 |

**组件范围/顺序（唯一范围源）**：§7.1 roster 列出全部 74 行交付项（71 官方组件 + Util/Theme/Locale 基座）与 2 个官方别名；本节不再维护重复组件清单（旧分期表的组件名清单已并入 roster，历史演进见 HISTORY）。

**差异清零执行队列（2026-12-08 立项）**：剩余差异（源码核验后、经 W1/D2/A3/A4/W3/W4 去账的 127 条）按 [COMPONENT_DIFF_CLEAR_PLAN.md](./COMPONENT_DIFF_CLEAR_PLAN.md) 执行——先 W1 去账，再 W2 共享能力 7 项，再 W3/W4 组件专属与接线，最后 W5 全库复核；本文件不重复工作包明细。

**冗余清理与收敛优化执行队列（2026-12-16 立项）**：功能缺口清零后的结构收敛任务按 [COMPONENT_CONVERGENCE_PLAN.md](./COMPONENT_CONVERGENCE_PLAN.md) 执行——波次 C0 台账 → C1 小工具重复副本 → C2/C3 测量样板 → C4 生命周期/焦点/scope 巡检 → C5 共享接线与台账校正；纯结构收敛不改行为与公开 API，本文件不重复明细。

**完成队列（单组件串行，机器生成）**：
1. 先收口所有 `🟡` WIP（当前 ConfigProvider locale 余项）。
2. 再按 §7.1 roster 顺序取第一个未达标行（`⬜` / `🟨` / `🟩` 缺必备产物），走 DEV_MODE §2.3 七步闭环；完成并本地提交后才取下一行。
3. `⛔` 行登记后跳过（CAPABILITY_ROADMAP），能力解除后回填原 roster 位置。
4. 队列由 `python3 tools/plancheck.py` 生成（roster ↔ PROGRESS ↔ 产物），人工不另维护清单；dockey 收工门自动跑。

**每组件标准流**(进入台账执行时按此跑):
按 [DEV_MODE](COMPONENT_DEV_MODE.md) §2.3 七步闭环执行(①对标卡 → ②用例先行 red →
③实现 → ④demo 窗 → ⑤审计修绿 → ⑥性能验证 → ⑦回归·收敛·文档·提交),DoD 见 DEV_MODE §8;
旧五步标准流废止。**节奏硬规**：单组件串行——一个组件门禁全绿并本地提交后才开下一个；波次只表顺序，不表并行、不攒批提交。

---

## 9. 现有体系迁移路径

- 存量组件**一律 v2 重认证**（2026-11-21 裁决，无过渡期）：旧验收制废止；重认证 = spec v2 三块 + 双车道 + api-audit 三态对账（C10），重认证前未验收
- v1 spec(三试点)按用例块重做进 v2;`ICO-xx`/`DIV-xx` 旧用例表随重做并入用例块(保留 ID 可追溯)
- `PROGRESS.md` 组件行备注追加 spec 指针(`spec: examples/kit/<comp>/spec.json`)
- F0 地基/八大件的既有验收不重跑,重认证走 `--audit` 通道(DEV_MODE §13)

---

## 10. 完成定义(总 DoD)

1. §7.1 roster 的 74 行交付项（71 官方组件 + Util/Theme/Locale 基座）全部按「🟩 必备产物」列齐；官方组件 spec↔官方完整形态双向对账全绿；2 个官方别名已声明
2. 每组件独立真窗 `--audit` failed=0(四象限全绿,DEV_MODE §2.4),且**官方读数对账 0 红/0 unmatched**(styletruth/browserbase)
3. `spectools coverage` 总账全绿(无未建 spec、无漏官方项、无 spec 冗余项)
4. 全部基线由指纹自动生成并与官方参考对账(无人工签字;差异以数字报告)
5. `differences` 仅允许 C11-B（web 纯机制）/平台真不可做（附依据）；其余零差异；能力缺口不得长期挂账（须按 CAPABILITY_ROADMAP 清零）
6. 底层改动已按 §6 全量回归并通过(每次底层改动留痕)

---

## 11. 已确认决策(2026-11-20)

| 决策 | 结论 |
| --- | --- |
| spec 格式 | **JSON**(`examples/kit/<comp>/spec.json`) |
| "全部"口径 | 官方组件目录六源信息镜像(§2),不是基础子集 |
| 验证载体 | 每组件一个独立真窗,`-spec-auto` 机器判 |
| 人工环节 | 无——基线/对账全自动;人工只发批次启动指令与读差异报告 |
| 差异处理 | `differences[]` 显式声明;未声明差异 = 缺陷 |
| 1:1 口径(2026-11-25) | **趋近零差异**：differences 仅 C11-B/平台真不可做；能力缺口须清零；🟩=差异集⊆该两类 |
| 试点 | Divider(最小固模板)→ Icon(迁移存量)→ F1 批量 |
| spec 位置 | **组件示例目录内** `examples/kit/<name>/spec.json`(与窗/需求文档同目录;禁止图片类产物) |
| 开发驱动 | spec 是开发输入:矩阵页/断言桩/交互骨架由 spec 生成,实现只填引擎逻辑 |
| 底层回归 | 组件库底层修改 → 全量回归所有已实现组件(headless spec-auto 全窗 + 真窗隔离环境 audit,v2 已认证窗),红即打回(Golden 已按 V1 退役) |
| antd 版本 | **钉死 6.5.1**(本地 ant-design 目录);官方目录升级触发 spec 重对账,不自动跟随 |
| 组件范式 | **Flutter 式声明式**(§2.1 W1-W7):Widget 不可变、Build 纯函数、State+SetState、示例声明式 |
| 存量重写 | Icon/Typography/Divider/G1-G8 现有命令式 Instance 形态全部重写为声明式 |
| "100% 正确" | = 全自动验收全绿(双向对账 + 四象限 + `--audit` failed=0 + 性能四阈值),门禁口径(2026-11-21 起) |
| 台账 | `PROGRESS.md` 记状态,本计划记标准,总账记验证完整性 |
| **模式收编(2026-11-21)** | 开发模式全量收编为 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 唯一真源;七步闭环/六类轮次/四象限 DoD 取代旧五步标准流 |
| **基线裁决(2026-11-21 终稿,2026-11-25 修正)** | 基线=数值指纹(我方真窗帧数字自比);与官方一致走 DOM 读数对账(computed/rect/结构),全自动无签字;V1 截图禁令保留;AGENTS.md 同步修订 |
| **定位坐标(2026-11-21)** | `pixel:(x,y)` 绝对坐标原语废弃;用例定位一律锚 + frac 相对坐标 |
| **locale 时序(2026-11-21)** | locale 机制层前置到 F1 之前(DEV_MODE §1#10) |
| **组合验证窗(2026-11-21)** | 独立类别,不占"一窗一种"组件真窗白名单口径(DEV_MODE §6.7-6) |
| **性能阈值(2026-11-21)** | 组件级四阈值(mount≤50ms/首帧≤50ms/稳态≤2ms/重绘≤16ms+批量≥100)入组件 spec 性能预算;窗级指标保留为窗验收项 |
