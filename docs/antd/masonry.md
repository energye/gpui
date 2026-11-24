# Masonry 瀑布流
> 来源：[Ant Design 6.5.x Masonry](https://ant.design/components/masonry)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：布局（Layout）  
> 说明：  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/masonry_{props,widget}.go` 已闭环；真窗 `examples/kit/masonry/`（5 官方非 debug demo 卡 + API 表 13 行）；四主题双车道 failed=0 + api-audit red=0（10 implemented/3 diff）+ 指纹四主题 Δ=0。挂账 DIFF-001..002（C11 语义样式 / fresh 尺寸监听与自动测高）。

## 1. 控件外观
### 1.1 基础形态

**Masonry** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基础用法 | 复现「基础用法」视觉与布局 |
| 响应式 | 断点响应式 |
| 图片 | 复现「图片」视觉与布局 |
| 动态更新 | 复现「动态更新」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-
- **版本**：6.0.0

#### `fresh`

- **说明**：是否持续监听子项尺寸变化
- **类型**：`boolean`
- **默认值**：`false`

#### `gutter`

- **说明**：间距，沿用 Row 语义：固定值、响应式配置或水平垂直间距配置
- **类型**：`RowProps['gutter']`
- **默认值**：`0`

#### `styles`

- **说明**：语义化结构 style，支持对象和函数形式
- **类型**：Record | ((info: { props }) => Record)
- **默认值**：-
- **版本**：6.0.0

### 1.4 交互视觉状态（实现检查表）

| 状态 | 要求 |
| --- | --- |
| default | 默认色、边框、阴影符合 token |
| hover | 可交互控件需有悬停反馈 |
| active/pressed | 按下态对比或反馈（若适用） |
| focus | 可见 focus ring，键盘可达 |
| disabled | 降对比 + 禁止交互，布局稳定 |
| loading | 指示器 + 通常阻止重复触发 |
| error/warning | 与 status/Form 语义色一致 |

### 1.5 语义化 DOM 与主题

- 支持 `classNames` / `styles`；kit 应对齐语义节点钩子。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

- 展示不规则高度的图片或卡片时
- 需要按照列数均匀分布内容时
- 需要响应式调整列数时

### 2.2 核心功能（按官方示例拆解）

1. **基础用法**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **响应式**（`responsive.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **图片**（`image.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **动态更新**（`dynamic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `items` | 数据化 items | 瀑布流项 |
| `columns` | 列配置 | 列数，可以是固定值或响应式配置 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基础用法 | `basic.tsx` | 否 |
| 响应式 | `responsive.tsx` | 否 |
| 图片 | `image.tsx` | 否 |
| 动态更新 | `dynamic.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 持续更新 | `fresh.tsx` | 是 |

> debug 标记依据：官方 `index.zh-CN.md` L29 `<code src="./demo/fresh.tsx" debug>` 带 debug 标记，`fresh.tsx` 标是；官方 `_semantic.tsx` 为内部语义节点示例，不计入上表。

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；列分配纯布局，不依赖组内其他 10 件，可先行实现。
- **等谁**：无；子项内容由业务挂节点（不同文件，并行安全）。
- **文件归属**：`ui/kit/masonry/`（只改自己文件，并行安全）。
- **ConfigProvider**：主题（间隙 Token）、默认 props。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Masonry

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | 6.0.0 | 6.0.0 |
| columns | 列数，可以是固定值或响应式配置 | `number \| Partial<Record<Breakpoint, number>>`（Breakpoint = xxxl/xxl/xl/lg/md/sm/xs，见 §6.4） | `3` |  | × |
| fresh | 是否持续监听子项尺寸变化 | `boolean` | `false` |  | × |
| gutter | 间距，沿用 Row 语义：固定值、响应式配置或水平垂直间距配置 | `RowProps['gutter']` | `0` |  | × |
| items | 瀑布流项 | [MasonryItem](#masonryitem)[] | - |  | × |
| itemRender | 自定义项渲染 | `(item: MasonryItem) => React.ReactNode` | - |  | × |
| styles | 语义化结构 style，支持对象和函数形式 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| ((info: { props }) => Record<[SemanticDOM](#semantic-dom), CSSProperties>) | - | 6.0.0 | 6.0.0 |
| onLayoutChange | 列排序回调 | `({ key: React.Key; column: number }[]) => void` | - |  | × |
### MasonryItem

| 参数     | 说明                                             | 类型                 | 默认值 |
| -------- | ------------------------------------------------ | -------------------- | ------ |
| children | 自定义展示内容，相对 `itemRender` 具有更高优先级 | `React.ReactNode`    | -      |
| column   | 自定义所在列                                     | `number`             | -      |
| data     | 自定义存储数据                                   | `T`                  | -      |
| height   | 高度                                             | `number`             | -      |
| key      | 唯一标识                                         | `string` \| `number` | -      |

### Gap

`gutter` 沿用 Row 语义（`RowProps['gutter']`，对齐 `Masonry.tsx`）：固定值、响应式配置（xs…xxxl）或 `[水平, 垂直]` 二元组；垂直间距参与列高累加，水平间距参与列宽公式（见 §6.4）。

```ts
// 不另起 Gap 类型，直接复用 Row：
gutter?: RowProps['gutter'];
```

### 导入方式

```js
import { Masonry } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `columns` | 列数，可以是固定值或响应式配置 | `number \| Partial<Record<Breakpoint, number>>`（Breakpoint = xxxl/xxl/xl/lg/md/sm/xs，见 §6.4） | `3` | — |
| `fresh` | 是否持续监听子项尺寸变化 | `boolean` | `false` | — |
| `gutter` | 间距，沿用 Row 语义：固定值、响应式配置或水平垂直间距配置 | `RowProps['gutter']` | `0` | — |
| `items` | 瀑布流项 | [MasonryItem](#masonryitem)[] | - | — |
| `itemRender` | 自定义项渲染 | `(item: MasonryItem) => React.ReactNode` | - | — |
| `styles` | 语义化结构 style，支持对象和函数形式 | Record \| ((info: { props }) => Record) | - | 6.0.0 |
| `onLayoutChange` | 列排序回调 | `({ key: React.Key; column: number }[]) => void` | - | — |
| `children` | 自定义展示内容，相对 `itemRender` 具有更高优先级 | `React.ReactNode` | - | — |
| `column` | 自定义所在列 | `number` | - | — |
| `data` | 自定义存储数据 | `T` | - | — |
| `height` | 高度 | `number` | - | — |
| `key` | 唯一标识 | `string` \| `number` | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Masonry** 的验收清单：

1. **配置面**：`items`（key/column/height/data/children）+ `columns`（固定/响应式）+ `gutter`（固定/`[水平,垂直]`/响应式）+ `itemRender`/`children` + `fresh` + `onLayoutChange`（§6.3）。
2. **几何**：列宽=`(W+h)/n`、项宽=列宽−h、根高=`max(列高)−v`（§6.2，±0.5px）。
3. **算法**：显式 column 钳制，否则最短列优先（§6.4 MAS-S1…S5）。
4. **示例矩阵**：P0 按 §6.8（4 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/masonry
- 中文文档：https://ant.design/components/masonry-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/masonry
- 驱动 gpui kit：`masonry`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Masonry** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/masonry/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Masonry）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 布局参数驱动子项几何正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Masonry）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  
### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 列数 `columns` | **3** | 默认列数；未传回落 3，响应式无命中回落 `xs`，无 `xs` 回落 1 |
| `gutter` 默认 | **0** | Row 语义：固定值直用；响应式按断点取值；`[水平, 垂直]` 无垂直则垂直=水平 |
| 列宽公式（水平 gutter=`h`，列数=`n`，容器宽=`W`） | 列宽=`(W+h)/n`，项左=`列宽×列索引`，项宽=`列宽−h`（±0.5px） | §6.4 `usePositions` |
| 垂直 gutter 累列高 | 放置后列高`+=项高+v`，根高=`max(列高)−v`（±0.5px） | §6.4 |
| 断点 | `xs<576` · `sm≥576` · `md≥768` · `lg≥992` · `xl≥1200` · `xxl≥1600` · `xxxl≥1920` | `responsiveObserver`，自大到小取首个命中 |

> Masonry 为无皮布局容器，无字号/圆角/边框/Focus ring 自有 chrome（子项自理）。

#### 6.2.2 颜色 Token（语义）

Masonry 为纯布局，无自有颜色：子项底色/边框走子控件自身 Token；禁止为 Masonry 硬编码品牌色。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**布局**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - |
| `columns` | 列数，可以是固定值或响应式配置 | `number \| Partial<Record<Breakpoint, number>>`（Breakpoint = xxxl/xxl/xl/lg/md/sm/xs，见 §6.4） | `3` |
| `fresh` | 是否持续监听子项尺寸变化 | `boolean` | `false` |
| `gutter` | 间距，沿用 Row 语义：固定值、响应式配置或水平垂直间距配置 | `RowProps['gutter']` | `0` |
| `items` | 瀑布流项 | [MasonryItem](#masonryitem)[] | - |
| `itemRender` | 自定义项渲染 | `(item: MasonryItem) => React.ReactNode` | - |
| `styles` | 语义化结构 style，支持对象和函数形式 | Record<[SemanticDOM](#semantic-dom), … \| ((info: { props }) => Record<[SemanticDOM](#semantic-dom), CSSProperties>) | - |
| `onLayoutChange` | 列排序回调 | `({ key: React.Key; column: number }[…` | - |
| `children` | 自定义展示内容，相对 `itemRender` 具有更高优先级 | `React.ReactNode` | - |
| `column` | 自定义所在列 | `number` | - |
| `data` | 自定义存储数据 | `T` | - |
| `height` | 高度 | `number` | - |
| `key` | 唯一标识 | `string` \| `number` | - |

**配置优先级：** 显式 `column` > 最短列自动分配；`children` > `itemRender`；显式 props > 组件默认 > ConfigProvider 全局默认（P1）。

### 6.4 交互状态机（L1）

```text
items 按 columns 放入最短列
columns/gutter/items 变化 ──► 重排
```

列分配算法（对齐 `usePositions`，按序稳定）：

1. 按 items 顺序逐项放置；显式 `column` 钳制到 `columnCount-1`，否则进当前最短列。
2. `top` = 该列当前高度；放置后列高 `+= 项高 + verticalGutter`。
3. 根高 = `max(列高) − verticalGutter`（扣末尾多加的一份）。

gutter 响应式规则（对齐 `useBreakpoint` + `useGutter`，Row 语义）：

- 固定值直用；响应式按当前断点取值；`[水平, 垂直]` 二元组，无垂直则垂直 = 水平。
- 水平 gutter 进列宽公式：列宽 = `(100% + h) / n`，项左 = 列宽 × 列索引，项宽 = 列宽 − h；垂直 gutter 只累列高。
- columns 响应式：按 `responsiveArray` 自大到小取首个命中断点，无命中回落 `xs`，无 `xs` 回落 1；未传 columns 默认 3。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| MAS-S1 | columns=3，容器宽 900，gutter=0 | 三列宽各 300±0.5px，每列至少 1 项 |
| MAS-S2 | gutter=16（水平 16，垂直 16） | 项宽=`(W+16)/n−16`（±0.5px），列高累加含 16 |
| MAS-S3 | 不等高项（如 100/200/150） | 最短列优先放项；列高差>0，非等行网格 |
| MAS-S4 | 增 1 项后重排 | 列归属按序重算，`onLayoutChange` 列号更新，不崩溃 |
| MAS-S5 | columns=1，容器宽 900 | 单列宽 900±0.5px，纵向堆叠 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 子项按 §6.4 列宽/列高排布，间隙符合 §6.2（±0.5px） |
| hover/active/focus/disabled/loading | **不适用**（纯布局容器，无颜色无交互态；可交互子项自理） |
| 主题切换 | 间隙随 Theme 更新（无颜色切换） |


**动效：** 项入场/离场 fade（`motionDurationSlow/Fast` + `motionEaseOut`）；P0 可瞬时，须尊重 reduced-motion。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 布局容器 | 无强制 role；可选 `AriaLabel` 命名；Masonry 无装饰分隔、无浮层 |
| 子项 | 可交互子项自行承担焦点、键盘与读屏名；纯展示项不抢焦点 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 列宽/列高/gutter 度量（§6.2） | **对等** | P0 L2 |
| `fresh` 持续监听子项尺寸 | **对等**（宿主尺寸观测；P0 瞬时重排） | P0 L1 |
| columns/gutter 响应式断点 | **对等**（`SetViewportWidth` 解析，自大到小取首个命中） | P0 L1 |
| `itemRender` / `children` 优先级 | **对等**（`children` 优先于 `itemRender`） | P0 L1 |
| 动画/过渡特效 | **近似**或瞬时 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `items`（`key` / `column` / `height` / `data` / `children`） | 数据驱动；`column=-1` 自动进最短列，`height=0` 实测 |
| `columns` 固定列数 | 默认 3；`0` 回落 3 |
| `columns` 响应式（`xs…xxxl` 数字） | 按视口取首个命中，无命中回落 `xs`，无 `xs` 回落 1 |
| `gutter` 固定值 | 水平/垂直同值，直用 px |
| `gutter` `[水平, 垂直]` 二元组 | 水平进列宽公式，垂直累列高 |
| `gutter` 响应式对象 | 按断点取值，规则同 Row `useGutter` |
| `itemRender` / `children` | `children` 优先于 `itemRender` |
| `fresh` | 持续监听子项尺寸变化，默认 false |
| `onLayoutChange` | 列归属回调 `[{key, column}]` |
| 官方主路径示例 | 基础用法、响应式、图片、动态更新 |
| 度量 §6.2 | Token 断言（含列宽公式±0.5px） |
| a11y §6.6 | 最低要求 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| 自定义语义结构的样式和类 | semantic 深度（结构可挂载，见 MAS-11） |
| semantic classNames/styles 深度（含 `_semantic.tsx` 语义节点口径） | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考；`fresh.tsx` 为官方持续更新 debug 示例） |

**6 例→P0/P1 范围对应表**（§2.4 全量；P0+P1=§6.8 非 debug 5 例一次做完，其中持续更新为官方 debug 示例，不验收）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基础用法/响应式/图片/动态更新 | P0 | 列分配+响应式+重排主路径，gallery 必备 |
| 自定义语义结构的样式和类 | P1 | semantic 深度 |
| 持续更新（`fresh.tsx`，debug） | 不验收 | 官方 debug 示例，仅参考 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestMasonry_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Masonry 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| MAS-01 | L1 | NewMasonry 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| MAS-02 | L1 | columns=3，容器宽 900，gutter=0 | 三列宽各 300±0.5px，每列至少 1 项 |
| MAS-03 | L1 | gutter=16 | 项宽=`(W+16)/n−16`（±0.5px），行间距 16±0.5px |
| MAS-04 | L1 | 不等高项 100/200/150 | 最短列优先，列高差>0 |
| MAS-05 | L1 | 增 1 项后重排 | 列归属更新且不崩溃，`onLayoutChange` 触发 |
| MAS-06 | L1 | columns=1，容器宽 900 | 单列宽 900±0.5px |
| MAS-07 | L1 | 挂 `basic.tsx`（6 项，columns=3，容器 900，gutter=0） | 三列宽各 300±0.5px，每列 ≥1 项 |
| MAS-08 | L1 | 挂 `responsive.tsx`（视口 500→800） | 列数按断点切换，列宽符合公式±0.5px |
| MAS-09 | L1 | 挂 `image.tsx`（不等高图） | 最短列优先，列高差>0 |
| MAS-10 | L1 | 挂 `dynamic.tsx`（增 1 项） | 列归属更新不崩溃，`onLayoutChange` 触发 1 次 |
| MAS-10b | — | 挂 `fresh.tsx`（子项改高，debug 不验收（仅参考）） | 列高与根高跟随重算±0.5px（debug，仅参考不验收） |
| MAS-11 | P1 | 挂 `style-class.tsx`（语义结构覆盖） | 结构可挂载；class 字符串深度不测 |
| MAS-12 | P1 | 复现 `_semantic.tsx` 语义节点（随 semantic P1必做） | 语义钩子与文档一致；无控制台级错误 |
| MAS-13 | L2 | 读取 §6.2 列宽/列高/gutter | 与表内公式一致（±0.5px） |
| MAS-14 | L2 | 默认皮颜色 | 无自有颜色；子项走自身 Token；无硬编码品牌色 |
| MAS-15 | L2 | disabled 外观 | **不适用**（纯布局无禁用态） |
| MAS-16 | L1 | 键盘/焦点主路径 | **不适用**（容器不聚焦；可交互子项自理） |
| MAS-17 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| MAS-18 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| MAS-19 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
// 瀑布流项（对齐官方 MasonryItem 五字段）
type MasonryItem struct {
  Key     string    // 唯一标识（官方 key；缺省用 index）
  Column  int       // 自定义所在列（官方 column；-1 = 自动进最短列）
  Height  float64   // 项高（官方 height；0 = 实测）
  Data    any       // 自定义存储数据（官方 data）
  Content core.Node // 展示内容（官方 children，优先于 ItemRender）
}

// 列归属回调项（官方 onLayoutChange）
type MasonryColumn struct {
  Key    string
  Column int
}

NewMasonry(items ...MasonryItem) *Masonry

// 配置：固定列数（0 → 默认 3）；响应断点列数（xs…xxxl，未命中回落 xs，无 xs 回落 1）
SetColumns(n int)
SetResponsiveColumns(map[Breakpoint]int)
// 间距 Row 语义：水平/垂直（vertical < 0 → 跟 horizontal）
SetGutter(horizontal, vertical float64)
SetItems([]MasonryItem)
SetItemRender(func(item MasonryItem, index, column int) core.Node)
SetFresh(bool)                        // 持续监听子项尺寸变化
SetOnLayoutChange(func(items []MasonryColumn))
// 布局断言（可选）
ColumnOf(key string) int
ItemBox(key string) Rect
// 主题 / 挂树
SetTheme(*Theme)
Node() core.Node
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Columns | 3 |
| Gutter | 0（水平/垂直同值） |
| Fresh | false |
| Column（项） | -1（自动进最短列） |
| Height（项） | 0（实测） |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Masonry root
  └─ column × n（宽按 §6.2 列宽公式）
       └─ item × m（top=列高，height=项高）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Masonry 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/masonry.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Masonry 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
