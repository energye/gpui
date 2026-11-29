# Theme 换肤基座

> 地位：**产品真值**（antd theme 6.5.1 的 Seed → 算法 → Token 体系在 gpui 的等价面）；本文件管「主题系统长什么样、怎么配置」；**是否已实现/验收**以 PROGRESS 行 + `examples/kit/theme/spec.json` 为准。
> 来源：antd 6.5.1 `components/theme`（seed.ts / themes/default、dark、compact / interface）。
> 分类：基座（infrastructure）。用途：设计变量（Seed）→ 主题算法 → 全量 Token（Tokens），供所有组件读取；等价 antd `theme.useToken()` + `ConfigProvider theme`。

---

## 1. 外观

Theme 无自身可视形态（基座）。它产出**全量 Token**（颜色/圆角/字号/间距/尺寸/动效时长缓动等），由组件读取消费；换肤=向子树注入不同 Tokens。

## 2. 功能

- **Seed（设计变量）**：`theme.Seed` 镜像 antd SeedToken（ColorPrimary/Success/Warning/Error/Info、FontSize、BorderRadius、SizeUnit、LineWidth、Motion*、ColorTextBase/ColorBgBase 等）。自定义主色等即改 Seed 后重派生。
- **主题算法**：`DefaultAlgorithm(seed)` / `DarkAlgorithm(seed, base)` / `CompactAlgorithm(seed, base)` → `Tokens`。派生顺序对齐官方 `getDesignToken`：seed → 算法链 → alias 层 → formatToken。
- **Token 读取（useToken 等价）**：组件经 `BuildContext.Theme()` 读取当前 `Tokens`。
- **换肤（ConfigProvider theme 等价）**：`ConfigProvider(Theme: &tokens)` 向子树注入 Tokens，子树随即换肤。
- **Provider 覆盖栈**：`theme.Provider` Push/Pop 局部 Token 覆盖（如弹层 chrome）。

## 3. 配置（API）

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| defaultAlgorithm | (seed) => Tokens | 默认主题算法：Seed → 全量 Token 派生 |
| darkAlgorithm | (seed, base) => Tokens | 暗色算法：在默认派生上叠加暗色覆盖 |
| compactAlgorithm | (seed, base) => Tokens | 紧凑算法：叠加紧凑尺寸覆盖 |
| DefaultTokens / DarkTokens / CompactTokens | () => Tokens | 预派生三套主题 Token |
| Seed | struct | 设计变量（ColorPrimary/BorderRadius/FontSize/SizeUnit… 可自定义换肤） |
| Provider.Push/Pop | (Tokens) | 局部 Token 覆盖栈 |

## 5. 参考链接

- 官方：https://ant.design/docs/react/customize-theme-cn
- 源码：`/home/yanghy/app/projects/ant-design/components/theme/`
- 驱动 gpui kit：`ui/theme`（Seed/algorithm/tokens/provider）

## 6. 1:1 验收规格

- **Token 层**：四套主题 × 130 token 对官方 node 提取值全匹配（`ui/theme/seed_ant_test.go`，F0-1 已对账）。
- **窗**：`examples/kit/theme`（主题算法 default/dark/compact 并列、自定义主色 Seed、Token 读数）+ spec v2 facts（controlHeight/radius/颜色通道数值）。
- **机器门**：四主题 `-spec-auto`/`--audit` failed=0 + `-fp` Δ=0 + coverage PASS；基座无 props → api-audit 机械面按 F0 先例挂账（DIFF-004）。
- **明确差异**：组件级 token override（DIFF-001）/CSS 变量动态主题（DIFF-002）/useToken 全局无 ctx（DIFF-003）/api-audit 无 props（DIFF-004）。