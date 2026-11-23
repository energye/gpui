# Layout 布局
> 来源：[Ant Design 6.5.x Layout](https://ant.design/components/layout)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：布局（Layout）  
> 说明：协助进行页面级整体布局。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/layout_{props,theme,widget}.go` 已闭环（Layout/Header/Sider/Content/Footer，Sider 可折叠）；真窗 `examples/kit/layout/`（4 官方 demo + API 表 15 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..003（响应式 breakpoint/classNames/自定义 trigger）。

## 1. 控件外观
### 1.1 基础形态

协助进行页面级整体布局。

**Layout** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本结构 | 复现「基本结构」视觉与布局 |
| 上中下布局 | 复现「上中下布局」视觉与布局 |
| 顶部-侧边布局 | 复现「顶部-侧边布局」视觉与布局 |
| 顶部-侧边布局-通栏 | 复现「顶部-侧边布局-通栏」视觉与布局 |
| 侧边布局 | 复现「侧边布局」视觉与布局 |
| 自定义触发器 | 自定义渲染/插槽外观 |
| 折叠覆盖布局 | 复现「折叠覆盖布局」视觉与布局 |
| 响应式布局 | 断点响应式 |
| 固定头部 | 固定头/列/侧栏 |
| 固定侧边栏 | 固定头/列/侧栏 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `hasSider`

- **说明**：表示子元素里有 Sider，一般不用指定。可用于服务端渲染时避免样式闪动
- **类型**：boolean
- **默认值**：-

#### `classNames`

- **说明**：用于自定义 Sider 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `collapsed`

- **说明**：当前收起状态
- **类型**：boolean
- **默认值**：-

#### `reverseArrow`

- **说明**：翻转折叠提示箭头的方向，当 Sider 在右边时可以使用
- **类型**：boolean
- **默认值**：false

#### `styles`

- **说明**：用于自定义 Sider 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `theme`

- **说明**：主题颜色
- **类型**：`light` | `dark`
- **默认值**：`dark`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `light` | 浅色主题 |
  | `dark` | 深色主题 |

#### `width`

- **说明**：宽度
- **类型**：number | string
- **默认值**：200

#### `zeroWidthTriggerStyle`

- **说明**：指定当 `collapsedWidth` 为 0 时出现的特殊 trigger 的样式
- **类型**：object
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

实现与 antd **Layout** 对等的业务能力。

### 2.2 核心功能（按官方示例拆解）

1. **基本结构**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **上中下布局**（`top.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **顶部-侧边布局**（`top-side.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **顶部-侧边布局-通栏**（`top-side-2.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **侧边布局**（`side.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义触发器**（`custom-trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **折叠覆盖布局**（`collapsible-overlay.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **响应式布局**（`responsive.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **固定头部**（`fixed.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **固定侧边栏**（`fixed-sider.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本结构 | `basic.tsx` | 否 |
| 上中下布局 | `top.tsx` | 否 |
| 顶部-侧边布局 | `top-side.tsx` | 否 |
| 顶部-侧边布局-通栏 | `top-side-2.tsx` | 否 |
| 侧边布局 | `side.tsx` | 否 |
| 自定义触发器 | `custom-trigger.tsx` | 否 |
| 折叠覆盖布局 | `collapsible-overlay.tsx` | 否 |
| 响应式布局 | `responsive.tsx` | 否 |
| 固定头部 | `fixed.tsx` | 否 |
| 固定侧边栏 | `fixed-sider.tsx` | 否 |
| 自定义触发器 Debug | `custom-trigger-debug.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：**L1 无依赖基础件**；Header/Sider/Content/Footer 纯布局，不依赖组内其他 10 件，可先行实现。
- **等谁**：无；Sider 内菜单/按钮由业务挂子项（不同文件，并行安全）。
- **文件归属**：`ui/kit/layout/`（只改自己文件，并行安全）。
- **ConfigProvider**：主题（壳 Token）、默认 props。

> debug 标记依据：`custom-trigger-debug.tsx` 文件名含 debug；`component-token.tsx` 为 Token 预览内部用例。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

```jsx
<Layout>
  <Header>header</Header>
  <Layout>
    <Sider>left sidebar</Sider>
    <Content>main content</Content>
    <Sider>right sidebar</Sider>
  </Layout>
  <Footer>footer</Footer>
</Layout>
```

### Layout

通用属性参考：[通用属性](/docs/react/common-props)

布局容器。

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| hasSider | 表示子元素里有 Sider，一般不用指定。可用于服务端渲染时避免样式闪动 | boolean | - 
### Layout.Sider

侧边栏。

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| breakpoint | 触发响应式布局的[断点](/components/grid-cn#col) | `xs` \| `sm` \| `md` \| `lg` \| `xl` \| `xxl` \| `xxxl` | - | xxxl: 6.3.0 |
| classNames | 用于自定义 Sider 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - |  |
| collapsed | 当前收起状态 | boolean | - |  |
| collapsedWidth | 收缩宽度，设置为 0 会出现特殊 trigger | number | 80 |  |
| collapsible | 是否可收起 | boolean | false |  |
| defaultCollapsed | 是否默认收起 | boolean | false |  |
| reverseArrow | 翻转折叠提示箭头的方向，当 Sider 在右边时可以使用 | boolean | false |  |
| styles | 用于自定义 Sider 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - |  |
| theme | 主题颜色 | `light` \| `dark` | `dark` |  |
| trigger | 自定义 trigger，设置为 null 时隐藏 trigger | ReactNode | - |  |
| width | 宽度 | number \| string | 200 |  |
| zeroWidthTriggerStyle | 指定当 `collapsedWidth` 为 0 时出现的特殊 trigger 的样式 | object | - |  |
| onBreakpoint | 触发响应式布局[断点](/components/grid-cn#api)时的回调 | (broken) => {} | - |  |
| onCollapse | 展开-收起时的回调函数，有点击 trigger 以及响应式反馈两种方式可以触发 | (collapsed, type) => {} | - |  |
```js
import { Layout } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `hasSider` | 表示子元素里有 Sider，一般不用指定。可用于服务端渲染时避免样式闪动 | boolean | - | — |
| `breakpoint` | 触发响应式布局的[断点](/components/grid-cn#col) | `xs` \| `sm` \| `md` \| `lg` \| `xl` \| `xxl` \| `xxxl` | - | xxxl: 6.3.0 |
| `classNames` | 用于自定义 Sider 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `collapsed` | 当前收起状态 | boolean | - | — |
| `collapsedWidth` | 收缩宽度，设置为 0 会出现特殊 trigger | number | 80 | — |
| `collapsible` | 是否可收起 | boolean | false | — |
| `defaultCollapsed` | 是否默认收起 | boolean | false | — |
| `reverseArrow` | 翻转折叠提示箭头的方向，当 Sider 在右边时可以使用 | boolean | false | — |
| `styles` | 用于自定义 Sider 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `theme` | 主题颜色 | `light` \| `dark` | `dark` | — |
| `trigger` | 自定义 trigger，设置为 null 时隐藏 trigger | ReactNode | - | — |
| `width` | 宽度 | number \| string | 200 | — |
| `zeroWidthTriggerStyle` | 指定当 `collapsedWidth` 为 0 时出现的特殊 trigger 的样式 | object | - | — |
| `onBreakpoint` | 触发响应式布局[断点](/components/grid-cn#api)时的回调 | (broken) => {} | - | — |
| `onCollapse` | 展开-收起时的回调函数，有点击 trigger 以及响应式反馈两种方式可以触发 | (collapsed, type) => {} | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Layout** 的验收清单：

1. **配置面**：四区嵌套 + Sider（width/collapsedWidth/collapsible/受控collapsed/theme/trigger/breakpoint/reverseArrow/覆盖）（§6.3）。
2. **几何**：Header 64、Sider 200/80、trigger 48（§6.2，±0.5px）。
3. **交互**：折叠切换+`onCollapse(collapsed,type)` 1 次；断点自动折叠+`onBreakpoint`（§6.4 LAY-S4/S7）。
4. **无障碍**：trigger 可聚焦可键盘，容器可选名（§6.6）。
5. **示例矩阵**：P0 按 §6.8（8 例）、余下 P1 一次做完；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/layout
- 中文文档：https://ant.design/components/layout-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/layout
- 驱动 gpui kit：`layout`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Layout** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/layout/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Layout）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 布局参数驱动子项几何正确 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Layout）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：协助进行页面级整体布局。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| Layout body 背景 | `colorBgLayout` | Theme |
| Header 高 | **64** | `controlHeight×2` |
| Header 水平 padding | **50** | `controlHeightLG×1.25`（40×1.25） |
| Header 背景（dark 壳） | **#001529** | 组件 Token `headerBg` |
| Footer 垂直 padding | **24** | `controlHeightSM` |
| Footer 水平 padding | **50** | 同 Header inline |
| Footer / body 背景 | `colorBgLayout` | Theme |
| Sider 宽 | **200** | 组件默认 |
| collapsedWidth | **80** | 组件默认 |
| Sider 背景 dark | **#001529** | 组件 Token `siderBg` |
| Sider 背景 light | `colorBgContainer` | Theme |
| trigger 高 | **48** | `controlHeightLG + marginXXS×2`（40+8） |
| trigger 背景 dark | **#002140** | 组件 Token `triggerBg` |
| zero-width trigger | **40×40** | `controlHeightLG` |
| 字号 middle | **14** | `fontSize` |
| 圆角 | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| body 背景 | `bodyBg`（=`colorBgLayout`） | Layout 根底 |
| Header 背景/字色 | `headerBg`（默认 `#001529`）/`headerColor` | 深色壳 |
| Sider 背景 dark/light | `siderBg`（`#001529`）/`lightSiderBg`（=`colorBgContainer`） | `theme` 切换 |
| trigger 背景/字色 | `triggerBg`（`#002140`）/`triggerColor` | 折叠条 |
| Footer 背景 | `footerBg`（=`colorBgLayout`） | |

禁止硬编码品牌色作为唯一默认皮；`#001529`/`#002140` 为 antd 侧栏壳 Token 默认，经组件 Token 可配。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**布局**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `hasSider` | 表示子元素里有 Sider，一般不用指定。可用于服务端渲染时避免样式闪动 | boolean | - |
| `breakpoint` | 触发响应式布局的[断点](/components/grid-cn#col) | `xs` \ | `sm` \ |
| `classNames` | 用于自定义 Sider 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `collapsed` | 当前收起状态 | boolean | - |
| `collapsedWidth` | 收缩宽度，设置为 0 会出现特殊 trigger | number | 80 |
| `collapsible` | 是否可收起 | boolean | false |
| `defaultCollapsed` | 是否默认收起 | boolean | false |
| `reverseArrow` | 翻转折叠提示箭头的方向，当 Sider 在右边时可以使用 | boolean | false |
| `styles` | 用于自定义 Sider 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> |
| `theme` | 主题颜色 | `light` \ | `dark` |
| `trigger` | 自定义 trigger，设置为 null 时隐藏 trigger | ReactNode | - |
| `width` | 宽度 | number \ | string |
| `zeroWidthTriggerStyle` | 指定当 `collapsedWidth` 为 0 时出现的特殊 trigger 的样式 | object | - |
| `onBreakpoint` | 触发响应式布局[断点](/components/grid-cn#api)时的回调 | (broken) => {} | - |
| `onCollapse` | 展开-收起时的回调函数，有点击 trigger 以及响应式反馈两种方式可以触发 | (collapsed, type) => {} | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
Header/Sider/Content/Footer 嵌套
Sider collapsible ──► collapsed 宽变化 + onCollapse
```

\*Header 64；Sider 200/80。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| LAY-S1 | 经典四区（Header+Sider+Content+Footer） | 四区布局盒宽高均>0且互不重叠 |
| LAY-S2 | Header 高默认 | 高 64±0.5px |
| LAY-S3 | Sider 宽默认 | 宽 200±0.5px |
| LAY-S4 | 折叠（collapsible，collapsed=true） | Sider 宽 80±0.5px，`onCollapse(true, click)` 触发 1 次 |
| LAY-S5 | theme=dark | Sider 底色为深色壳 `#001529`（Token `siderBg`） |
| LAY-S6 | 再展开（collapsed=false） | Sider 宽回 200±0.5px |
| LAY-S7 | breakpoint=md + 视口 700 | 视口<768 时自动折叠为 80±0.5px，`onBreakpoint(true)` 触发 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 四区几何符合 §6.2（Header 64±0.5px，Sider 200/80±0.5px） |
| hover/active/focus | 仅 Sider trigger 可交互：悬停底色变化，聚焦 ring 可见 |
| disabled/loading | **不适用**（布局容器无禁用/加载态） |
| 主题切换 | Sider dark/light 底色与 body 背随 Theme 更新 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 布局容器 | 无强制 role；可选 `AriaLabel` 命名；Layout 无装饰分隔 |
| 折叠 trigger | 可聚焦可键盘激活（Enter/Space 切换折叠），Focus ring 可见 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 四区度量（§6.2 Header 64/Sider 200/80/trigger 48） | **对等** | P0 L2 |
| Sider 折叠/trigger/breakpoint/覆盖 | **对等** | P0 L1 |
| 固定头部/固定侧边栏 | P1 必做（缺宿主滚动锁定） | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `Layout` 嵌套 | `Header` / `Sider` / `Content` / `Footer` / 嵌套 `Layout`；默认 column，有 Sider 时 row（`hasSider` 可强制） |
| `Header` 高 | 默认 **64**（`controlHeight×2`） |
| `Sider.width` / `collapsedWidth` | 默认 **200** / **80**；`collapsedWidth=0` 出现 zero-width trigger |
| `Sider.collapsible` + `collapsed` / `defaultCollapsed` | 受控 / 非受控折叠；`onCollapse(collapsed, type)` |
| `Sider.theme` | `dark`（默认）/ `light` 侧栏底色 |
| `Sider.trigger` | 默认箭头 trigger；自定义 Node；`null` 隐藏（自定义触发器示例） |
| `Sider.breakpoint` + 视口 | 断点以下自动折叠 + `onBreakpoint`（`SetViewportWidth` 测） |
| `Sider.reverseArrow` | 右侧 Sider 时翻转箭头 |
| `Sider` 覆盖折叠 | `collapsedWidth=0` + 覆盖位（折叠覆盖布局示例） |
| 官方主路径示例 | 基本结构、上中下布局、顶部-侧边布局、顶部-侧边布局-通栏、侧边布局、自定义触发器、折叠覆盖布局、响应式布局 |
| 度量 §6.2 | Token / Default 断言 |
| a11y §6.6 | 容器可选 AriaLabel；trigger 可点可键盘 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 折叠宽度过渡动画像素级 | P1 必做（P0 瞬时切换） |
| 固定头部 / 固定侧边栏（`fixed.tsx` / `fixed-sider.tsx`） | P1 必做（缺宿主滚动锁定：官方靠 `position: sticky` + 宿主滚动容器实现，kit 暂无宿主滚动锁定能力） |
| 浏览器-only API / ConfigProvider 全局 Layout 默认 | P1 必做 |
| debug 示例 | 不验收（仅参考） |

**12 例→P0/P1 范围对应表**（§2.4 全量；P0+P1=§6.8 非debug 8+2 例一次做完，2 例 debug 不验收（仅参考））：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本结构/上中下/顶部-侧边/通栏/侧边/自定义触发器/折叠覆盖/响应式 | P0 | 四区+折叠+断点主路径，gallery 必备 |
| 固定头部 | P1 | 缺宿主滚动锁定（sticky+滚动容器） |
| 固定侧边栏 | P1 | 同上 |
| custom-trigger-debug/component-token | 不计 | 内部调试/Token 预览 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestLayout_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Layout 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| LAY-01 | L1 | NewLayout 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| LAY-02 | L1 | 经典四区（Header+Sider+Content+Footer） | 四区布局盒宽高均>0且互不重叠 |
| LAY-03 | L1 | Header 高默认 | 高 64±0.5px |
| LAY-04 | L1 | Sider 宽默认 | 宽 200±0.5px |
| LAY-05 | L1 | 折叠（collapsed=true） | Sider 宽 80±0.5px，`onCollapse(true, click)` 触发 1 次 |
| LAY-06 | L1 | theme=dark | Sider 底色为深色壳 `#001529` |
| LAY-07 | L1 | 再展开（collapsed=false） | Sider 宽回 200±0.5px |
| LAY-08 | L1 | breakpoint=md + 视口 700 | 视口<768 时自动折叠为 80±0.5px |
| LAY-09 | L1 | 挂 `basic.tsx`（Header+Content+Footer） | Header 高 64±0.5px，三区纵向无重叠 |
| LAY-10 | L1 | 挂 `top.tsx`（上中下） | 同上，Footer 贴底 |
| LAY-11 | L1 | 挂 `top-side.tsx`（顶+侧） | Sider 宽 200±0.5px，Content 占剩余宽 |
| LAY-12 | L1 | 挂 `top-side-2.tsx`（通栏） | Header 通栏宽=容器宽，Sider 在 Header 下 |
| LAY-13 | L1 | 挂 `side.tsx`（侧边+折叠） | 点 trigger 后 Sider 宽 80±0.5px，`onCollapse` 1 次 |
| LAY-14 | L1 | 挂 `custom-trigger.tsx`（自定义 trigger） | 自定节点可点，折叠切换同上 |
| LAY-15 | L1 | 挂 `collapsible-overlay.tsx`（collapsedWidth=0 覆盖） | 折叠后 Sider 不占主轴宽，内容宽不变 |
| LAY-16 | L1 | 挂 `responsive.tsx`（breakpoint=md，视口 700） | Sider 自动折叠 80±0.5px，`onBreakpoint(true)` 1 次 |
| LAY-17 | L2 | 读取 §6.2 Header/Sider/trigger | 64/200/80/48（±0.5px） |
| LAY-18 | L2 | 默认皮颜色 | Sider dark `#001529`、light 走容器底；无硬编码品牌色 |
| LAY-19 | L2 | disabled 外观 | **不适用**（布局无禁用态） |
| LAY-20 | L1 | 键盘/焦点主路径 | trigger 可聚焦，Enter/Space 切换折叠，Focus ring 可见 |
| LAY-21 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| LAY-22 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| LAY-23 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（删除 `NewLayout(header,sider,content,footer)` 四参壳）。语义对齐 antd **Layout + Header + Sider + Content + Footer**。

```text
// 入口（均可挂 children …core.Node）
NewLayout(children ...core.Node) *Layout
NewHeader / NewFooter / NewContent / NewSider(children ...core.Node)

// Layout P0
(*Layout) SetHasSider(bool)          // 强制 has-sider 行向；未设时按子项是否含 Sider 自动
(*Layout) SetTheme(*Theme) / SetAriaLabel(string)
(*Layout) SetBackground(RGBA)        // 覆盖 bodyBg（默认 colorBgLayout）
(*Layout) Add / SetChildren / ClearChildren / Node() core.Node

// Header P0
(*Header) SetHeight(h)               // 0 → DefaultLayoutHeaderHeight(64)
(*Header) SetPaddingInsets / SetBackground / SetChildren / Node()

// Footer P0
(*Footer) SetPaddingInsets / SetBackground / SetChildren / Node()

// Content P0
(*Content) SetMinHeight / SetPaddingInsets / SetBackground / SetChildren / Node()

// Sider P0
(*Sider) SetWidth(w)                 // 0 → DefaultSiderWidth(200)
(*Sider) SetCollapsedWidth(w)        // 默认 80；显式 0 → zero-width trigger
(*Sider) SetCollapsible(bool)
(*Sider) SetCollapsed(bool)          // 受控
(*Sider) SetDefaultCollapsed(bool)   // 非受控初值
(*Sider) CollapsedState() bool       // 当前折叠（受控字段或内部态）
(*Sider) SetTheme(SiderTheme)        // dark|light（侧栏皮，非全局 Theme）
(*Sider) SetReverseArrow(bool)
(*Sider) SetBreakpoint(LayoutBreakpoint) // xs…xxxl
(*Sider) SetViewportWidth(w)         // 断点解析（测试/宿主注入）
(*Sider) SetTrigger(node)            // 自定义；SetHideTrigger() ≡ trigger=null
(*Sider) SetOverlay(bool)            // 折叠覆盖：不占主轴流宽，叠在内容上
(*Sider) SetOnCollapse(func(collapsed bool, typ CollapseType))
(*Sider) SetOnBreakpoint(func(broken bool))
(*Sider) SetChildren / Node()

// 常量 / 枚举
DefaultLayoutHeaderHeight=64 · DefaultSiderWidth=200 · DefaultSiderCollapsedWidth=80
SiderThemeDark|Light · CollapseClickTrigger|CollapseResponsive
LayoutBreakpointXS…XXXL · Screen* 断点宽度（与 Grid 共用语义）
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Layout 方向 | column；子项含 Sider 或 `SetHasSider(true)` → row |
| Header 高 / 侧栏宽 | 64 / 200 |
| collapsedWidth | 80 |
| collapsible | false |
| Sider.theme | dark |
| reverseArrow | false |
| trigger | 默认折叠箭头（可自定义 / 隐藏） |
| 受控 collapsed | 未 `SetCollapsed` 时用 `defaultCollapsed`（false） |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Layout root (Flex column | hasSider → row；bg = bodyBg)
  ├─ Header (Decorated h=64)
  ├─ Sider (fixed width · body + optional trigger)
  │    └─ zero-width trigger when collapsedWidth=0
  ├─ Content (Flexible grow)
  ├─ Footer
  └─ nested Layout (Flexible when sibling of Sider)

Overlay Sider: Stack[ content-flow , Positioned sider ]
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` / `apply()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 折叠宽度 P0 瞬时切换；过渡动画 P1。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Layout 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/layout.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Layout 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
