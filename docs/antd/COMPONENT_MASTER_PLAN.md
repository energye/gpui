# 组件库开发总计划(首要目标)

> **地位**:本计划是组件库当前阶段的首要目标与开发目标。全部组件开发活动以本计划为准;
> 波次与逐组件状态仍以 `PROGRESS.md` 台账为准,本计划定义**标准与流水线**,不重复记状态。
> 立项:2026-11-20。spec 格式:**JSON**。

---

## 1. 首要目标(一句话)

把全部 UI 组件做到 **与 antd 6.5.1 官方完全一样**(版本钉死,不随官方目录升级漂移;
外观 99.99% 相似、能力语义 1:1 复刻),每个组件一份 **JSON spec** 完整记录其全部外观与功能,
每个组件 **一个独立真窗** 通过 **spec 全自动验证**——机器判 PASS/FAIL,人只签基线播种。

**"完全一样"由"无未声明的差异"定义**:任何做不到 1:1 的点必须写入 spec 的
`differences` 并给出原因;没有声明过的差异 = 缺陷。
**"100% 正确"的口径 = 全自动验收全绿**(spec 六源覆盖全 + 矩阵格数全过 +
双后端 Golden 0 差异 + behavior 剧本全过)——门禁说了算,不靠人眼。

**范式硬要求(2026-11-20 起)**:组件设计与使用 **对齐 Flutter 声明式**——
Widget 是不可变配置、`Build(ctx)` 纯函数产出子 Widget 树、状态走
`StatefulWidget.State + SetState→rebuild`、示例层声明式组合;
**命令式 Instance 形态废弃,存量组件(Icon/Typography/Divider 及 G 大件)重写**(§3)。

---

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

**覆盖判定(机器校验,漏即红)**:
- `api_coverage`:官方 API 表行数 ≤ `spec.api[]` 行数(逐名匹配,含废弃)
- `demo_coverage`:官方 demo 数 ≤ `spec.demos[]`(逐 id 匹配)
- `style_coverage`:官方样式规则逐条有断言或 `differences` 声明
- `matrix_coverage`:矩阵展开格数 == 真窗实际渲染格数(漏格红)
- `semantic_coverage`:语义节点逐个有外观断言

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

## 3. spec JSON 规范

**位置**:**`examples/kit/<name>/spec.json`**(每组件一份,UTF-8,与该组件的
示例窗同目录——spec、窗、golden、需求文档四位一体)。
**schema 校验**:`scripts/spectools`(validate / matrix / coverage / report)。

```jsonc
{
  "component": "divider",
  "antd": {
    "version": "6.5.1",
    "sources": {                       // 六源声明(路径或官方仓库相对路径)
      "api": "components/divider/index.zh-CN.md#api",
      "style": "components/divider/style/index.ts",
      "demos": ["basic", "vertical", "horizontal-with-text", "..."],
      "semantic": "components/divider/index.zh-CN.md#semantic-dom",
      "tests": "components/divider/__tests__"
    }
  },

  "api": [                             // 官方 API 全表镜像(逐行)
    { "name": "variant", "type": "dashed|dotted|solid", "default": "solid",
      "status": "active", "since": "5.20.0", "kit": "DividerVariant" },
    { "name": "type", "status": "deprecated",
      "note": "orientation 优先", "kit": "Type 别名保留" }
    // ...逐行;kit=桌面映射字段/方法
  ],

  "semanticDom": ["root", "rail-start", "rail-end", "inner-text"],

  "variants": [                        // 外观矩阵维度
    { "key": "variant",        "values": ["solid", "dashed", "dotted"] },
    { "key": "titlePlacement", "values": ["none", "center", "start", "end"] },
    { "key": "size",           "values": ["unset", "small", "medium", "large"] },
    { "key": "theme",          "values": ["light", "dark", "compact"] },
    { "key": "rtl",            "values": [false, true] }
  ],
  "matrix": {
    "exclude": [                       // 显式不做组合 + 官方依据
      { "when": { "orientation": "vertical" },
        "drop": ["titlePlacement", "size"],
        "why": "官方 vertical 无标题、size 仅水平" }
    ]
  },

  "assertions": [                      // 每格断言(逐条可执行)
    { "probe": "margin_block", "expect": 24,
      "when": { "size": "unset", "withTitle": false } },
    { "probe": "title_font", "expect": { "size": 16, "weight": 500 } },
    { "probe": "line_color", "expect": "colorSplit" },
    { "golden": "per-cell" }           // 每格像素快照(双后端 0 容差)
  ],

  "styleRules": [                      // 官方样式规则逐条映射(源 3)
    { "selector": "horizontal",         "css": { "margin": "24px 0" },
      "assert": "probe margin_block=24" },
    { "selector": "horizontal.with-text", "css": { "fontWeight": 500,
      "fontSize": "fontSizeLG", "color": "colorTextHeading" },
      "assert": "probe title_font" }
    // ...逐条;桌面不可映射的写 differences
  ],

  "demos": [                           // 官方 demo 全镜像(源 2)
    { "id": "basic", "official": "demo/basic.tsx",
      "behavior": ["render 5 dividers per official source"],
      "appearance": ["probe per divider"] }
    // ...逐个
  ],

  "behavior": [                        // 功能规则(源 5/6,可测)
    { "id": "DIV-S1", "when": ["props variant=dashed"],
      "then": ["probe rule_pattern=dashed"] },
    { "id": "DIV-S2", "when": ["props vertical=true"],
      "then": ["probe height=0.9em", "probe title=empty"] }
    // ...逐条
  ],

  "tokens": [                          // 度量表(源 3 prepareComponentToken)
    { "name": "textPaddingInline", "src": "1em", "value": 16 },
    { "name": "orientationMargin", "src": "0.05", "unitless": true },
    { "name": "verticalMarginInline", "src": "marginXS", "value": 8 }
  ],

  "a11y": [ { "item": "separator", "assert": "role=separator when labeled" } ],

  "golden": { "backend": ["native", "gl"], "tolerance": 0,
              "baseline": "examples/kit/<name>/testdata/spec_golden/",
              "seedSignoff": "首次播种需官网并排人工过目(一次性)" },

  "differences": [                     // 与官方差异声明(无声明差异=缺陷)
    { "item": "children 类型", "official": "ReactNode",
      "kit": "string", "why": "桌面文本等价" }
  ],

  "notes": { "p1": ["远程资源加载等 P1 项"], "skip": [] }
}
```

**人类文档**:`docs/antd/<comp>.md` 保留叙述层(官方来源说明、桌面映射说明、
差异声明的展开),并在头部声明与 `spec/<comp>.spec.json` 的对应关系。
`scripts/spectools docsync` 校验 md 声明的对照表与 JSON 一致(防漂移)。

---

## 4. 开发全自动:spec 是开发与校验的共同输入

spec 不是验证的附属品,而是**开发的驱动源**——开发流程由它自动推进:

1. **摄取阶段(人工一次性)**:按官方六源(本地 antd 目录
   `/home/yanghy/app/projects/ant-design/components/<name>/` 的 API 表 / demo /
   style 源码 / semantic / tests)+ 需求文档(`docs/antd/<comp>.md`)撰写
   `spec.json`;`spectools validate` 校验 schema 与六源覆盖。
2. **开发阶段(spec → 骨架)**:由 spec 自动产出——
   - `api[]` ↔ Props 字段对照清单(缺字段/多字段即红);
   - `variants × matrix` 自动生成示例窗**矩阵页**(无需手摆组合);
   - `styleRules/tokens` 自动生成探针断言代码桩(逐条挂探针点);
   - `behavior[]` 自动生成交互剧本(事件序列→断言)。
   实现者只填引擎逻辑,骨架与断言由 spec 驱动生成。
3. **校验阶段(spec → 门禁)**:`-spec-auto` 按 spec 全量执行,JSON 报告,
   机器判 PASS/FAIL;`spectools docsync` 校验需求文档与 spec 一致。
4. **实现与官方的差距追踪**:断言失败的每一项反查 spec 源条目
   (官方源文件+行),差距可见、可修、可声明。

## 5. 验证流水线(每组件一个独立真窗)

### 5.1 窗口模式

每组件一个独立真窗(既有硬规则:一窗一组件、白名单组成、retained 策略),
窗口新增 **`-spec-auto`** 模式:

1. **读 spec**:`examples/kit/<comp>/spec.json`
2. **外观矩阵页**:按 `variants × matrix` 笛卡尔积(减 exclude)渲染全部组合格;
   每格执行 `assertions`(探针),整窗按格分段 Golden(native/GL 双后端)
3. **交互剧本**:`behavior[].when` 事件序列由窗口自驱动(合成事件注入)→ 断言 `then`
4. **报告**:出 JSON(`covered_cells / excluded / failed / probes / fps / rss /
   backend`),退出码判 PASS/FAIL;门禁脚本零人工
5. **人工仅剩基线播种**:golden 首次播种时与官网并排过目并签字(一次性;
   之后 diff 全自动)

### 5.2 门禁命令(统一)

```bash
go run ./examples/kit/<name> -spec-auto            # 出 JSON,退出码判定
scripts/spectools validate --spec examples/kit/<name>/spec.json
scripts/spectools coverage                          # 全组件总账
```

---

## 6. 底层修改全量回归(硬)

**触发条件**:组件开发过程中,凡修改组件库底层——`ui/theme`(seed/token)、
`ui/kit/internal/*`(prim/behavior/scope/gate)、`ui/rendering`、`render`、
`ui/scheduler`、`ui/platform` 交互路径——必须**全量回归所有已实现组件**:

1. **跑法**:`spectools coverage --all`(或逐窗批量,同 261 窗批量方式)——
   每个已实现组件的 `-spec-auto` 全绿 + Golden 双后端 0.0000%;
2. **判定**:任一组件的任一断言/格变红 = 底层改动打回(或修底层,
   或在该组件 spec `differences` 里声明为官方对齐的有意变更);
3. **跳过清单**:GPU 设备类测试按桌面红线走隔离环境;真窗人工签字不受影响;
4. **记录**:回归结果(全部组件 × PASS/FAIL)随底层改动同批提交留痕。

> 依据:底层是全部组件的共同地基,token/布局/渲染语义的微调会静默改变
> 任意组件的任意格——全量是唯一可信的影响面判定。

## 7. 覆盖总账(全组件)

`scripts/spectools coverage` 输出全组件总账(消费 `spec/*.spec.json` + 真窗报告):

```
component      spec   api覆盖  demo覆盖  style覆盖  矩阵格数  状态    签字
divider        ✓      11/11    4/4       12/12      38        PASS    ✓
icon           ✓      ...                                       PENDING
button         ✗(未建)
```

- 总账进 CI 判定:已有组件 spec 不齐 = 红;新组件无 spec = 台账不得标绿
- 与 `PROGRESS.md` 的关系:台账记状态,总账记**验证完整性**,两者互链

---

## 8. 分期与节奏

| 阶段 | 内容 | 产出 | 验收 |
| --- | --- | --- | --- |
| **0 工具链** | spec schema + `spectools`(validate/matrix/coverage/docsync)+ 真窗 `-spec-auto` 模式 | 可跑骨架 | Divider spec 试跑 |
| ↳ 产物 A | **spec JSON Schema**:`scripts/spectools/schema.json`(已落,字段/类型/必填/差异声明全部钉死) | schema 冻结 | divider.spec.json 作 schema 测试数据 |
| ↳ 产物 B | **探针原语清单**:`docs/antd/SPEC_PRIMITIVES.md`(已落:12 类原语,Available/Adapter 17 条/NEW 10 条,阶段 0 施工顺序 6 步) | 原语冻结 | spec 断言只能引用清单内原语 |
| **1 试点定稿** | **Divider** 全量 spec(最小组件先固化模板)+ **Icon** spec 化(迁移 ICO-01~21) | 模板定稿,两组件 PASS | 门禁绿 + 官网并排签字 |
| **1 已达成(headless)** | 2026-11-20:divider `-spec-auto` headless 全链路通——矩阵 1026 格(342 light 覆盖+684 dark/compact 显式 skip),**1596 断言全过 0 失败**;dark/compact seed 派生进引擎需求清单;golden 播种待真机单窗 | spec.json+specauto.go+TestDividerSpecAuto | TestDividerSpecAuto 绿 |
| **1.5 声明式重写** | 按 §2.1 W1-W7 重写存量:Divider/Icon/Typography 三组件先行(与 1 试点同批),G1-G8 大件随后;示例层改声明式组合 | 全库单一范式 | 声明式检查清单 + 全量回归绿 |
| **2 F1 批量** | F1 剩余(Tag/Badge/Avatar/Card/Empty/Result/Statistic/Descriptions/Timeline/Image) | 每组件 spec+窗 | 流水线全绿 |
| **3 F2 交互** | Button(标杆)/Switch/Checkbox/Radio/Rate/Slider/Segmented/FloatButton(状态机最重) | 同上 | 同上 |
| **4 F3 输入** | Input/InputNumber/Select/AutoComplete/Mentions/Cascader/TreeSelect/DatePicker/TimePicker/ColorPicker | 同上 | 同上 |
| **5 F4 浮层** | Tooltip/Popover/Popconfirm/Dropdown/Menu/Modal/Drawer/Message/Notification/Tour(挂 G1/G2/G3) | 同上 | 同上 |
| **6 F5 数据** | Layout/Grid/Flex/Space/.../Table/Tree/Form | 同上 | 同上 |
| **7 F6 基建** | Util/ConfigProvider/App/Theme/Locale + BorderBeam | 同上 | 同上 |

**每组件标准流**(进入台账执行时按此跑):
1. 读官方六源 → 写 `spec/<comp>.spec.json`(逐行对照)
2. 实现/补齐 `ui/kit/<comp>_*.go`(五段,对齐官方 style 源码逐行)
3. 真窗矩阵页 + `-spec-auto` 全绿(双后端)
4. golden 播种 + 官网并排签字
5. 台账更新 + `spectools coverage` 总账绿

---

## 9. 现有体系迁移路径

- 48 个现有真窗的探针/Golden **渐进迁移**:每组件 spec 化时切换,旧 `-auto-only` 与新 `-spec-auto` 并存一个过渡期(组件切换完成即删旧路径)
- `ICO-xx` / `DIV-xx` 用例表并入 `spec.behavior[]`(保留 ID 可追溯)
- `PROGRESS.md` 组件行备注追加 spec 指针(`spec: examples/kit/<comp>/spec.json`)
- F0 地基/八大件的既有验收不重跑,spec 化以**增量**为先(已有断言平移进 JSON)

---

## 10. 完成定义(总 DoD)

1. 74 行组件全部有 `spec/*.spec.json`,六源覆盖校验全绿
2. 每组件独立真窗 `-spec-auto` 全绿(双后端,矩阵格数=展开数)
3. `spectools coverage` 总账全绿(无未建 spec、无漏官方项)
4. 全部 golden 基线完成官网并排签字(一次性)
5. `differences` 之外的零差异;有差异项全部有官方依据的原因声明
6. 底层改动已按 §6 全量回归并通过(每次底层改动留痕)

---

## 11. 已确认决策(2026-11-20)

| 决策 | 结论 |
| --- | --- |
| spec 格式 | **JSON**(`examples/kit/<comp>/spec.json`) |
| "全部"口径 | 官方组件目录六源信息镜像(§2),不是基础子集 |
| 验证载体 | 每组件一个独立真窗,`-spec-auto` 机器判 |
| 人工环节 | 仅 golden 首次播种官网并排签字(一次性) |
| 差异处理 | `differences[]` 显式声明;未声明差异 = 缺陷 |
| 试点 | Divider(最小固模板)→ Icon(迁移存量)→ F1 批量 |
| spec 位置 | **组件示例目录内** `examples/kit/<name>/spec.json`(与窗/golden/需求文档同目录) |
| 开发驱动 | spec 是开发输入:矩阵页/断言桩/交互骨架由 spec 生成,实现只填引擎逻辑 |
| 底层回归 | 组件库底层修改 → 全量回归所有已实现组件(spec-auto+Golden),红即打回 |
| antd 版本 | **钉死 6.5.1**(本地 ant-design 目录);官方目录升级触发 spec 重对账,不自动跟随 |
| 组件范式 | **Flutter 式声明式**(§2.1 W1-W7):Widget 不可变、Build 纯函数、State+SetState、示例声明式 |
| 存量重写 | Icon/Typography/Divider/G1-G8 现有命令式 Instance 形态全部重写为声明式 |
| "100% 正确" | = 全自动验收全绿(spec 六源覆盖 + 矩阵格数 + 双后端 Golden 0 + behavior 全过),门禁口径 |
| 台账 | `PROGRESS.md` 记状态,本计划记标准,总账记验证完整性 |
