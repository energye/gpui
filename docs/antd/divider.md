# Divider 分割线
> 来源：[Ant Design 6.5.x Divider](https://ant.design/components/divider)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：布局（Layout）  
> 说明：区隔内容的分割线。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---
## 1. 控件外观
### 1.1 基础形态

区隔内容的分割线。

**Divider** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 水平分割线 | 横向布局 |
| 带文字的分割线 | 复现「带文字的分割线」视觉与布局 |
| 设置分割线的间距大小 | 不同 size 档位 |
| 分割文字使用正文样式 | 复现「分割文字使用正文样式」视觉与布局 |
| 垂直分割线 | 纵向布局 |
| 变体 | variant 线框/填充差异 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `children`

- **说明**：嵌套的标题
- **类型**：ReactNode
- **默认值**：-

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `dashed`

- **说明**：是否虚线
- **类型**：boolean
- **默认值**：false

#### `orientation`

- **说明**：水平或垂直类型
- **类型**：`horizontal` | `vertical`
- **默认值**：`horizontal`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `horizontal` | 水平排布 |
  | `vertical` | 垂直排布 |

#### `orientationMargin`

- **说明**：start/end 时标题近侧轨的边距（已弃用，请用 `styles.content.margin`）。数字=px（逻辑像素）；纯数字字符串同样按数字解析（`"20"`→`20px`）；其他字符串透传（如 `"2em"`、`"10%"`）；仅 `titlePlacement=start/end` 时生效，`center` 时忽略
- **类型**：string | number
- **默认值**：-（未设时按组件 Token `orientationMargin=0.05` 比例轨）

#### `plain`

- **说明**：文字是否显示为普通正文样式
- **类型**：boolean
- **默认值**：false
- **版本**：4.2.0

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `size`

- **说明**：间距大小，仅对水平布局有效
- **类型**：`small` | `medium` | `large`
- **默认值**：-
- **版本**：5.25.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `small` | 小尺寸（更紧凑） |
  | `medium` | 中尺寸（默认节奏） |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |

#### `titlePlacement`

- **说明**：分割线标题的位置
- **类型**：`start` | `end` | `center`
- **默认值**：`center`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |
  | `center` | 居中 |

#### `type`

- **说明**：水平还是垂直类型
- **类型**：`horizontal` | `vertical`
- **默认值**：`horizontal`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `horizontal` | 水平排布 |
  | `vertical` | 垂直排布 |

#### `variant`

- **说明**：分割线是虚线、点线还是实线
- **类型**：`dashed` | `dotted` | `solid`
- **默认值**：solid
- **版本**：5.20.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `dashed` | 虚线边框 |
  | `dotted` | 官方取值 `dotted`;画法=**圆点串**(点直径=lineWidth、等径间隙,浏览器 `border-style: dotted` 视觉对齐;2026-11-20 由方短划修正,像素断言 ui/rendering/rule_test.go TestRuleDottedRoundDots) |
  | `solid` | 实心填充 |

#### `vertical`

- **说明**：是否垂直，和 orientation 同时配置以 orientation 优先
- **类型**：boolean
- **默认值**：false

### 1.4 交互视觉状态（实现检查表）

本控件为非交互装饰分隔，无 hover / active / focus / disabled / loading / error 态（见 §6.5–§6.6，根 `role=separator`，默认不抢焦点）。

### 1.5 语义化 DOM 与主题

- 支持 `classNames` / `styles`；kit 应对齐语义节点钩子。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

- 对不同章节的文本段落进行分割。
- 对行内文字/链接进行分割，例如表格的操作列。

### 2.2 核心功能（按官方示例拆解）

1. **水平分割线**（`horizontal.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **带文字的分割线**（`with-text.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **设置分割线的间距大小**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **分割文字使用正文样式**（`plain.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **垂直分割线**（`vertical.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **变体**（`variant.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 水平分割线 | `horizontal.tsx` | 否 |
| 带文字的分割线 | `with-text.tsx` | 否 |
| 设置分割线的间距大小 | `size.tsx` | 否 |
| 分割文字使用正文样式 | `plain.tsx` | 否 |
| 垂直分割线 | `vertical.tsx` | 否 |
| 样式自定义 | `customize-style.tsx` | 否 |
| 组件 Token | `component-token.tsx` | 是 |
| 变体 | `variant.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |

> debug 标记依据：`component-token.tsx` 文案即“组件 Token Debug”，标 debug；`customize-style.tsx` 为正经 style 覆盖 demo（文件名无 debug），标非 debug；官方 `_semantic.tsx` 为内部语义节点示例，不计入上表。

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；纯展示分隔，不依赖组内其他 10 件，可先行实现。
- **等谁**：无；常作 Flex/Space/Row 子项被引用，不同文件并行安全。
- **文件归属**：`ui/kit/divider/`（只改自己文件，并行安全）。
- **ConfigProvider**：主题（线色/字色 Token）、默认 props。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| children | 嵌套的标题 | ReactNode | - | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | dashed | 是否虚线 | boolean | false | orientation | 水平或垂直类型 | `horizontal` \| `vertical` | `horizontal` | - | × |
| ~~orientationMargin~~ | 标题和最近 left/right 边框之间的距离，去除了分割线，同时 `titlePlacement` 不能为 `center`。如果传入 `string` 类型的数字且不带单位，默认单位是 px | string \| number | - | plain | 文字是否显示为普通正文样式 | boolean | false | 4.2.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | size | 间距大小，仅对水平布局有效 | `small` \| `medium` \| `large` | - | 5.25.0 | × |
| titlePlacement | 分割线标题的位置 | `start` \| `end` \| `center` | `center` | - | × |
| ~~type~~ | 水平还是垂直类型 | `horizontal` \| `vertical` | `horizontal` | - | × |
| variant | 分割线是虚线、点线还是实线 | `dashed` \| `dotted` \| `solid` | solid | 5.20.0 | × |
| vertical | 是否垂直，和 orientation 同时配置以 orientation 优先 | boolean | false | - | × |

### 导入方式

```js
import { Divider } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `children` | 嵌套的标题 | ReactNode | - | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `dashed` | 是否虚线 | boolean | false | — |
| `orientation` | 水平或垂直类型 | `horizontal` \| `vertical` | `horizontal` | - |
| `orientationMargin` | 标题和最近 left/right 边框之间的距离，去除了分割线，同时 `titlePlacement` 不能为 `center`。如果传入 `string` 类型的数字且不带单位，默认单位是 px | string \| number | - | — |
| `plain` | 文字是否显示为普通正文样式 | boolean | false | 4.2.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `size` | 间距大小，仅对水平布局有效 | `small` \| `medium` \| `large` | - | 5.25.0 |
| `titlePlacement` | 分割线标题的位置 | `start` \| `end` \| `center` | `center` | - |
| `type` | 水平还是垂直类型 | `horizontal` \| `vertical` | `horizontal` | - |
| `variant` | 分割线是虚线、点线还是实线 | `dashed` \| `dotted` \| `solid` | solid | 5.20.0 |
| `vertical` | 是否垂直，和 orientation 同时配置以 orientation 优先 | boolean | false | - |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Divider** 的验收清单：

1. **配置面**：`orientation`/`vertical`（orientation 优先）、`size`（8/16/24）、`variant`+`dashed` 糖、`children` 标题、`titlePlacement`、`plain`（§6.3）。
2. **几何**：水平 marginBlock、垂直 0.9em 高、标题字号 16/14（§6.2，±0.5px）。
3. **非交互**：无 hover/press/focus/disabled 态；根 `role=separator`（§6.4–§6.6）。
4. **示例矩阵**：P0 按 §6.8（6 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/divider
- 中文文档：https://ant.design/components/divider-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/divider
- 驱动 gpui kit：`divider`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章按 `WIDGET_MODEL.md` §7 新模板重写工程部分：**Props 表 / State 表 / 拼装图 / Token 表**。§1–§3 仍是产品真值；旧 Go 签名（New/Set 系）、旧用例号（DIV-xx）、旧 L1–L4 分层已删除，不再作为实现或验收依据。
> **1:1 口径**：与 antd **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字）；判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。
> 源码真值：`/home/yanghy/app/projects/ant-design/components/divider/`（`style/index.ts` + `divider.tsx` + `index.zh-CN.md` + demo）。

### 6.1 验收对象与边界

- 官方 9 个 demo：**8 个非 debug 全部进真窗**——horizontal / with-text / size / plain / vertical / customize-style / variant / style-class；`component-token` 标记 debug，不进窗、不验收。
- 三证据合证缺一不可：逻辑探针 + 数值断言 + 交互注入断言（AGENTS 像素级断言规范 2026-11-21 终稿；golden/ACCEPTANCE 已退役）。
- 不做：浏览器逐字节哈希一致；浏览器-only 且桌面无等价映射的能力（见 §6.9）。

### 6.2 度量基线（产品增量）

#### 6.2.1 几何与排版

| 项 | 值 | 来源 / 说明 |
| --- | --- | --- |
| 水平（size 未设 / large）`marginBlock` | **24** | antd `marginLG`；无 size class |
| 水平 size=medium（兼容 middle）`marginBlock` | **16** | antd `margin` |
| 水平 size=small `marginBlock` | **8** | antd `marginXS` |
| 带文字水平 `marginBlock` 基线 | **16** | `dividerHorizontalWithTextGutterMargin = margin`；size 显式时按档覆盖 |
| 线宽 | **1** | `lineWidth` |
| 标题字号（非 plain） | **16** | `fontSizeLG` |
| 标题字号（plain） | **14** | `fontSize` |
| 标题字重（非 plain / plain） | **500 / 400** | antd CSS `font-weight: 500` / `normal` |
| 标题色（非 plain / plain） | `colorTextHeading` / `colorText` | §6.2.2 |
| 标题行高 | 字号 × `lineHeight`（1.5714285714285714） | antd CSS 继承行高；kit 用 `seed.LineHeight` 重算 |
| 标题 `paddingInline` | **1em** | 组件 Token `textPaddingInline`；随标题字号：非 plain 16 / plain 14 |
| start/end 默认近侧轨比 | **0.05 / 0.95** | 组件 Token `orientationMargin` |
| 显式 `orientationMargin` | 近侧轨 **0**、远侧 **100%**；标题近侧 padding **0**、margin=显式值 | antd `no-default-orientation-margin-*` 分支 |
| 垂直高度 | **0.9em**（× 当前正文字号 14 = 12.6） | antd `height: 0.9em` |
| 垂直 `marginInline` | **8** | 组件 Token `verticalMarginInline = marginXS` |
| 垂直光学偏移 | **-0.06em**（×14 = -0.84） | antd `top: -0.06em`；P0 可近似 0，P1 必做 |
| 垂直 `marginBlock` | **0** | antd 垂直态清零 |

> `size` 仅水平有效；垂直忽略 `size`。`children + vertical` 时 antd 忽略文字（development warning），kit 同样不画标题。

#### 6.2.2 颜色（语义）

| 用途 | Token | 浅色默认值 |
| --- | --- | --- |
| 分割线色 | `colorSplit` | `rgba(0,0,0,0.06)`（白底合成 `#f0f0f0`；antd alias `getAlphaColor(colorBorderSecondary, colorBgContainer)`） |
| 标题色（非 plain） | `colorTextHeading` | `rgba(0,0,0,0.88)` |
| 标题色（plain） | `colorText` | `rgba(0,0,0,0.88)` |
| 页面容器底 | `colorBgContainer` | `#ffffff`（页面背景，不是线色） |

禁止把品牌主色（如 `#1677ff`）当作分割线默认色。

### 6.3 Props 表（12 个官方参数一个不少）

Go 类型（枚举值原样抄 antd，不自创名字）：

```go
type DividerOrientation string   // "" 未设 | horizontal | vertical
type DividerSize int             // 0 未设 | Small | Medium | Large
type DividerVariant string       // solid | dashed | dotted
type DividerTitlePlacement string // center | start | end（left/right 兼容映射）
```

| # | antd 参数 | Go 字段 | 类型 | 默认值 | 走哪个 Token | 说明 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `children` | `Children` | string | `""` | 无（内容）；排版走 `DividerTitleFontSize/Weight/Color` + `DividerTextPaddingInline` | 空 = 纯线；vertical 时忽略 |
| 2 | `classNames` | `ClassNames` | map[string]string | nil | 无（语义钩子） | 键 root / rail / content；桌面无 CSS 类，只作语义节点标记与测试查询 |
| 3 | `dashed` | `Dashed` | bool | false | `DividerLineStyle`（有效线型） | 糖：variant=solid 时仍切 dashed |
| 4 | `orientation` | `Orientation` | DividerOrientation | `""`（有效 horizontal） | 无（布局选择） | horizontal / vertical；优先级最高 |
| 5 | `orientationMargin` | `OrientationMargin` | string | `""`（未设） | `DividerOrientationMargin` = 0.05 | 仅 start/end 生效，center 忽略；纯数字=px，支持 `"20"` / `"2em"` / `"10%"` |
| 6 | `plain` | `Plain` | bool | false | `DividerTitleFontSize/Weight/Color`（plain 档） | 正文字号标题 |
| 7 | `styles` | `Styles` | DividerStyles | 零值 | 覆盖 Resolve 结果，不改结构 | 键 root / rail / content；字段见下 |
| 8 | `size` | `Size` | DividerSize | `DividerSizeUnset` | `DividerMarginBlock*` | small=8 / medium=16 / large=24 / 未设=24；仅水平 |
| 9 | `titlePlacement` | `TitlePlacement` | DividerTitlePlacement | `Center` | `DividerOrientationMargin`（start/end 轨比） | center / start / end；left→start、right→end |
| 10 | `type` | `Type` | DividerOrientation | `""`（deprecated） | 同 orientation | 优先级最低；orientation > vertical > type |
| 11 | `variant` | `Variant` | DividerVariant | `Solid` | `DividerLineStyle` / `DividerDashPattern` / `DividerDotPattern` | solid / dashed / dotted |
| 12 | `vertical` | `Vertical` + `VerticalSet` | bool + bool | false / 未设 | 同 orientation | 显式 false 也压过 type；orientation 合法时以 orientation 为准 |

**有效值规则：**

- 有效方向：`Orientation` 合法 → `Vertical` 显式（VerticalSet）→ `Type` 合法 → horizontal。
- 有效线型：`Variant=dotted` > (`Variant=dashed` 或 `Dashed`) > solid。
- 有效 `marginBlock`：vertical 忽略；带文字且 size 未设 = 16；其余按 size 档（未设 = 24）。

**kit 扩展参数（不属于 antd 12 参数，单独列出）：**

| Go 字段 | 类型 | 默认值 | 用途 |
| --- | --- | --- | --- |
| `AriaLabel` | string | `""` | 非空时 role=separator + 无障碍名；空 = 纯装饰，不进读屏流 |
| `Face` | text.Face | nil | 真字 face；窗侧用 `wrkit.FaceAt` 传入，避免 CJK 丢字/拉丁回退 |
| — | — | — | **不提供 Disabled**：antd Divider 没有 disabled 参数，纯装饰件没有可禁用行为（见 §6.4） |

**`Styles` 的 Go 映射（语义键 → 类型化字段，不做 CSS 字符串透传）：**

| 语义键 | 字段 | 对应 antd style | 覆盖的 demo |
| --- | --- | --- | --- |
| root | `LineColor` / `LineWidth` / `LineStyle` / `Background` / `Opacity` / `Height` | borderColor / borderWidth / borderStyle / background / opacity / height | customize-style、style-class、variant |
| rail | `LineColor` / `Opacity` | borderColor / opacity | style-class |
| content | `Color` / `FontSize` / `Italic` / `Margin`（1–4 值） | color / fontSize / fontStyle / margin | with-text、style-class、plain |

> `Styles.Content.Margin` 与 `OrientationMargin` 同时给时，`Styles.Content.Margin` 优先（antd 的弃用路径：`styles.content.margin` 取代 `orientationMargin`）。

### 6.4 State 表（Divider 无状态，如实声明）

| 项 | 结论 | 说明 |
| --- | --- | --- |
| 交互状态 | **无** | antd Divider 是非交互装饰件：无 hover / pressed / focused / loading / error / selected / expanded |
| `Disabled` | **不适用** | 没有 Disabled 参数；`Ctx.Disabled` 不改变线色、字色、间距或布局。**不伪造 Disabled 状态位**，也不建空 StateResolver 假装覆盖 |
| `StateResolver` | 不使用 | 外观只由 Props + seed 解析，没有按状态取值的表 |
| 状态位 | **0** | 实例不持有 `WidgetState` 位 |
| `DirtyClassOf` | 交互状态恒 `DirtyNone` | 无状态位；仅 Props/Ctx 更新用内部位声明 `DirtyLayout`，不伪造 Disabled/交互状态 |
| `SetState` | **不提供** | 纯展示件没有状态机；不写空实现充数 |
| 唯一脏路径 | Props 更新 / Ctx 更新 | `Update` 换 Props 快照：内容/尺寸/线型/方向变化 → relay 标 Layout；仅线色/字色变化 → Paint。`UpdateCtx` 重解析 Theme/Size/Dir 后同样走 relay |
| 订阅 aspects | `Theme` / `Size` / `Dir` | 不订阅 Disabled / Locale / Motion：无禁用视觉差、无文案、无动效 |
| 动效 / Ticker | **无** | 无 loading、无入场动画；不进调度器 |

**门禁口径（纯展示件）：**

- Props / 接线 / Token / 绑定契约照常过；绑定契约要求 Mount / UpdateCtx / Unmount / Node / DirtyClassOf 五件齐，Build 尾 `scope.Attach`，`Update` 走 relay 标脏，挂树 `Registry.Subscribe` 登记 above aspects。
- State 查不按交互件判：单测断言「无状态位 + `DirtyClassOf=DirtyNone` + 无 StateResolver 表」，窗 JSON 记 `state_check:"stateless"`。现有 `gate.CheckState` 强制要求 Disabled 位，**不适用于 Divider**；要么在 gate 补一个无状态声明口，要么窗侧明确跳过并留痕（开工前定，见 §6.10）。

### 6.5 拼装图（只用 L1 / L2）

**水平无标题：**

```text
DividerRoot（prim.PadBox：top/bottom = MarginBlock）
└─ prim.Rule（horizontal，厚 = LineWidth，色 = LineColor，pattern = EffectiveVariant）
```

**水平带标题：**

```text
DividerRoot（prim.PadBox：top/bottom = MarginBlock）
└─ prim.FlexLayout（row，crossCenter，gap = 0）
   ├─ prim.Rule  flex = 近侧权重   [rail-start]
   ├─ prim.NewPadBox（horizontal = TextPaddingInline）
   │    └─ prim.NewLabel（Children，Face，FontSize/Weight/Color，maxLines=1）
   └─ prim.Rule  flex = 远侧权重   [rail-end]

权重：Center 50/50；Start 5/95；End 95/5；
显式 OrientationMargin → 近侧 0 / 远侧 100%，标题近侧 padding 0、margin = 显式值。
```

**垂直：**

```text
DividerRoot（prim.PadBox：inline left/right = VerticalMarginInline）
└─ prim.Rule（vertical，宽 = LineWidth，高 = 0.9 × 正文字号，
              offsetY = -0.06 × 正文字号，色 = LineColor，pattern = EffectiveVariant）
```

**L1 件（prim）：**

| 件 | 用途 |
| --- | --- |
| `prim.PadBox` / `prim.NewSizedBox` | marginBlock / marginInline 与线盒尺寸 |
| `prim.FlexLayout` | rail-start + content + rail-end 三件与 0.05/0.95 权重 |
| **`prim.Rule`（本次补）** | 水平/垂直线基础件：solid / dashed / dotted，线宽/色/长度；产品层不写绘制 |
| `prim.NewLabel`（补 Weight） | 标题文字，Face 可选，字号/字重/颜色/单行 |
| `prim.DecoratedBox` | `Styles.Root.Background` |
| `prim.NewOpacity` | `Styles.Root.Opacity` / `Styles.Rail.Opacity` |

**L2 / scope：**

| 件 | 用途 |
| --- | --- |
| `behavior` 语义审计 | role=separator / aria 名；纯装饰不挂节点 |
| `scope` | Ctx（Theme/Size/Dir）、Attach、Registry.Subscribe |

**不使用：** Interactive、Field、Focus、Overlay、Motion、Ticker。Divider 不抢焦点、无手势、无浮层、无动效。

### 6.6 Token 表（组件 Token 名与值）

组件 Token 由 `DividerTheme` 承载，`ResolveDivider(seed, props) → ResolvedDivider` 是唯一合并点；三级顺序：**Props.Styles > Ctx 组件主题（暂无覆盖表）> seed**。

| 组件 Token | 浅色值 | 来源 |
| --- | --- | --- |
| `DividerLineColor` | `rgba(0,0,0,0.06)` | 全局 alias `colorSplit`（`ui/theme` 新增字段） |
| `DividerLineWidth` | 1 | `seed.LineWidth` |
| `DividerMarginBlockUnset` | 24 | `seed.MarginLG` |
| `DividerMarginBlockLarge` | 24 | `seed.MarginLG` |
| `DividerMarginBlockMedium` | 16 | `seed.Margin` |
| `DividerMarginBlockSmall` | 8 | `seed.MarginXS` |
| `DividerMarginBlockWithText` | 16 | `seed.Margin` |
| `DividerVerticalHeightEm` | 0.9 | 组件常量（antd `height: 0.9em`） |
| `DividerVerticalMarginInline` | 8 | `seed.MarginXS` |
| `DividerVerticalOffsetEm` | -0.06 | 组件常量（antd `top: -0.06em`） |
| `DividerTextPaddingInlineEm` | 1 | 组件 Token `textPaddingInline` |
| `DividerTitleFontSize` | 16 | `seed.FontSizeLG` |
| `DividerTitleFontSizePlain` | 14 | `seed.FontSize` |
| `DividerTitleWeight` | 500 | 组件常量（antd `font-weight: 500`） |
| `DividerTitleWeightPlain` | 400 | 组件常量（normal） |
| `DividerTitleColor` | `rgba(0,0,0,0.88)` | `seed.ColorTextHeading` |
| `DividerTitleColorPlain` | `rgba(0,0,0,0.88)` | `seed.ColorText` |
| `DividerTitleLineHeight` | 1.5714285714285714 | `seed.LineHeight`（乘标题字号） |
| `DividerOrientationMargin` | 0.05 | 组件 Token `orientationMargin` |
| `DividerContentEdgePadding` | 0 | 组件计算 Token `sizePaddingEdgeHorizontal` |
| `DividerDashPattern` | `[4,3]` | 组件常量（P0 近似；P1 对浏览器纹样） |
| `DividerDotPattern` | `[1,2]` | 组件常量（P0 近似；P1 对浏览器纹样） |

> **深色说明**：线色与字色都跟主题种子走；当前 `ui/theme` 只有浅色种子，深色截图需要先补 dark 种子（见 §6.10）。

### 6.7 无障碍（产品增量）

| 项 | 要求 |
| --- | --- |
| role | 根节点 `separator` |
| 名字 | `AriaLabel` 非空时作为无障碍名 |
| 纯装饰 | `AriaLabel` 为空 = 纯装饰：不挂语义节点（等价 `aria-hidden`），不出现在读屏流 |
| 焦点 | 不参与 Tab、不抢焦点、无键盘激活 |
| 命中 | 装饰件不接受点击；命中不改变任何状态 |

测试文件 `divider_a11y_test.go` 断言：有名字 → `RoleSeparator + Label`；无名字 → `nil`；`TabStop=false`。

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与 P1 一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `orientation` / `vertical` / `type` | 水平 + 垂直；orientation > vertical > type |
| `size` | small / medium / large / 未设 |
| `variant` + `dashed` | solid / dashed / dotted |
| `children` / 标题 | 带文字分割线 |
| `titlePlacement` | start / end / center |
| `plain` | 正文字号标题 |
| 官方主路径示例 | horizontal、with-text、size、plain、vertical、variant |
| 度量 §6.2 | Token / 默认值断言 |
| a11y §6.7 | role=separator |
| 三证据 | 逻辑探针 + 像素断言 + Golden |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames / styles 深度（root/rail/content 函数式） | P1 必做；Go 侧用类型化 `DividerStyles` 覆盖 |
| `orientationMargin` 绝对 px + `styles.content.margin` 全矩阵 | P1 必做；默认比例 0.05 |
| 垂直光学 `top:-0.06em` 像素级 | P1 必做 |
| dashed / dotted 与浏览器纹样逐像素 | P1 必做（当前 `[4,3]` / `[1,2]` 近似） |
| `styles.content.fontStyle: italic` | 当前字段可解析但不改字形（RenderText 无斜体面）；style-class demo 用线色/字色/透明度代替 |
| ConfigProvider 全局 Divider 默认 | P1 必做 |
| debug 示例 | 不验收（仅参考） |

**9 例 → 范围对应表：**

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 水平分割线 / 带文字 / 间距大小 / 正文样式 / 垂直分割线 / 变体 | P0 | 方向 + 标题 + 尺寸 + 线型主路径，真窗必备 |
| 样式自定义 | P1 | Styles 覆盖深度（线色/线宽/高度/底色） |
| 自定义语义结构的样式和类 | P1 | semantic 深度（结构可挂载） |
| 组件 Token | 不计 | debug 内部用例，不进窗 |

### 6.9 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为 | **对等** | P0 |
| 尺寸 / 色 Token | **对等** | P0 |
| dashed / dotted 像素纹样 | **近似** stroke dash（P0 可见区分；P1 逐像素） | P0 / P1 |
| 垂直 `-0.06em` 光学偏移 | **近似**（P0 可为 0；P1 必做） | P0 / P1 |
| `classNames` | 桌面无 CSS 类：只作语义节点标记，不产生样式 | P1 |
| `styles` | Go 类型化覆盖（root/rail/content 字段），不做 CSS 字符串透传 | P1 |
| `orientationMargin` 字符串 | 解析 `px` / `em` / `%`；纯数字按 px | P1 |
| ConfigProvider 全局默认 | 随 Ctx 组件主题 | P1 |
| 与官方 demo 渲染对齐 | **验收目标**（DEV_MODE §6.8 指纹对账） | — |

### 6.10 三证据与门禁

| 证据 | 内容 |
| --- | --- |
| 逻辑探针 | 12 参数默认值与优先级、`Resolve` Token 值、布局矩阵（Exact/Min/Max）、轨比 0.05/0.95、字号 16/14、margin 8/16/24、垂直 0.9em/±0.5px、无障碍 |
| 像素断言 | 线色（白底合成 `#f0f0f0`）、线位置、标题墨量、垂直高度、dashed/dotted 可见区分、三档间距 |
| 基线 | golden PNG 已按 V1 退役；基线 = 数值指纹自动生成与对账（零截图零签字，DEV_MODE §6.8） |
| 三主题截图 | `testdata/showcase_divider_theme_default.png` / `_dark.png` / `_compact.png`；**dark 缺口**：`ui/theme` 当前只有浅色种子，开工前确认补 `DarkTokens()` 还是窗侧演示主题 |
| 窗侧门禁 | `gate.CheckProps`（12/12）、`gate.CheckWiring`、`gate.CheckToken`、绑定契约查；State 查走 §6.4 的无状态声明 |
| 运行 | `GPUI_BACKEND=native|go RUN_SECONDS=6 go run ./examples/kit/divider -auto-only`；基线 1200×800，做一次调大小回基线 |

### 6.11 完成定义（DoD）

1. §6.3 的 12 个官方参数全部有 Go 字段、默认值与单测（12/12）。
2. §6.4 无状态声明成立：无状态位、`DirtyClassOf=DirtyNone`、无 StateResolver；绑定契约五件齐。
3. §6.6 Token 值全部有单测（浅色默认；三主题按确认方案）。
4. §6.8 P0+P1 全部实现；8 个非 debug demo 进真窗，debug 不进。
5. 验收齐：spec v2 `--audit` 双车道（headless + 真窗）failed=0 + 数值指纹基线对账绿（DEV_MODE §9/§6.8）；调大小回 1200×800。
6. 真窗按 KIT_WINDOW_STANDARD：白底整窗、无壳、窗组成五件、retained、文字挂 face、滚动视口。
7. 自动验收全绿（零签字，DEV_MODE §9）；PROGRESS.md 对应行更新状态并记验证 commit。

---

**本章状态（2026-11-21）**：v1 实现章已被 spec v2 试点取代——实现与验收以 `examples/kit/divider/spec.json` + [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 为准；§1–§3 产品真值继续有效，本章四表冻结备查。
