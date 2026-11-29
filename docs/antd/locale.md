# Locale 文案表基座

> 地位：**产品真值**（antd locale 体系在 gpui 的等价面）；本文件管「组件内置文案如何本地化、有哪些语言」；**是否已实现/验收**以 PROGRESS 行 + `examples/kit/locale/spec.json` 为准。
> 来源：antd 6.5.1 `components/locale`（zh_CN.ts / en_US.ts / 全语言包）。
> 分类：基座（infrastructure）。用途：组件内置文案走 `LocaleText`，逐条镜像 antd locale；`RegisterLocale` 扩展/覆盖语言。

---

## 1. 外观

Locale 无自身可视形态（基座）。它把组件内置文案（按钮「确定/取消」、空态、分页、搜索占位等）解析成当前语言文本，由组件按 `ctx.Locale()` 读取。

## 2. 功能

- **文案解析 `LocaleText(lang, key, args...)`**：dotted key（如 `Modal.okText`）→ 语言表 → `zh-CN` 兜底 → key 原文（缺失可见可断言）；支持 `{placeholder}` 替换（如 `Pagination.totalText` = `共 {total} 条记录`）。
- **注册语言 `RegisterLocale(lang, table)`**：注册/覆盖一门语言的 `LocaleTable`（线程安全）。
- **内置语言**：`zh-CN`（镜像 antd `zh_CN.ts`）、`en-US`（镜像 `en_US.ts`）覆盖 kit 消费的组件文案（Modal/Popconfirm/Empty/Pagination/Table/Transfer/Upload 等）。
- **读取入口**：组件经 `ctx.Locale()` 取语言标签，`LocaleText` 解析文案。

## 3. 配置（API）

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| LocaleText | (lang, key, args...) => string | 解析组件内置文案：表→zh-CN 兜底→key 原文；`{placeholder}` 替换 |
| RegisterLocale | (lang, table) | 注册/覆盖一门语言的文案表（线程安全） |
| LocaleTable | map[string]string | dotted key → 文案；镜像 antd zh_CN/en_US |

## 5. 参考链接

- 官方：https://ant.design/components/config-provider-cn#api（locale 用法）
- 源码：`/home/yanghy/app/projects/ant-design/components/locale/`
- 驱动 gpui kit：`ui/kit/locale.go`

## 6. 1:1 验收规格

- **文案层**：内置 zh_CN/en_US 逐条镜像 antd locale（组件内置文案写死即缺陷，走 `LocaleText`）。
- **窗**：`examples/kit/locale`（zh-CN / en-US 文案 + 注册自定义语言）+ spec v2 文本断言（`text` 子串：确定/OK/No data/Next Page/Sehr gut）。
- **机器门**：四主题 `-spec-auto`/`--audit` failed=0 + `-fp` Δ=0 + coverage PASS；基座无 props → api-audit 机械面按 F0 先例挂账（DIFF-003）。
- **明确差异**：全量 50+ 语言包（DIFF-001）/Form validateMessages 深合并（DIFF-002）/api-audit 无 props（DIFF-003）。