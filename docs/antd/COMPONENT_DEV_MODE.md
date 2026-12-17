# 组件开发模式规范（本项目实例化版）

> **地位**：本文件是组件库开发的**唯一开发模式真源**——立项、实现、验收、回归、归档全部按本文执行。
> `COMPONENT_MASTER_PLAN.md` 只管"总目标 + 组件清单 + 波次 + 台账链接"；干法一律以本文为准，两处冲突以本文为准。
> 版本：v1（2026-11-21 收编定型）。来源：经 50+ 轮组件迭代验证的开发模式规范。规则为**现行要求**；事故出处/演进见 HISTORY（规则为现行口径，出处仅供溯源）。
> **基准锚定：antd 6.5.1**（`/home/yanghy/app/projects/ant-design`，立项时写死；官方目录升级走"基准升级 diff 轮"，不自动跟随）。

---


> **更新触发**：七步/检查单/门禁/规则注册表/新人协议变更时同步本文。（产品真值→`docs/antd/<comp>.md`；目标/范围/排期→COMPONENT_MASTER_PLAN；组件状态→PROGRESS）

## 0. 模式一句话与三大支柱

**把组件开发从"写代码 + 看效果 + 人肉验收"变成"立 spec → 实现 → 让可执行断言变绿"。**

| 支柱 | 内涵 | 本项目落点 |
|---|---|---|
| ① 对标总账 | 一份文档作为排期与缺口的**唯一事实源**：每组件一行（状态/实现位置/缺口），每轮结束更新，轮次记录附后 | `docs/antd/PROGRESS.md`（唯一状态真源） |
| ② 声明式用例 | 每组件一份**机读用例文件**（定位锚 + 操作序列 + 断言序列）；用例即事实，文字测试计划由它生成，杜绝"文档一套、引擎跑另一套" | `examples/kit/<name>/spec.json` v2（六源镜像块 + 对标卡块 + 用例块，§5/§6） |
| ③ 三层可执行验证 | 外观真相源**代码化**：token 黄金值测试（主题层）+ 数值断言（组件层）+ 交互注入断言（状态层），**不使用截图目检**（V1） | `ui/theme` seed 测试 + `uitest/specprobe` 断言集 v2 + 真窗 `--audit`（**uitest 独立包**，零侵入组件库/组件实现） |

模式成立的根本转变：**验收判据全部是可执行断言**（token 值、扫描线色占比、几何、文本、浮层计数、逐帧差）；人工只看报告与做例外裁决。

---

## 1. 立项前置：基础设施清单（本项目现状映射）

| # | 设施 | 职责 | 本项目落点 | 状态 |
|---|---|---|---|---|
| 1 | **对标基准锚定** | 权威规范 + 版本写死进总账文档头；一切"对齐"判定以该版本源码数值为准 | antd 6.5.1 钉死（master plan 头部） | ✅ |
| 2 | **主题 token 层** | 色/圆角/字号/间距全 token 化；三套主题算法（默认/暗/紧凑）同键换值；**动效 token（时长+缓动）入层** | `ui/theme`（**三套算法已建**：DefaultAlgorithm/DarkAlgorithm/CompactAlgorithm，antd 6.5.1 派生流水线 1:1，四套主题×130 token 对官方 node 提取值全匹配；DefaultTokens 收敛为算法派生；easing 8 条黄金值已有） | ✅ |
| 3 | **token 黄金值测试** | 逐值锁定基准主题关键值（含 alpha 原始值），注释标注官方十六进制 | `ui/theme/seed_ant_test.go` | ✅ |
| 4 | **demo 窗框架** | 一组件一演示窗，窗组成五件：**布局容器 + 当前组件 + 滚动视口 + 说明文本 + 功能 API 表格**（API 表行数 ≥ 官方 API 表行数[ingest 即时提取] = audit L1 `apiRows` 断言数据源）；分区卡标题=用例分区名（同源）；支持无头构建与逐窗运行 | `examples/kit/<name>/`（一窗一组件✅；五件全走 AGENTS.md 白名单件；分区卡标题必须与用例分区同源） | ✅ |
| 5 | **定位锚机制** | 交互锚（参与命中）+ 被动锚（仅路径不挡交互）+ index 锚（同锚第 n 个，序=构建顺序）；kebab-case、组件名前缀 | ✅ **零侵入形态（2026-11-21）**：`kit.TrackedRect` 生产原语（示例层登记）+ `uitest` 结构寻址（id=组件名#序），**组件实现零测试代码** |
| 6 | **审计执行器** | 事件注入（与宿主输入归一化同构）→ 像素采样（持锁快照）→ 求值用例 → 逐 case 报告（pass/fail/evidence，失败自动落前后帧）→ **退出码=失败数** | ✅ `uitest/audit` runner + `uitest/run.go` 双车道通用入口（divider 试点实跑；注入面 = `kit.Window.InjectPointer/InjectKey` 走宿主同构路由） | ✅ |
| 7 | **headless 探针** | 无窗口渲染（挂载→单帧→取帧）：性能计时、缺陷最小复现、一次性基准 | divider headless spec-auto 已通 | ✅ |
| 8 | **全量回归脚本** | 逐窗构建+审计，聚合退出码；判定=failed=0 / 无构建失败 / 无异常退出 | ✅ `spectools regression`（双车道；真窗车道红线门只认 `GPUI_REGRESSION_ISOLATED=1`） | ✅ |
| 9 | **组件基座** | 状态控件统一基座：attach 接线、状态绑定、实例身份（跨重建稳定 key）、失效请求（重绘/重布局分离）、hover 置位 | W1-W7 声明式机制等价映射：attach→Element.mount、状态绑定→scope/bind、实例身份→`widgetKey`（element.go）、失效请求→SetState 标脏、hover→StateHover | ✅ |
| 10 | **国际化 locale 层** | 组件默认文案走 locale 表，不硬编码；支持切换；文案可断言 | ✅ `kit.LocaleText` + zh_CN/en_US 表（逐字镜像 antd locale；组件接线随 F1+ 落地） | ✅ |
| 11 | **图标资源管线** | 对标官方图标集接入（渲染通道/资源管理/按需），清单与基准对齐 | icon 848 全量 1:1（icons-svg4.6.0 o447/f251/t150） | ✅ |

**工程要求**：每组件窗可独立构建、独立运行；审计可对任意窗执行；报告含逐 case 明细与失败证据帧。

---

## 2. 立项流程

### 2.1 组件队列（机器生成，不再人工分批）

- **范围/顺序唯一源**：[COMPONENT_MASTER_PLAN.md](COMPONENT_MASTER_PLAN.md) §7.1 roster（74 行交付项 = 71 官方组件 + Util/Theme/Locale 基座；2 个官方别名已声明）；F1–F6 波次只表顺序，不表并行。
- **队列规则**：先收口 `🟡` WIP → 再按 roster 顺序取第一个未达标行（`🟨` / `⬜` / `🟩` 缺必备产物）→ `⛔` 登记后跳过。队列由 `python3 tools/plancheck.py` 生成，dockey 收工门自动跑。
- **自决推进**：按 AGENTS.md「自动开发执行契约」连续推进——只有不可逆/破坏、真实阻塞、产品取舍三类才停下；不为批次/范围/提交/候选用提问打断。
- **不自行扩范围**：新增/删除 roster 行必须先改 §7.1 并对官方目录对账（`ANTD_COMPONENTS_DIR`），不得在组件轮顺手扩。
- `PROGRESS.md` 是唯一**状态**事实源；每完成一组件立即更新状态行（范围/顺序看 roster，不写进 PROGRESS）。

### 2.2 六类轮次（同一流程通用）

1. **新组件立项**（缺失 → 对齐；F1 起 Tag 等）；
2. **缺口补齐**（部分 → 对齐；单形态单轮，如 closable/checkable）；
3. **视觉 1:1 对齐**（基准源码数值驱动修绿）；
4. **性能整改**（性能门禁触发，走 §11.3 处置流程）；
5. **全局校准轮**（字号/间距/圆角等全局 token 整体重校——全局影响所有窗，**禁止在组件轮顺手改**，单列一轮整体重校 + 全窗重跑）；
6. **基准升级 diff 轮**（antd 升 minor/大版本：对照变更影响面 → 受影响组件清单重跑 → 回填 ⟦源码落定⟧ 与已核实锚点值；`spectools ingest` 即时重提取即 diff 可见）。

### 2.3 单组件轮次闭环（七步，缺一步不算完成）

**节奏硬规（2026-11-25）**：单组件串行——一个组件走完七步、门禁全绿并本地提交后，才开下一个组件；不得多组件并行推进，也不得以“批次”名义攒着一起提交。批次/波次只表先后顺序，不表并行。

```
①对标卡 → ②用例先行(red) → ③实现 → ④demo 窗 → ⑤审计修绿 → ⑥性能与窗口状态验证 → ⑦回归·收敛·文档·提交
```

| 步 | 做什么 | 产出物 | 判据 |
|---|---|---|---|
| ① 对标卡 | 从基准源码提取状态矩阵/几何/交互规则/demo 清单（§3 模板；**底稿由官方真相源五层自动化生成（§6.8），零人工**） | 对标卡（贴轮次记录开头） | 数值全部来自基准源码，零截图 |
| ② 用例先行 | 先写/改声明式用例与 demo 卡，让断言先红；改视觉语义必须同步改写存量用例（V9） | 用例（red） | 用例先于实现 |
| ③ 实现 | 按 §5 组件 spec 实现；强制规则注册表（§7）逐条过 | 组件代码 +（若有）新 token 同步加黄金值测试 | 规则零违反 |
| ④ demo 窗 | 分区卡增改；新卡放页面靠前；跨重建实例池化（C1）；文本防撞车 | demo 卡 | 卡标题=用例分区名（同源，stale 即红） |
| ⑤ 审计修绿 | 跑单窗审计 + 官方读数对账（styletruth/browserbase）→ 读报告明细（V2）→ 修 → 复跑 | 报告 failed=0；官方读数 0 红/0 unmatched | **必查报告明细**（审计通过≠断言生效） |
| ⑥ 性能验证 | 组件级四阈值 + ≥100 实例批量（§11），headless 计时 | 探针数据（一次性脚本用完删） | 全阈值达标 |
| ⑦ 回归·收敛·文档·提交 | **回归**：`spectools regression` 全窗回归 + 单测；**收敛**（AGENTS.md 收敛纪律落到每轮）：逐项过两问——本轮实现里有没有与既有组件/引擎重复的能力副本？有没有应合并的多入口？（有则删冗余副本、合并实现，只动实现不动能力面）；引擎增量复盘（本轮改/新增的引擎能力是否可被后续组件复用、签名是否最小）；**文档**：三处同步（总账行/轮次记录/组件 spec）；删探针；**提交**（门禁全绿即本地提交；推送等明确指令） | 已本地提交 | 三证齐全：视觉绿 + 性能达标 + 回归绿；收敛两问有结论（重复副本已并或写明无重复） |

### 2.3.1 ⑦ 收敛检查清单（每组件必做，硬）

收敛纪律（AGENTS.md「能力存留与删除依据」）落到每一轮：组件闭环前逐项过，结论写进轮次记录，**禁止把「无消费者」当删除理由**。

1. **重复副本**：本轮实现里有没有与既有组件/引擎**同一能力的第二份实现**？（典型：树展平/勾选父子联动被多个树类组件各写一遍；FlexBox 拼装被多个布局组件各拼一遍）——有则删副本、抽单一实现，只动实现不动能力面。
2. **多入口**：同一能力有没有多个入口/查询口应合并？（查询口、控制动词、数据格式随标准实现保留，随迁不得裁剪）
3. **引擎增量复盘**：本轮改/新增的引擎能力（`ui/rendering`、`ui/kit/internal/prim`）是否签名最小、能否被后续组件复用？只服务一家的不进引擎（AGENTS.md「渲染分层归位」）。
4. **回归护栏**：收敛改动后重跑本轮全门禁 + 受影响组件的门禁，红了不合入。

**判据**：两问（重复副本 / 多入口）有明确结论——要么"已并/已删，证据见 X"，要么"无重复"；引擎增量有"最小签名 + 复用面"结论。缺结论 = ⑦ 未完成。

**收敛口径（2026-11-25 裁决）**：① 收敛=**结构收敛**（去重/并口/引擎最小化），**性能优化属⑥单列**；② 允许「无重复=零改动结案」（只写结论），禁止为收敛而收敛/过度抽象；③ 证据=**file:line**（复用了哪个既有实现/删了哪份副本），非口头「无重复」；④ 触及引擎/共享组件→重跑本轮全门禁+受影响组件；跨多组件→全窗 regression（隔离环境）。

### 2.3.2 每轮开工/收工硬检查单（2026-11-25 增补，硬；禁止自测自验）

> 事故出处：某轮把「基座子树 ctx 继承」「改已绿组件读 ctx」当小改，只跑一条单测 + 局部构建就提交，漏了 V9 重认证与基座回归——即「自己定及格线」的自测自验。本条把它变成不可绕的开工/收工门槛。

**开工检查单（动手前，缺一项不许写代码）**

1. **定轮次类型**（§2.2 六类之一）：新组件 / 缺口补齐 / 视觉对齐 / 性能整改 / 全局校准 / 基准升级。跨组件或改变多组件共性行为的，按「缺口补齐/全局校准」**单列一轮**，禁止当成组件轮里的顺手改。
2. **影响面评估**：列出改动文件/包，并打标——
   - 触及**已绿组件**（语义/解析链/绘制变化）→ 打 **V9 重认证**；
   - 触及**基座/引擎**（`ui/rendering`、`ui/kit/element.go`、`build_context.go`、`scope/`、`ui/theme`、`prim/` 等非单组件文件）→ 打 **全窗回归**（真窗车道仅隔离环境）。
   - 触及**组件底层/共享件**（被 ≥2 组件复用、或非某一单一组件专属的文件——如 `ui/kit/popup_host.go`/`popup_registry.go`/`input_scope.go`/`window.go`，或任何新能力被多组件复用的接线）→ 同样打 **全窗回归**；**禁止以「只影响当前/某个组件」为由只跑该组件门禁**。判定不清一律从严（按底层/共享件跑全窗回归）。
3. **依据**：数值/行为来自基准源码或真源文档（`spectools ingest` 底稿），不凭印象。
4. **用例先行**：先写/改机读用例并令其**先红**（组件真窗内放不下时，用包内 headless 断言或组合验证窗用例），实现后转绿。
5. **冗余/复用复盘**（同源：AGENTS「能力存留与删除依据/收敛」）：先 grep/检索既有组件·引擎·prim 实现，判定「复用 X / 合并 Y / 新增 Z（理由）」；能复用/合并的不新增，**同一能力的第二份实现=缺陷**。
6. **根因与修复层**（同源：AGENTS「动手修门槛/禁止在示例层绕引擎洞」）：写清现象+复现+定位行；修复落**能力实际所在层**；**禁止示例/上层绕过、禁止临时补丁压制现象**。
7. **更优解检索**（同源：AGENTS 开头理念「坚信最优解/拒绝将就」）：查 Flutter/Skia/antd 源码与真源文档，记录采用方案；若采妥协方案，必须写「更优解为何不可行」。

**收工检查单（提交前，缺一项不许提交）**

1. **改已绿组件 → V9 重认证全绿**：`-spec-auto` 四主题 failed=0、真窗 `--audit` 四主题 failed=0、`-fp check` 四主题 Δ=0、`api-audit` red=0、`coverage` PASS、**官方读数对账 0 红/0 unmatched**（styletruth computed/token + browserbase rect；产物 `examples/kit/<name>/testdata/official_dom_<theme>.json` + diff 报告）。
2. **改基座/引擎/组件底层共享件 → 回归**：`go build ./examples/...` 全绿 + **全窗 `spectools regression`**（真窗车道**仅** `GPUI_REGRESSION_ISOLATED=1` 隔离环境跑）。**组件底层/被多组件复用的共享件（popup_host/registry/input_scope/window/prim 等）的增改同此门禁，禁止以「只影响当前组件」为由跳过全窗回归**；只有改动完全落在某组件专属文件时才可只跑该组件门禁。
3. **新能力/新组件**：对应 spec/门禁齐全；**官方读数对账 0 红/0 unmatched**；性能四阈值实测。
4. **收敛两问**有结论；引擎增量有「最小签名 + 复用面」结论。
5. **文档三处**：PROGRESS 行 / 轮次记录 / 组件 spec（公开 API 变则加 API_LEDGER）。
6. 探针已删；只提交本人文件。
7. **轮次记录四必填**（缺一块=⑦未完成）：冗余复盘（复用/新增证据）/ 根因与修复层（非补丁）/ 方案取舍（更优解）/ 完美形态四象限自评。
8. **机器门（提交前跑）**：`tools/roundgate.sh` 与 `tools/dockey.sh` 退出码均为 0（前者查轮次四必填；后者查文档体系一致 + roster/产物完整性 `tools/plancheck.py`，待复核队列只报不红）。
9. **正确性机器门**：真窗 `--audit` 自动含视觉不变式扫描（L1 v0：text-invisible/rect-zero，报告在审计 JSON `lint` 段）；官方 rect 自动对账 `go run ./scripts/spectools officialrect --component <n> --theme <t>`（尺寸 h/间距 hard + 宽度 info，报告面；hard 清零后该组件加 `--strict`）。**该方法已开启 strict 的组件**：`GPUI_LINT_STRICT=1` 下 findings 必须为 0；未开 strict 的组件：轮次记录必须写明本次 findings 数与去向（修复/入账），禁止无视。矩阵与阶段见 [CORRECTNESS_GATES.md](CORRECTNESS_GATES.md)。
10. **只有 1–9 全绿，才执行「⑦ 提交」**。

**红线（违反=轮次未完成，禁止用任一当豁免）**

- 用「一条单测 + 局部构建」当完成证据 = **自测自验 = 假绿**。
- 改已绿组件不跑 V9 = 未完成；改基座/引擎不跑回归 = 未完成。
- **先提交后补门禁**（顺序倒置）= 违规；门禁必须先于提交。
- 「小改」不构成跳过开工/收工检查单的理由。
- **未做冗余复盘的新增/改动 = 冗余缺陷**（能复用不新增；第二份实现=对）。
- **示例/上层绕根因、或临时补丁压制现象 = 打回**（修在能力所在层）。
- **放弃更优解却不写理由 = 将就 = 打回**；组件非完美形态（四象限缺）却宣称完成 = 未完成。

### 2.4 「完整形态对齐」判定公式（四象限）

一个组件达到**完整形态对齐**，当且仅当四象限全绿——缺任何一个象限只能标"部分"，缺口如实写进总账：

| 象限 | 覆盖内容 | 验收通道 |
|---|---|---|
| API 面 | 属性/事件/方法全集、受控+非受控、零值安全；**API 覆盖率 = 已实现数 / 官方 API 表行数（ingest 即时提取）**，写进组件 spec | spec.json 六源镜像块 + spectools 双向对账 + 值语义单测 |
| 视觉形态 | 官方 demo 全集（形态清单）× 状态矩阵 × token | token 黄金值 + 数值断言（L2/L4） |
| 交互行为 | 指针/键盘/焦点/浮层/受控回显 + 豁免语义 | 交互注入断言（L3，审计执行器） |
| 动态效果 | 声明的动画逐帧差为真（非死动画，D2）+ 静止窗零逐帧差（G-12 反向断言） | colorDelta 逐帧差断言 |

体系级前提：三套主题算法（默认/暗/紧凑）下四象限各自成立；locale 切换后文案断言跟随——体系层不成立时，组件层"对齐"不算数。

### 2.5 新人 / 新会话：可执行 & 可续做协议（硬，2026-11-25）

> 目标：任何人（新人/新会话）不看历史、不靠口头交接，也能「从零开发一个新组件」或「接手一个半成品」并走到可验收。凡缺本协议所要求的留痕，视为上一轮未完成。

**A. 入口阅读顺序（新人首日 / 每次新上下文，按序）**
1. `AGENTS.md`（硬规则）→ 2. 本文 `COMPONENT_DEV_MODE.md`（干法）→ 3. `PROGRESS.md`：先读「当前态」行 → 目标组件行 → 最新「轮次记录」→ 4. 目标组件：`examples/kit/<n>/spec.json`（已有规格/用例/差异）、`examples/kit/<n>/`（窗现状）、`docs/antd/<n>.md`（产品真值）。
> 最小集一句话：**状态看 PROGRESS，做法看 DEV_MODE，规格看 spec.json，产品真值看 docs/antd/<n>.md。**

**B. 组件状态机（只认 5 态；状态写进 PROGRESS 行）**

| 状态 | 标记 | 判定 | 下一步 |
| --- | --- | --- | --- |
| 未开 | `⬜`（空目录=未建） | 尚未动手 | 从 STEP0 起走完整七步 |
| 进行中 | `🟡`（有 spec 未绿 / 有 WIP） | 已在做 | 按 C「续做协议」接手；WIP 优先收口 |
| 待复核 | `🟨` | 自洽绿（旧口径 🟩）但无官方读数证据 | 跑官方读数对账，0 红/0 unmatched 后转 🟩 |
| 绿(趋近零差异) | `🟩` | 门禁 + **官方读数 0 红/0 unmatched** + roundgate/dockey 全绿、`differences` 仅 C11-B/平台 | 维护；依赖回补/基准升级→重认证轮 |
| 阻塞 | `⛔`（依赖 X / 引擎洞） | 能力/依赖缺失 | 登记 CAPABILITY；解除后回填；**禁止假绿** |

**C. 续做半成品（Resume，按序，缺一不续）**
1. `git status` / `git log`：列出 WIP 未提交文件；只接管**与本组件相关**的，他人/别线改动禁止覆盖（必要时分文件提交并说明归属）。
2. 读 PROGRESS 行 + 最新轮次记录：做到哪、缺口、坑与教训。
3. 读 `spec.json`：已落 api/demos/case/差异。
4. 判定停在七步哪步：无 spec→STEP2；有 spec 无窗/窗未接审计→STEP4；有窗未绿→STEP5；绿但未文档/未过 roundgate→STEP7。
5. **先跑一遍现状门禁建基线**（命令见 D），红则先修再续，不许在红基线上叠改。
6. 全程遵守 §2.3.2 开工/收工检查单。

**D. 可照抄命令（新人直接复制；X1 环境先导）**

```bash
export LD_LIBRARY_PATH=$PWD/lib WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so
N=<component>
go run ./scripts/spectools ingest  --component $N     # 官方六源 → official.json
go run ./scripts/spectools specgen --component $N     # v2 骨架（手写 case 后落 spec.json）
go run ./scripts/spectools validate --spec examples/kit/$N/spec.json
go run ./scripts/spectools coverage --spec examples/kit/$N/spec.json
for t in default dark compact dark-compact; do
  go run ./examples/kit/$N -spec-auto -theme $t       # headless failed=0
  go run ./examples/kit/$N --audit     -theme $t       # 真窗 failed=0
done
go run ./examples/kit/$N -fp baseline -theme default   # 首建基线；之后 -fp check 四主题 Δ=0
go run ./scripts/spectools api-audit --component $N    # 实现面三态 red=0
go build ./examples/...                                # 基座改动才需（全示例编译）
go run ./scripts/spectools regression                  # 全窗；真窗车道仅 GPUI_REGRESSION_ISOLATED=1 隔离环境
tools/roundgate.sh && tools/dockey.sh                  # 收工两门：轮次四必填 + 文档体系一致
```

regression 基线语义（K25，2026-12-16）：real 车道先探测二进制 `-h` 是否声明 `-audit`——无该通道的基建/legacy 窗按 **SKIP** 计（`-spec-auto` 由 headless 车道覆盖）；旧 `-auto-only` 车道按 v2-only 标准退役（无 spec.json 窗 SKIP）；窗口 `-audit` 自报 `{"status":"deferred"}` 后正常退出的按 **SKIP** 计。SKIP 必须带理由、不冒充 PASS、不计 run_fail；`pass=true` 要求 build_fail=0 且 run_fail=0。

**E. 阻塞 & 能力前置登记（防假绿）**
- 依赖能力未建 → spec `differences/gaps` 标「**待回填（依赖 X）**」；PROGRESS 行打 `⛔`+依赖；**禁止示例层绕过、禁止摆假交互件**。
- 依赖补建后 → 按 spec 回补，走该组件重认证轮（V9）。
- 统一维护 **PROGRESS 末「能力前置 / 阻塞登记」表**（能力 / 影响组件 / 状态 / 验收）。

**F. 1:1 边界（防止把「绿」当「完美」）**
- `🟩` = **趋近零差异 1:1**（容差内 + `differences` 仅 C11-B/平台真不可做）；不是“任意挂账的绿”。
- `-spec-auto`/`--audit`/`-fp` 绿只证**我方自洽/无回归**，不证与官方一致；与官方一致必须跑 `spectools styletruth`（computed/token）+ browserbase（rect）读数对账，判据 **0 红 / 0 unmatched**。**每组件轮次必跑一次官方读数对账，建/大改基线必重跑**；CAPABILITY_ROADMAP P1 的 `officialcheck` 落地后并入每轮机器门。
- **零差异 1:1** 需能力前置清零（CAPABILITY_ROADMAP：全局 ctx 接线 / 动效快照 / 官方对账工具 / 挂账池）+ 每轮官方对账；未清零前禁止标「完美 1:1」。

**G. 交接最小集（会话末/轮次末必留，缺一=本轮未完成）**
- PROGRESS 行（状态+证据+缺口）、轮次记录（§2.3.2 四必填）、`spec.json`、`git`（已提交/未提交清单）。
- 有此四样，他人可无口头交接续做；缺任一样，续做者按 C.1 视为「不可续 = 未完成」上报。

**H. 假绿判定（验证 commit 四样）**：`🟩` 行的「验证 commit」必须 `git show <commit> --stat` 能看到 **源码 + 单测 + 真窗(examples) + 本表行** 四样；缺一 = 假绿。

---

## 3. 对标卡模板（每轮立项输入）

```markdown
### <Comp> 对标卡（基准 antd 6.5.1）
**状态矩阵**：normal / hover / active / disabled × 各变体 → bg / fg / border 的 token
**几何**：控件高、圆角、字号、内边距、图标尺寸（逐项标 token 名）
**交互规则**：指针 / 键盘 / 焦点 / 受控语义 / 禁用语义（含"点击已选中项无变化"等豁免语义）
**demo 覆盖表**：官方 demo 逐个 → 本项目状态（已对齐 / 缺失 / 不适用+理由）→ 本轮动作
**缺口清单**：本轮不做、如实标注的子项
```

填写规则：

1. **数值全部来自基准源码**（ingest 即时提取），不截图、不目测（V1）；
2. "不适用"必须写理由（示例：Button.href——桌面画布无 `<a>` 语义，用点击跳转回调标注）；
3. 官方 demo 清单逐个过、一个不漏——demo 覆盖表就是对齐的验收清单。

---

## 4. 组件原型 × 必配覆盖矩阵

新组件立项先归类原型，再按下表配齐断言与模板（"必配"=不可豁免）：

| 原型 | 例 | 必配断言 | 必配交互模板 | 专项规则 |
|---|---|---|---|---|
| 录入控件 | Input / Slider / Rate / Switch / Checkbox | 状态矩阵 token 色、禁用专色、几何尺寸 | toggle / input-focus / input-type / slider-jump / rate-set | 实例池 C1；状态自持 A6；文字 minRatio 实测 V7 |
| 选择浮层 | Select / Dropdown / AutoComplete | 触发框 token、选项浮层、提交值 | select-open-close（开→选→关→**重开**） | 浮层三关闭通道 C5；视口外采样禁用 V5 |
| 展示组件 | Badge / Avatar / Card / Statistic | 形状几何+色占比、文本、边界（溢出/空态/长文本） | 无（被动锚） | 被动锚 A4；跨视口用 exists+geometry V5 |
| 状态复合 | Tabs / Segmented / Steps / Tree / Tag | 选中指示迁移、指示物 token | segment-select / tree-node-select / collapse-toggle | 热区分流 A1；index 锚 A3 |
| 反馈浮层 | Modal / Drawer / Notification / Popconfirm / Tooltip | 浮层出现/关闭、遮罩语义 | overlay-dismiss（开→Esc/外点关） | 开关拆两例；第二击不打触发按钮 |
| 图表/画布 | chart-*/canvas-* | 系列色 colorRatio、几何存在性 | animate（有动画时） | 半透明断言用混合后色 V6；封闭几何填充扇区（性能红线 §11.2-6） |

---

## 5. 组件 spec（spec.json v2，每组件一份验收规格）

> 立项时建、实现中维护、轮次结束时如实。**位置不变：`examples/kit/<name>/spec.json`**，与窗/基线/需求文档四位一体。
> **spec v2 schema（三块/字段/六源定义）单一真源 = [COMPONENT_MASTER_PLAN.md §3](./COMPONENT_MASTER_PLAN.md)；本节只讲「本轮怎么填/用」与旧制废止口径，不重复定义 schema。**
> 旧验收制（v1 assertions[]/variants/matrix/behavior[]、`-auto-only`、PNG/Golden、探针/墨量）**已废止删除，全仓只存 v2 一套**（2026-11-21 裁决，见 MASTER_PLAN §3）——历史实现一律按 v2 重认证，重认证前 = **未验收状态**（旧门禁绿不构成验收证据）。

### 5.1 11 字段模板（对标卡块+用例块的人类层）

1. **归属**：实现文件（kitFiles）；demo 窗 id
2. **基准**：官方样式源码位置 + 官方 demo 清单范围（ingest 即时提取）
3. **API 面**：属性/事件/方法（含受控语义、零值策略——新字段零值陷阱须给构造器，C6）
4. **视觉规格**：token 引用 + 几何数值 + 状态矩阵（继承对标卡，落定后回填实测）
5. **交互规格**：指针/键盘/焦点/浮层语义；禁用语义；豁免语义清单（"正确但无变化"）
6. **demo 卡**：卡清单（每卡一个用例分区；含正常/禁用/边界：溢出、空态、长文本）
7. **定位锚**：交互锚/被动锚/index 锚，命名（kebab-case，组件名前缀）
8. **用例验收**：L1 结构 / L2 外观 / L3 交互模板+特例 / L4 基准数值——各层要点与数量下限
9. **性能预算**：mount/首帧/稳态/失效重绘实测值；批量场景声明（≥100 实例）
10. **缺口清单**：本轮不做、如实标注
11. **实现要点**：本组件已知坑、复用判定（组合复用原语 vs 原语自绘 + 理由，C4）

### 5.2 原型实例要点（收录自原规范，试点参照；**示例数值出自 antd 5 教学样本，一律按 6.5.1 ⟦源码落定⟧ 重生成，不沿用**）

- **Button（录入原型）**：五种 type 状态矩阵逐格断言；icon-only 宽=高；loading 忽略点击且旋转（D2 逐帧差）；ghost 全程透明；href 不适用标注。
- **Tag（状态复合原型，F1 下一件）**：默认=灰底 colorFillQuaternary+描边+深字；显式 Color=浅底 40%+同色文字+淡描边；checkable 选中=主色实底白字；**× 热区=右缘 16px，复合控件热区一律根节点 Opaque+局部坐标分流（A1）**；closable 真实移除（absent）+ checkable 切换。
- **Modal（反馈浮层原型）**：宽 416；**每预设拆两例**：开验（浮层计数=1+圆底语义色 colorRatio+按钮文本）/ 关（点确认后计数=0）；每例开头自动清残留浮层；Esc/外点关闭；遮罩不透传（C5）。

---

## 6. 声明式用例模型（用例文件定义）

### 6.1 文件结构（spec.json 用例块）

```jsonc
{
  "id": "<feature>",
  "structure": {                        // L1 结构断言（每窗必备）
    "sections": ["<demo 卡标题>"],       // 必须与页面 demo 卡标题同源（stale 即红）
    "apiRows": 8,                       // API 表行数下限
    "minElements": 5                    // 可交互元素枚举下限
  },
  "sections": [{                        // 分区用例
    "name": "<demo 卡标题>",
    "cases": [{
      "name": "用例名",
      "given":  { "scrollTo": "<锚>", "closeOverlays": true },   // 可选前置
      "target": { "anchor": "<交互锚>", "text": "<子串过滤>", "index": 0 },
      "when":   [ { "click": { "frac": [0.5,0.5] } } ],          // 模板用例 when 留空
      "then":   [ { "template": "toggle" }, { "kind": "colorRatio", "...": "..." } ]
    }]
  }],
  "exemptions": [ { "case": "…", "reason": "基准语义：选中项点击无变化" } ]
}
```

铁律：**禁止绝对坐标**（只允许 frac 相对坐标 0–1 与锚定位——DPI/版心变化不让用例失效；**v1 的 `pixel:(x,y)` 原语就此废弃**）；分区名与 demo 卡标题同源（有出入即用例过期，门禁报 stale）；豁免最小且有理（组件缺陷不许写进豁免）。

### 6.2 操作集（when）

click（按下→按住帧→抬起，与真实点击同构）/ typeText / key / wheel / hover / moveOut / wait。执行器每 case 前后自动：关残留浮层、moveOut 清 hover、等帧落地——**用例不写清理步骤**。

### 6.3 断言集（then）——本项目实现映射

| 类 | 断言 | 语义 | 本项目通道 | 状态 |
|---|---|---|---|---|
| 结构 | exists / absent / count | 节点存在/不存在/数量下限（全树或视口 scope） | `uitest/specprobe` Rects 计数 | ✅ |
| 几何 | geometry | 相对参照的方位/尺寸/邻接（rightOf / below / 宽高区间 / inViewport） | `uitest/specprobe` geometry | ✅ |
| 颜色 | color（区域均色）/ colorRatio（目标色像素占比）/ colorDelta（相对 case 起始帧变化占比） | 颜色期望优先 token 引用；硬编码必须注 token 名 | `uitest/specprobe` sample（真帧=Window.Snapshot） | ✅ |
| 描边 | borderWidth / borderColor | 扫描线测边框宽/行均色（1px 边框唯一可靠通道） | `uitest/specprobe` scanBorderWidth/Color | ✅ |
| 文本 | text | 节点子树文本子串 | `uitest/specprobe` Texts（TrackedRect 子树收集） | ✅ |
| 焦点 | focus | 焦点归属 | FocusedAnchor（驱动采集） | ✅ |
| 浮层 | overlay | 浮层计数（popup/tooltip/modal/toast 分带） | 求值器 ✅（evalOverlay）；**宿主计数采集 ❌建**（run.go Overlays 恒空 map，G1/G2 栈计数口未接线，ISSUES.md（跨线 K4）） | 🟡 |
| 滚动 | scroll | 页面级滚动偏移变化 | Window.PageScrollY | ✅ |
| 对齐 | centeredIn / sideIn | 图标居中/方位 | `uitest/specprobe` 派生 | ✅ |
| 组合 | template | 展开标准交互断言组（§6.4） | `uitest/audit` 模板展开（toggle/overlay-dismiss/disabled-no-op/select-open-close/scroll-roundtrip） | ✅ |
| L4 数值 | fact / token / state / a11y（v1 保留通道） | 组件 resolve 面/Token 值/状态位/无障碍 | specprobe 现有文法原样保留 | ✅ |

> **扫描线/采样配方细节（上游 06-COMPONENT-TEST-SPEC §3 全文吸收，2026-11-21）**
> ——写边框/色断言前必读；实现细节以 `uitest/specprobe` 为准（上游参数名/默认值
> 是参考，本实现已按本会话语义修正 colorDelta 上限）：
> - `borderColor` 扫描线：参考色取**边框后、文字前**的窄带；横向取 **25%..75%**
>   避开圆角弧区；**1px 边框颜色断言必须用 borderColor**——frac 带采样会被
>   整数截断与设备像素对齐位移剪掉 crisp 行（divider API 表格线教训实证）；
> - `borderWidth`：扫描线测顶部边框宽度，差异最大的行=边框行；
> - 绝对色断言的**通道序（BGRA→RGBA）必须在执行器单测里钉死**——通道颠倒时
>   "变化量"判据无感，但绝对色断言会暴露（上游实测 #BAE0FF 被读成 #FFE0BA）；
> - 细弧线小相位差：阈值计数必漏，观察窗多次采样取最大 meanAbsDiff
>   （spinner-spin 模板细节）。

### 6.4 交互模板库（按原型选配，§4）

| 模板 | 适用 | 展开断言要点 |
|---|---|---|
| toggle / half-check | 开关/复选 | 切换往返、指示物对侧端点色互换、半选→全选 |
| radio-select | 单选 | 圆点迁移（点中=主色、组内其余≠主色） |
| segment-select | tab/segment/page | 选中指示迁移；**点击已选中项→豁免** |
| slider-jump / rate-set | 滑杆/评分 | 点击取值/前 k 项着色 |
| input-focus / input-type | 输入类 | 焦点归属、边框光晕、键入回读 |
| select-open-close | 下拉类 | 浮层 +1 → Esc 归零 → **重开**（覆盖句柄复位） |
| overlay-dismiss | 浮层类 | 出现→Esc/外点关闭 |
| disabled-no-op | 任意禁用元素 | 区域/全帧/中心/按住**四重零变化**（反向断言） |
| button-press | 按钮 | active 色占比显著高于 hover 基线（压下效果） |
| spinner-spin / animate | 动画 | 逐帧像素平均绝对差峰值非零 + 帧号增长（持续动画用 no-still 模式跳过静止对） |
| 表格/树/折叠 | 行选/节点选/面板 | 行高亮唯一、节点高亮、内容区高度变化 |

### 6.5 覆盖分层（验收深度递进）

| 层 | 内容 | 范围 |
|---|---|---|
| L1 结构 | 卡标题齐全、API 表行数、元素枚举下限 | 全部窗 |
| L2 外观 | 关键色块/边界/禁用专色断言 | 全部组件窗 |
| L3 交互 | 模板 + 本窗特有交互用例 | 全部对标窗 |
| L4 对齐 | 基准源码数值：token 色值、关键几何、状态矩阵逐格 | 全部对标窗 |

### 6.6 编写纪律（七条，违反即用例无效）

1. 分区与 demo 卡标题同源；2. 禁绝对坐标；3. 色期望优先 token，硬编码必须注 token 名；4. 模板打头、特例补刀；5. 豁免最小且有理；6. **改组件先改用例（red→green）**；7. 新窗=新用例，无用例的窗自动退回启发式并标记。

### 6.7 用例清单生成规则（立项时生成，不预写）

**生成时机**：组件立项（七步闭环 STEP 2）。**生成来源**：`spectools ingest` 即时提取（组件全集/demo 全集/样式全量/测试全量机器镜像）——官方 demo 全集 = **形态清单** = demo 卡 = spec 分区名（一一对应）。

**每组件清单的生成骨架（六部分）**：

1. **G 系列通用用例**（17 条全量套用，2026-11-21 用户裁决"所有都要测试动的场景"扩至 17）：G-01 存在+主形态几何｜G-02 默认文本渲染｜G-03 hover 反馈｜G-04 按压反馈｜G-05 禁用 noOp+禁用专色｜G-06 键盘聚焦｜G-07 尺寸三档｜G-08 暗色主题 token 跟随｜G-09 回调证据（文本回显/计数/浮层）｜G-10 多实例独立性（≥3 实例互不串状态）｜G-11 边界卡（长文本/溢出/空态）｜G-12 静止窗零逐帧差反向断言（无意外常驻动画）｜**G-13 滚轮注入往返**（下滚偏移真实变化=注入送达证据+上滚回顶钳位归零，scroll-roundtrip 模板）｜**G-14 hover 往返恢复**（进→效果→出→效果消失，防 stuck——icon 窗 Leave 合成教训）｜**G-15 连点防重**（快速连点→只算一次）｜**G-16 窗口 resize 重排**（调大小→内容重排/滚动条出现→回基线不错位）｜**G-17 动效序列采样**（动画进行中逐帧采样，不只首尾——spinner 角度/波纹半径）；
2. **S 系列形态用例**：按原型（§4）选配交互模板 + 本组件特例；断言按 §6.2/§6.3 记法书写，每行 1:1 翻译成 spec.json 用例块；
3. **补充维度用例**：立项时从候选中选定（键盘无障碍/性能/国际化/主题定制/容错/响应式/一致性/平台环境/防御性/稳定性），落入 G-13 起或 S 系列，与五维同等强制；
4. **受控/回调证据链**：组件的每个事件回调配一条行为证据用例；
5. **豁免表**：仅收"基准语义下正确但无变化"的行为（如点击已选中项）；组件缺陷禁止入豁免；
6. **组合场景用例**：跨组件组合的验收独立成窗成清单（**组合验证窗独立类别**，不占"一窗一种"组件真窗白名单口径；Form×Input/Select 校验联动、Table×Pagination、Badge×Avatar/Button、Tooltip×禁用元素……）——联动、层级、浮层路由类缺陷不属于任何单组件小节，只在组合层暴露。

**数值准确性约定**：清单数值分两类——已核实锚点值（写死数字，换基准版本时逐项复核）；**⟦源码落定⟧**（清单只锁"必须断言此属性"，具体数值开发轮从锚定版本源码提取回填；ingest 即时提取的逐行镜像即提取底稿）。

**SKIP 纪律**：不适用项必须带理由（如 href）；禁止静默删行；skip 计数进报告并与 spec 声明的豁免/不适用清单对账（超基线=红）。

---

### 6.8 官方真相源五层自动化（2026-11-21 纳入，判定基准的来源全部自动化）

**"1:1"的难点不是测试机器，是"和什么比"。** antd 仓库本身是机器可读金矿——五层真相源全部自动提取，每层都有官方权威输出与我方输出同构对比：

| 层 | 官方真相源（机器可读） | 我方输出 | 对账 |
| --- | --- | --- | --- |
| token 层 | node 执行 antd seed/style 模块 → 全部 token 运行时值 | `ui/theme` Tokens | 逐值 diff（token 黄金值测试的基准自动生成，消除人工对数） |
| CSS 值层 | node 执行组件 style 函数 → 每类名计算后 CSS | ResolveXxx 值 | 断言值↔官方计算值逐条 diff（**问题一"spec 正确性"的机器保证**） |
| 结构层 | __snapshots__/demo.test.ts.snap → 官方渲染 DOM 树+className 序列 | 我方节点树转同构描述 | 逐节点 diff（层级/类名语义/顺序——结构 1:1，像素前发现错误） |
| 布局层 | 无头浏览器渲染官方 demo → getBoundingClientRect 逐元素 | TrackedRects 矩形表 | 逐元素 rect diff（布局 1:1） |
| 视觉指纹层 | 官方侧无像素（视觉真值=CSS 计算值层，见上） | 真窗帧帧缓冲读回→提取器→数字 | 我方回归基线自我 diff（跨引擎字体/抗锯齿不可逐像素比） |
| API 实现面层 | official.json api 逐行 | kit props 字段+消费链（grep 实证） | **三态逐行对账**（`spectools api-audit`）：implemented（有字段有消费链）/ diff（语义等价或缺口，必须挂 DIFF-x）/ absent（无字段）；**props-shell（有字段无消费链）不许进 diff、直接红——假面≠语义等价**（2026-11-21 typography OnClick/OnEllipsis/ClassNames/Styles 四空壳实测入规） |

配套工具（状态 2026-11-21 台账修复轮实测）：
1. `spectools styletruth`：node 执行 antd style/seed → token/CSS 计算值 JSON——**已落地**（`--tokens` token 层=extract_tokens.mjs 跑真实 antd 主题算法；`--component` DOM 计算样式读数层=bundle_demo+read_demo 编排，四主题可选；CSS 值层真值=浏览器 computed style 读数，§10 口径）
2. `spectools domtruth`：官方 __snapshots__ 解析 → 结构断言骨架自动生成——**已落地**（`--component <n>`，解析 `.snap` 块为 `{tag,classes,text,depth}` 节点序列；骨架只锁结构，断言值由开发轮回填）
3. `scripts/browserbase`：无头浏览器（playwright）渲染 antd demo → DOM 数值读数基线——**已通用化**（bundle_demo.mjs 任意组件/demo 子集/四主题 + read_demo.mjs generic/divider 双 profile + chromium 缓存回退；编排入口 `spectools styletruth`；divider 专用版已退役，卡感知对账顺序无关）
4. `spectools typegen`：antd .d.ts → Props 字段核对清单（API 面 1:1 由类型系统保证）——**已落地**（`--component <n>`；`--check` 与 spec.api 对账输出 missing_in_spec/extra_in_spec；.d.ts 取 `scripts/browserbase/node_modules/antd/lib`）
5. `spectools seqgen`：官方测试 fireEvent 序列 → when[] 步骤半自动转译——**已落地**（`--component <n>`；扫 `__tests__/*.test.*` 的 `it/test` 块 + 文件内 helper 函数，输出 specprobe Step 骨架；选择器→锚点映射由组件轮回填）
6. `spectools api-audit`：spec.api 逐行 ↔ kit 实现面三态对账（**已落地**，见 §9 门禁）

**人工环节归零**：基线采集/对比/报告全自动；人工只保留两个动作——**发批次启动指令**与**读差异报告**。

## 7. 强制规则注册表（R-编号，违反任何一条视为轮次未完成）

> 本节规则为**现行要求**（不含修订史）；`2026-xx` 事故出处/演进**已全迁** [HISTORY.md](./HISTORY.md)「规则注册表 §7 出处快照」。规则本体以本节为准。

### 验证与断言
- **V1 截图禁令**：不主动截图验证；判色一律扫描线、判形一律几何断言、判动画一律逐帧差。**基线 = 数值指纹自动生成与对账（§10），全流程无截图、无人工签字**——基线由无头浏览器渲染官方 demo 自动提取，与真窗帧同构对比，差异以数字报告。
- **V2 报告明细必查**：审计通过≠断言生效；字段名错会静默空通过。每次跑完必读报告明细。
- **V3 用例排序**：静态断言排切换模板前；模板自包含操作，when 留空。
- **V4 反向断言多卡失效**：absent/notContains 在多卡页面被其他卡同名锚干扰——改正向证据链（显示值+计数+exists 组合）。
- **V5 视口外采样必空**：色占比断言对视口外目标必 0.000——跨视口用 exists+geometry（全树可达），色占比只打可见元素。
- **V6 半透明期望=混合后色**：alpha 叠加色断言用混合结果。
- **V7 minRatio 实测设定**：墨迹占比受抗锯齿与留白稀释——按实测设，字号越小越低（XS 0.02-0.03，正文 0.05-0.1）。
- **V8 断言级 target 优先于 case 级**：改锚时同步检查两处。
- **V9 改语义必改存量用例**：视觉语义变更后，基于旧语义的断言同步改写。
- **V10 covered 覆盖面**：用例的 target 集合决定元素级校验覆盖面，改锚名必须核对 covered 是否仍覆盖该组件。

### 布局与绘制
- **L1 收缩布局链路宽度显式**：flex 段"拉伸"只在父级有界宽度下成立；收缩链路里一切宽度显式。
- **L2 同色隐形**：可见元素主色必须与常见底色有区分度；交互反馈填充一律半透明叠加。
- **L3 1px 描边**：边框按 CSS border-box 语义渲染（描边路径内缩半线宽+半整数设备像素对齐）；颜色断言一律扫描线；圆钮用顶部弧带采样。
- **L4 布局正确≠绘制正确**：节点 bounds 全对、墨迹全错——绘制修复必须像素数值对比，几何断言量不到墨迹。
- **L5 通栏线**：收缩容器里的通栏分隔线必须有交叉轴拉伸来源，主轴拉伸不适用。

### 交互与热区
- **A1 复合控件热区=根节点 Opaque+局部坐标分流**：子节点手势+根穿透不可靠；热区带宽按基准语义定（右缘 14-16px）。
- **A2 小元素锚点击前验证 bounds**：带 margin 时定位 bounds 可能与渲染位置不一致——改打根+frac 热区。
- **A3 index 锚序=构建顺序**：无文本节点文本锚必败，index 唯一稳定，序=构建序（分区×每分区节点数），不是视觉顺序。
- **A4 交互锚与被动锚不共存**：同节点 interactive 覆盖 passive。
- **A5 模板时序假设**：复用交互模板前核对"动作后必然静止"类假设与组件生命周期匹配（持续动画组件用 no-still 模式）。
- **A6 状态自持与回调解耦**：选中/切换/开关是状态自持，回调只是通知——回调 nil 不改变核心交互语义。

### 组件构建
- **C1 实例池**：跨重建实例一律字段/包级持有（页码、页签、复选框类）。
- **C2 基座接线五件套**：指针接收器+嵌入基类+状态绑定+实例身份 key+失效请求走专用通道（防递归）。
- **C3 回调后文本更新通道**：用基座组件的文本+标脏通道，勿用动态闭包。
- **C4 组合复用判据**：**组合级组件复用原语、原语图形自绘**（Flutter 哲学佐证：CheckboxListTile 组合 Checkbox、AlertDialog.actions 传 TextButton）；自绘须写理由。
- **C5 浮层规则**：Esc/外点/锚消失三关闭通道齐；关闭回调复位句柄；浮层内坐标依赖同步布局写；高度自适应考虑 Show 当帧内容未布局；通栏形态需要引擎暴露视口查询。
- **C6 新字段零值语义**：复合字面量新字段零值陷阱——给构造器设安全零值。
- **C9 props 入面纪律**：props 新增字段必须**同时**有消费链才能进公开面——预留字段禁止入面。Go 编译器/vet 对"导出字段无消费者"静默（OnClick/OnEllipsis/ClassNames/Styles 四空壳实测），本条是源码规则兜底；合入前 api-audit（§9）props-shell 即红。
- **C10 API 实现面三态对账**：spec.api 每行必须标注 kit 面三态——implemented（有字段有消费链）/ diff（语义等价或缺口，**必须挂 DIFF-x 编号**）/ absent（无字段，官方功能未做）；**props-shell（有字段无消费链）不许进 diff、直接红**。apiRows 断言只证明"官方行渲染进表"，本条执法"行 ↔ 实现面"——镜像≠落实（typography 75 行表全绿而实现面是子集的假绿实测）。
- **C11 web 专属面口径**：本项目以 **Flutter 语义实现 antd 的外观/功能/行为**——antd web 的**实现方式专属 API**（CSS class 钩子 classNames、CSSProperties 行内样式 map、DOM tabIndex、剪贴板 MIME format、ReactNode 图标/文案定制等）在 Flutter 语义下**无对应物**，处置=spec 标 diff 挂 DIFF-x 写明语义等价（样式经类型化 props/token 直出，如 DividerStyles），**禁止为其在 Go 侧造 CSS/DOM 对应物**；照抄 web API 名进 props 前先问 Flutter 语义对应物是什么，无对应物的抄名字段一律删除（接口全量切换制）。antd 的外观/功能/行为本体（装饰效果、省略、复制/编辑、点击、语义色）仍全部按真源实现。
- **C11 二分**：**C11-A 能力型**（classNames/styles 的类型化等价、ReactNode 定制→Widget 插槽、tabIndex→focusable、剪贴板 MIME→clipboard 类型、getPopupContainer→浮层挂载、aria→a11y 面）= **功能化 → implemented（不实现 CSS/DOM）**；**C11-B 机制型**（csp/prefixCls/CSS 级联/动画 play-state/DOM ref/data-*）= 平台 diff。**判定铁律**：去掉该 API，用户能否感知差异？能→A，不能→B；再问 Flutter 对应物（Theme/Container/FocusNode/ClipboardData…），答不出→B。
- **C12 组件构成与能力分期**：组件的表现形式=**底层源组件（prim）组合+已实现组件复用**。功能所依赖的能力（剪贴板宿主接线、textarea 输入件、浮层组件等）尚未建时——**允许先不实现，spec 如实标注"待回填（依赖 X）"，能力补齐后按 spec 回补**；**禁止虚假宣称**：窗内摆出交互件而末端不通（点了复制剪贴板没内容、点了编辑框不出现）=虚假功能，处置=末端断的操作符/交互件不组装（或整体撤下），spec 差异挂账。
- **C13 功能链末端判定**：`implemented` 的判定=**用户可感知末端全通**——copyable=剪贴板真写入内容；editable=编辑框真出现且可提交；浮层=真弹出。状态机完成+末端断=**部分实现**（spec 标"状态机✓/末端待 X"），api-audit 的消费链 grep 只是必要条件不充分；真窗交互断言必须断言**可感知末端**（剪贴板内容/编辑框出现），回调计数只是中间证据。

### 动画
- **D1 死动画禁令**：构建期算一次相位烘焙进节点属性=死动画——相位必须在**渲染闭包内按墙钟实时算**+组件级动画声明。
- **D2 动画断言=逐帧差**：声明动画≠动画生效——一律逐像素平均绝对差+帧号增长双判据。

### 呈现/合成
- **V11 模板自包含**：使用 `template` 的用例 `when` 必须留空——同时写 `when.click`+`template` 会双重点击（toggle 切两次状态错位，上游试点实测）。
- **V12 通道序钉死**：绝对色断言的通道序（BGRA→RGBA）必须在执行器单测里钉死——通道颠倒时"变化量"判据无感，绝对色断言才暴露（上游 #BAE0FF→#FFE0BA 实测）。
- **V13 状态改变/滚动注入等呈现帧**：hover/click/moveOut（有 hover 历史）/scrollTo/wheel（偏移真变化）后必须等 Presents（上屏）而非 Frames（构建）——快照读合成面，构建帧≠上屏帧。滚动类以偏移变化为可观测判据，边界 no-op 零损伤不等（防超时）。**colorDelta 基线帧必须在 given 前置（scrollTo）之后取**——given 前取基线与滚动帧竞态（探针逐步帧均色定位）。静态无损伤等待（settled）仍用帧数，防零损伤窗超时。
- **L6 1px 边框断言必须走 borderColor 扫描线**：frac 带采样会被整数截断与设备像素对齐位移剪掉 crisp 行（divider API 表格线教训）。
- **L7 层偏移/滚动偏移按物理像素取整**：分数偏移把已对齐的描边/字形挪小数余量→AA 半覆盖糊化（表格线 234/241 vs 217 实测；Flutter snapOffsetToPixel）。
- **L8 垂直视口水平偏移恒 0**：水平 pan 的 dx 不得驱动 scrollX（内容整列拖出视口=贴边残留，Flutter 垂直 ScrollView 语义）。
- **A7 滚动位移帧发全区域 damage**：滚动以 transform 表达、内容录制不重录——位移露出区不发全区域 damage 即成残影（ClipRectLayer.FullAreaDamage）。
- **C7 滚动条 overlay 层 key=0 全矢量重放**：thumb 随滚动每帧变，纹理缓存必陈旧（divider 滑块不显示根因）。
- **C8 key=0/noCache 图片层必须补 phase1 damage 预测**：否则 P2 gate 活跃时该层被裁掉（滑块不显示根因之二）。
- **D3 快照/无上一帧表面回放必须全量合成+全矢量**：MarkFullRedraw 播种 + 全矢量重放（GPU blit→CPU 回读管线不通；黑帧+回放缺字教训）。
- **X1 运行环境**：kit 窗/探针运行必须带 `LD_LIBRARY_PATH=$PWD/lib WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so`（缺失=libwgpu 加载失败，探针直接死）。

---

## 8. 全自动执行协议（AI 会话 / 新成员按此逐条执行）

```
INPUT:  组件名 C（来自对标总账下一缺口，或负责人指令）

STEP 0  预检
  0.1 读总账中 C 的状态行 + C 的 spec.json（§5，若无则本步创建）
  0.2 读现有实现与 demo 窗源码
  0.3 确认版本库干净、无残留探针/trace、无旧进程占用产物
  0.4 本轮含引擎/内核层改动 → 预告附加门禁（AGENTS.md 对应条款）

STEP 1  对标卡：ingest 即时提取底稿 + §3 模板 → 差异对照 → 缺口清单（做/不做分界）
STEP 2  用例先行：按 §5「用例验收」写/改用例（red）；demo 卡增改（靠前/池化/防撞车）；V9 改存量
STEP 3  实现：按组件 spec 实现；§7 规则逐条过；新 token → 黄金值测试同步
STEP 4  修绿：单窗构建 → 审计 + 官方读数对账 → 读报告明细（V2）→ 修 → 复跑至 failed=0 且官方读数 0 红/0 unmatched；行为级新逻辑补单测
STEP 5  性能：组件级四阈值 + ≥100 实例批量（§11，不达标走 §11.3）
STEP 6  回归：单测全绿 → 枚举门禁 → 全窗审计回归（期间禁改源码）
STEP 7  收尾：删探针 → 文档三处同步（总账行/轮次记录/组件 spec）→ 门禁全绿即本地提交（推送等明确指令）→ 汇报（修复项/断言数/性能数/回归结果/遗留缺口）→ 开下一个组件

EXIT:   七步全过 + 三证齐全（视觉断言绿 + 性能达标 + 回归绿）= 轮次完成
HALT:   任一门禁两次修不绿 → 停下汇报卡点，不自行扩大改动面
```

**完成定义（DoD）**：□对标卡 □用例 red→green □实现（规则全过）□demo 卡 □审计 failed=0（明细查过）□性能阈值 □单测+门禁+全窗回归 □探针已删 □文档三处 □轮次汇报 □**感知类用例自动化**（滚动/悬停/resize 走 `--audit` 注入 + 逐帧差/数值指纹断言；组件域无人工签字，例外差异只由人工读数字报告裁决）。

> **六源→spec 组装工具链（STEP 1/2，2026-11-21 实跑验证）**：①`spectools specgen --component <name>`——从 official.json 生成 spec v2 六源镜像骨架（api/semanticDom/demos/selectors/tokens/tests/a11y + 空 benchmark/case 块骨架），对标卡与用例块在此骨架上人工完成；已有 spec.json 永不覆盖（除非 --force）。②`--audit=draft`（逐屏枚举用例初稿）**待实现**——实现前用例按 §6.7 骨架手写。

---

## 9. 用例执行与门禁

- 单窗审计：`go run ./examples/kit/<name> --audit`（存在用例文件时**以用例为主**；枚举到但未被用例覆盖的元素走启发式兜底，结果标 heuristic）。headless 逻辑门禁（spec-auto）并存，跑逻辑层 L4。
- **主题车道（2026-11-22 落地，四象限×三主题）**：`-theme default|dark|compact|dark-compact` 三车道通用（-spec-auto/--audit/-fp）；用例 `theme` 字段门控（""=任意车道，"default"=仅默认，dark/compact/dark-compact=仅对应主题车道）；fp 基线按主题分文件（<name>_frame_<theme>.json）；token 期望（token:xxx）按车道主题解析——G-08 暗色/紧凑用例断言 token 跟随，主题泛化用例期望一律 token 引用不写字面量。
- **API 实现面对账（C10，2026-11-21 起 `spectools api-audit` 机器执法）**：`go run ./scripts/spectools api-audit --component <name>`——spec.api 逐行 ↔ kit props 字段+消费链三态对账；props-shell（有字段无消费链）= 红，diff 行必须挂 DIFF-x，absent 行必须进 differences/gaps。**非零退出=轮次未完成**。apiRows 断言（表渲染）与本条（实现面）缺一不可。
- **交互断言验可感知末端（C13，2026-11-21 起）**：真窗交互用例的断言对象=**用户可感知的结果**——copy 断言剪贴板内容（宿主接线后）、edit 断言编辑态渲染出现、浮层断言真弹出；**回调计数只是中间证据**，不得单独作为功能实现的凭据。功能末端未接线时，相应交互用例=SKIP（挂 DIFF 待回填），窗内不摆虚假交互件。
- 报告：每 case 含 pass/fail/evidence；失败自动落"点击前/后"两帧；**退出码=用例失败数**（启发式失败计 warn 不改退出码，防偶发抖动阻塞门禁）。
- 稳定性铁律（执行器内置）：点击前清残留浮层、点击后移出指针清 hover、按住帧 60ms、判定用"区域/全帧/中心/按住"四重信号，**不看出帧计数**（hover 重算也会出帧）。
- 嵌套滚动：滚轮默认作用于页面级滚动容器（按面积最大的滚动节点）；驱动内嵌滚动器必须用 target 指定。
- 用例生成器：按 ingest 即时提取批量生成 L1 结构断言；`--audit=draft` 逐屏枚举产出 L2/L3 用例初稿，人工按 demo 卡分组校准。
- 场景树遍历持锁：工作线程遍历必须走容器锁内 API，回调内只读、不得再取锁。

---

## 10. 验证体系（三层真相源）

| 层 | 真相源 | 载体 |
|---|---|---|
| token 层 | 基准主题算法输出值（注释逐值标注官方值） | 黄金值测试（明暗双主题、hover/active 梯度、alpha 原始值、圆角/字号/间距阶梯） |
| 组件层 | 数值断言 | 声明式用例的 colorRatio/borderColor/geometry/text/fact/token… |
| 状态层 | 交互注入断言 | 审计执行器事件驱动 + 模板 + 无头功能测试 |

**基线 = 数值指纹（2026-11-21 定稿；2026-11-21 深夜按禁令立法原意修正）**：**禁图纪律的根本目的=证据必须以数字形态到达 AI（图片进上下文即 token 爆炸），故官方参考侧连位图都不产生**——官方侧走无头浏览器 **DOM 数值读数**（getComputedStyle 计算样式 / getBoundingClientRect 矩形 / DOM 结构树，playwright 仅作读数器，截图 API 不出现）；我方侧真窗帧经 Go 提取器在管道内消化为数字（色值网格/墨迹行带），位图不进 AI 上下文。对账矩阵：官方计算样式↔我方 Resolve 值（token/CSS 值层）、官方矩形↔我方 TrackedRects（布局层）、官方 DOM 树↔我方语义结构（结构层）；**像素级指纹（色值网格/墨迹行带）仅做我方回归基线**（自己对自己 diff，捕捉渲染回归），不与官方像素对比（官方视觉真值=CSS 计算值层——跨引擎字体/抗锯齿本就不可逐像素比）。`pixel:(x,y)` 绝对坐标原语废弃，定位走 TrackedRect id + frac。

---

### 10.1 无图参考调试替代方案（禁令的唯一目的是：证据以数字到达 AI，图片即 token 爆炸）

| 用途 | 数字通道 |
| --- | --- |
| 看官方 | demo 源码 + style 源码数值 + 浏览器 DOM 读数（computed style / rects / 结构树，只读数不截图） |
| 看自己渲染 | 真窗帧帧缓冲内存读回 → 色值网格 / 墨迹行带 / TrackedRect 矩形表 |
| 官方↔我方对照 | 数值 diff 四层：token 值 / 计算样式↔Resolve 值 / 归一化矩形 / 结构树（像素指纹仅做我方回归基线） |
| 呈现面调试 | CompositeSurfaceImage / SurfaceImage 内存读回 |
| 动画 / 布局 | 逐帧差数字+帧号 / TrackedRects 布局树读回 |

## 11. 性能预算（组件实现规则，强制）

### 11.1 阈值（缺一不提交；组件级，进组件 spec 性能预算字段）

| 项 | 阈值 |
|---|---|
| mount（挂载） | ≤ 50ms |
| 首帧 | ≤ 50ms |
| 稳态帧 | ≤ 2ms |
| 组件失效重绘单帧 | ≤ 16ms（60FPS 线） |
| 批量 | ≥100 个同类实例不降级（无 O(实例数) 每帧全局成本：全局定时器/全局 map 扫描/每帧全树遍历） |

窗级指标（fps_interval/interval_p95/raster p95/first_present/rss/cpu）保留为**窗验收项**（现 wrkit/divider performance 块口径），与组件级阈值并行、互不替代。

### 11.2 编码红线

1. 构建函数必须廉价（不做 O(大) 计算；派生数据缓存+脏标记）；
2. 渲染闭包只做录制（每帧重执行，路径构造/测量能缓存就缓存）；
3. 矢量图形控点数（**点数×行数**=填充扫描真实成本；描边场景用宽松容差，弦高≤线宽/8 视觉无差）；
4. 实例池跨重建持有（C1 的性能面）；
5. 警惕 O(n²) 组合（N 实例 × 每实例 O(M) 每帧成本）；
6. **封闭几何（环/扇区）一律填充通道，勿描边弧展开**。

### 11.3 病态处置流程

隔离复现（最小 headless 复现，A/B 隔离病态环节）→ 梯度对照（参数量化收益）→ 算法级修复（优先改算法，不调参掩盖）→ 三证齐全（视觉绿+性能达标+全窗回归绿）。**必须 profile 定位，不许猜。**

---

## 12. 工程纪律

- **提交门控**：只在负责人明确说「提交/推送」时执行；提交信息带 `[组件]/[引擎]/[文档]` 前缀，一控件一提交；AGENTS.md git 纪律（只提交自己改动的文件）照常生效。
- **探针用完删**：真窗探针（注入脚本/trace 开关/日志文件）与 headless 基准脚本，提交前必须删除。
- **回归期间禁改源码**：全量回归逐窗构建会撞编译中间态→构建失败假信号，整轮重跑。
- **产物占用**：旧进程占用可执行文件时构建会静默用旧产物——构建前确认进程退出。
- **引擎/内核层改动加跑**：动了合成/裁剪/缓存语义 → 必须加跑对应不变量测试与诊断命令（AGENTS.md §6 全量回归条款照常生效）。
- **脚本坑**：shell heredoc 写源码 `\n` 会被吃成真换行——长代码一律文件写入工具。
- **新窗口 = 新用例**：无用例的窗自动退回启发式并标记，倒逼补齐。
- **flake 治理**：交互断言的等待必须落在可观测信号上（帧号增长/浮层计数），固定 sleep 是与负载耦合的赌注；全量回归偶发 FAIL → 复跑 2 次全绿可记录放行，连续两轮同一位置 FAIL 按缺陷处理。
- **L0 门禁失败应对**（presents=0 竞态，K1 留观察）：真窗审计 presents=0 → **重试 2 次**（间隔 2s）；两轮都失败 → 上报渲染线（K1 行），**不自行扩大调试面**——首帧空计划的机制属嵌入线。
- **`--audit=draft`**（逐屏枚举用例初稿）：**待实现**——实现前用例按 §6.7 骨架手写；实现后补本条状态。
- **帧泵证伪路**（不重开）：单 outstanding 帧泵、墙钟相位、capture 自愈等是**已实证约束**（上游 ARCHITECTURE ①–⑰ 契约）——排帧链类问题先读契约再动手。

---

## 13. 本项目接入状态（对照原规范 checklist）

```
☑ Step 1  锚定对标基准（antd 6.5.1 写死进 master plan 头）
☑ Step 2  主题 token 层（三套算法 + 黄金值测试 + easing token 黄金值）——dark/compact 派生轮完成（2026-11-21，四套主题×130 token 官方 node 提取值全匹配）；余项：组件级暗色用例随各组件轮回填
☑ Step 3  demo 窗框架（一窗一组件 + 分区卡；分区标题↔用例分区同源自 v2 用例块起强制）
☑ Step 4  定位机制 ✅（零侵入归位：kit.TrackedRect 生产原语 + uitest id 寻址，组件实现零测试代码）
☑ Step 5  审计执行器 ✅（0034298b：audit 包核心 + 四模板；真窗 Driver 接线在 Step 8 试点）
☑ Step 6  headless 探针 ✅ ＋ 全量回归脚本 ✅（1993a805：spectools regression 双车道+真窗红线门）
☑ Step 7  组件基座（声明式等价）✅ ＋ locale 层 ✅（1993a805：zh_CN/en_US 镜像）＋ 图标管线 ✅ ＋ 对标总账 ✅
✅ Step 4-7：零侵入归位完成——specprobe/audit 迁 `uitest/` 独立包（组件库/引擎/组件实现零测试代码）、`kit.TrackedRect` 生产原语、`application.Window.Snapshot`、示例单文件收敛（main.go/main_test.go/spec.json 三件，official.json/skeleton/探针/v1 残留全删）
☑ Step 8 试点收尾：divider 双车道 27 用例 failed=0（K1 修复回绿）+ api-audit red=0 + 官方 DOM 读数对账 112 行 0 红（c45e562f）；Typography 跟进完成 40 用例 failed=0（c52dda78/c501fe41）——前两个 🟩 v2 组件（默认主题口径）
🟢 Step 8.5 官方真相源五层自动化（§6.8 六工具）：api-audit ✅ / browserbase ✅ 通用化（任意组件/四主题/双 profile）/ styletruth ✅（token 层+DOM 读数层，spectools 编排）/ domtruth ✅ / typegen ✅ / seqgen ✅（2026-12-17 落地，均为骨架生成器，断言值由开发轮回填）
□ Step 9  复盘试点轮 → 对照 §7 规则注册表逐条检查 → 修订本项目规则细则
□ Step 10 批次铺开（F1 Tag 起），每轮固定 §8 协议 + DoD（阶段 3）
```

**试运行合格判据**：试点组件 audit failed=0、性能四阈值达标、全窗回归绿、总账/组件 spec/轮次记录三处齐全。

---

## 附：轮次记录模板（PROGRESS.md 附录用）

```markdown
### 第 N 轮：<Comp> <做了什么>（批次，状态变化）
- **实现**：新增/修复了什么（API、视觉、交互逐条）
- **spec**：用例从 X 例 → Y 例（分区×数量）
- **性能**：mount __ms / 首帧 __ms / 稳态 __ms / 重绘 __ms（达标情况）
- **坑与教训**：踩了什么坑、根因、修法（供规则注册表增补）
- **冗余复盘**：复用 __ / 合并 __ / 新增 __（理由）；是否存在重复副本（结论：无 / 已并 __）
- **根因与修复层**：现象 / 复现 / 定位行；修在 ____ 层（能力所在层，非补丁；仅加防护请说明）
- **方案取舍**：更优解检索（Flutter/Skia/antd/真源）__；采用 __；妥协项与「更优解不可行」理由 __
- **完美形态四象限**：API __ / 视觉 __ / 交互 __ / 动态 __（各绿或缺口）
- **未做（如实标注）**：____
- **提交**：[<Comp>] 提交号
```
- **V14 祖先刷新不得重建有状态渲染对象**：elementTree.Flush 上行 refreshRender 必须走 renderChildUpdater 复用持久 render object（ScrollView viewport 等），不得 renderWithChild 新建——新建丢 scroll 状态+命中失同步+适配器泄漏（tag close 重建后 checkable 点击全失效根因，2026-11-22 双 viewport scrollY 实证；Flutter Scrollable 持久化语义）。
- **V15 受控组件 props 必须流到 State**：statefulElement.update 经 StateWithUpdate.DidUpdateWidget(old,next) 刷新 state.props——宿主翻指针+Rebuild 后组件不更新 props 则二次交互方向反（Tag Group 单选取消实证）。宿主受控翻指针后调 Window.Rebuild 刷 props 流。
- **V16 动画等待用墙钟 ms:N**：退出/入场动画完成等待用 ms:N（时长确定），不用帧数（帧率不定）；WaitFor 通用 frames:N/ms:N（旧只认 frames:30 其余落 3 帧致假红）。
