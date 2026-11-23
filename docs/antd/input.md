# Input 输入框
> 来源：[Ant Design 6.5.x Input](https://ant.design/components/input)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：通过鼠标或键盘输入内容，是最基础的表单域的包装。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-23 已实现标绿）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件**已实现并 v2 验收标绿**（第二十五个 🟩，F3 开门件）——实现为**声明式** `Input`/`InputTextArea`/`InputSearch`/`InputPassword`/`InputOTP`/`InputGroup`（`examples/kit/input/spec.json` v2 三块为验收真源）；旧 v1 时代的实现/验收描述一律作废不执行。挂账差异见 spec.json `differences` DIFF-001..007（Form.Item F5/addon deprecated/bordered deprecated/clear 图标命中/classNames C11/web 专属/OTP formatter）。

## 1. 控件外观
### 1.1 基础形态

通过鼠标或键盘输入内容，是最基础的表单域的包装。

**Input** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本使用 | 复现「基本使用」视觉与布局 |
| 三种大小 | 不同 size 档位 |
| 形态变体 | variant 线框/填充差异 |
| 紧凑模式 | 复现「紧凑模式」视觉与布局 |
| 搜索框 | 带搜索框外观 |
| 搜索框 loading | 带搜索框外观 |
| 文本域 | 复现「文本域」视觉与布局 |
| 适应文本高度的文本域 | 复现「适应文本高度的文本域」视觉与布局 |
| 一次性密码框 | 复现「一次性密码框」视觉与布局 |
| 输入时格式化展示 | 复现「输入时格式化展示」视觉与布局 |
| 前缀和后缀 | 复现「前缀和后缀」视觉与布局 |
| 密码框 | 复现「密码框」视觉与布局 |
| 带移除图标 | icon 与文本混排 |
| 带字数提示 | 复现「带字数提示」视觉与布局 |
| = 5.10.0">定制计数能力 | 复现「= 5.10.0">定制计数能力」视觉与布局 |
| 自定义状态 | 自定义渲染/插槽外观 |
| 聚焦 | 复现「聚焦」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：可以点击清除图标删除内容
- **类型**：boolean | { clearIcon: ReactNode, disabled?: boolean }
- **默认值**：-
- **版本**：disabled: 6.4.0

#### `bordered`

- **说明**：是否有边框, 请使用 `variant` 替换
- **类型**：boolean
- **默认值**：true
- **版本**：4.5.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `variant` | 官方取值 `variant` |

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-
- **版本**：5.4.0

#### `count`

- **说明**：字符计数配置
- **类型**：[CountConfig](#countconfig)
- **默认值**：-
- **版本**：5.10.0

#### `disabled`

- **说明**：是否禁用状态，默认为 false
- **类型**：boolean
- **默认值**：false

#### `prefix`

- **说明**：带有前缀图标的 input
- **类型**：ReactNode
- **默认值**：-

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
- **版本**：5.4.0

#### `size`

- **说明**：控件大小。注：标准表单内的输入框大小限制为 `medium`
- **类型**：`large` | `medium` | `small`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |
  | `medium` | 中尺寸（默认节奏） |
  | `small` | 小尺寸（更紧凑） |

#### `suffix`

- **说明**：带有后缀图标的 input
- **类型**：ReactNode
- **默认值**：-

#### `type`

- **说明**：声明 input 类型，同原生 input 标签的 type 属性，见：[MDN](https://developer.mozilla.org/zh-CN/docs/Web/HTML/Element/input#属性)(请直接使用 `Input.TextArea` 代替 `type="textarea"`)
- **类型**：string
- **默认值**：`text`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `Input.TextArea` | 官方取值 `Input.TextArea` |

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

#### `loading`

- **说明**：搜索 loading
- **类型**：boolean
- **默认值**：false

#### `onSearch`

- **说明**：点击搜索图标、清除图标，或按下回车键时的回调
- **类型**：function(value, event, { source: "input" | "clear" })
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `input` | 官方取值 `input` |
  | `clear` | 官方取值 `clear` |

#### `searchIcon`

- **说明**：自定义搜索图标
- **类型**：ReactNode
- **默认值**：-
- **版本**：6.4.0

#### `autoComplete`

- **说明**：输入元素的 autocomplete 属性，例如 `one-time-code` 可用于 OTP 自动填充
- **类型**：string
- **默认值**：-
- **版本**：6.3.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `one-time-code` | 官方取值 `one-time-code` |

#### `formatter`

- **说明**：格式化展示，留空字段会被 ` ` 填充
- **类型**：(value: string) => string
- **默认值**：-

#### `mask`

- **说明**：自定义展示，和 `formatter` 的区别是不会修改原始值
- **类型**：boolean | string
- **默认值**：`false`
- **版本**：`5.17.0`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `formatter` | 官方取值 `formatter` |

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

- 需要用户输入表单域内容时。
- 提供组合型输入框，带搜索的输入框，还可以进行大小选择。

### 2.2 核心功能（按官方示例拆解）

1. **基本使用**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **三种大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **形态变体**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **紧凑模式**（`compact-style.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **搜索框**（`search-input.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **搜索框 loading**（`search-input-loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **文本域**（`textarea.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **适应文本高度的文本域**（`autosize-textarea.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **一次性密码框**（`otp.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **输入时格式化展示**（`tooltip.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **前缀和后缀**（`presuffix.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **密码框**（`password-input.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **带移除图标**（`allowClear.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **带字数提示**（`show-count.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **= 5.10.0">定制计数能力**（`advance-count.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
16. **自定义状态**（`status.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
17. **聚焦**（`focus.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
18. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 输入框内容 |
| `defaultValue` | 非受控默认值 | 输入框默认内容 |
| `onChange` | 值变化 | 输入框内容变化时的回调 |
| `disabled` | 禁用 | 是否禁用状态，默认为 false |
| `loading` | 加载中 | 搜索 loading |
| `onSearch` | 搜索回调 | 点击搜索图标、清除图标，或按下回车键时的回调 |
| `onClear` | 清除 | 按下清除按钮的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本使用 | `basic.tsx` | 否 |
| 三种大小 | `size.tsx` | 否 |
| 形态变体 | `variant.tsx` | 否 |
| 面性变体 Debug | `filled-debug.tsx` | 是 |
| 前置/后置标签 | `addon.tsx` | 是 |
| 紧凑模式 | `compact-style.tsx` | 否 |
| 输入框组合 | `group.tsx` | 是 |
| 搜索框 | `search-input.tsx` | 否 |
| 搜索框 loading | `search-input-loading.tsx` | 否 |
| 文本域 | `textarea.tsx` | 否 |
| 适应文本高度的文本域 | `autosize-textarea.tsx` | 否 |
| 一次性密码框 | `otp.tsx` | 否 |
| 输入时格式化展示 | `tooltip.tsx` | 否 |
| 前缀和后缀 | `presuffix.tsx` | 否 |
| 密码框 | `password-input.tsx` | 否 |
| 带移除图标 | `allowClear.tsx` | 否 |
| 带字数提示 | `show-count.tsx` | 否 |
| = 5.10.0">定制计数能力 | `advance-count.tsx` | 否 |
| 自定义状态 | `status.tsx` | 否 |
| 聚焦 | `focus.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| Style Debug | `borderless-debug.tsx` | 是 |
| 文本对齐 | `align.tsx` | 是 |
| 文本域 | `textarea-resize.tsx` | 是 |
| debug 前置/后置标签 | `debug-addon.tsx` | 是 |
| debug token | `component-token.tsx` | 是 |

### 2.6 FAQ

## FAQ

### 为什么我动态改变 `prefix/suffix/showCount` 时，Input 会失去焦点？ {#faq-lose-focus}

当 Input 动态添加或者删除 `prefix/suffix/showCount` 时，React 会重新创建 DOM 结构而新的 input 是没有焦点的。你可以预设一个空的 `` 来保持 DOM 结构不变：

```jsx
const suffix = condition ?  : ;

;
```

### 为何 TextArea 受控时，`value` 可以超过 `maxLength`？ {#faq-textarea-exceed-max}

受控时，组件应该按照受控内容展示，这是为了防止在表单组件内使用时显示值和提交值不一致的问题。

### 2.7 组合关系

- **依赖等级 L3**：表单件（无浮层）；最基础录入件，被 `form`/`auto-complete`/`date-picker` 复用；先做本件再做上层。
- **Form**：`value`/`onChange` 直绑；`status` 由 Item 下发；`maxLength` 受控可超长展示（FAQ）。
- **Space.Compact**：`addonBefore/After` 已废弃，一律 `<Space.Compact>{addon}<Input/>…</Space.Compact>` 紧凑拼。
- **文件归属**：`ui/kit/input/`（单行 + Search + TextArea + Password，OTP 本阶段一次做完）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Input

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| ~~addonAfter~~ | 带标签的 input，设置后置标签，请使用 Space.Compact 替换 | ReactNode | - |  | × |
| ~~addonBefore~~ | 带标签的 input，设置前置标签，请使用 Space.Compact 替换 | ReactNode | - |  | × |
| allowClear | 可以点击清除图标删除内容 | boolean \| { clearIcon: ReactNode, disabled?: boolean } | - | disabled: 6.4.0 | 5.15.0 |
| ~~bordered~~ | 是否有边框, 请使用 `variant` 替换 | boolean | true | 4.5.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-input), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-input), string> | - | 5.4.0 | 5.7.0 |
| count | 字符计数配置 | [CountConfig](#countconfig) | - | 5.10.0 | × |
| defaultValue | 输入框默认内容 | string | - |  | × |
| disabled | 是否禁用状态，默认为 false | boolean | false | - | × |
| id | 输入框的 id | string | - |  | × |
| maxLength | 最大长度 | number | - |  | × |
| prefix | 带有前缀图标的 input | ReactNode | - |  | × |
| showCount | 是否展示字数 | boolean \| { formatter: (info: { value: string, count: number, maxLength?: number }) => ReactNode } | false | 4.18.0 info.value: 4.23.0 | × |
| status | 设置校验状态 | 'error' \| 'warning' | - | 4.19.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-input), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-input), CSSProperties> | - | 5.4.0 | 5.7.0 |
| size | 控件大小。注：标准表单内的输入框大小限制为 `medium` | `large` \| `medium` \| `small` | - |  | × |
| suffix | 带有后缀图标的 input | ReactNode | - |  | × |
| type | 声明 input 类型，同原生 input 标签的 type 属性，见：[MDN](https://developer.mozilla.org/zh-CN/docs/Web/HTML/Element/input#属性)(请直接使用 `Input.TextArea` 代替 `type="textarea"`) | string | `text` |  | × |
| value | 输入框内容 | string | - |  | × |
| variant | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 | 5.19.0 |
| onChange | 输入框内容变化时的回调 | function(e) | - |  | × |
| onPressEnter | 按下回车的回调 | function(e) | - |  | × |
| onClear | 按下清除按钮的回调 | () => void | - | 5.20.0 | × |

> 如果 `Input` 在 `Form.Item` 内，并且 `Form.Item` 设置了 `id` 属性，则 `value` `defaultValue` 和 `id` 属性会被自动设置。

Input 的其他属性和 React 自带的 [input](https://zh-hans.react.dev/reference/react-dom/components/input) 一致。

#### CountConfig

```tsx
interface CountConfig {
  // 最大字符数，不同于原生 `maxLength`，超出后标红但不会截断
  max?: number;
  // 自定义字符计数，例如标准 emoji 长度大于 1，可以自定义计数策略将其改为 1
  strategy?: (value: string) => number;
  // 同 `showCount`
  show?: boolean | ((args: { value: string; count: number; maxLength?: number }) => ReactNode);
  // 当字符数超出 `count.max` 时的自定义裁剪逻辑，不配置时不进行裁剪
  exceedFormatter?: (value: string, config: { max: number }) => string;
}
```

### Input.TextArea

同 Input 属性，外加：

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| autoSize | 自适应内容高度，可设置为 true \| false 或对象：{ minRows: 2, maxRows: 6 } | boolean \| object | false |  | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-textarea), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-textarea), string> | - | 5.4.0 | 5.15.0 |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-textarea) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-textarea) , CSSProperties> | - | 5.4.0 | 5.15.0 |

`Input.TextArea` 的其他属性和浏览器自带的 [textarea](https://developer.mozilla.org/en-US/docs/Web/HTML/Element/textarea) 一致。

### Input.Search

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-search), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-search), string> | - | 6.0.0 | 6.0.0 |
| enterButton | 是否有确认按钮，可设为按钮文字。该属性会与 `addonAfter` 冲突。 | ReactNode | false |  | × |
| loading | 搜索 loading | boolean | false |  | × |
| onSearch | 点击搜索图标、清除图标，或按下回车键时的回调 | function(value, event, { source: "input" \| "clear" }) | - |  | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-search) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-search) , CSSProperties> | - | 6.0.0 | 6.0.0 |
| searchIcon | 自定义搜索图标 | ReactNode | - | 6.4.0 | 6.4.0 |

其余属性和 Input 一致。

### Input.Password

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| classNames | 语义化结构 class | Record<[SemanticDOM](#semantic-password), string> | - | 5.4.0 | 6.4.0 |
| iconRender | 自定义切换按钮 | (visible) => ReactNode | (visible) => (visible ? &lt;EyeOutlined /> : &lt;EyeInvisibleOutlined />) | 4.3.0 | 6.4.0 |
| styles | 语义化结构 style | Record<[SemanticDOM](#semantic-password), CSSProperties> | - | 5.4.0 | 6.4.0 |
| visibilityToggle | 是否显示切换按钮或者控制密码显隐 | boolean \| [VisibilityToggle](#visibilitytoggle) | true |  | × |
### Input.OTP

`5.16.0` 新增。

> 开发者注意事项：
>
> 当 `mask` 属性的类型为 string 时，我们强烈推荐接收单个字符或单个 emoji，如果传入多个字符或多个 emoji，则会在控制台抛出警告。

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| autoComplete | 输入元素的 autocomplete 属性，例如 `one-time-code` 可用于 OTP 自动填充 | string | - | 6.3.0 | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-otp), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-otp), string> | - | 6.0.0 | 6.0.0 |
| defaultValue | 默认值 | string | - |  | × |
| disabled | 是否禁用 | boolean | false |  | × |
| formatter | 格式化展示，留空字段会被 ` ` 填充 | (value: string) => string | - |  | × |
| separator | 分隔符，在指定索引的输入框后渲染分隔符 | ReactNode \|((i: number) => ReactNode) | - | 5.24.0 | × |
| mask | 自定义展示，和 `formatter` 的区别是不会修改原始值 | boolean \| string | `false` | `5.17.0` | × |
| length | 输入元素数量 | number | 6 |  | × |
| status | 设置校验状态 | 'error' \| 'warning' | - |  | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-otp) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-otp) , CSSProperties> | - | 6.0.0 | 6.0.0 |
| size | 输入框大小 | `small` \| `medium` \| `large` | `medium` |  | × |
| variant | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | `underlined`: 5.24.0 | × |
| value | 输入框内容 | string | - |  | × |
| onChange | 当输入框内容全部填充时触发回调 | (value: string) => void | - |  | × |
| onInput | 输入值变化时触发的回调 | (value: string[]) => void | - | `5.22.0` | × |

#### VisibilityToggle

| 参数            | 说明                      | 类型              | 默认值 | 版本  |
| --------------- | ------------------------- | ----------------- | ------ | ----- |
| tabIndex        | 设置切换按钮的 `tabIndex` | number            | 0      | 6.5.0 |
| visible         | 用于手动控制密码显隐      | boolean           | false  | 4.24  |
| onVisibleChange | 显隐密码的回调            | (visible) => void | -      | 4.24  |

#### Input Methods

| 名称 | 说明 | 参数 | 版本 |
| --- | --- | --- | --- |
| blur | 取消焦点 | - |  |
| focus | 获取焦点 | (option?: { preventScroll?: boolean, cursor?: 'start' \| 'end' \| 'all' }) | option - 4.10.0 |
### 导入方式

```js
import { Input } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `addonAfter` | 带标签的 input，设置后置标签，请使用 Space.Compact 替换 | ReactNode | - | — |
| `addonBefore` | 带标签的 input，设置前置标签，请使用 Space.Compact 替换 | ReactNode | - | — |
| `allowClear` | 可以点击清除图标删除内容 | boolean \| { clearIcon: ReactNode, disabled?: boolean } | - | disabled: 6.4.0 |
| `bordered` | 是否有边框, 请使用 `variant` 替换 | boolean | true | 4.5.0 |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | 5.4.0 |
| `count` | 字符计数配置 | [CountConfig](#countconfig) | - | 5.10.0 |
| `defaultValue` | 输入框默认内容 | string | - | — |
| `disabled` | 是否禁用状态，默认为 false | boolean | false | - |
| `id` | 输入框的 id | string | - | — |
| `maxLength` | 最大长度 | number | - | — |
| `prefix` | 带有前缀图标的 input | ReactNode | - | — |
| `showCount` | 是否展示字数 | boolean \| { formatter: (info: { value: string, count: number, maxLength?: number }) => ReactNode } | false | 4.18.0 info.value: 4.23.0 |
| `status` | 设置校验状态 | 'error' \| 'warning' | - | 4.19.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | 5.4.0 |
| `size` | 控件大小。注：标准表单内的输入框大小限制为 `medium` | `large` \| `medium` \| `small` | - | — |
| `suffix` | 带有后缀图标的 input | ReactNode | - | — |
| `type` | 声明 input 类型，同原生 input 标签的 type 属性，见：[MDN](https://developer.mozilla.org/zh-CN/docs/Web/HTML/Element/input#属性)(请直接使用 `Input.TextArea` 代替 `type="textarea"`) | string | `text` | — |
| `value` | 输入框内容 | string | - | — |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 |
| `onChange` | 输入框内容变化时的回调 | function(e) | - | — |
| `onPressEnter` | 按下回车的回调 | function(e) | - | — |
| `onClear` | 按下清除按钮的回调 | () => void | - | 5.20.0 |
| `autoSize` | 自适应内容高度，可设置为 true \| false 或对象：{ minRows: 2, maxRows: 6 } | boolean \| object | false | — |
| `enterButton` | 是否有确认按钮，可设为按钮文字。该属性会与 `addonAfter` 冲突。 | ReactNode | false | — |
| `loading` | 搜索 loading | boolean | false | — |
| `onSearch` | 点击搜索图标、清除图标，或按下回车键时的回调 | function(value, event, { source: "input" \| "clear" }) | - | — |
| `searchIcon` | 自定义搜索图标 | ReactNode | - | 6.4.0 |
| `iconRender` | 自定义切换按钮 | (visible) => ReactNode | (visible) => (visible ? <EyeOutlined /> : <EyeInvisibleOutlined />) | 4.3.0 |
| `visibilityToggle` | 是否显示切换按钮或者控制密码显隐 | boolean \| [VisibilityToggle](#visibilitytoggle) | true | — |
| `autoComplete` | 输入元素的 autocomplete 属性，例如 `one-time-code` 可用于 OTP 自动填充 | string | - | 6.3.0 |
| `formatter` | 格式化展示，留空字段会被 ` ` 填充 | (value: string) => string | - | — |
| `separator` | 分隔符，在指定索引的输入框后渲染分隔符 | ReactNode \|((i: number) => ReactNode) | - | 5.24.0 |
| `mask` | 自定义展示，和 `formatter` 的区别是不会修改原始值 | boolean \| string | `false` | `5.17.0` |
| `length` | 输入元素数量 | number | 6 | — |
| `onInput` | 输入值变化时触发的回调 | (value: string[]) => void | - | `5.22.0` |
| `tabIndex` | 设置切换按钮的 `tabIndex` | number | 0 | 6.5.0 |
| `visible` | 用于手动控制密码显隐 | boolean | false | 4.24 |
| `onVisibleChange` | 显隐密码的回调 | (visible) => void | - | 4.24 |
| `blur` | 取消焦点 | — | — | — |
| `focus` | 获取焦点 | (option?: { preventScroll?: boolean, cursor?: 'start' \| 'end' \| 'all' }) | — | option - 4.10.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Input** 的验收清单：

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
11. **示例矩阵**：官方非 debug **18** 个：P0 **8**（§6.8 主路径）+ P1 **10**（密码/前后缀/计数/状态等）；debug 8 个不验收。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/input
- 中文文档：https://ant.design/components/input-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/input
- 驱动 gpui kit：`input`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Input** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/input/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Input）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Input）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：通过鼠标或键盘输入内容，是最基础的表单域的包装。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 控件高度 middle | **32** | `controlHeight` |
| 控件高度 small | **24** | `controlHeightSM` |
| 控件高度 large | **40** | `controlHeightLG` |
| 字号 middle | **14** | `fontSize`（`inputFontSize`） |
| 圆角 | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |
| paddingInline middle | **≈11** | `paddingSM−lineWidth`（`paddingInline`） |
| 前后缀间距 `inputAffixPadding` | **4** | `paddingXXS`（prefix/suffix 与文本 gap≈6 含此） |
| addon 背景 | `colorFillAlter` | `addonBg`（废弃 addon 经 `Space.Compact` 拼，不自绘） |
| 清除图标 | 有内容时显，空隐藏 | 点击走 `onChange("")` + `onClear`（§6.4 INP-S2） |
| TextArea 最小高 | **rows×行高 + 纵向 padding**（示例 rows=4） | `rows`（<2 回落 3）；`autoSize{minRows,maxRows}` 钳高 |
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
| `allowClear` | 可以点击清除图标删除内容 | boolean \ | { clearIcon: ReactNode, disabled?: boolean } |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-input)… | (info: { props })=> Record<[SemanticDOM](#semantic-input), string> |
| `count` | 字符计数配置 | [CountConfig](#countconfig) | - |
| `defaultValue` | 输入框默认内容 | string | - |
| `disabled` | 是否禁用状态，默认为 false | boolean | false |
| `id` | 输入框的 id | string | - |
| `maxLength` | 最大长度 | number | - |
| `prefix` | 带有前缀图标的 input | ReactNode | - |
| `showCount` | 是否展示字数 | boolean \ | { formatter: (info: { value: string, count: number, maxLength?: number }) => ReactNode } |
| `status` | 设置校验状态 | 'error' \ | 'warning' |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-input)… | (info: { props })=> Record<[SemanticDOM](#semantic-input), CSSProperties> |
| `size` | 控件大小。注：标准表单内的输入框大小限制为 `medium` | `large` \ | `medium` \ |
| `suffix` | 带有后缀图标的 input | ReactNode | - |
| `type` | 声明 input 类型，同原生 input 标签的 type 属性，见：[MDN](https://develop… | string | `text` |
| `value` | 输入框内容 | string | - |
| `variant` | 形态变体 | `outlined` \ | `borderless` \ |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
mount ──► idle
             │
             ├── hover（未禁用）
             ├── focus ──► focused ── type/IME ──► onChange(value)
             │                ├── blur ──► idle（值保留）
             │                ├── Enter ──► onPressEnter
             │                └── maxLength 触顶 ──► 不再追加字符
             ├── allowClear 点击 ──► value="" + onChange + 焦点策略可保留
             ├── disabled ──► 不可 focus 编辑；无 onChange
             ├── readOnly ──► 可 focus 不可改
             ├── status=error|warning ──► 边框语义色（不阻断输入）
             ├── Password：visibilityToggle ──► 掩码开/关，value 不变
             ├── Search：点搜索/Enter ──► onSearch(value)
             └── TextArea autoSize ──► 高度随行数在 min/maxRows 间变化
```

\*IME composition 期间：实现须不把中间态当最终 value 提交（或与宿主约定一致并测）。

\*受控 `value` 允许超过 `maxLength` 展示（官方 FAQ：防止表单显示值与提交值不一致）；截断只约束非受控键入。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| INP-S1 | 受控 `value` | 显示外部值；键入只经 `onChange` 上抛，不私自写回 |
| INP-S2 | `allowClear` 有内容时点清除 | `onChange("")` 一次；空时清除图标隐藏 |
| INP-S3 | `disabled=true` | 不可编辑；点击/键盘不产生 `onChange` |
| INP-S4 | `readOnly=true` | 不可编辑但可聚焦选区（若平台支持） |
| INP-S5 | `maxLength=N` 非受控键入超长 | 截断：显示与 `Value()` 均不超过 N；`onChange` 不吐超长值（计数器若开则显示 `len / N`） |
| INP-S6 | `showCount=true`（P1） | 计数区显示实时字符数，默认 `value.length`；配 `maxLength=N` 时显示 `len / N` |
| INP-S7 | `count={{max, strategy, exceedFormatter}}`（P1） | 超 `max` 只标红不截断；`strategy` 自定义计数；`exceedFormatter` 返回裁剪后值并回写展示 |
| INP-S8 | `status=error` | 错误色边框；仍可输入 |
| INP-S9 | 聚焦后 Enter | 触发 `onPressEnter` |
| INP-S10 | Password 显隐切换 | 掩码变化，`value` 不变 |
| INP-S11 | Search 点搜索图标 | 触发 `onSearch` |
| INP-S12 | TextArea `autoSize={minRows,maxRows}` | 高度随内容，不小于 min、不大于 max |
| INP-S13 | `size` small/middle/large | 高度 24/32/40（±0.5） |
| INP-S14 | `variant` outlined/filled/borderless/underlined | chrome 切换无残留错误边框 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | 单行/Input 壳（outlined 默认）+ 前后缀槽；Token 色 |
| hover | 边框走 `hoverBorderColor` + 底 `hoverBg` |
| focus | **可见** focus ring + 主色边 + `activeShadow`；内层编辑器不另画 ring |
| disabled | 字 `colorTextDisabled` + 底 `colorBgContainerDisabled` + 边 `colorBorderDisabled`；不可编辑 |
| status=error/warning | 边框/前后缀走语义色 + `errorActiveShadow`/`warningActiveShadow`；仍可输入 |
| Search loading | 后缀转圈（Ticker）；禁用重复提交 |
| TextArea | 最小高 rows×行高；`autoSize` 在 min/maxRows 间伸缩 |

**variant 矩阵（`variant` × chrome，L2）：**

| variant | 填充 | 边框 | focus | 备注 |
| --- | --- | --- | --- | --- |
| `outlined`（默认） | `colorBgContainer` | 1px `colorBorder` 全边框 | 主色边 + 可见 ring | 单行/TextArea/Search/Password 默认 |
| `filled` | `colorFillAlter` 浅底 | 无/弱边框，hover 加深 | 主色边 + ring | `filled-debug` 非 P0 |
| `borderless` | 透明 | 无 | 底无框，仅 ring/底强调可选 | 无 chrome |
| `underlined` | 透明 | 仅底边 1px `colorBorder` | 底边走主色 | 底边线形态 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 单行 `textbox`；TextArea `textbox` 多行；Search `searchbox` + 搜索按钮；Password 掩码仍 `textbox`（`aria-label` 注明密码） |
| 标签 | 与 Form.Item label 或 `AriaLabel` 关联；`placeholder` 不作唯一名称 |
| 清除 | 清除钮有可访问名；空时隐藏且不可聚焦；清除后焦点保留框内 |
| 错误 | `status=error` 暴露 invalid + 错误文案关联；`showCount` 超长标红同步文案 |
| 键盘 | Enter 触发 `onPressEnter`（Search 兼 `onSearch`）；Password 显隐钮可聚焦激活 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 单行/Search/TextArea/Password 主路径 | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2：高 24/32/40 + addon/清除/TextArea 行高） | **对等** | P0 L2 |
| 中文 IME 组字（组字期不提交最终值） | **宿主** | P0 宿主 |
| 前后置 addon（废弃，一律 `Space.Compact` 拼，不自实现） | **映射**紧凑拼 | P0 拼法 / P1 不做自绘 |
| 字数 `showCount`/`count`（超 `max` 标红不截断 + `strategy`/`exceedFormatter`） | P1 必做 | P1 |
| OTP/格式化 `formatter`/`mask`/自定义图标深度 | P1 必做 | P1 |
| Semantic classNames/styles + ConfigProvider 全局默认 | kit 语义钩子，随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` / `onChange` | 受控与非受控；键入只经 `onChange` 上抛 |
| `disabled` / `readOnly` | 禁用不可编辑；只读可聚焦不可改 |
| `maxLength` | 截断输入，无法超过 N |
| `onPressEnter` | 单行 Enter 回调（antd `onPressEnter`） |
| `size` | small / middle(medium) / large → 高 24/32/40 |
| `type` | 单行 `text`（默认）；密码见 `Input.Password`（勿用 `type=textarea`） |
| `variant` | outlined / filled / borderless / underlined |
| `status` | error / warning 语义边框（不阻断输入） |
| `allowClear` | 有内容时显示清除；点清除 → `onChange("")` + `onClear` |
| `prefix` / `suffix` | 前后缀节点（`size.tsx` 等主路径需要） |
| **Input.Search** | `onSearch`、`enterButton`（bool/文案）、**`loading`**（仅 Search；用 Ticker 转圈） |
| **Input.TextArea** | `rows`；`autoSize` bool 或 `{minRows,maxRows}` |
| **Input.Password** | `visibilityToggle` 掩码显隐，`value` 不变（INP-S10 / INP-09） |
| 官方主路径示例 | 基本使用、三种大小、形态变体、紧凑模式、搜索框、搜索框 loading、文本域、适应文本高度的文本域 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求（textbox 角色、AriaLabel、error→invalid、Focus ring） |
| §6.9 中 L1/L2 用例 | 测试通过（INP-01…INP-25；L3/L4/P1 除外） |

> **说明（相对旧稿修正）**：antd 基础 `Input` **无** `loading`；`loading` 仅 **`Input.Search`**（见官方 `search-input-loading.tsx`）。P0 验收以 Search.loading 为准。`Input.Password` 虽不在官方「主路径示例」前八项，但 §6.4 INP-S10 / §6.9 INP-09 为 L1 必测，故纳入 P0。

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| `showCount` / `count`（CountConfig） | 字数统计与自定义 strategy |
| Input.OTP | 一次性密码框 |
| 输入时格式化展示（tooltip formatter） | P1 必做 |
| `searchIcon` 自定义 / `iconRender` 深度 | P1 必做 |
| semantic classNames/styles 深度 | P1 必做 |
| ConfigProvider 全局默认 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestInput_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Input 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| INP-01 | L1 | NewInput 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| INP-02 | L1 | 受控 `value` | 显示外部值；键入只经 `onChange` 上抛，不私自写回 |
| INP-03 | L1 | `allowClear` 有内容时点清除 | `onChange("")` 一次；空时清除图标隐藏 |
| INP-04 | L1 | `disabled=true` | 不可编辑；点击/键盘不产生 `onChange` |
| INP-05 | L1 | `readOnly=true` | 不可编辑但可聚焦选区（若平台支持） |
| INP-06 | L1 | `maxLength=N` 非受控输入超长 | 截断：显示与 `Value()` 均不超过 N |
| INP-07 | L1 | `status=error` | 错误色边框；仍可输入 |
| INP-08 | L1 | 聚焦后 Enter | 触发 `onPressEnter` |
| INP-09 | L1 | Password 显隐切换 | 掩码变化，`value` 不变 |
| INP-10 | L1 | Search 点搜索图标 | 触发 `onSearch` |
| INP-11 | L1 | TextArea `autoSize={minRows,maxRows}` | 高度随内容，不小于 min、不大于 max |
| INP-12 | L1 | `size` small/middle/large | 高度 24/32/40（±0.5） |
| INP-13 | L1 | `variant` outlined/filled/borderless/underlined | chrome 切换无残留错误边框 |
| INP-14 | L1 | 复现官方示例「基本使用」（`basic.tsx`） | NewInput 可聚焦键入：每次键入 `onChange` 上抛一次，显示值同步，失焦后值保留 |
| INP-15 | L1 | 复现官方示例「三种大小」（`size.tsx`） | 三档同文案并排：实测高 small=24 / middle=32 / large=40（±0.5），字号/内边距随档增大 |
| INP-16 | L1 | 复现官方示例「形态变体」（`variant.tsx`） | 同值切 outlined/filled/borderless/underlined：§6.5 矩阵 chrome 逐一对上，无残留边框，focus ring 仍可见 |
| INP-17 | L1 | 复现官方示例「紧凑模式」（`compact-style.tsx`） | `Space.Compact` 横排多 Input：相邻边框合并无双线，高度按同一 size 对齐，首尾圆角保留 |
| INP-18 | L1 | 复现官方示例「搜索框」（`search-input.tsx`） | 输入 `hi` 后按 Enter/点搜索图标：`onSearch("hi", source=input)` 一次，框内值不变 |
| INP-19 | L1 | 复现官方示例「搜索框 loading」（`search-input-loading.tsx`） | `SetLoading(true)`：后缀出现旋转指示，再点搜索不重复提交；关 loading 后恢复可搜 |
| INP-20 | L1 | 复现官方示例「文本域」（`textarea.tsx`） | `NewTextArea(rows=4)`：多行换行不断行丢失，实测高 ≥ rows×行高，滚动只在超高时出现 |
| INP-21 | L1 | 复现官方示例「适应文本高度的文本域」（`autosize-textarea.tsx`） | `SetAutoSizeRange(2,6)`：逐行加内容高度单调增，且钳在 [minRows 高，maxRows 高] 内 |
| INP-22 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| INP-23 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| INP-24 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| INP-25 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| INP-26 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| INP-27 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| INP-28 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约，实现可微调命名但语义不可丢。

```text
// --- 类型 ---
InputSize     = small | middle | large     // 默认 middle（antd medium）
InputVariant  = outlined | filled | borderless | underlined  // 默认 outlined
InputStatus   = none | error | warning
InputType     = text | password            // 默认 text；textarea 走 NewTextArea

// --- Input ---
NewInput(placeholder string) *Input
NewInputWithDefault(placeholder, defaultValue string) *Input

SetValue(string)                 // 写显示值；值变化时触发 OnChange（kit 历史路径 / Form 兼容）
Value() string
SetDefaultValue(string)          // 仅未受控且未编辑时生效
SetPlaceholder(string)
SetSize(InputSize)
SetVariant(InputVariant)
SetStatus(InputStatus)
SetType(InputType)               // text|password 快捷掩码（完整产品用 NewPassword）
SetControlled(bool)              // true：键入只 onChange 上抛，不私自写回 Value（INP-02）
SetDisabled(bool)
SetReadOnly(bool)
SetMaxLength(int)                // 0 = 不限
SetAllowClear(bool)
SetPrefix(core.Node) / SetSuffix(core.Node)
SetOnChange(func(string))
SetOnPressEnter(func(string))    // 单行 Enter；兼容旧名 SetOnSubmit
SetOnClear(func())
SetTheme(*Theme) / Theme 字段
Style 可选覆盖
SetAriaLabel(string)
SetFixedSize(w, h float64)       // 场景/表单定宽
AttachTicker(*Tree)              // caret + Search loading
Editor() *primitive.EditableText
ChromeNode() core.Node           // Decorated 外框
Node() core.Node
IsFocused() bool

// --- Input.Search ---
NewSearch(placeholder string) *Search   // 内嵌 *Input
SetEnterButton(bool) / SetEnterButtonText(string)
SetLoading(bool)                 // Ticker 旋转；禁用搜索提交
SetOnSearch(func(value string, source SearchSource))  // input|clear|button
// 其余透传 Input：Size/Variant/AllowClear/Disabled/…

// --- Input.TextArea ---
NewTextArea(placeholder string, rows int) *TextArea  // rows 默认 3（antd 常 4 示例）
SetRows(int)
SetAutoSize(bool) / SetAutoSizeRange(minRows, maxRows int)
// 共享 Input 字段：Value/MaxLength/Status/Variant/Disabled/…

// --- Input.Password ---
NewPassword(placeholder string) *Password
SetVisibilityToggle(bool)        // 默认 true
SetVisible(bool) / IsVisible() bool
// 共享 Input；掩码字符 ● 或 *
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Size | middle |
| Variant | outlined |
| Status | none |
| Type | text |
| Disabled / ReadOnly / AllowClear / Loading | false |
| VisibilityToggle（Password） | true |
| Password visible | false（掩码） |
| 受控值 | 未 `SetValue` 时用 `defaultValue` 或 `""` |
| TextArea rows | 调用方传入；`<2` → 3 |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Input 单行（Password/Search 共用此壳，细节见分支）
Decorated（底、边框、圆角、高 24/32/40，variant 见 §6.5 矩阵）
  └─ Flex(Row) CrossStretch gap≈6
       prefix? · Flexible(EditableText 单行) · clear? · suffix?
       Search 分支：searchIcon | enterButton（文案/按钮） | loading spinner?(Ticker)
       Password 分支：eye toggle?(Pressable，不改 value)
TextArea 分支：Decorated（最小高=rows×行高+纵向 padding，autoSize 时按 min/maxRows 伸缩）
  └─ EditableText 多行 + count?（右下计数，P1）
OTP 分支（P1）：Flex(Row) gap≈8 → N×Decorated cell（单字符）+ separator?
```

- 组合 `ui/primitive`（Decorated / Flex / EditableText / Pressable / Icon / Canvas）+ `ui/core`，禁止第二套事件/帧循环。  
- Focus chrome：外框主色边 + 可见 ring（`TokenColorControlOutline` / outset≈1.5）；内层 EditableText `ShowFocusRing=false`。  
- Search `loading` / caret 用 `Tree.AddTicker`，静止卸掉；禁止 ContinuousRender。  
- `rebuild()` 只读 Default / 字段 / Token；值变更不整树 rebuild（patch editor.Value）。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 紧凑模式：与 `Space.Compact` 组合（gallery / INP-17）；Input 自身不实现 addonBefore/After（antd 已弃用）。
- addon 替换写法固定一句：`<Space.Compact>{addonBefore}<Input/>…{addonAfter}</Space.Compact>`；`addonBefore/After` 已废弃，kit 不实现。

### 6.12 完成定义（DoD）

同时满足即可宣布 **Input 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/input.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Input 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
