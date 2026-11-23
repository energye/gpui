# Tree 树形控件
> 来源：[Ant Design 6.5.x Tree](https://ant.design/components/tree)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：多层次的结构列表。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/tree_{props,theme,render,state}.go` 已闭环；真窗 `examples/kit/tree/`（4 官方 demo + API 表 51 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..004（拖拽/虚拟滚动/异步/classNames/动效）。

## 1. 控件外观
### 1.1 基础形态

多层次的结构列表。

**Tree** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 受控操作示例 | 复现「受控操作示例」视觉与布局 |
| 拖动示例 | 复现「拖动示例」视觉与布局 |
| 异步数据加载 | loading 指示与防重复 |
| 可搜索 | 带搜索框外观 |
| 连接线 | 复现「连接线」视觉与布局 |
| 自定义图标 | icon 与文本混排 |
| 目录 | 复现「目录」视觉与布局 |
| 自定义展开/折叠图标 | icon 与文本混排 |
| 虚拟滚动 | 复现「虚拟滚动」视觉与布局 |
| 占据整行 | 复现「占据整行」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `blockNode`

- **说明**：是否节点占据一行
- **类型**：boolean
- **默认值**：false

#### `checkStrictly`

- **说明**：checkable 状态下节点选择完全受控（父子节点选中状态不再关联）
- **类型**：boolean
- **默认值**：false

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `disabled`

- **说明**：将树禁用
- **类型**：boolean
- **默认值**：false

#### `draggable`

- **说明**：设置节点可拖拽，可以通过 `icon: false` 关闭拖拽提示图标
- **类型**：boolean | ((node: DataNode) => boolean) | { icon?: React.ReactNode | false, nodeDraggable?: (node: DataNode) => boolean }
- **默认值**：false
- **版本**：`config`: 4.17.0

#### `height`

- **说明**：设置虚拟滚动容器高度，设置后内部节点不再支持横向滚动
- **类型**：number
- **默认值**：-

#### `icon`

- **说明**：在标题之前插入自定义图标。需要设置 `showIcon` 为 true
- **类型**：ReactNode | (props) => ReactNode
- **默认值**：-

#### `loadData`

- **说明**：异步加载数据
- **类型**：function(node)
- **默认值**：-

#### `loadedKeys`

- **说明**：（受控）已经加载的节点，需要配合 `loadData` 使用
- **类型**：string\[]
- **默认值**：\[]
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `loadData` | 官方取值 `loadData` |

#### `rootStyle`

- **说明**：Tree 最外层样式，请使用 `styles.root` 替代
- **类型**：CSSProperties
- **默认值**：-
- **版本**：4.20.0

#### `showIcon`

- **说明**：控制是否展示 `icon` 节点，没有默认样式
- **类型**：boolean
- **默认值**：false
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `icon` | 官方取值 `icon` |

#### `showLine`

- **说明**：是否展示连接线
- **类型**：boolean | { showLeafIcon: ReactNode | ((props: AntTreeNodeProps) => ReactNode) }
- **默认值**：false

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `switcherIcon`

- **说明**：自定义树节点的展开/折叠图标（`showLine` 下不会自动 rotate）
- **类型**：ReactNode | ((props: AntTreeNodeProps) => ReactNode)
- **默认值**：-
- **版本**：renderProps: 4.20.0

#### `switcherLoadingIcon`

- **说明**：自定义树节点的加载图标
- **类型**：ReactNode
- **默认值**：-
- **版本**：5.20.0

#### `onLoad`

- **说明**：节点加载完毕时触发
- **类型**：function(loadedKeys, {event, node})
- **默认值**：-

#### `title`

- **说明**：标题
- **类型**：ReactNode
- **默认值**：`---`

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

文件夹、组织架构、生物分类、国家地区等等，世间万物的大多数结构都是树形结构。使用 `树控件` 可以完整展现其中的层级关系，并具有展开收起选择等交互功能。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **受控操作示例**（`basic-controlled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **拖动示例**（`draggable.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **异步数据加载**（`dynamic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **可搜索**（`search.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **连接线**（`line.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **自定义图标**（`customized-icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **目录**（`directory.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **自定义展开/折叠图标**（`switcher-icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **虚拟滚动**（`virtual-scroll.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **占据整行**（`block-node.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onSelect` | 选中 | 点击树节点触发 |
| `disabled` | 禁用 | 将树禁用 |
| `treeData` | 树数据 | treeNodes 数据，如果设置则不需要手动构造 TreeNode 节点（key 在整个树范围内唯一） |
| `loadData` | 异步加载 | 异步加载数据 |
| `virtual` | 虚拟滚动 | 设置 false 时关闭虚拟滚动 |
| `selectedKeys` | 选中 keys | （受控）设置选中的树节点，多选需设置 `multiple` 为 true |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 受控操作示例 | `basic-controlled.tsx` | 否 |
| 拖动示例 | `draggable.tsx` | 否 |
| 异步数据加载 | `dynamic.tsx` | 否 |
| 可搜索 | `search.tsx` | 否 |
| 连接线 | `line.tsx` | 否 |
| 自定义图标 | `customized-icon.tsx` | 否 |
| 目录 | `directory.tsx` | 否 |
| 目录 Debug | `directory-debug.tsx` | 是 |
| 自定义展开/折叠图标 | `switcher-icon.tsx` | 否 |
| 虚拟滚动 | `virtual-scroll.tsx` | 否 |
| Drag Debug | `drag-debug.tsx` | 是 |
| 大数据 | `big-data.tsx` | 是 |
| 占据整行 | `block-node.tsx` | 否 |
| 组件 Token | `component-token.tsx` | 是 |
| 多行 | `multiple-line.tsx` | 是 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 连接线调试 | `line-debug.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法

### Tree 方法

| 名称 | 说明 |
| --- | --- |
| scrollTo({ key: string \| number; align?: 'top' \| 'bottom' \| 'auto'; offset?: number }) | 虚拟滚动下，滚动到指定 key 条目 |

### 2.6 FAQ

## FAQ

### defaultExpandAll 在异步加载数据时为何不生效？ {#faq-default-expand-all}

`default` 前缀属性只有在初始化时生效，因而异步加载数据时 `defaultExpandAll` 已经执行完成。你可以通过受控 `expandedKeys` 或者在数据加载完成后渲染 Tree 来实现全部展开。

### 虚拟滚动的限制 {#faq-virtual-scroll-limitation}

虚拟滚动通过在仅渲染可视区域的元素来提升渲染性能。但是同时由于不会渲染所有节点，所以无法自动拓转横向宽度（比如超长 `title` 的横向滚动条）。

### `disabled` 节点在树中的关系是什么？ {#faq-disabled-node}

Tree 通过传导方式进行数据变更。无论是展开还是勾选，它都会从变更的节点开始向上、向下传导变化，直到遍历的当前节点是 `disabled` 时停止。因而如果控制的节点本身为 `disabled` 时，那么它只会修改本身而不会影响其他节点。举例来说，一个父节点包含 3 个子节点，其中一个为 `disabled` 状态。那么勾选父节点，只会影响其余两个子节点变成勾选状态。勾选两个子节点后，无论 `disabled` 节点什么状态，父节点都会变成勾选状态。

这种传导终止的方式是为了防止通过勾选子节点使得 `disabled` 父节点变成勾选状态，而用户无法直接勾选 `disabled` 父节点更改其状态导致的交互矛盾。如果你有着自己的传导需求，可以通过 `checkStrictly` 自定义勾选逻辑。

### 2.7 组合关系

- **依赖等级**：L3（数据树件；拖拽/勾选/异步/node 复用 Checkbox 与搜索；与 `tree-select` 联动，先做本件再做 `tree-select`）。
- **等谁**：等 Checkbox（`checkable` 勾选语义）、Spin（`loadData` loading）、Input.Search（`search.tsx` 外部搜索组合）就绪。
- **文件归属**：`ui/kit/tree/`。
- **组合**：Form 内作树数据录入；Table `childrenColumnName` 树形结构同语义；`fieldNames` 映射外部字段。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Tree props

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| allowDrop | 是否允许拖拽时放置在该节点 | ({ dropNode, dropPosition }) => boolean | - | autoExpandParent | 是否自动展开父节点 | boolean | false | blockNode | 是否节点占据一行 | boolean | false | checkable | 节点前添加 Checkbox 复选框 | boolean | false | checkedKeys | （受控）选中复选框的树节点（注意：父子节点有关联，如果传入父节点 key，则子节点自动选中；相应当子节点 key 都传入，父节点也自动选中。当设置 `checkable` 和 `checkStrictly`，它是一个有`checked`和`halfChecked`属性的对象，并且父子节点的选中与否不再关联 | string\[] \| {checked: string\[], halfChecked: string\[]} | \[] | checkStrictly | checkable 状态下节点选择完全受控（父子节点选中状态不再关联） | boolean | false | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | defaultCheckedKeys | 默认选中复选框的树节点 | string\[] | \[] | defaultExpandAll | 默认展开所有树节点 | boolean | false | defaultExpandedKeys | 默认展开指定的树节点 | string\[] | \[] | defaultExpandParent | 默认展开父节点 | boolean | true | defaultSelectedKeys | 默认选中的树节点 | string\[] | \[] | disabled | 将树禁用 | boolean | false | draggable | 设置节点可拖拽，可以通过 `icon: false` 关闭拖拽提示图标 | boolean \| ((node: DataNode) => boolean) \| { icon?: React.ReactNode \| false, nodeDraggable?: (node: DataNode) => boolean } | false | `config`: 4.17.0 | × |
| expandedKeys | （受控）展开指定的树节点 | string\[] | \[] | fieldNames | 自定义节点 title、key、children 的字段 | object | { title: `title`, key: `key`, children: `children` } | 4.17.0 | × |
| filterTreeNode | 按需筛选树节点（高亮），返回 true | function(node) | - | height | 设置虚拟滚动容器高度，设置后内部节点不再支持横向滚动 | number | - | icon | 在标题之前插入自定义图标。需要设置 `showIcon` 为 true | ReactNode \| (props) => ReactNode | - | loadData | 异步加载数据 | function(node) | - | loadedKeys | （受控）已经加载的节点，需要配合 `loadData` 使用 | string\[] | \[] | motion | 自定义树的动画配置 | CSSMotionProps | - | multiple | 支持点选多个节点（节点本身） | boolean | false | ~~rootStyle~~ | Tree 最外层样式，请使用 `styles.root` 替代 | CSSProperties | - | 4.20.0 | × |
| selectable | 是否可选中 | boolean | true | selectedKeys | （受控）设置选中的树节点，多选需设置 `multiple` 为 true | string\[] | - | showIcon | 控制是否展示 `icon` 节点，没有默认样式 | boolean | false | showLine | 是否展示连接线 | boolean \| { showLeafIcon: ReactNode \| ((props: AntTreeNodeProps) => ReactNode) } | false | styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | switcherIcon | 自定义树节点的展开/折叠图标（`showLine` 下不会自动 rotate） | ReactNode \| ((props: AntTreeNodeProps) => ReactNode) | - | renderProps: 4.20.0 | × |
| switcherLoadingIcon | 自定义树节点的加载图标 | ReactNode | - | 5.20.0 | × |
| titleRender | 自定义渲染节点 | (nodeData) => ReactNode | - | 4.5.0 | × |
| treeData | treeNodes 数据，如果设置则不需要手动构造 TreeNode 节点（key 在整个树范围内唯一） | array&lt;{key, title, children, \[disabled, selectable]}> | - | virtual | 设置 false 时关闭虚拟滚动 | boolean | true | 4.1.0 | × |
| onCheck | 点击复选框触发 | function(checkedKeys, e:{checked: boolean, checkedNodes, node, event, halfCheckedKeys}) | - | onDoubleClick | 双击树节点触发 | function(event, node) | - | onDragEnd | dragend 触发时调用 | function({event, node}) | - | onDragEnter | dragenter 触发时调用 | function({event, node, expandedKeys}) | - | onDragLeave | dragleave 触发时调用 | function({event, node}) | - | onDragOver | dragover 触发时调用 | function({event, node}) | - | onDragStart | 开始拖拽时调用 | function({event, node}) | - | onDrop | drop 触发时调用 | function({event, node, dragNode, dragNodesKeys}) | - | onExpand | 展开/收起节点时触发 | function(expandedKeys, {expanded: boolean, node}) | - | onLoad | 节点加载完毕时触发 | function(loadedKeys, {event, node}) | - | onRightClick | 响应右键点击 | function({event, node}) | - | onSelect | 点击树节点触发 | function(selectedKeys, e:{selected: boolean, selectedNodes, node, event}) | - 
### TreeNode props

| 参数 | 说明 | 类型 | 默认值 | checkable | 当树为 checkable 时，设置独立节点是否展示 Checkbox | boolean | - | disabled | 禁掉响应 | boolean | false | isLeaf | 设置为叶子节点 (设置了 `loadData` 时有效)。为 `false` 时会强制将其作为父节点 | boolean | - | selectable | 设置节点是否可被选中 | boolean | true 
### DirectoryTree props

| 参数 | 说明 | 类型 | 默认值 |
| --- | --- | --- | --- |
| expandAction | 目录展开逻辑，可选：false \| `click` \| `doubleClick` | string \| boolean | `click` |

### 导入方式

```js
import { Tree } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowDrop` | 是否允许拖拽时放置在该节点 | ({ dropNode, dropPosition }) => boolean | - | — |
| `autoExpandParent` | 是否自动展开父节点 | boolean | false | — |
| `blockNode` | 是否节点占据一行 | boolean | false | — |
| `checkable` | 节点前添加 Checkbox 复选框 | boolean | false | — |
| `checkedKeys` | （受控）选中复选框的树节点（注意：父子节点有关联，如果传入父节点 key，则子节点自动选中；相应当子节点 key 都传入，父节点也自动选中。当设置 `checkable` 和 `checkStrictly`，它是一个有`checked`和`halfChecked`属性的对象，并且父子节点的选中与否不再关联 | string\[] \| {checked: string\[], halfChecked: string\[]} | \[] | — |
| `checkStrictly` | checkable 状态下节点选择完全受控（父子节点选中状态不再关联） | boolean | false | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `defaultCheckedKeys` | 默认选中复选框的树节点 | string\[] | \[] | — |
| `defaultExpandAll` | 默认展开所有树节点 | boolean | false | — |
| `defaultExpandedKeys` | 默认展开指定的树节点 | string\[] | \[] | — |
| `defaultExpandParent` | 默认展开父节点 | boolean | true | — |
| `defaultSelectedKeys` | 默认选中的树节点 | string\[] | \[] | — |
| `disabled` | 将树禁用 | boolean | false | — |
| `draggable` | 设置节点可拖拽，可以通过 `icon: false` 关闭拖拽提示图标 | boolean \| ((node: DataNode) => boolean) \| { icon?: React.ReactNode \| false, nodeDraggable?: (node: DataNode) => boolean } | false | `config`: 4.17.0 |
| `expandedKeys` | （受控）展开指定的树节点 | string\[] | \[] | — |
| `fieldNames` | 自定义节点 title、key、children 的字段 | object | { title: `title`, key: `key`, children: `children` } | 4.17.0 |
| `filterTreeNode` | 按需筛选树节点（高亮），返回 true | function(node) | - | — |
| `height` | 设置虚拟滚动容器高度，设置后内部节点不再支持横向滚动 | number | - | — |
| `icon` | 在标题之前插入自定义图标。需要设置 `showIcon` 为 true | ReactNode \| (props) => ReactNode | - | — |
| `loadData` | 异步加载数据 | function(node) | - | — |
| `loadedKeys` | （受控）已经加载的节点，需要配合 `loadData` 使用 | string\[] | \[] | — |
| `motion` | 自定义树的动画配置 | CSSMotionProps | - | — |
| `multiple` | 支持点选多个节点（节点本身） | boolean | false | — |
| `rootStyle` | Tree 最外层样式，请使用 `styles.root` 替代 | CSSProperties | - | 4.20.0 |
| `selectable` | 是否可选中 | boolean | true | — |
| `selectedKeys` | （受控）设置选中的树节点，多选需设置 `multiple` 为 true | string\[] | - | — |
| `showIcon` | 控制是否展示 `icon` 节点，没有默认样式 | boolean | false | — |
| `showLine` | 是否展示连接线 | boolean \| { showLeafIcon: ReactNode \| ((props: AntTreeNodeProps) => ReactNode) } | false | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `switcherIcon` | 自定义树节点的展开/折叠图标（`showLine` 下不会自动 rotate） | ReactNode \| ((props: AntTreeNodeProps) => ReactNode) | - | renderProps: 4.20.0 |
| `switcherLoadingIcon` | 自定义树节点的加载图标 | ReactNode | - | 5.20.0 |
| `titleRender` | 自定义渲染节点 | (nodeData) => ReactNode | - | 4.5.0 |
| `treeData` | treeNodes 数据，如果设置则不需要手动构造 TreeNode 节点（key 在整个树范围内唯一） | array<{key, title, children, \[disabled, selectable]}> | - | — |
| `virtual` | 设置 false 时关闭虚拟滚动 | boolean | true | 4.1.0 |
| `onCheck` | 点击复选框触发 | function(checkedKeys, e:{checked: boolean, checkedNodes, node, event, halfCheckedKeys}) | - | — |
| `onDoubleClick` | 双击树节点触发 | function(event, node) | - | — |
| `onDragEnd` | dragend 触发时调用 | function({event, node}) | - | — |
| `onDragEnter` | dragenter 触发时调用 | function({event, node, expandedKeys}) | - | — |
| `onDragLeave` | dragleave 触发时调用 | function({event, node}) | - | — |
| `onDragOver` | dragover 触发时调用 | function({event, node}) | - | — |
| `onDragStart` | 开始拖拽时调用 | function({event, node}) | - | — |
| `onDrop` | drop 触发时调用 | function({event, node, dragNode, dragNodesKeys}) | - | — |
| `onExpand` | 展开/收起节点时触发 | function(expandedKeys, {expanded: boolean, node}) | - | — |
| `onLoad` | 节点加载完毕时触发 | function(loadedKeys, {event, node}) | - | — |
| `onRightClick` | 响应右键点击 | function({event, node}) | - | — |
| `onSelect` | 点击树节点触发 | function(selectedKeys, e:{selected: boolean, selectedNodes, node, event}) | - | — |
| `disableCheckbox` | 禁掉 checkbox | boolean | false | — |
| `isLeaf` | 设置为叶子节点 (设置了 `loadData` 时有效)。为 `false` 时会强制将其作为父节点 | boolean | - | — |
| `key` | 被树的 (default)ExpandedKeys / (default)CheckedKeys / (default)SelectedKeys 属性所用。注意：整个树范围内的所有节点的 key 值不能重复！ | string | (内部计算出的节点位置) | — |
| `title` | 标题 | ReactNode | `---` | — |
| `expandAction` | 目录展开逻辑，可选：false \| `click` \| `doubleClick` | string \| boolean | `click` | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Tree** 的验收清单（与 §6.8 打架以 §6.8 为准）：

1. **配置面**：覆盖 §6.8 P0+P1 字段（treeData/展开/选中/勾选/loadData/showLine/showIcon/draggable/blockNode/directory/searchValue）；P1 必须实现且命名与官网一致。
2. **视觉态**：行 hover/选中/dir 选中底/showLine 连接线/loading 节点（§6.4 TRE-S1–S11，§6.2 行高 24/缩进 24/内边 4/连接线）。
3. **展开/选中/勾选/拖拽**：expandedKeys 受控优先 + `defaultExpandAll/Parent/autoExpandParent`；selectedKeys（`multiple`）；checkedKeys 父子联动（`checkStrictly=false`）与半选；`Drop` 重排（`allowDrop` 细粒度 P1）。
4. **受控/非受控**：expanded/selected/checked 受控优先，未 Controlled 走 default* 或交互写入（§6.10）。
5. **数据驱动**：treeData（`key/title/children/disabled/selectable`）+ `NotifyTreeDataChanged`。
6. **无障碍**：tree/treeitem 角色、展开/选中/半选态、键盘（§6.6）。
7. **RTL**：缩进方向镜像。
8. **浮层**：无自带浮层；`height` 虚拟滚动容器（P1 像素级）。
9. **性能**：大数据 `height` 虚拟只挂载可视窗（P1）；`searchValue` 高亮不过滤结构。
10. **主题**：Token 化（§6.2）；支持 reduced-motion（展开瞬时）。
11. **示例矩阵**：官方非 debug **12** 个：P0 **8**（§6.8 主路径）+ P1 **4**（见 §6.8 逐例表）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/tree
- 中文文档：https://ant.design/components/tree-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/tree
- 驱动 gpui kit：`tree`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Tree** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/tree/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Tree）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 数据渲染与选择/展开/分页/加载主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Tree）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：多层次的结构列表。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 节点标题行高 `titleHeight` | **24** | `controlHeightSM`（`prepareComponentToken`） |
| switcher 宽高 `switcherSize` | **24** | = titleHeight |
| 缩进 `indentSize` | **24** | = titleHeight |
| 节点块内边距 `treeNodePadding` | **4** | `paddingXS / 2` |
| 字号 middle | **14** | `fontSize` |
| 圆角 | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |
| showLine 叶线/连接线 | `colorBorder` 1px 线（`lineWidth`） | `line.tsx` 连接线；`{showLeafIcon}` 自定义叶图标（P0 布尔可见，复杂渲染 P1） |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` + 变体 | 强调、目录选中底 |
| 节点 hover 底 | `controlItemBgHover` / `colorBgTextHover` | 行 hover |
| 节点选中底 / 字 | `controlItemBgActive` / `colorPrimaryBg` · `colorText` | 普通 Tree 选中 |
| 目录选中底 / 字 | `colorPrimary` · `colorTextLightSolid` | DirectoryTree |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | title / switcher |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer` | showLine 连接线走 `colorBorder` |
| 禁用 | `colorTextDisabled` / 无 hover 高亮 | 整树或节点 disabled |
| 搜索高亮 | `colorError` 或强调色 | SearchValue 命中片段 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `treeData` | 树数据（key 全局唯一） | `[]TreeNode` | `[]` |
| `title` | 节点标题（treeData 字段） | string | — |
| `icon` | 节点前图标名（需 `showIcon`） | string | — |
| `disabled` | 整树禁用 | boolean | false |
| `checkable` | 节点前 Checkbox | boolean | false |
| `checkedKeys` / `defaultCheckedKeys` | 勾选（受控/非受控） | `[]string` | `[]` |
| `checkStrictly` | 勾选父子不联动 | boolean | false |
| `selectedKeys` / `defaultSelectedKeys` | 选中 | `[]string` | `[]` |
| `multiple` | 多选 selectedKeys | boolean | false |
| `expandedKeys` / `defaultExpandedKeys` | 展开 | `[]string` | `[]` |
| `defaultExpandAll` | 默认展开全部 | boolean | false |
| `defaultExpandParent` | 默认展开选中/勾选节点的父 | boolean | true |
| `autoExpandParent` | 自动展开父（搜索场景） | boolean | false |
| `blockNode` | 节点占满一行 | boolean | false |
| `showLine` | 连接线 | boolean | false |
| `showIcon` | 展示节点 icon | boolean | false |
| `switcherIcon` | 全局展开/折叠图标名 | string | chevron |
| `loadData` | 异步加载子节点 | `func(TreeNode)` | — |
| `loadedKeys` | 已加载 key（配合 loadData） | `[]string` | `[]` |
| `draggable` | 节点可拖拽 | boolean | false |
| `directory` | DirectoryTree 模式（选中主色底） | boolean | false |
| `searchValue` | 标题高亮片段（外部搜索组合） | string | `""` |
| `fieldNames` | 自定义 title/key/children 字段 | object | `{title,key,children}` |

**配置优先级（通用）：** 受控 props（`expandedKeys`/`selectedKeys`/`checkedKeys`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
treeData 渲染
  expand switcher ──► expandedKeys + onExpand
  select title ──► selectedKeys + onSelect
  check（checkable）──► checkedKeys + onCheck
  loadData 展开叶 ──► 异步 children
  disabled node ──► 不可选/勾
```

\*行高约 24。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| TRE-S1 | 展开节点 | 子可见；onExpand |
| TRE-S2 | 选中 | selectedKeys |
| TRE-S3 | checkable 勾选 | checkedKeys |
| TRE-S4 | 父子联动（默认，非 strictly） | 勾父影响子 |
| TRE-S5 | disabled 传导终止 | 展开/勾选自变更节点上下传导，遇 `disabled` 停止；`disabled` 本身只改本身（例：父带 3 子其一 disabled，勾父仅另两子生效） |
| TRE-S6 | loadData | 异步出现子节点 |
| TRE-S7 | 受控 expandedKeys | 外部优先 |
| TRE-S8 | showLine | 连接线可见 |
| TRE-S9 | multiple 选 | 多 selected |
| TRE-S10 | 搜索（若接） | 过滤 |
| TRE-S11 | 拖拽落点 `DropInfo` | `DragKey` 被拖节点；`DropKey` 目标节点；`DropToGap` 是否落缝隙（false=节点内）；`DropPosition` -1 前/0 内/1 后 |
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
| 角色 | 根 `role=tree`，节点 `role=treeitem`；勾选框为节点内 checkbox（`aria-checked` 含半选 mixed） |
| 命名 | 节点名=title（`SearchValue` 高亮片段仍读全标题）；图标/连接线纯装饰不命名 |
| 键盘 | ↑↓移节点，→展开/←折叠（有子），Enter 选中，Space 勾选（checkable）；disabled 节点可聚焦但不激活 |
| 焦点环 | 焦点节点整行 ring 可见（outset≈1.5px）；blockNode 下 ring 占整行宽 |
| 展开/选中 | 展开 `aria-expanded`，层级 `aria-level`，选中 `aria-selected`；异步 loading 节点朗读“加载中” |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 展开/选中/勾选/拖拽/异步/目录/搜索主路径（§6.1 L1） | **对等** | P0 L1 |
| 行高/缩进/内边/连接线度量与色 Token（§6.2） | **对等** | P0 L2 |
| 展开/勾选入场 | **瞬时**（尊重 reduced-motion） | P0 瞬时 / P1 像素 |
| `height` 虚拟滚动容器 | **写实**：定高行+可视窗挂载，长标题横滚行为与浏览器有差须 Notes 注明 | P1 |
| `fieldNames` 自定义字段 | **映射**外部 title/key/children | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `treeData` / `title` / `key` / `children` | 数据驱动渲染 |
| `disabled`（整树 + 节点） | 不可选/勾/拖 |
| `expandedKeys` / `defaultExpandedKeys` / `defaultExpandAll` / `defaultExpandParent` / `autoExpandParent` / `onExpand` | 展开主路径；受控优先 |
| `selectedKeys` / `defaultSelectedKeys` / `multiple` / `onSelect` | 选中主路径 |
| `checkable` / `checkedKeys` / `defaultCheckedKeys` / `checkStrictly` / `onCheck` | 勾选 + 默认父子联动 |
| `loadData` / `loadedKeys` / 节点 `Loading` + Ticker | 异步子节点 |
| `showLine` | 连接线可见 |
| `showIcon` / 节点 `icon` / `switcherIcon` | 自定义图标 |
| `draggable` / `onDrop` | 拖拽重排主路径（`allowDrop` 细粒度 P1） |
| `blockNode` | 节点占满行（拖拽示例配套） |
| DirectoryTree（`directory`） | 目录选中主色底 + multiple |
| `searchValue` 高亮 | 外部 Search 组合（可搜索示例） |
| 官方主路径示例 | 基本、受控、拖动、异步、可搜索、连接线、自定义图标、目录 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | `role=tree` / `treeitem` + 展开/选中态；焦点 ring |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| 其余示例（P1，逐例去向） | 自定义展开/折叠图标完整页（`switcher-icon.tsx`，节点级复杂渲染）、虚拟滚动（`virtual-scroll.tsx`，`height` 虚拟容器）、占据整行独立页（`block-node.tsx`，`blockNode` 整行环）、自定义语义结构的样式和类（`style-class.tsx`，semantic 深度） |
| 动画像素级 / `height` 虚拟滚动像素级 | P1 必做 |
| `allowDrop` 细粒度 / 拖拽 icon 关闭 / dropPosition 全矩阵 | P1 必做 |
| `fieldNames` 自定义字段 / `treeDataSimpleMode` | P1 必做 |
| 自定义 switcherIcon 节点级复杂渲染 / 多行 title ReactNode | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| ConfigProvider 全局默认 | P1 必做 |
| debug 示例 | 不验收（仅参考；`directory-debug/drag-debug/big-data/multiple-line/line-debug/component-token` 不验收） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestTree_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Tree 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| TRE-01 | L1 | NewTree 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| TRE-02 | L1 | 展开节点 | 子可见；onExpand |
| TRE-03 | L1 | 选中 | selectedKeys |
| TRE-04 | L1 | checkable 勾选 | checkedKeys |
| TRE-05 | L1 | 父子联动（默认） | 勾父影响子 |
| TRE-06 | L1 | disabled 节点 | 不可交互 |
| TRE-07 | L1 | loadData | 异步出现子节点 |
| TRE-08 | L1 | 受控 expandedKeys | 外部优先 |
| TRE-09 | L1 | showLine | 连接线可见 |
| TRE-10 | L1 | multiple 选 | 多 selected |
| TRE-11 | L1 | 搜索（若接） | 过滤 |
| TRE-12 | L1 | 复现官方示例「基本」（`basic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-13 | L1 | 复现官方示例「受控操作示例」（`basic-controlled.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-14 | L1 | 复现官方示例「拖动示例」（`draggable.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-15 | L1 | 复现官方示例「异步数据加载」（`dynamic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-16 | L1 | 复现官方示例「可搜索」（`search.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-17 | L1 | 复现官方示例「连接线」（`line.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-18 | L1 | 复现官方示例「自定义图标」（`customized-icon.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-19 | L1 | 复现官方示例「目录」（`directory.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TRE-20 | L2 | 读取 §6.2 关键尺寸/间距 | 行高 24/缩进 24/内边 4/连接线（±0.5px） |
| TRE-21 | L2 | 默认皮颜色 | 选中/hover 底走 `controlItemBgActive/Hover`；无硬编码品牌色 |
| TRE-22 | L2 | disabled 节点外观 | `colorTextDisabled`；不可选中/勾选/拖拽 |
| TRE-23 | L1 | 键盘：↑↓移节点，→展开/←折叠，Enter 选中，Space 勾选 | 焦点节点整行 ring 可见；disabled 节点可聚焦不激活 |
| TRE-24 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| TRE-25 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| TRE-26 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（旧 `Nodes`/`Selected`/`Expanded map`/`OnSelect(string)`/`TreeNode.Expanded` 指针树）。  
> 以下为 **产品需求层** 契约；命名可微调但语义不可丢。

```text
// 节点（antd TreeDataNode 子集）
type TreeNode struct {
  Key, Title, Icon, SwitcherIcon string
  Children []TreeNode
  Disabled, DisableCheckbox, IsLeaf, Loading bool
  Selectable *bool // nil → true
}

type TreeDropInfo struct {
  DragKey, DropKey string
  DropToGap bool
  DropPosition int // -1 before, 0 inside, 1 after
}

NewTree(treeData ...TreeNode) *Tree
NewDirectoryTree(treeData ...TreeNode) *Tree  // directory+blockNode

// 数据
SetTreeData(...TreeNode) / TreeData() / NotifyTreeDataChanged()

// 展开
SetExpandedKeys([]string)          // 写入；ControlledExpanded 时仅外部写入
SetDefaultExpandedKeys([]string)
SetDefaultExpandAll(bool)
SetDefaultExpandParent(bool)       // default true
SetAutoExpandParent(bool)
SetControlledExpanded(bool)
ExpandedKeys() []string
ToggleExpand(key) / ExpandKey(key) / CollapseKey(key)

// 选中
SetSelectedKeys([]string)
SetDefaultSelectedKeys([]string)
SetMultiple(bool)
SetControlledSelected(bool)
SelectedKeys() []string
SelectKey(key)                     // 程序化选中

// 勾选
SetCheckable(bool)
SetCheckedKeys([]string)
SetDefaultCheckedKeys([]string)
SetCheckStrictly(bool)
SetControlledChecked(bool)
CheckedKeys() / HalfCheckedKeys() []string
ToggleCheck(key)

// 展示
SetDisabled(bool)
SetShowLine(bool) / SetShowLeafIcon(bool)
SetShowIcon(bool)
SetBlockNode(bool)
SetDirectory(bool)
SetSwitcherIcon(name string)
SetSearchValue(q string)           // 标题高亮；配合 autoExpandParent

// 异步
SetLoadData(func(TreeNode))
SetLoadedKeys([]string)
LoadedKeys() []string

// 拖拽
SetDraggable(bool)
Drop(dragKey, dropKey string, dropToGap bool, dropPosition int)  // 测试/程序化
// OnDrop 非受控时默认重排 TreeData

// 回调
OnExpand  func(expandedKeys []string, node TreeNode, expanded bool)
OnSelect  func(selectedKeys []string, node TreeNode, selected bool)
OnCheck   func(checkedKeys []string, node TreeNode, checked bool)
OnLoad    func(loadedKeys []string, node TreeNode)
OnDrop    func(info TreeDropInfo)
OnDragStart / OnDragEnter（可选）

// 主题 / a11y / 挂树
SetTheme / SetFace / SetStyle / SetAriaLabel
Node() core.Node
ChromeNode() core.Node
AttachTicker(*core.Tree)           // loadData Loading 旋转
VisibleKeys() / VisibleTitles()    // 测试
TitleHeight() / IndentSize()       // L2 度量
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled / Checkable / Multiple / Draggable / ShowLine / ShowIcon / BlockNode / Directory | false |
| DefaultExpandParent | true |
| AutoExpandParent | false |
| CheckStrictly | false |
| ShowLeafIcon（showLine 时） | true |
| titleHeight / switcherSize / indentSize | 24（`controlHeightSM`） |
| 受控值 | 未 Controlled* 时用 default* 或交互写入 |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Decorated Root (role=tree)
  └─ Flex Column body
       └─ row × N (role=treeitem)
            indent · switcher · checkbox? · icon? · title
```

- 组合 `ui/primitive` + `ui/core`（Pressable / Flex / Text / Icon / Checkbox / Canvas spinner），禁止第二套事件/帧循环。  
- `rebuild()` 只读 Default/字段/Token；Loading 用 `Tree.AddTicker` + `MarkNeedsPaint`。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 展开动效 P0 瞬时切换；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Tree 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/tree.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Tree 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
