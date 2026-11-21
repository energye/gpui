# Mentions 提及
> 来源：[Ant Design 6.5.x Mentions](https://ant.design/components/mentions)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：用于在输入中提及某人或某事。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

用于在输入中提及某人或某事。

**Mentions** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本使用 | 复现「基本使用」视觉与布局 |
| 尺寸 | 不同 size 档位的高宽/字号/内边距 |
| 形态变体 | variant 线框/填充差异 |
| 异步加载 | loading 指示与防重复 |
| 配合 Form 使用 | 复现「配合 Form 使用」视觉与布局 |
| 自定义触发字符 | 自定义渲染/插槽外观 |
| 无效或只读 | 复现「无效或只读」视觉与布局 |
| 向上展开 | 展开/折叠指示 |
| 带移除图标 | icon 与文本混排 |
| 自动大小 | 不同 size 档位 |
| 自定义状态 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：可以点击清除图标删除内容
- **类型**：boolean | { clearIcon?: ReactNode, disabled?: boolean }
- **默认值**：false
- **版本**：5.13.0, disabled: 6.4.0

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `placement`

- **说明**：弹出层展示位置
- **类型**：`top` | `bottom`
- **默认值**：`bottom`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `bottom` | 下方 |

#### `prefix`

- **说明**：设置触发关键字
- **类型**：string | string\[]
- **默认值**：`@`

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

#### `status`

- **说明**：设置校验状态
- **类型**：'error' | 'warning' | 'success' | 'validating'
- **默认值**：-
- **版本**：4.19.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `error` | 错误红语义 |
  | `warning` | 警告橙语义 |
  | `success` | 成功绿语义 |
  | `validating` | 官方取值 `validating` |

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

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `label`

- **说明**：选项的标题
- **类型**：React.ReactNode
- **默认值**：-

#### `disabled`

- **说明**：是否可选
- **类型**：boolean
- **默认值**：-

#### `style`

- **说明**：选项样式
- **类型**：React.CSSProperties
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

用于在输入中提及某人或某事，常用于发布、聊天或评论功能。

### 2.2 核心功能（按官方示例拆解）

1. **基本使用**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **尺寸**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **形态变体**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **异步加载**（`async.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **配合 Form 使用**（`form.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义触发字符**（`prefix.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **无效或只读**（`readonly.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **向上展开**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **带移除图标**（`allowClear.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自动大小**（`autoSize.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **自定义状态**（`status.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 设置值 |
| `defaultValue` | 非受控默认值 | 默认值 |
| `onChange` | 值变化 | 值改变时触发 |
| `onSelect` | 选中 | 选择选项时触发 |
| `disabled` | 禁用 | 是否可选 |
| `options` | 数据化 options | 选项配置 |
| `filterOption` | 过滤 | 自定义过滤逻辑 |
| `getPopupContainer` | 浮层容器 | 指定建议框挂载的 HTML 节点 |
| `onSearch` | 搜索回调 | 搜索时触发 |
| `onClear` | 清除 | 按下清除按钮的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本使用 | `basic.tsx` | 否 |
| 尺寸 | `size.tsx` | 否 |
| 形态变体 | `variant.tsx` | 否 |
| 异步加载 | `async.tsx` | 否 |
| 配合 Form 使用 | `form.tsx` | 否 |
| 自定义触发字符 | `prefix.tsx` | 否 |
| 无效或只读 | `readonly.tsx` | 否 |
| 向上展开 | `placement.tsx` | 否 |
| 带移除图标 | `allowClear.tsx` | 否 |
| 自动大小 | `autoSize.tsx` | 否 |
| debug 自动大小 | `autosize-textarea-debug.tsx` | 是 |
| 自定义状态 | `status.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| _InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法

### Mentions 方法

| 名称    | 描述     |
| ------- | -------- |
| blur()  | 移除焦点 |
| focus() | 获取焦点 |

### 2.7 组合关系

- **依赖等级 L3**：浮层件 + 表单件；多行编辑域复用 `input`（TextArea 形态），建议弹层走 Portal；先做 `input` 再做本件。
- **Form**：全文 `value` 直绑，提及实体经 `GetMentions` 解析（`form.tsx` rows=1/3）。
- **ConfigProvider**：size/variant/status 全局默认。
- **浮层**：Modal/Drawer 内注意 `getPopupContainer`；`placement` 上/下。
- **文件归属**：`ui/kit/mentions/`（多行编辑域 + measure + 建议弹层）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Mentions

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| allowClear | 可以点击清除图标删除内容 | boolean \| { clearIcon?: ReactNode, disabled?: boolean } | false | 5.13.0, disabled: 6.4.0 | 6.4.0 |
| autoSize | 自适应内容高度，可设置为 true \| false 或对象：{ minRows: 2, maxRows: 6 } | boolean \| object | false |  | × |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - |  | 6.0.0 |
| defaultValue | 默认值 | string | - |  | × |
| filterOption | 自定义过滤逻辑 | false \| (input: string, option: OptionProps) => boolean | - |  | × |
| getPopupContainer | 指定建议框挂载的 HTML 节点 | () => HTMLElement | - |  | × |
| notFoundContent | 当下拉列表为空时显示的内容 | ReactNode | `Not Found` |  | × |
| placement | 弹出层展示位置 | `top` \| `bottom` | `bottom` |  | × |
| prefix | 设置触发关键字 | string \| string\[] | `@` |  | × |
| split | 设置选中项前后分隔符 | string | ` ` |  | × |
| size | 控件大小 | `large` \| `medium` \| `small` | - |  | × |
| status | 设置校验状态 | 'error' \| 'warning' \| 'success' \| 'validating' | - | 4.19.0 | × |
| validateSearch | 自定义触发验证逻辑 | (text: string, props: MentionsProps) => void | - |  | × |
| value | 设置值 | string | - |  | × |
| variant | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 | 5.19.0 |
| onBlur | 失去焦点时触发 | () => void | - |  | × |
| onChange | 值改变时触发 | (text: string) => void | - |  | × |
| onClear | 按下清除按钮的回调 | () => void | - | 5.20.0 | × |
| onFocus | 获得焦点时触发 | () => void | - |  | × |
| onResize | resize 回调 | function({ width, height }) | - |  | × |
| onSearch | 搜索时触发 | (text: string, prefix: string) => void | - |  | × |
| onSelect | 选择选项时触发 | (option: OptionProps, prefix: string) => void | - |  | × |
| onPopupScroll | 滚动时触发 | (event: Event) => void | - | 5.23.0 | × |
| options | 选项配置 | [Options](#option) | [] | 5.1.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - |  | 6.0.0 |

> `rows` 为底层 TextArea 透传（`form.tsx` 用 `rows={1}` / `rows={3}`），默认 1，不在官方 API 表单列，kit 透传实现。
### Mentions 方法

| 名称    | 描述     |
| ------- | -------- |
| blur()  | 移除焦点 |
| focus() | 获取焦点 |

### Option

| 参数      | 说明           | 类型                | 默认值 |
| --------- | -------------- | ------------------- | ------ |
| value     | 选择时填充的值 | string              | -      |
| label     | 选项的标题     | React.ReactNode     | -      |
| key       | 选项的 key 值  | string              | -      |
| disabled  | 是否可选       | boolean             | -      |
| className | css 类名       | string              | -      |
| style     | 选项样式       | React.CSSProperties | -      |

### 导入方式

```js
import { Mentions } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowClear` | 可以点击清除图标删除内容 | boolean \| { clearIcon?: ReactNode, disabled?: boolean } | false | 5.13.0, disabled: 6.4.0 |
| `autoSize` | 自适应内容高度，可设置为 true \| false 或对象：{ minRows: 2, maxRows: 6 } | boolean \| object | false | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `defaultValue` | 默认值 | string | - | — |
| `filterOption` | 自定义过滤逻辑 | false \| (input: string, option: OptionProps) => boolean | - | — |
| `getPopupContainer` | 指定建议框挂载的 HTML 节点 | () => HTMLElement | - | — |
| `notFoundContent` | 当下拉列表为空时显示的内容 | ReactNode | `Not Found` | — |
| `placement` | 弹出层展示位置 | `top` \| `bottom` | `bottom` | — |
| `prefix` | 设置触发关键字 | string \| string\[] | `@` | — |
| `split` | 设置选中项前后分隔符 | string | ` ` | — |
| `size` | 控件大小 | `large` \| `medium` \| `small` | - | — |
| `status` | 设置校验状态 | 'error' \| 'warning' \| 'success' \| 'validating' | - | 4.19.0 |
| `validateSearch` | 自定义触发验证逻辑 | (text: string, props: MentionsProps) => void | - | — |
| `value` | 设置值 | string | - | — |
| `variant` | 形态变体 | `outlined` \| `borderless` \| `filled` \| `underlined` | `outlined` | 5.13.0 \| `underlined`: 5.24.0 |
| `onBlur` | 失去焦点时触发 | () => void | - | — |
| `onChange` | 值改变时触发 | (text: string) => void | - | — |
| `onClear` | 按下清除按钮的回调 | () => void | - | 5.20.0 |
| `onFocus` | 获得焦点时触发 | () => void | - | — |
| `onResize` | resize 回调 | function({ width, height }) | - | — |
| `onSearch` | 搜索时触发 | (text: string, prefix: string) => void | - | — |
| `onSelect` | 选择选项时触发 | (option: OptionProps, prefix: string) => void | - | — |
| `onPopupScroll` | 滚动时触发 | (event: Event) => void | - | 5.23.0 |
| `options` | 选项配置 | [Options](#option) | [] | 5.1.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `blur()` | 移除焦点 | — | — | — |
| `focus()` | 获取焦点 | — | — | — |
| `label` | 选项的标题 | React.ReactNode | - | — |
| `key` | 选项的 key 值 | string | - | — |
| `disabled` | 是否可选 | boolean | - | — |
| `className` | css 类名 | string | - | — |
| `style` | 选项样式 | React.CSSProperties | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Mentions** 的验收清单：

1. **配置面**：覆盖 §6.8 P0+P1 字段；P1 必须实现且命名预留。
2. **视觉态**：default / hover / active / focus / disabled / loading。
3. **尺寸态**：small / medium / large（适用者）。
4. **受控/非受控**：value+onChange 与 defaultValue。
5. **数据驱动**：options / items / columns / treeData / fileList 等。
6. **无障碍**：焦点、角色、键盘、读屏。
7. **RTL**：placement / orientation 镜像。
8. **浮层**：z-index、挂载容器、遮挡、滚动。
9. **性能**：虚拟列表、防抖、减少重绘。
10. **主题**：Token 化；支持 reduced-motion。
11. **示例矩阵**：§6.8 P0 主路径 8 例（基本使用、尺寸、形态变体、异步加载、配合 Form 使用、自定义触发字符、无效或只读、向上展开）；余下 4 例（带移除图标、自动大小、自定义状态、语义结构）P1，Notes 显式列出。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/mentions
- 中文文档：https://ant.design/components/mentions-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/mentions
- 驱动 gpui kit：`mentions`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Mentions** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/mentions/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Mentions）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 受控输入/选择、弹层、清除、校验 status、尺寸档 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Mentions）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：用于在输入中提及某人或某事。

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
| 建议面板最大高 | **250** | `dropdownHeight`（下拉菜单 maxHeight） |
| 建议选项行高 | **32** | `= controlHeight`（单行，`itemPaddingVertical` 上下居中；同族 AutoComplete 同值） |
| 建议选项内边距 | **5px 12px**（`(controlHeight − fontHeight)/2` × `controlPaddingHorizontal`） | 组件 Token |
| 建议面板内边距 | **4** | `paddingXXS` |
| 建议面板圆角 | **8** | `borderRadiusLG` |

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
| `allowClear` | 可以点击清除图标删除内容 | boolean \ | { clearIcon?: ReactNode, disabled?: boolean } |
| `autoSize` | 自适应内容高度，可设置为 true \ | false 或对象：{ minRows: 2, maxRows: 6 } | boolean \ |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `defaultValue` | 默认值 | string | - |
| `filterOption` | 自定义过滤逻辑 | false \ | (input: string, option: OptionProps) => boolean |
| `getPopupContainer` | 指定建议框挂载的 HTML 节点 | () => HTMLElement | - |
| `notFoundContent` | 当下拉列表为空时显示的内容 | ReactNode | `Not Found` |
| `placement` | 弹出层展示位置 | `top` \ | `bottom` |
| `prefix` | 设置触发关键字 | string \ | string\[] |
| `split` | 设置选中项前后分隔符 | string | ` ` |
| `size` | 控件大小 | `large` \ | `medium` \ |
| `status` | 设置校验状态 | 'error' \ | 'warning' \ |
| `validateSearch` | 自定义触发验证逻辑 | (text: string, props: MentionsProps) … | - |
| `value` | 设置值 | string | - |
| `variant` | 形态变体 | `outlined` \ | `borderless` \ |
| `onBlur` | 失去焦点时触发 | () => void | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
idle ──type prefix(@/#) after boundary──► measuring
measuring ──onSearch(text,prefix) + filter──► open panel
open ──↑↓──► active option
open ──Enter/click──► insert "prefix+value+split" at measure range; onSelect; close
open ──Esc / 失焦 / 搜索含 split──► close
loading ──► panel spinner（Ticker）；options 可异步替换
disabled / readOnly ──► 不打开 / 不可编辑
allowClear ──► value="" + onClear
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| MEN-S1 | 输入触发符（默认 `@`；边界：行首或空白后） | 开面板；`onSearch("", prefix)` |
| MEN-S2 | 选一项（点击 / Enter） | 在 measure 区间插入 `prefix+value+split`；`onSelect(option, prefix)`；关面板 |
| MEN-S3 | 继续输入搜索段 / `onSearch` | 过滤 options（默认 case-insensitive contains）；`onSearch(text, prefix)` |
| MEN-S4 | `rows` 多行 | 高度按 TextArea 行高公式 |
| MEN-S5 | `disabled` | 不编辑、不打开、不 clear |
| MEN-S6 | `allowClear` 点清除 | value 空；`onClear`；关面板 |
| MEN-S7 | `prefix` 含 `#`（可多触发符） | 对应字符触发；`onSearch` 第二参为命中 prefix |
| MEN-S8 | `placement` top/bottom | 弹层在触发器上/下 |
| MEN-S9 | `loading` | 面板 spinner + Ticker；可显示当前 options |
| MEN-S10 | `readOnly` | 可聚焦浏览，不可编辑/选中插入 |
| MEN-S11 | 键盘 ↑↓ + Enter / Esc | 导航选中 / 关闭；focus ring 可见 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 变体 | 规则 |
| --- | --- |
| default | 容器底 + 边框（outlined）或族默认皮；Token 色 |
| hover | 边框/底强调 |
| focus | **可见** focus ring；主色边 |
| disabled | 降对比；不可编辑 |
| status=error/warning | 语义色边框/反馈 |
| 弹层 open | elevation 阴影；与触发器对齐 placement |

**variant 矩阵（`variant` × chrome，L2，多行壳与 Input.TextArea 同规则）：**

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
| 角色 | textbox / combobox / spinbutton / listbox 等 |
| 标签 | 与 Form.Item label 或 aria-labelledby 关联 |
| 清除/下拉 | 控件有可访问名称 |
| 错误 | status=error 时暴露 invalid |
| 键盘 | 主路径可选/提交/关闭 |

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
| `value` / `defaultValue` / `onChange` | 受控/非受控文本 |
| `disabled` / `readOnly` | 禁用与只读（readonly.tsx） |
| `size` | large / middle / small → 24/32/40 节奏（多行时影响字号/行高） |
| `variant` | outlined / filled / borderless / underlined |
| `status` | error / warning（API；自定义状态完整 demo 见 P1） |
| `options` | `{value,label,key,disabled}` |
| `prefix` | 触发关键字，默认 `@`；支持 `string[]`（prefix.tsx） |
| `split` | 选中插入后缀分隔，默认单空格 |
| `placement` | `top` \| `bottom`（默认 bottom） |
| `allowClear` / `onClear` | 清除（API；带自定义 clearIcon 完整 demo 见 P1） |
| `onSearch` / `onSelect` | 搜索与选中 |
| `filterOption` | 默认 contains 过滤；`false` 关闭（异步由调用方喂 options） |
| `loading` | 异步面板 spinner + Ticker（async.tsx） |
| `rows` | 多行高度（form.tsx rows=1/3） |
| `notFoundContent` | 空列表文案（默认 `Not Found` 可选） |
| 官方主路径示例 | 基本使用、尺寸、形态变体、异步加载、配合 Form 使用、自定义触发字符、无效或只读、向上展开 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | combobox/listbox + focus ring + 键盘主路径 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API（getPopupContainer DOM、onResize 宿主细节） | P1 必做 |
| debug 示例 | 不验收（仅参考） |
| allowClear 自定义 clearIcon 完整 demo | P1 必做（API allowClear 已在 P0） |
| autoSize min/maxRows 完整 demo | P1 必做 |
| 自定义 status 完整 demo 页 | P1 必做（status API 已在 P0） |
| validateSearch 自定义钩子 / onPopupScroll | P1 必做 |
| 其余示例 | 带移除图标, 自动大小, 自定义状态, 自定义语义结构的样式和类 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestMentions_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Mentions 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| MEN-01 | L1 | NewMentions 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| MEN-02 | L1 | 行首或空白后输入 `@` | 开面板并 `onSearch("", "@")`；词中输入（如 `a@`）不开面板（边界规则 MEN-S1） |
| MEN-03 | L1 | 点选/Enter 选中一项 | 在 measure 区间插入 `prefix+value+split`，`onSelect(option,prefix)` 一次后关面板 |
| MEN-04 | L1 | 继续输入搜索段 | `onSearch(text, prefix)` + contains 过滤；搜索段含空格（split）→ 关面板 |
| MEN-05 | L1 | `rows=3` 多行 | 实测高=3×行高+纵向 padding（±0.5），换行不丢字符 |
| MEN-06 | L1 | `disabled=true` 下键入/触发 | 不可编辑不打开，无 `onChange/onSearch` |
| MEN-07 | L1 | 有内容时点清除 | 全文空 + `onClear` 一次并关面板，空时清除钮隐藏 |
| MEN-08 | L1 | `SetPrefix("@","#")` 后边界输入 `#` | `#` 开面板且 `onSearch("", "#")`，`@` 链路不受影响 |
| MEN-09 | L1 | 复现官方示例「基本使用」（`basic.tsx`） | 空行首键入 `@`：开面板并 `onSearch("", "@")`，点第一项后插入 `@value+split`，触发 `onSelect+onChange` 后关面板 |
| MEN-10 | L1 | 复现官方示例「尺寸」（`size.tsx`） | 三档同文案并排：字号/行高随 large/middle/small 增大，`rows=1` 时单行高仍对齐 24/32/40 节奏（±0.5） |
| MEN-11 | L1 | 复现官方示例「形态变体」（`variant.tsx`） | 同值切 outlined/filled/borderless/underlined：§6.5 矩阵 chrome 逐一对上，无残留边框，`@` 触发与选中链路不变 |
| MEN-12 | L1 | 复现官方示例「异步加载」（`async.tsx`） | 触发 `@` 后先显面板 spinner（`loading=true` + Ticker），异步回填 options 后出现可选项，选中插入正常 |
| MEN-13 | L1 | 复现官方示例「配合 Form 使用」（`form.tsx`） | `rows=1/3` 两框 wartości 经 `GetMentions` 解析出提及实体，提交值与展示值一致，空值不误报提及 |
| MEN-14 | L1 | 复现官方示例「自定义触发字符」（`prefix.tsx`） | `SetPrefix("@", "#")`：`#` 在边界处同样开面板，`onSearch` 第二参为命中 prefix，`@` 链路不受影响 |
| MEN-15 | L1 | 复现官方示例「无效或只读」（`readonly.tsx`） | `disabled` 下不可聚焦不可触发；`readOnly` 下可聚焦浏览但键入不改值、`@` 不开面板 |
| MEN-16 | L1 | 复现官方示例「向上展开」（`placement.tsx`） | `SetPlacement(top)`：面板锚在触发器上方，选项高度/选中插入与 bottom 一致，视口不足时仍不遮挡输入区 |
| MEN-17 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| MEN-18 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| MEN-19 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| MEN-20 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| MEN-21 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| MEN-22 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| MEN-23 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
type MentionsOption struct {
  Value, Label, Key string
  Disabled bool
  LabelNode core.Node          // 可选自定义 label 节点
}

type MentionsEntity struct {
  Prefix, Value string         // 命中触发符与提及值
  Start, End int              // 在全文中的 rune 区间（含 prefix 与 split 外）
}

NewMentions(placeholder string, optionValues ...string) *Mentions
// optionValues 便捷构造为 []MentionsOption{Value:s}

SetValue(string)                // 受控全文；不触发 OnChange（由外部写回）
SetDefaultValue(string)         // 非受控初值
GetValue() string
SetPlaceholder(string)
SetOptions([]MentionsOption)
SetOptionValues(...string)      // 便捷：仅 value 列表
SetDisabled(bool)
SetReadOnly(bool)
SetAllowClear(bool)
SetSize(InputSize)              // small|middle|large → 字号/行高档
SetVariant(InputVariant)        // outlined|filled|borderless|underlined
SetStatus(InputStatus)          // none|error|warning
SetPrefix(...string)            // 触发关键字，默认 ["@"]；可 ["@","#"]
SetSplit(string)                // 选中插入后缀分隔，默认 " "
SetPlacement(MentionsPlacement) // top|bottom
SetRows(int)                    // 多行高度，默认 1
SetFilterOption(bool)           // false=不过滤，由 OnSearch 供数
SetFilterOptionFunc(func(input string, opt MentionsOption) bool)
SetNotFoundContent(string)
SetLoading(bool)                // 面板 spinner + Ticker（async.tsx）
SetOpen(bool)                   // 受控弹层（测试用）；默认由 measure 驱动
IsOpen() bool
SetOnChange(func(text string))
SetOnSearch(func(text, prefix string))
SetOnSelect(func(opt MentionsOption, prefix string))
SetOnClear(func())
SetOnOpenChange(func(open bool))
GetMentions(value string, prefix ...string) []MentionsEntity // Form 校验用
SetTheme(*Theme) / SetFace(text.Face)
SetAriaLabel(string)
Focus() / Blur()
AttachTicker(*Tree)             // loading 旋转
Node() core.Node
Field() *Input                  // 多行编辑域（TextArea 形态）
Popup() *AnchoredPopup
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled / ReadOnly / AllowClear / Loading | false |
| Size | middle |
| Variant | outlined |
| Status | none |
| Prefix | `["@"]` |
| Split | `" "`（单空格） |
| Placement | bottom |
| Rows | 1（多行 TextArea；高度按行高公式） |
| FilterOption | 开启（contains, case-insensitive） |
| 受控值 | 未 Set 时用 defaultValue 或 `""` |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Column (Wrap，宽=输入框宽)
  ├─ Field：Decorated 多行壳（variant 见 §6.5，最小高=rows×行高+纵向 padding）
  │    └─ Flex(Row)：Flexible(EditableText 多行，caret 前 measure prefix) · clear?
  └─ AnchoredPopup (Portal，placement=top|bottom，默认 bottom)
       └─ Decorated panel（圆角 8，内边距 4，最大高 250，阴影 boxShadowSecondary）
            ├─ loading spinner?（顶部/居中，Ticker 旋转，options 可同时显示）
            ├─ option rows × N（Pressable，行高 32，padding 5px 12px）
            │    ├─ active（hover/↑↓高亮）：底 controlItemBgHover
            │    ├─ selected（Enter/点选瞬间）：底 controlItemBgActive
            │    └─ disabled：降对比 + 不响应
            └─ empty?：notFoundContent（有则显示一行，否则整层不展示）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- loading 动画跟随 Host Tick；尊重 reduced-motion。  
- measure：在 caret 前扫描 prefix（边界=行首/空白）；搜索段不含 split 才开面板。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Mentions 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/mentions.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Mentions 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
