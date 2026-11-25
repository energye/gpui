# 验收 / 1:1 判定（聚合索引 · 不定义）

> 地位：**聚合索引**——把“怎么判绿 / 怎么判 1:1”的权威定义汇到一处链接，**本页不重复定义**（定义见各自真源）。
> 权威级：本页仅导航；冲突以被链接的真源为准。
> 更新触发：验收口径 / 门禁 / 差异分类变化。

## 1. 真源地图

> 真源层级 / 一问一源地图见 [README §1/§3](./README.md)；本页不重复，只讲“判定顺序”。

## 2. 一次组件验收的判定顺序（流程，细节见链接）
1. **机器门全绿**：四主题 `-spec-auto` + 真窗 `--audit` + `-fp` + `api-audit` + `coverage`（命令见 DEV_MODE §2.5.D）。
2. **官方读数对账**：`styletruth`（computed/token）+ `browserbase`（rect）**0 红 / 0 unmatched**；**每组件轮次必跑**（模板与三性映射见 COMPONENT_1TO1_VERIFY）。
3. **差异合法**：`differences` 仅含 C11-B / 平台真不可做（GLOSSARY §4）；能力缺口不得挂账（CAPABILITY_ROADMAP）。
4. **底层回归**：改基座/引擎 → 全示例构建 + 全窗 regression（隔离环境）。
5. **收工两门**：`roundgate`（轮次四必填）+ `dockey`（文档一致性）。
6. 全过 → 才能标 `🟩`（趋近零差异达标）。

## 3. “和官方一致”怎么证（不在本页定义）
- 我方自指纹/审计只能证“自洽/无回归”，**不等于**与官方一致。
- 与官方一致靠：spec 用例 + 官方读数对账（`styletruth`/`browserbase`）+ `api-audit` 实现面；工具现状与缺口见 [CAPABILITY_ROADMAP](./CAPABILITY_ROADMAP.md)。
- 复用/底层对齐审计见 [ALIGNMENT_AUDIT](./ALIGNMENT_AUDIT.md)（**非** antd 1:1 对账）。