# Tour 漫游式引导
> 来源：[Ant Design 6.5.x Tour](https://ant.design/components/tour)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：数据展示（Data Display）  
> 说明：用于分步引导用户了解产品功能的气泡组件。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/tour_{props,render,state}.go` 已闭环（复用 G3 打洞语义）；真窗 `examples/kit/tour/`（4 官方 demo + API 表 26 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。挂账 DIFF-001..004（cover 图片/classNames/getPopupContainer/动效）。

## 1. 控件外观
### 1.1 基础形态

用于分步引导用户了解产品功能的气泡组件。

**Tour** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 非模态 | 复现「非模态」视觉与布局 |
| 位置 | placement 方位 |
| 自定义遮罩样式 | mask 层 |
| 自定义指示器 | 自定义渲染/插槽外观 |
| 自定义操作按钮 | 自定义渲染/插槽外观 |
| 自定义高亮区域的样式 | 自定义渲染/插槽外观 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `classNames`

- **说明**：用于自定义组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `disabledInteraction`

- **说明**：禁用高亮区域交互
- **类型**：`boolean`
- **默认值**：`false`
- **版本**：5.13.0

#### `gap`

- **说明**：控制高亮区域的圆角边框和显示间距
- **类型**：`{ offset?: number | [number, number]; radius?: number }`
- **默认值**：`{ offset?: 6 ; radius?: 2 }`
- **版本**：5.0.0 (数组类型的 `offset`: 5.9.0 )
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `{ offset?: number` | 官方取值 `{ offset?: number` |

#### `keyboard`

- **说明**：是否启用键盘快捷行为
- **类型**：boolean
- **默认值**：true
- **版本**：6.2.0

#### `placement`

- **说明**：引导卡片相对于目标元素的位置
- **类型**：`center` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom` `top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight`
- **默认值**：`bottom`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `center` | 居中 |
  | `left` | 左侧 |
  | `leftTop` | 左上 |
  | `leftBottom` | 左下 |
  | `right` | 右侧 |
  | `rightTop` | 右上 |
  | `rightBottom` | 右下 |
  | `top` | 上方 |
  | `topLeft` | 上左 |
  | `topRight` | 上右 |
  | `bottom` | 下方 |
  | `bottomLeft` | 下左 |
  | `bottomRight` | 下右 |

#### `mask`

- **说明**：是否启用蒙层，也可传入配置改变蒙层样式和填充色
- **类型**：`boolean | { style?: React.CSSProperties; color?: string; }`
- **默认值**：`true`

#### `type`

- **说明**：类型，影响底色与文字颜色
- **类型**：`default` | `primary`
- **默认值**：`default`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `default` | 默认中性外观 |
  | `primary` | 主色强调 |

#### `styles`

- **说明**：用于自定义组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `zIndex`

- **说明**：Tour 的层级
- **类型**：number
- **默认值**：1001
- **版本**：5.3.0

#### `cover`

- **说明**：展示的图片或者视频
- **类型**：`ReactNode`
- **默认值**：-

#### `title`

- **说明**：标题
- **类型**：`ReactNode`
- **默认值**：-

#### `description`

- **说明**：主要描述部分
- **类型**：`ReactNode`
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

常用于引导用户了解产品功能。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **非模态**（`non-modal.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **自定义遮罩样式**（`mask.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **自定义指示器**（`indicator.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义操作按钮**（`actions-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **自定义高亮区域的样式**（`gap.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onChange` | 值变化 | 步骤改变时的回调，current 为当前的步骤 |
| `open` | 受控显隐 | 打开引导 |
| `getPopupContainer` | 浮层容器 | 设置 Tour 浮层的渲染节点，默认是 body |
| `onFinish` | 提交成功 | 引导完成时的回调 |
| `current` | 当前步骤/页 | 当前处于哪一步 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 非模态 | `non-modal.tsx` | 否 |
| 位置 | `placement.tsx` | 否 |
| 自定义遮罩样式 | `mask.tsx` | 否 |
| 自定义指示器 | `indicator.tsx` | 否 |
| 自定义操作按钮 | `actions-render.tsx` | 否 |
| 自定义高亮区域的样式 | `gap.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| \_InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L3（浮层引导件；依赖浮层定位 Portal/z-index/mask/洞区，先做浮层定位与 `button` 再做本件）。
- **等谁**：等浮层定位（Portal/mask/zIndex 1001）、Button（Prev/Next/Finish）、宿主目标矩形注入就绪。
- **文件归属**：`ui/kit/tour/`。
- **组合**：`target` 矩形由宿主写入；`getPopupContainer` 自定义挂载 P1。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Tour

| 属性 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| arrow | 是否显示箭头，包含是否指向元素中心的配置 | `boolean` \| `{ pointAtCenter: boolean}` | `true` | classNames | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | closeIcon | 自定义关闭按钮 | `React.ReactNode` | `true` | 5.9.0 | 5.14.0 |
| disabledInteraction | 禁用高亮区域交互 | `boolean` | `false` | 5.13.0 | × |
| gap | 控制高亮区域的圆角边框和显示间距 | `{ offset?: number \| [number, number]; radius?: number }` | `{ offset?: 6 ; radius?: 2 }` | 5.0.0 (数组类型的 `offset`: 5.9.0 ) | × |
| keyboard | 是否启用键盘快捷行为 | boolean | true | 6.2.0 | × |
| placement | 引导卡片相对于目标元素的位置 | `center` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom` `top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight` | `bottom` | onClose | 关闭引导时的回调函数 | `Function` | - | onFinish | 引导完成时的回调 | `Function` | - | mask | 是否启用蒙层，也可传入配置改变蒙层样式和填充色 | `boolean \| { style?: React.CSSProperties; color?: string; }` | `true` | type | 类型，影响底色与文字颜色 | `default` \| `primary` | `default` | open | 打开引导 | `boolean` | - | onChange | 步骤改变时的回调，current 为当前的步骤 | `(current: number) => void` | - | current | 当前处于哪一步 | `number` | - | scrollIntoViewOptions | 是否支持当前元素滚动到视窗内，也可传入配置指定滚动视窗的相关参数 | `boolean \| ScrollIntoViewOptions` | `true` | 5.2.0 | × |
| styles | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | indicatorsRender | 自定义指示器 | `(current: number, total: number) => ReactNode` | - | 5.2.0 | × |
| actionsRender | 自定义操作按钮 | `(originNode: ReactNode, info: { current: number, total: number }) => ReactNode` | - | 5.25.0 | × |
| zIndex | Tour 的层级 | number | 1001 | 5.3.0 | × |
| getPopupContainer | 设置 Tour 浮层的渲染节点，默认是 body | `(node: HTMLElement) => HTMLElement` | body | 5.12.0 | × |

### TourStep 引导步骤卡片

| 属性 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| target | 获取引导卡片指向的元素，为空时居中于屏幕 | `() => HTMLElement` \| `HTMLElement` | - | closeIcon | 自定义关闭按钮 | `React.ReactNode` | `true` | 5.9.0 |
| cover | 展示的图片或者视频 | `ReactNode` | - | description | 主要描述部分 | `ReactNode` | - | onClose | 关闭引导时的回调函数 | `Function` | - | type | 类型，影响底色与文字颜色 | `default` \| `primary` | `default` | prevButtonProps | 上一步按钮的属性 | `{ children: ReactNode; onClick: Function }` | - 
### 导入方式

```js
import { Tour } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `arrow` | 是否显示箭头，包含是否指向元素中心的配置 | `boolean` \| `{ pointAtCenter: boolean}` | `true` | — |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `closeIcon` | 自定义关闭按钮 | `React.ReactNode` | `true` | 5.9.0 |
| `disabledInteraction` | 禁用高亮区域交互 | `boolean` | `false` | 5.13.0 |
| `gap` | 控制高亮区域的圆角边框和显示间距 | `{ offset?: number \| [number, number]; radius?: number }` | `{ offset?: 6 ; radius?: 2 }` | 5.0.0 (数组类型的 `offset`: 5.9.0 ) |
| `keyboard` | 是否启用键盘快捷行为 | boolean | true | 6.2.0 |
| `placement` | 引导卡片相对于目标元素的位置 | `center` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom` `top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight` | `bottom` | — |
| `onClose` | 关闭引导时的回调函数 | `Function` | - | — |
| `onFinish` | 引导完成时的回调 | `Function` | - | — |
| `mask` | 是否启用蒙层，也可传入配置改变蒙层样式和填充色 | `boolean \| { style?: React.CSSProperties; color?: string; }` | `true` | — |
| `type` | 类型，影响底色与文字颜色 | `default` \| `primary` | `default` | — |
| `open` | 打开引导 | `boolean` | - | — |
| `onChange` | 步骤改变时的回调，current 为当前的步骤 | `(current: number) => void` | - | — |
| `current` | 当前处于哪一步 | `number` | - | — |
| `scrollIntoViewOptions` | 是否支持当前元素滚动到视窗内，也可传入配置指定滚动视窗的相关参数 | `boolean \| ScrollIntoViewOptions` | `true` | 5.2.0 |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `indicatorsRender` | 自定义指示器 | `(current: number, total: number) => ReactNode` | - | 5.2.0 |
| `actionsRender` | 自定义操作按钮 | `(originNode: ReactNode, info: { current: number, total: number }) => ReactNode` | - | 5.25.0 |
| `zIndex` | Tour 的层级 | number | 1001 | 5.3.0 |
| `getPopupContainer` | 设置 Tour 浮层的渲染节点，默认是 body | `(node: HTMLElement) => HTMLElement` | body | 5.12.0 |
| `target` | 获取引导卡片指向的元素，为空时居中于屏幕 | `() => HTMLElement` \| `HTMLElement` | - | — |
| `cover` | 展示的图片或者视频 | `ReactNode` | - | — |
| `title` | 标题 | `ReactNode` | - | — |
| `description` | 主要描述部分 | `ReactNode` | - | — |
| `nextButtonProps` | 下一步按钮的属性 | `{ children: ReactNode; onClick: Function }` | - | — |
| `prevButtonProps` | 上一步按钮的属性 | `{ children: ReactNode; onClick: Function }` | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Tour** 的验收清单（与 §6.8 打架以 §6.8 为准）：

1. **配置面**：覆盖 §6.8 P0+P1 字段（open/current/steps/title/description/target/cover/placement/type/mask/gap/arrow/keyboard/indicators/actions）；P1 必须实现且命名与官网一致。
2. **视觉态**：mask+高亮洞（offset 6/radius 2）+面板（宽 520/z 1001）+footer 指示器与操作区（§6.5）。
3. **行为**：Next/Prev/Finish/Close/Esc 六规则（TOU-S 系）；受控 current 外部优先。
4. **受控/非受控**：open/current 受控 + onChange/onClose/onFinish。
5. **无障碍**：面板 dialog + 可访问名 + 焦点陷阱 + Esc（§6.6）；洞区仅视觉镂空。
6. **浮层**：Portal/zIndex 1001 + mask；`getPopupContainer/scrollIntoView` P1。
7. **主题**：Token 化（§6.2）；P0 瞬时，动画像素级 P1。
8. **示例矩阵**：官方非 debug **8** 个：P0 **8** 全收（§6.8 主路径，style-class 浅 styles）。
9. **表单专项**：N/A（引导控件，无 rules/dependencies 校验语义）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/tour
- 中文文档：https://ant.design/components/tour-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/tour
- 驱动 gpui kit：`tour`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Tour** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/tour/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Tour）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 开合、遮罩/Esc、placement、确认/取消主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Tour）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：用于分步引导用户了解产品功能的气泡组件。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。  
源码：`components/tour/style/index.ts`（`prepareComponentToken` + `mergeToken`）。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 字号 | **14** | `fontSize` |
| 面板圆角 | **8** | `borderRadiusLG`（`tourBorderRadius`） |
| 面板水平/垂直 padding | **16** | `padding` |
| 面板内容 gap | **8** | `paddingXS` / `marginXS` |
| 面板参考宽 | **520**（内容可更窄） | 样式 `width: 520`；kit 作 max 宽 |
| 高亮 gap.offset | **6** | API 默认；支持单值或 `[x,y]` |
| 高亮 gap.radius | **2** | API 默认 |
| 指示器点 | **6×6** | `indicatorWidth` / `indicatorHeight` |
| 指示器间距 | **8** | `marginXS` |
| 关闭按钮区 | ≈ **22**（`fontSize * lineHeight`） | `closeBtnSize` |
| 边框线宽 | **1** | `lineWidth` |
| zIndex | **1001**（`zIndexPopupBase+70`） | `zIndexPopup`；kit `OverlayZTour` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 默认面板底 / 字 | `colorBgElevated`（回落 `colorBgContainer`）/ `colorText` | `type=default` |
| Primary 面板 | `colorPrimary` 底 + 反白字 `colorTextLightSolid`/`colorTextInverse` | `type=primary` |
| 次级文本 / 描述 | `colorTextSecondary` | description |
| 遮罩 | `colorBgMask`（默认 α≈0.45） | `mask=true`；可 `mask.color` 覆盖 |
| 高亮描边 | `colorPrimary` | 洞边框 |
| 指示器未激活 / 激活 | `colorFill` / `colorPrimary` | dots |
| 浮层阴影 | `boxShadowTertiary` / `boxShadowSecondary` | 面板 |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 按钮禁用 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**数据展示**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `arrow` | 是否显示箭头，包含是否指向元素中心的配置 | `boolean` \ | `{ pointAtCenter: boolean}` |
| `classNames` | 用于自定义组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> |
| `closeIcon` | 自定义关闭按钮 | `React.ReactNode` | `true` |
| `disabledInteraction` | 禁用高亮区域交互 | `boolean` | `false` |
| `gap` | 控制高亮区域的圆角边框和显示间距 | `{ offset?: number \ | [number, number]; radius?: number }` |
| `keyboard` | 是否启用键盘快捷行为 | boolean | true |
| `placement` | 引导卡片相对于目标元素的位置 | `center` `left` `leftTop` `leftBottom… | `bottom` |
| `onClose` | 关闭引导时的回调函数 | `Function` | - |
| `onFinish` | 引导完成时的回调 | `Function` | - |
| `mask` | 是否启用蒙层，也可传入配置改变蒙层样式和填充色 | `boolean \ | { style?: React.CSSProperties; color?: string; }` |
| `type` | 类型，影响底色与文字颜色 | `default` \ | `primary` |
| `open` | 打开引导 | `boolean` | - |
| `onChange` | 步骤改变时的回调，current 为当前的步骤 | `(current: number) => void` | - |
| `current` | 当前处于哪一步 | `number` | - |
| `scrollIntoViewOptions` | 是否支持当前元素滚动到视窗内，也可传入配置指定滚动视窗的相关参数 | `boolean \ | ScrollIntoViewOptions` |
| `styles` | 用于自定义组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
closed ──SetOpen(true)/open──► open@current
  open ── Next ──► current+1（非末步）或 Finish（末步）
  open ── Prev ──► current-1（current>0）
  open ── Close/Esc/mask(可关)/closeIcon ──► closed + onClose
  open ── Finish(末步 Next) ──► closed + onFinish（+ onClose 可同帧）
  open ── SetCurrent / 受控 current ──► 外部驱动 current
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| TOU-S1 | `open=true` | 显示蒙层（若 mask）+ 高亮洞（有 target）+ 引导面板；焦点进入浮层（dialog） |
| TOU-S2 | Next（非末步） | 非受控：`current+1` + `onChange`；受控：仅 `onChange`，等外部 `SetCurrent` |
| TOU-S3 | Prev（current>0） | 非受控：`current-1` + `onChange`；受控：仅 `onChange` |
| TOU-S4 | Close / Esc / closeIcon / mask 点击 | `open=false` + `onClose`；Esc 受 `keyboard` 约束（默认 true） |
| TOU-S5 | 受控 `current` | 外部 `SetCurrent` 为真相；内部 Next/Prev 不擅自改 current |
| TOU-S6 | 末步 Next | `onFinish`；关闭引导（`open=false`）；可再触发 `onClose` |
| TOU-S7 | `mask=false`（非模态） | 无全屏遮罩，面板仍显示；背景可点（mask 层不拦截命中）；高亮洞仍可绘，仅 `disabledInteraction` 控制洞区透传 |
| TOU-S8 | `type` / step.`type` | 面板底色与文字切换 default↔primary |
| TOU-S9 | `placement` / step.`placement` | 面板相对 target 方位；`center` 或 target 空 → 视口居中 |
| TOU-S10 | `gap` | 高亮洞相对 target 外扩 offset、圆角 radius |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| mask | `colorBgMask` 半透明；可 `mask.color` 覆盖；`mask=false` 不绘 |
| 高亮洞 | target ± gap.offset；描边主色；圆角 gap.radius；`disabledInteraction` 时洞区不透传点击 |
| panel default | elevated/container 底 + 文本色 + 圆角 LG + 阴影 |
| panel primary | primary 底 + 反白字；按钮反色语义 |
| footer | 指示器（左）+ 操作 Prev/Next|Finish（右）；可 `indicatorsRender` / `actionsRender` |
| open/close | 动画可关 / reduced-motion；P0 瞬时 |
| closeIcon | 默认显示；点击关闭 |
| cover | 有 `cover` 才绘封面区（图/视频节点原样挂载，置标题上）；空不占位 |
| buttons | `current>0` 才有 Prev；Next 末步文案切 Finish；`actionsRender(origin,{current,total})` 可包 origin 重排；`type=primary` 时主/次按钮色反转 |

**target 矩形：谁来写——宿主（业务/布局层）写入 `TourStep.Target` 绝对矩形；何时写——`open`/`current` 切换与布局后重写；跟谁对齐——与锚点节点布局盒对齐，空则面板视口居中。**

**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 面板 `role=dialog`；洞区（高亮目标）不套可交互角色，仅作视觉镂空 |
| 命名 | 每步名=title＋description（title 为空时用 description 首句；两者皆空测试失败） |
| 键盘 | Tab 困在面板内循环；Esc 关闭（`keyboard=true`）；←/→ 上一步/下一步（适用时） |
| 焦点环 | Prev/Next/关闭按钮聚焦时 ring 可见；打开时焦点进面板，关闭回触发器 |
| 遮罩/洞区 | `mask=true` 朗读模态遮罩；`disabledInteraction` 时洞区不透传且朗读“不可交互” |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| open/current/Next/Prev/Finish/Close/Esc 主路径（§6.1 L1） | **对等** | P0 L1 |
| 面板 520/z 1001/gap/指示器度量与色 Token（§6.2） | **对等** | P0 L2 |
| 开合入场 | **瞬时**（尊重 reduced-motion） | P0 瞬时 / P1 像素 |
| `target` 目标矩形 | **宿主写入**绝对矩形（open/current/布局后重写，与锚点盒对齐；空则居中） | P0 宿主 |
| `scrollIntoViewOptions` 真滚动 | 桌面宿主 | P1 |
| Semantic classNames/styles 函数形态 | kit 浅钩子 P0；函数深度 P1 | P0/P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `open` / `SetOpen` | 受控显隐 |
| `current` / `SetCurrent` / `onChange` | 步骤；受控/非受控 |
| `onClose` / `onFinish` | 关闭与末步完成 |
| `steps[]`：`title` / `description` / `target` / `cover` / `placement` / `type` / `mask` / `nextButtonProps` / `prevButtonProps` | 步骤卡片主字段 |
| `type`（Tour 与 step） | `default` \| `primary` |
| `placement`（Tour 与 step） | 含 `center` 与 12 方位；默认 `bottom` |
| `mask` | bool 或颜色覆盖；step 可覆盖/关闭 |
| `gap` | `offset` 单值/`[x,y]` + `radius` |
| `arrow` | 是否显示箭头（P0 可简化几何） |
| `keyboard` | Esc 关闭；默认 true |
| `closeIcon` | 默认 true |
| `indicatorsRender` | 自定义指示器文案/节点 |
| `actionsRender` | 自定义操作区（可包 origin Next/Prev） |
| `disabledInteraction` | 禁用高亮区交互（洞不透传） |
| 官方主路径示例 | 基本、非模态、位置、自定义遮罩样式、自定义指示器、自定义操作按钮、自定义高亮区域的样式、自定义语义结构的样式和类（**浅** styles：mask/section 色与圆角） |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | dialog 角色 + 可访问名 + Esc + 焦点 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles **函数形态**与全 SemanticDOM 深度 | P1 必做 |
| 箭头像素级 / pointAtCenter 精细 | P1 必做 |
| `scrollIntoViewOptions` 真滚动宿主 | P1 必做（桌面宿主） |
| `getPopupContainer` 自定义挂载 | P1 必做 |
| 动画像素级 / placeholder-animated | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug `render-panel` 与官网渲染对齐（指纹对账） | 不验收（仅参考） |
| ConfigProvider 全局 Tour 默认 | P1 必做 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestTour_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Tour 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| TOU-01 | L1 | NewTour 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| TOU-02 | L1 | 打开 | 洞+气泡 |
| TOU-03 | L1 | 下一步 | current+1 |
| TOU-04 | L1 | 上一步 | current-1 |
| TOU-05 | L1 | 关闭 | onClose |
| TOU-06 | L1 | 受控 current | 外部 |
| TOU-07 | L1 | 末步完成 | 关闭或回调 |
| TOU-08 | L1 | 复现官方示例「基本」（`basic.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-09 | L1 | 复现官方示例「非模态」（`non-modal.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-10 | L1 | 复现官方示例「位置」（`placement.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-11 | L1 | 复现官方示例「自定义遮罩样式」（`mask.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-12 | L1 | 复现官方示例「自定义指示器」（`indicator.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-13 | L1 | 复现官方示例「自定义操作按钮」（`actions-render.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-14 | L1 | 复现官方示例「自定义高亮区域的样式」（`gap.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-15 | L1 | 复现官方示例「自定义语义结构的样式和类」（`style-class.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| TOU-16 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| TOU-17 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| TOU-18 | L2 | disabled 外观 | N/A（Tour 无 disabled；洞区 `disabledInteraction` 见 TOU-S7） |
| TOU-19 | L1 | 键盘/焦点：Tab 困面板循环，Esc 关，←/→ 上下步 | Prev/Next/关闭聚焦 ring 可见；打开进面板、关闭回触发器 |
| TOU-20 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| TOU-21 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| TOU-22 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API（如 `Body`→`Description`、`Index`→`Current`）；语义对齐 antd 6.5。

```text
NewTour(steps ...TourStep) *Tour

// Tour
SetSteps(...TourStep) / Steps
SetOpen(bool) / IsOpen() / Open
SetCurrent(int) / Current          // 受控 current；非受控由 Next/Prev 改
SetDefaultCurrent(int)             // 仅非受控初始
SetType(TourType)                  // default | primary
SetPlacement(TourPlacement)        // bottom 默认；含 center + 12 向
SetMask(bool) / SetMaskColor(RGBA) // mask=false → 非模态
SetGap(offset, radius) / SetGapXY(ox, oy, radius)
SetArrow(bool)                     // 默认 true
SetKeyboard(bool)                  // 默认 true；Esc
SetCloseIcon(bool)                 // 默认 true
SetDisabledInteraction(bool)
SetIndicatorsRender(func(current, total int) core.Node) // 或 string 便捷
SetActionsRender(func(origin core.Node, current, total int) core.Node)
SetOnChange(func(current int))
SetOnClose(func())
SetOnFinish(func())
SetTheme(*Theme) / SetFace(Face) / SetAriaLabel(string)
SetStyles(TourStyles)              // 浅：Mask/Section/Title/Description …
Next() / Prev() / Close()
Node() core.Node                   // OverlayPortal 宿主
Panel() core.Node                  // 测试钩：当前面板

// TourStep
Title / Description / Cover(core.Node)
Target core.Rect                   // 空 → 视口居中；宿主写绝对矩形（open/current/布局后重写，与锚点盒对齐）
Placement / Type / Mask* / Arrow*
NextButtonProps / PrevButtonProps  // Children + OnClick + 浅 Style
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Open | false |
| Current | 0（或 DefaultCurrent） |
| Type | `default` |
| Placement | `bottom` |
| Mask | true（`colorBgMask`） |
| Gap | offset=6，radius=2 |
| Arrow | true |
| Keyboard | true |
| CloseIcon | true |
| DisabledInteraction | false |
| 按钮文案 | Previous / Next / Finish（末步） |
| 其余 | 对齐 antd 6.5 §3 表 / §6.2 |

### 6.11 结构与绘制分层（实现提示）

```text
Trigger?
  └─ Portal
       ├─ mask?
       └─ panel / popup (+ arrow?)
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Tour 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/tour.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Tour 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
