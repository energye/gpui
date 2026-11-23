# ColorPicker 颜色选择器
> 来源：[Ant Design 6.5.x ColorPicker](https://ant.design/components/color-picker)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：用于选择颜色。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-24 已实现标绿）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件**已实现并 v2 验收标绿**（第三十二个 🟩，F3 第八件）——实现为**声明式** `ColorPicker(props)`（`examples/kit/color-picker/spec.json` v2 三块为验收真源）；旧 v1 时代的实现/验收描述一律作废不执行。挂账差异见 spec.json `differences` DIFF-001..004（取色器/渐变/Color 方法/web 专属/locale）。

## 1. 控件外观
### 1.1 基础形态

用于选择颜色。

**ColorPicker** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本使用 | 复现「基本使用」视觉与布局 |
| 触发器尺寸大小 | 不同 size 档位的高宽/字号/内边距 |
| 受控模式 | 复现「受控模式」视觉与布局 |
| 渐变色 | 渐变填充 |
| 渲染触发器文本 | 复现「渲染触发器文本」视觉与布局 |
| 禁用 | disabled 灰态与不可点 |
| 禁用透明度 | disabled 灰态与不可点 |
| 清除颜色 | 语义色/预设色 |
| 自定义触发器 | 自定义渲染/插槽外观 |
| 自定义触发事件 | 自定义渲染/插槽外观 |
| 颜色编码 | 语义色/预设色 |
| 预设颜色 | 语义色/预设色 |
| 自定义面板 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：允许清除选择的颜色
- **类型**：boolean
- **默认值**：false

#### `children`

- **说明**：颜色选择器的触发器
- **类型**：React.ReactNode
- **默认值**：-

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `defaultValue`

- **说明**：颜色默认的值
- **类型**：[ColorType](#colortype)
- **默认值**：-

#### `defaultFormat`

- **说明**：颜色格式默认的值
- **类型**：`rgb` | `hex` | `hsb`
- **默认值**：`hex`
- **版本**：5.9.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `rgb` | 官方取值 `rgb` |
  | `hex` | 官方取值 `hex` |
  | `hsb` | 官方取值 `hsb` |

#### `disabled`

- **说明**：禁用颜色选择器
- **类型**：boolean
- **默认值**：-

#### `disabledAlpha`

- **说明**：禁用透明度
- **类型**：boolean
- **默认值**：-
- **版本**：5.8.0

#### `disabledFormat`

- **说明**：禁用选择颜色格式
- **类型**：boolean
- **默认值**：-
- **版本**：5.22.0

#### `format`

- **说明**：颜色格式
- **类型**：`rgb` | `hex` | `hsb`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `rgb` | 官方取值 `rgb` |
  | `hex` | 官方取值 `hex` |
  | `hsb` | 官方取值 `hsb` |

#### `mode`

- **说明**：选择器模式，用于配置单色与渐变
- **类型**：`'single' | 'gradient' | ('single' | 'gradient')[]`
- **默认值**：`single`
- **版本**：5.20.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `single` | 单色面板 |
  | `gradient` | 渐变面板（多 stop 色条） |
  | `('single' \| 'gradient')[]` | 双模式可切换（面板内 single/gradient 页签） |

#### `presets`

- **说明**：预设的颜色
- **类型**：[PresetColorType](#presetcolortype)
- **默认值**：-

#### `placement`

- **说明**：弹出窗口的位置
- **类型**：同 `Tooltips` 组件的 [placement](/components/tooltip-cn/#api) 参数设计
- **默认值**：`bottomLeft`

#### `showText`

- **说明**：显示颜色文本
- **类型**：boolean | `(color: Color) => React.ReactNode`
- **默认值**：-
- **版本**：5.7.0

#### `size`

- **说明**：设置触发器大小
- **类型**：`large` | `medium` | `small`
- **默认值**：`medium`
- **版本**：5.7.0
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

#### `trigger`

- **说明**：颜色选择器的触发模式
- **类型**：`hover` | `click`
- **默认值**：`click`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `hover` | 悬停触发 |
  | `click` | 点击触发 |

#### `value`

- **说明**：颜色的值
- **类型**：[ColorType](#colortype)
- **默认值**：-

#### `onChange`

- **说明**：颜色变化的回调
- **类型**：`(value: Color, css: string) => void`
- **默认值**：-

#### `onChangeComplete`

- **说明**：颜色选择完成的回调，通过 `onChangeComplete` 对 `value` 受控时拖拽不会改变展示颜色
- **类型**：`(value: Color) => void`
- **默认值**：-
- **版本**：5.7.0

#### `onFormatChange`

- **说明**：颜色格式变化的回调
- **类型**：`(format: 'hex' | 'rgb' | 'hsb') => void`
- **默认值**：-

#### `toHexString`

- **说明**：转换成 `hex` 格式颜色字符串，返回格式如：`#1677ff`（带透明度时 8 位，如 `#1677ff80`）
- **类型**：`() => string`
- **默认值**：—

#### `toHsbString`

- **说明**：转换成 `hsb` 格式颜色字符串，返回格式如：`hsb(215, 91%, 100%)`
- **类型**：`() => string`
- **默认值**：—

#### `toRgbString`

- **说明**：转换成 `rgb` 格式颜色字符串，返回格式如：`rgb(22, 119, 255)`（带透明度时为 `rgba(...)`）
- **类型**：`() => string`
- **默认值**：—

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

当用户需要自定义颜色选择的时候使用。

### 2.2 核心功能（按官方示例拆解）

1. **基本使用**（`base.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **触发器尺寸大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **受控模式**（`controlled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **渐变色**（`line-gradient.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **渲染触发器文本**（`text-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **禁用**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **禁用透明度**（`disabled-alpha.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **清除颜色**（`allowClear.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **自定义触发器**（`trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自定义触发事件**（`trigger-event.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **颜色编码**（`format.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **预设颜色**（`presets.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义面板**（`panel-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 颜色的值 |
| `defaultValue` | 非受控默认值 | 颜色默认的值 |
| `onChange` | 值变化 | 颜色变化的回调 |
| `open` | 受控显隐 | 是否显示弹出窗口 |
| `onOpenChange` | 显隐变化 | 当 `open` 被改变时的回调 |
| `disabled` | 禁用 | 禁用颜色选择器 |
| `destroyOnHidden` | 隐藏销毁 | 关闭后是否销毁弹窗 |
| `onClear` | 清除 | 清除的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本使用 | `base.tsx` | 否 |
| 触发器尺寸大小 | `size.tsx` | 否 |
| 受控模式 | `controlled.tsx` | 否 |
| 渐变色 | `line-gradient.tsx` | 否 |
| 渲染触发器文本 | `text-render.tsx` | 否 |
| 禁用 | `disabled.tsx` | 否 |
| 禁用透明度 | `disabled-alpha.tsx` | 否 |
| 清除颜色 | `allowClear.tsx` | 否 |
| 自定义触发器 | `trigger.tsx` | 否 |
| 自定义触发事件 | `trigger-event.tsx` | 否 |
| 颜色编码 | `format.tsx` | 否 |
| 预设颜色 | `presets.tsx` | 否 |
| 预设渐变色 | `presets-line-gradient.tsx` | 是 |
| 自定义面板 | `panel-render.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| Pure Render | `pure-panel.tsx` | 是 |

### 2.6 FAQ

## FAQ

### 关于颜色赋值的问题 {#faq-color-assignment}

颜色选择器的值同时支持字符串色值和选择器生成的 `Color` 对象，但由于不同格式的颜色字符串互相转换会有精度误差问题，所以受控场景推荐使用选择器生成的 `Color` 对象来进行赋值操作，这样可以避免精度问题，保证取值是精准的，选择器也可以按照预期工作。

### 2.7 组合关系

- **依赖等级 L3**：浮层件 + 表单件；触发器色块 + 弹层调色面板（SV/Hue/Alpha/渐变条）；先做 `popover` 弹层与 `input` 触发器再做本件。
- **Form**：色值 `value`（`Color` 结构体，忌字符串精度丢），`onChange` 回写。
- **ConfigProvider**：size/全局默认。
- **浮层**：`placement`（默认 bottomLeft）+ `open` 受控；Modal 内挂载。
- **文件归属**：`ui/kit/color-picker/`（触发器 + 面板 + 颜色换算）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

> 自 `antd@5.5.0` 版本开始提供该组件。

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| :-- | :-- | :-- | :-- | :-- | --- |
| allowClear | 允许清除选择的颜色 | boolean | false | arrow | 配置弹出的箭头 | `boolean \| { pointAtCenter: boolean }` | true | children | 颜色选择器的触发器 | React.ReactNode | - | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | defaultValue | 颜色默认的值 | [ColorType](#colortype) | - | defaultFormat | 颜色格式默认的值 | `rgb` \| `hex` \| `hsb` | `hex` | 5.9.0 | × |
| disabled | 禁用颜色选择器 | boolean | - | disabledAlpha | 禁用透明度 | boolean | - | 5.8.0 | × |
| disabledFormat | 禁用选择颜色格式 | boolean | - | 5.22.0 | × |
| ~~destroyTooltipOnHide~~ | 关闭后是否销毁弹窗 | `boolean` | false | 5.7.0 | × |
| destroyOnHidden | 关闭后是否销毁弹窗 | `boolean` | false | 5.25.0 | × |
| format | 颜色格式 | `rgb` \| `hex` \| `hsb` | - | mode | 选择器模式，用于配置单色与渐变 | `'single' \| 'gradient' \| ('single' \| 'gradient')[]` | `single` | 5.20.0 | × |
| open | 是否显示弹出窗口 | boolean | - | presets | 预设的颜色 | [PresetColorType](#presetcolortype) | - | placement | 弹出窗口的位置 | 同 `Tooltips` 组件的 [placement](/components/tooltip-cn/#api) 参数设计 | `bottomLeft` | panelRender | 自定义渲染面板 | `(panel: React.ReactNode, extra: { components: { Picker: FC; Presets: FC } }) => React.ReactNode` | - | 5.7.0 | × |
| showText | 显示颜色文本 | boolean \| `(color: Color) => React.ReactNode` | - | 5.7.0 | × |
| size | 设置触发器大小 | `large` \| `medium` \| `small` | `medium` | 5.7.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | trigger | 颜色选择器的触发模式 | `hover` \| `click` | `click` | value | 颜色的值 | [ColorType](#colortype) | - | onChange | 颜色变化的回调 | `(value: Color, css: string) => void` | - | onChangeComplete | 颜色选择完成的回调，通过 `onChangeComplete` 对 `value` 受控时拖拽不会改变展示颜色 | `(value: Color) => void` | - | 5.7.0 | × |
| onFormatChange | 颜色格式变化的回调 | `(format: 'hex' \| 'rgb' \| 'hsb') => void` | - | onOpenChange | 当 `open` 被改变时的回调 | `(open: boolean) => void` | - | onClear | 清除的回调 | `() => void` | - | 5.6.0 | × |

#### ColorType

```typescript
type ColorType =
  | string
  | Color
  | {
      color: string;
      percent: number;
    }[];
```

#### PresetColorType

```typescript
type PresetColorType = {
  label: React.ReactNode;
  defaultOpen?: boolean;
  key?: React.Key;
  colors: ColorType[];
};
```

### Color

| 参数 | 说明 | 类型 | 版本 |
| :-- | :-- | :-- | :-- |
| toCssString | 转换成 CSS 支持的格式 | `() => string` | 5.20.0 |
| toHex | 转换成 `hex` 格式字符，返回格式如：`1677ff` | `() => string` | - |
| toHexString | 转换成 `hex` 格式颜色字符串，返回格式如：`#1677ff` | `() => string` | - |
| toHsb | 转换成 `hsb` 对象  | `() => ({ h: number, s: number, b: number, a: number })` | - |
| toHsbString | 转换成 `hsb` 格式颜色字符串，返回格式如：`hsb(215, 91%, 100%)` | `() => string` | - |
| toRgb | 转换成 `rgb` 对象  | `() => ({ r: number, g: number, b: number, a: number })` | - |
| toRgbString | 转换成 `rgb` 格式颜色字符串，返回格式如：`rgb(22, 119, 255)` | `() => string` | - |

### 导入方式

```js
import { ColorPicker } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowClear` | 允许清除选择的颜色 | boolean | false | — |
| `arrow` | 配置弹出的箭头 | `boolean \| { pointAtCenter: boolean }` | true | — |
| `children` | 颜色选择器的触发器 | React.ReactNode | - | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `defaultValue` | 颜色默认的值 | [ColorType](#colortype) | - | — |
| `defaultFormat` | 颜色格式默认的值 | `rgb` \| `hex` \| `hsb` | `hex` | 5.9.0 |
| `disabled` | 禁用颜色选择器 | boolean | - | — |
| `disabledAlpha` | 禁用透明度 | boolean | - | 5.8.0 |
| `disabledFormat` | 禁用选择颜色格式 | boolean | - | 5.22.0 |
| `destroyTooltipOnHide` | 关闭后是否销毁弹窗 | `boolean` | false | 5.7.0 |
| `destroyOnHidden` | 关闭后是否销毁弹窗 | `boolean` | false | 5.25.0 |
| `format` | 颜色格式 | `rgb` \| `hex` \| `hsb` | - | — |
| `mode` | 选择器模式，用于配置单色与渐变 | `'single' \| 'gradient' \| ('single' \| 'gradient')[]` | `single` | 5.20.0 |
| `open` | 是否显示弹出窗口 | boolean | - | — |
| `presets` | 预设的颜色 | [PresetColorType](#presetcolortype) | - | — |
| `placement` | 弹出窗口的位置 | 同 `Tooltips` 组件的 [placement](/components/tooltip-cn/#api) 参数设计 | `bottomLeft` | — |
| `panelRender` | 自定义渲染面板 | `(panel: React.ReactNode, extra: { components: { Picker: FC; Presets: FC } }) => React.ReactNode` | - | 5.7.0 |
| `showText` | 显示颜色文本 | boolean \| `(color: Color) => React.ReactNode` | - | 5.7.0 |
| `size` | 设置触发器大小 | `large` \| `medium` \| `small` | `medium` | 5.7.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `trigger` | 颜色选择器的触发模式 | `hover` \| `click` | `click` | — |
| `value` | 颜色的值 | [ColorType](#colortype) | - | — |
| `onChange` | 颜色变化的回调 | `(value: Color, css: string) => void` | - | — |
| `onChangeComplete` | 颜色选择完成的回调，通过 `onChangeComplete` 对 `value` 受控时拖拽不会改变展示颜色 | `(value: Color) => void` | - | 5.7.0 |
| `onFormatChange` | 颜色格式变化的回调 | `(format: 'hex' \| 'rgb' \| 'hsb') => void` | - | — |
| `onOpenChange` | 当 `open` 被改变时的回调 | `(open: boolean) => void` | - | — |
| `onClear` | 清除的回调 | `() => void` | - | 5.6.0 |
| `toCssString` | 转换成 CSS 支持的格式 | `() => string` | — | 5.20.0 |
| `toHex` | 转换成 `hex` 格式字符，返回格式如：`1677ff` | `() => string` | — | - |
| `toHexString` | 转换成 `hex` 格式颜色字符串，返回格式如：`#1677ff` | `() => string` | — | - |
| `toHsb` | 转换成 `hsb` 对象 | `() => ({ h: number, s: number, b: number, a: number })` | — | - |
| `toHsbString` | 转换成 `hsb` 格式颜色字符串，返回格式如：`hsb(215, 91%, 100%)` | `() => string` | — | - |
| `toRgb` | 转换成 `rgb` 对象 | `() => ({ r: number, g: number, b: number, a: number })` | — | - |
| `toRgbString` | 转换成 `rgb` 格式颜色字符串，返回格式如：`rgb(22, 119, 255)` | `() => string` | — | - |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **ColorPicker** 的验收清单：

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
11. **示例矩阵**：官方非 debug **14** 个：P0 **8**（§6.8 主路径）+ P1 **6**（触发器定制/编码/预设/面板）；debug 2 个不验收。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/color-picker
- 中文文档：https://ant.design/components/color-picker-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/color-picker
- 驱动 gpui kit：`color-picker`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **ColorPicker** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/color-picker/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（ColorPicker）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（ColorPicker）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：用于选择颜色。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 触发器高度 middle | **32** | `controlHeight` |
| 触发器高度 small | **24** | `controlHeightSM` |
| 触发器高度 large | **40** | `controlHeightLG` |
| 色块 middle | **24** | `controlHeightSM`（antd color-block） |
| 色块 small | **16** | `controlHeightXS` 回落 16 |
| 色块 large | **32** | `controlHeight` |
| 字号 middle | **14** | `fontSize` |
| 触发器圆角 | **6** | `borderRadius`（sm/lg 随 size） |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |
| 面板宽度 | **234** | `colorPickerWidth`（组件常量） |
| 饱和度面板边长 | ≈ **234** | 与面板同宽 |
| 滑条高度 | **8** | `colorPickerSliderHeight` |
| 滑条手柄 | **12** / **16** | `colorPickerHandlerSizeSM` / `HandlerSize` |
| 面板圆角 | **8** | `borderRadiusLG` |
| 面板内边距 | **12** | `paddingSM` 回落 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` + 变体 | 开态边框、focus outline |
| 默认色样 | `colorPrimary` | antd base `defaultValue` 常用 `#1677ff` |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | status 与反馈 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | showText、格式串 |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer` | 触发器 / 面板 |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 无 hover 高亮 |
| 浮层底 | `colorBgElevated` 或 `colorBgContainer` | 弹层面板 |

禁止硬编码品牌色作为唯一默认皮（`#1677ff` 仅作 Token 未覆盖时的回落）。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据录入**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `allowClear` | 允许清除选择的颜色 | boolean | false |
| `arrow` | 配置弹出的箭头 | `boolean \ | { pointAtCenter: boolean }` |
| `children` | 颜色选择器的触发器 | React.ReactNode | - |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `defaultValue` | 颜色默认的值 | [ColorType](#colortype) | - |
| `defaultFormat` | 颜色格式默认的值 | `rgb` \ | `hex` \ |
| `disabled` | 禁用颜色选择器 | boolean | - |
| `disabledAlpha` | 禁用透明度 | boolean | - |
| `disabledFormat` | 禁用选择颜色格式 | boolean | - |
| `destroyOnHidden` | 关闭后是否销毁弹窗 | `boolean` | false |
| `format` | 颜色格式 | `rgb` \ | `hex` \ |
| `mode` | 选择器模式，用于配置单色与渐变 | `'single' \ | 'gradient' \ |
| `open` | 是否显示弹出窗口 | boolean | - |
| `presets` | 预设的颜色 | [PresetColorType](#presetcolortype) | - |
| `placement` | 弹出窗口的位置 | 同 `Tooltips` 组件的 [placement](/compone… | `bottomLeft` |
| `panelRender` | 自定义渲染面板 | `(panel: React.ReactNode, extra: { co… | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
[closed] ──trigger──► [open]
   ▲                      │
   └── outside/Esc/再点 ──┘
open 后：
  拖 SV / Hue / Alpha ── onChange(value, css)
  松手 ── onChangeComplete(value)
  Clear ── cleared + onClear + onChange
  Mode single|gradient ── 切换值形态
disabled ── 阻断 open / 改色
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| CP-S1 | 改色（拖/点面板） | 更新内部色并发 `onChange(color, css)` |
| CP-S2 | 松手/完成 | 发 `onChangeComplete(color)`（拖过程中可不发） |
| CP-S3 | format=hex | `ToHexString()` 为 `#rrggbb` 或带 alpha `#rrggbbaa` |
| CP-S4 | clear（allowClear） | `cleared=true`；触发器空态；`onClear` |
| CP-S5 | disabledAlpha | 面板**无** alpha 滑条；A 固定 1 |
| CP-S6 | disabled | 不可打开面板；触发器禁用皮 |
| CP-S7 | showText | 触发器展示格式文本（默认 hex） |
| CP-S8 | 受控 value | `SetValue` 写入不发 onChange；父在 onChange 中回写 |
| CP-S9 | open / onOpenChange | 受控 `SetOpen`；非受控 toggle；外点关闭回调 |
| CP-S10 | mode=gradient | 值带 stops；触发器可画渐变条 |

**颜色换算（kit 与 `@rc-component/color-picker` 一致，小数容差 ±1）：**

| 方向 | 公式 |
| --- | --- |
| HSB→RGB | 记 `H∈[0,360)`、`S,B∈[0,1]`，`C=B·S`，`X=C·(1−\|((H/60) mod 2)−1\|)`，`m=B−C`；按 `H` 所属 60° 扇区取 `(R',G',B')` 为 `(C,X,0)/(X,C,0)/(0,C,X)/(0,X,C)/(X,0,C)/(C,0,X)`，`R=(R'+m)·255`（G、B 同理，四舍五入 0…255） |
| RGB→HSB | `R'=R/255`（G'、B' 同理），`V=max`，`m=min`，`C=V−m`；`B=V`，`S=V=0?0:C/V`，`C=0?H=0:H` 按最大分量扇区求（R 最大：`60·(((G'−B')/C) mod 6)`，G 最大：`60·((B'−R')/C+2)`，B 最大：`60·((R'−G')/C+4)`，负值加 360） |
| hex/hex-alpha | 不透明：`#rrggbb`；带透明度：`#rrggbbaa`（`aa=round(A·255)` 转两位十六进制，`A=1` 时可省略）；解析时去非十六进制字符后截 6/8 位（对齐 `toHexFormat`） |

**渐变 stops 简化定义（对齐 `AggregationColor.colors`）：** `ColorStop{Color Color, Percent float64}` 有序数组，`Percent` 钳制 0…100 并升序排；面板 CSS 按 `linear-gradient(90deg, c1 p1%, c2 p2%, …)` 拼；kit P0+P1 全管“首尾两 stop 直线渐变 + 面板可增删”（含 `presets-line-gradient` 多 stop 编辑器）。

**附录：三滑杆交互：** ① Hue 色相条：底为 `hsl(H,100%,50%)` 彩虹条，拖动只改 `H`（S/B/A 不变），拖中发 `onChange`、松手发 `onChangeComplete`；② Alpha 透明条：底为透明棋盘 + 当前色 `toRgbString()` 叠加，拖动只改 `A`，`disabledAlpha=true` 时整条隐藏且 `A` 恒 1；③ Gradient stop 条（仅 `mode=gradient`）：多手柄条，底为当前 stops 的 `linear-gradient`，点条面新增 stop（percent=点击位置），拖手柄改该 stop 的 percent，`activeIndex` 为当前选中手柄，Delete 键删非首尾手柄；S/V 通过二维饱和度面板（非滑杆）调节。键盘左右箭头以 1% 步进当前手柄，respect reduced-motion 可瞬时跳变。
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | 触发器（色块 24/16/32 随 size + 边框）+ 关闭时单行；Token 色 |
| hover | 触发器边框强调；面板手柄 hover 放大 |
| focus | 触发器**可见** focus ring + 主色边；Space/Enter 开关面板 |
| disabled | 触发器禁用底/字色；不可打开面板 |
| 面板 open | 宽 234 + 圆角 8 + 内边距 12；SV 方 + Hue/Alpha 条高 8 + 手柄 12/16；渐变条多手柄 |
| cleared（allowClear） | 触发器空态（棋盘/空文案）；面板保留上次色 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 触发器 `button`（`aria-haspopup=dialog` + `aria-expanded`）+ 面板 `dialog`；色块非唯一名称 |
| 标签 | 触发器必须可访问名（`AriaLabel`/触发文案/showText）；面板内滑杆带 `aria-valuenow` |
| 清除 | 清除钮有可访问名；cleared 空态仍保留触发器名称 |
| 错误 | 表单校验错误走文案关联，不单独染色面板 |
| 键盘 | Space/Enter 开关面板；左右箭头以 1% 步进当前滑杆/渐变手柄；Esc 关闭 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 选色/渐变/清除/禁用主路径（含 HSB↔RGB 换算 ±1） | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2：面板 234/滑条 8/手柄 12/16） | **对等** | P0 L2 |
| 受控 `value` 用 `Color` 对象（忌字符串精度丢，见 FAQ） | **对等** | P0 L1 |
| 预设色 `presets`/预设渐变/面板 format 切换/`disabledFormat` | P1 必做 | P1 |
| 自定义触发器 `children`/触发事件 hover/`panelRender`/`arrow` | P0 给 API，完整视觉 P1必做 | P0 API / P1 视觉 |
| `placement` + `open` 受控 + `destroyOnHidden` | **映射**宿主容器 | P0 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value` / `defaultValue` | 受控 / 非受控色值（单色 + 简化渐变 stops） |
| `onChange` / `onChangeComplete` | 拖动中 / 完成 |
| `disabled` | 禁用打开与改色 |
| `size` | small / middle / large 触发器高度 |
| `open` / `onOpenChange` | 受控与非受控弹层 |
| `children` / TriggerNode | 自定义触发器节点（P0 提供 API；官方「自定义触发器」完整视觉可 P1 gallery） |
| `placement` | 默认 bottomLeft；四角映射 |
| `trigger` | click（默认）/ hover |
| `allowClear` / `onClear` | 清除为空 |
| `mode` | `single` / `gradient`（及 dual 列表切换） |
| `showText` | 触发器文本（bool；自定义 render 函数 P0 字符串钩子） |
| `disabledAlpha` | 隐藏 alpha 滑条 |
| `format` | 默认 hex；`ToHexString`/`ToRgbString`/`ToHsbString` |
| 官方主路径示例 | 基本使用、触发器尺寸大小、受控模式、渐变色、渲染触发器文本、禁用、禁用透明度、清除颜色 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求 |
| §6.9 中 L1/L2 用例（非 P1） | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| `presets` 预设色面板 | P1 必做（含 presets 示例） |
| 面板内 format 切换 UI / `disabledFormat` / `onFormatChange` | P1 必做（颜色编码示例） |
| `panelRender` / 箭头 `arrow` 像素级 | P1 必做 |
| 自定义触发器完整 demo / 自定义 trigger 事件 demo | P1 必做（API 可先有） |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 多 stop 渐变编辑器深度 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |
| ConfigProvider 全局默认 | P1 必做 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestColorPicker_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 ColorPicker 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| CP-01 | L1 | NewColorPicker 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| CP-02 | L1 | 改色（SetHSB / 面板） | onChange 收到新色与 css |
| CP-03 | L1 | format=hex | `ToHexString()` → `#rrggbb` |
| CP-04 | P1 | presets 点选 | 到预设色（§6.8 P1，本阶段可不测） |
| CP-05 | L1 | clear | cleared；空态 |
| CP-06 | L1 | disabledAlpha | `HasAlphaSlider()==false` |
| CP-07 | L1 | disabled | 不打开 |
| CP-08 | L1 | showText | 触发器文本非空且含 hex |
| CP-09 | L1 | 受控 value | SetValue 不发 onChange；父回写 |
| CP-10 | L1 | 复现官方示例「基本使用」（`base.tsx`） | defaultValue 生效；可打开 |
| CP-11 | L1 | 复现官方示例「触发器尺寸大小」（`size.tsx`） | sm/md/lg 高度 Token |
| CP-12 | L1 | 复现官方示例「受控模式」（`controlled.tsx`） | onChange / onChangeComplete |
| CP-13 | L1 | 复现官方示例「渐变色」（`line-gradient.tsx`） | mode gradient + stops |
| CP-14 | L1 | 复现官方示例「渲染触发器文本」（`text-render.tsx`） | showText / 自定义文本钩子 |
| CP-15 | L1 | 复现官方示例「禁用」（`disabled.tsx`） | disabled + showText |
| CP-16 | L1 | 复现官方示例「禁用透明度」（`disabled-alpha.tsx`） | 无 alpha |
| CP-17 | L1 | 复现官方示例「清除颜色」（`allowClear.tsx`） | clear 路径 |
| CP-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px） |
| CP-19 | L2 | 默认皮颜色 | 走 Theme Token（primary 可测） |
| CP-20 | L2 | disabled 外观 | 禁用底/字色；无 hover 强调 |
| CP-21 | L1 | 键盘/焦点主路径 | Focus ring；Space/Enter 开关面板 |
| CP-22 | L3 | 关键态基线 | 数值指纹基线对账绿— 可后补 |
| CP-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| CP-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |

### 6.10 产品 API 契约（Go kit 侧，便于 1:1 重写）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
// 值类型（antd AggregationColor 子集）
type Color struct {
  RGBA    render.RGBA
  Cleared bool
  Stops   []ColorStop // gradient
}
ColorFromHex(s) Color
(c Color) ToHexString() / ToRgbString() / ToHsbString() / ToCssString(format)
(c Color) IsGradient() / IsEmpty()

NewColorPicker() *ColorPicker

// 值
SetValue(Color)              // 不发 onChange
SetDefaultValue(Color)
SetHex(string)               // 便捷
Clear()                      // allowClear 路径；发 onChange/onClear
GetValue() Color

// 形态 / 行为
SetSize(InputSize)           // small|middle|large
SetDisabled(bool)
SetAllowClear(bool)
SetDisabledAlpha(bool)
SetShowText(bool)
SetShowTextRender(func(Color) string)  // 自定义触发器文本
SetFormat(ColorFormat)       // hex|rgb|hsb
SetMode(ColorMode)           // single|gradient
SetModes(...ColorMode)       // 面板可切换列表
SetPlacement(ColorPlacement) // 默认 bottomLeft
SetTrigger(ColorTrigger)     // click|hover
SetTriggerNode(core.Node)    // children
SetOpen(bool) / SetDefaultOpen(bool)
IsOpen() bool

// 面板（测试 / 程序化调色）
SetHSB(h,s,b,a float64)      // 改色 + onChange
CommitChange()               // onChangeComplete
HasAlphaSlider() bool
Panel() / TriggerShell() / Popup()

// 回调
OnChange(func(Color, css string))
OnChangeComplete(func(Color))
OnOpenChange(func(bool))
OnClear(func())

// 主题 / a11y / 挂树
SetTheme(*Theme) / SetFace / SetAriaLabel
Node() core.Node
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled / AllowClear / DisabledAlpha / ShowText / Open | false |
| Size | middle |
| Format | hex |
| Mode | single |
| Trigger | click |
| Placement | bottomLeft |
| Value | 空（cleared）；`SetDefaultValue` 或 demo 写入 |
| 其余 | 对齐 antd 6.5 §3 表 |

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

同时满足即可宣布 **ColorPicker 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/color-picker.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` ColorPicker 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
