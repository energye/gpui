# Space 间距
> 来源：[Ant Design 6.5.x Space](https://ant.design/components/space)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：布局（Layout）  
> 说明：设置组件之间的间距。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/space_{props,widget}.go` 已闭环（复用 Flex 布局 + separator 插槽）；真窗 `examples/kit/space/`（4 官方 demo + API 表 12 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..002（classNames/compact）。

## 1. 控件外观
### 1.1 基础形态

设置组件之间的间距。

**Space** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本用法 | 复现「基本用法」视觉与布局 |
| 垂直间距 | 纵向布局 |
| 间距大小 | 不同 size 档位 |
| 对齐 | 复现「对齐」视觉与布局 |
| 自动换行 | 复现「自动换行」视觉与布局 |
| 分隔符 | 复现「分隔符」视觉与布局 |
| 紧凑布局组合 | 复现「紧凑布局组合」视觉与布局 |
| Button 紧凑布局 | 复现「Button 紧凑布局」视觉与布局 |
| 垂直方向紧凑布局 | 纵向布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `align`

- **说明**：对齐方式
- **类型**：`start` | `end` |`center` |`baseline`
- **默认值**：-
- **版本**：4.2.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |
  | `center` | 居中 |
  | `baseline` | 官方取值 `baseline` |

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props: SpaceProps })=> Record
- **默认值**：-

#### `direction`

- **说明**：间距方向
- **类型**：`vertical` | `horizontal`
- **默认值**：`horizontal`
- **版本**：4.1.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `vertical` | 垂直排布 |
  | `horizontal` | 水平排布 |

#### `orientation`

- **说明**：间距方向
- **类型**：`vertical` | `horizontal`
- **默认值**：`horizontal`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `vertical` | 垂直排布 |
  | `horizontal` | 水平排布 |

#### `size`

- **说明**：间距大小
- **类型**：[Size](#size) | [Size\[\]](#size)
- **默认值**：`small`
- **版本**：4.1.0 | Array: 4.9.0

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props: SpaceProps })=> Record
- **默认值**：-

#### `vertical`

- **说明**：是否垂直，和 `orientation` 同时配置以 `orientation` 优先
- **类型**：boolean
- **默认值**：false
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `orientation` | 官方取值 `orientation` |

#### `wrap`

- **说明**：是否自动换行，仅在 `horizontal` 时有效
- **类型**：boolean
- **默认值**：false
- **版本**：4.9.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `horizontal` | 水平排布 |

#### `block`

- **说明**：将宽度调整为父元素宽度的选项
- **类型**：boolean
- **默认值**：false
- **版本**：4.24.0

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

避免组件紧贴在一起，拉开统一的空间。

- 适合行内元素的水平间距。
- 可以设置各种水平对齐方式。
- 需要表单组件之间紧凑连接且合并边框时，使用 Space.Compact（自 `antd@4.24.0` 版本开始提供该组件）。

### 与 Flex 组件的区别 {#difference-with-flex-component}

- Space 为内联元素提供间距，其本身会为每一个子元素添加包裹元素用于内联对齐。适用于行、列中多个子元素的等距排列。
- Flex 为块级元素提供间距，其本身不会添加包裹元素。适用于垂直或水平方向上的子元素布局，并提供了更多的灵活性和控制能力。

### 2.2 核心功能（按官方示例拆解）

1. **基本用法**（`base.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **垂直间距**（`vertical.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **间距大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **对齐**（`align.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **自动换行**（`wrap.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **分隔符**（`separator.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **紧凑布局组合**（`compact.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **Button 紧凑布局**（`compact-buttons.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **垂直方向紧凑布局**（`compact-button-vertical.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

Space 为纯布局容器，无行为 API（无受控值、无回调、无浮层）。

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本用法 | `base.tsx` | 否 |
| 垂直间距 | `vertical.tsx` | 否 |
| 间距大小 | `size.tsx` | 否 |
| 对齐 | `align.tsx` | 否 |
| 自动换行 | `wrap.tsx` | 否 |
| 分隔符 | `separator.tsx` | 否 |
| 紧凑布局组合 | `compact.tsx` | 否 |
| Button 紧凑布局 | `compact-buttons.tsx` | 否 |
| 垂直方向紧凑布局 | `compact-button-vertical.tsx` | 否 |
| 调试 Input 前置/后置标签 | `compact-debug.tsx` | 是 |
| 紧凑布局嵌套 | `compact-nested.tsx` | 是 |
| 多样的 Child | `debug.tsx` | 是 |
| Flex gap 样式 | `gap-in-line.tsx` | 是 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 自定义主题 | `component-token.tsx` | 是 |

> debug 标记依据：官方 `index.zh-CN.md` 带 `debug` 属性即标是（`compact-debug`/`compact-nested`/`debug`/`gap-in-line`/`component-token`）；`compact-nested.tsx` 官方 L37 带 debug，故标是。

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；间距+Compact 纯布局，不依赖组内其他 10 件，可先行实现。
- **等谁**：无；Compact 内 Button 档下传只读尺寸常量，不反向依赖 button 包，不同文件并行安全。
- **文件归属**：`ui/kit/space/`（只改自己文件，并行安全）。
- **ConfigProvider**：主题（间隙 Token）、默认 `size`。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Space

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| align | 对齐方式 | `start` \| `end` \|`center` \|`baseline` | - | 4.2.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props: SpaceProps })=> Record<[SemanticDOM](#semantic-dom), string> | - |  | 5.6.0 |
| ~~direction~~ | 间距方向 | `vertical` \| `horizontal` | `horizontal` | 4.1.0 | × |
| orientation | 间距方向 | `vertical` \| `horizontal` | `horizontal` |  | × |
| size | 间距大小 | [Size](#size) \| [Size\[\]](#size) | `small` | 4.1.0 \| Array: 4.9.0 | 5.6.0 |
| ~~split~~ | 设置分隔符, 请使用 `separator` 替换 | ReactNode | - | 4.7.0 | × |
| separator | 设置分隔符 | ReactNode | - | - | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props: SpaceProps })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - |  | 5.6.0 |
| vertical | 是否垂直，和 `orientation` 同时配置以 `orientation` 优先 | boolean | false | - | × |
| wrap | 是否自动换行，仅在 `horizontal` 时有效 | boolean | false | 4.9.0 | × |

### Size

`'small' | 'medium' | 'large' | number`

### Space.Compact

需要表单组件之间紧凑连接且合并边框时，使用 Space.Compact，支持的组件有：

- Button
- AutoComplete
- Cascader
- DatePicker
- Input/Input.Search
- InputNumber
- Select
- TimePicker
- TreeSelect

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| block | 将宽度调整为父元素宽度的选项 | boolean | false | 4.24.0 |
| ~~direction~~ | 指定排列方向 | `vertical` \| `horizontal` | `horizontal` | 4.24.0 |
| orientation | 指定排列方向 | `vertical` \| `horizontal` | `horizontal` |  |
| size | 子组件大小 | `large` \| `medium` \| `small` | `medium` | 4.24.0 |
| vertical | 是否垂直，和 `orientation` 同时配置以 `orientation` 优先 | boolean | false | - |

### Space.Addon

> 自 antd@5.29.0 版本开始提供该组件。

用于在紧凑布局中创建自定义单元格。

| 参数     | 说明       | 类型      | 默认值 | 版本   |
| -------- | ---------- | --------- | ------ | ------ |
| children | 自定义内容 | ReactNode | -      | 5.29.0 |

### 导入方式

```js
import { Space } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `align` | 对齐方式 | `start` \| `end` \|`center` \|`baseline` | - | 4.2.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props: SpaceProps })=> Record | - | — |
| `direction` | 间距方向 | `vertical` \| `horizontal` | `horizontal` | 4.1.0 |
| `orientation` | 间距方向 | `vertical` \| `horizontal` | `horizontal` | — |
| `size` | 间距大小 | [Size](#size) \| [Size\[\]](#size) | `small` | 4.1.0 \| Array: 4.9.0 |
| `split` | 设置分隔符, 请使用 `separator` 替换 | ReactNode | - | 4.7.0 |
| `separator` | 设置分隔符 | ReactNode | - | - |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props: SpaceProps })=> Record | - | — |
| `vertical` | 是否垂直，和 `orientation` 同时配置以 `orientation` 优先 | boolean | false | - |
| `wrap` | 是否自动换行，仅在 `horizontal` 时有效 | boolean | false | 4.9.0 |
| `block` | 将宽度调整为父元素宽度的选项 | boolean | false | 4.24.0 |
| `children` | 自定义内容 | ReactNode | - | 5.29.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Space** 的验收清单：

1. **配置面**：`orientation` / `vertical` / `size`（含数字与 `[列,行]`）/ `wrap` / `align` / `separator` / `block`；Compact 另见 §6.10。
2. **布局**：主轴 gap 等距；`wrap` 仅 horizontal 生效；`separator` 装饰节点不抢焦点。
3. **Compact**：相邻子控件叠边（gap≈-lineWidth），中间项清圆角。
4. **无障碍**：布局容器本身不聚焦；分隔符 `aria-hidden`。
5. **RTL**：`start`/`end` 对齐与行方向镜像。
6. **主题**：间距走 Token（small 8 / middle 16 / large 24）；无动画，瞬时。
7. **示例矩阵**：P0 按 §6.8（8 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/space
- 中文文档：https://ant.design/components/space-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/space
- 驱动 gpui kit：`space`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Space** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/space/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Space）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 布局参数驱动子项几何正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Space）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：设置组件之间的间距。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| Space size small / middle / large | **8 / 16 / 24** | `paddingXS` / `padding` / `paddingLG` |
| size 数字 / `[列, 行]` | 透传 px（±0.5px） | `SetSizePx` / `SetSizeXY` |

> Space 为无皮布局容器，无字号/圆角/边框/Focus ring 自有 chrome（分隔符走 `colorSplit`，子项自理）。

#### 6.2.2 颜色 Token（语义）

Space 为纯布局，无自有颜色：子项底色/边框走子控件自身 Token；分隔符走 `colorSplit`/`colorTextSecondary`；禁止为 Space 硬编码品牌色。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**布局**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `align` | 交叉轴对齐 | `start` \| `end` \| `center` \| `baseline` | 水平未设时 **center**；垂直未设时无强制 |
| `orientation` | 间距方向（优先于 `vertical` / 废弃 `direction`） | `vertical` \| `horizontal` | `horizontal` |
| `vertical` | 是否垂直；与 `orientation` 同时配置以 `orientation` 优先 | boolean | false |
| `size` | 间距大小（预设或数字或 `[列, 行]`） | `small` \| `medium`/`middle` \| `large` \| `number` \| `[Size, Size]` | **`small`（8）** |
| `wrap` | 是否自动换行，**仅 horizontal** 有效 | boolean | false |
| `separator` | 子项之间的分隔节点（装饰可 aria-hidden） | Node | - |
| `children` | 子节点 | Node… | - |
| `classNames` / `styles` | 语义钩子 | — | P1 |
| **Space.Compact** |  |  |  |
| `block` | Compact 宽度铺满父级 | boolean | false |
| `orientation` / `vertical` | Compact 排列方向 | 同 Space | horizontal |
| `size` | 下传给紧凑子控件的尺寸档（Button 等） | small/middle/large | middle |
| **Space.Addon** | Compact 内自定义单元格 | children | — |

**配置优先级（通用）：** 受控 props > 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。  
**方向解析：** `orientation`（若 Set）> `vertical` 糖 > 默认 horizontal（与 antd `useOrientation` 一致）。

### 6.4 交互状态机（L1）

```text
子项等距；Compact 合并边框
```

\*默认 size=small=8。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| SPC-S1 | 默认三子（size=small） | 主轴水平，相邻子左边缘间距 8±0.5px |
| SPC-S2 | size=large | 相邻子间距 24±0.5px |
| SPC-S3 | vertical=true | 主轴垂直，相邻子顶边缘间距 8±0.5px |
| SPC-S4 | wrap=true，horizontal，窄容器 | 第二行首项顶坐标大于第一行顶坐标，行间距=gap±0.5px |
| SPC-S5 | separator="/" | 每对相邻子之间恰 1 个分隔节点，宽>0，`aria-hidden` |
| SPC-S6 | Compact 双 Button（lineWidth=1） | 相邻边重叠约 −1±0.5px，中间项圆角清零，无 2px 双边框 |
| SPC-S7 | align=center，子高不等 | 子交叉轴中线与行中线差≤0.5px |
| SPC-S8 | size=16 数字 | 相邻子间距 16±0.5px |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 子项按 §6.4 排布，间隙符合 §6.2（±0.5px）；Compact 叠边约 −lineWidth |
| hover/active/focus/disabled/loading | **不适用**（纯布局容器；可交互子项自理） |
| 主题切换 | 间隙随 Theme 更新（无颜色切换；分隔符随 `colorSplit` 更新） |


**动效：** 无（纯布局；换行/显隐 P0 瞬时）。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 布局容器 | 无强制 role；可选 `AriaLabel` 命名；Space 无浮层 |
| 分隔符 | 纯装饰时 `aria-hidden`，不抢焦点，不进 Tab 序 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 间隙度量（§6.2 small 8/middle 16/large 24） | **对等** | P0 L2 |
| `separator` 装饰节点 | **对等**（不抢焦点，可 `aria-hidden`） | P0 L1 |
| `Space.Compact` 叠边/清圆角 | **对等**（gap≈−lineWidth，中间项清圆角） | P0 L1 |
| `Space.Addon` 自定义单元格 | **对等** | P0 L1 |
| 动画/波纹/CSS 特效 | **近似**或瞬时 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `size` 预设（small/middle/large=8/16/24） | 必须 |
| `size` 数字（`SetSizePx`，含显式 0） | 必须 |
| `size` `[列, 行]`（`SetSizeXY`） | 必须；主轴/列间距写入 Gap |
| `children`（`SetChildren`/`Add`/`ClearChildren`） | 必须 |
| `orientation` / `vertical` | 必须；`orientation` 优先于 `vertical` 糖 |
| `align`（start/end/center/baseline） | 必须；水平未设时 center |
| `wrap` | 必须；仅 horizontal 生效 |
| `separator`（`SetSeparator`） | 必须；每间隙调一次，装饰可 `aria-hidden` |
| `Space.Compact`（`block`/`orientation`/`size` 下传） | 必须；gap≈−lineWidth 叠边，中间项清圆角 |
| `Space.Addon` 自定义单元格 | 必须 |
| 官方主路径示例 | 基本用法、垂直间距、间距大小、对齐、自动换行、分隔符、紧凑布局组合、Button 紧凑布局 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |
| 其余示例 | 垂直方向紧凑布局, 自定义语义结构的样式和类, _semantic.tsx |

**15 例→P0/P1 范围对应表**（§2.4 全量；P0+P1=§6.8 非debug 8+2 例一次做完，5 例 debug 不验收（仅参考））：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本用法/垂直间距/间距大小/对齐/自动换行/分隔符/紧凑布局组合/Button 紧凑布局 | P0 | 间距+对齐+换行+分隔+Compact 主路径，gallery 必备 |
| 垂直方向紧凑布局 | P1 | 垂直 Compact 整页（Compact 能力已验） |
| 紧凑布局嵌套 | 不计 | 官方 debug 示例（`compact-nested.tsx` 带 debug，不验收（仅参考）） |
| 自定义语义结构的样式和类 | P1 | semantic 深度 |
| compact-debug/compact-nested/debug/gap-in-line/component-token | 不计 | 内部调试/主题预览（依据见 §2.4） |
| _semantic.tsx | P1 | semantic 深度 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestSpace_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Space 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| SPC-01 | L1 | NewSpace 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| SPC-02 | L1 | 默认三子（size=small） | 主轴水平，相邻子左边缘间距 8±0.5px |
| SPC-03 | L1 | size=large | 相邻子间距 24±0.5px |
| SPC-04 | L1 | vertical=true | 主轴垂直，相邻子顶边缘间距 8±0.5px |
| SPC-05 | L1 | wrap=true，horizontal，窄容器 | 第二行首项顶坐标大于第一行顶坐标，行间距=gap±0.5px |
| SPC-06 | L1 | separator="/" | 每间隙恰 1 个分隔节点，宽>0 |
| SPC-07 | L1 | Compact 双 Button（lineWidth=1） | 相邻边重叠约 −1±0.5px，无 2px 双边框 |
| SPC-08 | L1 | align=center，子高不等 | 子交叉轴中线与行中线差≤0.5px |
| SPC-09 | L1 | size=16 数字 | 相邻子间距 16±0.5px |
| SPC-10 | L1 | 挂 `base.tsx`（三子，size=small） | 相邻子间距 8±0.5px，主轴水平 |
| SPC-11 | L1 | 挂 `vertical.tsx`（vertical=true） | 相邻子顶间距 8±0.5px，主轴垂直 |
| SPC-12 | L1 | 挂 `size.tsx`（small/middle/large 三行） | 三行间距 8/16/24（±0.5px） |
| SPC-13 | L1 | 挂 `align.tsx`（子高不等，align=center） | 子中线与行中线差≤0.5px |
| SPC-14 | L1 | 挂 `wrap.tsx`（wrap=true，窄容器） | 第二行首项顶>第一行顶，行间距=gap±0.5px |
| SPC-15 | L1 | 挂 `separator.tsx`（separator="/"） | 每间隙恰 1 个分隔节点，宽>0 |
| SPC-16 | L1 | 挂 `compact.tsx`（Compact 双子，lineWidth=1） | 相邻边重叠 −1±0.5px，无 2px 双边框 |
| SPC-17 | L1 | 挂 `compact-buttons.tsx`（Compact 多 Button） | 同上；中间项圆角清零 |
| SPC-17b | — | 挂 `compact-nested.tsx`（Compact 嵌套，debug 不验收（仅参考）） | 嵌套 Compact 叠边正常，无 2px 双边框；无控制台级错误（debug，仅参考不验收） |
| SPC-18 | L2 | 读取 §6.2 间隙 small/middle/large | 8/16/24（±0.5px） |
| SPC-19 | L2 | 默认皮颜色 | 无自有颜色；分隔符走 `colorSplit`；无硬编码品牌色 |
| SPC-20 | L2 | disabled 外观 | **不适用**（纯布局无禁用态；子项自理） |
| SPC-21 | L1 | 键盘/焦点主路径 | **不适用**（容器不聚焦；分隔符不抢焦点） |
| SPC-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| SPC-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| SPC-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约。旧 `SetSize(float64)` 改为 `SetSizePx`；新增 Compact / Addon。

```text
// —— Space ——
NewSpace(children ...core.Node) *Space

SetOrientation(SpaceOrientation)   // horizontal | vertical；优先于 Vertical
SetVertical(bool)                  // 糖；orientation 已 Set 时忽略
SetAlign(SpaceAlign)               // auto|start|end|center|baseline
SetSize(SpaceSize)                 // small|middle|large 预设
SetSizePx(float64)                 // 数字间距（含显式 0）
SetSizeXY(col, row float64)        // antd size={[col,row]}；主轴/列间距优先写入 Gap
SetWrap(bool)                      // 仅 horizontal 生效
SetSeparator(func() core.Node)     // 每个子项间隙调用一次（避免同 Node 挂多次）
SetChildren(...core.Node) / Add / ClearChildren
SetTheme(*Theme)
SetAriaLabel(string)               // 可选布局名；分隔符纯装饰不抢焦点
SetExpandMax(bool)                 // block 级铺满父宽（antd style display:flex vs 默认 inline-flex）；Compact block 嵌套时需开
Node() core.Node
ChromeNode() core.Node
ResolvedGap() float64
EffectiveOrientation() SpaceOrientation
IsVertical() bool

// —— Space.Compact ——
NewSpaceCompact(children ...core.Node) *SpaceCompact
SetOrientation / SetVertical / SetBlock / SetSize(ButtonSize 等档)
Add / SetChildren / Node()
// 行为：gap ≈ -lineWidth 叠边；子 Button 中间项圆角清零（无逐角 radius 时的 P0 近似）

// —— Space.Addon ——
NewSpaceAddon(children ...core.Node) *SpaceAddon
SetChildren(...core.Node) / SetChild / Add
SetSize(ButtonSize)                // small|middle|large → height/pad/radius
SetDisabled(bool)
SetTheme(*Theme)
Node() core.Node
// 结构：Decorated(h=controlHeight) → Flex(Row, CrossCenter, gap0) → children
// Compact.AddAddon 下传 Size/Theme（antd useCompactItemContext）
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Orientation | horizontal |
| Vertical | false |
| Size | **small（8）** — 非 middle |
| Align | auto → 水平 **center**；垂直 start |
| Wrap | false |
| Separator | nil |
| Compact.block | false |
| Compact.size | middle（子控件档） |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Space root（Flex 行/列，gap=ResolvedGap）
  ├─ child × N
  └─ separator × (N−1)（装饰，不抢焦点）
Compact root（gap≈−lineWidth，中间项清圆角）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Space 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/space.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Space 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
