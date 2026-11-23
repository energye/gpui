# Grid 栅格
> 来源：[Ant Design 6.5.x Grid](https://ant.design/components/grid)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：布局（Layout）  
> 说明：24 栅格系统。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/grid_{props,widget}.go` 已闭环（GridRow/GridCol 24 栏 + 响应式数字断点）；真窗 `examples/kit/grid/`（4 官方 demo + API 表 17 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..003（push/pull/响应式对象/classNames）。

## 1. 控件外观
### 1.1 基础形态

24 栅格系统。

**Grid** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基础栅格 | 复现「基础栅格」视觉与布局 |
| 区块间隔 | 复现「区块间隔」视觉与布局 |
| 左右偏移 | 复现「左右偏移」视觉与布局 |
| 栅格排序 | 复现「栅格排序」视觉与布局 |
| 排版 | 复现「排版」视觉与布局 |
| 对齐 | 复现「对齐」视觉与布局 |
| 排序 | 复现「排序」视觉与布局 |
| Flex 填充 | 复现「Flex 填充」视觉与布局 |
| 响应式布局 | 断点响应式 |
| Flex 响应式布局 | 断点响应式 |
| 其他属性的响应式 | 断点响应式 |
| 栅格配置器 | 复现「栅格配置器」视觉与布局 |
| useBreakpoint Hook | 复现「useBreakpoint Hook」视觉与布局 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `align`

- **说明**：垂直对齐方式
- **类型**：`top` | `middle` | `bottom` | `stretch` | `{[key in 'xs' | 'sm' | 'md' | 'lg' | 'xl' | 'xxl' | 'xxxl']: 'top' | 'middle' | 'bottom' | 'stretch'}`
- **默认值**：`top`
- **版本**：object: 4.24.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `middle` | 中尺寸 |
  | `bottom` | 下方 |
  | `stretch` | 官方取值 `stretch` |
  | `{[key in 'xs` | 官方取值 `{[key in 'xs` |
  | `sm` | 官方取值 `sm` |
  | `md` | 官方取值 `md` |
  | `lg` | 官方取值 `lg` |
  | `xl` | 官方取值 `xl` |
  | `xxl` | 官方取值 `xxl` |
  | `xxxl']: 'top` | 官方取值 `xxxl']: 'top` |
  | `stretch'}` | 官方取值 `stretch'}` |

#### `gutter`

- **说明**：栅格间隔，可以写成[字符串CSS单位](https://developer.mozilla.org/zh-CN/docs/Web/CSS/CSS_Values_and_Units)或支持响应式的对象写法来设置水平间隔 { xs: 8, sm: 16, md: 24}。或者使用数组形式同时设置 `[水平间距, 垂直间距]`
- **类型**：number | string | object | array
- **默认值**：0
- **版本**：string: 5.28.0

#### `justify`

- **说明**：水平排列方式
- **类型**：`start` | `end` | `center` | `space-around` | `space-between` | `space-evenly` | `{[key in 'xs' | 'sm' | 'md' | 'lg' | 'xl' | 'xxl' | 'xxxl']: 'start' | 'end' | 'center' | 'space-around' | 'space-between' | 'space-evenly'}`
- **默认值**：`start`
- **版本**：object: 4.24.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |
  | `center` | 居中 |
  | `space-around` | 官方取值 `space-around` |
  | `space-between` | 官方取值 `space-between` |
  | `space-evenly` | 官方取值 `space-evenly` |
  | `{[key in 'xs` | 官方取值 `{[key in 'xs` |
  | `sm` | 官方取值 `sm` |
  | `md` | 官方取值 `md` |
  | `lg` | 官方取值 `lg` |
  | `xl` | 官方取值 `xl` |
  | `xxl` | 官方取值 `xxl` |
  | `xxxl']: 'start` | 官方取值 `xxxl']: 'start` |
  | `space-evenly'}` | 官方取值 `space-evenly'}` |

#### `wrap`

- **说明**：是否自动换行
- **类型**：boolean
- **默认值**：true
- **版本**：4.8.0

#### `flex`

- **说明**：flex 布局属性。数字类型对应 'flex: n n auto'；字符串类型直接透传（例如纯数字字符串 'n' 对应 'flex: n 1 0'）
- **类型**：string | number
- **默认值**：-

#### `offset`

- **说明**：栅格左侧的间隔格数，间隔内不可以有栅格
- **类型**：number
- **默认值**：0

#### `span`

- **说明**：栅格占位格数，为 0 时相当于 `display: none`
- **类型**：number
- **默认值**：-

#### `order` / `push` / `pull`

- **说明**：`order` 为栅格顺序（`order` 越小越靠前）；`push` 为向右推移格数，`pull` 为向左推移格数（相对定位偏移，不占列宽，源码 `col.tsx` `col-push/pull`）
- **类型**：number
- **默认值**：0

#### 响应式对象写法（`xs`…`xxxl`）

- **说明**：断点可为数字（=该断点 `span`）或对象（含 `span/order/offset/push/pull/flex` 全字段，如 `{span:12, offset:2}`）；命中规则为从大到小取首个匹配断点（`responsiveArray xxxl→xs`，源码 `col.tsx` + `row.tsx`）；`Row align/justify` 同理支持 `{xs…xxxl: 值}` 对象写法，`gutter` 支持 `{xs:8, sm:16, md:24}` 与 `[水平, 垂直]` 数组
- **类型**：number | `{span?, order?, offset?, push?, pull?, flex?}`
- **默认值**：-（未命中时回落显式 `span/order/…`）

### 1.4 交互视觉状态（实现检查表）

不适用——Grid 为纯布局（Row+Col），无 hover / focus / disabled / loading 态，只验列宽/偏移/断点几何（见 §6.4）。

### 1.5 语义化 DOM 与主题

- 仅 Row 容器 + Col 列 + 子项；无装饰区、无浮层。

- 间隙与断点走 §6.2 度量；无颜色/动效 Token。
---
## 2. 功能
### 2.1 使用场景

实现与 antd **Grid** 对等的业务能力。

### 2.2 核心功能（按官方示例拆解）

1. **基础栅格**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **区块间隔**（`gutter.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **左右偏移**（`offset.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **栅格排序**（`sort.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **排版**（`flex.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **对齐**（`flex-align.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **排序**（`flex-order.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **Flex 填充**（`flex-stretch.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **响应式布局**（`responsive.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **Flex 响应式布局**（`responsive-flex.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **其他属性的响应式**（`responsive-more.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **栅格配置器**（`playground.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **useBreakpoint Hook**（`useBreakpoint.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基础栅格 | `basic.tsx` | 否 |
| 区块间隔 | `gutter.tsx` | 否 |
| 左右偏移 | `offset.tsx` | 否 |
| 栅格排序 | `sort.tsx` | 否 |
| 排版 | `flex.tsx` | 否 |
| 对齐 | `flex-align.tsx` | 否 |
| 排序 | `flex-order.tsx` | 否 |
| Flex 填充 | `flex-stretch.tsx` | 否 |
| 响应式布局 | `responsive.tsx` | 否 |
| Flex 响应式布局 | `responsive-flex.tsx` | 否 |
| 其他属性的响应式 | `responsive-more.tsx` | 否 |
| 栅格配置器 | `playground.tsx` | 否 |
| useBreakpoint Hook | `useBreakpoint.tsx` | 否 |

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；Row/Col 纯布局，不依赖组内其他 10 件，可先行实现。
- **等谁**：无；断点语义与 Layout 共用（不同文件，各自实现并行安全）。
- **文件归属**：`ui/kit/grid/`（只改自己文件，并行安全；`NewGrid` 为 `NewRow` 别名）。
- **ConfigProvider**：主题（间隙 Token）、默认 props。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

Ant Design 的布局组件若不能满足你的需求，你也可以直接使用社区的优秀布局组件：

- [react-flexbox-grid](https://roylee0704.github.io/react-flexbox-grid/)
- [react-blocks](https://github.com/whoisandy/react-blocks/)

### Row

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| align | 垂直对齐方式 | `top` \| `middle` \| `bottom` \| `stretch` \| `{[key in 'xs' \| 'sm' \| 'md' \| 'lg' \| 'xl' \| 'xxl' \| 'xxxl']: 'top' \| 'middle' \| 'bottom' \| 'stretch'}` | `top` | object: 4.24.0 | × |
| gutter | 栅格间隔，可以写成[字符串CSS单位](https://developer.mozilla.org/zh-CN/docs/Web/CSS/CSS_Values_and_Units)或支持响应式的对象写法来设置水平间隔 { xs: 8, sm: 16, md: 24}。或者使用数组形式同时设置 `[水平间距, 垂直间距]` | number \| string \| object \| array | 0 | string: 5.28.0 | × |
| justify | 水平排列方式 | `start` \| `end` \| `center` \| `space-around` \| `space-between` \| `space-evenly` \| `{[key in 'xs' \| 'sm' \| 'md' \| 'lg' \| 'xl' \| 'xxl' \| 'xxxl']: 'start' \| 'end' \| 'center' \| 'space-around' \| 'space-between' \| 'space-evenly'}` | `start` | object: 4.24.0 | × |
| wrap | 是否自动换行 | boolean | true | 4.8.0 | × |

### Col

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| flex | flex 布局属性。数字类型对应 'flex: n n auto'；字符串类型直接透传（例如纯数字字符串 'n' 对应 'flex: n 1 0'） | string \| number | - | offset | 栅格左侧的间隔格数，间隔内不可以有栅格 | number | 0 | order | 栅格顺序 | number | 0 | pull | 栅格向左移动格数 | number | 0 | push | 栅格向右移动格数 | number | 0 | span | 栅格占位格数，为 0 时相当于 `display: none` | number | - | xs | `窗口宽度 < 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | sm | `窗口宽度 ≥ 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | md | `窗口宽度 ≥ 768px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | lg | `窗口宽度 ≥ 992px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | xl | `窗口宽度 ≥ 1200px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | xxl | `窗口宽度 ≥ 1600px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | xxxl | `窗口宽度 ≥ 1920px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | 6.3.0 | × |

您可以使用 [主题定制](/docs/react/customize-theme-cn) 修改 `screen[XS|SM|MD|LG|XL|XXL|XXXL]` 来修改断点值（自 5.1.0 起，[codesandbox demo](https://codesandbox.io/s/antd-reproduction-template-forked-dlq3r9?file=/index.js)）。

响应式栅格的断点扩展自 [BootStrap 4 的规则](https://getbootstrap.com/docs/4.0/layout/overview/#responsive-breakpoints)（不包含链接里 `occasionally` 的部分)。

### 导入方式

```js
import { Grid } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `align` | 垂直对齐方式 | `top` \| `middle` \| `bottom` \| `stretch` \| `{[key in 'xs' \| 'sm' \| 'md' \| 'lg' \| 'xl' \| 'xxl' \| 'xxxl']: 'top' \| 'middle' \| 'bottom' \| 'stretch'}` | `top` | object: 4.24.0 |
| `gutter` | 栅格间隔，可以写成[字符串CSS单位](https://developer.mozilla.org/zh-CN/docs/Web/CSS/CSS_Values_and_Units)或支持响应式的对象写法来设置水平间隔 { xs: 8, sm: 16, md: 24}。或者使用数组形式同时设置 `[水平间距, 垂直间距]` | number \| string \| object \| array | 0 | string: 5.28.0 |
| `justify` | 水平排列方式 | `start` \| `end` \| `center` \| `space-around` \| `space-between` \| `space-evenly` \| `{[key in 'xs' \| 'sm' \| 'md' \| 'lg' \| 'xl' \| 'xxl' \| 'xxxl']: 'start' \| 'end' \| 'center' \| 'space-around' \| 'space-between' \| 'space-evenly'}` | `start` | object: 4.24.0 |
| `wrap` | 是否自动换行 | boolean | true | 4.8.0 |
| `flex` | flex 布局属性。数字类型对应 'flex: n n auto'；字符串类型直接透传（例如纯数字字符串 'n' 对应 'flex: n 1 0'） | string \| number | - | — |
| `offset` | 栅格左侧的间隔格数，间隔内不可以有栅格 | number | 0 | — |
| `order` | 栅格顺序 | number | 0 | — |
| `pull` | 栅格向左移动格数 | number | 0 | — |
| `push` | 栅格向右移动格数 | number | 0 | — |
| `span` | 栅格占位格数，为 0 时相当于 `display: none` | number | - | — |
| `xs` | `窗口宽度 < 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `sm` | `窗口宽度 ≥ 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `md` | `窗口宽度 ≥ 768px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `lg` | `窗口宽度 ≥ 992px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `xl` | `窗口宽度 ≥ 1200px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `xxl` | `窗口宽度 ≥ 1600px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | — |
| `xxxl` | `窗口宽度 ≥ 1920px` 响应式栅格，可为栅格数或一个包含其他属性的对象 | number \| object | - | 6.3.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Grid** 的验收清单：

1. **配置面**：Row（align/gutter/justify/wrap）+ Col（span/offset/order/push/pull/flex）+ 断点 span 切换（§6.3）。
2. **几何**：列宽=span/24×容器宽，gutter 半垫，断点 576/768/992/1200/1600/1920（§6.2，±0.5px）。
3. **无障碍**：容器可选 AriaLabel，无强制 role（§6.6）。
4. **示例矩阵**：P0 按 §6.8（8 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/grid
- 中文文档：https://ant.design/components/grid-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/grid
- 驱动 gpui kit：`grid`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Grid** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/grid/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Grid）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 布局参数驱动子项几何正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Grid）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：24 栅格系统。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 栅格列数 | **24** | `gridColumns`（列宽 `span/24×100%`） |
| 水平 gutter 推导 | Row `marginInline=-gutterH/2` + Col `paddingInline=+gutterH/2` | 源码 `row.tsx`/`col.tsx` + `useGutter`；数字=px，字符串透传 `calc` |
| 垂直 gutter 推导 | Row `rowGap=gutterV`（`[h,v]` 数组第二项） | 同上；未设=0 |
| gutter 响应式对象 | `{xs:8, sm:16, md:24}` 按当前屏取首个匹配断点 | `useGutter` 从大到小（`xxxl→xs`）匹配 |
| 断点 | `xs<576` · `sm≥576` · `md≥768` · `lg≥992` · `xl≥1200` · `xxl≥1600` · `xxxl≥1920` | `responsiveObserver`（`screen[XS…]` 可定制，P1） |
| Col 响应式命中 | 当前断点对象 > 显式 `span/order/offset/push/pull` > 零值 | 源码 `col.tsx` `responsiveArrayReversed` |

#### 6.2.2 颜色 Token（语义）

Grid 为纯布局，无自有颜色：子项底色/边框走子控件自身 Token；禁止为 Grid 硬编码品牌色。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**布局**。  
antd **Grid** 由 **Row + Col** 组成（24 列）；kit 公开 `NewRow` / `NewCol`（`NewGrid` ≡ `NewRow` 入口别名）。

#### Row

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `align` | 垂直对齐 | `top` \| `middle` \| `bottom` \| `stretch` | `top` |
| `gutter` | 栅格间隔；数字=水平；`[h,v]`=水平+垂直（P0）；响应式 object / CSS 字符串 → P1 | number \| [h,v] | 0 |
| `justify` | 水平排列 | `start` \| `end` \| `center` \| `space-around` \| `space-between` \| `space-evenly` | `start` |
| `wrap` | 是否自动换行 | boolean | true |

#### Col

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `span` | 占位格数（/24）；`0` ≡ 隐藏 | number | —（未设则随内容 / flex） |
| `offset` | 左侧间隔格数 | number | 0 |
| `order` | 栅格顺序 | number | 0 |
| `push` | 向右推移格数（相对定位） | number | 0 |
| `pull` | 向左推移格数（相对定位） | number | 0 |
| `flex` | flex 简写：数字 → `n n auto`；`"auto"` / `"none"` / `"100px"` / `"1 1 200px"` | string \| number | — |
| `xs`…`xxxl` | 断点 span 或对象（P0：至少 `span` 数字切换，见 GRD-06） | number \| object | — |

**断点默认值（antd）：** xs&lt;576 · sm≥576 · md≥768 · lg≥992 · xl≥1200 · xxl≥1600 · xxxl≥1920。  
kit 通过 `Row.SetViewportWidth(w)`（或布局约束 MaxWidth）解析响应式，不依赖浏览器 media query。

**配置优先级（Col）：** 当前断点命中的响应式字段 > 显式 `span`/`offset`/… > 零值默认。

### 6.4 交互状态机（L1）

```text
Row + Col span/24
gutter 间距
断点 xs…xxl 改 span
```

\*24 栅格。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| GRD-S1 | span=12+12，容器宽 1200，gutter=0 | 每列宽 600±0.5px |
| GRD-S2 | span=8×3，容器宽 1200 | 每列宽 400±0.5px |
| GRD-S3 | offset=6，容器宽 1200 | 左空 300±0.5px（6/24×1200） |
| GRD-S4 | gutter=16（水平 16） | 相邻列内容间距 16±0.5px（Col 各垫 8） |
| GRD-S5 | 响应 xs=24 / md=12（`SetViewportWidth` 500→800） | 500 时列宽=容器宽±0.5px，800 时列宽=容器宽×50%±0.5px |
| GRD-S6 | wrap=false，列宽和>容器宽 | 列不换行，右列右边缘超出容器右边缘 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 列宽/偏移/断点几何符合 §6.2（±0.5px） |
| hover/active/focus/disabled/loading | **不适用**（纯布局；可交互子项自理） |
| 主题切换 | 间隙随 Theme 更新（无颜色切换） |


**动效：** 无（纯布局；断点切换 P0 瞬时重排）。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 布局容器 | 无强制 role；可选 `AriaLabel` 命名；Grid 无装饰分隔、无浮层 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 栅格度量（§6.2 列数 24/gutter/断点） | **对等** | P0 L2 |
| Row `gutter` 数字/`[h,v]` | **对等** | P0 L1 |
| Col `span`/`offset`/`order`/`push`/`pull`/`flex` | **对等** | P0 L1 |
| 断点 span 切换（`SetViewportWidth`） | **对等** | P0 L1 |
| gutter/align/justify 响应式对象与 CSS 字符串 | P1 必做 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `Row.align` | top / middle / bottom / stretch |
| `Row.gutter` | 数字水平；`[h,v]` 水平+垂直 |
| `Row.justify` | start / end / center / space-around / space-between / space-evenly |
| `Row.wrap` | 默认 true |
| `Col.span` | 24 栅格占位；0 隐藏（基础栅格必备） |
| `Col.offset` | 左空格数 |
| `Col.order` | 排序 |
| `Col.push` / `Col.pull` | 栅格排序示例必备（成对） |
| `Col.flex` | 数字 / auto / none / 定宽 / 三值简写 |
| 断点 span 切换（GRD-06） | `xs`/`md` 等数字 span + `SetViewportWidth`；非完整响应式示例页 |
| 官方主路径示例 | 基础栅格、区块间隔、左右偏移、栅格排序、排版、对齐、排序、Flex 填充 |
| 度量 §6.2 | Token 断言（gridColumns=24 等） |
| a11y §6.6 | 布局容器可选 AriaLabel；无强制 role |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| gutter / align / justify 的响应式 object 与 CSS 字符串 gutter | P1 必做 |
| Col 响应式 object（order/offset/push/pull/flex 全字段） | P1 必做（P0 仅 span 数字） |
| useBreakpoint Hook / 栅格配置器 playground | P1 必做 |
| 官方示例：响应式布局、Flex 响应式、其他属性响应式 | P1 必做 |
| semantic classNames/styles、ConfigProvider 全局 | P1 必做 |
| 动画像素级、官网渲染对齐（指纹对账） | P1 必做 |

**13 例→P0/P1 范围对应表**（§2.4 全量；P0+P1=§6.8 非debug 8+5 例一次做完，官方无 debug 示例）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基础栅格/区块间隔/左右偏移/栅格排序/排版/对齐/排序/Flex 填充 | P0 | 栅格+偏移+排序+对齐主路径，gallery 必备 |
| 响应式布局 | P1 | 响应式整页（断点 span 切换能力 GRD-06 已验） |
| Flex 响应式布局 | P1 | 同上 |
| 其他属性的响应式 | P1 | 响应式 object 全字段 P1必做 |
| 栅格配置器 | P1 | playground 交互页 |
| useBreakpoint Hook | P1 | Hook 整页（能力由 SetViewportWidth 覆盖） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestGrid_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Grid 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| GRD-01 | L1 | NewGrid 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| GRD-02 | L1 | span=12+12，容器宽 1200，gutter=0 | 每列宽 600±0.5px |
| GRD-03 | L1 | span=8×3，容器宽 1200 | 每列宽 400±0.5px |
| GRD-04 | L1 | offset=6，容器宽 1200 | 左空 300±0.5px |
| GRD-05 | L1 | gutter=16 | 相邻列内容间距 16±0.5px |
| GRD-06 | L1 | 响应 xs=24 / md=12（`SetViewportWidth` 500→800） | 500 时列宽=容器宽±0.5px，800 时列宽=容器宽×50%±0.5px |
| GRD-07 | L1 | wrap=false，列宽和>容器宽 | 列不换行，右列右边缘超出容器右边缘 |
| GRD-08 | L1 | 挂 `basic.tsx`（span 12+12，容器 1200，gutter=0） | 每列宽 600±0.5px |
| GRD-09 | L1 | 挂 `gutter.tsx`（gutter=16） | 相邻列内容间距 16±0.5px |
| GRD-10 | L1 | 挂 `offset.tsx`（offset=6，容器 1200） | 左空 300±0.5px |
| GRD-11 | L1 | 挂 `sort.tsx`（push/pull 成对） | 两列视觉顺序交换，列宽不变 |
| GRD-12 | L1 | 挂 `flex.tsx`（justify=center） | 行内列组居中，首列左>容器左 |
| GRD-13 | L1 | 挂 `flex-align.tsx`（align=middle，列高不等） | 矮列交叉轴居中，差≤0.5px |
| GRD-14 | L1 | 挂 `flex-order.tsx`（order 大小） | order 大者排后 |
| GRD-15 | L1 | 挂 `flex-stretch.tsx`（flex 填充列） | 填充列宽=剩余宽±0.5px |
| GRD-16 | L2 | 读取 §6.2 列数/gutter/断点 | gridColumns=24，gutter/断点数字一致（±0.5px） |
| GRD-17 | L2 | 默认皮颜色 | 无自有颜色；无硬编码品牌色 |
| GRD-18 | L2 | disabled 外观 | **不适用**（纯布局无禁用态） |
| GRD-19 | L1 | 键盘/焦点主路径 | **不适用**（容器不聚焦；子项自理） |
| GRD-20 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| GRD-21 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| GRD-22 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（删除 `NewGridCols` / 旧 `*Grid` FR 均分封装）。语义对齐 antd **Row + Col**。

```text
// 入口
NewRow(children ...core.Node) *Row
NewCol(children ...core.Node) *Col
NewGrid(children ...core.Node) *Row   // ≡ NewRow（§6 产品名 / GRD-01）

// Row P0
(*Row) SetAlign(RowAlign)            // top|middle|bottom|stretch
(*Row) SetJustify(RowJustify)        // start|end|center|space-*
(*Row) SetWrap(bool)                 // default true
(*Row) SetGutter(h float64)          // 水平 gutter
(*Row) SetGutterHV(h, v float64)     // [水平, 垂直]
(*Row) SetViewportWidth(w float64)   // 断点解析（0=用布局 MaxWidth）
(*Row) SetTheme(*Theme) / SetAriaLabel(string)
(*Row) Add / SetChildren / ClearChildren / Node() core.Node

// Col P0
(*Col) SetSpan(n int)                // 0=隐藏；负值/未设=非 span 模式
(*Col) SetOffset / SetOrder / SetPush / SetPull(int)
(*Col) SetFlexNumber(n float64) / SetFlexString(s string) / SetFlexAuto()
(*Col) SetXs/Sm/Md/Lg/Xl/Xxl/Xxxl(span int)  // 响应式 span 数字
(*Col) SetChildren / Node() core.Node

// 常量
GridColumns = 24
ScreenSM/MD/LG/XL/XXL/XXXL 断点宽度
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Row.align | top |
| Row.justify | start |
| Row.wrap | true |
| Row.gutter | 0 |
| Col.offset/order/push/pull | 0 |
| Col.span | 未设置（内容宽；或由 flex / 断点决定） |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Row (custom flex-like packer, ExpandMax width)
  └─ Col × N  (span%/flex + offset margin + push/pull shift)
       └─ children…
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 水平 gutter：Col 左右 padding = gutterH/2（对齐 antd margin 负半 + padding 半）；垂直 gutter：行间距 = gutterV。  
- `rebuild()` / `apply()` 只读字段与 Token；`hit == layout == paint`（push/pull 改 Offset，命中随视觉盒）。  
- 布局容器：无 disabled/loading chrome；无强制 focus role。  
- **Demo 区块 chrome（非 Row/Col API）**：antd 站点 CSS（`.dumi` `Markdown.tsx` grid-demo）对示例 Col 施加 `min-height: 30`、非 gutter `padding: 16px 0`、`text-align: center`；gutter 示例内层为 `padding: 8px 0` + 同 min-height。gallery 须对齐该视觉；**文本居中不可通过 Row.align/justify 配置**（二者只排 Col，不排 Col 内文案）。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Grid 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/grid.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Grid 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
