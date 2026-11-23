# Tabs 标签页
> 来源：[Ant Design 6.5.x Tabs](https://ant.design/components/tabs)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：导航（Navigation）  
> 说明：选项卡切换组件。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/tabs_{props,theme,render,state}.go` 已闭环；真窗 `examples/kit/tabs/`（4 官方 demo + API 表 36 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..003（切换动效/editable-card 增删/overflow 折叠）。

## 1. 控件外观
### 1.1 基础形态

选项卡切换组件。

**Tabs** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 禁用 | disabled 灰态与不可点 |
| 居中 | 复现「居中」视觉与布局 |
| 图标 | icon 与文本混排 |
| 指示条 | 复现「指示条」视觉与布局 |
| 滑动 | 复现「滑动」视觉与布局 |
| 附加内容 | 复现「附加内容」视觉与布局 |
| 大小 | 不同 size 档位 |
| 位置 | placement 方位 |
| 卡片式页签 | card 风格容器 |
| 新增和关闭页签 | 复现「新增和关闭页签」视觉与布局 |
| 自定义新增页签触发器 | 自定义渲染/插槽外观 |
| 自定义页签头 | 自定义渲染/插槽外观 |
| 可拖拽标签 | 复现「可拖拽标签」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `animated`

- **说明**：是否使用动画切换 Tabs
- **类型**：boolean| { inkBar: boolean, tabPane: boolean }
- **默认值**：{ inkBar: true, tabPane: false }

#### `centered`

- **说明**：标签居中展示
- **类型**：boolean
- **默认值**：false
- **版本**：4.4.0

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `hideAdd`

- **说明**：是否隐藏加号图标，在 `type="editable-card"` 时有效
- **类型**：boolean
- **默认值**：false

#### `indicator`

- **说明**：自定义指示条的长度和对齐方式
- **类型**：{ size?: number | (origin: number) => number; align: `start` | `center` | `end`; }
- **默认值**：-
- **版本**：5.13.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `center` | 居中 |
  | `end` | 逻辑结束侧 |

#### `size`

- **说明**：大小，提供 `large` `medium` 和 `small` 三种大小
- **类型**：`large` | `medium` | `small`
- **默认值**：`medium`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `tabBarStyle`

- **说明**：tab bar 的样式对象
- **类型**：CSSProperties
- **默认值**：-

#### `tabPlacement`

- **说明**：页签位置，可选值有 `top` `end` `bottom` `start`
- **类型**：`top` | `end` | `bottom` | `start`
- **默认值**：`top`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `end` | 逻辑结束侧 |
  | `bottom` | 下方 |
  | `start` | 逻辑起始侧 |

#### `tabPosition`

- **说明**：页签位置，可选值有 `top` `right` `bottom` `left`，请使用 `tabPlacement` 替换
- **类型**：`top` | `right` | `bottom` | `left`
- **默认值**：`top`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `right` | 右侧 |
  | `bottom` | 下方 |
  | `left` | 左侧 |

#### `type`

- **说明**：页签的基本样式，可选 `line`、`card` `editable-card` 类型
- **类型**：`line` | `card` | `editable-card`
- **默认值**：`line`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `line` | 线型 |
  | `card` | 卡片型 |
  | `editable-card` | 可编辑卡片型 |

#### `closeIcon`

- **说明**：自定义关闭图标，在 `type="editable-card"` 时有效。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮
- **类型**：ReactNode
- **默认值**：-

#### `disabled`

- **说明**：禁用某一项
- **类型**：boolean
- **默认值**：false

#### `icon`

- **说明**：选项卡头部图标元素
- **类型**：ReactNode
- **默认值**：-
- **版本**：5.12.0

#### `closable`

- **说明**：是否显示选项卡的关闭按钮，在 `type="editable-card"` 时有效
- **类型**：boolean
- **默认值**：true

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

提供平级的区域将大块内容进行收纳和展现，保持界面整洁。

Ant Design 依次提供了三级选项卡，分别用于不同的场景。

- 卡片式的页签，提供可关闭的样式，常用于容器顶部。
- 既可用于容器顶部，也可用于容器内部，是最通用的 Tabs。
- [Radio.Button](/components/radio-cn/#radio-demo-radiobutton) 可作为更次级的页签来使用。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **禁用**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **居中**（`centered.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **图标**（`icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **指示条**（`custom-indicator.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **滑动**（`slide.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **附加内容**（`extra.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **卡片式页签**（`card.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **新增和关闭页签**（`editable-card.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **自定义新增页签触发器**（`custom-add-trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义页签头**（`custom-tab-bar.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **可拖拽标签**（`custom-tab-bar-node.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onChange` | 值变化 | 切换面板的回调 |
| `disabled` | 禁用 | 禁用某一项 |
| `items` | 数据化 items | 配置选项卡内容 |
| `destroyOnHidden` | 隐藏销毁 | 被隐藏时是否销毁 DOM 结构 |
| `activeKey` | 激活面板 | 当前激活 tab 面板的 key |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 禁用 | `disabled.tsx` | 否 |
| 居中 | `centered.tsx` | 否 |
| 图标 | `icon.tsx` | 否 |
| 指示条 | `custom-indicator.tsx` | 否 |
| 滑动 | `slide.tsx` | 否 |
| 附加内容 | `extra.tsx` | 否 |
| 大小 | `size.tsx` | 否 |
| 位置 | `placement.tsx` | 否 |
| 卡片式页签 | `card.tsx` | 否 |
| 新增和关闭页签 | `editable-card.tsx` | 否 |
| 卡片式页签容器 | `card-top.tsx` | 是 |
| 自定义新增页签触发器 | `custom-add-trigger.tsx` | 否 |
| 自定义页签头 | `custom-tab-bar.tsx` | 否 |
| 可拖拽标签 | `custom-tab-bar-node.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 动画 | `animated.tsx` | 是 |
| 嵌套 | `nest.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L2（导航：纯切换 + 横向滚动宿主，无浮层定位）。
- **等谁**：无上游等待；`more` 折叠菜单（Dropdown 底座）为 P1，P0 溢出只走横向滚动不等待。
- **文件归属**：`ui/kit/tabs/`。
- **组合**：页签图标复用 `kit.Icon`；`tabBarExtraContent` 左右附加内容由上层注入；`renderTabBar`/拖拽为 P1。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Tabs

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| activeKey | 当前激活 tab 面板的 key | string | - | addIcon | 自定义添加按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<PlusOutlined />` | 4.4.0 | 5.14.0 |
| animated | 是否使用动画切换 Tabs | boolean\| { inkBar: boolean, tabPane: boolean } | { inkBar: true, tabPane: false } | centered | 标签居中展示 | boolean | false | 4.4.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | defaultActiveKey | 初始化选中面板的 key，如果没有设置 activeKey | string | `第一个面板的 key` | hideAdd | 是否隐藏加号图标，在 `type="editable-card"` 时有效 | boolean | false | indicator | 自定义指示条的长度和对齐方式 | { size?: number \| (origin: number) => number; align: `start` \| `center` \| `end`; } | - | 5.13.0 | 5.13.0 |
| items | 配置选项卡内容 | [TabItemType](#tabitemtype) | [] | 4.23.0 | × |
| more | 自定义折叠菜单属性 | [MoreProps](#moreprops) | { icon: `<EllipsisOutlined />` , trigger: 'hover' } | removeIcon | 自定义删除按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<CloseOutlined />` | 5.15.0 | 5.15.0 |
| ~~popupClassName~~ | 更多菜单的 `className`, 请使用 `classNames.popup` 替换 | string | - | 4.21.0 | × |
| renderTabBar | 替换 TabBar，用于二次封装标签头 | (props: DefaultTabBarProps, DefaultTabBar: React.ComponentClass) => React.ReactElement | - | size | 大小，提供 `large` `medium` 和 `small` 三种大小 | `large` \| `medium` \| `small` | `medium` | styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | tabBarExtraContent | tab bar 上额外的元素 | ReactNode \| {left?: ReactNode, right?: ReactNode} | - | object: 4.6.0 | × |
| tabBarGutter | tabs 之间的间隙 | number | - | tabBarStyle | tab bar 的样式对象 | CSSProperties | - | tabPlacement | 页签位置，可选值有 `top` `end` `bottom` `start` | `top` \| `end` \| `bottom` \| `start` | `top` | ~~tabPosition~~ | 页签位置，可选值有 `top` `right` `bottom` `left`，请使用 `tabPlacement` 替换 | `top` \| `right` \| `bottom` \| `left` | `top` | ~~destroyInactiveTabPane~~ | 被隐藏时是否销毁 DOM 结构，使用 `destroyOnHidden` 代替 | boolean | false | destroyOnHidden | 被隐藏时是否销毁 DOM 结构 | boolean | false | 5.25.0 | × |
| type | 页签的基本样式，可选 `line`、`card` `editable-card` 类型 | `line` \| `card` \| `editable-card` | `line` | onChange | 切换面板的回调 | (activeKey: string) => void | - | onEdit | 新增和删除页签的回调，在 `type="editable-card"` 时有效 | (action === 'add' ? event : targetKey, action) => void | - | onTabClick | tab 被点击的回调 | (key: string, event: MouseEvent) => void | - | onTabScroll | tab 滚动时触发 | ({ direction: `left` \| `right` \| `top` \| `bottom` }) => void | - | 4.3.0 | × |

> 更多属性查看 [@rc-component/tabs](https://github.com/react-component/tabs#tabs)

### TabItemType

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| closeIcon | 自定义关闭图标，在 `type="editable-card"` 时有效。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮 | ReactNode | - | destroyOnHidden | 被隐藏时是否销毁 DOM 结构 | boolean | false | 5.25.0 |
| disabled | 禁用某一项 | boolean | false | key | 对应 activeKey | string | - | icon | 选项卡头部图标元素 | ReactNode | - | 5.12.0 |
| children | 选项卡内容元素 | ReactNode | - 
### MoreProps

| 参数                                         | 说明           | 类型      | 默认值 | 版本 |
| -------------------------------------------- | -------------- | --------- | ------ | ---- |
| icon                                         | 自定义折叠图标 | ReactNode | -      |      |
| [DropdownProps](/components/dropdown-cn#api) |                |           |        |      |

### 导入方式

```js
import { Tabs } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `activeKey` | 当前激活 tab 面板的 key | string | - | — |
| `addIcon` | 自定义添加按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<PlusOutlined />` | 4.4.0 |
| `animated` | 是否使用动画切换 Tabs | boolean\| { inkBar: boolean, tabPane: boolean } | { inkBar: true, tabPane: false } | — |
| `centered` | 标签居中展示 | boolean | false | 4.4.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `defaultActiveKey` | 初始化选中面板的 key，如果没有设置 activeKey | string | `第一个面板的 key` | — |
| `hideAdd` | 是否隐藏加号图标，在 `type="editable-card"` 时有效 | boolean | false | — |
| `indicator` | 自定义指示条的长度和对齐方式 | { size?: number \| (origin: number) => number; align: `start` \| `center` \| `end`; } | - | 5.13.0 |
| `items` | 配置选项卡内容 | [TabItemType](#tabitemtype) | [] | 4.23.0 |
| `more` | 自定义折叠菜单属性 | [MoreProps](#moreprops) | { icon: `<EllipsisOutlined />` , trigger: 'hover' } | 5.17.0 |
| `removeIcon` | 自定义删除按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<CloseOutlined />` | 5.15.0 |
| `popupClassName` | 更多菜单的 `className`, 请使用 `classNames.popup` 替换 | string | - | 4.21.0 |
| `renderTabBar` | 替换 TabBar，用于二次封装标签头 | (props: DefaultTabBarProps, DefaultTabBar: React.ComponentClass) => React.ReactElement | - | — |
| `size` | 大小，提供 `large` `medium` 和 `small` 三种大小 | `large` \| `medium` \| `small` | `medium` | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `tabBarExtraContent` | tab bar 上额外的元素 | ReactNode \| {left?: ReactNode, right?: ReactNode} | - | object: 4.6.0 |
| `tabBarGutter` | tabs 之间的间隙 | number | - | — |
| `tabBarStyle` | tab bar 的样式对象 | CSSProperties | - | — |
| `tabPlacement` | 页签位置，可选值有 `top` `end` `bottom` `start` | `top` \| `end` \| `bottom` \| `start` | `top` | — |
| `tabPosition` | 页签位置，可选值有 `top` `right` `bottom` `left`，请使用 `tabPlacement` 替换 | `top` \| `right` \| `bottom` \| `left` | `top` | — |
| `destroyInactiveTabPane` | 被隐藏时是否销毁 DOM 结构，使用 `destroyOnHidden` 代替 | boolean | false | — |
| `destroyOnHidden` | 被隐藏时是否销毁 DOM 结构 | boolean | false | 5.25.0 |
| `type` | 页签的基本样式，可选 `line`、`card` `editable-card` 类型 | `line` \| `card` \| `editable-card` | `line` | — |
| `onChange` | 切换面板的回调 | (activeKey: string) => void | - | — |
| `onEdit` | 新增和删除页签的回调，在 `type="editable-card"` 时有效 | (action === 'add' ? event : targetKey, action) => void | - | — |
| `onTabClick` | tab 被点击的回调 | (key: string, event: MouseEvent) => void | - | — |
| `onTabScroll` | tab 滚动时触发 | ({ direction: `left` \| `right` \| `top` \| `bottom` }) => void | - | 4.3.0 |
| `closeIcon` | 自定义关闭图标，在 `type="editable-card"` 时有效。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮 | ReactNode | - | — |
| `disabled` | 禁用某一项 | boolean | false | — |
| `forceRender` | 被隐藏时是否渲染 DOM 结构 | boolean | false | — |
| `key` | 对应 activeKey | string | - | — |
| `label` | 选项卡头部文字元素 | ReactNode | - | — |
| `icon` | 选项卡头部图标元素 | ReactNode | - | 5.12.0 |
| `children` | 选项卡内容元素 | ReactNode | - | — |
| `closable` | 是否显示选项卡的关闭按钮，在 `type="editable-card"` 时有效 | boolean | true | — |
| `[DropdownProps](/components/dropdown-cn#api)` | — | — | — | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Tabs** 的验收清单：

1. **配置面**：覆盖 API 表全部字段；冷门字段必须实现且命名兼容。
2. **视觉态**：default / hover / active / focus / disabled / loading。
3. **尺寸态**：small / medium / large（适用者）。
4. **受控/非受控**：value+onChange 与 defaultValue。
5. **数据驱动**：options / items / columns / treeData / fileList 等。
6. **无障碍**：焦点、角色、键盘、读屏。
7. **RTL**：placement / orientation 镜像。
8. **浮层**：z-index、挂载容器、遮挡、滚动。
9. **性能**：虚拟列表、防抖、减少重绘。
10. **主题**：Token 化；支持 reduced-motion。
11. **示例矩阵**：P0 按 §6.8 逐例对照表（8 例主路径），余下 P1 一次做完（位置全矩阵/card 完整页/editable 完整页/自定义触发器/页签头/拖拽；3 个 debug 仅参考不验收）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/tabs
- 中文文档：https://ant.design/components/tabs-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/tabs
- 驱动 gpui kit：`tabs`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Tabs** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/tabs/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Tabs）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 点签切换/受控/禁用/editable 增删/四方位布局/横向滚动溢出与键盘移动 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Tabs）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：选项卡切换组件。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 页签间隙 `tabBarGutter` | **32** | `horizontalItemGutter` 固定值（源码写死 32，非 token 推导，±0.5px；`tabBarGutter` 未设时回落此值） |
| 卡片高度 `cardHeight` | **40** | `controlHeightLG`（±0.5px；SM/LG 变体另见源码 `mergedCardHeightSM/LG`） |
| 控件高度 small / middle / large | **24 / 32 / 40** | `controlHeightSM` / `controlHeight` / `controlHeightLG`（±0.5px） |
| 字号 middle | **14** | `fontSize` |
| 圆角 | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` + 变体 | 强调、选中、开态 |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | status 与反馈 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer` | |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 无 hover 高亮 |
| 浮层阴影 / 遮罩 | `boxShadowSecondary` / `colorBgMask` | 适用者 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**导航**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `activeKey` | 当前激活 tab 面板的 key | string | - |
| `addIcon` | 自定义添加按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<PlusOutlined />` |
| `animated` | 是否使用动画切换 Tabs | boolean\ | { inkBar: boolean, tabPane: boolean } |
| `centered` | 标签居中展示 | boolean | false |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `defaultActiveKey` | 初始化选中面板的 key，如果没有设置 activeKey | string | `第一个面板的 key` |
| `hideAdd` | 是否隐藏加号图标，在 `type="editable-card"` 时有效 | boolean | false |
| `indicator` | 自定义指示条的长度和对齐方式 | { size?: number \ | (origin: number) => number; align: `start` \ |
| `items` | 配置选项卡内容 | [TabItemType](#tabitemtype) | [] |
| `more` | 自定义折叠菜单属性 | [MoreProps](#moreprops) | { icon: `<EllipsisOutlined />` , trigger: 'hover' } | 5.17.0 |
| `removeIcon` | 自定义删除按钮，设置 `type="editable-card"` 时有效 | ReactNode | `<CloseOutlined />` |
| `renderTabBar` | 替换 TabBar，用于二次封装标签头 | (props: DefaultTabBarProps, DefaultTa… | - |
| `size` | 大小，提供 `large` `medium` 和 `small` 三种大小 | `large` \ | `medium` \ |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> |
| `tabBarExtraContent` | tab bar 上额外的元素 | ReactNode \ | {left?: ReactNode, right?: ReactNode} |
| `tabBarGutter` | tabs 之间的间隙 | number | - |

**配置优先级：** 受控 `activeKey` > 非受控 `defaultActiveKey`（无时取首个可选项）> 组件默认（`type=line`/`size=middle`/`placement=top`/`gutter=32`）；`tabPlacement` 优先于废弃 `tabPosition`。

**位置矩阵**：`tabPlacement` 优先于废弃别名 `tabPosition`（`right→end`、`left→start`）；两者并存时一律以 `tabPlacement` 为准。

### 6.4 交互状态机（L1）

```text
mount ──► items；activeKey=默认第一或 defaultActiveKey
             ├── 点 tab ──► activeKey' + onChange + 面板切换 + ink 移动（line）
             ├── disabled tab ──► 不可选
             ├── editable-card：add ──► onEdit(add)
             ├── editable-card：点关闭 ──► onEdit(remove, key)
             ├── placement left/right/bottom ──► 布局变
             └── 键盘左右 ──► 在可选项间移动
```

\*`tabBarGutter` 未设时回落 `horizontalItemGutter=32` 固定值（±0.5px）；cardHeight 默认 40（±0.5px）。P0 溢出行为：页签超宽时横向滚动，不收进 `more` 下拉菜单（`more` 全量 P1）。

**触发条件 + 容差（可断言）：**

- 切换：点可选项 → `activeKey'=key` + `OnChange(key)` + `OnTabClick(key)` + 面板切换 + ink 平移；受控 `activeKey` 下点选只回调不改显示。
- 禁用：disabled 签不可点，无回调无切换（TAB-S3）。
- editable：add 按钮 → `OnEdit("",add)`；关按钮 → `OnEdit(key,remove)`；`hideAdd` 藏加号，`closable=false` 藏关闭。
- 溢出：页签总宽超视口 → 横向滚动条可滚出隐藏签（不断言 `more` 按钮，P0 不出）；`OnTabScroll(direction)` 在滚动时触发。
- ink：line 型 ink 宽 = active 签宽（`indicator.size` 未设时），位置 = active 签偏移 ±0.5px。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| TAB-S1 | 点第二个 tab | `onChange` 为该项 key；面板内容切换 |
| TAB-S2 | 受控 activeKey | 外部固定时点击不改变显示直至 props 变（只回调） |
| TAB-S3 | disabled tab | 点击无效，无回调 |
| TAB-S4 | `type=card` | 卡片容器高 40（±0.5px） |
| TAB-S5 | editable-card 删除 | `onEdit(key,remove)` |
| TAB-S6 | `placement=left` | 页签列在左，面板在右 |
| TAB-S7 | line 型 ink | 指示条在 active 下，宽/位 ±0.5px |
| TAB-S8 | 键盘方向 | 左右/上下在可选项间移动 active 并回调 |
| TAB-S9 | `destroyOnHidden` | 隐藏面板卸载（`ForceRender` 反之常驻） |
| TAB-S10 | size 三档 | 高 24/32/40（±0.5px） |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| line default | 签间距 32（gutter ±0.5px），字 14px `colorText`；active 签主色字 + 底 ink 条（宽/位 ±0.5px） |
| card | 卡片高 40（±0.5px）+ 边 `colorBorder` + 圆角 6；active 卡白底主色字 |
| hover/focus | 签 hover 主色字 + focus ring 可见（outset ≈1.5px） |
| disabled | `colorDisabledText`，无 hover，不可点 |
| centered | 水平签组居中（`centered=true`） |
| extra | `tabBarExtraContent` 左右附加节点与签行对齐 |
| 主题切换 | 色与间距随 Theme 更新 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 根 `tablist`；签为 `tab`，面板为 `tabpanel`（`aria-controls/labelledby` 配对） |
| 当前 | active 签 `aria-selected=true`；禁用签 `aria-disabled=true` |
| 键盘 | 方向键由 Tabs 自己消费（左右/上下在可选项间移动 active 并回调，不走全局焦点链）；Enter/Space 激活聚焦签 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 真实映射（gpui 侧落点） | 级别 |
| --- | --- | --- |
| 切换/受控/禁用/增删（§6.4 TAB-S1~S6） | **对等**：`SetActiveKey/SetDefaultActiveKey` + `OnChange/OnTabClick/OnEdit` | P0 L1 |
| 页签度量（§6.2 gutter 32/card 高 40） | **对等** | P0 L2 |
| `tabPlacement` 四方位与 `tabPosition` 别名 | **对等**：`SetPlacement`（`tabPlacement` 优先，`right→end/left→start`） | P0 L1 |
| `editable-card` 增删与 `indicator` | **对等**：`OnEdit(add/remove)` + `SetIndicator(size,align)` | P0 L1 |
| 溢出横向滚动 | **对等**：页签超宽横向滚出（`OnTabScroll`），P0 不出 `more` 下拉按钮 | P0 L1 |
| 滚动宿主 | **映射**：签行置于横向滚动宿主内，面板随宿主滚动；`tabBarExtraContent` 不随签滚动 | P0 宿主 |
| `more` 折叠菜单/溢出 Dropdown | P1 必做（`more.icon/trigger` + Dropdown 底座） | P1 |
| ink/tabPane 动画（`animated` 默认 ink 开/pane 关） | P0 瞬时或短滑动，像素级 P1；reduced-motion 下瞬时 | P0 L1/P1 |
| `renderTabBar`/可拖拽标签 | P1 必做 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `onChange` / `onTabClick` | 必须 |
| `activeKey` / `defaultActiveKey` | 受控 + 非受控 |
| `disabled` | 项级禁用 |
| `size` | small / medium / large |
| `type` | line / card / editable-card（card 样式 + editable 的 remove/add 回调） |
| `items` + `label` + `children` + `icon` | 数据驱动 |
| `centered` | 标签居中（水平） |
| `indicator` | 指示条 size/align（line） |
| `tabBarExtraContent` | left/right 附加内容 |
| `tabPlacement` / `tabPosition` | top / bottom / left / right（至少 top+left 布局正确） |
| `destroyOnHidden` | 隐藏面板卸载 |
| `hideAdd` / `onEdit` | editable-card 增删 |
| 键盘方向 | 在可选项间移动 active（§6.4 TAB-S8） |
| 官方主路径示例（P0，8 例） | 基本（`basic.tsx`）、禁用（`disabled.tsx`）、居中（`centered.tsx`）、图标（`icon.tsx`）、指示条（`custom-indicator.tsx`）、滑动（`slide.tsx` 横向滚动）、附加内容（`extra.tsx`）、大小（`size.tsx` 三档） |
| 度量 §6.2 | Token 断言（gutter 32/card 高 40±0.5，去重 gutter 单一来源） |
| a11y §6.6 | tablist/tab/tabpanel 配对；`aria-selected`；方向键消费 |
| §6.9 中 **L1/L2 且非 P1** 用例 | 测试通过（含 TAB-05/06/07 能力，不强制完整 gallery 四方位/editable 全页） |

**逐例 P0/P1 对照表**（§2.4 全量；P0+P1=§6.8 非debug 8+11 例一次做完）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本 / 禁用 / 居中 / 图标 / 指示条 / 滑动 / 附加内容 / 大小 | P0 | 切换+禁用+居中+ink+横滚+extra+三档主路径 |
| 位置（`placement.tsx`） | P1 页面（`tabPlacement` top/left 能力 P0） | 四方位整页后补 |
| 卡片式页签（`card.tsx`） | P1 页面（`type=card` 能力 P0） | 完整卡页后补 |
| 新增和关闭页签（`editable-card.tsx`） | P1 页面（增删回调能力 P0） | 完整编辑页后补 |
| 自定义新增页签触发器（`custom-add-trigger.tsx`）/ 自定义页签头（`custom-tab-bar.tsx`）/ 可拖拽标签（`custom-tab-bar-node.tsx`） | P1 | `renderTabBar`/拖拽 P1必做 |
| 自定义语义结构的样式和类（`style-class.tsx`）/ `_semantic.tsx` | P1 | semantic 深度 |
| 卡片式页签容器（`card-top.tsx`，debug）/ 动画（`animated.tsx`，debug）/ 嵌套（`nest.tsx`，debug）/ 组件 Token（`component-token.tsx`，debug） | P1 | 调试页，不验收 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做（`style-class.tsx`，见逐例表） |
| 动画像素级 ink / tabPane | P1 必做（P0 ink 可瞬时或短滑动） |
| `more` 折叠菜单 / 溢出 Dropdown | P1 P1 必做；P0+P1 溢出一律横向滚动代替下拉菜单，不出 `more` 按钮 |
| `renderTabBar` / 可拖拽标签 | P1 必做（3 个自定义页，见逐例表） |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考；4 个 debug，见逐例表） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestTabs_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Tabs 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| TAB-01 | L1 | NewTabs 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| TAB-02 | L1 | 点第二个 tab | `onChange` 为该项 key；面板内容切换 |
| TAB-03 | L1 | 受控 activeKey | 外部固定时点击不改变显示直至 props 变 |
| TAB-04 | L1 | disabled tab | 点击无效 |
| TAB-05 | L1 | `type=card` | 卡片高 40（±0.5px），active 卡白底主色字 |
| TAB-06 | L1 | editable-card 点关闭 | `OnEdit(key,remove)`；`hideAdd` 时无加号 |
| TAB-07 | L1 | `placement=left` | 签列在左面板在右，布局可断言 |
| TAB-08 | L1 | line 型 ink | 宽/位 = active 签宽/偏 ±0.5px；`indicator.align` 可配 |
| TAB-09 | L1 | 键盘方向 | 左右/上下跳可选项并回调，不走全局焦点链 |
| TAB-10 | L1 | `destroyOnHidden=true` 切签 | 隐藏面板卸载；`forceRender` 反之常驻 |
| TAB-11 | L1 | size 三档 | 高 24/32/40（±0.5px） |
| TAB-12 | L1 | 复现官方示例「基本」（`basic.tsx`） | 三签可点切，OnChange key 正确，面板同步 |
| TAB-13 | L1 | 复现官方示例「禁用」（`disabled.tsx`） | disabled 签不可点无回调，禁用色 |
| TAB-14 | L1 | 复现官方示例「居中」（`centered.tsx`） | `centered=true` 签组水平居中 |
| TAB-15 | L1 | 复现官方示例「图标」（`icon.tsx`） | icon+label 混排可点切 |
| TAB-16 | L1 | 复现官方示例「指示条」（`custom-indicator.tsx`） | `indicator.size/align` 生效，ink 宽/位可断言 |
| TAB-17 | L1 | 复现官方示例「滑动」（`slide.tsx`） | 超宽横向滚动可滚出隐藏签并调 OnTabScroll；不出 `more` 按钮 |
| TAB-18 | L1 | 复现官方示例「附加内容」（`extra.tsx`） | 左右 extra 节点与签行对齐，不随签滚动 |
| TAB-19 | L1 | 复现官方示例「大小」（`size.tsx`） | 三档高 24/32/40（±0.5px）同屏可建 |
| TAB-20 | L2 | 读取 §6.2 关键尺寸/间距 | gutter 32/card 高 40/高 24-32-40（±0.5px） |
| TAB-21 | L2 | 默认皮颜色 | active 主色字+ink，禁用 `colorDisabledText`；无硬编码 |
| TAB-22 | L2 | disabled 外观 | 禁用色无 hover；点击无回调 |
| TAB-23 | L1 | 键盘/焦点主路径 | 签 Tab 聚焦 ring 可见；方向键移动 active；Enter/Space 激活 |
| TAB-24 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| TAB-25 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| TAB-26 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
type TabItem struct {
  Key, Label string
  Children   core.Node   // 面板内容（antd children）
  Icon       string      // 图标名；或 IconNode
  IconNode   core.Node
  Disabled   bool
  Closable   *bool       // nil → editable-card 默认 true
  ForceRender bool
  // kit 扩展（catalog 左轨）：Divider / 灰标题用 Disabled+无 Children
  Divider bool
}

NewTabs(items ...TabItem) *Tabs

// items / 面板
SetItems([]TabItem)
SetContent(key string, n core.Node)   // 写 items[i].Children 或侧表
// 激活
SetActiveKey(key)                     // 受控
SetDefaultActiveKey(key)              // 非受控初始
ActiveKey() string
// 形态
SetType(line|card|editable-card)
SetSize(small|middle|large)
SetPlacement(top|bottom|left|right)   // tabPlacement；兼容 SetPosition
SetCentered(bool)
SetIndicator(size, align)             // line ink
SetTabBarGutter(px)                   // 0 → horizontalItemGutter=32
SetTabBarExtraContent(left, right core.Node)
SetHideAdd(bool)
SetDestroyOnHidden(bool)
// 回调
SetOnChange(func(key string))
SetOnEdit(func(targetKey, action string)) // action: add|remove
SetOnTabClick(func(key string))
// 主题 / a11y / 挂树
SetTheme / SetFace / SetAriaLabel
AttachTicker(*Tree)                   // ink 滑动（可选）
HandleKey(*KeyEvent) bool
Node() core.Node
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Type | line |
| Size | middle（medium） |
| Placement | top |
| Centered / HideAdd / DestroyOnHidden | false |
| ActiveKey | 第一个可选项 key；或 `defaultActiveKey` |
| TabBarGutter | 32（水平 line；`horizontalItemGutter`） |
| Ink animated | true（可关；reduced-motion 下瞬时） |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Tabs（role=tablist；placement top/bottom/left/right 四方位）
  ├─ Bar（横向滚动宿主：签 Flex 行 + gutter 32；超宽横滚，不出 more）
  │    ├─ tab Pressable（icon + label + closable×；active 主色+ink）
  │    ├─ ink（line 型：宽/位跟 active，±0.5px）
  │    ├─ addBtn?（editable-card；hideAdd 藏）
  │    └─ extraLeft/extraRight（不随签滚动）
  └─ Panel（tabpanel；destroyOnHidden 卸载 / forceRender 常驻）
```

- 组合 `ui/primitive` + `ui/core` + `kit.Icon`，禁止第二套事件/帧循环。
- 无浮层（`more` P1 才经 Dropdown）；`rebuild()` 只读 Default/字段/Token；ink 位 Layout 后同步。
- 命中区域与布局盒一致（`hit == layout == paint`）。
- ink/面板动画跟随 Host Tick；`animated{inkBar:true,tabPane:false}`，reduced-motion 下瞬时。

### 6.12 完成定义（DoD）

同时满足即可宣布 **Tabs 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/tabs.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Tabs 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
