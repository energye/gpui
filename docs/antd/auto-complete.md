# AutoComplete 自动完成
> 来源：[Ant Design 6.5.x AutoComplete](https://ant.design/components/auto-complete)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：输入框自动完成功能。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

输入框自动完成功能。

**AutoComplete** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本使用 | 复现「基本使用」视觉与布局 |
| 自定义选项 | 自定义渲染/插槽外观 |
| 自定义输入组件 | 自定义渲染/插槽外观 |
| 不区分大小写 | 不同 size 档位 |
| 查询模式 - 确定类目 | 复现「查询模式 - 确定类目」视觉与布局 |
| 查询模式 - 不确定类目 | 复现「查询模式 - 不确定类目」视觉与布局 |
| 自定义状态 | 自定义渲染/插槽外观 |
| 多种形态 | variant 外观 |
| 自定义清除按钮 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：支持清除
- **类型**：boolean | { clearIcon?: ReactNode }
- **默认值**：false
- **版本**：5.8.0: 支持对象形式

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `disabled`

- **说明**：是否禁用
- **类型**：boolean
- **默认值**：false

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

#### `size`

- **说明**：控件大小
- **类型**：`large` | `medium` | `small`
- **默认值**：-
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

#### `variant`

- **说明**：形态变体
- **类型**：`outlined` | `borderless` | `filled` | `underlined`
- **默认值**：`outlined`
- **版本**：5.13.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `outlined` | 描边空心 |
  | `borderless` | 无边框 |
  | `filled` | 浅底填充 |
  | `underlined` | 底边线形态 |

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

- 需要一个输入框而不是选择器。
- 需要输入建议/辅助提示。

和 Select 的区别是：

- AutoComplete 是一个带提示的文本输入框，用户可以自由输入，关键词是辅助**输入**。
- Select 是在限定的可选项中进行选择，关键词是**选择**。

### 2.2 核心功能（按官方示例拆解）

1. **基本使用**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **自定义选项**（`options.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **自定义输入组件**（`custom.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **不区分大小写**（`non-case-sensitive.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **查询模式 - 确定类目**（`certain-category.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **查询模式 - 不确定类目**（`uncertain-category.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **自定义状态**（`status.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **多种形态**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **自定义清除按钮**（`allowClear.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 指定当前选中的条目 |
| `defaultValue` | 非受控默认值 | 指定默认选中的条目 |
| `onChange` | 值变化 | 选中 option，或 input 的 value 变化时，调用此函数 |
| `onSelect` | 选中 | 被选中时调用，参数为选中项的 value 值 |
| `open` | 受控显隐 | 是否展开下拉菜单 |
| `onOpenChange` | 显隐变化 | 展开下拉菜单的回调 |
| `disabled` | 禁用 | 是否禁用 |
| `options` | 数据化 options | 数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能 |
| `dataSource` | 数据源 | 自动完成的数据源，请使用 `options` 替代 |
| `showSearch` | 搜索 | 搜索配置 |
| `filterOption` | 过滤 | 是否根据输入项进行筛选。当其为一个函数时，会接收 `inputValue` `option` 两个参数，当 `option` 符合筛选条件时，应返回 true，反之则返回 false |
| `virtual` | 虚拟滚动 | 设置 false 时关闭虚拟滚动 |
| `getPopupContainer` | 浮层容器 | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codesandbox.io/s/4j168r7jw0) |
| `onSearch` | 搜索回调 | 搜索补全项的时候调用 |
| `onClear` | 清除 | 清除内容时的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本使用 | `basic.tsx` | 否 |
| 自定义选项 | `options.tsx` | 否 |
| 自定义输入组件 | `custom.tsx` | 否 |
| 不区分大小写 | `non-case-sensitive.tsx` | 否 |
| 查询模式 - 确定类目 | `certain-category.tsx` | 否 |
| 查询模式 - 不确定类目 | `uncertain-category.tsx` | 否 |
| 自定义状态 | `status.tsx` | 否 |
| 多种形态 | `variant.tsx` | 否 |
| 自定义清除按钮 | `allowClear.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 禁用自定义输入 Debug | `disabled-custom-debug.tsx` | 是 |
| 填充形态自定义输入 Debug | `filled-custom-debug.tsx` | 是 |
| 在 Form 中 Debug | `form-debug.tsx` | 是 |
| AutoComplete 和 Select | `AutoComplete-and-Select.tsx` | 是 |
| \_InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法 {#methods}

| 名称    | 描述     | 版本 |
| ------- | -------- | ---- |
| blur()  | 移除焦点 |      |
| focus() | 获取焦点 |      |

### 2.6 FAQ

## FAQ

### 为何受控状态下使用 onSearch 无法输入中文？ {#faq-controlled-onsearch-composition}

请使用 `onChange` 进行受控管理。`onSearch` 触发于搜索输入，与 `onChange` 时机不同。此外，点击选项时也不会触发 `onSearch` 事件。

相关 issue：[#18230](https://github.com/ant-design/ant-design/issues/18230) [#17916](https://github.com/ant-design/ant-design/issues/17916)

### 为何 options 为空时，受控 open 展开不会显示下拉菜单？ {#faq-empty-options-controlled-open}

AutoComplete 组件本质上是 Input 输入框的一种扩展，当 `options` 为空时，显示空文本会让用户误以为该组件不可操作，实际上它仍然可以进行文本输入操作。因此，为了避免给用户带来困惑，当 `options` 为空时，`open` 属性为 `true` 也不会展示下拉菜单，需要与 `options` 属性配合使用。

### 2.7 组合关系

- **依赖等级 L3**：浮层件 + 表单件；触发器复用 `kit.Input`，弹层走 Portal；先做 `input` 再做本件。
- **Form**：`value`/`onChange` 直绑，`status` 由 Item 下发。
- **ConfigProvider**：size/variant/status 全局默认。
- **浮层**：Modal/Drawer 内注意 `getPopupContainer`。
- **文件归属**：`ui/kit/auto-complete/`（触发器 + 弹层面板 + 过滤）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| allowClear | 支持清除 | boolean \| { clearIcon?: ReactNode } | false | 5.8.0: 支持对象形式 |
| backfill | 使用键盘选择选项的时候把选中项回填到输入框中 | boolean | false | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | defaultActiveFirstOption | 是否默认高亮第一个选项 | boolean | true | defaultValue | 指定默认选中的条目 | string | - | ~~dropdownClassName~~ | 下拉菜单的 className 属性，请使用 `classNames.popup.root` 替代 | string | - | - |
| ~~dropdownMatchSelectWidth~~ | 下拉菜单和输入框是否同宽，请使用 `popupMatchSelectWidth` 替代 | boolean \| number | true | - |
| ~~dropdownRender~~ | 自定义下拉框内容，使用 `popupRender` 替换 | (originNode: ReactNode) => ReactNode | - | 4.24.0 |
| popupRender | 自定义下拉框内容 | (originNode: ReactNode) => ReactNode | - | ~~dropdownStyle~~ | 下拉菜单的 style 属性，使用 `styles.popup.root` 替换 | CSSProperties | - | ~~filterOption~~ | 是否根据输入项进行筛选。当其为一个函数时，会接收 `inputValue` `option` 两个参数，当 `option` 符合筛选条件时，应返回 true，反之则返回 false | boolean \| function(inputValue, option) | true | notFoundContent | 当下拉列表为空时显示的内容 | ReactNode | - | options | 数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能 | { label, value }\[] | - | showSearch | 搜索配置 | true \| [Object](#showsearch) | true | size | 控件大小 | `large` \| `medium` \| `small` | - | value | 指定当前选中的条目 | string | - | virtual | 设置 false 时关闭虚拟滚动 | boolean | true | 4.1.0 |
| onBlur | 失去焦点时的回调 | function() | - | ~~onDropdownVisibleChange~~ | 展开下拉菜单的回调，使用 `onOpenChange` 替换 | (open: boolean) => void | - | onFocus | 获得焦点时的回调 | function() | - | onSelect | 被选中时调用，参数为选中项的 value 值 | function(value, option) | - | onInputKeyDown | 按键按下时回调 | (event: KeyboardEvent) => void | - 
### showSearch

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| filterOption | 是否根据输入项进行筛选。当其为一个函数时，会接收 `inputValue` `option` 两个参数，当 `option` 符合筛选条件时，应返回 true，反之则返回 false | boolean \| function(inputValue, option) | true 
## 方法 {#methods}

| 名称    | 描述     | 版本 |
| ------- | -------- | ---- |
| blur()  | 移除焦点 |      |
| focus() | 获取焦点 |      |

### 导入方式

```js
import { AutoComplete } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowClear` | 支持清除 | boolean \| { clearIcon?: ReactNode } | false | 5.8.0: 支持对象形式 |
| `backfill` | 使用键盘选择选项的时候把选中项回填到输入框中 | boolean | false | — |
| `children` | 自定义输入框 | HTMLInputElement \| HTMLTextAreaElement \| React.ReactElement<InputProps> | <Input /> | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `dataSource` | 自动完成的数据源，请使用 `options` 替代 | DataSourceItemType[] | - | - |
| `defaultActiveFirstOption` | 是否默认高亮第一个选项 | boolean | true | — |
| `defaultOpen` | 是否默认展开下拉菜单 | boolean | - | — |
| `defaultValue` | 指定默认选中的条目 | string | - | — |
| `disabled` | 是否禁用 | boolean | false | — |
| `dropdownClassName` | 下拉菜单的 className 属性，请使用 `classNames.popup.root` 替代 | string | - | - |
| `dropdownMatchSelectWidth` | 下拉菜单和输入框是否同宽，请使用 `popupMatchSelectWidth` 替代 | boolean \| number | true | - |
| `dropdownRender` | 自定义下拉框内容，使用 `popupRender` 替换 | (originNode: ReactNode) => ReactNode | - | 4.24.0 |
| `popupRender` | 自定义下拉框内容 | (originNode: ReactNode) => ReactNode | - | — |
| `popupClassName` | 下拉菜单的 className 属性，使用 `classNames.popup.root` 替换 | string | - | 4.23.0 |
| `dropdownStyle` | 下拉菜单的 style 属性，使用 `styles.popup.root` 替换 | CSSProperties | - | — |
| `popupMatchSelectWidth` | 下拉菜单和选择器同宽。默认将设置 `min-width`，当值小于选择框宽度时会被忽略。false 时会关闭虚拟滚动 | boolean \| number | true | — |
| `filterOption` | 是否根据输入项进行筛选。当其为一个函数时，会接收 `inputValue` `option` 两个参数，当 `option` 符合筛选条件时，应返回 true，反之则返回 false | boolean \| function(inputValue, option) | true | — |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codesandbox.io/s/4j168r7jw0) | function(triggerNode) | () => document.body | — |
| `notFoundContent` | 当下拉列表为空时显示的内容 | ReactNode | - | — |
| `open` | 是否展开下拉菜单 | boolean | - | — |
| `options` | 数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能 | { label, value }\[] | - | — |
| `placeholder` | 输入框提示 | string | - | — |
| `showSearch` | 搜索配置 | true \| [Object](#showsearch) | true | — |
| `status` | 设置校验状态 | 'error' \| 'warning' | - | 4.19.0 |
| `size` | 控件大小 | `large` \| `medium` \| `small` | - | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `value` | 指定当前选中的条目 | string | - | — |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 |
| `virtual` | 设置 false 时关闭虚拟滚动 | boolean | true | 4.1.0 |
| `onBlur` | 失去焦点时的回调 | function() | - | — |
| `onChange` | 选中 option，或 input 的 value 变化时，调用此函数 | function(value) | - | — |
| `onDropdownVisibleChange` | 展开下拉菜单的回调，使用 `onOpenChange` 替换 | (open: boolean) => void | - | — |
| `onOpenChange` | 展开下拉菜单的回调 | (open: boolean) => void | - | — |
| `onFocus` | 获得焦点时的回调 | function() | - | — |
| `onSearch` | 搜索补全项的时候调用 | function(value) | - | — |
| `onSelect` | 被选中时调用，参数为选中项的 value 值 | function(value, option) | - | — |
| `onClear` | 清除内容时的回调 | function | - | 4.6.0 |
| `onInputKeyDown` | 按键按下时回调 | (event: KeyboardEvent) => void | - | — |
| `onPopupScroll` | 下拉列表滚动时的回调 | (event: UIEvent) => void | - | — |
| `blur()` | 移除焦点 | — | — | — |
| `focus()` | 获取焦点 | — | — | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **AutoComplete** 的验收清单：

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
11. **示例矩阵**：官方非 debug **10** 个：P0 **8**（§6.8 主路径）+ P1 **2**（清除按钮、语义结构）；`_semantic` 仅主题钩子。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/auto-complete
- 中文文档：https://ant.design/components/auto-complete-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/auto-complete
- 驱动 gpui kit：`auto-complete`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **AutoComplete** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/auto-complete/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（AutoComplete）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（AutoComplete）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：输入框自动完成功能。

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
| 下拉选项行高 `optionHeight` | **32** | Select `controlHeight`（单行，`optionPadding` 上下居中） |
| 下拉选项字号/行高 | **14** / `lineHeight` | `optionFontSize` / `optionLineHeight` |
| 下拉面板内边距 | **4** | Select `paddingXXS` |
| 下拉面板圆角 | **8** | Select `borderRadiusLG` |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` + 变体 | 强调、选中、开态 |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | status 与反馈 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer` | |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 无 hover 高亮 |
| 浮层阴影 | `boxShadowSecondary` | 下拉面板阴影（Select dropdown） |
| 选项悬停底 `optionActiveBg` | `controlItemBgHover` | 鼠标/键盘高亮行底 |
| 选项选中底 `optionSelectedBg` | `controlItemBgActive` | 选中行底；字色 `optionSelectedColor=colorText`、字重 `fontWeightStrong` |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据录入**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `allowClear` | 支持清除；`true` 显示清除钮，无内容时隐藏；对象形态可配 `clearIcon`（5.8.0+） | boolean \| { clearIcon?: ReactNode } | false |
| `backfill` | 使用键盘选择选项的时候把选中项回填到输入框中 | boolean | false |
| `children` | 自定义输入框 | HTMLInputElement \ | HTMLTextAreaElement \ |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `defaultActiveFirstOption` | 是否默认高亮第一个选项 | boolean | true |
| `defaultOpen` | 是否默认展开下拉菜单 | boolean | - |
| `defaultValue` | 指定默认选中的条目 | string | - |
| `disabled` | 是否禁用 | boolean | false |
| `popupRender` | 自定义下拉框内容 | (originNode: ReactNode) => ReactNode | - |
| `popupMatchSelectWidth` | 下拉菜单和选择器同宽。默认将设置 `min-width`，当值小于选择框宽度时会被忽略。false 时会关闭虚拟滚动 | boolean \ | number |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例]… | function(triggerNode) | () => document.body |
| `notFoundContent` | 当下拉列表为空时显示的内容 | ReactNode | - |
| `open` | 是否展开下拉菜单 | boolean | - |
| `options` | 数据化配置选项内容，相比 jsx 定义会获得更好的渲染性能 | { label, value }\[] | - |
| `placeholder` | 输入框提示 | string | - |
| `showSearch` | 搜索配置 | true \ | [Object](#showsearch) |
| `size` | 控件大小（高 24 / 32 / 40，见 §6.2） | `large` \| `middle` \| `small` | `middle` |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined`（5.13.0+） |
| `status` | 设置校验状态（error 红边 / warning 橙边） | `'error'` \| `'warning'` | -（4.19.0+） |
| `value` | 指定当前选中的条目（受控） | string | - |
| `onSearch` | 搜索补全项的时候调用（点选不触发）；源码主表删除线为笔误，实际经 `showSearch.onSearch` 透传，kit 侧 `SetOnSearch` 可用 | function(value) | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
[closed] ── type / focus+options ──► [open]
[open]   ── select / Esc / blur / outside / empty-options ──► [closed]
输入 ──► onChange + onSearch ──► filterOption ──► 可见 options
选中 ──► 回填 value + onSelect + onChange ──► close
allowClear ──► value="" + onClear + onChange
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| AC-S1 | 输入触发 `onSearch` / `onChange` | 每次有效输入回调；`onSearch` 在搜索路径触发（点选选项不触发 onSearch） |
| AC-S2 | 选建议 | 回填 `value`；触发 `onSelect(value, option)` 与 `onChange`；关闭弹层 |
| AC-S3 | allowClear | 清空为 `""`；`onClear` + `onChange("")`；清除钮无内容时隐藏 |
| AC-S4 | 无匹配 | 过滤后为空：不展示建议项；有 `notFoundContent` 则显示之，否则空面板/关层 |
| AC-S5 | 键盘选中 | 弹层开：↑/↓ 高亮；Enter 选中高亮项；Esc 关闭 |
| AC-S6 | disabled | 不输入、不展开、不回调交互 |
| AC-S7 | 受控 `value` | 键入只上抛 `onChange`，展示值由外部 `SetValue` 写回（`Controlled=true`） |
| AC-S8 | 高度 middle | chrome 高 = Token `controlHeight` = **32**（small=24 / large=40） |
| AC-S9 | 受控 `open` | `SetOpen` 标记受控；空 `options`（过滤后）时 **不展示** 下拉（FAQ：空 options 不误导） |
| AC-S10 | `defaultActiveFirstOption` | 默认 **true**：打开时高亮第一项；false 时初始无高亮 |
| AC-S11 | `filterOption` | 默认 true（label/value 不区分大小写包含）；函数自定义；false 不过滤（由 `onSearch` 供数） |
| AC-S12 | 自定义输入 `children` | 可替换默认 Input（Search / TextArea 等）；尺寸/禁用/值同步到子输入 |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | 触发器 Input 壳（outlined 默认）+ 关闭时仅输入框；Token 色 |
| hover | 触发器边框/底强调；下拉行 hover 底 `controlItemBgHover` |
| focus | 触发器**可见** focus ring + 主色边；弹层打开仍保留 |
| disabled | 触发器降对比不可编辑；不弹层 |
| status=error/warning | 触发器语义色边框；弹层过滤链路不变 |
| 弹层 open | 面板圆角 8 + 内边距 4 + 阴影；行高 32；选中底 `controlItemBgActive`；min-width=触发器宽 |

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
| 角色 | 触发器 `combobox`（`aria-expanded` + `aria-controls`）+ 面板 `listbox` + 行 `option` |
| 标签 | 与 Form.Item label 或 `AriaLabel` 关联；`placeholder` 不作唯一名称 |
| 清除 | 清除钮有可访问名；无内容时隐藏且不可聚焦 |
| 错误 | `status=error` 时触发器暴露 invalid + 错误文案关联 |
| 键盘 | ↑/↓ 移动高亮（`aria-activedescendant`）、Enter 选中、Esc 关闭；分组标题跳过 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 输入/过滤/选中/清除主路径 | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2，含下拉行高 32/圆角 8） | **对等** | P0 L2 |
| 中文 IME 输入（`onChange` 受控，`onSearch` 不拦截组字） | **宿主** | P0 宿主 |
| 空 options + 受控 open 不展示下拉（FAQ 防误导） | **对等** | P0 L1 |
| `backfill` 键盘回填 / `virtual` 大数据 / `popupRender` 自定义壳 | P1 必做 | P1 |
| `getPopupContainer` 宿主挂载 | **映射**宿主容器 | P0 宿主 |
| Semantic classNames/styles + ConfigProvider 全局默认 | kit 语义钩子，随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` / `onChange` | 受控与非受控输入值 |
| `onSearch` | 搜索补全回调（点选不触发） |
| `onSelect` | 选中建议 |
| `disabled` | 禁用 |
| `size` | small / middle / large → 24 / 32 / 40 |
| `variant` | outlined / filled / borderless / underlined |
| `status` | error / warning |
| `open` / `defaultOpen` / `onOpenChange` | 弹层显隐；空 options 不展示 |
| `options` | `{label,value}[]`，支持一层 group（`options` 嵌套） |
| `filterOption` | bool 或函数；默认 true（折叠大小写包含） |
| `defaultActiveFirstOption` | 默认 true |
| `allowClear` / `onClear` | 清除 |
| `notFoundContent` | 无匹配文案（可选；空则不展示空列表误导） |
| `children` | 自定义输入（默认 Input；可 Search / TextArea） |
| `placeholder` | 输入提示 |
| `popupMatchSelectWidth` | 默认 true（弹层 min-width=触发器宽） |
| `loading` | 异步搜索指示（kit 扩展；Ticker 转圈，挂在面板） |
| 官方主路径示例 | 基本使用、自定义选项、自定义输入组件、不区分大小写、查询模式 - 确定类目、查询模式 - 不确定类目、自定义状态、多种形态 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | combobox + listbox；焦点/键盘主路径 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| `backfill` 键盘回填输入框 | P1 必做 |
| `virtual` 虚拟滚动 / 大数据 | P1 必做 |
| `popupRender` 自定义下拉壳 | P1 必做 |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |
| 其余示例 | 自定义清除按钮, 自定义语义结构的样式和类, _semantic.tsx |

### 6.9 验收用例表（可测）

> 测试名建议：`TestAutoComplete_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 AutoComplete 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| AC-01 | L1 | NewAutoComplete 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| AC-02 | L1 | 输入触发 onSearch | 每次有效键入 `onSearch+onChange` 各一次，点选选项不触发 `onSearch` |
| AC-03 | L1 | 点选一条建议 | 回填 value + `onSelect(value,option)+onChange` 各一次并关层 |
| AC-04 | L1 | 有内容时点清除 | 值空 + `onClear+onChange("")`，空时清除钮隐藏 |
| AC-05 | L1 | 输入无匹配词 | 过滤后空行不展示误导行；有 `notFoundContent` 则显示该文案一行 |
| AC-06 | L1 | 弹层开时↑↓+Enter/Esc | ↑↓移动高亮，Enter 选中高亮项回填，Esc 关层不提交 |
| AC-07 | L1 | `disabled=true` 下键入/点击 | 不弹层、不回调、不改值 |
| AC-08 | L1 | 受控 `value` 键入 | 只上抛 `onChange`，展示值等外部 `SetValue` 写回才变 |
| AC-09 | L1 | `size` 三档实测 | 触发器高 small=24 / middle=32 / large=40（±0.5） |
| AC-10 | L1 | 复现官方示例「基本使用」（`basic.tsx`） | 输入 `b`：下拉出现含 `b` 的选项，点选第一项后回填 value 并触发 `onSelect+onChange` 各一次，随即关层 |
| AC-11 | L1 | 复现官方示例「自定义选项」（`options.tsx`） | 自定义 label 节点（含富文本/附加文案）逐行绘制，行高仍 32；点选后回填对应 value，`onSelect` 带回完整 option |
| AC-12 | L1 | 复现官方示例「自定义输入组件」（`custom.tsx`） | `SetChildren` 换 Search/TextArea 作触发器：键入/清除/禁用同步到子输入，弹层过滤与选中行为不变 |
| AC-13 | L1 | 复现官方示例「不区分大小写」（`non-case-sensitive.tsx`） | 输入 `A` 与 `a` 命中同一批选项（`containsFold`），高亮首项（`defaultActiveFirstOption=true`），Enter 选中高亮项 |
| AC-14 | L1 | 复现官方示例「查询模式 - 确定类目」（`certain-category.tsx`） | 分组标题行不可点，组内行右侧显示类目文案（`Extra`）；点选项回填 value，`onSelect` 带回所属 group |
| AC-15 | L1 | 复现官方示例「查询模式 - 不确定类目」（`uncertain-category.tsx`） | 搜索词变化时分组实时重算过滤，无匹配分组整组消失；有命中时 Enter 选中当前高亮项并回填 |
| AC-16 | L1 | 复现官方示例「自定义状态」（`status.tsx`） | `status=error/warning` 时触发器边框走语义色且仍可输入过滤；弹层打开/选中链路不变 |
| AC-17 | L1 | 复现官方示例「多种形态」（`variant.tsx`） | 同值切 outlined/filled/borderless/underlined：§6.5 矩阵 chrome 逐一对上，无残留边框，focus ring 仍可见 |
| AC-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| AC-19 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| AC-20 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| AC-21 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| AC-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| AC-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| AC-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
type AutoCompleteOption struct {
  Value, Label string
  Disabled bool
  Extra string                 // 右侧附加文案（类目 demo）
  Options []AutoCompleteOption // 非空 = group
  LabelNode core.Node          // 可选自定义 label 节点
}

NewAutoComplete(placeholder string, optionValues ...string) *AutoComplete
// optionValues 便捷构造为 []AutoCompleteOption{Value:s}

SetValue(string)                // 受控值；不触发 OnChange（由外部写回）
SetDefaultValue(string)         // 非受控初值
GetValue() string
SetPlaceholder(string)
SetOptions([]AutoCompleteOption)
SetOptionValues(...string)      // 便捷：仅 value 列表
SetDisabled(bool)
SetSize(InputSize)              // small|middle|large → 高 24/32/40
SetVariant(InputVariant)        // outlined|filled|borderless|underlined
SetStatus(InputStatus)          // none|error|warning
SetAllowClear(bool)
SetOpen(bool)                   // 受控弹层；空 options 时仍不展示（FAQ）
SetDefaultOpen(bool)
IsOpen() bool
SetFilterOption(bool)           // false=不过滤，由 OnSearch 供数
SetFilterOptionFunc(func(input string, opt AutoCompleteOption) bool)
SetDefaultActiveFirstOption(bool)
SetNotFoundContent(string)
SetChildren(core.Node)          // 自定义触发输入（默认 Input；可 Search/TextArea）
SetPopupMatchSelectWidth(bool)  // 默认 true：弹层 min-width=触发器宽
SetLoading(bool)                // Ticker 转圈，挂面板（异步搜索指示）
SetFixedWidth(float64)          // 场景定宽
SetOnChange(func(value string))
SetOnSearch(func(value string)) // 点选不触发
SetOnSelect(func(value string, opt AutoCompleteOption))
SetOnOpenChange(func(open bool))
SetOnClear(func())
SetTheme(*Theme) / SetFace(text.Face)
SetAriaLabel(string)
HandleKey(*KeyEvent)            // ↑↓高亮 + Enter选中 + Esc关
AttachTicker(*Tree)             // loading 旋转
Node() core.Node
Input() *Input                  // 触发器（默认或 children 包裝）
Popup() *AnchoredPopup
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled | false |
| Size | middle（高 32） |
| Variant | outlined |
| Status | none |
| AllowClear | false |
| FilterOption | true（containsFold on value/label） |
| DefaultActiveFirstOption | true |
| PopupMatchSelectWidth | true |
| Open | false（非受控） |
| 受控值 | 未 Set 时用 defaultValue 或 `""` |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Column (Wrap，宽=触发器宽)
  ├─ Trigger：Input（默认 outlined，高 24/32/40）| children（Search/TextArea/custom）
  │    └─ Decorated 壳 + Flex(Row)：prefix? · EditableText · clear? · suffix?
  └─ AnchoredPopup (Portal，min-width=触发器宽，见 popupMatchSelectWidth)
       └─ Decorated panel（圆角 8，内边距 4，阴影 boxShadowSecondary）
            ├─ loading spinner?（顶部/居中，Ticker 旋转）
            ├─ group title?（次级文本色，不可点，单行高 32 内左对齐）
            ├─ option rows × N（Pressable，行高 32，padding 5px 12px）
            │    ├─ default：文本 14/lineHeight，超长省略
            │    ├─ active（hover/键盘高亮）：底 controlItemBgHover
            │    ├─ selected：底 controlItemBgActive + 字重 600
            │    └─ disabled：降对比 + 不响应
            └─ empty?：notFoundContent（有则显示一行，否则整层不展示）
```

- 组合 `ui/primitive` + `ui/core` + 已有 `kit.Input`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- loading 跟随 Host Tick；尊重 reduced-motion（可瞬时）。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **AutoComplete 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/auto-complete.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` AutoComplete 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
