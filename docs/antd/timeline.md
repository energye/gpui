# Timeline 时间轴
> 来源：[Ant Design 6.5.x Timeline](https://ant.design/components/timeline)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：垂直展示的时间流信息。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

垂直展示的时间流信息。

**Timeline** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本用法 | 复现「基本用法」视觉与布局 |
| 变体样式 | variant 线框/填充差异 |
| 等待及排序 | 复现「等待及排序」视觉与布局 |
| 交替展现 | 复现「交替展现」视觉与布局 |
| 水平布局 | 横向布局 |
| 自定义时间轴点 | 自定义渲染/插槽外观 |
| 另一侧时间轴点 | 复现「另一侧时间轴点」视觉与布局 |
| 标题 | 复现「标题」视觉与布局 |
| 标题占比 | 复现「标题占比」视觉与布局 |
| 语义化自定义 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `mode`

- **说明**：通过设置 `mode` 可以改变时间轴和内容的相对位置
- **类型**：`start` | `alternate` | `end`
- **默认值**：`start`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `alternate` | 官方取值 `alternate` |
  | `end` | 逻辑结束侧 |

#### `orientation`

- **说明**：设置时间轴的方向
- **类型**：`vertical` | `horizontal`
- **默认值**：`vertical`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `vertical` | 垂直排布 |
  | `horizontal` | 水平排布 |

#### `pending`

- **说明**：指定最后一个幽灵节点是否存在或内容，请使用 `item.loading` 代替
- **类型**：ReactNode
- **默认值**：false

#### `pendingDot`

- **说明**：当最后一个幽灵节点存在時，指定其时间图点，请使用 `item.icon` 代替
- **类型**：ReactNode
- **默认值**：<LoadingOutlined />

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `titleSpan`

- **说明**：设置标题占比空间，为到 dot 中心点距离
- **类型**：number | string
- **默认值**：12

#### `variant`

- **说明**：设置样式变体
- **类型**：`filled` | `outlined`
- **默认值**：`outlined`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `filled` | 浅底填充 |
  | `outlined` | 描边空心 |

#### `color`

- **说明**：指定圆圈颜色 `blue`、`red`、`green`、`gray`，或自定义的色值
- **类型**：string
- **默认值**：`blue`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `blue` | 官方取值 `blue` |
  | `red` | 官方取值 `red` |
  | `green` | 官方取值 `green` |
  | `gray` | 官方取值 `gray` |

#### `content`

- **说明**：设置内容
- **类型**：ReactNode
- **默认值**：-

#### `dot`

- **说明**：自定义时间轴点，请使用 `icon` 替换
- **类型**：ReactNode
- **默认值**：-

#### `icon`

- **说明**：自定义节点图标
- **类型**：ReactNode
- **默认值**：-

#### `loading`

- **说明**：设置加载状态
- **类型**：boolean
- **默认值**：false

#### `placement`

- **说明**：自定义节点位置
- **类型**：`start` | `end`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |

#### `position`

- **说明**：自定义节点位置，请使用 `placement` 替换
- **类型**：`start` | `end`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |

#### `title`

- **说明**：设置标题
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

- 当有一系列信息需按时间排列时，可正序和倒序。
- 需要有一条时间轴进行视觉上的串联时。

### 2.2 核心功能（按官方示例拆解）

1. **基本用法**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **变体样式**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **等待及排序**（`pending.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **交替展现**（`alternate.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **水平布局**（`horizontal.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义时间轴点**（`custom.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **另一侧时间轴点**（`end.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **标题**（`title.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **标题占比**（`title-span.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **语义化自定义**（`semantic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `loading` | 加载中 | 设置加载状态 |
| `items` | 数据化 items | 选项配置 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本用法 | `basic.tsx` | 否 |
| 变体样式 | `variant.tsx` | 否 |
| 等待及排序 | `pending.tsx` | 否 |
| 最后一个及排序 | `pending-legacy.tsx` | 是 |
| 交替展现 | `alternate.tsx` | 否 |
| 水平布局 | `horizontal.tsx` | 否 |
| 水平布局 | `horizontal-debug.tsx` | 是 |
| 自定义时间轴点 | `custom.tsx` | 否 |
| 另一侧时间轴点 | `end.tsx` | 否 |
| 标题 | `title.tsx` | 否 |
| 标题占比 | `title-span.tsx` | 否 |
| 语义化自定义 | `semantic.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L1（纯展示件，无上游 kit 等待）。
- **等谁**：等 Spin（`item.loading` spinner）与 Ticker 就绪；不等其他组件，不同文件并行安全。
- **文件归属**：`ui/kit/timeline/`。
- **组合**：节点内可点控件走各自语义；`reverse` 只改渲染序。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Timeline

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | items | 选项配置 | [Items](#items)[] | - | mode | 通过设置 `mode` 可以改变时间轴和内容的相对位置 | `start` \| `alternate` \| `end` | `start` | orientation | 设置时间轴的方向 | `vertical` \| `horizontal` | `vertical` | ~~pending~~ | 指定最后一个幽灵节点是否存在或内容，请使用 `item.loading` 代替 | ReactNode | false | ~~pendingDot~~ | 当最后一个幽灵节点存在時，指定其时间图点，请使用 `item.icon` 代替 | ReactNode | &lt;LoadingOutlined /&gt; | reverse | 节点排序 | boolean | false | styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | titleSpan | 设置标题占比空间，为到 dot 中心点距离 <InlinePopover previewURL="https://mdn.alipayobjects.com/huamei_7uahnr/afts/img/A*1NJISa7bpqgAAAAAR5AAAAgAerJ8AQ/original"></InlinePopover> | number \| string | 12 | variant | 设置样式变体 | `filled` \| `outlined` | `outlined` 
### Items

时间轴的每一个节点。

| 参数 | 说明 | 类型 | 默认值 |
| --- | --- | --- | --- |
| color | 指定圆圈颜色 `blue`、`red`、`green`、`gray`，或自定义的色值 | string | `blue` |
| content | 设置内容 | ReactNode | - |
| ~~children~~ | 设置内容，请使用 `content` 替换 | ReactNode | - |
| ~~dot~~ | 自定义时间轴点，请使用 `icon` 替换 | ReactNode | - |
| icon | 自定义节点图标 | ReactNode | - |
| ~~label~~ | 设置标签，请使用 `title` 替换 | ReactNode | - |
| loading | 设置加载状态 | boolean | false |
| placement | 自定义节点位置 | `start` \| `end` | - |
| ~~position~~ | 自定义节点位置，请使用 `placement` 替换 | `start` \| `end` | - |
| title | 设置标题 | ReactNode | - |

### 导入方式

```js
import { Timeline } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `items` | 选项配置 | [Items](#items)[] | - | — |
| `mode` | 通过设置 `mode` 可以改变时间轴和内容的相对位置 | `start` \| `alternate` \| `end` | `start` | — |
| `orientation` | 设置时间轴的方向 | `vertical` \| `horizontal` | `vertical` | — |
| `pending` | 指定最后一个幽灵节点是否存在或内容，请使用 `item.loading` 代替 | ReactNode | false | — |
| `pendingDot` | 当最后一个幽灵节点存在時，指定其时间图点，请使用 `item.icon` 代替 | ReactNode | <LoadingOutlined /> | — |
| `reverse` | 节点排序 | boolean | false | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `titleSpan` | 设置标题占比空间，为到 dot 中心点距离 | number \| string | 12 | — |
| `variant` | 设置样式变体 | `filled` \| `outlined` | `outlined` | — |
| `color` | 指定圆圈颜色 `blue`、`red`、`green`、`gray`，或自定义的色值 | string | `blue` | — |
| `content` | 设置内容 | ReactNode | - | — |
| `children` | 设置内容，请使用 `content` 替换 | ReactNode | - | — |
| `dot` | 自定义时间轴点，请使用 `icon` 替换 | ReactNode | - | — |
| `icon` | 自定义节点图标 | ReactNode | - | — |
| `label` | 设置标签，请使用 `title` 替换 | ReactNode | - | — |
| `loading` | 设置加载状态 | boolean | false | — |
| `placement` | 自定义节点位置 | `start` \| `end` | - | — |
| `position` | 自定义节点位置，请使用 `placement` 替换 | `start` \| `end` | - | — |
| `title` | 设置标题 | ReactNode | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Timeline** 的验收清单（与 §6.8 打架以 §6.8 为准）：

1. **配置面**：覆盖 §6.8 P0+P1 字段（items/content/title/color/icon/loading/placement/mode/orientation/variant/reverse）；P1 必须实现且命名与官网一致。
2. **视觉态**：dot 10/tail 2/项底距 20（§6.2）；outlined 空心/filled 实心；无 hover/active/disabled 整件态，不套模板。
3. **行为**：mode 起始/交替/末侧 + placement 覆盖 + reverse 倒序；根 pending 走 item.loading（TL-S 系）。
4. **数据驱动**：items 列表；titleSpan 默认 12 可用，精细占比 P1。
5. **无障碍**：list/listitem 角色、朗读序跟渲染序（§6.6）；本体不抢焦点。
6. **主题**：Token 化（§6.2）；P0 瞬时，动画像素级 P1。
7. **示例矩阵**：官方非 debug **11** 个：P0 **8**（§6.8 主路径）+ P1 **3**（见 §6.8 逐例表）。
8. **弹层专项**：N/A（无自带浮层；节点内控件自理）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/timeline
- 中文文档：https://ant.design/components/timeline-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/timeline
- 驱动 gpui kit：`timeline`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Timeline** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/timeline/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Timeline）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 数据渲染与选择/展开/分页/加载主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Timeline）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：垂直展示的时间流信息。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

来源：`components/timeline/style/index.ts` `prepareComponentToken` + `itemHeadSize` 合并值。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 内容字号 | **14** | `fontSize` |
| 内容行高参考 | **≈22** | `fontHeight`（fontSize×lineHeight） |
| 节点（dot）直径 | **10** | 组件 `itemHeadSize` / `dotSize` 回落 |
| 节点边框宽 | **2** | `dotBorderWidth` ← `lineWidthBold`（无 token 时 = `lineWidth`×2 或 **2**） |
| 轨迹（tail）线宽 | **2** | `tailWidth` ← `lineWidthBold` |
| 轨迹色 | `colorSplit` | `tailColor` |
| 节点背景（outlined 空心） | `colorBgContainer` | `dotBg` |
| 项底间距 | **20** | `itemPaddingBottom` = `padding`×1.25（padding=16 → 20） |
| 自定义图标上下垫 | **4** | `customHeadPaddingVertical` ← `paddingXXS` |
| 标题占比 `titleSpan` | **12** | 到 dot 中心；`12/24 → 50%`（P1 深度可调，P0 默认可用） |
| 圆角（根/覆盖） | **6** | `borderRadius` |
| 边框线宽（通用） | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调；Timeline 本身非焦点控件时 N/A |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 默认点色 `blue` | `colorPrimary` | item.color 默认 |
| 点色 `red` / `green` / `gray` | `colorError` / `colorSuccess` / `colorTextDisabled` | 预设名 |
| 自定义点色 | 解析 `#hex` 等 | 非预设时直用 |
| 内容文本 | `colorText` | item content |
| 标题文本 | `colorTextSecondary` | item title |
| 轨迹 | `colorSplit` | tail |
| 空心点底 | `colorBgContainer` | outlined variant |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 适用者 |

禁止硬编码品牌色作为唯一默认皮（测试可断言走 Theme Token）。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - |
| `items` | 选项配置 | [Items](#items)[] | - |
| `mode` | 通过设置 `mode` 可以改变时间轴和内容的相对位置 | `start` \| `alternate` \| `end` | `start` |
| `orientation` | 设置时间轴的方向 | `vertical` \| `horizontal` | `vertical` |
| `reverse` | 节点排序 | boolean | false |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - |
| `titleSpan` | 设置标题占比空间，为到 dot 中心点距离 | number \| string | 12 |
| `variant` | 设置样式变体 | `filled` \| `outlined` | `outlined` |
| `color` | 指定圆圈颜色 `blue`、`red`、`green`、`gray`，或自定义的色值 | string | `blue` |
| `content` | 设置内容 | ReactNode | - |
| `icon` | 自定义节点图标 | ReactNode | - |
| `loading` | 设置加载状态 | boolean | false |
| `placement` | 自定义节点位置 | `start` \| `end` | - |
| `title` | 设置标题 | ReactNode | - |

> `titleSpan` 换算：数字按 px 计到 dot 中心，字符串按原样（`100px`/`25%`），`12/24` 即一半（见 `title-span.tsx`：`100px`/`25%`/`18` 三档）。

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
                    ┌──────────────────────────┐
  NewTimeline ───►  │ idle · items 渲染         │
                    └────────────┬─────────────┘
           SetItems / reverse / mode / orientation / variant
                                 │
         ┌───────────────────────┼───────────────────────┐
         ▼                       ▼                       ▼
   mode=start|end          mode=alternate          orientation
   同侧内容+点              左右(上下)交错           vertical|horizontal
         │                       │
         ▼                       ▼
   item.placement 覆盖 mode 默认侧
         │
         ▼
   item.loading ──► process 态 + spinner（Ticker）+ 虚线轨
   item.icon    ──► 自定义点（替换默认圆点）
   item.color   ──► blue|red|green|gray|#hex
   item.title   ──► 侧标题（vertical 有 title 时布局可走 alternate 槽）
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| TL-S1 | N 个 `items` | 渲染 N 个节点（content/title/icon 按项） |
| TL-S2 | `mode=alternate` | 偶数项 `start`、奇数项 `end`（可被 item.placement 覆盖） |
| TL-S3 | 末项 `loading=true`（或历史 pending） | 末尾 process 点 + spinner；内容展示 loading 文案 |
| TL-S4 | `reverse=true` | 显示顺序与 `items` 数组相反 |
| TL-S5 | `item.color` | 点色映射 Token/自定义；默认 `blue`→`colorPrimary` |
| TL-S6 | `item.icon` / IconNode | 自定义点替换默认圆点 |
| TL-S7 | `mode=start`（默认） | 内容在逻辑 end 侧（LTR 右侧） |
| TL-S8 | `mode=end` | 内容在逻辑 start 侧（LTR 左侧，点在右） |
| TL-S9 | `variant=outlined\|filled` | outlined 空心描边点；filled 实心点 |
| TL-S10 | `orientation=horizontal` | 主轴水平；placement 控制内容在轴上/下 |
| TL-S11 | `item.title` | 标题区可见；vertical+title 启用双侧槽布局 |

> **pending 迁移（antd 6）：** 根级 `pending` / `pendingDot` 已弃用。P0 用 **`items[i].loading`** + 可选 `icon`。kit 可不暴露根 pending；测试「等待及排序」按 item.loading 复现。

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 符合 §6.2 Token |
| hover/active/focus | 可交互者具备反馈与 focus ring |
| disabled / loading / empty | 按本控件语义 |
| 主题切换 | 色与间距随 Theme 更新 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 根 `role=list`，每节点 `role=listitem`（时间流朗读，不用排序控件语义） |
| 命名 | 每项名=title＋content（仅图标/点无文本时沿用 title/content，不另造“排序/筛选”名） |
| 键盘 | 本体不抢焦点、无展开/排序快捷键；节点内可点控件按各自语义走键盘 |
| 焦点环 | 本体无 ring；节点内可聚焦控件聚焦时 ring 可见；loading spinner 纯装饰不聚焦 |
| 顺序 | 朗读序跟渲染序一致；`reverse=true` 后跟倒序，alternate 只改视觉侧不改朗读序 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| items/mode/orientation/variant/reverse/loading 主路径（§6.1 L1） | **对等** | P0 L1 |
| dot 10/tail 2/项底距 20 与色 Token（§6.2） | **对等** | P0 L2 |
| 入场/展开 | **瞬时**（尊重 reduced-motion） | P0 瞬时 / P1 像素 |
| 根级废弃 `pending/pendingDot/label/dot/children/position` | **映射**到 `items[].loading/icon/content/title/placement` | P0 映射 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `items` | 数据驱动节点列表（必须） |
| `items[].content` | 节点正文（string \| Node） |
| `items[].title` | 节点标题/时间标签（string \| Node） |
| `items[].color` | `blue`/`red`/`green`/`gray`/`#hex`（默认 blue） |
| `items[].icon` / IconNode | 自定义时间轴点 |
| `items[].loading` | 加载态 + Ticker spinner（替代根 pending） |
| `items[].placement` | `start` \| `end` 覆盖 mode 默认侧 |
| `mode` | `start` \| `alternate` \| `end`（默认 start） |
| `orientation` | `vertical` \| `horizontal`（默认 vertical） |
| `variant` | `outlined` \| `filled`（默认 outlined） |
| `reverse` | 倒序渲染（等待及排序 demo） |
| 官方主路径示例 | 基本用法、变体样式、等待及排序、交替展现、水平布局、自定义时间轴点、另一侧时间轴点、标题 |
| 度量 §6.2 | Token 断言（dot 10、tail 2、padBottom 20、font 14） |
| a11y §6.6 | list / listitem 结构角色 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| 其余示例（P1，逐例去向） | 标题占比（`title-span.tsx`，`titleSpan` 精细/百分比）、语义化自定义（`semantic.tsx`，semantic 钩子）、自定义语义结构的样式和类（`style-class.tsx`，semantic 深度） |
| `titleSpan` 精细占比 / 百分比字符串 | P1 必做（默认 12 可用） |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 | P1 必做（P0 瞬时） |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考；`pending-legacy/horizontal-debug/component-token` 不验收；`_semantic/_semantic_items` 仅主题钩子） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestTimeline_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Timeline 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| TL-01 | L1 | NewTimeline 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| TL-02 | L1 | 3 items | 3 节点 |
| TL-03 | L1 | alternate | 左右交错 |
| TL-04 | L1 | 末项 loading（pending 语义） | 末尾 process + spinner；HasPending/ItemLoading |
| TL-05 | L1 | reverse | 显示序与 items 相反 |
| TL-06 | L1 | color 点 | 点色映射 Token/自定义 |
| TL-07 | L1 | 自定义 icon/dot | 自定义点节点可见 |
| TL-08 | L1 | 复现官方示例「基本用法」（`basic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-09 | L1 | 复现官方示例「变体样式」（`variant.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-10 | L1 | 复现官方示例「等待及排序」（`pending.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-11 | L1 | 复现官方示例「交替展现」（`alternate.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-12 | L1 | 复现官方示例「水平布局」（`horizontal.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-13 | L1 | 复现官方示例「自定义时间轴点」（`custom.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-14 | L1 | 复现官方示例「另一侧时间轴点」（`end.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-15 | L1 | 复现官方示例「标题」（`title.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TL-16 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| TL-17 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| TL-18 | L2 | disabled 外观 | N/A（Timeline 无 disabled；节点内控件自理） |
| TL-19 | L1 | 键盘/焦点 | N/A（本体不抢焦点；节点内可点控件按各自语义走键盘） |
| TL-20 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| TL-21 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| TL-22 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（删除 `TimelineItem.Label` / 根 `Pending string` 等）。语义对齐 antd 6.5 `items` + `mode`/`orientation`/`variant`/`reverse`。

```text
NewTimeline(items ...TimelineItem) *Timeline
// 或 NewTimeline() + SetItems

type TimelineMode        // TimelineModeStart | Alternate | End
type TimelineOrientation // TimelineVertical | Horizontal
type TimelineVariant     // TimelineOutlined | Filled
type TimelinePlacement   // TimelinePlacementStart | End | Auto(0)

type TimelineItem struct {
  Content / ContentNode
  Title   / TitleNode
  Color   string          // blue|red|green|gray|#hex；空=blue
  Icon    string          // 注册表名；"loading" 或 Loading=true → spinner
  IconNode core.Node
  Loading bool
  Placement TimelinePlacement
}

// 配置
SetItems / Items / ItemCount / DisplayIndex(i) // reverse 后显示序
SetMode / Mode
SetOrientation / Orientation
SetVariant / Variant
SetReverse / Reverse
SetTitleSpan(float64) // P0 默认可读；精细布局 P1
SetTheme / SetFace / SetStyle / SetAriaLabel

// 查询（测试 / gallery）
ItemPlacement(i) TimelinePlacement
ItemColor(i) render.RGBA
ItemLoading(i) bool
ItemHasIcon(i) bool
DotSize / TailWidth / ItemPaddingBottom / FontSize  // §6.2
HasLoadingSpinner() bool
AttachTicker / Tick   // item.loading → Ticker

// 挂树
Node() / ChromeNode() core.Node
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| mode | `start` |
| orientation | `vertical` |
| variant | `outlined` |
| reverse | false |
| titleSpan | 12 |
| item.color | `blue`（→ `colorPrimary`） |
| item.loading | false |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
timelineHost (RepaintBoundary; OnMount → Ticker if any loading)
  └─ Flex root (Column | Row by orientation)  role=list
       └─ item (role=listitem) × N
            railCol: Dot|Icon + Tail
            title? · content
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` 只读字段/Token；根指针尽量稳定（ClearChildren）。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- loading spinner 跟随 Host Tick；尊重 reduced-motion（可瞬时静态环）。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Timeline 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/timeline.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Timeline 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
