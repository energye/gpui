# 验收 / 1:1 判定（聚合索引 · 不定义）

> 地位：**聚合索引**——把“怎么判绿 / 怎么判 1:1”的权威定义汇到一处链接，**本页不重复定义**（定义见各自真源）。
> 权威级：本页仅导航；冲突以被链接的真源为准。
> 更新触发：验收口径 / 门禁 / 差异分类变化。

## 1. 判绿 / 判 1:1 看这些（全部为链接）
| 关注 | 权威定义 |
| --- | --- |
| “完全一样/1:1”的定义（趋近零差异口径） | [GLOSSARY §2](./GLOSSARY.md) + [COMPONENT_MASTER_PLAN §1](./COMPONENT_MASTER_PLAN.md) |
| 总完成定义 DoD（6 条） | [COMPONENT_MASTER_PLAN §10](./COMPONENT_MASTER_PLAN.md) |
| 四象限（API/视觉/交互/动态） | [COMPONENT_DEV_MODE §2.4](./COMPONENT_DEV_MODE.md) |
| 差异声明与 C11-A/B 二分 | [GLOSSARY §4](./GLOSSARY.md) |
| 门禁命令与判据 | [COMPONENT_DEV_MODE §2.5.D / §9](./COMPONENT_DEV_MODE.md) + [GLOSSARY §6](./GLOSSARY.md) |
| 收工两门（轮次/文档） | `tools/roundgate.sh` + `tools/dockey.sh`（[DEV_MODE §2.3.2](./COMPONENT_DEV_MODE.md)） |
| 状态符号含义（⬜🚧🟩⛔） | [GLOSSARY §1](./GLOSSARY.md) |

## 2. 一次组件验收的判定顺序（流程，细节见链接）
1. **机器门全绿**：四主题 `-spec-auto` + 真窗 `--audit` + `-fp` + `api-audit` + `coverage`（命令见 DEV_MODE §2.5.D）。
2. **差异合法**：`differences` 仅含 C11-B / 平台真不可做（GLOSSARY §4）；能力缺口不得挂账（CAPABILITY_ROADMAP）。
3. **底层回归**：改基座/引擎 → 全示例构建 + 全窗 regression（隔离环境）。
4. **收工两门**：`roundgate`（轮次四必填）+ `dockey`（文档一致性）。
5. 全过 → 才能标 `🟩`（趋近零差异达标）。

## 3. “和官方一致”怎么证（不在本页定义）
- 我方自指纹/审计只能证“自洽/无回归”，**不等于**与官方一致。
- 与官方一致靠：spec 用例 + 官方读数对账（`styletruth`/`browserbase`）+ `api-audit` 实现面；工具现状与缺口见 [CAPABILITY_ROADMAP](./CAPABILITY_ROADMAP.md)。
- 复用/底层对齐审计见 [ALIGNMENT_AUDIT](./ALIGNMENT_AUDIT.md)（**非** antd 1:1 对账）。