# Segmented 分段控制器
> 来源：[Ant Design 6.5.x Segmented](https://ant.design/components/segmented)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：用于展示多个选项并允许用户选择其中单个选项。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-23 已实现标绿）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件**已实现并 v2 验收标绿**（第二十三个 🟩，F2 第七件）——实现为**声明式** `Segmented(props) Widget`（`examples/kit/segmented/spec.json` v2 三块为验收真源）；旧 v1 时代的实现/验收描述一律作废不执行。挂账差异见 spec.json `differences` DIFF-001..005（tooltip F4/thumb 滑动动效/classNames C11/name radio/custom Node label）。

## 1. 控件外观
### 1.1 基础形态

用于展示多个选项并允许用户选择其中单个选项。

**Segmented** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 垂直方向 | 纵向布局 |
| Block 分段选择器 | 宽度撑满父级 |
| 胶囊形状 | 复现「胶囊形状」视觉与布局 |
| 不可用 | disabled 态 |
| 受控模式 | 复现「受控模式」视觉与布局 |
| 自定义渲染 | 自定义渲染/插槽外观 |
| 动态数据 | 复现「动态数据」视觉与布局 |
| 三种大小 | 不同 size 档位 |
| 设置图标 | icon 与文本混排 |
| 只设置图标 | icon 与文本混排 |
| 配合 name 使用 | 复现「配合 name 使用」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `block`

- **说明**：将宽度调整为父元素宽度的选项
- **类型**：boolean
- **默认值**：false

#### `classNames`

- **说明**：用于自定义 Segmented 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `disabled`

- **说明**：是否禁用
- **类型**：boolean
- **默认值**：false

#### `orientation`

- **说明**：排列方向
- **类型**：`horizontal` | `vertical`
- **默认值**：`horizontal`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `horizontal` | 水平排布 |
  | `vertical` | 垂直排布 |

#### `size`

- **说明**：控件尺寸
- **类型**：`large` | `medium` | `small`
- **默认值**：`medium`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `styles`

- **说明**：用于自定义 Segmented 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `vertical`

- **说明**：排列方向，与 `orientation` 同时存在，以 `orientation` 优先
- **类型**：boolean
- **默认值**：`false`
- **版本**：5.21.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `orientation` | 官方取值 `orientation` |

#### `shape`

- **说明**：形状
- **类型**：`default` | `round`
- **默认值**：`default`
- **版本**：5.24.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `default` | 默认中性外观 |
  | `round` | 大圆角/胶囊 |

#### `icon`

- **说明**：分段项的显示图标
- **类型**：ReactNode
- **默认值**：-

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

- 用于展示多个选项并允许用户选择其中单个选项；
- 当切换选中选项时，关联区域的内容会发生变化。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **垂直方向**（`vertical.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **Block 分段选择器**（`block.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **胶囊形状**（`shape.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **不可用**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **受控模式**（`controlled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **自定义渲染**（`custom.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **动态数据**（`dynamic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **三种大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **设置图标**（`with-icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **只设置图标**（`icon-only.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **配合 name 使用**（`with-name.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 当前选中的值 |
| `defaultValue` | 非受控默认值 | 默认选中的值 |
| `onChange` | 值变化 | 选项变化时的回调函数 |
| `disabled` | 禁用 | 是否禁用 |
| `options` | 数据化 options | 数据化配置选项内容 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 垂直方向 | `vertical.tsx` | 否 |
| Block 分段选择器 | `block.tsx` | 否 |
| 胶囊形状 | `shape.tsx` | 否 |
| 不可用 | `disabled.tsx` | 否 |
| 受控模式 | `controlled.tsx` | 否 |
| 自定义渲染 | `custom.tsx` | 否 |
| 动态数据 | `dynamic.tsx` | 否 |
| 三种大小 | `size.tsx` | 否 |
| 设置图标 | `with-icon.tsx` | 否 |
| 只设置图标 | `icon-only.tsx` | 否 |
| 配合 name 使用 | `with-name.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 受控同步模式 | `controlled-two.tsx` | 是 |
| 统一高度 | `size-consistent.tsx` | 是 |
| 自定义组件 Token | `componentToken.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L2（单选条件；`option.tooltip` 提示语义走 `tooltip`，先做 `tooltip` 再做本件）。
- **等谁**：等 Tooltip（`tooltip` 字符串回落）、Icon（`icon` 注册表）就绪；`options` 数据先行。
- **文件归属**：`ui/kit/segmented/`。
- **组合**：Form 内作单选录入；`name` radio 组名透传；`block` 撑满父宽。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

> 自 `antd@4.20.0` 版本开始提供该组件。

### Segmented

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| block | 将宽度调整为父元素宽度的选项 | boolean | false | - | × |
| classNames | 用于自定义 Segmented 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> | - | - | × |
| defaultValue | 默认选中的值 | string \| number | `options` 首项的值 | - | × |
| disabled | 是否禁用 | boolean | false | - | × |
| onChange | 选项变化时的回调函数 | function(value: string \| number) | - | - | × |
| options | 数据化配置选项内容 | string\[] \| number\[] \| SegmentedItemType\[] | [] | - | × |
| orientation | 排列方向 | `horizontal` \| `vertical` | `horizontal` | - | × |
| size | 控件尺寸 | `large` \| `medium` \| `small` | `medium` | - | × |
| styles | 用于自定义 Segmented 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom) , CSSProperties> | - | - | × |
| vertical | 排列方向，与 `orientation` 同时存在，以 `orientation` 优先 | boolean | `false` | 5.21.0 | × |
| value | 当前选中的值 | string \| number | - | - | × |
| shape | 形状 | `default` \| `round` | `default` | 5.24.0 | × |
| name | Segmented 下所有 `input[type="radio"]` 的 `name` 属性。若未设置，则将回退到随机生成的名称 | string | - | 5.23.0 | × |
### SegmentedItemType

| 属性 | 描述 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| label | 分段项的显示文本 | ReactNode | - | - |
| value | 分段项的值 | string \| number | - | - |
| disabled | 分段项的禁用状态 | boolean | false | - |
| icon | 分段项的显示图标 | ReactNode | - | - |
| tooltip | 分段项的工具提示 | string \| [TooltipProps](../tooltip/index.zh-CN.md#api) | - | - |
| className | 自定义类名 | string | - | - |
### 导入方式

```js
import { Segmented } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `block` | 将宽度调整为父元素宽度的选项 | boolean | false | — |
| `classNames` | 用于自定义 Segmented 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `defaultValue` | 默认选中的值 | string \| number | `options` 首项的值 | — |
| `disabled` | 是否禁用 | boolean | false | — |
| `onChange` | 选项变化时的回调函数 | function(value: string \| number) | — | — |
| `options` | 数据化配置选项内容 | string\[] \| number\[] \| SegmentedItemType\[] | [] | — |
| `orientation` | 排列方向 | `horizontal` \| `vertical` | `horizontal` | — |
| `size` | 控件尺寸 | `large` \| `medium` \| `small` | `medium` | — |
| `styles` | 用于自定义 Segmented 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `vertical` | 排列方向，与 `orientation` 同时存在，以 `orientation` 优先 | boolean | `false` | 5.21.0 |
| `value` | 当前选中的值 | string \| number | — | — |
| `shape` | 形状 | `default` \| `round` | `default` | 5.24.0 |
| `name` | Segmented 下所有 `input[type="radio"]` 的 `name` 属性。若未设置，则将回退到随机生成的名称 | string | — | 5.23.0 |
| `className` | 自定义类名 | string | - | — |
| `icon` | 分段项的显示图标 | ReactNode | - | — |
| `label` | 分段项的显示文本 | ReactNode | - | — |
| `value` | 分段项的值 | string \| number | - | — |
| `disabled` | 分段项的禁用状态 | boolean | false | — |
| `tooltip` | 分段项的工具提示 | string \| [TooltipProps](../tooltip/index.zh-CN.md#api) | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Segmented** 的验收清单（与 §6.8 打架以 §6.8 为准）：

1. **配置面**：覆盖 §6.8 P0+P1 字段（value/defaultValue/onChange/options/disabled/size/block/orientation/shape/icon/LabelNode）；P1 必须实现且命名与官网一致。
2. **视觉态**：track 底+选中浮起+hover/active 底（§6.5）；无 antd loading 态，不伪造。
3. **尺寸态**：small / middle / large 三档外高 24/32/40（§6.2 trackPadding 2）。
4. **受控/非受控**：value+onChange 与 defaultValue（首项回落）；同值复点不重复 onChange（SEG-S 系）。
5. **数据驱动**：options（string/number/SegmentedOption）+ 动态 SetOptions。
6. **无障碍**：radiogroup/radio 角色、项名、键盘、ring（§6.6）。
7. **RTL**：orientation 水平镜像。
8. **动效**：P0 瞬时切换选中皮；thumb 滑动像素级 P1。
9. **主题**：Token 化（§6.2）；支持 reduced-motion。
10. **示例矩阵**：官方非 debug **13** 个：P0 **8**（§6.8 主路径）+ P1 **5**（见 §6.8 逐例表）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/segmented
- 中文文档：https://ant.design/components/segmented-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/segmented
- 驱动 gpui kit：`segmented`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Segmented** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/segmented/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Segmented）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 点击/切换、禁用、键盘激活、受控值正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Segmented）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：用于展示多个选项并允许用户选择其中单个选项。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

数值对齐 `components/segmented/style` `prepareComponentToken` + 尺寸档（`scale=1`）。

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 控件高度 middle | **32** | `controlHeight`（含 track） |
| 控件高度 small | **24** | `controlHeightSM` |
| 控件高度 large | **40** | `controlHeightLG` |
| trackPadding | **2** | `lineWidthBold`（组件 Token `trackPadding`） |
| item 标签高 middle | **28** | `controlHeight − 2×trackPadding` |
| item 标签高 small | **20** | `controlHeightSM − 2×trackPadding` |
| item 标签高 large | **36** | `controlHeightLG − 2×trackPadding` |
| item 水平内边距 middle/large | **11** | `controlPaddingHorizontal − lineWidth`（≈12−1） |
| item 水平内边距 small | **7** | `controlPaddingHorizontalSM − lineWidth`（≈8−1） |
| 字号 middle | **14** | `fontSize` |
| 字号 large | **16** | `fontSizeLG` |
| 字号 small | **14** | `fontSize`（sm 档不缩字号） |
| track 圆角 middle | **6** | `borderRadius` |
| track 圆角 large | **8** | `borderRadiusLG` |
| track 圆角 small | **4** | `borderRadiusSM` |
| item / thumb 圆角 middle | **4** | `borderRadiusSM` |
| item / thumb 圆角 large | **6** | `borderRadius` |
| item / thumb 圆角 small | **2** | `borderRadiusXS`（回落 2） |
| shape=round 圆角 | **9999** | 胶囊（track + item） |
| icon↔label 间距 | **6** | `marginSM / 2` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token / 组件 Token | 备注 |
| --- | --- | --- |
| track 底 | `trackBg` → `colorBgLayout` | 分段条容器 |
| 选中 item 底 | `itemSelectedBg` → `colorBgElevated` / `colorBgContainer` | 白底浮起 |
| 选中文字 | `itemSelectedColor` → `colorText` | |
| 默认文字 | `itemColor` → `colorTextLabel` / `colorTextSecondary` | |
| hover 文字 | `itemHoverColor` → `colorText` | |
| hover 底 | `itemHoverBg` → `colorFillSecondary` | 未选中 |
| active 底 | `itemActiveBg` → `colorFill` / fill 更深 | 未选中按下 |
| 禁用文字 | `colorTextDisabled` / `colorDisabledText` | 无 hover 高亮 |
| 选中阴影 | `boxShadowTertiary`（可选；P0 可瞬时无影） | |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `block` | 将宽度调整为父元素宽度的选项 | boolean | false |
| `classNames` | 用于自定义 Segmented 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> |
| `defaultValue` | 默认选中的值 | string \ | number |
| `disabled` | 是否禁用 | boolean | false |
| `onChange` | 选项变化时的回调函数 | function(value: string \ | number) |
| `options` | 数据化配置选项内容 | string\[] \ | number\[] \ |
| `orientation` | 排列方向 | `horizontal` \ | `vertical` |
| `size` | 控件尺寸 | `large` \ | `medium` \ |
| `styles` | 用于自定义 Segmented 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom) ,… | (info: { props }) => Record<[SemanticDOM](#semantic-dom) , CSSProperties> |
| `vertical` | 排列方向，与 `orientation` 同时存在，以 `orientation` 优先 | boolean | `false` |
| `value` | 当前选中的值 | string \ | number |
| `shape` | 形状 | `default` \ | `round` |
| `name` | Segmented 下所有 `input[type="radio"]` 的 `name` 属性。若未设置，则将回退… | string | — |
| `className` | 自定义类名 | string | - |
| `icon` | 分段项的显示图标 | ReactNode | - |
| `label` | 分段项的显示文本 | ReactNode | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
[idle]
  │ click / Enter·Space / ←→↑↓（适用）
  ▼
select option ──► 非受控：写 Value；始终 onChange(value)；切换选中只变色不重建（仅同步选中项底色/文字色，不 ClearChildren，见 §6.11）
  │
  ├─ option.disabled 或 整体 disabled ──► 忽略
  ├─ 再点已选 ──► 保持（不反选、不重复 onChange）
  └─ Controlled ──► 仅 onChange；Value 等外部 SetValue
block ──► track 撑满父宽；item 均分（flex:1）
orientation vertical / vertical=true ──► 列排布（orientation 优先）
shape=round ──► 胶囊圆角
```

\*外高 ≈ controlHeight（含 trackPadding）。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| SEG-S1 | 切换选项 | 写 Value（非受控）+ onChange |
| SEG-S2 | block | track 撑满宽；item 均分 |
| SEG-S3 | disabled 整体 / 项 | 不可选；无 hover 高亮 |
| SEG-S4 | size | 外高 24/32/40 档 |
| SEG-S5 | 受控 value | 外部优先；点击只 onChange |
| SEG-S6 | 仅图标 option | 可显示；须有名（AriaLabel/value） |
| SEG-S7 | 键盘 | Tab 入组；方向键切换；Enter/Space 激活焦点项 |
| SEG-S8 | defaultValue / 首项 | 未设 value 时默认选中 defaultValue 或 options 首项 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | track=`trackBg`；未选文字=`itemColor` |
| hover（未选） | 文字=`itemHoverColor`；底=`itemHoverBg` |
| active/pressed（未选） | 底=`itemActiveBg` |
| selected | 底=`itemSelectedBg`；文字=`itemSelectedColor`；切换只变色不重建（P0 瞬时，见 §6.11） |
| focus | 焦点项可见 focus ring（≈1.5px） |
| disabled | 文字=`colorDisabledText`；无 hover 高亮 |

> Segmented **无** antd `loading` API；勿伪造全局 loading。

**动效：** thumb 滑动 / 入场为 P1；P0 可用瞬时切换选中皮（尊重 reduced-motion 时同样瞬时）。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 根 `role=radiogroup`，每项 `role=radio`（`aria-checked` 跟选中态） |
| 命名 | 每项名=label（仅图标项用 `AriaLabel`/value；无名则测试失败）；root `name` 为组名，不替代项名 |
| 键盘 | Tab 一次入组；←→（水平）/↑↓（垂直）移动焦点并选中，Enter/Space 激活焦点项；同值复点不重复 `onChange` |
| 焦点环 | 焦点项 ring 可见（outset≈1.5px）；disabled 整组/单项无 ring 激活 |
| 禁用 | 不可点项 `aria-disabled=true`，读屏可感知，不触发 `onChange` |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 点击/切换/禁用/键盘/受控主路径（§6.1 L1） | **对等** | P0 L1 |
| 高 24/32/40 与 track/item 圆角/色 Token（§6.2） | **对等** | P0 L2 |
| thumb 滑动/入场 | **瞬时**（尊重 reduced-motion） | P0 瞬时 / P1 像素 |
| option.`tooltip` 完整形态 | kit 短提示回落；完整 TooltipProps **P1 必做** | P0 回落 / P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` / `onChange` | 受控 / 非受控；点击写值规则见 §6.4 |
| `options` | string / number / `SegmentedOption`（label/value/icon/disabled/自定义节点） |
| `disabled` | 整体禁用 |
| option.`disabled` | 单项不可选 |
| `size` | large / middle(medium) / small → 高 40/32/24 |
| `block` | 撑满父宽 + item 均分 |
| `orientation` / `vertical` | 水平 / 垂直（orientation 优先） |
| `shape` | default / round |
| option.`icon` / 仅图标 | 与 label 混排或 icon-only |
| option 自定义 `LabelNode` | 自定义渲染主路径（custom.tsx） |
| 动态 `SetOptions` | 选项列表可变（dynamic.tsx） |
| 官方主路径示例 | 基本、垂直方向、Block、胶囊形状、不可用、受控模式、自定义渲染、动态数据 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | radiogroup/radio + 焦点 + 键盘 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| 其余示例（P1，逐例去向） | 三种大小（`size.tsx`，高 24/32/40 三档）、设置图标（`with-icon.tsx`，icon+label 混排）、只设置图标（`icon-only.tsx`，icon-only+`AriaLabel`）、配合 name 使用（`with-name.tsx`，`name` radio 组名）、自定义语义结构的样式和类（`style-class.tsx`，semantic 深度） |
| `name`（radio 组名） | 配合 name 使用示例（`with-name.tsx`） |
| option.`tooltip` 完整 TooltipProps | P1 必做（P0 仅 `Title` 短提示） |
| semantic classNames/styles 深度 | P1 必做 |
| thumb 滑动动画像素级 | P1 必做（P0 瞬时切换） |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考：`controlled-two/size-consistent/componentToken`） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestSegmented_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Segmented 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| SEG-01 | L1 | NewSegmented 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| SEG-02 | L1 | 切换选项 | onChange |
| SEG-03 | L1 | block | 撑满宽 |
| SEG-04 | L1 | disabled 项 | 不可选 |
| SEG-05 | L1 | size | 高度档 |
| SEG-06 | L1 | 受控 value | 外部优先 |
| SEG-07 | L1 | 仅图标 option | 可显示 |
| SEG-08 | L1 | 键盘（适用） | 可切换 |
| SEG-09 | L1 | 复现官方示例「基本」（`basic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-10 | L1 | 复现官方示例「垂直方向」（`vertical.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-11 | L1 | 复现官方示例「Block 分段选择器」（`block.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-12 | L1 | 复现官方示例「胶囊形状」（`shape.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-13 | L1 | 复现官方示例「不可用」（`disabled.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-14 | L1 | 复现官方示例「受控模式」（`controlled.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-15 | L1 | 复现官方示例「自定义渲染」（`custom.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-16 | L1 | 复现官方示例「动态数据」（`dynamic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| SEG-17 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| SEG-18 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| SEG-19 | L2 | disabled 整组/单项外观 | `colorDisabledText`；无 hover 高亮；不触发 onChange |
| SEG-20 | L1 | 键盘：Tab 一次入组，←→/↑↓ 移动并选中，Enter/Space 激活 | 焦点项 ring 可见；同值复点不重复 onChange |
| SEG-21 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| SEG-22 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| SEG-23 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 **breaking** 旧 API；以下为产品需求层契约，实现可微调命名但语义不可丢。

```text
NewSegmented(options ...string) *Segmented
NewSegmentedOptions(opts ...SegmentedOption) *Segmented

type SegmentedOption struct {
  Label     string      // 显示文案
  Value     string      // 空则回落 Label
  Icon      string      // 注册表图标名
  IconNode  core.Node   // 自定义图标节点（优先于 Icon）
  LabelNode core.Node   // 自定义整项内容（custom.tsx；优先于 Label/Icon 组合）
  Disabled  bool
  Title     string      // 简短提示（P1 完整 Tooltip 前的回落）
  AriaLabel string      // 仅图标时推荐
}

// 配置
SetOptions(...SegmentedOption) / SetOptionsStrings(...string)
SetValue(v)            // 程序化；不触发 OnChange
SetDefaultValue(v)     // 仅非受控初始
SetControlled(bool)    // true：点击只 OnChange，外部 SetValue
SetDisabled(bool)
SetBlock(bool)
SetSize(SegmentedSize) // small|middle|large
SetOrientation(SegmentedOrientation) // horizontal|vertical
SetVertical(bool)      // 糖；orientation 优先
SetShape(SegmentedShape) // default|round
SetOnChange(func(value string))
SetTheme(*Theme) / SetFace / SetStyle(Style)
SetAriaLabel(string)

// 查询
Value string
SelectedIndex() int
OptionNodes() []core.Node // 每项 Pressable（测布局/点击）
ChromeNode() core.Node    // track Decorated
Node() core.Node
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled / Block / Controlled | false |
| Size | middle（高 32） |
| Orientation | horizontal |
| Shape | default |
| Value | `defaultValue`，否则 options 首项的 value |
| OnChange | nil |
| 其余 | 对齐 antd 6.5 §3 / §6.2 |

### 6.11 结构与绘制分层（实现提示）

```text
Decorated track (Root, role=radiogroup)
  └─ Flex group (row | column；block → ExpandMax + Flexible 均分)
       └─ Pressable item (role=radio) × N
            └─ Decorated chip (selected / hover 皮)
                 └─ content: LabelNode | Row(Icon?, Label?)
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `SetValue` **不得**替换 Root / 不得 ClearChildren 整树（只 recolor / 同步 selected）；`SetOptions` 才重建项。  
- `rebuild()` 只读 Default / 字段 / Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- P0 选中切换瞬时；P1 thumb 滑动走 Host Tick + reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Segmented 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/segmented.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Segmented 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
