# Statistic 统计数值
> 来源：[Ant Design 6.5.x Statistic](https://ant.design/components/statistic)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：展示统计数值。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

展示统计数值。

**Statistic** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 单位 | 复现「单位」视觉与布局 |
| 动画效果 | 复现「动画效果」视觉与布局 |
| 在卡片中使用 | card 风格容器 |
| 计时器 | 复现「计时器」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `classNames`

- **说明**：用于自定义 Statistic 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `decimalSeparator`

- **说明**：设置小数点
- **类型**：string
- **默认值**：`.`

#### `formatter`

- **说明**：自定义数值展示，覆盖内置数字格式化
- **类型**：`(value) => ReactNode`
- **默认值**：-

#### `groupSeparator`

- **说明**：设置千分位标识符
- **类型**：string
- **默认值**：`,`

#### `precision`

- **说明**：数值精度，不足补 0
- **类型**：number
- **默认值**：-

#### `format`

- **说明**：Timer/倒计时展示模板（`formatCounter` 路径）
- **类型**：string
- **默认值**：`HH:mm:ss`
- **占位符白名单**：`Y` 年 / `M` 月 / `D` 天 / `H` 时 / `m` 分 / `s` 秒 / `S` 毫秒；重复字母表补零宽度（如 `HH` 两位）；`[...]` 内为字面量不解析

#### `loading`

- **说明**：数值是否加载中
- **类型**：boolean
- **默认值**：false
- **版本**：4.8.0

#### `prefix`

- **说明**：设置数值的前缀
- **类型**：ReactNode
- **默认值**：-

#### `styles`

- **说明**：用于自定义 Statistic 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `suffix`

- **说明**：设置数值的后缀
- **类型**：ReactNode
- **默认值**：-

#### `title`

- **说明**：数值的标题
- **类型**：ReactNode
- **默认值**：-

#### `valueStyle`

- **说明**：设置数值区域的样式，请使用 `styles.content` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `type`

- **说明**：计时类型，倒计时或者正计时
- **类型**：`countdown` | `countup`
- **默认值**：-
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `countdown` | 官方取值 `countdown` |
  | `countup` | 官方取值 `countup` |

### 1.4 交互视觉状态（实现检查表）

| 状态 | 要求 |
| --- | --- |
| default | 标题描述色 + 数值标题色，字号符合 §6.2 |
| loading | 内容区换 Skeleton，标题仍可显示 |
| hover/active/focus/disabled | N/A：展示控件，不可交互不可聚焦 |
| error/warning | N/A：无表单 status 态（Card 示例内容色覆盖走 `styles.content`） |

### 1.5 语义化 DOM 与主题

- 支持 `classNames` / `styles`；kit 应对齐语义节点钩子。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

- 当需要突出某个或某组数字时。
- 当需要展示带描述的统计类数据时使用。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **单位**（`unit.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **动画效果**（`animated.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **在卡片中使用**（`card.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **计时器**（`timer.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 数值内容 |
| `onChange` | 值变化 | 倒计时时间变化时触发 |
| `loading` | 加载中 | 数值是否加载中 |
| `onFinish` | 提交成功 | 倒计时完成时触发 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 单位 | `unit.tsx` | 否 |
| 动画效果 | `animated.tsx` | 否 |
| 在卡片中使用 | `card.tsx` | 否 |
| 计时器 | `timer.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L1（纯展示件，无上游 kit 等待；`card.tsx` 反向依赖 `card` 容器）。
- **等谁**：等 Skeleton（`loading` 骨架）与 Ticker（Timer/`loading` 刷新）就绪；不等其他组件，不同文件并行安全。
- **文件归属**：`ui/kit/statistic/`（只改自己文件，并行安全）。
- **组合**：Card 内作数值区；`formatter` 覆盖内置格式化。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

#### Statistic

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| classNames | 用于自定义 Statistic 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> | - | decimalSeparator | 设置小数点 | string | `.` | formatter | 自定义数值展示 | (value) => ReactNode | - | groupSeparator | 设置千分位标识符 | string | `,` | loading | 数值是否加载中 | boolean | false | 4.8.0 | × |
| precision | 数值精度 | number | - | prefix | 设置数值的前缀 | ReactNode | - | styles | 用于自定义 Statistic 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom) , CSSProperties> | - | suffix | 设置数值的后缀 | ReactNode | - | title | 数值的标题 | ReactNode | - | value | 数值内容 | string \| number | - | ~~valueStyle~~ | 设置数值区域的样式，请使用 `styles.content` 替代 | CSSProperties | - 
#### Statistic.Countdown <Badge type="error">Deprecated</Badge>

<Antd component="Alert" title="版本 >= 5.25.0 时请使用 Statistic.Timer 作为替代方案。" type="warning" banner="true"></Antd>

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| format | 格式化倒计时展示，参考 [dayjs](https://day.js.org/) | string | `HH:mm:ss` | suffix | 设置数值的后缀 | ReactNode | - | value | 数值内容 | number | - | onFinish | 倒计时完成时触发 | () => void | - 
#### Statistic.Timer 

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| type | 计时类型，倒计时或者正计时 | `countdown` \| `countup` | - | prefix | 设置数值的前缀 | ReactNode | - | title | 数值的标题 | ReactNode | - | valueStyle | 设置数值区域的样式 | CSSProperties | - | onChange | 倒计时时间变化时触发 | (value: number) => void | - 
```js
import { Statistic } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `classNames` | 用于自定义 Statistic 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `decimalSeparator` | 设置小数点 | string | `.` | — |
| `formatter` | 自定义数值展示 | (value) => ReactNode | - | — |
| `groupSeparator` | 设置千分位标识符 | string | `,` | — |
| `loading` | 数值是否加载中 | boolean | false | 4.8.0 |
| `precision` | 数值精度 | number | - | — |
| `prefix` | 设置数值的前缀 | ReactNode | - | — |
| `styles` | 用于自定义 Statistic 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `suffix` | 设置数值的后缀 | ReactNode | - | — |
| `title` | 数值的标题 | ReactNode | - | — |
| `value` | 数值内容 | string \| number | - | — |
| `valueStyle` | 设置数值区域的样式，请使用 `styles.content` 替代 | CSSProperties | - | — |
| `format` | 格式化倒计时展示，参考 [dayjs](https://day.js.org/) | string | `HH:mm:ss` | — |
| `onFinish` | 倒计时完成时触发 | () => void | - | — |
| `onChange` | 倒计时时间变化时触发 | (value: number) => void | - | — |
| `type` | 计时类型，倒计时或者正计时 | `countdown` \| `countup` | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Statistic** 的验收清单（与 §6.8 打架以 §6.8 为准）：

1. **配置面**：覆盖 §6.8 P0+P1 字段（value/title/prefix/suffix/precision/分隔符/formatter/loading/Timer type/format/onChange/onFinish）；P1 必须实现且命名与官网一致。
2. **视觉态**：标题 description 色+数值 heading 色、loading 换 Skeleton（§6.5）；无 hover/active/disabled/focus 整件态，不套模板。
3. **度量**：标题 14/数值 24/间距 4（§6.2）。
4. **Timer**：countdown/countup + Ticker + onFinish 恰一次（STA-S4）。
5. **无障碍**：group 角色 + 数值可读（§6.6）；展示控件不抢焦点。
6. **主题**：Token 化（§6.2）；CountUp 像素级 P1，P0 formatter 瞬时终值。
7. **示例矩阵**：官方非 debug **6** 个：P0 **6** 全收（§6.8 主路径，含动画 formatter 近似）。
8. **表单专项**：N/A（展示控件，无 rules/dependencies 校验语义）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/statistic
- 中文文档：https://ant.design/components/statistic-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/statistic
- 驱动 gpui kit：`statistic`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Statistic** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/statistic/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Statistic）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 数值格式化、精度/分隔符、Timer 计时与回调主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Statistic）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：展示统计数值。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。  
源码：`components/statistic/style/index.ts`（`prepareComponentToken` + `genStatisticStyle`）。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| `titleFontSize` | **14** | 组件 Token；回落 `fontSize` |
| `contentFontSize` | **24** | 组件 Token；回落 `fontSizeHeading3`（antd seed） |
| header `paddingBottom` | **4** | `marginXXS`；kit 回落 `marginXS`/`paddingXS`=4 |
| prefix `marginInlineEnd` | **4** | `marginXXS` |
| suffix `marginInlineStart` | **4** | `marginXXS` |
| skeleton 顶 pad（loading） | **16** | `padding` |
| 圆角（styles 覆盖用） | **6** | `borderRadius` |
| 边框线宽（styles 覆盖用） | **1** | `lineWidth` |
| Focus ring outset（可聚焦子控件） | ≈ **1.5px** 可见 | 可调，必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 标题色 | `colorTextDescription` ≈ `colorTextSecondary` | antd title 用 description 色 |
| 数值/内容色 | `colorTextHeading` ≈ `colorText`（A≈0.88） | content 色 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | 通用 |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | card 示例 content 色覆盖 |
| 边框 / 容器底 | `colorBorder` / `colorBgContainer` | styles 覆盖 / Card 容器 |
| loading 骨架 | `colorFillSecondary` | Skeleton 条 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。  
**Statistic** 与 **Statistic.Timer** 分表；Timer 在 ≥5.25 替代已弃用的 Countdown。

#### Statistic

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `value` | 数值内容 | `string \| number` | `0` |
| `title` | 标题 | string / Node | - |
| `prefix` / `suffix` | 数值前后缀 | string / Node | - |
| `precision` | 小数精度（内置数字格式化） | int | -（不强制） |
| `decimalSeparator` | 小数点 | string | `.` |
| `groupSeparator` | 千分位 | string | `,` |
| `formatter` | 自定义数值展示（覆盖内置格式化） | `func(value) string\|Node` | - |
| `loading` | 数值区 Skeleton | bool | false |
| `valueStyle` | **弃用**，映射 `styles.content` | Style | - |
| `styles` / `classNames` | 语义钩子 root/header/title/content/value/prefix/suffix | 浅 Style / ClassNames | - |

#### Statistic.Timer

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `type` | `countdown` \| `countup` | enum | **必填** |
| `value` | 目标/起点时间戳（ms，Unix 毫秒） | number | - |
| `format` | dayjs 风格时间模板 | string | `HH:mm:ss` |
| `title` / `prefix` / `suffix` | 同 Statistic | string / Node | - |
| `onChange` | 时间差变化（ms） | `func(diffMs float64)` | - |
| `onFinish` | **仅 countdown** 到 0 触发一次 | `func()` | - |

**配置优先级（通用）：** 受控 props（`value`）> 显式字段 > 组件默认 > ConfigProvider 全局默认（P1）。

### 6.4 交互状态机（L1）

```text
[idle]
  title? + content(prefix + formatted value + suffix)
  loading=true ──► content 换 Skeleton（Ticker 闪烁）
  Timer:
    mount/AttachTicker ──► 按 ~60fps Tick 刷新展示
    countdown: remaining = max(target-now, 0)
      remaining==0 且未 finished ──► onFinish() 一次，停表
    countup: elapsed = max(now-target, 0)
    每次 Tick ──► onChange(diffMs)
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| STA-S1 | `value` 默认 0；数字走内置格式化 | 展示文案正确 |
| STA-S2 | `precision=2` | 两位小数（不足补 0） |
| STA-S3 | `prefix`/`suffix` | 前后缀出现在数值两侧，间距 marginXXS |
| STA-S4 | Timer `countdown` 到期 | `onFinish` 恰一次；展示停在 0 |
| STA-S5 | `loading=true` | 内容区 Skeleton，Ticker 激活 |
| STA-S6 | `styles.content` / `valueStyle` | 色/字号覆盖 content |
| STA-S7 | `groupSeparator` / `decimalSeparator` | 千分位与小数点可配 |
| STA-S8 | `formatter` | 覆盖内置格式；Timer 内部也走 formatter 路径 |
| STA-S9 | Timer `format` | `HH:mm:ss` / `D 天 H 时 m 分 s 秒` 等模板 |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 标题 description 色 + 数值 heading 色；字号 §6.2 |
| loading | 内容换 Skeleton；标题仍可显示 |
| styles 覆盖 | content/value/title/prefix/suffix 浅 Style 生效 |
| 主题切换 | 色与间距随 Theme 更新 |

**动效：** loading Skeleton 与 Timer 刷新走 Host Tick；CountUp 像素级入场 **P1**（P0 可用 formatter 瞬时终值）。尊重 reduced-motion。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 根 | `role=group`；可选 `AriaLabel` |
| 装饰前缀图标 | decorative / aria-hidden |
| 数值文案 | 可读（文本节点） |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 数值格式化/精度/分隔符/Timer 计时回调主路径（§6.1 L1） | **对等** | P0 L1 |
| 标题 14/数值 24/间距 4 与色 Token（§6.2） | **对等** | P0 L2 |
| CountUp 动画像素（`animated.tsx`） | **近似**：P0 formatter 瞬时终值 | P0 近似 / P1 像素 |
| Timer 刷新率 | Host Tick（≈60fps 目标） | P0 |
| Semantic classNames/styles 函数形态 | 浅钩子 P0；函数深度 P1 | 分档 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| `_semantic.tsx` 文档预览 | 不进 P0 gallery | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `value`（string\|number，默认 0） | 必须 |
| `title` | 必须 |
| `prefix` / `suffix` | 必须（string 或 Node） |
| `precision` / `decimalSeparator` / `groupSeparator` | 必须（内置数字格式化） |
| `formatter` | 必须（覆盖内置；动画示例用终值） |
| `loading` + Skeleton Ticker | 必须 |
| `styles.content`（兼容 `valueStyle`）+ 浅 semantic styles/classNames | 必须 |
| **Statistic.Timer**：`type` / `format` / `onChange` / `onFinish` + Ticker | 必须 |
| 官方主路径示例 | 基本、单位、动画效果（formatter 近似）、在卡片中使用、计时器、自定义语义结构的样式和类 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求 |
| §6.9 中 L1/L2 且非 P1 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| CountUp / 动画像素级 | `animated.tsx` 真滚动数字 |
| semantic classNames/styles 函数形态深度 | P1 必做 |
| `_semantic.tsx` 文档预览页 | P1 必做 |
| ConfigProvider 全局 statistic 默认 | P1 必做 |
| 弃用 `Statistic.Countdown` 独立类型（已并入 Timer） | 仅文档兼容说明 |
| debug 示例 | 不验收（仅参考） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestStatistic_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Statistic 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| STA-01 | L1 | NewStatistic 默认创建 | 不崩溃；`value` 默认 0；loading=false；分隔符 `.` / `,` |
| STA-02 | L1 | value 显示 | 数字文案（含千分位默认） |
| STA-03 | L1 | precision=2 | 两位小数 |
| STA-04 | L1 | prefix/suffix | 前后缀 |
| STA-05 | L1 | Timer countdown 结束 | onFinish 一次 |
| STA-06 | L1 | loading | 加载皮 + Ticker 可绑 |
| STA-07 | L1 | styles.content / valueStyle | 色/字号覆盖 |
| STA-08 | L1 | 复现官方示例「基本」（`basic.tsx`） | title+value+precision+loading；无控制台级错误 |
| STA-09 | L1 | 复现官方示例「单位」（`unit.tsx`） | prefix/suffix |
| STA-10 | L1 | 复现官方示例「动画效果」（`animated.tsx`） | formatter 路径可用（像素动画 P1） |
| STA-11 | L1 | 复现官方示例「在卡片中使用」（`card.tsx`） | Card 内 content 色 + prefix/suffix |
| STA-12 | L1 | 复现官方示例「计时器」（`timer.tsx`） | countdown/countup + format + onChange/onFinish |
| STA-13 | L1 | 复现官方示例「自定义语义结构的样式和类」（`style-class.tsx`） | 浅 styles/classNames |
| STA-14 | P1 | 复现 `_semantic.tsx` | 文档预览；本阶段不做 |
| STA-15 | L2 | 读取 §6.2 关键尺寸/间距 | title 14 / content 24 / gap 4（±0.5） |
| STA-16 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| STA-17 | L2 | disabled 外观（适用者） | **N/A**（Statistic 无 disabled） |
| STA-18 | L1 | 键盘/焦点主路径（适用者） | **N/A**（展示控件；子按钮自管焦点） |
| STA-19 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| STA-20 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| STA-21 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |

### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约。

```text
NewStatistic() *Statistic
NewStatisticTimer(type countdown|countup) *Statistic   // Timer 入口；等价 SetTimerType

// value
SetValue(v any)          // string | number；Timer 为 Unix ms
Value() any
DisplayText() string     // 当前格式化结果（loading 时仍可算）

// 展示
SetTitle / SetTitleNode
SetPrefix / SetPrefixNode / SetSuffix / SetSuffixNode
SetPrecision(n int)      // 启用精度；ClearPrecision 取消
SetDecimalSeparator / SetGroupSeparator
SetFormatter(fn func(any) string)
SetLoading(bool)
SetFormat(string)        // Timer 模板，默认 HH:mm:ss
SetTimerType(...)        // none | countdown | countup

// 回调（Timer）
SetOnChange(func(diffMs float64))
SetOnFinish(func())

// 语义 / 皮
SetStyle / SetContentStyle / SetValueStyle / SetTitleStyle / …
SetClassNames(StatisticClassNames)
SetTheme / SetFace / SetAriaLabel

// Ticker
AttachTicker(*core.Tree) // loading 或 Timer 时激活
Tick(dt) bool            // core.Ticker

// 挂树
Node() / ChromeNode() core.Node
TitleNodeHost / ContentNodeHost / ValueNodeHost / PrefixHost / SuffixHost
IsLoading() / HasTitle() / Finished() …
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| value | `0` |
| loading | false |
| decimalSeparator | `.` |
| groupSeparator | `,` |
| format（Timer） | `HH:mm:ss` |
| TimerType | none（`NewStatistic`）；Timer 构造器写入 type |
| 其余 | 对齐 antd 6.5 §3 |

### 6.11 结构与绘制分层（实现提示）

```text
statisticHost / Decorated root   // OnMount 绑 Ticker（loading|Timer）
  └─ Column
       header?  (paddingBottom=marginXXS)
         title
       content  OR  Skeleton(loading)
         Row CrossCenter: prefix | value | suffix
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` 只读 Default/字段/Token；Root 指针尽量稳定（ClearChildren）。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- loading / Timer 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Statistic 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/statistic.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Statistic 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
