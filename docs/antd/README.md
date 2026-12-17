# 文档入口 · 地图 · 单一真源（唯一文档索引）

> 地位：**本文件是 `docs/` 的唯一入口/地图**。谁该读什么、某问题去哪答、文档怎么留痕，全看这里。新增/移动文档必须同步本页（否则 `dockey` 门红）。
> 术语/状态符号/1:1 口径/C11 二分 → 见 [GLOSSARY.md](./GLOSSARY.md)（**只在那里定义**）。

## 1. 真源层级（一处一件事；冲突按“唯一真源”裁定）

| 层 | 唯一真源 | 只回答 |
| --- | --- | --- |
| 目标/范围/排期/分期/1:1 定义 | [COMPONENT_MASTER_PLAN.md](./COMPONENT_MASTER_PLAN.md) | 做哪些组件（§7.1 完整 roster + 顺序）、做到什么算达标、先后 |
| 干法/流程/门禁/规则/新人续做 | [COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) | 怎么开发/验收/回归 |
| 组件状态（干到哪了） | [PROGRESS.md](./PROGRESS.md) | 每组件一行状态（仅此） |
| API 实现面台账 | [API_LEDGER.md](./API_LEDGER.md) | 公开 API 逐条记账/三态 |
| 能力前置 / 阻塞 / 解决路线 | [CAPABILITY_ROADMAP.md](./CAPABILITY_ROADMAP.md) | 缺什么能力、卡在哪、怎么解、排序 |
| 差异四类归一分账 | [DIFF_TRIAGE.md](./DIFF_TRIAGE.md) / [DIFF_WHITELIST.md](./DIFF_WHITELIST.md) / [DIFF_BACKLOG.md](./DIFF_BACKLOG.md) | 白名单（C11-B/平台）/待办（C11-A/真实缺口）/方法 |
| 差异清零执行计划（工作包/顺序/反冗余） | [COMPONENT_DIFF_CLEAR_PLAN.md](./COMPONENT_DIFF_CLEAR_PLAN.md) | 剩余差异怎么分批做、先后顺序、哪些复用/去账 |
| 冗余清理与收敛优化计划（工作包/台账/开工协议） | [COMPONENT_CONVERGENCE_PLAN.md](./COMPONENT_CONVERGENCE_PLAN.md) | 重复实现怎么并、按什么顺序、怎么验、新会话怎么开工 |
| 跨线问题 | [ISSUES.md](./ISSUES.md) | 非本线问题登记与回填 |
| 历史（轮次记录/修订） | [HISTORY.md](./HISTORY.md) | 演进（只追加，不写进规则/状态） |
| 术语/符号/口径 | [GLOSSARY.md](./GLOSSARY.md) | 状态符号、1:1 口径、DIFF、C11-A/B |
| 窗标准 | [KIT_WINDOW_STANDARD.md](./KIT_WINDOW_STANDARD.md) | 一窗一种/白名单/API 表/目录 |
| 验收判定（聚合索引） | [ACCEPTANCE.md](./ACCEPTANCE.md) | 怎么判绿/判 1:1（只聚合链接，不定义） |
| 优化/性能规则（聚合索引 + 内存专项实操 + 代码质量整改台账） | [OPTIMIZATION_RULES.md](./OPTIMIZATION_RULES.md) | 优化规则链接汇总、内存测量口径、已修/剩余清单、可读性/扩展性整改台账（§6 Q1–Q12） |
| 架构（组件模型/分层） | [ARCHITECTURE.md](./ARCHITECTURE.md) + [WIDGET_MODEL.md](./WIDGET_MODEL.md) | 分层/声明式模型 |
| 用户使用层 | [APP_USAGE_MODEL.md](./APP_USAGE_MODEL.md) | 面向使用者的 API 形态 |
| 产品真值（每组件） | `docs/antd/<comp>.md` §1 外观/§2 功能/§3 API | 组件长什么样/有哪些参数 |
| 机器验收规格 | `examples/kit/<comp>/spec.json`（v2） | 六源镜像+对标卡+用例 |

## 2. 文档地图（按层）

- **L1 规范层（稳定少改）**：`COMPONENT_MASTER_PLAN.md`、`COMPONENT_DEV_MODE.md`、`KIT_WINDOW_STANDARD.md`、`COMPONENT_1TO1_VERIFY.md`（1:1 复刻完整性验证模板）、`ARCHITECTURE.md`、`WIDGET_MODEL.md`、`APP_USAGE_MODEL.md`、`OPTIMIZATION_RULES.md`（优化规则聚合索引 + 内存专项实操）。
- **L2 执行·状态层（高频改）**：`PROGRESS.md`（状态行）、`API_LEDGER.md`、`CAPABILITY_ROADMAP.md`、`ISSUES.md`、`HISTORY.md`。
- **L3 组件层**：`docs/antd/<comp>.md`（产品真值）+ `examples/kit/<comp>/spec.json`（机器规格）+ `examples/kit/<comp>/`（真窗）。
- **参考**：`ALIGNMENT_AUDIT.md`（底层与 Flutter 复用审计，≠官方 1:1 对账）、`ARCH_DIAGRAM.md` 等。

## 3. 一问一源矩阵（同一问题只在这里答，其余只链接）

| 你要知道 | 只去这里 |
| --- | --- |
| 做什么/范围/排期/1:1 定义 | COMPONENT_MASTER_PLAN §7.1 roster + §8 队列 |
| 怎么开发/验收/门禁/检查单/新人协议 | COMPONENT_DEV_MODE |
| 某组件做到哪 | PROGRESS（仅一行） |
| 某组件 API 实现到哪 | API_LEDGER |
| 某组件机器规格/用例 | spec.json |
| 组件外观/功能（产品真值） | docs/antd/&lt;comp&gt;.md |
| 缺什么能力/卡在哪/怎么解 | CAPABILITY_ROADMAP |
| 剩余差异下一步怎么排/如何避免重复实现 | COMPONENT_DIFF_CLEAR_PLAN |
| 冗余清理/收敛优化下一步怎么做 | COMPONENT_CONVERGENCE_PLAN |
| 优化/性能规则怎么查、内存怎么测 | OPTIMIZATION_RULES |
| 别线问题 | ISSUES |
| 历史演进 | HISTORY |
| 术语/状态符号/DIFF | GLOSSARY |
| 窗怎么摆 | KIT_WINDOW_STANDARD |
| 与官方对齐程度 | COMPONENT_1TO1_VERIFY + spec 用例（官方读数 styletruth/browserbase）；ALIGNMENT_AUDIT 只答底层与 Flutter 复用 |

## 4. 阅读路径（按角色）

- **新会话 / 新人**：AGENTS → 本页 §1/§3 → DEV_MODE §2.5（入口/状态机/续做）→ PROGRESS 行 → 目标组件 spec + docs/antd/&lt;comp&gt;.md。
- **执行者**：DEV_MODE §2.3（七步）+ §2.3.2（开工/收工检查单）+ §2.5.D（可照抄命令）→ 目标 spec。
- **评审/负责人**：PROGRESS（状态）+ CAPABILITY_ROADMAP（缺口/排序）+ HISTORY（轮次证据）+ COMPONENT_1TO1_VERIFY（与官方对账）。

## 5. 文档头模板（每份文档顶部三行）

```text
> 地位：<唯一真源/参考>；本文件管 <范围>；不管 <交给谁>（链接）。
> 权威级：以本文为准 / 仅供引用。
> 更新触发：<何时必须改本文>。
```

## 6. 变更同步与文档门（防再次变乱）

- **历史只进 HISTORY**：轮次记录/修订史**不得**写进规则（DEV_MODE/MASTER_PLAN）或状态（PROGRESS/API_LEDGER）文件。
- **单一真源**：同一问题只在一处定义，其他文档只链接；新增/移动文档必须同步本页 §1/§3。
- **机器门**：提交前跑 `tools/dockey.sh`（校验：PROGRESS 无轮次记录、HISTORY 存在、能力/问题不在 PROGRESS、本页已链接 CAP/ISS/HIST/GLOSSARY/ACCEPTANCE、**§7.1 roster ↔ PROGRESS ↔ 产物完整性 `tools/plancheck.py`**）；与 `tools/roundgate.sh` 同为收工门（DEV_MODE §2.3.2）。

## 7. 组件文档统一结构

每个控件一份 `docs/antd/<comp>.md`，细度对齐 `button.md`（§1 外观 / §2 功能 / §3 完整 API / §5 参考链接 / §6 1:1 验收规格）；其“是否已实现/验收”**不在本文档**，以 `spec.json` + PROGRESS 为准。旧 v1 实现章（§4 gpui kit 实现要点、§7 工程实现规格）已按文件头「本章状态」声明删除；§6.3 的 API 表是 `spectools coverage` docsync 的机器读取源，不得删。