# Card 卡片
> 来源：[Ant Design 6.5.x Card](https://ant.design/components/card)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：通用卡片容器。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

通用卡片容器。

**Card** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 典型卡片 | card 风格容器 |
| 无边框 | bordered 网格线 |
| 简洁卡片 | card 风格容器 |
| 更灵活的内容展示 | 复现「更灵活的内容展示」视觉与布局 |
| 栅格卡片 | card 风格容器 |
| 预加载的卡片 | loading 指示与防重复 |
| 网格型内嵌卡片 | card 风格容器 |
| 内部卡片 | card 风格容器 |
| 带页签的卡片 | card 风格容器 |
| 支持更多内容配置 | 复现「支持更多内容配置」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `actions`

- **说明**：卡片操作组，位置在卡片底部
- **类型**：Array<ReactNode>
- **默认值**：-

#### `bordered`

- **说明**：是否有边框, 请使用 `variant` 替换
- **类型**：boolean
- **默认值**：true
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `variant` | 官方取值 `variant` |

#### `bodyStyle`

- **说明**：卡片内容区域样式，请使用 `styles.body` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `variant`

- **说明**：形态变体
- **类型**：`outlined` | `borderless`
- **默认值**：`outlined`
- **版本**：5.24.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `outlined` | 描边空心 |
  | `borderless` | 无边框 |

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `cover`

- **说明**：卡片封面
- **类型**：ReactNode
- **默认值**：-

#### `extra`

- **说明**：卡片右上角的操作区域
- **类型**：ReactNode
- **默认值**：-

#### `headStyle`

- **说明**：卡片头部样式，请使用 `styles.header` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `loading`

- **说明**：当卡片内容还在加载中时，可以用 loading 展示一个占位
- **类型**：boolean
- **默认值**：false

#### `size`

- **说明**：card 的尺寸
- **类型**：`medium` | `small`
- **默认值**：`medium`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `tabList`

- **说明**：页签标题列表
- **类型**：[TabItemType](/components/tabs-cn#tabitemtype)[]
- **默认值**：-

#### `title`

- **说明**：卡片标题
- **类型**：ReactNode
- **默认值**：-

#### `type`

- **说明**：卡片类型，可设置为 `inner` 或 不设置
- **类型**：string
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `inner` | 官方取值 `inner` |

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `avatar`

- **说明**：头像/图标
- **类型**：ReactNode
- **默认值**：-

#### `description`

- **说明**：描述内容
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

最基础的卡片容器，可承载文字、列表、图片、段落，常用于后台概览页面。

### 2.2 核心功能（按官方示例拆解）

1. **典型卡片**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **无边框**（`border-less.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **简洁卡片**（`simple.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **更灵活的内容展示**（`flexible-content.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **栅格卡片**（`in-column.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **预加载的卡片**（`loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **网格型内嵌卡片**（`grid-card.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **内部卡片**（`inner.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **带页签的卡片**（`tabs.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **支持更多内容配置**（`meta.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `loading` | 加载中 | 当卡片内容还在加载中时，可以用 loading 展示一个占位 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 典型卡片 | `basic.tsx` | 否 |
| 无边框 | `border-less.tsx` | 否 |
| 简洁卡片 | `simple.tsx` | 否 |
| 更灵活的内容展示 | `flexible-content.tsx` | 否 |
| 栅格卡片 | `in-column.tsx` | 否 |
| 预加载的卡片 | `loading.tsx` | 否 |
| 网格型内嵌卡片 | `grid-card.tsx` | 否 |
| 内部卡片 | `inner.tsx` | 否 |
| 带页签的卡片 | `tabs.tsx` | 否 |
| 支持更多内容配置 | `meta.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 封面和操作区不渲染 body | `no-body-debug.tsx` | 是 |
| 按钮对齐 | `button-alignment-debug.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.7 组合关系

- **依赖等级 L2 组合件**：纯容器 + `Skeleton`（loading）、`Tabs`（`tabList` P1）；`cover` 图节点由宿主图片能力注入，无自带浮层。
- **Grid/Meta**：`Card.Grid` 网格与 `Card.Meta`（avatar/title/description）为内置子组件，同文件实现。
- **ConfigProvider**：尺寸、主题、全局 card 默认（P1）。
- **文件归属**：`ui/kit/card/`（`card.go` + `meta.go`/`grid.go`，复用 `ui/kit/skeleton`）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

```jsx
<Card title="卡片标题">卡片内容</Card>
```

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| actions | 卡片操作组，位置在卡片底部 | Array&lt;ReactNode> | - | activeTabKey | 当前激活页签的 key | string | - | ~~bordered~~ | 是否有边框, 请使用 `variant` 替换 | boolean | true | ~~bodyStyle~~ | 卡片内容区域样式，请使用 `styles.body` 替代 | CSSProperties | - | - | × |
| variant | 形态变体 | `outlined` \| `borderless` | `outlined` | 5.24.0 | 5.24.0 |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | cover | 卡片封面 | ReactNode | - | defaultActiveTabKey | 初始化选中页签的 key，如果没有设置 activeTabKey | string | `第一个页签的 key` | extra | 卡片右上角的操作区域 | ReactNode | - | hoverable | 鼠标移过时可浮起 | boolean | false | ~~headStyle~~ | 卡片头部样式，请使用 `styles.header` 替代 | CSSProperties | - | - | × |
| loading | 当卡片内容还在加载中时，可以用 loading 展示一个占位 | boolean | false | size | card 的尺寸 | `medium` \| `small` | `medium` | tabBarExtraContent | tab bar 上额外的元素 | ReactNode | - | tabList | 页签标题列表 | [TabItemType](/components/tabs-cn#tabitemtype)[] | - | tabProps | [Tabs](/components/tabs-cn#tabs) | - | - | title | 卡片标题 | ReactNode | - | type | 卡片类型，可设置为 `inner` 或 不设置 | string | - | styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | onTabChange | 页签切换的回调 | (key) => void | - 
### Card.Grid

| 参数      | 说明             | 类型    | 默认值 | 版本 |
| --------- | ---------------- | ------- | ------ | ---- |
| hoverable | 鼠标移过时可浮起 | boolean | true   |      |

### Card.Meta

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| avatar | 头像/图标 | ReactNode | - | description | 描述内容 | ReactNode | - | title | 标题内容 | ReactNode | - 
### 导入方式

```js
import { Card } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `actions` | 卡片操作组，位置在卡片底部 | Array<ReactNode> | - | — |
| `activeTabKey` | 当前激活页签的 key | string | - | — |
| `bordered` | 是否有边框, 请使用 `variant` 替换 | boolean | true | — |
| `bodyStyle` | 卡片内容区域样式，请使用 `styles.body` 替代 | CSSProperties | - | - |
| `variant` | 形态变体 | `outlined` \| `borderless` | `outlined` | 5.24.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `cover` | 卡片封面 | ReactNode | - | — |
| `defaultActiveTabKey` | 初始化选中页签的 key，如果没有设置 activeTabKey | string | `第一个页签的 key` | — |
| `extra` | 卡片右上角的操作区域 | ReactNode | - | — |
| `hoverable` | 鼠标移过时可浮起 | boolean | false | — |
| `headStyle` | 卡片头部样式，请使用 `styles.header` 替代 | CSSProperties | - | - |
| `loading` | 当卡片内容还在加载中时，可以用 loading 展示一个占位 | boolean | false | — |
| `size` | card 的尺寸 | `medium` \| `small` | `medium` | — |
| `tabBarExtraContent` | tab bar 上额外的元素 | ReactNode | - | — |
| `tabList` | 页签标题列表 | [TabItemType](/components/tabs-cn#tabitemtype)[] | - | — |
| `tabProps` | [Tabs](/components/tabs-cn#tabs) | - | - | — |
| `title` | 卡片标题 | ReactNode | - | — |
| `type` | 卡片类型，可设置为 `inner` 或 不设置 | string | - | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `onTabChange` | 页签切换的回调 | (key) => void | - | — |
| `avatar` | 头像/图标 | ReactNode | - | — |
| `description` | 描述内容 | ReactNode | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Card** 的验收清单：

1. **配置面**：覆盖 §6.8 P0+P1 字段（title/extra/cover/actions/loading/hoverable/size/type/variant/Meta/Grid）；`tabList` 系 P1。
2. **视觉态**：头/封面/body/底栏/Meta/Grid/inner/borderless/loading 骨架（§6.4 CRD-S1~S10，§6.5）。
3. **尺寸态**：middle / small（body 24/12，头高 56/38，§6.2）。
4. **受控/非受控**：不适用（展示容器；loading/hoverable 为显式开关）。
5. **数据驱动**：actions[] / Grid 流式 / Meta 三件套。
6. **无障碍**：头 extra/actions 可激活命名、cover 等价文本、loading 忙态、可点卡片聚焦（§6.6）。
7. **RTL**：title/extra 左右镜像；Grid 流向镜像。
8. **浮层**：无自带浮层；cover 图超高由业务裁剪。
9. **性能**：静态容器，无虚拟列表；loading 骨架 Ticker 按需挂载。
10. **主题**：Token 化（§6.2 圆角8/body24/头56）；支持 reduced-motion（骨架瞬时）。
11. **示例矩阵**：§6.8 P0 **8** 例（basic/border-less/simple/flexible/in-column/loading/grid-card/inner）；`tabs/meta页/style-class` 归 P1。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/card
- 中文文档：https://ant.design/components/card-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/card
- 驱动 gpui kit：`card`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Card** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/card/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Card）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 数据渲染与选择/展开/分页/加载主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Card）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：通用卡片容器。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`、`paddingLG=24`、`borderRadiusLG=8`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。  
源码：`components/card/style/index.ts` → `prepareComponentToken` / `genCardStyle`。

#### 6.2.1 几何与组件 Token

| 项 | middle（默认） | small | Token / 来源 |
| --- | --- | --- | --- |
| 正文字号 | **14** | **14** | `fontSize` |
| 标题字号 | **16**（`fontSizeLG`） | **14**（`fontSize`） | `headerFontSize` / `headerFontSizeSM` |
| 圆角 | **8** | **8** | `borderRadiusLG`（Card 根） |
| 边框线宽 | **1** | **1** | `lineWidth` |
| body 内边距 | **24**（`paddingLG`） | **12**（固定） | `bodyPadding` / `bodyPaddingSM` |
| header 水平 pad | **24** | **12** | `headerPadding` / `headerPaddingSM` |
| header 最小高 | **≈56**（`fontSizeLG×lineHeightLG + padding×2`） | **≈38**（`fontSize×lineHeight + paddingXS×2`） | `headerHeight` / `headerHeightSM` |
| actions 行上下 margin | **12**（`paddingSM`） | 同 | `actionsLiMargin` |
| Meta 标题字号 | **16**（`fontSizeLG`） | 同 | Meta style |
| Meta avatar 右 pad | **16**（`padding`） | 同 | Meta style |
| Grid 默认宽 | **33.33%** | — | `genCardGridStyle`；demo 可 25% |
| Grid 内边距 | **24**（`paddingLG`） | — | `cardPaddingBase` |
| Focus ring outset | ≈ **1.5px** 可见 | 同 | 可调，必须可见（hoverable/可点时） |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 容器底 / header 默认底 | `colorBgContainer` / headerBg=transparent | |
| 边框 / 分割 | `colorBorderSecondary`（outlined）/ `colorSplit` | header/actions 底边 |
| 标题字 / 正文字 | `colorTextHeading`≈`colorText` / `colorText` | |
| Meta 描述 / actions 图标 | `colorTextSecondary` / `colorTextDescription` | |
| type=inner 头底 | `colorFillSecondary`（≈ colorFillAlter） | |
| hoverable 悬停 | 边框透明 + 抬升阴影（桌面可近似边框/底反馈） | `boxShadowCard` 像素级 P1 |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 适用者（kit 可选 SetDisabled） |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `actions` | 卡片操作组，位置在卡片底部 | Array&lt;ReactNode> | - |
| `activeTabKey` | 当前激活页签的 key | string | - |
| `variant` | 形态变体 | `outlined` \ | `borderless` |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `cover` | 卡片封面 | ReactNode | - |
| `defaultActiveTabKey` | 初始化选中页签的 key，如果没有设置 activeTabKey | string | `第一个页签的 key` |
| `extra` | 卡片右上角的操作区域 | ReactNode | - |
| `hoverable` | 鼠标移过时可浮起 | boolean | false |
| `loading` | 当卡片内容还在加载中时，可以用 loading 展示一个占位 | boolean | false |
| `size` | card 的尺寸 | `medium` \ | `small` |
| `tabBarExtraContent` | tab bar 上额外的元素 | ReactNode | - |
| `tabList` | 页签标题列表 | [TabItemType](/components/tabs-cn#tab… | - |
| `tabProps` | [Tabs](/components/tabs-cn#tabs) | - | - |
| `title` | 卡片标题 | ReactNode | - |
| `type` | 卡片类型，可设置为 `inner` 或 不设置 | string | - |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
mount ──► default chrome（variant outlined|borderless · size middle|small · type default|inner）
            │
            ├─ title / extra ──► header 区（有 title|extra 时渲染）
            ├─ cover ──► header 下封面
            ├─ body children | Card.Meta | Card.Grid…
            ├─ actions[] ──► 底栏等分可点
            ├─ loading=true ──► body 换 Skeleton（paragraph rows≈4，active Ticker 闪烁）
            ├─ hoverable=true ──► pointer 悬停抬升反馈；可 OnClick
            └─ disabled=true（kit 扩展）──► 禁用色；无 hover 高亮；吞 click
```

默认度量：body pad **24**；圆角 **8**（`borderRadiusLG`）。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| CRD-S1 | title+extra | 头区：title 左、extra 右；header 底部分割线 |
| CRD-S2 | cover | 封面在 header 下、body 上；圆角顶随根 |
| CRD-S3 | actions | 底操作等分；项可点（Pressable） |
| CRD-S4 | loading | body 显示骨架；不展示原 children；Ticker 驱动闪烁 |
| CRD-S5 | hoverable | 悬停样式变化；cursor=pointer |
| CRD-S6 | Meta | avatar + title + description 横排 |
| CRD-S7 | size=small | body/header pad=12；标题字 14；header 更矮 |
| CRD-S8 | type=inner | 头底 fillAlter；标题字号 14；内嵌皮 |
| CRD-S9 | variant=borderless | 无描边（可弱阴影近似）；outlined 有 1px 边 |
| CRD-S10 | Card.Grid | 等分网格；默认 hoverable；body 无 pad 包裹 |

**loading 与 cover 几何（对齐 `Card.tsx`）：** `loading=true` 时 body 区替换为 `Skeleton`（`title=false`、`paragraph rows=4`、`active` 闪烁），骨架占满原 body 内边距盒（middle 24 / small 12），不保留原 children；`cover` 位于 header 下、body 上，全宽顶贴根容器，顶部圆角随根（8），左右不吃 body pad，图片按宽 100%、高自适应铺满，超高由业务裁剪，kit 不拉伸变形。
### 6.5 视觉 chrome 规则（L2 摘要）

| 部位 / 态 | 规则（源码 `Card.tsx` + `style/index.ts`） |
| --- | --- |
| 根 | 圆角 **8**（`borderRadiusLG`）；`outlined` 1px `colorBorderSecondary` 边框，`borderless` 无描边；底 `colorBgContainer` |
| header | 有 `title`/`extra` 才渲染；左 title（middle 16/medium 14，`colorTextHeading`）、右 extra；水平 pad 24/12（middle/small），最小高 ≈56/38；底边 `colorSplit` |
| cover | header 下、body 上全宽；顶圆角随根 8；图宽 100% 高自适应，不拉伸（超高业务裁） |
| body | 内边距 middle **24** / small **12**（`bodyPadding/bodyPaddingSM`）；正文 14 `colorText` |
| actions | 底栏等分 Row + 顶边 `colorSplit`；项图标 `colorTextSecondary`，可点 Pressable；行上下 margin 12 |
| Meta | avatar 右 pad 16 + title 16 + description 次级色横排（`flexible-content.tsx`） |
| Grid | 默认宽 33.33%（demo 25%），内边距 24；默认 `hoverable=true`；body 无 pad 包裹 |
| type=inner | 头底 `colorFillSecondary`，标题 14，内嵌皮（`inner.tsx` 双层卡） |
| hoverable | 悬停抬升（`boxShadowCard` 像素级 P1，P0 边框/底反馈近似）；`cursor=pointer`；可 `OnClick` 整卡可聚焦 |
| loading | body 换 Skeleton（title=false、paragraph rows=4、active 闪烁），占满 body pad 盒；不保留原 children |
| 主题切换 | 色与间距随 Theme 更新 |

**动效：** hover 抬升/骨架闪烁须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 容器语义 | Card 本体为通用分组容器，无需表格/树角色；有标题时根具可读名（标题文本回落 `AriaLabel`），读屏按“标题+内容”顺序朗读 |
| 标题/操作 | `title` 为标题文本，`extra` 与 `actions[]` 均为独立可激活控件，各自有可访问名；`actions` 项可聚焦并以 Enter/Space 激活 |
| 封面 | `cover` 图片带等价文本（alt/`AriaLabel`），纯装饰则隐藏 |
| 加载态 | `loading=true` 时 body 暴露忙态（`aria-busy` 等价），骨架不抢焦点，原内容不可激活 |
| 可点卡片 | `hoverable` + `OnClick` 时整卡可聚焦，Focus ring 可见，Enter/Space 触发点击 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2 body24/头56/圆角8） | **对等** | P0 L2 |
| `tabList` 页签头 | **组合**：复用同库 `Tabs`；缺失时 P1 整页后补 | P1 |
| `hoverable` 悬停阴影 `boxShadowCard` | **近似**：P0 边框/底反馈，像素级阴影 P1 | P0 近似 / P1 像素 |
| `cover` 真图解码 | **宿主**：`SetCover` 节点注入，URL 解码走宿主图片能力 | P0 注入 / P1 自动解码 |
| `Card.Grid` 网格 | **对等**（等分 + hoverable） | P0 L1 |
| Semantic classNames/styles | kit 语义钩子（浅 root/header/body/actions） | P1 深度 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `title` / `extra` | 头区 |
| `cover` | 封面 |
| `actions` | 底操作组 |
| `loading` | body Skeleton + Ticker |
| `hoverable` | 悬停反馈；可 OnClick |
| `size` | middle（默认）/ small |
| `type` | default / inner |
| `variant` | outlined（默认）/ borderless（取代 bordered） |
| `Card.Meta` | avatar + title + description |
| `Card.Grid` | 网格子块（含 hoverable） |
| 官方主路径示例 | basic、border-less、simple、flexible-content、in-column、loading、grid-card、inner |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求（可聚焦者 focus ring；结构可读） |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| `tabList` / `activeTabKey` / `tabBarExtraContent` / `tabProps` | 带页签的卡片 |
| semantic classNames/styles 深度 | P1 必做 |
| boxShadowCard 像素级悬停阴影 | 桌面可近似 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| ConfigProvider 全局 card 默认 | P1 必做 |
| debug 示例 | 不验收（仅参考） |
| 其余示例 | tabs、meta 独立页、支持更多内容配置、style-class、_semantic.tsx |

### 6.9 验收用例表（可测）

> 测试名建议：`TestCard_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Card 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| CRD-01 | L1 | NewCard 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| CRD-02 | L1 | title+extra | 头区 |
| CRD-03 | L1 | cover | 封面 |
| CRD-04 | L1 | actions | 底操作可点 |
| CRD-05 | L1 | loading | 加载态 |
| CRD-06 | L1 | hoverable | 悬停样式 |
| CRD-07 | L1 | Meta | avatar+title+desc |
| CRD-08 | L1 | size=small | 更紧 padding |
| CRD-09 | L1 | type=inner | 内嵌皮 |
| CRD-10 | L1 | 复现官方示例「典型卡片」（`basic.tsx`） | middle/small 双卡：title 左 extra 右头区 + body 三段文本可布局 |
| CRD-11 | L1 | 复现官方示例「无边框」（`border-less.tsx`） | `variant=borderless` 无描边；头+body 可布局 |
| CRD-12 | L1 | 复现官方示例「简洁卡片」（`simple.tsx`） | 无 title/extra 时无头区；纯 body 文本可布局 |
| CRD-13 | L1 | 复现官方示例「更灵活的内容展示」（`flexible-content.tsx`） | `cover` 图 + `Meta`（title/description）+ hoverable/borderless 可布局 |
| CRD-14 | L1 | 复现官方示例「栅格卡片」（`in-column.tsx`） | 3 列等宽卡（Row 16 间距）可布局 |
| CRD-15 | L1 | 复现官方示例「预加载的卡片」（`loading.tsx`） | `loading=true` body 为 Skeleton（rows≈4）；切换开关可测 |
| CRD-16 | L1 | 复现官方示例「网格型内嵌卡片」（`grid-card.tsx`） | 7 个 `Card.Grid`（25% 宽）网格可布局；hoverable 默认开 |
| CRD-17 | L1 | 复现官方示例「内部卡片」（`inner.tsx`） | 外卡套 2 个 `type=inner` 内卡；内卡头底 fill 色可断言 |
| CRD-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| CRD-19 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| CRD-20 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| CRD-21 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| CRD-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| CRD-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| CRD-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
NewCard(title string) *Card

// 形态
SetSize(CardSize)                 // middle|small
SetVariant(CardVariant)           // outlined|borderless
SetType(CardType)                 // default|inner
SetHoverable(bool)
SetLoading(bool)                  // body Skeleton + Ticker
SetDisabled(bool)                 // kit 扩展；禁用色/吞 click

// 内容
SetTitle(string) / SetTitleNode(core.Node)
SetExtra(core.Node)
SetCover(core.Node)
SetContent(core.Node)             // body children
SetActions(...core.Node)          // 底栏

// 尺寸覆盖
SetWidth(float64)                 // 0 = 内容宽

// 回调
OnClick func()                    // hoverable / 可点时

// 主题 / 覆盖
SetTheme(*Theme) / Theme 字段
SetFace(text.Face)
SetStyle(Style)                   // Width/Radius/Background/Border 等可选覆盖

// a11y
SetAriaLabel(string)

// 挂树
Node() core.Node
ChromeNode() core.Node            // Decorated 皮
AttachTicker(*core.Tree)          // loading 骨架

// 子组件
NewCardMeta() *CardMeta           // SetAvatar / SetTitle / SetDescription
NewCardGrid() *CardGrid           // SetContent / SetHoverable / SetWidthFrac
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Size | middle（antd medium） |
| Variant | outlined |
| Type | default（无 type class） |
| Loading / Hoverable / Disabled | false |
| Title | NewCard 入参（可空 → 无头区，除非有 extra） |
| 其余 | 对齐 antd 6.5 §3 / §6.2 |

**Breaking（相对旧 kit.Card）：**

| 旧 | 新 |
| --- | --- |
| `Bordered bool` | `Variant`（`CardOutlined` / `CardBorderless`） |
| `SetPadding` / `SetPaddingInsets` / gap 微调 API | 走 size Token；`Style` 覆盖 |
| 仅 title+body 壳 | 完整 header/cover/body/actions + Meta/Grid |

### 6.11 结构与绘制分层（实现提示）

```text
Pressable?（hoverable / OnClick）
  └─ Decorated（根 chrome：底、边框、圆角）
       └─ Column
            ├─ header?（title | spacer | extra + 底边）
            ├─ cover?
            ├─ body（content | Skeleton×loading | Grid 流式）
            └─ actions?（等分 Row + 顶边）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- loading 骨架跟随 Host Tick（`Skeleton` / `AttachTicker`）；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Card 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/card.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Card 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
