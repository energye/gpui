# Cascader 级联选择
> 来源：[Ant Design 6.5.x Cascader](https://ant.design/components/cascader)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：级联选择框。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/cascader_{props,theme,render,state}.go` 已闭环（触发框复用 Input + 多列级联下拉）；真窗 `examples/kit/cascader/`（4 官方 demo + API 表 57 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..004（多选/搜索/异步/classNames/自定义渲染/动效）。

## 1. 控件外观
### 1.1 基础形态

级联选择框。

**Cascader** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 默认值 | 复现「默认值」视觉与布局 |
| 可以自定义显示 | 自定义渲染/插槽外观 |
| 移入展开 | 展开/折叠指示 |
| 禁用选项 | disabled 灰态与不可点 |
| 选择即改变 | 复现「选择即改变」视觉与布局 |
| 多选 | 多选标签/勾选外观 |
| 自定义回填方式 | 自定义渲染/插槽外观 |
| 大小 | 不同 size 档位 |
| 自定义已选项 | 自定义渲染/插槽外观 |
| 搜索 | 带搜索框外观 |
| 动态加载选项 | loading 指示与防重复 |
| 自定义字段名 | 自定义渲染/插槽外观 |
| 前后缀 | 复现「前后缀」视觉与布局 |
| 扩展菜单 | 复现「扩展菜单」视觉与布局 |
| 弹出位置 | placement 方位 |
| 形态变体 | variant 线框/填充差异 |
| 自定义状态 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |
| 面板使用 | 面板形态（`panel.tsx`，`>=5.10.0` 纯面板嵌入，不带输入框） |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：支持清除
- **类型**：boolean | { clearIcon?: ReactNode }
- **默认值**：true
- **版本**：5.8.0: 支持对象形式

#### `bordered`

- **说明**：是否带边框，请使用 `variant` 替代
- **类型**：boolean
- **默认值**：true
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `variant` | 官方取值 `variant` |

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `disabled`

- **说明**：禁用
- **类型**：boolean
- **默认值**：false

#### `expandIcon`

- **说明**：自定义次级菜单展开图标
- **类型**：ReactNode
- **默认值**：-
- **版本**：4.4.0

#### `loadData`

- **说明**：用于动态加载选项，无法与 `showSearch` 一起使用
- **类型**：(selectedOptions) => void
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `showSearch` | 官方取值 `showSearch` |

#### `loadingIcon`

- **说明**：自定义的加载图标
- **类型**：ReactNode
- **默认值**：-

#### `placement`

- **说明**：浮层预设位置
- **类型**：`bottomLeft` `bottomRight` `topLeft` `topRight`
- **默认值**：`bottomLeft`
- **版本**：4.17.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `bottomLeft` | 下左 |
  | `bottomRight` | 下右 |
  | `topLeft` | 上左 |
  | `topRight` | 上右 |

#### `prefix`

- **说明**：自定义前缀
- **类型**：ReactNode
- **默认值**：-
- **版本**：5.22.0

#### `showArrow`

- **说明**：是否显示箭头图标，请使用 `suffixIcon={null}` 替代
- **类型**：boolean
- **默认值**：true

#### `size`

- **说明**：输入框大小
- **类型**：`large` | `medium` | `small`
- **默认值**：`medium`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `status`

- **说明**：设置校验状态
- **类型**：'error' | 'warning'
- **默认值**：-
- **版本**：4.19.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `error` | 错误红语义 |
  | `warning` | 警告橙语义 |

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `suffixIcon`

- **说明**：自定义的选择框后缀图标
- **类型**：ReactNode
- **默认值**：-

#### `variant`

- **说明**：形态变体
- **类型**：`outlined` | `borderless` | `filled` | `underlined`
- **默认值**：`outlined`
- **版本**：5.13.0 | `underlined`: 5.24.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `outlined` | 描边空心 |
  | `borderless` | 无边框 |
  | `filled` | 浅底填充 |
  | `underlined` | 底边线形态 |

#### `removeIcon`

- **说明**：自定义的多选框清除图标
- **类型**：ReactNode
- **默认值**：-

#### `dropdownMenuColumnStyle`

- **说明**：下拉菜单列的样式，请使用 `styles.popup.listItem` 替换
- **类型**：CSSProperties
- **默认值**：-

#### `popupMenuColumnStyle`

- **说明**：下拉菜单列的样式，请使用 `styles.popup.listItem` 替换
- **类型**：CSSProperties
- **默认值**：-

#### `searchIcon`

- **说明**：自定义的搜索图标
- **类型**：ReactNode
- **默认值**：-
- **版本**：6.3.0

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

- 需要从一组相关联的数据集合进行选择，例如省市区，公司层级，事物分类等。
- 从一个较大的数据集合中进行选择时，用多级分类进行分隔，方便选择。
- 比起 Select 组件，可以在同一个浮层中完成选择，有较好的体验。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **默认值**（`default-value.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **可以自定义显示**（`custom-trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **移入展开**（`hover.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **禁用选项**（`disabled-option.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **选择即改变**（`change-on-select.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **多选**（`multiple.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **自定义回填方式**（`showCheckedStrategy.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自定义已选项**（`custom-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **搜索**（`search.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **动态加载选项**（`lazy.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义字段名**（`fields-name.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **前后缀**（`suffix.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **扩展菜单**（`custom-dropdown.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
16. **弹出位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
17. **形态变体**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
18. **自定义状态**（`status.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
19. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
20. **面板使用**（`panel.tsx`）— 纯面板嵌入形态，不带输入框触发器。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 指定选中项 |
| `defaultValue` | 非受控默认值 | 默认的选中项 |
| `onChange` | 值变化 | 选择完成后的回调 |
| `open` | 受控显隐 | 控制浮层显隐 |
| `onOpenChange` | 显隐变化 | 显示/隐藏浮层的回调 |
| `disabled` | 禁用 | 禁用 |
| `options` | 数据化 options | 可选项数据源 |
| `showSearch` | 搜索 | 在选择框中显示搜索框 |
| `loadData` | 异步加载 | 用于动态加载选项，无法与 `showSearch` 一起使用 |
| `getPopupContainer` | 浮层容器 | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) |
| `onSearch` | 搜索回调 | 监听搜索，返回输入的值 |
| `onClear` | 清除 | 清除内容时回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 默认值 | `default-value.tsx` | 否 |
| 可以自定义显示 | `custom-trigger.tsx` | 否 |
| 移入展开 | `hover.tsx` | 否 |
| 禁用选项 | `disabled-option.tsx` | 否 |
| 选择即改变 | `change-on-select.tsx` | 否 |
| 多选 | `multiple.tsx` | 否 |
| 自定义回填方式 | `showCheckedStrategy.tsx` | 否 |
| 大小 | `size.tsx` | 否 |
| 自定义已选项 | `custom-render.tsx` | 否 |
| 搜索 | `search.tsx` | 否 |
| 动态加载选项 | `lazy.tsx` | 否 |
| 自定义字段名 | `fields-name.tsx` | 否 |
| 前后缀 | `suffix.tsx` | 否 |
| 扩展菜单 | `custom-dropdown.tsx` | 否 |
| 弹出位置 | `placement.tsx` | 否 |
| 形态变体 | `variant.tsx` | 否 |
| 自定义状态 | `status.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 面板使用 | `panel.tsx` | 否 |
| 菜单项省略样式调试 | `ellipsis-debug.tsx` | 是 |
| _InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| Component Token | `component-token.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法 {#methods}

| 名称    | 描述     | 版本 |
| ------- | -------- | ---- |
| blur()  | 移除焦点 |      |
| focus() | 获取焦点 |      |

> 注意，如果需要获得中国省市区数据，可以参考 [china-division](https://gist.github.com/afc163/7582f35654fd03d5be7009444345ea17)。

### 2.7 组合关系

- **依赖等级 L3**：浮层件 + 表单件；多列菜单走 Portal，复用 Select 弹层与 Checkbox 多选；先做 `select`/`checkbox` 再做本件。
- **Form**：路径 `value`（单选 `[]string` / 多选 `[][]string`），`status` 由 Item 下发。
- **ConfigProvider**：size/variant/status 全局默认。
- **浮层**：Modal/Drawer 内注意 `getPopupContainer`；`placement` 四角。
- **文件归属**：`ui/kit/cascader/`（触发器 + 多列菜单 + 搜索/远程）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

```jsx
<Cascader options={options} onChange={onChange} />
```

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| allowClear | 支持清除 | boolean \| { clearIcon?: ReactNode } | true | 5.8.0: 支持对象形式 | `clearIcon`: 6.4.0 |
| ~~autoClearSearchValue~~ | 是否在选中项后清空搜索框，只在 `multiple` 为 `true` 时有效 | boolean | true | 5.9.0 | × |
| ~~bordered~~ | 是否带边框，请使用 `variant` 替代 | boolean | true | - | × |
| changeOnSelect | 单选时生效（multiple 下始终都可以选择），点选每级菜单选项值都会发生变化。 | boolean | false | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | defaultOpen | 是否默认展示浮层 | boolean | - | defaultValue | 默认的选中项 | string\[] \| number\[] | \[] | disabled | 禁用 | boolean | false | displayRender | 选择后展示的渲染函数 | (label, selectedOptions) => ReactNode | label => label.join(`/`) | `multiple`: 4.18.0 | × |
| tagRender | 自定义 tag 内容 render，仅在多选时生效 | ({ label: string, onClose: function, value: string }) => ReactNode | - | ~~popupClassName~~ | 自定义浮层类名，使用 `classNames.popup.root` 替换 | string | - | 4.23.0 | × |
| ~~dropdownClassName~~ | 自定义浮层类名，请使用 `classNames.popup.root` 替代 | string | - | - | × |
| ~~dropdownRender~~ | 自定义下拉框内容，请使用 `popupRender` 替换 | (menus: ReactNode) => ReactNode | - | 4.4.0 | × |
| popupRender | 自定义下拉框内容 | (menus: ReactNode) => ReactNode | - | ~~dropdownStyle~~ | 下拉菜单的 style 属性，使用 `styles.popup.root` 替换 | CSSProperties | - | expandIcon | 自定义次级菜单展开图标 | ReactNode | - | 4.4.0 | 6.3.0 |
| expandTrigger | 次级菜单的展开方式，可选 'click' 和 'hover' | string | `click` | fieldNames | 自定义 options 中 label value children 的字段 | object | { label: `label`, value: `value`, children: `children` } | getPopupContainer | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) | function(triggerNode) | () => document.body | loadData | 用于动态加载选项，无法与 `showSearch` 一起使用 | (selectedOptions) => void | - | loadingIcon | 自定义的加载图标 | ReactNode | - | maxTagCount | 最多显示多少个 tag，响应式模式会对性能产生损耗 | number \| `responsive` | - | 4.17.0 | × |
| maxTagPlaceholder | 隐藏 tag 时显示的内容 | ReactNode \| function(omittedValues) | - | 4.17.0 | × |
| maxTagTextLength | 最大显示的 tag 文本长度 | number | - | 4.17.0 | × |
| notFoundContent | 当下拉列表为空时显示的内容 | ReactNode | `Not Found` | open | 控制浮层显隐 | boolean | - | 4.17.0 | × |
| options | 可选项数据源 | [Option](#option)\[] | - | placeholder | 输入框占位文本 | string | - | placement | 浮层预设位置 | `bottomLeft` `bottomRight` `topLeft` `topRight` | `bottomLeft` | 4.17.0 | × |
| prefix | 自定义前缀 | ReactNode | - | 5.22.0 | × |
| ~~showArrow~~ | 是否显示箭头图标，请使用 `suffixIcon={null}` 替代 | boolean | true | - | × |
| showSearch | 在选择框中显示搜索框 | boolean \| [Object](#showsearch) | false | size | 输入框大小 | `large` \| `medium` \| `small` | `medium` | status | 设置校验状态 | 'error' \| 'warning' | - | 4.19.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | suffixIcon | 自定义的选择框后缀图标 | ReactNode | - | value | 指定选中项 | string\[] \| number\[] | - | variant | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 | 5.19.0 |
| onChange | 选择完成后的回调 | (value, selectedOptions) => void | - | onClear | 清除内容时回调 | () => void | - | - | × |
| ~~onDropdownVisibleChange~~ | 显示/隐藏浮层的回调，请使用 `onOpenChange` 替换 | (value) => void | - | 4.17.0 | × |
| onOpenChange | 显示/隐藏浮层的回调 | (value) => void | - | ~~onPopupVisibleChange~~ | 显示或隐藏浮层的回调，请使用 `onOpenChange` 替代 | (value) => void | - | - | × |
| multiple | 支持多选节点 | boolean | - | 4.17.0 | × |
| removeIcon | 自定义的多选框清除图标 | ReactNode | - | showCheckedStrategy | 定义选中项回填的方式（仅在 `multiple` 为 `true` 时生效）。`Cascader.SHOW_CHILD`: 只显示选中的子节点。`Cascader.SHOW_PARENT`: 只显示父节点（当父节点下所有子节点都选中时）。 | `Cascader.SHOW_PARENT` \| `Cascader.SHOW_CHILD` | `Cascader.SHOW_PARENT` | 4.20.0 | × |
| ~~searchValue~~ | 设置搜索的值，需要与 `showSearch` 配合使用 | string | - | 4.17.0 | × |
| ~~onSearch~~ | 监听搜索，返回输入的值 | (search: string) => void | - | 4.17.0 | × |
| ~~dropdownMenuColumnStyle~~ | 下拉菜单列的样式，请使用 `styles.popup.listItem` 替换 | CSSProperties | - | ~~popupMenuColumnStyle~~ | 下拉菜单列的样式，请使用 `styles.popup.listItem` 替换 | CSSProperties | - | optionRender | 自定义渲染下拉选项 | (option: Option) => React.ReactNode | - | 5.16.0 | × |

### showSearch

`showSearch` 为对象时，其中的字段：

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| autoClearSearchValue | 是否在选中项后清空搜索框，只在 `multiple` 为 `true` 时有效 | boolean | true | 5.9.0 |
| filter | 接收 `inputValue` `path` 两个参数，当 `path` 符合筛选条件时，应返回 true，反之则返回 false | function(inputValue, path): boolean | - | matchInputWidth | 搜索结果列表是否与输入框同宽（[效果](https://github.com/ant-design/ant-design/issues/25779)） | boolean | true | sort | 用于排序 filter 后的选项 | function(a, b, inputValue) | - | onSearch | 监听搜索，返回输入的值 | (search: string) => void | - | 4.17.0 |
| searchIcon | 自定义的搜索图标 | ReactNode | - | 6.3.0 |

### Option

```typescript
interface Option {
  value: string | number;
  label?: React.ReactNode;
  disabled?: boolean;
  children?: Option[];
  // 标记是否为叶子节点，设置了 `loadData` 时有效
  // 设为 `false` 时会强制标记为父节点，即使当前节点没有 children，也会显示展开图标
  isLeaf?: boolean;
}
```

## 方法 {#methods}

| 名称    | 描述     | 版本 |
| ------- | -------- | ---- |
| blur()  | 移除焦点 |      |
| focus() | 获取焦点 |      |

> 注意，如果需要获得中国省市区数据，可以参考 [china-division](https://gist.github.com/afc163/7582f35654fd03d5be7009444345ea17)。

### 导入方式

```js
import { Cascader } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowClear` | 支持清除 | boolean \| { clearIcon?: ReactNode } | true | 5.8.0: 支持对象形式 |
| `autoClearSearchValue` | 是否在选中项后清空搜索框，只在 `multiple` 为 `true` 时有效 | boolean | true | 5.9.0 |
| `bordered` | 是否带边框，请使用 `variant` 替代 | boolean | true | - |
| `changeOnSelect` | 单选时生效（multiple 下始终都可以选择），点选每级菜单选项值都会发生变化。 | boolean | false | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `defaultOpen` | 是否默认展示浮层 | boolean | - | — |
| `defaultValue` | 默认的选中项 | string\[] \| number\[] | \[] | — |
| `disabled` | 禁用 | boolean | false | — |
| `displayRender` | 选择后展示的渲染函数 | (label, selectedOptions) => ReactNode | label => label.join(`/`) | `multiple`: 4.18.0 |
| `tagRender` | 自定义 tag 内容 render，仅在多选时生效 | ({ label: string, onClose: function, value: string }) => ReactNode | - | — |
| `popupClassName` | 自定义浮层类名，使用 `classNames.popup.root` 替换 | string | - | 4.23.0 |
| `dropdownClassName` | 自定义浮层类名，请使用 `classNames.popup.root` 替代 | string | - | - |
| `dropdownRender` | 自定义下拉框内容，请使用 `popupRender` 替换 | (menus: ReactNode) => ReactNode | - | 4.4.0 |
| `popupRender` | 自定义下拉框内容 | (menus: ReactNode) => ReactNode | - | — |
| `dropdownStyle` | 下拉菜单的 style 属性，使用 `styles.popup.root` 替换 | CSSProperties | - | — |
| `expandIcon` | 自定义次级菜单展开图标 | ReactNode | - | 4.4.0 |
| `expandTrigger` | 次级菜单的展开方式，可选 'click' 和 'hover' | string | `click` | — |
| `fieldNames` | 自定义 options 中 label value children 的字段 | object | { label: `label`, value: `value`, children: `children` } | — |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) | function(triggerNode) | () => document.body | — |
| `loadData` | 用于动态加载选项，无法与 `showSearch` 一起使用 | (selectedOptions) => void | - | — |
| `loadingIcon` | 自定义的加载图标 | ReactNode | - | — |
| `maxTagCount` | 最多显示多少个 tag，响应式模式会对性能产生损耗 | number \| `responsive` | - | 4.17.0 |
| `maxTagPlaceholder` | 隐藏 tag 时显示的内容 | ReactNode \| function(omittedValues) | - | 4.17.0 |
| `maxTagTextLength` | 最大显示的 tag 文本长度 | number | - | 4.17.0 |
| `notFoundContent` | 当下拉列表为空时显示的内容 | ReactNode | `Not Found` | — |
| `open` | 控制浮层显隐 | boolean | - | 4.17.0 |
| `options` | 可选项数据源 | [Option](#option)\[] | - | — |
| `placeholder` | 输入框占位文本 | string | - | — |
| `placement` | 浮层预设位置 | `bottomLeft` `bottomRight` `topLeft` `topRight` | `bottomLeft` | 4.17.0 |
| `prefix` | 自定义前缀 | ReactNode | - | 5.22.0 |
| `showArrow` | 是否显示箭头图标，请使用 `suffixIcon={null}` 替代 | boolean | true | - |
| `showSearch` | 在选择框中显示搜索框 | boolean \| [Object](#showsearch) | false | — |
| `size` | 输入框大小 | `large` \| `medium` \| `small` | `medium` | — |
| `status` | 设置校验状态 | 'error' \| 'warning' | - | 4.19.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `suffixIcon` | 自定义的选择框后缀图标 | ReactNode | - | — |
| `value` | 指定选中项 | string\[] \| number\[] | - | — |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 |
| `onChange` | 选择完成后的回调 | (value, selectedOptions) => void | - | — |
| `onClear` | 清除内容时回调 | () => void | - | - |
| `onDropdownVisibleChange` | 显示/隐藏浮层的回调，请使用 `onOpenChange` 替换 | (value) => void | - | 4.17.0 |
| `onOpenChange` | 显示/隐藏浮层的回调 | (value) => void | - | — |
| `onPopupVisibleChange` | 显示或隐藏浮层的回调，请使用 `onOpenChange` 替代 | (value) => void | - | - |
| `multiple` | 支持多选节点 | boolean | - | 4.17.0 |
| `removeIcon` | 自定义的多选框清除图标 | ReactNode | - | — |
| `showCheckedStrategy` | 定义选中项回填的方式（仅在 `multiple` 为 `true` 时生效）。`Cascader.SHOW_CHILD`: 只显示选中的子节点。`Cascader.SHOW_PARENT`: 只显示父节点（当父节点下所有子节点都选中时）。 | `Cascader.SHOW_PARENT` \| `Cascader.SHOW_CHILD` | `Cascader.SHOW_PARENT` | 4.20.0 |
| `searchValue` | 设置搜索的值，需要与 `showSearch` 配合使用 | string | - | 4.17.0 |
| `onSearch` | 监听搜索，返回输入的值 | (search: string) => void | - | 4.17.0 |
| `dropdownMenuColumnStyle` | 下拉菜单列的样式，请使用 `styles.popup.listItem` 替换 | CSSProperties | - | — |
| `popupMenuColumnStyle` | 下拉菜单列的样式，请使用 `styles.popup.listItem` 替换 | CSSProperties | - | — |
| `optionRender` | 自定义渲染下拉选项 | (option: Option) => React.ReactNode | - | 5.16.0 |
| `filter` | 接收 `inputValue` `path` 两个参数，当 `path` 符合筛选条件时，应返回 true，反之则返回 false | function(inputValue, path): boolean | - | — |
| `limit` | 搜索结果展示数量 | number \| false | 50 | — |
| `matchInputWidth` | 搜索结果列表是否与输入框同宽（[效果](https://github.com/ant-design/ant-design/issues/25779)） | boolean | true | — |
| `render` | 用于渲染 filter 后的选项 | function(inputValue, path): ReactNode | - | — |
| `sort` | 用于排序 filter 后的选项 | function(a, b, inputValue) | - | — |
| `searchIcon` | 自定义的搜索图标 | ReactNode | - | 6.3.0 |
| `blur()` | 移除焦点 | — | — | — |
| `focus()` | 获取焦点 | — | — | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Cascader** 的验收清单：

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
11. **示例矩阵**：官方非 debug **20** 个：P0 **8**（§6.8 主路径）+ P1 **12**（见 §6.8 逐例表）；debug 3 个不验收。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/cascader
- 中文文档：https://ant.design/components/cascader-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/cascader
- 驱动 gpui kit：`cascader`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Cascader** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/cascader/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Cascader）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Cascader）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：级联选择框。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 控件高度 middle | **32** | `controlHeight` |
| 控件高度 small | **24** | `controlHeightSM` |
| 控件高度 large | **40** | `controlHeightLG` |
| 字号 middle | **14** | `fontSize` |
| 圆角 | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

**组件 Token（对齐 `components/cascader/style/index.ts` → `prepareComponentToken`）：**

| Token | 默认值 | 说明 |
| --- | --- | --- |
| `controlWidth` | **184** | 选择器整体宽度 |
| `controlItemWidth` | **111** | 下拉单列最小宽（`&-menu minWidth`） |
| `dropdownHeight` | **180** | 下拉单列高度（`&-menu height`，超高列内滚动） |
| `optionSelectedBg` | `controlItemBgActive` | 选中项底色（`&-active`） |
| `optionSelectedColor` | `colorText` | 选中项文字色 |
| `optionSelectedFontWeight` | `fontWeightStrong`（600） | 选中项字重 |
| `optionPadding` | **5px 12px**（`(controlHeight − fontSize×lineHeight)/2` 取整 × `paddingSM`） | 选项内边距 |
| `menuPadding` | **4**（`paddingXXS`） | 单列菜单内边距 |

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

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据录入**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `allowClear` | 支持清除 | boolean \ | { clearIcon?: ReactNode } |
| `changeOnSelect` | 单选时生效（multiple 下始终都可以选择），点选每级菜单选项值都会发生变化。 | boolean | false |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `defaultOpen` | 是否默认展示浮层 | boolean | - |
| `defaultValue` | 默认的选中项 | string\[] \ | number\[] |
| `disabled` | 禁用 | boolean | false |
| `displayRender` | 选择后展示的渲染函数 | (label, selectedOptions) => ReactNode | label => label.join(`/`) |
| `tagRender` | 自定义 tag 内容 render，仅在多选时生效 | ({ label: string, onClose: function, … | - |
| `popupRender` | 自定义下拉框内容 | (menus: ReactNode) => ReactNode | - |
| `expandIcon` | 自定义次级菜单展开图标 | ReactNode | - |
| `expandTrigger` | 次级菜单的展开方式，可选 'click' 和 'hover' | string | `click` |
| `fieldNames` | 自定义 options 中 label value children 的字段 | object | { label: `label`, value: `value`, children: `children` } |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例]… | function(triggerNode) | () => document.body |
| `loadData` | 用于动态加载选项，无法与 `showSearch` 一起使用 | (selectedOptions) => void | - |
| `loadingIcon` | 自定义的加载图标 | ReactNode | - |
| `maxTagCount` | 最多显示多少个 tag，响应式模式会对性能产生损耗 | number \ | `responsive` |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

**`isLeaf` 父节点语义（对齐官方 `Option.isLeaf` + `lazy.tsx`）：** `isLeaf=false` 时强制标为父节点——即使 `children` 为空也显示展开图标，点击下钻并可触发 `loadData`，单选下默认不可直接选中（`changeOnSelect=true` 才允许逐级提交）；`isLeaf=true`（或无 `children` 且无 `loadData`）为叶子，可直接选中；`isLeaf` 未设且配了 `loadData` 的无子节点视为“待加载父节点”，展开时显示 loading 并等待异步回填 `children`。

### 6.4 交互状态机（L1）

```text
closed ── click/hover 触发 ──► open（列0；宽184/列111/高180，见 §6.2）
open ── 选中级 ──► 下钻下一列 / changeOnSelect 立即 onChange
open ── 叶子 ──► onChange(全路径) ──► close
open ── loadData 父节点 ──► Loading ──► 完成：回填 children 展下一列 / 失败：节点留父列并标错，不关层
open ── search 输入 ──► 路径过滤 ──► 有命中列单列结果 / 无命中显 notFoundContent 空态
open ── Esc/外点 ──► close（预览丢弃）
multiple ──► 多路径勾选；showCheckedStrategy 回填
disabled ──► 不打开
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| CAS-S1 | 选三级路径 | onChange 数组长度 3；展示 `displayRender` |
| CAS-S2 | changeOnSelect | 每级触发 onChange |
| CAS-S3a | loadData 完成 | Loading 后子列出现；可继续下钻 |
| CAS-S3b | loadData 失败 | 节点清 Loading 并标错；不关层，可重试 |
| CAS-S4 | clear（allowClear 默认 true） | value 空；`OnClear` |
| CAS-S5a | search 有命中 | 单列展示命中路径；点选提交全路径 |
| CAS-S5b | search 无命中 | 显示 `notFoundContent`（默认 `Not Found`），无可选行 |
| CAS-S6 | disabled | 不打开；触发器禁用皮 |
| CAS-S7 | expandTrigger=hover | 悬停下钻；click 仍可用 |
| CAS-S8 | displayRender | 输入框展示定制（默认 labels ` / ` 拼接） |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | 触发器 Input 壳（outlined 默认，宽 184）+ 关闭时单行展示；Token 色 |
| hover | 触发器边框强调；菜单行 hover 底 `controlItemBgHover` |
| focus | 触发器**可见** focus ring + 主色边 |
| disabled | 触发器降对比；菜单 disabled 行只读 |
| status=error/warning | 触发器语义色边框；菜单链路不变 |
| 弹层 open | 多列横排（单列 min宽 111/高 180/内边距 4）；选中底 `controlItemBgActive` + 字重 600；列间分割线 |

**variant 矩阵（`variant` × chrome，L2，触发器壳与 Input 同规则）：**

| variant | 填充 | 边框 | focus | 备注 |
| --- | --- | --- | --- | --- |
| `outlined`（默认） | `colorBgContainer` | 1px `colorBorder` 全边框 | 主色边 + 可见 ring | 默认 |
| `filled` | `colorFillAlter` 浅底 | 无/弱边框 | 主色边 + ring | 浅底形态 |
| `borderless` | 透明 | 无 | 仅 ring 可见 | 无 chrome |
| `underlined` | 透明 | 仅底边 1px `colorBorder` | 底边走主色 | 底边线形态 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 触发器 `combobox`（`aria-expanded`）+ 菜单列 `listbox` + 行 `option`（`aria-selected`）；多选加 `aria-multiselectable` |
| 标签 | 与 Form.Item label 或 `AriaLabel` 关联；选中路径为可访问名 |
| 清除 | 清除钮（allowClear 默认 true）有可访问名；空值时隐藏 |
| 错误 | `status=error` 时触发器暴露 invalid |
| 键盘 | Enter 展层/选中叶子；方向键跨列移动；Esc 关层；`isLeaf=false` 父节点 Enter 下钻不提交 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 单选路径/多选/清除/禁用主路径 | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2：宽 184/列 111/高 180） | **对等** | P0 L2 |
| 级联搜索 `showSearch`（布尔路径过滤 + 空态 `notFoundContent`） | **对等**布尔；对象形态 filter/limit/sort P1必做 | P0 布尔 / P1 对象 |
| 远程 `loadData`（完成回填下钻 / 失败标错重试，与 `showSearch` 互斥） | **对等**完成分支；失败标错重试 | P0 |
| `fieldNames`/`optionRender`/`tagRender`/`popupRender` 定制 | P1 必做 | P1 |
| `getPopupContainer` 宿主挂载 + `placement` 四角 | **映射**宿主容器 | P0 宿主 |
| Semantic classNames/styles + ConfigProvider 全局默认 | kit 语义钩子，随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` | 单选路径 `[]string`；多选 `[][]string` |
| `onChange` | 单选路径回调；多选 `onChangeMulti` |
| `options` | `CascaderOption{Value,Label,Disabled,Children,IsLeaf}` |
| `disabled` | 不打开、不可选 |
| `size` / `variant` / `status` | middle/outlined 默认；error/warning 边框 |
| `open` / `defaultOpen` / `onOpenChange` | 受控/非受控浮层 |
| `placement` | bottomLeft（默认）/ bottomRight / topLeft / topRight |
| `allowClear` | 默认 **true**（antd）；清空 value |
| `placeholder` | 无选中时展示 |
| `changeOnSelect` | 单选每级触发 onChange（默认 false） |
| `expandTrigger` | `click`（默认）/ `hover` 下钻 |
| `displayRender` | 输入框展示定制（默认 `labels.Join("/")`） |
| `multiple` | 多路径勾选 |
| `showCheckedStrategy` | 多选回填 `SHOW_PARENT`（默认）/ `SHOW_CHILD` |
| `showSearch` | 布尔即可；路径 label 过滤（对象形态 filter/limit 等 P1） |
| `loadData` | 异步补 children；节点 `Loading` + Ticker 指示（CAS-04） |
| 官方主路径示例 | 基本、默认值、可以自定义显示、移入展开、禁用选项、选择即改变、多选、自定义回填方式 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | combobox + listbox；清除/下拉可访问名；status=error → invalid |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| `showSearch` 对象形态（filter/limit/sort/render/matchInputWidth） | P1 必做 |
| `tagRender` / `optionRender` / `popupRender` / `fieldNames` | P1 必做 |
| `maxTagCount=responsive` 像素级 / 虚拟长列 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |

**20 例→P0/P1 范围对应表**（§2.2 全量；P0+P1=§6.8 非debug 8+12 例一次做完）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本/默认值/可以自定义显示/移入展开/禁用选项/选择即改变/多选/自定义回填方式 | P0 | 主路径行为 + gallery 必备 |
| 大小 | P1 页面（`size` 三档行为 P0） | 能力已验，整页后补 |
| 自定义已选项/自定义字段名/前后缀/扩展菜单/弹出位置/形态变体/自定义状态 | P1 | 定制渲染与形态变体深度 |
| 搜索 | P1 页面（`showSearch` 布尔过滤 P0） | 高级对象形态后补 |
| 动态加载选项 | P1 页面（`loadData` 完成/失败分支 P0） | 完整远程 demo 视觉后补 |
| 面板使用/自定义语义结构 | P1 | 纯面板嵌入与 semantic 深度 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestCascader_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Cascader 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| CAS-01 | L1 | NewCascader 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| CAS-02 | L1 | 选三级路径 | onChange 数组长度 3 |
| CAS-03 | L1 | changeOnSelect | 每级触发 onChange |
| CAS-04 | L1 | loadData | 异步子列出现 |
| CAS-05 | L1 | clear | 空 |
| CAS-06 | L1 | search | 过滤 |
| CAS-07 | L1 | disabled | 不打开 |
| CAS-08 | L1 | expandTrigger=hover | 悬停下钻 |
| CAS-09 | L1 | displayRender | 输入框展示定制 |
| CAS-10 | L1 | 复现官方示例「基本」（`basic.tsx`） | 打开列0选省-市-区：`OnChange` 路径长 3，触发器显示 `省 / 市 / 区` |
| CAS-11 | L1 | 复现官方示例「默认值」（`default-value.tsx`） | `SetDefaultValue([省,市,区])` 初渲染即显示该路径；再选新路径覆盖并 `OnChange` 一次 |
| CAS-12 | L1 | 复现官方示例「可以自定义显示」（`custom-trigger.tsx`） | `SetTriggerNode` 自定义触发器：点击仍开层，选中后自定义节点同步新路径文案 |
| CAS-13 | L1 | 复现官方示例「移入展开」（`hover.tsx`） | `SetExpandTrigger(hover)`：悬停父项即下钻出子列，click 仍可选中叶子 |
| CAS-14 | L1 | 复现官方示例「禁用选项」（`disabled-option.tsx`） | 禁用行只读不可点；点击禁用行不 `OnChange`，可选行仍可提交 |
| CAS-15 | L1 | 复现官方示例「选择即改变」（`change-on-select.tsx`） | `SetChangeOnSelect(true)`：点每级父节点即 `OnChange` 当级路径，不必到叶子 |
| CAS-16 | L1 | 复现官方示例「多选」（`multiple.tsx`） | `SetMultiple(true)` 勾两条路径：`OnChangeMulti` 收到 2 条，触发器按策略回填 |
| CAS-17 | L1 | 复现官方示例「自定义回填方式」（`showCheckedStrategy.tsx`） | SHOW_PARENT 全选父下子项只回填父；切 SHOW_CHILD 回填全部子路径 |
| CAS-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| CAS-19 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| CAS-20 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| CAS-21 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| CAS-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| CAS-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| CAS-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（旧 `NewCascader(*TreeNode…)` / `Columns` / `Path` / 内嵌 `List` 列表现已废弃）。  
> 以下为 **产品需求层** 契约；命名可微调，语义不可丢。

```text
type CascaderOption struct {
  Value, Label string
  Disabled, DisableCheckbox, IsLeaf, Loading bool
  Children []CascaderOption
}

NewCascader(placeholder string, options ...CascaderOption) *Cascader

// 数据 / 值
SetOptions / Options
SetValue([]string) / GetValue()           // 单选路径；API 写不触发 OnChange
SetDefaultValue([]string)
SetMultiValue([][]string) / GetMultiValue() // multiple
SetDefaultMultiValue([][]string)
Clear()

// P0 配置
SetDisabled / SetSize / SetVariant / SetStatus
SetAllowClear / SetPlaceholder / SetPlacement
SetOpen / SetDefaultOpen / IsOpen / OnOpenChange
SetChangeOnSelect / SetExpandTrigger / SetMultiple
SetShowCheckedStrategy / SetShowSearch / SetSearchValue
SetDisplayRender / SetLoadData / SetTriggerNode
SetAriaLabel / SetTheme / SetFace

// 回调
OnChange(value []string, selected []CascaderOption)          // 单选
OnChangeMulti(values [][]string, selected [][]CascaderOption) // 多选
OnClear / OnSearch

// 交互辅助（测试 / 宿主）
SelectPath([]string)   // 模拟逐级选择至路径（尊重 changeOnSelect / leaf 规则）
ExpandPath([]string)   // 仅展开列，不提交
HoverExpand(level, index) // expandTrigger=hover
ActivePath() []string  // 当前展开路径
VisibleSearchPaths() [][]string
Popup() / Panel() / TriggerShell() / Node()
AttachTicker(*Tree)    // loadData Loading 指示
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled | false |
| Size | middle（`controlHeight=32`） |
| Variant | outlined |
| Status | none |
| AllowClear | **true**（antd） |
| ExpandTrigger | click |
| ChangeOnSelect | false |
| Multiple | false |
| ShowCheckedStrategy | SHOW_PARENT |
| ShowSearch | false |
| Placement | bottomLeft |
| DisplayRender | `strings.Join(labels, " / ")` |
| Open | false（可用 defaultOpen） |
| 受控值 | 未 Set 时用 default* 或空 |

### 6.11 结构与绘制分层（实现提示）

```text
TriggerShell（宽 184，高 32/24/40 ±0.5px；单行展示 displayRender，默认 labels Join("/")）
  ├─ prefix? / clear?（allowClear 默认 true）/ suffixIcon
  └─ Portal popup（多列横排；与 Select 单列纵向区分）
       ├─ 菜单列横排（单列 min 宽 111/高 180/内边距 4，±0.5px；列间分割线）
       ├─ 列 0 → 列 1 → 列 N（选中下钻；expandTrigger click/hover；选中底 controlItemBgActive + 字重 600）
       ├─ 父节点（isLeaf=false，有展开图标，点击下钻；changeOnSelect=false 时不提交）/ 叶子（点击提交全路径）
       ├─ 异步节点落点（isLeaf=false 无 children：展列显 Loading → loadData 回填 children 展下一列；失败清 Loading 标错留父列可重试）
       └─ 搜索态（showSearch 布尔：单列命中路径结果；无命中 notFoundContent）
```

- 与 Select 区分：Cascader 弹层为多列横排 + 列分割 + 异步节点下钻落下一列；Select 为单列纵向虚拟列表 + 触发器内多选 tag 行 + 搜索过滤落单列（见 [select.md §6.11](./select.md#611-结构与绘制分层实现提示)）。

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Cascader 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/cascader.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Cascader 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
