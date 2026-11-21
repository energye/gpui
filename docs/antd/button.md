# Button 按钮

> 来源：[Ant Design 6.5.x Button](https://ant.design/components/button)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：通用（General）  
> 说明：按钮用于开始一个即时操作。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**（全库样板）。

---


> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观

### 1.1 基础形态


按钮用于开始一个即时操作。

**Button** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 语法糖 | type 语法糖预设 |
| 颜色与变体 | 语义色/预设色 |
| 按钮图标 | icon 与文本混排 |
| 按钮图标位置 | icon 与文本混排 |
| 按钮尺寸 | 不同 size 档位的高宽/字号/内边距 |
| 不可用状态 | disabled 态 |
| 加载中状态 | loading 指示与防重复 |
| 多个按钮组合 | 复现「多个按钮组合」视觉与布局 |
| 幽灵按钮 | 透明/反色底 |
| 危险按钮 | danger 红色语义 |
| Block 按钮 | 宽度撑满父级 |
| 渐变按钮 | 渐变填充 |
| 自定义按钮波纹 | 自定义渲染/插槽外观 |
| 移除两个汉字之间的空格 | 空状态插画/文案 |
| 自定义禁用样式背景 | disabled 灰态与不可点 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `block`

- **说明**：将按钮宽度调整为其父宽度的选项
- **类型**：boolean
- **默认值**：false

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-
- **版本**：6.0.0

#### `color`

- **说明**：设置按钮的颜色
- **类型**：`default` | `primary` | `danger` | [PresetColors](#presetcolors)
- **默认值**：`variant="solid"` 时为 `primary`
- **版本**：`default`、`primary` 和 `danger`: 5.21.0, `PresetColors`: 5.23.0, `solid` 默认颜色: 6.4.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `default` | 默认中性外观 |
  | `primary` | 主色强调 |
  | `danger` | 危险红语义 |

#### `danger`

- **说明**：语法糖，设置危险按钮。当设置 `color` 时会以后者为准
- **类型**：boolean
- **默认值**：false

#### `disabled`

- **说明**：设置按钮失效状态
- **类型**：boolean
- **默认值**：false

#### `ghost`

- **说明**：幽灵属性，使按钮背景透明
- **类型**：boolean
- **默认值**：false

#### `icon`

- **说明**：设置按钮的图标组件
- **类型**：ReactNode
- **默认值**：-

#### `iconPlacement`

- **说明**：设置按钮图标组件的位置
- **类型**：`start` | `end`
- **默认值**：`start`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |

#### `iconPosition`

- **说明**：设置按钮图标组件的位置,请使用 `iconPlacement` 替换
- **类型**：`start` | `end`
- **默认值**：`start`
- **版本**：5.17.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |

#### `loading`

- **说明**：设置按钮载入状态
- **类型**：boolean | { delay: number, icon: ReactNode }
- **默认值**：false
- **版本**：icon: 5.23.0

#### `loadingIcon`

- **说明**：（仅支持全局配置）设置按钮的加载图标
- **类型**：ReactNode
- **默认值**：`<LoadingOutlined />`

#### `shape`

- **说明**：设置按钮形状
- **类型**：`default` | `circle` | `round`
- **默认值**：`default`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `default` | 默认中性外观 |
  | `circle` | 圆形 |
  | `round` | 大圆角/胶囊 |

#### `size`

- **说明**：设置按钮大小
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
- **版本**：6.0.0

#### `type`

- **说明**：语法糖，设置按钮类型。当设置 `variant` 与 `color` 时以后者为准
- **类型**：`primary` | `dashed` | `link` | `text` | `default`
- **默认值**：`default`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `primary` | 主色强调 |
  | `dashed` | 虚线边框 |
  | `link` | 链接样式 |
  | `text` | 文本/弱样式 |
  | `default` | 默认中性外观 |

#### `variant`

- **说明**：设置按钮的变体
- **类型**：`outlined` | `dashed` | `solid` | `filled` | `text` | `link`
- **默认值**：-
- **版本**：5.21.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `outlined` | 描边空心 |
  | `dashed` | 虚线边框 |
  | `solid` | 实心填充 |
  | `filled` | 浅底填充 |
  | `text` | 文本/弱样式 |
  | `link` | 链接样式 |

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

标记了一个（或封装一组）操作命令，响应用户点击行为，触发相应的业务逻辑。

在 Ant Design 中我们提供了五种按钮。

- 🔵 主按钮：用于主行动点，一个操作区域只能有一个主按钮。
- ⚪️ 默认按钮：用于没有主次之分的一组行动点。
- 😶 虚线按钮：常用于添加操作。
- 🔤 文本按钮：用于最次级的行动点。
- 🔗 链接按钮：一般用于链接，即导航至某位置。

以及四种状态属性与上面配合使用。

- ⚠️ 危险：删除/移动/修改权限等危险操作，一般需要二次确认。
- 👻 幽灵：用于背景色比较复杂的地方，常用在首页/产品页等展示场景。
- 🚫 禁用：行动点不可用的时候，一般需要文案解释。
- 🔃 加载中：用于异步操作等待反馈的时候，也可以避免多次提交。

### 2.2 核心功能（按官方示例拆解）

1. **语法糖**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **颜色与变体**（`color-variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **按钮图标**（`icon.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **按钮图标位置**（`icon-placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **按钮尺寸**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **不可用状态**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **加载中状态**（`loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **多个按钮组合**（`multiple.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **幽灵按钮**（`ghost.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **危险按钮**（`danger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **Block 按钮**（`block.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **渐变按钮**（`linear-gradient.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义按钮波纹**（`wave.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **移除两个汉字之间的空格**（`chinese-space.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **自定义禁用样式背景**（`custom-disabled-bg.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
16. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onClick` | 点击 | 点击按钮时的回调 |
| `disabled` | 禁用 | 设置按钮失效状态 |
| `loading` | 加载中 | 设置按钮载入状态 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 语法糖 | `basic.tsx` | 否 |
| 颜色与变体 | `color-variant.tsx` | 否 |
| 调试颜色与变体 | `debug-color-variant.tsx` | 是 |
| 按钮图标 | `icon.tsx` | 否 |
| 按钮图标位置 | `icon-placement.tsx` | 否 |
| 调试图标按钮 | `debug-icon.tsx` | 是 |
| 调试按钮block属性 | `debug-block.tsx` | 是 |
| 按钮尺寸 | `size.tsx` | 否 |
| 不可用状态 | `disabled.tsx` | 否 |
| 加载中状态 | `loading.tsx` | 否 |
| 多个按钮组合 | `multiple.tsx` | 否 |
| 幽灵按钮 | `ghost.tsx` | 否 |
| 危险按钮 | `danger.tsx` | 否 |
| Block 按钮 | `block.tsx` | 否 |
| 废弃的 Block 组 | `legacy-group.tsx` | 是 |
| 加载中状态 bug 还原 | `chinese-chars-loading.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |
| 渐变按钮 | `linear-gradient.tsx` | 否 |
| 自定义按钮波纹 | `wave.tsx` | 否 |
| 移除两个汉字之间的空格 | `chinese-space.tsx` | 否 |
| 自定义禁用样式背景 | `custom-disabled-bg.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |

> debug 标记依据：以源码 `index.zh-CN.md` 代码演示区 `debug` 属性为准；`chinese-chars-loading.tsx` 源码 L53 带 `debug` 标记（加载中状态 bug 还原内部用例）故标 debug；`legacy-group.tsx`/`component-token.tsx` 同理为源码标 debug 的废弃 API 与 Token 预览内部用例。

### 2.6 FAQ

## FAQ

### 类型和颜色与变体如何选择？ {#faq-type-color-variant}

类型本质上是颜色与变体的语法糖，内部为其提供了一组颜色与变体的映射关系。如果两者同时存在，优先使用颜色与变体。

```jsx
click
```

等同于

```jsx

  click

```

### 如何关闭点击波纹效果？ {#faq-close-wave-effect}

如果你不需要这个特性，可以设置 [ConfigProvider](/components/config-provider-cn#api) 的 `wave` 的 `disabled` 为 `true`。

```jsx

  click

```

.site-button-ghost-wrapper {
  padding: 16px;
  background: rgb(190, 200, 200);
}

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；不依赖组内其他 10 件，可先行实现。
- **等谁**：无；被上层业务与 FloatButton（`icon` 复用图标名）引用，不同文件并行安全。
- **文件归属**：`ui/kit/button/`（只改自己文件，并行安全）。
- **ConfigProvider**：尺寸、主题、locale、默认 props（全局 button 默认 P1）。
- **App**：message / modal / notification 上下文（浮层内按钮）。
- **Space / Flex / Grid / Layout**：按钮作子项时的布局与间距。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

通过设置 Button 的属性来产生不同的按钮样式，推荐顺序为：`type` -> `shape` -> `size` -> `loading` -> `disabled`。

按钮的属性说明如下：

| 属性 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| autoInsertSpace | 我们默认提供两个汉字之间的空格，可以设置 `autoInsertSpace` 为 `false` 关闭 | boolean | `true` | 5.17.0 | 5.17.0 |
| block | 将按钮宽度调整为其父宽度的选项 | boolean | false | - | - |
| classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | 6.0.0 | 6.0.0 |
| color | 设置按钮的颜色 | `default` \| `primary` \| `danger` \| [PresetColors](#presetcolors) | `variant="solid"` 时为 `primary` | `default`、`primary` 和 `danger`: 5.21.0, `PresetColors`: 5.23.0, `solid` 默认颜色: 6.4.0 | 5.25.0 |
| danger | 语法糖，设置危险按钮。当设置 `color` 时会以后者为准 | boolean | false | - | - |
| disabled | 设置按钮失效状态 | boolean | false | - | - |
| ghost | 幽灵属性，使按钮背景透明 | boolean | false | - | - |
| href | 点击跳转的地址，指定此属性 button 的行为和 a 链接一致 | string | - | - | - |
| htmlType | 设置 `button` 原生的 `type` 值，可选值请参考 [HTML 标准](https://developer.mozilla.org/zh-CN/docs/Web/HTML/Element/button#type) | `submit` \| `reset` \| `button` | `button` | - | - |
| icon | 设置按钮的图标组件 | ReactNode | - | - | - |
| iconPlacement | 设置按钮图标组件的位置 | `start` \| `end` | `start` | - | × |
| ~~iconPosition~~ | 设置按钮图标组件的位置,请使用 `iconPlacement` 替换 | `start` \| `end` | `start` | 5.17.0 | × |
| loading | 设置按钮载入状态 | boolean \| { delay: number, icon: ReactNode } | false | icon: 5.23.0 | × |
| loadingIcon | （仅支持全局配置）设置按钮的加载图标 | ReactNode | `<LoadingOutlined />` | - | 6.3.0 |
| onClick | 点击按钮时的回调 | (event: React.MouseEvent<HTMLElement, MouseEvent>) => void | - | - | - |
| shape | 设置按钮形状 | `default` \| `circle` \| `round` | `default` | - | 5.27.0 |
| size | 设置按钮大小 | `large` \| `medium` \| `small` | `medium` | - | - |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | 6.0.0 | 6.0.0 |
| target | 相当于 a 链接的 target 属性，href 存在时生效 | string | - | - | × |
| type | 语法糖，设置按钮类型。当设置 `variant` 与 `color` 时以后者为准 | `primary` \| `dashed` \| `link` \| `text` \| `default` | `default` | - | × |
| variant | 设置按钮的变体 | `outlined` \| `dashed` \| `solid` \| `filled` \| `text` \| `link` | - | 5.21.0 | 5.25.0 |

支持原生 button 的其他所有属性。

### PresetColors

> type PresetColors = 'blue' | 'purple' | 'cyan' | 'green' | 'magenta' | 'pink' | 'red' | 'orange' | 'yellow' | 'volcano' | 'geekblue' | 'lime' | 'gold';

### 导入方式

```js
import { Button } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `autoInsertSpace` | 我们默认提供两个汉字之间的空格，可以设置 `autoInsertSpace` 为 `false` 关闭 | boolean | `true` | 5.17.0 |
| `block` | 将按钮宽度调整为其父宽度的选项 | boolean | false | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `color` | 设置按钮的颜色 | `default` \| `primary` \| `danger` \| [PresetColors](#presetcolors) | `variant="solid"` 时为 `primary` | `default`、`primary` 和 `danger`: 5.21.0, `PresetColors`: 5.23.0, `solid` 默认颜色: 6.4.0 |
| `danger` | 语法糖，设置危险按钮。当设置 `color` 时会以后者为准 | boolean | false | — |
| `disabled` | 设置按钮失效状态 | boolean | false | — |
| `ghost` | 幽灵属性，使按钮背景透明 | boolean | false | — |
| `href` | 点击跳转的地址，指定此属性 button 的行为和 a 链接一致 | string | - | — |
| `htmlType` | 设置 `button` 原生的 `type` 值，可选值请参考 [HTML 标准](https://developer.mozilla.org/zh-CN/docs/Web/HTML/Element/button#type) | `submit` \| `reset` \| `button` | `button` | — |
| `icon` | 设置按钮的图标组件 | ReactNode | - | — |
| `iconPlacement` | 设置按钮图标组件的位置 | `start` \| `end` | `start` | - |
| `iconPosition` | 设置按钮图标组件的位置,请使用 `iconPlacement` 替换 | `start` \| `end` | `start` | 5.17.0 |
| `loading` | 设置按钮载入状态 | boolean \| { delay: number, icon: ReactNode } | false | icon: 5.23.0 |
| `loadingIcon` | （仅支持全局配置）设置按钮的加载图标 | ReactNode | `<LoadingOutlined />` | — |
| `onClick` | 点击按钮时的回调 | (event: React.MouseEvent) => void | - | — |
| `shape` | 设置按钮形状 | `default` \| `circle` \| `round` | `default` | — |
| `size` | 设置按钮大小 | `large` \| `medium` \| `small` | `medium` | — |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | 6.0.0 |
| `target` | 相当于 a 链接的 target 属性，href 存在时生效 | string | - | — |
| `type` | 语法糖，设置按钮类型。当设置 `variant` 与 `color` 时以后者为准 | `primary` \| `dashed` \| `link` \| `text` \| `default` | `default` | — |
| `variant` | 设置按钮的变体 | `outlined` \| `dashed` \| `solid` \| `filled` \| `text` \| `link` | - | 5.21.0 |

---

## 4. gpui kit 实现要点（工程清单）

实现 / 重写 gpui kit **Button** 时，除下列通用项外，**必须以 §6 为 1:1 产品验收依据**。

1. **配置面**：覆盖 §6.8 P0+P1 字段；P1 必须实现且命名预留。
2. **视觉态**：default / hover / active / focus / disabled / loading（§6.4）。
3. **尺寸态**：small / medium / large（§6.2）。
4. **主题**：度量与颜色一律走 Theme Token（§6.2、§6.5）；禁止硬编码品牌色当唯一默认。
5. **无障碍**：可聚焦、Space/Enter 激活、读屏名 = label（§6.6）。
6. **RTL**：`iconPlacement` start/end 随写作方向镜像。
7. **动效**：波纹/旋转在 reduced-motion 下可关（§6.7）。
8. **示例矩阵**：P0 按 §6.8（11 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准，§6.9 用例全部可勾选。
9. **纪律**：Default + Set + rebuild；禁止魔法 offset；实现须落在架构 [`ENGINE_FLUTTER_SKIA_ARCH.md`](../ENGINE_FLUTTER_SKIA_ARCH.md) 的 RenderObject / Layer 契约上（P7 及以后）。
10. **对齐级别**：以本节 **§6.1 L1–L4** 定义为准。

---

## 5. 参考链接

- 官方文档：https://ant.design/components/button
- 中文文档：https://ant.design/components/button-cn
- 设计规范：https://ant.design/docs/spec/buttons
- 源码：https://github.com/ant-design/ant-design/tree/master/components/button
- 引擎架构真源：[`ENGINE_FLUTTER_SKIA_ARCH.md`](../ENGINE_FLUTTER_SKIA_ARCH.md)
- 控件需求索引：[`README.md`](./README.md)
- 驱动 gpui kit：`button`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd 文档补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> 本章为 **全库控件 1:1 增量规格的样板**（最细）。其它控件已按同级结构补齐 §6；实现时以各控件自己的 §6 为验收，复杂处可回看本章。

### 6.1 对齐级别定义（Button）

| 级别 | 名称 | Button 上的含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 点击、禁用、loading 吞事件、键盘激活、type/color/variant 语义切换正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 高度、字号、圆角、水平 padding、主色/边框/禁用色读 Theme，与下表基线一致 | `ant_style_test` + 读 Token 断言 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Button）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 依赖 CSS 的复杂渐变波纹算法 100% 复刻（可用等价反馈，见 §6.7）。  
- 原生 HTML `submit`/`reset` 表单语义以外的浏览器默认行为。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`）。实现必须通过 Token 读取，下表「默认值」为 Token 未覆盖时的回落。

#### 6.2.1 尺寸档位

| size（antd） | kit 枚举建议 | 高度 h | 字号 | 水平 padding | 圆角 | 图标约 |
| --- | --- | --- | --- | --- | --- | --- |
| `small` | `ButtonSmall` | **24**（`controlHeightSM`） | **12**（`fontSizeSM`） | **7**（`buttonPaddingInlineSM`） | **4**（`borderRadiusSM`） | ≈ 字号 |
| `medium`（默认） | `ButtonMiddle` | **32**（`controlHeight`） | **14**（`fontSize`） | **15**（`buttonPaddingInline`） | **6**（`borderRadius`） | ≈ 字号+2 |
| `large` | `ButtonLarge` | **40**（`controlHeightLG`） | **16**（`fontSizeLG`） | **15**（`buttonPaddingInlineLG`） | **8**（`borderRadiusLG`） | ≈ 字号 |

其它几何：

| 项 | 默认 | Token / 说明 |
| --- | --- | --- |
| 边框线宽 | **1** | `lineWidth`；`solid` 主按钮可无描边（fill 即边界） |
| 图标与文字间距 | **8** | `iconGap`=`marginXS`（默认 8）；small 可 4 |
| 仅图标 + `shape=circle` | 宽=高=h | 内容水平垂直居中 |
| `shape=round` | 胶囊 | 圆角 ≈ h/2（或 token 大圆角） |
| `block=true` | 宽=父容器 | 高度仍按 size |
| Focus ring | 只键盘亮 | 宽 3（`lineWidthFocus`）、色 `#91caff`（`colorPrimaryBorder`）、偏 1；鼠标点不亮，禁用不亮 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` / `PrimaryHover` / `PrimaryActive` | solid primary |
| 危险色及态 | `colorError` + hover/active 变体 | danger / color=danger |
| 成功 / 警告（若支持 preset 子集） | `colorSuccess` / `colorWarning` | P1 |
| 默认字色 / 反白字 | `colorText` / `colorTextInverse` | solid 上用反白 |
| 边框 / 容器底 | `colorBorder` / `colorBgContainer` | default outlined |
| 文本按钮 hover 底 | `colorBgTextHover` / `BgTextActive` | 弱填充 |
| 禁用底 / 禁用字 | `colorDisabledBg` / `colorDisabledText` | 全局禁用态 |

**PresetColors 全色板**（blue/purple/…）属 **P1**：P0 至少 `default | primary | danger`（+ 可选 success/warning 若 Theme 已有）。

### 6.3 `type` ↔ `color` + `variant` 映射

与 antd 一致：`type` 为语法糖；同时存在 `color`/`variant` 时 **以后者为准**。

| type | 等价 color | 等价 variant |
| --- | --- | --- |
| `primary` | `primary` | `solid` |
| `default` | `default` | `outlined` |
| `dashed` | `default` | `dashed` |
| `text` | `default` | `text` |
| `link` | `primary`（链接强调） | `link` |
| `danger` 语法糖 | 视为 `color=danger`（与当前 variant 组合） | 保持 / 按实现解析顺序 |

`variant` 全集：`solid | outlined | dashed | filled | text | link`。

### 6.4 交互状态机（L1）

```text
                     ┌──────────────┐
                     │   disabled   │◄──── SetDisabled(true) 或 Loading 期间视为不可点*
                     └──────▲───────┘
                            │
  mount ──► default ──hover──► hovered ──press──► pressed ──release/in-bounds──► click
               │                  │                    │
               │                  └── leave ───────────┘
               └── focus (键盘) ── Space/Enter ──► click
               └── SetLoading(true) ──► loading（显示 spinner，吞重复 click）
```

\*Loading 时：控件表现为不可重复提交；是否保留焦点由实现定，但 **不得再次触发 OnClick**。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| B-S1 | `disabled=true` | 不触发 OnClick；样式为禁用态 |
| B-S2 | `loading=true` | 显示加载指示；不触发 OnClick；可与 disabled 样式叠加 |
| B-S3 | 指针 press 后在界内 release | 触发 **一次** OnClick |
| B-S4 | press 后拖出界外 release | **不**触发 OnClick |
| B-S5 | 聚焦 + Space 或 Enter | 触发 OnClick（与可访问按钮一致） |
| B-S6 | `loading` 从 false→true | 立即进入 loading 外观；可选 delay（P1：`loading.delay`） |
| B-S7 | 切换 type/variant/color/size/ghost/danger | 下一帧/rebuild 后 chrome 正确，无残留错误边框 |
| B-S8 | `block` 开关 | 宽度约束变化正确，高度不变 |
| B-S9 | `iconPlacement` start/end | 图标与文字顺序交换；间距保持 |
| B-S10 | 仅图标 circle | 命中区域为圆形/方框按 shape；标签可空但 a11y 名不能空（见 §6.6） |

### 6.5 视觉 chrome 规则（L2 摘要）

| variant | 默认填充 | 默认边框 | 默认文字 | hover | 备注 |
| --- | --- | --- | --- | --- | --- |
| `solid` | accent | 无/同填充 | inverse | accentHover | primary/danger 主按钮 |
| `outlined` | 容器底 | border/accent | text/accent | 浅底或边框强调 | default 按钮 |
| `dashed` | 同 outlined | **虚线** border | 同 outlined | 同 outlined | dash 周期约 3–2 |
| `filled` | 浅 accent 底 | 无/弱 | accent | 稍深浅底 | 弱强调 |
| `text` | 透明 | 无 | text/accent | 文本 hover 底 | |
| `link` | 透明 | 无 | primary/accent | 悬停下划线可选 | |

| 修饰 | 规则 |
| --- | --- |
| `ghost` | 填充透明；文字与边框用可反色/浅色，适配深色底 |
| `danger` / `color=danger` | accent 走 error 色系 |
| `disabled` | 禁用底+禁用字；无 hover 变化 |
| `loading` | 前导（或替换 icon）旋转指示；文字可保留 |

**渐变按钮（官方 demo linear-gradient）**：属 **P1**——允许业务 `Style` 覆盖背景；不强制内置渐变 API。

**波纹 wave**：属 **P1**——点完才散开的影子（影子 0 长到 6，0.4 秒散完，2 秒褪干净，一开始两成深），
颜色跟边框走、边框没有才跟底色；字按钮链按钮没波纹，转圈灰关波纹省动效都没波纹。
转圈要真转（走调度器 `Tick`，`WantsFrame` 没活就歇）。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 按钮（或等价可激活控件） |
| 名称 | 默认识别名 = `label`；仅图标时 **必须** 提供无障碍名（API：`AriaLabel` / `SetAriaLabel` 或等价） |
| 焦点 | Tab 可聚焦；只键盘亮圈（鼠标点不亮，禁用不亮，§6.2） |
| 键盘 | Space / Enter 触发 click（B-S5） |
| 禁用 | disabled/loading 不触发激活；读屏需感知禁用（若平台支持） |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 点击 / 键盘 / 禁用 / loading | **对等** | P0 L1 |
| size / type / variant / color(default,primary,danger) / shape / block / ghost / iconPlacement | **对等** | P0 L1+L2 |
| 中文两字间距 `autoInsertSpace` | **对等或近似**（可按字形宽度插空） | P1 |
| `href` / `target` | **近似**：桌面可映射为打开 URL 回调，非 `<a>` 导航 | P1 |
| `htmlType` submit/reset | **近似**：由上层 Form 解释，Button 抛事件即可 | P1 |
| 点击波纹 wave | **近似**或 P1 不做 | P1 |
| 渐变预设 | **Style 覆盖**，非必做 API | P1 |
| PresetColors 全色板 | **P1 必做** | P1 |
| `loading.delay` / 自定义 loading 图标 | **P1 必做** | P1 |
| Semantic `classNames`/`styles` | 映射为 kit 语义样式钩子 / `Style` | P1 |
| ConfigProvider 全局 button 默认 | 随 ConfigProvider 能力 | P1 |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `type` | primary / default / dashed / text / link |
| `size` | small / medium / large |
| `shape` | default / circle / round |
| `variant` + `color` | variant 全集；color：default / primary / danger |
| `danger` / `ghost` / `block` / `disabled` / `loading`（bool） | 状态与修饰 |
| `icon` + `iconPlacement` | start / end |
| `onClick` | 单击一次 |
| 状态 | default/hover/active/focus/disabled/loading |
| 度量 | §6.2 表 |
| a11y | §6.6 |
| 示例 | 语法糖、尺寸、禁用、loading、图标、图标位置、多个按钮组合（`multiple.tsx` 横向间距排布）、幽灵、危险、Block、颜色与变体（主路径） |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| PresetColors 全色板 | blue/purple/… |
| `loading` 对象（delay、自定义 icon） | |
| `autoInsertSpace` | 中文两字插空 |
| `href` / `target` / `htmlType` | 桌面映射 |
| wave / 渐变内置 API | |
| `classNames` / `styles` 语义节点 | |
| ConfigProvider 全局 button 默认 | autoInsertSpace、默认 variant 等 |
| success/warning 等扩展 color | 若 Theme 支持可提前 |

**22 例→P0/P1 范围对应表**（§2.4 全量；P0+P1=§6.8 非debug 11+5 例一次做完，6 例 debug 不验收（仅参考））：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 语法糖/尺寸/禁用/loading/图标/图标位置/多个按钮组合/幽灵/危险/Block/颜色与变体 | P0 | 主路径行为 + gallery 必备 |
| 渐变按钮 | P1 | 渐变内置 API（P0 允许 Style 覆盖） |
| 自定义按钮波纹 | P1 | wave 动效 P1必做 |
| 移除两个汉字之间的空格 | P1 | `autoInsertSpace` P1必做 |
| 自定义禁用样式背景 | P1 | 禁用样式覆盖深度 |
| 自定义语义结构的样式和类 | P1 | semantic 深度 |
| debug-color-variant/debug-icon/debug-block/legacy-group/chinese-chars-loading/component-token | 不计 | 内部调试/废弃/Token 预览 |

### 6.9 验收用例表（可测）

#### 6.9.0 真窗测试说明（七类拆官网 demo，一项一效果，挂一项整窗挂）

> 独立真窗 `go run ./examples/kit/button` 只摆按钮自己，
> 从上到下按官网 `index.zh-CN.md` 代码演示顺序摆 16 个非 debug 段
> （语法糖、颜色与变体、按钮图标、按钮图标位置、按钮尺寸、不可用状态、
> 加载中状态、多个按钮组合、幽灵按钮、危险按钮、Block 按钮、渐变按钮、
> 自定义按钮波纹、移除两个汉字之间的空格、自定义禁用样式背景、
> 自定义语义结构的样式和类）；
> 每段带官网标题 + 描述原文，段内按钮用该 demo 自己的文本、顺序、行列
> （`Flex gap="small"`=8；block 段每颗撑满整宽；幽灵段整段垫 `#bec8c8`）。
> 窗固定 1200×900，内容高出屏幕时滚轮滚动（`RenderViewport`，段不裁剪）；
> 快照用 `-snapshot <png> -snapshot-state <态>`，loading/disabled/wave 三态
> 自动滚到本段，`-scroll-y <像素>` 可显式定位。
> 人和机器都按同一份说明亲手点一遍：每颗按钮按它自己的功能点、看它自己的效果，
> 通用点一下不算数。效果不对即挂一行，挂一行整窗挂。
> 七类一个不能空，下面每类都列了对应哪个官网 demo、测什么、怎么点、看什么效果。

- 外观形状（看颜色边框圆角对不对）：
  basic.tsx 点五颗看五种长相，主钮蓝底白字、默认白底灰边、虚线是虚边、文本链接受透明底；
  color-variant.tsx 看 6 行×6 列 small 变体（default/primary/danger/pink/purple/cyan
  ×实心/描边/虚线/浅底/文本/链接），都不串色；
  icon.tsx 看两行各五颗（圆形主图标钮、“A”钮、主搜索钮、圆形钮、默认搜索钮；
  第二行加虚线版和链接图标钮），图标大小跟着字号走；
  ghost.tsx 在灰绿底上看底全透、边和字是白色看得见；
  danger.tsx 看红色系，主危险红底、默认危险红边红字；
  linear-gradient.tsx（P1）看渐变那颗从 `#6253e1` 到 `#04befe` 左深右浅，
  左右两端颜色不一样（门禁探针双绘取稳态，见 §6.13 跨线问题）；
  custom-disabled-bg.tsx（P1）看三颗：Primary 保持默认禁用灰，
  Default 灰是主题配的 0.1，Dashed 是 0.4；
  style-class.tsx（P1）看语义覆盖那两颗，底和字是钩子里写的颜色，不是默认色。
- 点按反馈（点下去有没有反应）：
  每颗能点的都这样点：鼠标移上去看变浅（悬停色），按住不松看变深（按压色），
  松开看只调一次回调，还冒一下波纹影子（影子往外散、两秒内褪干净）；按住拖出按钮外再松，看一次也不调、也没影子。
  wave.tsx（P1）单独看：Disabled 关波纹点完没影子，Default/Inset/Shake/Happy Work
  四颗点完有影子散开；字按钮链按钮点完也没影子，但每颗松开都只调一次。
  loading 的防重也算在这里：转圈时再点，一次也不调、也没影子，转圈本身一直在转；
  转圈是开口圆环（无圆点），整钮按 `opacityLoading=0.65` 组透明（字不发虚，
  实现见 LoadingOpacity + SaveLayer）。
- 开关显隐（灰化和转圈出不出现）：
  disabled.tsx 点十组配对（Primary/Default/Dashed/Text/Link/Href Primary/
  Danger Default/Danger Text/Danger Link/Ghost）：亮的那颗能点，
  灰的那颗按下去没反应，移上去颜色也不动，键盘也点不动；
  loading.tsx 第一排四颗（Loading、small Loading、图标转圈、自定义 sync 图标）
  圈一直在转，点多少次都不调第二次；第二排五颗平时是普通按钮，
  点一下进转圈约 3 秒（跟官网 setTimeout 一样）再回来；
  定制禁用背景那段同样看：灰的是定制灰，而且一样点不动。
- 值变化（改个开关外观跟着变）：
  type 和 variant 一起设时看 variant 赢；color 换了下一帧就换色；
  danger 开关一开就变红；block 开关一开就变宽；
  chinese-space.tsx（P1）看两颗确定：开插空那颗中间有空格、比关掉那颗宽一截；
  style-class.tsx（P1）看钩子一挂就换色，拿掉就回去。
- 键盘焦点（只用键盘能不能玩）：
  整窗按 Tab，焦点环一颗一颗往下走，每颗都有淡蓝圈（3 像素、偏 1）；
  鼠标点的那颗不亮圈，只有 Tab 到的那颗才亮；
  停在哪颗按回车或空格，那颗就调一次，跟鼠标点效果一样；
  灰的和转圈的按 Tab 直接跳过，按回车空格也不调；
  只有图标没字的那颗，必须配了名字才算过，不然单测就挂。
- 布局位置（大小宽窄左右对不对）：
  size.tsx 看三排：主排 Primary/Default/Dashed、Link 单排、图标排
  （纯图标、圆形、胶囊空、胶囊 Download、Download），大尺寸高 40；
  block.tsx 看六颗都撑满父容器宽，高还是原来那档；
  multiple.tsx 看纵向三排：primary、secondary、Actions+更多，间距一样；
  icon-placement.tsx 看两排，图标在前和在后各有，字和图标间距不变；
  圆的那颗宽高相等，胶囊那颗圆角是高的一半；
  两字插空那颗比不插的宽，就是多了中间那个空格。
- 特殊映射（图标链接镜像这些杂项）：
  icon.tsx 看图标和字混排，图标大小跟着字号走；
  图标那颗带链接地址的，点了先调点击，再调一次跳链接回调，两个各一次；
  原生类型那颗默认是普通按钮，能切成提交和重置；
  从右向左那次看，图标前后整好镜像，画出来跟正向不一样；
  预设色板十三色每颗实心都不透、描边都有色，粉是品红的别名，颜色重是官方就这样；
  全局默认那次看，不传参就用全局配的尺寸变体颜色，传了参就听传参的。

> 每个用例对应测试名建议：`TestButton_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 全部通过** 才可宣称 Button 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| BTN-01 | L1 | NewButton("确定") 默认 | type=default，size=middle，可点 |
| BTN-02 | L1 | SetType(primary) 后点击 | 触发 OnClick 一次 |
| BTN-03 | L1 | SetDisabled(true) 后点击/键盘 | 不触发 OnClick |
| BTN-04 | L1 | SetLoading(true) 后点击 | 不触发 OnClick；有 spinner |
| BTN-05 | L1 | press 后移出 release | 不触发 OnClick |
| BTN-06 | L1 | 聚焦 + Enter/Space | 触发 OnClick |
| BTN-07 | L2 | size=small/middle/large 布局 | 高度 24/32/40（±0.5） |
| BTN-08 | L2 | middle 水平 padding | 内容区与 chrome 符合 paddingInline≈15 |
| BTN-09 | L2 | primary solid 色 | 填充=primary，字=inverse |
| BTN-10 | L2 | default outlined | 有边框，非实心主色底 |
| BTN-11 | L2 | dashed | 边框虚线 |
| BTN-12 | L2 | text/link | 无实心底/弱边框 |
| BTN-13 | L1/L2 | danger 或 color=danger | 使用 error 色系 |
| BTN-14 | L1/L2 | ghost=true（深色底场景） | 透明底，边框/字可见 |
| BTN-15 | L1 | block=true | 宽度随父（布局测） |
| BTN-16 | L1 | shape=circle 仅图标 | 宽高相等≈h |
| BTN-17 | L1 | shape=round | 大圆角/胶囊 |
| BTN-18 | L1 | icon + label，placement end | 图标在文字后 |
| BTN-19 | L1 | type 与 variant 同时设 | variant 优先 |
| BTN-20 | L1 | color+variant 矩阵抽测 | solid/outlined × primary/default/danger |
| BTN-21 | L3 | primary middle 截图 | 数值指纹基线对账绿 |
| BTN-22 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| BTN-23 | L1 | 仅图标无 label | 必须设 AriaLabel 否则测试失败 |
| BTN-24 | L2 | disabled 外观 | 禁用色，无 hover 高亮 |
| BTN-25 | P1 | loading delay | 延迟后才显示 spinner |
| BTN-26 | P1 | autoInsertSpace | 「确定」两字视觉间距 |
| BTN-27 | P1 | wave 关闭 | Config/reduced-motion 下无波纹 |

### 6.10 产品 API 契约（Go kit 侧，便于 1:1 重写）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
NewButton(label string) *Button

// 形态
SetType(ButtonType)           // default|primary|dashed|text|link
SetSize(ButtonSize)           // small|middle|large
SetShape(ButtonShape)         // default|circle|round
SetVariant(ButtonVariant)     // auto|solid|outlined|dashed|filled|text|link
SetColor(ButtonColor)         // default|primary|danger|(success|warning P1)
SetDanger(bool)
SetGhost(bool)
SetBlock(bool)

// 内容
SetLabel(string)
SetIcon(name or node)
SetIconPlacement(start|end)
SetLoading(bool)              // P1: SetLoadingConfig(delay, icon)

// 状态
SetDisabled(bool)
// OnClick func()

// 主题 / 覆盖
SetTheme(*Theme) / Theme 字段
Style 可选覆盖

// a11y
SetAriaLabel(string)          // 仅图标必填
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Type | default |
| Size | middle（medium） |
| Shape | default |
| Variant | auto（由 Type 推导） |
| Color | default |
| Danger/Ghost/Block/Loading/Disabled | false |
| IconPlacement | start |

### 6.11 结构与绘制分层（实现提示）

```text
Pressable（命中、hover/press/focus、键盘）
  └─ Decorated（底、边框、圆角、虚线、高度）
       └─ Flex(Row) gap
            Spinner? · Icon? · Text · Icon?
```

- 命中区域 = 布局盒；`hit == layout == paint` 边界一致。  
- Loading spinner 可用 Canvas 矢量环，随 `Tick` 旋转。  
- 不在 kit 内自建帧循环；跟随 Host/App 的 Tick。

### 6.12 完成定义（DoD）

同时满足即可宣布 **Button 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（高度档位等）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes 更新为：P0 已对齐 docs/antd/button.md §6；P1 项显式列出。

### 6.13 修订与跨线问题落位

| 日期 | 内容 |
| --- | --- |
| 2026-09-15 | 新增公开 API（实现层，锁单测+真窗）：`WaveColor/WaveProgress/WaveShowing/ClearWave`（点按出波纹，文字/链路永不出）、`FocusVisible/FocusRingVisible`（仅键盘焦点画环）、`SpinPhase`（转圈相位查询，推进只走 `Tick`）、`Attach/Detach`（调度挂载，闲钮自动摘除）、`LoadingOpacity`（整组透明）；锁 `button_test`（焦点环）+ `p1_test`（loading 宽度不动/点按波纹/文字链路无波纹/相位）+ `showcase_test`（点按波纹）+ 真窗 140 项绿。 |
| 2026-09-15 | 引擎 CPU 结构问题验证测试落位（E1/E2/E3/E5，见 RENDER-002 与各域文档）；按钮侧转圈热区拆分已交付（小节点只脏小层，转速仍跟显示器走）；E4（任务槽多执行）经 hammer + 时序推演证伪，不修。 |
| 2026-09-14 | loading 改整钮组透明（`LoadingOpacity` + `SaveLayer`，对齐官网 `opacity: opacityLoading`）；转圈去圆点（开口环）；真窗按官网 16 例重排（标题 + 描述 + 行列，固定 1200×900 + 滚动视口，`-scroll-y` 快照定位）。 |

**跨线问题 RENDER-001（渲染线，待解，门禁已做稳态断言、未捂盖子）：**
现象：渐变按钮（圆角裁剪对角渐变 + 白字 + 图标）在同一进程第一次绘制该组合时，
右半（x≈128..199 全高）出一块纯红 `#ff0000`，同一实例第二次 paint 起终身干净。
位置：`render/internal/gpu/image_cache.go` 上传路（`GetOrUpload`/`uploadImage`）
`bytesPerRow=w*4` 未按 256 对齐（对比如 `gpu_texture.go` 的 `alignTextureBytesPerRow`、
字形路 `glyph_mask_engine.go` 的 256 对齐），叠加首帧字形大页整页上传同帧抢传，
驱动拒收后 Go 侧只走 `uncaptured error` 跳批，纹理脏显存采样出纯红。
归属：渲染线（`render/internal/gpu`，GPU 后端最高谨慎区）。
待办：垫行上传或失败不缓存直接回 CPU 兜底；首帧设备/管线/字形页预热；
`Push/Pop` 存画笔、`drawStringAsOutlines` 存取画笔、模板取前对 `atlas.Generation`。
当前线处理：门禁与真窗在首个采样前做一次暖机 paint（与 `PipelineApp WarmUp:true`
同理，见真窗 `warmGradient`），真窗本身连跑数百帧不受影响；待渲染线修完后去掉暖机复验。

**跨线问题 RENDER-002（渲染 + 呈现线，E2 已闭环、E1 已撤销）：button 真窗 18% 的引擎侧。**
现象：4 颗转圈按钮各要 60fps 时，窗口 CPU 下不来（27%→热区拆分后仍 18%）。
位置与归属：E1 层树全量重建（`ui/rendering/layer_build.go`，渲染线，2026-09-15 证伪撤销：全量重建是对齐 Flutter 的认账现状，同 B1；稀疏包修法丢静按钮已退回作废）、
E2 一帧多遍整树 walk（已修 2026-09-15：一次建包顺手出边界数/深度/操作数/字命中，`Consume` 原位不动；120 节点只脏 1 叶老序列 `Children` 603 次 → 新序列 361 次，数诚实 + 包相等单测锁死）、
E3 快照队列竞态（`ui/embedder/pipeline_app.go`，呈现线，影响小）、
E5 图标闲占注册表（`ui/kit/icon/icon.go`，图标线，影响小，已修 2026-09-15，见 `antd/icon.md` §6.13）。
待办与验证：E2 已修（2026-09-15：一次建包顺手出边界数/深度/操作数/字命中，`Consume` 原位不动；120 节点只脏 1 叶老序列 `Children` 603 次 → 新序列 361 次，数诚实 + 包相等单测锁死）；E1 已撤销（全量重建是对齐 Flutter 的认账现状，同 B1；`TestEVerify_E1` 作废待删）；剩 CPU 走使用层（示例三刀）；
验证测试 `TestEVerify_E2/E3/E5` 通过 = 问题存在（E2 老证据 `TestEVerify_E2_OldEvidence` 只调老代码仍通过），新修由 `TestE2Merged_*` 锁死。
明细见各域真源：`ENGINE_UI_RENDER_BASE` §22.2/§24（E1/E2）、
`ENGINE_FRAME_PRESENT_STANDARD` §1.2 P5/§9（E3）、`antd/icon.md` §6.13（E5）。
当前线处理：按钮侧已做转圈热区拆分（小节点只脏小层）+ 闲钮自动摘除；
真窗用法层浪费（挪动全树摸一遍、滚动条每次拆装）待示例侧优化，不在本条。

---

**本章用法**：重写 `ui/kit` Button 时，以 §6 为需求与验收；§1–§3 为 antd 能力全集参考；§6.8 为范围定义（无裁剪）。其它控件复制 §6 结构即可形成同等 1:1 产品规格。
