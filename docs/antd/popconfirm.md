# Popconfirm 气泡确认框
> 来源：[Ant Design 6.5.x Popconfirm](https://ant.design/components/popconfirm)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：反馈（Feedback）  
> 说明：点击元素，弹出气泡式的确认框。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

点击元素，弹出气泡式的确认框。

**Popconfirm** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 国际化 | 复现「国际化」视觉与布局 |
| 位置 | placement 方位 |
| 贴边偏移 | 复现「贴边偏移」视觉与布局 |
| 条件触发 | 复现「条件触发」视觉与布局 |
| 自定义 Icon 图标 | icon 与文本混排 |
| 异步关闭 | 复现「异步关闭」视觉与布局 |
| 基于 Promise 的异步关闭 | 复现「基于 Promise 的异步关闭」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `disabled`

- **说明**：阻止点击 Popconfirm 子元素时弹出确认框
- **类型**：boolean
- **默认值**：false

#### `icon`

- **说明**：自定义弹出气泡 Icon 图标
- **类型**：ReactNode
- **默认值**：<ExclamationCircleFilled />

#### `okType`

- **说明**：确认按钮类型
- **类型**：string
- **默认值**：`primary`

#### `title`

- **说明**：确认框标题
- **类型**：ReactNode | () => ReactNode
- **默认值**：-

#### `description`

- **说明**：确认内容的详细描述
- **类型**：ReactNode | () => ReactNode
- **默认值**：-
- **版本**：5.1.0

#### `align`

- **说明**：请参考 [dom-align](https://github.com/yiminghe/dom-align) 进行配置
- **类型**：object
- **默认值**：-

#### `arrow`

- **说明**：修改箭头的显示状态以及修改箭头是否指向目标元素中心
- **类型**：boolean | { pointAtCenter: boolean }
- **默认值**：true
- **版本**：5.2.0

#### `autoAdjustOverflow`

- **说明**：气泡被遮挡时自动调整位置
- **类型**：boolean
- **默认值**：true

#### `color`

- **说明**：背景颜色
- **类型**：string
- **默认值**：-
- **版本**：4.3.0

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-
- **版本**：5.23.0

#### `overlayStyle`

- **说明**：卡片样式, 请使用 `styles.root` 替换
- **类型**：React.CSSProperties
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `styles.root` | 官方取值 `styles.root` |

#### `overlayInnerStyle`

- **说明**：卡片内容区域的样式对象, 请使用 `styles.container` 替换
- **类型**：React.CSSProperties
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `styles.container` | 官方取值 `styles.container` |

#### `placement`

- **说明**：气泡框位置，可选 `top` `left` `right` `bottom` `topLeft` `topRight` `bottomLeft` `bottomRight` `leftTop` `leftBottom` `rightTop` `rightBottom`
- **类型**：string
- **默认值**：`top`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `left` | 左侧 |
  | `right` | 右侧 |
  | `bottom` | 下方 |
  | `topLeft` | 上左 |
  | `topRight` | 上右 |
  | `bottomLeft` | 下左 |
  | `bottomRight` | 下右 |
  | `leftTop` | 左上 |
  | `leftBottom` | 左下 |
  | `rightTop` | 右上 |
  | `rightBottom` | 右下 |

#### `trigger`

- **说明**：触发行为；Popconfirm 用 `click` 覆盖 Tooltip 共享默认 `hover`
- **类型**：string | string[]
- **默认值**：`click`（共享表写 `hover` 为 Tooltip 默认，Popconfirm 产品默认见 §6.3）

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-
- **版本**：5.23.0

#### `zIndex`

- **说明**：设置 Tooltip 的 `z-index`
- **类型**：number
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `z-index` | 官方取值 `z-index` |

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

- 支持 `classNames` / `styles`；kit 应对齐语义节点钩子。Popconfirm 语义节点：`root`（浮层根，定位/层级/变换原点）、`container`（面板容器，底色/内边距/圆角/阴影/边框）、`icon`（确认图标，尺寸/颜色/布局）、`title`（标题文本）、`content`（描述文本）、`arrow`（箭头，宽高/位置/颜色/边框）。函数形态与 `_semantic.tsx` 深度定制为 P1。
- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

目标元素的操作需要用户进一步的确认时，在目标元素附近弹出浮层提示，询问用户。

和 `confirm` 弹出的全屏居中模态对话框相比，交互形式更轻量。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **国际化**（`locale.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **贴边偏移**（`shift.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **条件触发**（`dynamic-trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义 Icon 图标**（`icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **异步关闭**（`async.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **基于 Promise 的异步关闭**（`promise.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `open` | 受控显隐 | 用于手动控制浮层显隐，小于 4.23.0 使用 `visible`（[为什么?](/docs/react/faq#弹层类组件为什么要统一至-open-属性)） |
| `onOpenChange` | 显隐变化 | 显示隐藏的回调 |
| `disabled` | 禁用 | 阻止点击 Popconfirm 子元素时弹出确认框 |
| `getPopupContainer` | 浮层容器 | 浮层渲染父节点，默认渲染到 body 上 |
| `destroyOnHidden` | 隐藏销毁 | 关闭后是否销毁 dom |
| `onConfirm` | 确认 | 点击确认的回调 |
| `onCancel` | 取消 | 点击取消的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 国际化 | `locale.tsx` | 否 |
| 位置 | `placement.tsx` | 否 |
| 贴边偏移 | `shift.tsx` | 否 |
| 条件触发 | `dynamic-trigger.tsx` | 否 |
| 自定义 Icon 图标 | `icon.tsx` | 否 |
| 异步关闭 | `async.tsx` | 否 |
| 基于 Promise 的异步关闭 | `promise.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| _InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| 线框风格 | `wireframe.tsx` | 是 |
| 语义结构调试 | `_semantic.tsx` | 是 |

### 2.6 FAQ

## FAQ

更多问题，请参考 [Tooltip FAQ](/components/tooltip-cn#faq)。

### 2.7 组合关系

- **依赖等级**：L3（浮层：锚定气泡 + 12 向 placement 定位）。
- **等谁**：Popover 浮层定位（arrow/gap/翻转）、Button（OK/Cancel 小按钮）。
- **文件归属**：`ui/kit/popconfirm/`。
- **组合**：触发器常为 Button；Modal/Drawer 内注意浮层挂载容器。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| cancelButtonProps | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - | - | × |
| cancelText | 取消按钮文字 | string | `取消` | - | × |
| disabled | 阻止点击 Popconfirm 子元素时弹出确认框 | boolean | false | - | × |
| icon | 自定义弹出气泡 Icon 图标 | ReactNode | <ExclamationCircleFilled /> | - | × |
| okButtonProps | ok 按钮 props | [ButtonProps](/components/button-cn#api) | - | - | × |
| okText | 确认按钮文字 | string | `确定` | - | × |
| okType | 确认按钮类型 | string | `primary` | - | × |
| showCancel | 是否显示取消按钮 | boolean | true | 4.18.0 | × |
| title | 确认框标题 | ReactNode \| () => ReactNode | - | - | × |
| description | 确认内容的详细描述 | ReactNode \| () => ReactNode | - | 5.1.0 | × |
| onCancel | 点击取消的回调 | function(e) | - | - | × |
| onConfirm | 点击确认的回调 | function(e) | - | - | × |
| onPopupClick | 弹出气泡点击事件 | function(e) | - | 5.5.0 | × |

<!-- 共同的 API -->

#### 继承 Tooltip 共同 API

<Antd component="Alert" title="以下 API 为 Tooltip、Popconfirm、Popover 共享的 API。" type="info" banner="true"></Antd>

<!-- prettier-ignore -->
| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| align | 请参考 [dom-align](https://github.com/yiminghe/dom-align) 进行配置 | object | - | - | × |
| arrow | 修改箭头的显示状态以及修改箭头是否指向目标元素中心 | boolean \| { pointAtCenter: boolean } | true | 5.2.0 | Tooltip: 6.0.0，Popover: 6.0.0，Popconfirm: 6.0.0 |
| autoAdjustOverflow | 气泡被遮挡时自动调整位置 | boolean | true | - | × |
| color | 背景颜色 | string | - | 4.3.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> | - | 5.23.0 | Tooltip: 5.23.0，Popover: 5.23.0，Popconfirm: 5.23.0 |
| defaultOpen | 默认是否显隐 | boolean | false | 4.23.0 | × |
| destroyOnHidden | 关闭后是否销毁 dom | boolean | false | 5.25.0 | × |
| fresh | 默认情况下，Tooltip 在关闭时会缓存内容。设置该属性后会始终保持更新 | boolean | false | 5.10.0 | × |
| getPopupContainer | 浮层渲染父节点，默认渲染到 body 上 | (triggerNode: HTMLElement) => HTMLElement | () => document.body | - | × |
| mouseEnterDelay | 鼠标移入后延时多少才显示 Tooltip，单位：秒 | number | 0.1 | - | × |
| mouseLeaveDelay | 鼠标移出后延时多少才隐藏 Tooltip，单位：秒 | number | 0.1 | - | × |
| placement | 气泡框位置，可选 `top` `left` `right` `bottom` `topLeft` `topRight` `bottomLeft` `bottomRight` `leftTop` `leftBottom` `rightTop` `rightBottom` | string | `top` | - | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | 5.23.0 | Tooltip: 5.23.0，Popover: 5.23.0，Popconfirm: 5.23.0 |
| trigger | 触发行为，可选 `hover` \| `focus` \| `click` \| `contextMenu`，可使用数组设置多个触发行为（Tooltip 共享默认 `hover`，Popconfirm 覆盖为 `click`，见 §6.3） | string \| string\[] | `hover`（Popconfirm 产品默认 `click`） | - | × |
| open | 用于手动控制浮层显隐 | boolean | false | 4.23.0 | × |
| zIndex | 设置 Tooltip 的 `z-index` | number | - | - | × |
| onOpenChange | 显示隐藏的回调 | (open: boolean) => void | - | 4.23.0 | × |

</embed>

### 导入方式

```js
import { Popconfirm } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `cancelButtonProps` | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - | — |
| `cancelText` | 取消按钮文字 | string | `取消` | — |
| `disabled` | 阻止点击 Popconfirm 子元素时弹出确认框 | boolean | false | — |
| `icon` | 自定义弹出气泡 Icon 图标 | ReactNode | <ExclamationCircleFilled /> | — |
| `okButtonProps` | ok 按钮 props | [ButtonProps](/components/button-cn#api) | - | — |
| `okText` | 确认按钮文字 | string | `确定` | — |
| `okType` | 确认按钮类型 | string | `primary` | — |
| `showCancel` | 是否显示取消按钮 | boolean | true | 4.18.0 |
| `title` | 确认框标题 | ReactNode \| () => ReactNode | - | — |
| `description` | 确认内容的详细描述 | ReactNode \| () => ReactNode | - | 5.1.0 |
| `onCancel` | 点击取消的回调 | function(e) | - | — |
| `onConfirm` | 点击确认的回调 | function(e) | - | — |
| `onPopupClick` | 弹出气泡点击事件 | function(e) | - | 5.5.0 |
| `align` | 请参考 [dom-align](https://github.com/yiminghe/dom-align) 进行配置 | object | - | — |
| `arrow` | 修改箭头的显示状态以及修改箭头是否指向目标元素中心 | boolean \| { pointAtCenter: boolean } | true | 5.2.0 |
| `autoAdjustOverflow` | 气泡被遮挡时自动调整位置 | boolean | true | — |
| `color` | 背景颜色 | string | - | 4.3.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - | 5.23.0 |
| `defaultOpen` | 默认是否显隐 | boolean | false | 4.23.0 |
| `destroyTooltipOnHide` | 关闭后是否销毁 dom | boolean | false | — |
| `destroyOnHidden` | 关闭后是否销毁 dom | boolean | false | 5.25.0 |
| `fresh` | 默认情况下，Tooltip 在关闭时会缓存内容。设置该属性后会始终保持更新 | boolean | false | 5.10.0 |
| `getPopupContainer` | 浮层渲染父节点，默认渲染到 body 上 | (triggerNode: HTMLElement) => HTMLElement | () => document.body | — |
| `mouseEnterDelay` | 鼠标移入后延时多少才显示 Tooltip，单位：秒 | number | 0.1 | — |
| `mouseLeaveDelay` | 鼠标移出后延时多少才隐藏 Tooltip，单位：秒 | number | 0.1 | — |
| `overlayClassName` | 卡片类名, 请使用 `classNames.root` 替换 | string | - | — |
| `overlayStyle` | 卡片样式, 请使用 `styles.root` 替换 | React.CSSProperties | - | — |
| `overlayInnerStyle` | 卡片内容区域的样式对象, 请使用 `styles.container` 替换 | React.CSSProperties | - | — |
| `placement` | 气泡框位置，可选 `top` `left` `right` `bottom` `topLeft` `topRight` `bottomLeft` `bottomRight` `leftTop` `leftBottom` `rightTop` `rightBottom` | string | `top` | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - | 5.23.0 |
| `trigger` | 触发行为，可选 `hover` \| `focus` \| `click` \| `contextMenu`（Popconfirm 产品默认 `click`，覆盖 Tooltip 共享默认 `hover`） | string \| string\[] | `hover`（共享）/`click`（产品） | — |
| `open` | 用于手动控制浮层显隐，小于 4.23.0 使用 `visible`（[为什么?](/docs/react/faq#弹层类组件为什么要统一至-open-属性)） | boolean | false | 4.23.0 |
| `zIndex` | 设置 Tooltip 的 `z-index` | number | - | — |
| `onOpenChange` | 显示隐藏的回调 | (open: boolean) => void | - | 4.23.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Popconfirm** 的验收清单：

1. **配置面**：覆盖 §6.8 P0+P1 字段（与 §6.8 打架以 §6.8 为准）；P1 必须实现且命名与官网一致。
2. **视觉态**：default / hover / active / focus / disabled / loading。
3. **尺寸态**：small / medium / large（适用者）。
4. **受控/非受控**：value+onChange 与 defaultValue。
5. **数据驱动**：options / items / columns / treeData / fileList 等。
6. **无障碍**：焦点、角色、键盘、读屏。
7. **RTL**：placement / orientation 镜像。
8. **浮层**：z-index、挂载容器、遮挡、滚动。
9. **性能**：虚拟列表、防抖、减少重绘。
10. **主题**：Token 化；支持 reduced-motion。
11. **示例矩阵**：§6.8 P0+P1 示例均需可复现（官方非 debug 一个不少）。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/popconfirm
- 中文文档：https://ant.design/components/popconfirm-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/popconfirm
- 驱动 gpui kit：`popconfirm`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Popconfirm** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/popconfirm/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Popconfirm）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 开合、遮罩/Esc、placement、确认/取消主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Popconfirm）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：点击元素，弹出气泡式的确认框。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。  
源码：`components/popconfirm/style/index.ts`（message / icon / buttons）+ 共享 Popover 面板 chrome。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 字号 | **14** | `fontSize` |
| 面板圆角 | **8** | `borderRadiusLG`（Popover 卡） |
| 面板内边距 | **12** | Popover `innerPadding` |
| 边框线宽 | **1** | `lineWidth` |
| 锚点 gap | **8** | Popover gap |
| 消息区底边距 | **8** | antd `marginXS`（本库 `TokenMarginXS`=4≈XXS，实现用 Default 常量 8） |
| 图标与正文间距 | **8** | antd `marginXS`（同上） |
| 描述顶边距 | **4** | antd `marginXXS`（回落 4） |
| 按钮区间距 | **8** | antd `marginXS`（同上） |
| OK/Cancel 按钮尺寸 | **small / 高 24** | Button `size=small` → `controlHeightSM` |
| 默认图标 | ExclamationCircleFilled 语义 | 警告色图标；可 `SetIcon`/`SetIconNode` |
| Focus ring | 触发器可见 focus ring | Pressable / Button |
| zIndex 浮层 | Popover 基线 + 组件偏移 | Portal.ZOrder；可 `SetZIndex` |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 面板底 / 边框 | `colorBgContainer` / `colorBorder` | 共享 Popover 卡 |
| 标题 / 正文 | `colorText`（标题可略强调） | description 用正文色 |
| 默认图标 | `colorWarning` | Exclamation 语义 |
| 主确认钮 | Button primary Token | `okType=primary` 默认 |
| 禁用 | 触发器 disabled 皮 | 无 hover 高亮、不打开 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**反馈**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `title` | 确认框标题 | string / Node | —（产品必填） |
| `description` | 详细描述 | string / Node | — |
| `icon` | 气泡前导图标 | string 名 / Node | 警告语义图标（≈ ExclamationCircleFilled） |
| `okText` | 确认按钮文字 | string | 桌面 en 基线 **`OK`**（i18n 用 SetOkText；中文文档写「确定」） |
| `cancelText` | 取消按钮文字 | string | 桌面 en 基线 **`Cancel`**（中文文档写「取消」） |
| `okType` | 确认按钮类型 | ButtonType | `primary` |
| `showCancel` | 是否显示取消按钮 | bool | **true** |
| `disabled` | 阻止打开 | bool | false |
| `open` / `defaultOpen` | 受控 / 非受控显隐 | bool | false |
| `placement` | 12 向 | placement | **top** |
| `trigger` | 触发 | click / hover / focus / contextMenu | **click**（Popconfirm 覆盖 Tooltip 默认 hover） |
| `arrow` | 箭头 | bool / pointAtCenter | **true** |
| `autoAdjustOverflow` | 贴边翻转/偏移 | bool | **true** |
| `onConfirm` | 确认 | func | —；非 Promise 路径默认关闭 |
| `onCancel` | 取消 | func | —；关闭 |
| `onOpenChange` | 显隐变化 | func(bool) | — |
| `onPopupClick` | 气泡内容点击 | func | — |
| `okButtonProps.loading` | 确认钮 loading | bool | false（异步 demo） |

**配置优先级（通用）：** 受控 props（`open`）> 显式非受控 `defaultOpen` > 组件默认 > ConfigProvider 全局默认（P1）。

### 6.4 交互状态机（L1）

```text
[closed] ──click trigger──► [open]   (default trigger=click；disabled 阻断)
[open]   ──OK──► onConfirm
           ├─ sync / 无 keep ──► close（非受控）或 onOpenChange(false)（受控）
           └─ async / ConfirmLoading / OnConfirmAsync pending ──► 保持 open + OK loading
[open]   ──Cancel──► onCancel ──► close / onOpenChange(false)
[open]   ──Esc / 点外──► onOpenChange(false) / close（与 Popover 一致）
[any]    disabled=true ──► 不打开；已开可强制关
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| PCF-S1 | 确认 | `onConfirm` 触发一次；默认关闭 |
| PCF-S2 | 取消 | `onCancel` + 关闭 |
| PCF-S3 | disabled | 触发不打开 |
| PCF-S4 | 受控 open | 仅 `SetOpen` 改可见；意图走 `OnOpenChange` |
| PCF-S5 | showCancel=false | 无取消钮 |
| PCF-S6 | 异步确认 pending | 保持 open 至结束；OK 可 loading（**P0**，对应 async/promise 示例） |
| PCF-S7 | 默认 trigger | **click**（非 Popover 的 hover） |
| PCF-S8 | placement 默认 | **top**；支持 12 向 |
| PCF-S9 | 条件触发 | 受控 `onOpenChange` 可拦截打开（dynamic-trigger） |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| panel/popup | 容器底 + 边框 + 圆角 LG + 内边距 12（共享 Popover） |
| message 行 | 图标（warning）+ 标题/描述列；底边距 8 |
| buttons 行 | 右对齐；Cancel + OK（small）；间距 8 |
| open/close | P0 瞬时切换；动画 P1 / reduced-motion |
| disabled 触发 | 触发器禁用皮，不打开 |
| ConfirmLoading | OK 钮 spinner（Button loading + Ticker） |

**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 气泡 `role=dialog`（小确认框，非 tooltip） |
| 命名 | 每泡名=title＋description（title 为空测试失败） |
| 键盘 | Esc 关闭；Enter 确认 / Esc 取消（焦点在泡内时） |
| 焦点环 | 触发器与 OK/Cancel 聚焦时 ring 可见；打开焦点进泡，关闭回触发器 |
| 遮罩 | 无模态遮罩；背景可点，点外关闭 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2） | **对等** | P0 L2 |
| 动画/波纹/CSS 特效 | **近似**或瞬时 | P1 |
| IME/剪贴板/滚动宿主（适用者） | **宿主** | P0 宿主 |
| 浏览器-only API | **映射**或 P1 不做 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `title` / `description` | 文案或自定义 Node |
| `icon` / 默认警告图标 | `SetIcon` / `SetIconNode`；默认可视 |
| `okText` / `cancelText` / `okType` / `showCancel` | 页脚按钮 |
| `disabled` | 不打开 |
| `open` / `defaultOpen` / `onOpenChange` | 受控与非受控 |
| `onConfirm` / `onCancel` | 确认/取消；默认确认后关闭 |
| 异步确认 | `ConfirmLoading` 与/或 `OnConfirmAsync`（async + promise 示例） |
| `placement` 12 向 + 默认 top | |
| `trigger` 默认 **click** | 可改 hover/focus/contextMenu |
| `arrow` / `autoAdjustOverflow` | 默认 true（含 shift 示例） |
| 条件触发 | 受控 `OnOpenChange` 拦截（dynamic-trigger） |
| 官方主路径示例 | 基本、国际化、位置、贴边偏移、条件触发、自定义 Icon、异步关闭、基于 Promise 的异步关闭 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | dialog 名 + Esc/焦点最低要求 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| `okButtonProps` / `cancelButtonProps` 全量透传 | P1 必做（P0 仅 loading / 类型 / 文案） |
| `onPopupClick` 精细命中 | P1 必做（可提供钩子） |
| `destroyOnHidden` / `fresh` / 延时 trigger | P1 必做 |
| 动画像素级 | P1 必做 |
| 浏览器-only API / getPopupContainer DOM | P1 必做 |
| ConfigProvider 全局 Popconfirm 默认 / locale 深度 | P1 必做 |
| debug 示例 | 不验收（仅参考） |
| 其余示例 | 自定义语义结构的样式和类, style-class.tsx, _semantic.tsx |

### 6.9 验收用例表（可测）

> 测试名建议：`TestPopconfirm_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Popconfirm 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| PCF-01 | L1 | NewPopconfirm 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| PCF-02 | L1 | 确认 | onConfirm 一次 |
| PCF-03 | L1 | 取消 | onCancel |
| PCF-04 | L1 | disabled | 不打开 |
| PCF-05 | L1 | 受控 open | 外部 |
| PCF-06 | L1 | showCancel=false | 无取消钮 |
| PCF-07 | L1 | 异步 onConfirm pending（ConfirmLoading / OnConfirmAsync） | **P0**：保持 open 至结束；OK 可 loading |
| PCF-08 | L1 | 复现官方示例「基本」（`basic.tsx`） | title+description+Yes/No；确认/取消回调 |
| PCF-09 | L1 | 复现官方示例「国际化」（`locale.tsx`） | okText/cancelText 可替换 |
| PCF-10 | L1 | 复现官方示例「位置」（`placement.tsx`） | 12 向 placement 可设 |
| PCF-11 | L1 | 复现官方示例「贴边偏移」（`shift.tsx`） | autoAdjustOverflow 默认 true；可 open |
| PCF-12 | L1 | 复现官方示例「条件触发」（`dynamic-trigger.tsx`） | 受控 OnOpenChange 可拦截打开 |
| PCF-13 | L1 | 复现官方示例「自定义 Icon 图标」（`icon.tsx`） | SetIcon / SetIconNode 生效 |
| PCF-14 | L1 | 复现官方示例「异步关闭」（`async.tsx`） | 受控 open + ConfirmLoading |
| PCF-15 | L1 | 复现官方示例「基于 Promise 的异步关闭」（`promise.tsx`） | OnConfirmAsync 保持 open 至 finish |
| PCF-16 | L2 | 读取 §6.2 关键尺寸/间距 | 消息底边距 8、按钮 small 高 24、面板 pad 12 等（±0.5px） |
| PCF-17 | L2 | 默认皮颜色 | 图标/面板走 Theme Token（含 colorWarning） |
| PCF-18 | L2 | disabled 外观（适用者） | 禁用；不打开 |
| PCF-19 | L1 | 键盘/焦点主路径（适用者） | 触发可聚焦；Esc 关闭（非受控） |
| PCF-20 | L3 | 关键态基线 | 数值指纹基线对账绿— 可后置 visualtest |
| PCF-21 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| PCF-22 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |

### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约。语义对齐 antd 6.5 Popconfirm；实现可微调私有字段名。

```text
NewPopconfirm(title string) *Popconfirm   // 默认 trigger 文案 "Delete"；trigger=click；placement=top

// 内容
SetTitle / SetTitleNode
SetDescription / SetDescriptionNode
SetIcon(name string) / SetIconNode(n) / SetShowIcon(bool)

// 页脚
SetOkText / SetCancelText
SetOkType(ButtonType)          // default primary
SetShowCancel(bool)            // default true
SetConfirmLoading(bool)        // okButtonProps.loading
OkButton() / CancelButton()    // 测试 / 高级

// 触发与浮层（多委托 Popover）
SetTriggerLabel / SetTriggerNode
SetTrigger / SetTriggerModes   // 默认 click
SetPlacement                   // 默认 top；12 向
SetArrow / SetArrowConfig
SetAutoAdjustOverflow          // default true
SetDisabled / SetOpen / SetDefaultOpen
SetOnOpenChange
SetZIndex / SetTheme / SetFace / SetAriaLabel

// 回调
SetOnConfirm(func())           // 同步：触发后关闭（非受控）或 OnOpenChange(false) 意图（受控）
SetOnConfirmAsync(func(finish func()))  // Promise 路径：OK loading，finish 后关闭
SetOnCancel(func())
SetOnPopupClick(func())        // P0 可空实现钩子

// 状态只读 / 挂树
IsOpen() bool
Node() core.Node
Popup() *AnchoredPopup
Panel() / TriggerShell()       // 测试
AttachTicker(*Tree)            // 转发 OK loading spinner
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Trigger | **click** |
| Placement | **top** |
| Arrow / AutoAdjustOverflow | true |
| ShowCancel | true |
| OkType | primary |
| OkText / CancelText | `OK` / `Cancel` |
| Icon | 警告语义（`exclamation-circle` 或等价） |
| Disabled / Open / ConfirmLoading | false |
| 受控 | 仅在 `SetOpen` 后 |

### 6.11 结构与绘制分层（实现提示）

```text
Popconfirm
  └─ Popover (trigger=click, placement=top, arrow)
       └─ AnchoredPopup / Portal
            └─ panel
                 └─ content
                      ├─ message row: icon + (title / description)
                      └─ buttons row: [Cancel?] OK(small)
```

- 组合 `ui/primitive` + 已有 `Popover` / `Button` / `Icon`；禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild` 只读 Default/字段/Token。  
- Portal 定位：触发器↔面板 gap **8**，`placement` 12 向映射 `AnchoredPopup.Placement`；`autoAdjustOverflow=true` 时传入 Viewport 做 flip/shift，`false` 清 Viewport；`pointAtCenter=true` 时边角 placement 主轴对齐触发器中心。  
- 箭头几何：`arrow=true` 默认显示，边长约 **8**（`sizePopupArrow` 量级），位于 placement 主轴侧，与面板同底色；`arrow=false` 不绘制不占位。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- ConfirmLoading / 图标 spin 走 `Tree.AddTicker`；静止注销。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Popconfirm 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/popconfirm.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Popconfirm 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
