# Affix 固钉
> 来源：[Ant Design 6.5.x Affix](https://ant.design/components/affix)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：其他（Other）  
> 说明：将页面元素钉在可视范围。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/affix_{props,theme,render,state}.go` 已闭环；真窗 `examples/kit/affix/`（4 官方 demo + API 表 4 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..002（实时滚动联动/target 自定义容器）。

## 1. 控件外观
### 1.1 基础形态

将页面元素钉在可视范围。

**Affix** 本体无自有皮：未钉住时完全透出被包裹内容；钉住时同一内容平移到视口固定偏移处，布局占位盒不变，下方内容不跳变。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 按钮长条滚过阈值后钉在视口顶部，下方占位盒不变 |
| 固定状态改变的回调 | 同基本，钉住/脱离时触发回调并可显示当前固定态 |
| 滚动容器 | 在定高滚动盒内滚动，内容钉在盒顶部而非窗口 |

### 1.3 外观相关配置逐项说明

下列配置会改变 Affix 的钉住位置与占位绘制（Affix 本体无自有皮，只决定何时钉、钉在哪、占位盒多大；颜色/字号/圆角由被包裹内容自理）：

#### `offsetTop`

- **说明**：距离窗口/滚动容器顶部达到指定偏移量后钉住；两者皆未设时默认 `0` 启用顶规则
- **类型**：number
- **默认值**：0（两者皆未设时）

#### `offsetBottom`

- **说明**：距离窗口/滚动容器底部达到指定偏移量后贴底钉住；仅设 bottom 时 top 规则关闭
- **类型**：number
- **默认值**：-（未设）

#### `target`

- **说明**：设置 `Affix` 需要监听其滚动事件的元素，值为一个返回对应 DOM 元素的函数；kit 侧映射为滚动视口，决定相对哪个容器计算阈值
- **类型**：() => Window | HTMLElement | null
- **默认值**：() => window

#### `onChange`（不改变绘制，仅通知）

- **说明**：固定状态改变时触发的回调函数
- **类型**：(affixed?: boolean) => void
- **默认值**：-

### 1.4 交互视觉状态（实现检查表）

Affix 本体无自有交互视觉态（无 hover / active / focus / disabled / loading / error 皮）；状态只有未钉住/已钉住两种，见 §6.4。根级 hover、focus ring、disabled、loading、error/warning 均标 **N/A**，可交互外观由被包裹的 children 自理。

### 1.5 语义化 DOM 与主题

- 根占位盒 + 内容节点两层即可（`role=presentation`）；无 popup/mask、无装饰图标区。
- 本体无色标不读 Token；动画仅瞬时钉住切换，无需 motion 开关（children 动效走自身）。
---
## 2. 功能
### 2.1 使用场景

当内容区域比较长，需要滚动页面时，这部分内容对应的操作或者导航需要在滚动范围内始终展现。常用于侧边菜单和按钮组合。

页面可视范围过小时，慎用此功能以免出现遮挡页面内容的情况。

> 开发者注意事项：
>
> 自 `5.10.0` 起，由于 Affix 组件由 class 重构为 FC，之前获取 `ref` 并调用内部实例方法的写法都会失效。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **固定状态改变的回调**（`on-change.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **滚动容器**（`target.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onChange` | 值变化 | 固定状态改变时触发的回调函数 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 固定状态改变的回调 | `on-change.tsx` | 否 |
| 滚动容器 | `target.tsx` | 否 |
| 调整浏览器大小，观察 Affix 容器是否发生变化。跟随变化为正常。#17678 | `debug.tsx` | 是 |

### 2.6 FAQ

## FAQ

### Affix 使用 `target` 绑定容器时，元素会跑到容器外。 {#faq-target-container}

从性能角度考虑，我们只监听容器滚动事件。如果希望任意滚动，你可以在窗体添加滚动监听：

相关 issue：[#3938](https://github.com/ant-design/ant-design/issues/3938) [#5642](https://github.com/ant-design/ant-design/issues/5642) [#16120](https://github.com/ant-design/ant-design/issues/16120)

### Affix 在水平滚动容器中使用时， 元素 `left` 位置不正确。 {#faq-horizontal-scroll}

Affix 一般只适用于单向滚动的区域，只支持在垂直滚动容器中使用。如果希望在水平容器中使用，你可以考虑使用 原生 `position: sticky` 实现。

相关 issue: [#29108](https://github.com/ant-design/ant-design/issues/29108)

### 2.7 组合关系

- **依赖等级**：L2（滚动定位基础设施，反被 Anchor 钉住复用）。
- **等谁**：等滚动视口（`ScrollTarget` 桌面映射 `target()`）就绪；无上游控件等待，本体无皮不依赖浮层。
- **文件归属**：`ui/kit/affix/`。
- **组合**：被 Anchor 默认包裹（`affix=true` 时透传 `offsetTop`）；`target` 指向的滚动宿主由上层注入，见 §6.7。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| offsetBottom | 距离窗口底部达到指定偏移量后触发 | number | - | offsetTop | 距离窗口顶部达到指定偏移量后触发 | number | 0 | target | 设置 `Affix` 需要监听其滚动事件的元素，值为一个返回对应 DOM 元素的函数 | () => Window \| HTMLElement \| null | () => window | onChange | 固定状态改变时触发的回调函数 | (affixed?: boolean) => void | - 
**注意：**`Affix` 内的元素不要使用绝对定位，如需要绝对定位的效果，可以直接设置 `Affix` 为绝对定位：

```jsx
<Affix style={{ position: 'absolute', top: y, left: x }}>...</Affix>
```

### 导入方式

```js
import { Affix } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `offsetBottom` | 距离窗口底部达到指定偏移量后触发 | number | - | — |
| `offsetTop` | 距离窗口顶部达到指定偏移量后触发 | number | 0 | — |
| `target` | 设置 `Affix` 需要监听其滚动事件的元素，值为一个返回对应 DOM 元素的函数 | () => Window \| HTMLElement \| null | () => window | — |
| `onChange` | 固定状态改变时触发的回调函数 | (affixed?: boolean) => void | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Affix** 的验收清单：

1. **配置面**：覆盖 `offsetTop` / `offsetBottom` / `target` / `onChange`（§6.3）。
2. **占位**：钉住时布局盒不跳变（AFX-S3）。
3. **滚动宿主**：`SetScrollTarget` 接桌面滚动视口（AFX-S4）。
4. **无尺寸/受控/数据驱动/浮层/虚拟列表**：N/A（Affix 只包一层 children）。
5. **示例矩阵**：P0 按 §6.8 逐例对照表（3 例主路径），余下仅 `debug.tsx` #17678，不验收。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/affix
- 中文文档：https://ant.design/components/affix-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/affix
- 驱动 gpui kit：`affix`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Affix** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/affix/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Affix）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 过 offsetTop 钉顶、回滚解除、offsetBottom 贴底、自定义 target 容器相对计算、占位盒不变 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Affix）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：将页面元素钉在可视范围。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`）。Affix 本体无尺寸档、无自有绘制：度量断言只验钉住阈值与占位盒（见下表），不验字号/圆角/线宽/颜色。

#### 6.2.1 几何与行为参数（Affix 专属，本体无皮）

Affix 本体无自有皮：不引入字号/圆角/线宽/色标，不为自身绘制读 `fontSize` / `borderRadius` / `lineWidth`；下表只约束钉住阈值与占位盒，颜色与字形由被包裹内容自理。

| 项 | 默认值 | 来源 / 断言 |
| --- | --- | --- |
| `offsetTop` 钉住阈值 | **0**（两者皆未设时启用顶规则） | props；`scrollY + offsetTop ≥ contentTop` 即钉住（AFX-S1） |
| `offsetBottom` 贴底阈值 | -（未设，不启用底规则） | props；仅设 bottom 时 top 规则关闭（AFX-S5） |
| 占位盒 | = 内容布局盒 | 钉住前后宽高不变，下方内容不跳变（AFX-S3，断言 `PlaceholderSize()==内容尺寸`，容差 ±0.5px） |
| 钉住偏移 | 按阈值平移 | 只改 paint/hit，layout 占位不动；`hit ≈ paint` |

#### 6.2.2 颜色 Token（语义）

Affix 本体无色标：无主色/状态色/禁用色/浮层色，不跟 Theme 变色；主题相关断言只验被包裹内容，Affix 层不断言颜色 Token。

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| Affix 本体 | — | N/A，无皮不读 Token |
| 被包裹内容 | 走各控件自身 §6.2 | 由 children 自理，本文件不断言 |

禁止为 Affix 本体硬编码品牌色或字号/圆角回落值。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**其他**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `offsetBottom` | 距离窗口底部达到指定偏移量后触发 | number | -（未设） |
| `offsetTop` | 距离窗口顶部达到指定偏移量后触发 | number | 0（两者皆未设时） |
| `target` | 监听滚动的容器；桌面映射为 `SetScrollTarget(*rendering.RenderViewport)` | `() => Window \| HTMLElement \| null` | `() => window` |
| `onChange` | 固定状态改变时触发的回调 | `(affixed?: boolean) => void` | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
scroll < 阈 ──► 静态（IsAffixed()==false，不回调）
scroll ≥ offsetTop（默认 0，两者皆未设时启用顶规则）──► affixed 置顶 + onChange(true)
回滚到阈下 ──► 解除 + onChange(false)，占位盒保持布局不跳变
仅设 offsetBottom ──► 贴底规则，top 规则关闭
```

**触发条件 + 容差（可断言）：**

- 钉顶：`scrollY + offsetTop ≥ contentTop` 即钉住（AFX-S1），临界 ±0.5px；`Evaluate` 纯几何可单测。
- 占位：钉住前后 `PlaceholderSize()==内容尺寸`，宽高各 ±0.5px，下方内容 Y 不变（AFX-S3 挂钩 §6.2）。
- 贴底：仅设 bottom 时按底阈计算；回滚一次只调一次 onChange（AFX-S2/S5）。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| AFX-S1 | 过 offsetTop（默认 0） | 钉住；onChange(true)；临界 ±0.5px |
| AFX-S2 | 回滚到阈下 | 解除；onChange(false) |
| AFX-S3 | 占位 | `PlaceholderSize()==内容尺寸`（±0.5px），下方内容不跳变 |
| AFX-S4 | 自定义 target 容器滚 | 相对容器计算（`SetScrollTarget` 视口） |
| AFX-S5 | offsetBottom（仅设 bottom 时 top 关闭） | 贴底钉住 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default（未钉住） | 与被包裹内容一致，Affix 不加皮 |
| affixed | 同一内容平移到固定偏移处，占位盒尺寸不变 |
| hover/active/focus/disabled/loading | N/A（Affix 本体无皮，由 children 自理） |
| 主题切换 | Affix 本体无色标，不跟 Theme 变 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

Affix 本体为占位容器（`role=presentation`，无障碍树中透明）；焦点与操作语义全部由被包裹 children 承担，本层只要求钉住前后可访问名与焦点顺序不变。

| 项 | 要求 |
| --- | --- |
| 根容器 | `role=presentation`，钉住/解除不改变子节点可访问名与 Tab 顺序 |
| 被包裹交互 | 按钮/链接的焦点 ring 与读屏名由其自身 §6.6 覆盖，本文件不重复断言 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 真实映射（gpui 侧落点） | 级别 |
| --- | --- | --- |
| 钉顶/贴底/占位（§6.4 AFX-S1~S5） | **对等**：`UpdatePosition`/`SyncFromScroll` + `Evaluate` 纯几何 | P0 L1 |
| `target` 滚动容器 | **映射**：桌面 `SetScrollTarget(*rendering.RenderViewport)`（对等 `target()` + scroll 监听；只监听所指容器，见 FAQ #3938） | P0 宿主 |
| `onChange(affixed)` | **对等**：`SetOnChange(func(bool))`，翻转恰调一次 | P0 L1 |
| 滚动宿主 `getPopupContainer` 类透传 | 不适用（Affix 无浮层；宿主即 `target` 本身） | — |
| 水平滚动容器 | **不支持，仅竖向**（FAQ #29108：水平请用原生 `position: sticky`） | — |
| 真 `position: fixed` 出流 / 跨层 Portal 钉住 | P1 P1 必做（P0+P1 为 scroll 内 paint/hit 钉） | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `offsetTop` | 默认 0；过阈钉顶（AFX-S1） |
| `offsetBottom` | 贴底钉住（AFX-S5）；仅 bottom 时 top 规则关闭 |
| `target` → `SetScrollTarget` | 自定义滚动容器（AFX-S4）；桌面 `*rendering.RenderViewport` |
| `onChange` | 固定态翻转回调（true/false） |
| 占位 | 钉住时布局盒不跳变（AFX-S3 / placeholderStyle，`PlaceholderSize()` ±0.5px） |
| 官方主路径示例（P0，3 例） | 基本（`basic.tsx`：过 offsetTop 钉顶）、固定状态改变的回调（`on-change.tsx`：翻转恰调一次）、滚动容器（`target.tsx`：相对容器计算） |
| 度量 §6.2 | 阈值 + 占位盒断言（±0.5px）；本体不验字号/圆角/颜色 |
| a11y §6.6 | 根 presentation；焦点语义由 children 承担 |
| §6.9 中 L1/L2 用例 | 测试通过 |

**逐例 P0/P1 对照表**（§2.4 全量；P0+P1=§6.8 非debug 3+1 例一次做完）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本 / 固定状态改变的回调 / 滚动容器 | P0 | 钉顶+回调+自定义容器主路径 |
| 调整浏览器大小观察容器（`debug.tsx`，debug #17678） | P1 | 调试页，不验收 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| ConfigProvider 全局 affix 默认 | P1 必做 |
| 真 `position: fixed` 出流 / 跨层 Portal 钉住 | P1 必做（P0 为 scroll 内 paint/hit 钉） |
| debug 示例 | 不验收（仅参考） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestAffix_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Affix 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| AFX-01 | L1 | NewAffix 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| AFX-02 | L1 | `Evaluate(scrollY)` 过 offsetTop（默认 0） | 钉住；onChange(true)；临界 ±0.5px |
| AFX-03 | L1 | 回滚到阈下 | 解除；onChange(false) |
| AFX-04 | L1 | 钉住前后占位 | `PlaceholderSize()==内容尺寸`（±0.5px），下方内容 Y 不变 |
| AFX-05 | L1 | `SetScrollTarget` 后容器滚动 | 相对容器计算钉住 |
| AFX-06 | L1 | 仅设 offsetBottom | 贴底钉住；top 规则关闭 |
| AFX-07 | L1 | 复现官方示例「基本」（`basic.tsx`） | 滚过阈值钉顶，占位盒不变 |
| AFX-08 | L1 | 复现官方示例「固定状态改变的回调」（`on-change.tsx`） | 翻转恰调一次 onChange(true/false) |
| AFX-09 | L1 | 复现官方示例「滚动容器」（`target.tsx`） | 盒内滚动钉盒顶而非窗口 |
| AFX-10 | L2 | 读取 §6.2 阈值/占位 | offsetTop 默认 0、占位=内容盒（±0.5px） |
| AFX-11 | L2 | 本体无皮无色标 | 不断言颜色 Token（N/A，验 children 自身 §6.2） |
| AFX-12 | L2 | 无 disabled API | 本用例记 N/A（交互在 children） |
| AFX-13 | L1 | 无根级键盘焦点 | 本用例记 N/A（焦点在 children，钉住前后顺序不变） |
| AFX-14 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| AFX-15 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| AFX-16 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约（实现已对齐）。

```text
NewAffix(content core.Node) *Affix

// 配置（§6.3 P0）
SetOffsetTop(top float64)             // antd offsetTop；显式含 0
SetOffsetBottom(bottom float64)       // antd offsetBottom
ClearOffsetBottom()                   // 恢复「未设 bottom」
SetScrollTarget(*rendering.RenderViewport)  // antd target() 桌面映射
SetContentTop(y float64)              // 内容在滚动内容坐标中的 Y
SetContent(content core.Node)         // 替换 children

// 回调 / 状态机
SetOnChange(func(affixed bool))       // antd onChange
UpdatePosition() / SyncFromScroll()   // 从 ScrollTarget 重算
Evaluate(scrollY, viewportH, contentTop, contentH)  // 纯几何（测试/无 target）
IsAffixed() bool · AffixMode() string // "" | "top" | "bottom"
PlaceholderSize() core.Size           // 占位盒（钉住时不变）

// 主题 / a11y / 挂树
SetTheme(*Theme) · SetStyle(Style) · SetAriaLabel(string)
FontSize() / BorderRadius() / LineWidth() / FocusRingOutset()  // §6.2
Node() core.Node                      // TypeID = "kit.Affix"
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| offsetTop | **0**（两者皆未设时启用 top 规则） |
| offsetBottom | 未设（不启用 bottom 规则） |
| Affixed | false |
| ScrollTarget | nil（需 `SetScrollTarget` 或 `Evaluate`） |
| 其余 | 对齐 antd 6.5 §3 表 |

**不适用（无 antd 对等，用例标 N/A）：** `disabled` / 根级键盘焦点（交互在 children）。

### 6.11 结构与绘制分层（实现提示）

```text
affixHost (placeholder · TypeID kit.Affix · role=presentation)
  └─ Content
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 钉住时 **布局尺寸仍为 content**（占位）；`stickDY` 仅改 paint/hit，避免下方内容跳变。  
- `rebuild()` 只读 Default/字段/Token；滚动态走 `Evaluate`/`UpdatePosition`，不整树 rebuild。  
- 命中与绘制共用 stick 偏移（`hit ≈ paint`）；占位 layout 盒在文档流中稳定。  
- 无 loading 动效需求；P0 瞬时切换 affixed。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Affix 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/affix.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Affix 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
