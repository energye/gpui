# Rate 评分
> 来源：[Ant Design 6.5.x Rate](https://ant.design/components/rate)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据录入（Data Entry）  
> 说明：用于对事物进行评分操作。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

用于对事物进行评分操作。

**Rate** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 尺寸 | 不同 size 档位的高宽/字号/内边距 |
| 半星 | 复现「半星」视觉与布局 |
| 文案展现 | 复现「文案展现」视觉与布局 |
| 只读 | 复现「只读」视觉与布局 |
| 清除 | 复现「清除」视觉与布局 |
| 其他字符 | 复现「其他字符」视觉与布局 |
| 自定义字符 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `allowClear`

- **说明**：是否允许再次点击后清除
- **类型**：boolean
- **默认值**：true

#### `count`

- **说明**：star 总数
- **类型**：number
- **默认值**：5

#### `disabled`

- **说明**：只读，无法进行交互
- **类型**：boolean
- **默认值**：false

#### `keyboard`

- **说明**：支持使用键盘操作
- **类型**：boolean
- **默认值**：true
- **版本**：5.18.0

#### `size`

- **说明**：星星尺寸（antd `SizeType`；官方文档写 `medium`，`SizeContext` 同时接受 `middle`，同档；kit 侧统一用 `middle`，见 §6.3）
- **类型**：'small' | 'medium' | 'large'（kit：'small' | 'middle' | 'large'）
- **默认值**：'medium'（kit：'middle'，同值 starSize 20）
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `small` | starSize **15**（controlHeightSM×0.625） |
  | `medium`/`middle` | starSize **20**（默认） |
  | `large` | starSize **25**（controlHeightLG×0.625） |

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

- 至少区分根容器、内容区、装饰/图标区；浮层再分 popup/mask。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

- 对评价进行展示。
- 对事物进行快速的评级操作。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **尺寸**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **半星**（`half.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **文案展现**（`text.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **只读**（`disabled.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **清除**（`clear.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **其他字符**（`character.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **自定义字符**（`character-function.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `value` | 受控值 | 当前数，受控值 |
| `defaultValue` | 非受控默认值 | 默认值 |
| `onChange` | 值变化 | 选择时的回调 |
| `disabled` | 禁用 | 只读，无法进行交互 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 尺寸 | `size.tsx` | 否 |
| 半星 | `half.tsx` | 否 |
| 文案展现 | `text.tsx` | 否 |
| 只读 | `disabled.tsx` | 否 |
| 清除 | `clear.tsx` | 否 |
| 其他字符 | `character.tsx` | 否 |
| 自定义字符 | `character-function.tsx` | 否 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法

| 名称    | 描述     |
| ------- | -------- |
| blur()  | 移除焦点 |
| focus() | 获取焦点 |

### 2.7 组合关系

- **依赖等级 L2**：表单件（无浮层）；星行字符绘制（P0 字符串，图标管线 P1）；无组内前置依赖。
- **Form**：数值 `value`（半星 x.5）直绑。
- **ConfigProvider**：size（small/middle/large 星档）全局默认。
- **Tooltip**：`tooltips` string 形态就地悬停文案（完整 TooltipProps P1）。
- **文件归属**：`ui/kit/rate/`（星行 + 半星 clip + 键盘步进）。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 属性 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| allowClear | 是否允许再次点击后清除 | boolean | true |  | × |
| allowHalf | 是否允许半选 | boolean | false |  | × |
| character | 自定义字符 | ReactNode \| (RateProps) => ReactNode | &lt;StarFilled /> | function(): 4.4.0 | × |
| count | star 总数 | number | 5 |  | × |
| defaultValue | 默认值 | number | 0 |  | × |
| disabled | 只读，无法进行交互 | boolean | false |  | × |
| keyboard | 支持使用键盘操作 | boolean | true | 5.18.0 | × |
| size | 星星尺寸 | 'small' \| 'medium' \| 'large' | 'medium' |  | × |
| tooltips | 自定义每项的提示信息 | [TooltipProps](/components/tooltip-cn#api)[] \| string\[] | - |  | × |
| value | 当前数，受控值 | number | - |  | × |
| onBlur | 失去焦点时的回调 | function() | - |  | × |
| onChange | 选择时的回调 | function(value: number) | - |  | × |
| onFocus | 获取焦点时的回调 | function() | - |  | × |
| onHoverChange | 鼠标经过时数值变化的回调 | function(value: number) | - |  | × |
| onKeyDown | 按键回调 | function(event) | - |  | × |
## 方法

| 名称    | 描述     |
| ------- | -------- |
| blur()  | 移除焦点 |
| focus() | 获取焦点 |

### 导入方式

```js
import { Rate } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `allowClear` | 是否允许再次点击后清除 | boolean | true | — |
| `allowHalf` | 是否允许半选 | boolean | false | — |
| `character` | 自定义字符 | ReactNode \| (RateProps) => ReactNode | &lt;StarFilled /> | function(): 4.4.0 |
| `count` | star 总数 | number | 5 | — |
| `defaultValue` | 默认值 | number | 0 | — |
| `disabled` | 只读，无法进行交互 | boolean | false | — |
| `keyboard` | 支持使用键盘操作 | boolean | true | 5.18.0 |
| `size` | 星星尺寸（官方写 `medium`，kit 用 `middle`，同档） | 'small' \| 'medium' \| 'large' | 'medium' | — |
| `tooltips` | 自定义每项的提示信息 | [TooltipProps](/components/tooltip-cn#api)[] \| string\[] | - | — |
| `value` | 当前数，受控值 | number | - | — |
| `onBlur` | 失去焦点时的回调 | function() | - | — |
| `onChange` | 选择时的回调 | function(value: number) | - | — |
| `onFocus` | 获取焦点时的回调 | function() | - | — |
| `onHoverChange` | 鼠标经过时数值变化的回调 | function(value: number) | - | — |
| `onKeyDown` | 按键回调 | function(event) | - | — |
| `blur()` | 移除焦点 | — | — | — |
| `focus()` | 获取焦点 | — | — | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Rate** 的验收清单：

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
11. **示例矩阵**：§6.8 P0 8 例全量（基本、尺寸、半星、文案展现、只读、清除、其他字符、自定义字符），Notes 显式列出 P1（图标字符/完整 TooltipProps/hover 缩放像素级）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/rate
- 中文文档：https://ant.design/components/rate-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/rate
- 驱动 gpui kit：`rate`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Rate** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/rate/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Rate）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 点击/切换、禁用、键盘激活、受控值正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Rate）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：用于对事物进行评分操作。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

数值来自 antd `components/rate/style` `prepareComponentToken`（`starSize = controlHeight * 0.625`，星间距 `marginXS`）。

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 默认 count | **5** | API |
| 星星尺寸 middle | **20** | `starSize` = `controlHeight`×0.625（32×0.625） |
| 星星尺寸 small | **15** | `starSizeSM` = `controlHeightSM`×0.625（24×0.625） |
| 星星尺寸 large | **25** | `starSizeLG` = `controlHeightLG`×0.625（40×0.625） |
| 星间距（marginInlineEnd） | **8** | antd `marginXS`（kit 回落 `DefaultRateStarGap`；勿与本库 `TokenMarginXS=4` 混用） |
| 字号 middle（字符） | **= starSize** | 字符字号跟星尺寸 |
| 圆角 | **6** | `borderRadius`（focus ring 等） |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |
| 悬停缩放 | scale(1.1) | `starHoverScale`（P0 可瞬时/近似） |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 星星填充色 | `starColor` = antd **yellow6** ≈ `#FADB14` | kit：`DefaultRateStarColor`；`Style.Text` 可覆盖 |
| 星星空底 | `starBg` = `colorFillContent` ≈ `colorFillSecondary` | kit：`TokenColorFillSecondary` |
| 主色 / hover / active | `colorPrimary` + 变体 | 非 Rate 主填充；强调/其它控件 |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | status 与反馈 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | 文案展现旁路文字 |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer` | |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 降对比；无 hover 高亮 |
| 浮层阴影 / 遮罩 | `boxShadowSecondary` / `colorBgMask` | Tooltip 适用者 |

禁止硬编码品牌色作为唯一默认皮（`#FADB14` 仅作 antd yellow6 回落常量，须可被 Theme/Style 覆盖）。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据录入**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `allowClear` | 是否允许再次点击后清除 | boolean | true |
| `allowHalf` | 是否允许半选 | boolean | false |
| `character` | 自定义字符 | ReactNode \ | (RateProps) => ReactNode |
| `count` | star 总数 | number | 5 |
| `defaultValue` | 默认值 | number | 0 |
| `disabled` | 只读，无法进行交互 | boolean | false |
| `keyboard` | 支持使用键盘操作 | boolean | true |
| `size` | 星星尺寸 | `'small'` \| `'middle'` \| `'large'`（官方文档写 `medium`，`SizeType` 两者同档，见 §3） | middle |
| `tooltips` | 自定义每项的提示信息 | `string[]`（完整 TooltipProps 形态 P1） | - |
| `value` | 当前数，受控值 | number（半星为 x.5） | - |
| `onBlur` | 失去焦点时的回调 | function() | - |
| `onChange` | 选择时的回调 | function(value: number) | - |
| `onFocus` | 获取焦点时的回调 | function() | - |
| `onHoverChange` | 鼠标经过时数值变化的回调 | function(value: number) | - |
| `onKeyDown` | 按键回调 | function(event) | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
hover 预览 ──► 临时高亮
click 第 n 星 ──► value=n + onChange
allowHalf ──► 半星区 value=n-0.5（见半星命中几何）
allowClear 再点当前值 ──► 0
disabled ──► 不改
```

半星命中几何（`allowHalf=true` 时）：单星为独立命中盒，盒内左半 `x < w/2` 命中 `n-0.5`，右半命中 `n`；星间距（gap **8**）不命中；绘制时左半 clip 填色、右半空底。键盘方向键按 `0.5` 步进（`keyboard=true`）。

字符回落规则：`string` 优先——`SetCharacter(string)` / `SetCharacterAt(index=>string)` 为 P0；默认回落 `★`。图标节点（`StarFilled` / 任意 ReactNode 图标）判 P1，本期写死字符绘制，不接图标管线。

\*默认 count=5。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| RAT-S1 | 点第 3 星 | value=3 |
| RAT-S2 | allowHalf 点半区 | x.5 |
| RAT-S3 | allowClear 再点 | 0 |
| RAT-S4 | disabled | 不改 |
| RAT-S5 | count=10 | 10 星 |
| RAT-S6 | 键盘（适用） | 可调 |
| RAT-S7 | tooltips | 悬停文案 |
| RAT-S8 | 受控 value | 外部优先 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 / 项 | 规则 |
| --- | --- |
| 空星 | `starBg`（`colorFillContent` 系）字符底 |
| 满星 | `starColor`（antd yellow6 ≈ `#FADB14`，回落常量，须可被 Theme/Style 覆盖） |
| 半星 | 同盒左半 clip 填 `starColor`、右半 `starBg`（命中几何见 §6.4） |
| hover 预览 | 悬停及之前星瞬时高亮（`starHoverScale` scale(1.1) 像素级 P1） |
| focus | **可见** focus ring；`keyboard=true` 时方向键 0.5 步进 |
| disabled | 降对比；无 hover 预览；不可点 |
| 尺寸 | small/middle/large → 星 15/20/25，星间距 8（`marginXS`，勿与本库 `TokenMarginXS=4` 混用） |
| 自定义字符 | P0 字符串（`Character` / `CharacterAt`，默认 `★`）；图标节点 P1 |


**动效：** hover 缩放 P1；P0 瞬时高亮即可，尊重 reduced-motion。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | button / checkbox / switch / radio 等与语义一致 |
| 名称 | 可交互必有名；仅图标必须 AriaLabel |
| 焦点 | Tab 可达；ring 可见 |
| 键盘 | Space/Enter 或方向键按角色 |
| 禁用 | 不可激活；读屏可感知（平台支持时） |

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
| `value` / `defaultValue` / 受控 | float64；半星 x.5；Controlled 时 click 只派发 onChange |
| `onChange` | 选择时回调（含 allowClear→0） |
| `onHoverChange` | 悬停预览数值变化（离开时 0） |
| `disabled` | 只读，不改值、无 hover 预览 |
| `size` | small \| middle \| large → starSize 15/20/25 |
| `count` | star 总数，默认 5 |
| `allowClear` | 默认 true；再点当前值 → 0 |
| `allowHalf` | 半星命中与绘制 |
| `character` / `character(index)` | 自定义字符或按 index 渲染（字符串；图标节点 P1） |
| `tooltips` | 每星悬停文案（string[]；完整 TooltipProps P1） |
| `keyboard` | 默认 true；方向键调值 |
| 官方主路径示例 | 基本、尺寸、半星、文案展现、只读、清除、其他字符、自定义字符 |
| 度量 §6.2 | Token / Default 断言 |
| a11y §6.6 | role + 焦点 ring + 键盘 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| `character` 为复杂 ReactNode / 图标节点 | P1 必做（P0 仅 string / index→string） |
| `tooltips` 完整 TooltipProps（placement 等） | P1 必做（string[] 与完整 TooltipProps 全接） |
| 悬停 scale(1.1) 像素级 | P1 必做（P0 可用瞬时高亮） |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| ConfigProvider 全局默认 | P1 必做 |
| debug 示例 | 不验收（仅参考） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestRate_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Rate 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| RAT-01 | L1 | NewRate 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| RAT-02 | L1 | 点第 3 星 | value=3 |
| RAT-03 | L1 | allowHalf 点半区 | x.5 |
| RAT-04 | L1 | allowClear 再点 | 0 |
| RAT-05 | L1 | disabled | 不改 |
| RAT-06 | L1 | count=10 | 10 星 |
| RAT-07 | L1 | 聚焦后按右/左方向键（`keyboard` 默认 true） | 右键 value+1（`allowHalf` 时 +0.5）；`keyboard=false` 时方向键不消费 |
| RAT-08 | L1 | `tooltips=[t1..t5]` 时 hover 第 3 星 | 悬停文案为 `t3`，移出消失；`onHoverChange` 依次收到 3 与 0 |
| RAT-09 | L1 | 受控 value | 外部优先 |
| RAT-10 | L1 | 复现官方示例「基本」（`basic.tsx`） | 点第 3 星 value=3 + `onChange(3)`；hover 第 5 星时 5 星瞬时高亮，移出恢复 |
| RAT-11 | L1 | 复现官方示例「尺寸」（`size.tsx`：large/默认/small 三排） | 三排星直径实测 25/20/15（±0.5），星间距均为 8 |
| RAT-12 | L1 | 复现官方示例「半星」（`half.tsx`：`allowHalf` 初值 2.5） | 初值左 2 满 + 第 3 星左半填；点第 4 星左半 → 3.5 |
| RAT-13 | L1 | 复现官方示例「文案展现」（`text.tsx`：`tooltips` 5 段 + 右侧文案，初值 3） | hover 第 5 星右侧文案变 `wonderful`；点选后文案锁定该值（`tooltips` 混入 TooltipProps 对象形态按 string 取 title，P1 全形态 P1必做） |
| RAT-14 | L1 | 复现官方示例「只读」（`disabled.tsx`） | 点星 value 不变、无 `onChange`、无 hover 预览 |
| RAT-15 | L1 | 复现官方示例「清除」（`clear.tsx`：`allowClear` 真/假各一排，初值 3） | 真排再点第 3 星 → 0；假排再点保持 3 |
| RAT-16 | L1 | 复现官方示例「其他字符」（`character.tsx`：`HeartOutlined`/`A`/`好` 三排 + `allowHalf`） | 三排字符分别为图标占位（P1 图标管线 P1必做，P0 按字符串 `A`/`好` 绘制）/`A`/`好`；半星命中仍按左/右半 |
| RAT-17 | L1 | 复现官方示例「自定义字符」（`character-function.tsx`：`character=({index})=>index+1` 初值 2 + 表情图标排） | 数字排 5 星依次绘 `1..5`；点第 4 星 value=4；图标排 P1 |
| RAT-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| RAT-19 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| RAT-20 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| RAT-21 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| RAT-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| RAT-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| RAT-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
NewRate() *Rate

// 值（float64，半星 x.5）
SetValue(v) / Value()          // 写入当前值；不派发 OnChange
SetDefaultValue(v)             // 非受控初始
SetControlled(bool)
// 配置（§6.3 / §3 P0）
SetCount(n)                    // 默认 5
SetAllowClear(bool)            // 默认 true
SetAllowHalf(bool)             // 默认 false
SetSize(RateSize)              // RateSmall|RateMiddle|RateLarge
SetCharacter(string)           // 默认 "★"
SetCharacterAt(func(index int) string)  // 0-based；优先于 Character
SetTooltips([]string)
SetKeyboard(bool)              // 默认 true
SetDisabled(bool)
// 回调
SetOnChange(func(float64))
SetOnHoverChange(func(float64))
SetOnFocus / SetOnBlur / SetOnKeyDown
// 主题 / a11y / 挂树
SetTheme(*Theme)；Style 可选覆盖（Style.Text → starColor）
SetAriaLabel / SetFace
Node() core.Node               // Root 身份稳定
HandleKey(*KeyEvent) bool      // 方向键（keyboard=true）
StarNodes() []core.Node        // 测试/几何
StarSize() float64             // 当前档 starSize
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Value | 0 |
| Count | 5 |
| AllowClear | true |
| AllowHalf | false |
| Disabled | false |
| Keyboard | true |
| Size | middle（starSize **20**） |
| Character | `"★"` |
| 受控值 | 未 SetControlled 时本地提交；Controlled 时 click 只 OnChange |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Flex Row (Root, role=radiogroup, gap=starGap)
  └─ rateStar × count   (role=radio, focusable)
       └─ paint ★ / character（full | half-clip | empty）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 半星：同盒左半命中 `n-0.5`、右半命中 `n`（gap 不命中）；绘制左半 clip 填色，右半空底。  
- 字符：`string`（`Character` / `CharacterAt`）与图标节点全接，默认 `★`；不许写死不接。  
- `rebuild()` 只在 count/size/character/tooltips 结构变化时重建星节点；`SetValue`/hover 只 `applyChrome`。  
- 命中区域与布局盒一致（`hit == layout == paint`）；Root 身份跨 `SetValue` 稳定。  
- Rate 无 loading API；无需 Ticker（P0）。  
- 动画（hover scale）P1；P0 瞬时高亮即可。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Rate 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/rate.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Rate 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
