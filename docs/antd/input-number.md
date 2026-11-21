# InputNumber 数字输入框
> 来源：[Ant Design 6.5.x InputNumber](https://ant.design/components/input-number)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：通过鼠标或键盘，输入范围内的数值。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

通过鼠标或键盘，输入范围内的数值。

**InputNumber** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 三种大小 | 不同 size 档位 |
| 不可用 | disabled 态 |
| 高精度小数 | 复现「高精度小数」视觉与布局 |
| 格式化展示 | 复现「格式化展示」视觉与布局 |
| 键盘行为 | 复现「键盘行为」视觉与布局 |
| 鼠标滚轮 | 复现「鼠标滚轮」视觉与布局 |
| 形态变体 | variant 线框/填充差异 |
| 拨轮 | 复现「拨轮」视觉与布局 |
| 超出边界 | 复现「超出边界」视觉与布局 |
| 前缀/后缀 | 复现「前缀/后缀」视觉与布局 |
| 自定义状态 | 自定义渲染/插槽外观 |
| 聚焦 | 复现「聚焦」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-
- **版本**：6.0.0

#### `controls`

- **说明**：是否显示增减按钮，也可设置自定义箭头图标
- **类型**：boolean | { upIcon?: React.ReactNode; downIcon?: React.ReactNode; }
- **默认值**：-

#### `disabled`

- **说明**：禁用
- **类型**：boolean
- **默认值**：false

#### `keyboard`

- **说明**：是否启用键盘快捷行为
- **类型**：boolean
- **默认值**：true

#### `max`

- **说明**：最大值
- **类型**：number
- **默认值**：[Number.MAX_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER)

#### `status`

- **说明**：设置校验状态
- **类型**：'error' | 'warning'
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `error` | 错误红语义 |
  | `warning` | 警告橙语义 |

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-
- **版本**：6.0.0

#### `prefix`

- **说明**：带有前缀图标的 input
- **类型**：ReactNode
- **默认值**：-

#### `suffix`

- **说明**：带有后缀图标的 input
- **类型**：ReactNode
- **默认值**：-
- **版本**：5.20.0

#### `size`

- **说明**：输入框大小
- **类型**：`large` | `medium` | `small`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `stringMode`

- **说明**：字符值模式，开启后支持高精度小数。同时 `onChange` 将返回 string 类型
- **类型**：boolean
- **默认值**：false
- **版本**：4.13.0

#### `mode`

- **说明**：展示输入框或拨轮
- **类型**：`'input' | 'spinner'`
- **默认值**：`'input'`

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

#### `bordered`

- **说明**：是否带边框，请使用 `variant` 替代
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

当需要获取标准数值时。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **三种大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **不可用**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **高精度小数**（`digit.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **格式化展示**（`formatter.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **键盘行为**（`keyboard.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **鼠标滚轮**（`change-on-wheel.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **形态变体**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **拨轮**（`spinner.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **超出边界**（`out-of-range.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **前缀/后缀**（`presuffix.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **自定义状态**（`status.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **聚焦**（`focus.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 当前值 |
| `defaultValue` | 非受控默认值 | 初始值 |
| `onChange` | 值变化 | 变化回调 |
| `disabled` | 禁用 | 禁用 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 三种大小 | `size.tsx` | 否 |
| 前置/后置标签 | `addon.tsx` | 是 |
| 不可用 | `disabled.tsx` | 否 |
| 高精度小数 | `digit.tsx` | 否 |
| 格式化展示 | `formatter.tsx` | 否 |
| 键盘行为 | `keyboard.tsx` | 否 |
| 鼠标滚轮 | `change-on-wheel.tsx` | 否 |
| 形态变体 | `variant.tsx` | 否 |
| 拨轮 | `spinner.tsx` | 否 |
| 禁用步进按钮 hover | `disabled-hover-debug.tsx` | 是 |
| Filled Debug | `filled-debug.tsx` | 是 |
| Borderless 高度对齐 | `borderless-height-debug.tsx` | 是 |
| 超出边界 | `out-of-range.tsx` | 否 |
| 前缀/后缀 | `presuffix.tsx` | 否 |
| 自定义状态 | `status.tsx` | 否 |
| 聚焦 | `focus.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 图标按钮 | `controls.tsx` | 是 |
| 反馈后缀调试 | `feedback-suffix-debug.tsx` | 是 |
| _InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| 覆盖组件样式 | `debug-token.tsx` | 是 |

### 2.5 实例方法 / Ref

#### Ref

| 名称 | 说明 | 参数 | 版本 |
| --- | --- | --- | --- |
| blur() | 移除焦点 | - |  |
| focus() | 获取焦点 | (option?: { preventScroll?: boolean, cursor?: 'start' \| 'end' \| 'all' }) | cursor - 5.22.0 |
| nativeElement | 获取原生 DOM 元素 | - | 5.17.3 |

### 2.6 FAQ

## FAQ

### 为何受控模式下，`value` 可以超出 `min` 和 `max` 范围？ {#faq-controlled-range}

在受控模式下，开发者可能自行存储相关数据。如果组件将数据约束回范围内，会导致展示数据与实际存储数据不一致的情况。这使得一些如表单场景存在潜在的数据问题。

### 为何动态修改 `min` 和 `max` 让 `value` 超出范围不会触发 `onChange` 事件？ {#faq-dynamic-range-change}

`onChange` 事件为用户触发事件，自行触发会导致表单库误以为变更来自用户操作。我们以错误样式展示超出范围的数值。

### 为何 `onBlur` 等事件获取不到正确的 value？ {#faq-onblur-value}

InputNumber 的值由内部逻辑封装而成，通过 `onBlur` 等事件获取的 `event.target.value` 仅为 DOM 元素的 `value` 而非 InputNumber 的实际值。例如通过 `formatter` 或者 `decimalSeparator` 更改展示格式，DOM 中得到的就是格式化后的字符串。你总是应该通过 `onChange` 获取当前值。

### 为何 `changeOnWheel` 无法控制鼠标滚轮是否改变数值？ {#faq-change-on-wheel}

> 不建议使用 `type` 属性

InputNumber 组件允许你使用 input 元素的所有属性最终透传至 input 元素，当你传入 `type="number"` 时 input 元素也会添加这个属性，这会使 input 元素触发原生特性（允许鼠标滚轮改变数值），从而导致 `changeOnWheel` 无法控制鼠标滚轮是否改变数值。

### 2.7 组合关系

- **依赖等级 L3**：表单件（无浮层）；复用 `input` 壳 + 右侧步进手柄；先做 `input` 再做本件。
- **Form**：数值 `value`（`stringMode` 走 string），越界受控可展示（FAQ），`status` 由 Item 下发。
- **Space.Compact**：`addon` 已废弃，一律紧凑拼，不自实现。
- **文件归属**：`ui/kit/input-number/`（编辑框 + 步进手柄 + 精度/格式化）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| ~~addonAfter~~ | 带标签的 input，设置后置标签，请使用 Space.Compact 替换 | ReactNode | - | 4.17.0 | × |
| ~~addonBefore~~ | 带标签的 input，设置前置标签，请使用 Space.Compact 替换 | ReactNode | - | 4.17.0 | × |
| changeOnBlur | 是否在失去焦点时，触发 `onChange` 事件（例如值超出范围时，重新限制回范围并触发事件） | boolean | true | 5.11.0 | × |
| changeOnWheel | 允许鼠标滚轮改变数值 | boolean | - | 5.14.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | 6.0.0 | 6.0.0 |
| controls | 是否显示增减按钮，也可设置自定义箭头图标 | boolean \| { upIcon?: React.ReactNode; downIcon?: React.ReactNode; } | - |  | × |
| decimalSeparator | 小数点 | string | - | - | × |
| placeholder | 占位符 | string | - |  | × |
| defaultValue | 初始值 | number | - | - | × |
| disabled | 禁用 | boolean | false | - | × |
| formatter | 指定输入框展示值的格式 | function(value: number \| string, info: { userTyping: boolean, input: string }): string | - |  | × |
| keyboard | 是否启用键盘快捷行为 | boolean | true |  | × |
| max | 最大值 | number | [Number.MAX_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER) | - | × |
| min | 最小值 | number | [Number.MIN_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MIN_SAFE_INTEGER) | - | × |
| parser | 指定从 `formatter` 里转换回数字的方式，和 `formatter` 搭配使用 | function(string): number | - | - | × |
| precision | 数值精度，配置 `formatter` 时会以 `formatter` 为准 | number | - | - | × |
| readOnly | 只读 | boolean | false | - | × |
| status | 设置校验状态 | 'error' \| 'warning' | - |  | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | 6.0.0 | 6.0.0 |
| prefix | 带有前缀图标的 input | ReactNode | - |  | × |
| suffix | 带有后缀图标的 input | ReactNode | - | 5.20.0 | × |
| size | 输入框大小 | `large` \| `medium` \| `small` | - | - | × |
| step | 每次改变步数，可以为小数 | number \| string | 1 | - | × |
| stringMode | 字符值模式，开启后支持高精度小数。同时 `onChange` 将返回 string 类型 | boolean | false | 4.13.0 | × |
| mode | 展示输入框或拨轮 | `'input' \| 'spinner'` | `'input'` |  | × |
| value | 当前值 | number | - | - | × |
| variant | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 | 5.19.0 |
| onChange | 变化回调 | function(value: number \| string \| null) | - | - | × |
| onPressEnter | 按下回车的回调 | function(e) | - | - | × |
| onStep | 点击上下箭头、键盘、滚轮的回调 | (value: number, info: { offset: number, type: 'up' \| 'down', emitter: 'handler' \| 'keydown' \| 'wheel' }) => void | - | 4.7.0 | × |
| ~~bordered~~ | 是否带边框，请使用 `variant` 替代 | boolean | true | - | × |

## Ref

| 名称 | 说明 | 参数 | 版本 |
| --- | --- | --- | --- |
| blur() | 移除焦点 | - |  |
| focus() | 获取焦点 | (option?: { preventScroll?: boolean, cursor?: 'start' \| 'end' \| 'all' }) | cursor - 5.22.0 |
| nativeElement | 获取原生 DOM 元素 | - | 5.17.3 |

### 导入方式

```js
import { InputNumber } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `addonAfter` | 带标签的 input，设置后置标签，请使用 Space.Compact 替换 | ReactNode | - | 4.17.0 |
| `addonBefore` | 带标签的 input，设置前置标签，请使用 Space.Compact 替换 | ReactNode | - | 4.17.0 |
| `changeOnBlur` | 是否在失去焦点时，触发 `onChange` 事件（例如值超出范围时，重新限制回范围并触发事件） | boolean | true | 5.11.0 |
| `changeOnWheel` | 允许鼠标滚轮改变数值 | boolean | - | 5.14.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `controls` | 是否显示增减按钮，也可设置自定义箭头图标 | boolean \| { upIcon?: React.ReactNode; downIcon?: React.ReactNode; } | - | — |
| `decimalSeparator` | 小数点 | string | - | - |
| `placeholder` | 占位符 | string | - | — |
| `defaultValue` | 初始值 | number | - | - |
| `disabled` | 禁用 | boolean | false | - |
| `formatter` | 指定输入框展示值的格式 | function(value: number \| string, info: { userTyping: boolean, input: string }): string | - | — |
| `keyboard` | 是否启用键盘快捷行为 | boolean | true | — |
| `max` | 最大值 | number | [Number.MAX_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER) | - |
| `min` | 最小值 | number | [Number.MIN_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MIN_SAFE_INTEGER) | - |
| `parser` | 指定从 `formatter` 里转换回数字的方式，和 `formatter` 搭配使用 | function(string): number | - | - |
| `precision` | 数值精度，配置 `formatter` 时会以 `formatter` 为准 | number | - | - |
| `readOnly` | 只读 | boolean | false | - |
| `status` | 设置校验状态 | 'error' \| 'warning' | - | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `prefix` | 带有前缀图标的 input | ReactNode | - | — |
| `suffix` | 带有后缀图标的 input | ReactNode | - | 5.20.0 |
| `size` | 输入框大小 | `large` \| `medium` \| `small` | - | - |
| `step` | 每次改变步数，可以为小数 | number \| string | 1 | - |
| `stringMode` | 字符值模式，开启后支持高精度小数。同时 `onChange` 将返回 string 类型 | boolean | false | 4.13.0 |
| `mode` | 展示输入框或拨轮 | `'input' \| 'spinner'` | `'input'` | — |
| `value` | 当前值 | number | - | - |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 |
| `onChange` | 变化回调 | function(value: number \| string \| null) | - | - |
| `onPressEnter` | 按下回车的回调 | function(e) | - | - |
| `onStep` | 点击上下箭头、键盘、滚轮的回调 | (value: number, info: { offset: number, type: 'up' \| 'down', emitter: 'handler' \| 'keydown' \| 'wheel' }) => void | - | 4.7.0 |
| `bordered` | 是否带边框，请使用 `variant` 替代 | boolean | true | - |
| `blur` | 移除焦点 | — | — | — |
| `focus` | 获取焦点 | (option?: { preventScroll?: boolean, cursor?: 'start' \| 'end' \| 'all' }) | — | cursor - 5.22.0 |
| `nativeElement` | 获取原生 DOM 元素 | — | — | 5.17.3 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **InputNumber** 的验收清单：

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
11. **示例矩阵**：官方非 debug **14** 个：P0 **8**（§6.8 主路径）+ P1 **6**（拨轮/越界/前后缀/状态/聚焦/语义结构）；debug 8 个不验收（含未索引 `feedback-suffix-debug.tsx`）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/input-number
- 中文文档：https://ant.design/components/input-number-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/input-number
- 驱动 gpui kit：`input-number`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **InputNumber** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/input-number/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（InputNumber）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（InputNumber）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：通过鼠标或键盘，输入范围内的数值。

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
| 默认控件宽 | **90** | 组件 Token `controlWidth`（antd `style/token.ts`） |
| 步进手柄宽 | **≈22** | `controlHeightSM − 2×lineWidth`（≈ handleWidth） |
| 手柄图标字号 | **7** | `handleFontSize`（= fontSize/2；自定义 up/down 图标槽字号） |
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

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据录入**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `changeOnBlur` | 是否在失去焦点时，触发 `onChange` 事件（例如值超出范围时，重新限制回范围并触发事件） | boolean | true |
| `changeOnWheel` | 允许鼠标滚轮改变数值 | boolean | - |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `controls` | 是否显示增减按钮，也可设置自定义箭头图标 | boolean \ | { upIcon?: React.ReactNode; downIcon?: React.ReactNode; } |
| `decimalSeparator` | 小数点 | string | - |
| `placeholder` | 占位符 | string | - |
| `defaultValue` | 初始值 | number | - |
| `disabled` | 禁用 | boolean | false |
| `formatter` | 指定输入框展示值的格式 | function(value: number \ | string, info: { userTyping: boolean, input: string }): string |
| `keyboard` | 是否启用键盘快捷行为 | boolean | true |
| `max` | 最大值 | number | [Number.MAX_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER) |
| `min` | 最小值 | number | [Number.MIN_SAFE_INTEGER](https://developer.mozilla.org/zh-CN/docs/Web/JavaScript/Reference/Global_Objects/Number/MIN_SAFE_INTEGER) |
| `parser` | 指定从 `formatter` 里转换回数字的方式，和 `formatter` 搭配使用 | function(string): number | - |
| `precision` | 数值精度，配置 `formatter` 时会以 `formatter` 为准 | number | - |
| `readOnly` | 只读 | boolean | false |
| `status` | 设置校验状态 | 'error' \ | 'warning' |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
value
  up/down / 键↑↓ ──► ±step 夹紧 min/max ──► onChange
  输入 ──► 失焦校验/修正
  controls=false ──► 无按钮
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| INN-S1 | 点上 | +step |
| INN-S2 | 点下到 min | 夹紧 min |
| INN-S3 | max 再上 | 不变 |
| INN-S4 | precision=2 | 两位小数 |
| INN-S5 | keyboard 下 | -step |
| INN-S6 | disabled | 不改 |
| INN-S7 | controls=false | 无加减钮 |
| INN-S8 | 高度 middle | 32 |
| INN-S9 | 受控 value | 外部优先 |
| INN-S10 | step=0.1 | 按 0.1 步进 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | Input 壳（outlined 默认，宽 90）+ 右侧步进手柄（宽≈22，上下两区）；Token 色 |
| hover | 边框强调 + 手柄显现（`handleVisible=auto` 时）；手柄 hover 字走 `handleHoverColor` |
| focus | **可见** focus ring + 主色边；↑/↓ 仍可步进 |
| disabled | 降对比；手柄不可点且无 hover |
| status=error/warning | 语义色边框；越界值红字展示但不截断（受控可越界 FAQ） |
| `controls=false` | 无手柄纯输入；`mode=spinner` 拨轮结构可简 |

**variant 矩阵（`variant` × chrome，L2，与 Input 同规则）：**

| variant | 填充 | 边框 | focus | 备注 |
| --- | --- | --- | --- | --- |
| `outlined`（默认） | `colorBgContainer` | 1px `colorBorder` 全边框 | 主色边 + 可见 ring | 默认 |
| `filled` | `colorFillAlter` 浅底 + 手柄 `filledHandleBg` | 无/弱边框 | 主色边 + ring | 浅底形态 |
| `borderless` | 透明 | 无 | 仅 ring 可见 | 高度仍按档对齐 |
| `underlined` | 透明 | 仅底边 1px `colorBorder` | 底边走主色 | 底边线形态 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | `spinbutton`（`aria-valuemin`/`max`/`now`）+ 手柄按钮可访问名（上/下） |
| 标签 | 与 Form.Item label 或 `AriaLabel` 关联；`placeholder` 不作唯一名称 |
| 错误 | `status=error`/越界红字时暴露 invalid + 文案关联 |
| 键盘 | ↑/↓（`keyboard=true`）步进；Enter 触发 `onPressEnter`；手柄可聚焦激活 |
| 禁用 | `disabled` 不改值；`readOnly` 可聚焦不可改 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 步进/输入/精度/格式化主路径 | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2：宽 90/手柄 22/字号 7） | **对等** | P0 L2 |
| 高精度 `stringMode`（`digit.tsx` 字符串读写，步进仍数值） | **对等** | P0 L1 |
| `formatter`/`parser`（千分位/货币前后缀展示与回解析） | **对等** | P0 L1 |
| 前后置 addon（废弃，一律 `Space.Compact` 拼） | **映射**紧凑拼 | P1 |
| `controls` 自定义图标/`mode=spinner`/越界红字完整视觉 | P0 给 API，完整视觉 P1必做 | P0 API / P1 视觉 |
| Semantic classNames/styles + ConfigProvider 全局默认 | kit 语义钩子，随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` / `onChange` | 受控与非受控；步进/输入只经 `onChange` 上抛 |
| `min` / `max` / `step` | 步进夹紧；默认 step=1；受控展示可越界（见 FAQ） |
| `precision` | 小数位；与 step 共同决定展示 |
| `controls` | 默认 true 显示加减钮；false 隐藏（INN-S7）；`{upIcon, downIcon}` 自定义图标 P0，图标槽宽 ≈22、手柄字号 7（= fontSize/2，见 §6.2 `handleWidth` / `handleFontSize`） |
| `keyboard` | 默认 true；↑/↓ 步进 |
| `changeOnWheel` | 聚焦时滚轮步进（`change-on-wheel.tsx`） |
| `changeOnBlur` | 默认 true；失焦夹紧并可能触发 `onChange` |
| `disabled` / `readOnly` | 禁用不可改；只读可聚焦不可改 |
| `size` | small / middle(medium) / large → 高 24/32/40 |
| `variant` | outlined / filled / borderless / underlined |
| `status` | error / warning 语义边框 |
| `mode` | `input`（默认）\|`spinner`；spinner 结构可简，API 必有 |
| `stringMode` | 高精度小数路径（`digit.tsx`）；string 版 Set/Get/OnChange（§6.10）；步进仍走数值逻辑 |
| `formatter` / `parser` | 格式化展示与回解析（`formatter.tsx`） |
| `placeholder` | 空值占位 |
| `onStep` / `onPressEnter` | 步进来源回调；Enter |
| 官方主路径示例 | 基本、三种大小、不可用、高精度小数、格式化展示、键盘行为、鼠标滚轮、形态变体 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | role≈spinbutton/textbox；status=error 暴露 invalid |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |
| 前缀/后缀 / addon（Space.Compact 替代） | P1 必做 |
| 超出边界错误态完整 demo | P1 必做 |
| 其余示例 | 拨轮（`spinner.tsx`，`mode` API P0，完整拨轮视觉 P1）、超出边界、前缀/后缀、自定义状态、聚焦、自定义语义结构的样式和类 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestInputNumber_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 InputNumber 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| INN-01 | L1 | NewInputNumber 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| INN-02 | L1 | 点上 | +step |
| INN-03 | L1 | 点下到 min | 夹紧 min |
| INN-04 | L1 | max 再上 | 不变 |
| INN-05 | L1 | precision=2 | 两位小数 |
| INN-06 | L1 | keyboard 下 | -step |
| INN-07 | L1 | disabled | 不改 |
| INN-08 | L1 | controls=false | 无加减钮 |
| INN-09 | L1 | 高度 middle | 32 |
| INN-10 | L1 | 受控 value | 外部优先 |
| INN-11 | L1 | step=0.1 | 按 0.1 步进 |
| INN-12 | L1 | 复现官方示例「基本」（`basic.tsx`） | `StepUp` 一次 +1 并 `OnChange`；`SetMin/Max` 夹紧后 `DisplayText` 同值 |
| INN-13 | L1 | 复现官方示例「三种大小」（`size.tsx`） | 三档实测高 24/32/40（±0.5），手柄宽≈22 不随档变 |
| INN-14 | L1 | 复现官方示例「不可用」（`disabled.tsx`） | `SetDisabled(true)`：点手柄/键入/滚轮均不改值不出 `OnChange` |
| INN-15 | L1 | 复现官方示例「高精度小数」（`digit.tsx`） | `SetStringMode(true)` + `SetStringValue("0.1")` 步进 0.1 无浮点丢位，`OnChangeString` 回 string |
| INN-16 | L1 | 复现官方示例「格式化展示」（`formatter.tsx`） | `SetFormatter` 千分位展示（如 `1,000`），`parser` 回解析后 `GetValue()==1000` |
| INN-17 | L1 | 复现官方示例「键盘行为」（`keyboard.tsx`） | 聚焦后 ↑ +step / ↓ -step 各一次并 `OnStep(emitter=keydown)`；`SetKeyboard(false)` 则不动 |
| INN-18 | L1 | 复现官方示例「鼠标滚轮」（`change-on-wheel.tsx`） | `SetChangeOnWheel(true)` 聚焦滚轮步进；关闭则滚轮不改值 |
| INN-19 | L1 | 复现官方示例「形态变体」（`variant.tsx`） | 同值切 outlined/filled/borderless/underlined：§6.5 矩阵逐一对上，手柄底同步变 |
| INN-20 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| INN-21 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| INN-22 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| INN-23 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| INN-24 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| INN-25 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| INN-26 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约，实现可微调命名但语义不可丢。

```text
NewInputNumber() *InputNumber
NewInputNumberValue(defaultValue float64) *InputNumber   // 糖：defaultValue

// 值（数值版）
SetValue(float64)                 // 受控写回 / 非受控赋值；不触发 onChange
SetDefaultValue(float64)
GetValue() float64
SetControlled(bool)
// 值（stringMode 高精度版：SetStringMode(true) 后用这组读写，onChange 回 string）
SetStringValue(string)
GetStringValue() string
SetStringDefaultValue(string)
SetOnChangeString(func(string))
// 步进
SetMin/SetMax/SetStep(float64)
SetPrecision(int)                 // <0 表示未设置
StepUp() / StepDown()             // 等价 handler；夹紧 + onChange + onStep
// 行为
SetControls(bool)                 // 默认 true
SetUpIcon(core.Node) / SetDownIcon(core.Node)  // controls 自定义图标（P0；槽宽 ≈22）
SetKeyboard(bool)                 // 默认 true
SetChangeOnWheel(bool)
SetChangeOnBlur(bool)             // 默认 true
SetDisabled(bool) / SetReadOnly(bool)
SetSize(InputSize)                // small|middle|large
SetVariant(InputVariant)          // outlined|filled|borderless|underlined
SetStatus(InputStatus)            // none|error|warning
SetMode(InputNumberMode)          // input|spinner
SetStringMode(bool)
SetFormatter(fn) / SetParser(fn)
SetPlaceholder(string)
SetOnChange(func(float64))
SetOnStep(func(v float64, info InputNumberStepInfo))
SetOnPressEnter(func(float64))
// 主题 / a11y / 挂树
SetTheme(*Theme) / SetFace / Style
SetAriaLabel(string)
SetFixedSize(w, h float64)
Node() / ChromeNode() / Editor()
HandleKey(*KeyEvent)              // ↑↓ 步进（keyboard）
HandleScroll(*ScrollEvent)        // changeOnWheel
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Value | 无 / NaN 语义空；`NewInputNumberValue(v)` 设 defaultValue |
| Min / Max | ±1e15 量级安全范围（对齐 MAX_SAFE_INTEGER 意图） |
| Step | 1 |
| Precision | 未设置 |
| Controls / Keyboard / ChangeOnBlur | true |
| ChangeOnWheel | false |
| Disabled / ReadOnly / Controlled / StringMode | false |
| Size | middle（antd medium） |
| Variant | outlined |
| Status | none |
| Mode | input |
| Width | controlWidth ≈ 90 |

### 6.11 结构与绘制分层（实现提示）

```text
Field / Selector
  ├─ prefix?
  ├─ editable / display value
  ├─ clear? / suffix?
  └─ Portal popup? (list/panel)
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **InputNumber 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/input-number.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` InputNumber 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
