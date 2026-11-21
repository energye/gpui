# Dropdown 下拉菜单
> 来源：[Ant Design 6.5.x Dropdown](https://ant.design/components/dropdown)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：导航（Navigation）  
> 说明：向下弹出的列表。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

向下弹出的列表。

**Dropdown** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 额外节点 | 复现「额外节点」视觉与布局 |
| 弹出位置 | placement 方位 |
| 箭头 | arrow 指示 |
| 其他元素 | 复现「其他元素」视觉与布局 |
| 箭头指向 | arrow 指示 |
| 触发方式 | 复现「触发方式」视觉与布局 |
| 触发事件 | 复现「触发事件」视觉与布局 |
| 带下拉框的按钮 | 复现「带下拉框的按钮」视觉与布局 |
| 扩展菜单 | 复现「扩展菜单」视觉与布局 |
| 多级菜单 | 复现「多级菜单」视觉与布局 |
| 菜单隐藏方式 | 复现「菜单隐藏方式」视觉与布局 |
| 右键菜单 | 复现「右键菜单」视觉与布局 |
| 加载中状态 | loading 指示与防重复 |
| 菜单可选选择 | 复现「菜单可选选择」视觉与布局 |
| 划词操作 | 复现「划词操作」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `autoAdjustOverflow`

- **说明**：下拉框被遮挡时自动调整位置
- **类型**：boolean
- **默认值**：true
- **版本**：5.2.0

#### `classNames`

- **说明**：用于自定义 Dropdown 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `disabled`

- **说明**：菜单是否禁用
- **类型**：boolean
- **默认值**：-

#### `overlayStyle`

- **说明**：下拉根元素的样式，请使用 `styles.root`
- **类型**：CSSProperties
- **默认值**：-

#### `placement`

- **说明**：菜单弹出位置：`top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom`
- **类型**：string
- **默认值**：`bottomLeft`
- **版本**：`left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom`：6.5.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `topLeft` | 上左 |
  | `topRight` | 上右 |
  | `bottom` | 下方 |
  | `bottomLeft` | 下左 |
  | `bottomRight` | 下右 |
  | `left` | 左侧 |
  | `leftTop` | 左上 |
  | `leftBottom` | 左下 |
  | `right` | 右侧 |
  | `rightTop` | 右上 |
  | `rightBottom` | 右下 |

#### `styles`

- **说明**：用于自定义 Dropdown 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `onOpenChange`

- **说明**：菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发
- **类型**：(open: boolean, info: { source: 'trigger' | 'menu' }) => void
- **默认值**：-
- **版本**：`info.source`: 5.11.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `trigger` | 官方取值 `trigger` |
  | `menu` | 官方取值 `menu` |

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

当页面上的操作命令过多时，用此组件可以收纳操作元素。点击或移入触点，会出现一个下拉菜单。可在列表中进行选择，并执行相应的命令。

- 用于收罗一组命令操作。
- Select 用于选择，而 Dropdown 是命令集合。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **额外节点**（`extra.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **弹出位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **箭头**（`arrow.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **其他元素**（`item.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **箭头指向**（`arrow-center.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **触发方式**（`trigger.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **触发事件**（`event.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **带下拉框的按钮**（`dropdown-button.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **扩展菜单**（`custom-dropdown.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **多级菜单**（`sub-menu.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **菜单隐藏方式**（`overlay-open.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **右键菜单**（`context-menu.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **加载中状态**（`loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **菜单可选选择**（`selectable.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
16. **划词操作**（`selection.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
17. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `open` | 受控显隐 | 菜单是否显示 |
| `onOpenChange` | 显隐变化 | 菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发 |
| `disabled` | 禁用 | 菜单是否禁用 |
| `getPopupContainer` | 浮层容器 | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) |
| `destroyOnHidden` | 隐藏销毁 | 关闭后是否销毁 Dropdown |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 额外节点 | `extra.tsx` | 否 |
| 弹出位置 | `placement.tsx` | 否 |
| 箭头 | `arrow.tsx` | 否 |
| 其他元素 | `item.tsx` | 否 |
| 箭头指向 | `arrow-center.tsx` | 否 |
| 触发方式 | `trigger.tsx` | 否 |
| 触发事件 | `event.tsx` | 否 |
| 带下拉框的按钮 | `dropdown-button.tsx` | 否 |
| 扩展菜单 | `custom-dropdown.tsx` | 否 |
| 多级菜单 | `sub-menu.tsx` | 否 |
| 多级菜单 | `sub-menu-debug.tsx` | 是 |
| 菜单隐藏方式 | `overlay-open.tsx` | 否 |
| 右键菜单 | `context-menu.tsx` | 否 |
| 加载中状态 | `loading.tsx` | 否 |
| 菜单可选选择 | `selectable.tsx` | 否 |
| 划词操作 | `selection.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| Menu 完整样式 | `menu-full.tsx` | 是 |
| \_InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| Icon debug | `icon-debug.tsx` | 是 |

### 2.6 FAQ

## FAQ

### Dropdown 在水平方向超出屏幕时会被挤压该怎么办？ {#faq-dropdown-squeezed}

你可以通过 `width: max-content` 来解决这个问题，参考 [#43025](https://github.com/ant-design/ant-design/issues/43025#issuecomment-1594394135)。

### 2.7 组合关系

- **依赖等级**：L3（浮层：依赖浮层定位 + Menu 项模型）。
- **等谁**：等浮层定位底座（`AnchoredPopup` placement/flip）与 `kit.Menu` 项模型（`menu.items` 语义）就绪；触发器 Button 可先行。
- **文件归属**：`ui/kit/dropdown/`。
- **组合**：`menu.items` 复用 Menu 项模型（P0 仅一级 Children，见 §6.8）；浮层挂载走 `getPopupContainer` 映射的宿主，见 §6.7。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

### Dropdown

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| arrow | 下拉框箭头是否显示 | boolean \| { pointAtCenter: boolean } | false |  | × |
| autoAdjustOverflow | 下拉框被遮挡时自动调整位置 | boolean | true | 5.2.0 | × |
| classNames | 用于自定义 Dropdown 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> | - |  | 6.0.0 |
| disabled | 菜单是否禁用 | boolean | - |  | × |
| ~~destroyPopupOnHide~~ | 关闭后是否销毁 Dropdown，使用 `destroyOnHidden` 替换 | boolean | false |  | × |
| destroyOnHidden | 关闭后是否销毁 Dropdown | boolean | false | 5.25.0 | × |
| ~~dropdownRender~~ | 自定义下拉框内容，使用 `popupRender` 替换 | (menus: ReactNode) => ReactNode | - | 4.24.0 | × |
| popupRender | 自定义弹出框内容 | (menus: ReactNode) => ReactNode | - | 5.25.0 | × |
| getPopupContainer | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) | (triggerNode: HTMLElement) => HTMLElement | () => document.body |  | × |
| menu | 菜单配置项 | [MenuProps](/components/menu-cn#api) | - |  | × |
| ~~overlayClassName~~ | 下拉根元素的类名称, 请使用 `classNames.root` 替换 | string | - |  | × |
| ~~overlayStyle~~ | 下拉根元素的样式，请使用 `styles.root` | CSSProperties | - |  | × |
| placement | 菜单弹出位置：`top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom` | string | `bottomLeft` | `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom`：6.5.0 | × |
| styles | 用于自定义 Dropdown 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom) , CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom) , CSSProperties> | - |  | 6.0.0 |
| trigger | 触发下拉的行为，移动端不支持 hover | Array&lt;`click`\|`hover`\|`contextMenu`> | \[`hover`] |  | × |
| open | 菜单是否显示 | boolean | - |  | × |
| onOpenChange | 菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发 | (open: boolean, info: { source: 'trigger' \| 'menu' }) => void | - | `info.source`: 5.11.0 | × |

### 导入方式

```js
import { Dropdown } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `arrow` | 下拉框箭头是否显示 | boolean \| { pointAtCenter: boolean } | false | — |
| `autoAdjustOverflow` | 下拉框被遮挡时自动调整位置 | boolean | true | 5.2.0 |
| `classNames` | 用于自定义 Dropdown 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `disabled` | 菜单是否禁用 | boolean | - | — |
| `destroyPopupOnHide` | 关闭后是否销毁 Dropdown，使用 `destroyOnHidden` 替换 | boolean | false | — |
| `destroyOnHidden` | 关闭后是否销毁 Dropdown | boolean | false | 5.25.0 |
| `dropdownRender` | 自定义下拉框内容，使用 `popupRender` 替换 | (menus: ReactNode) => ReactNode | - | 4.24.0 |
| `popupRender` | 自定义弹出框内容 | (menus: ReactNode) => ReactNode | - | 5.25.0 |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例](https://codepen.io/afc163/pen/zEjNOy?editors=0010) | (triggerNode: HTMLElement) => HTMLElement | () => document.body | — |
| `menu` | 菜单配置项 | [MenuProps](/components/menu-cn#api) | - | — |
| `overlayClassName` | 下拉根元素的类名称, 请使用 `classNames.root` 替换 | string | - | — |
| `overlayStyle` | 下拉根元素的样式，请使用 `styles.root` | CSSProperties | - | — |
| `placement` | 菜单弹出位置：`top` `topLeft` `topRight` `bottom` `bottomLeft` `bottomRight` `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom` | string | `bottomLeft` | `left` `leftTop` `leftBottom` `right` `rightTop` `rightBottom`：6.5.0 |
| `styles` | 用于自定义 Dropdown 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `trigger` | 触发下拉的行为，移动端不支持 hover | Array<`click`\|`hover`\|`contextMenu`> | \[`hover`] | — |
| `open` | 菜单是否显示 | boolean | - | — |
| `onOpenChange` | 菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发 | (open: boolean, info: { source: 'trigger' \| 'menu' }) => void | - | `info.source`: 5.11.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Dropdown** 的验收清单：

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
11. **示例矩阵**：P0 按 §6.8 逐例对照表（11 例主路径），余下 P1 一次做完（`dropdown-button`/`custom-dropdown`/`loading`/`selectable`/`selection`/`style-class` 深度；3 个 debug 仅参考不验收）。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/dropdown
- 中文文档：https://ant.design/components/dropdown-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/dropdown
- 驱动 gpui kit：`dropdown`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Dropdown** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/dropdown/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Dropdown）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | hover/click/contextMenu 开合、外点/Esc 关闭、placement 定位、一级子菜单展开与选中关闭 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Dropdown）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：向下弹出的列表。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。  
源码：`components/dropdown/style/index.ts`（`paddingBlock`、`dropdownEdgeChildPadding`、`borderRadiusLG`、`controlPaddingHorizontal`）。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 字号 middle | **14** | `fontSize` |
| 面板圆角 | **8** | `borderRadiusLG`（浮层，非控件 6） |
| 触发器圆角（默认 Button 触发） | **6** | `borderRadius` |
| 边框线宽 | **1** | `lineWidth` |
| 菜单面板内边距 | **4** | `paddingXXS` / `dropdownEdgeChildPadding` |
| 菜单项水平 padding | **12** | `controlPaddingHorizontal`（±0.5px） |
| 菜单项垂直 padding | **5** | `paddingBlock` ≈ `(controlHeight - fontSize*lineHeight)/2`（±0.5px） |
| 触发器与面板间距 | **4** | `marginXXS` 量级；kit `DefaultDropdownGap`（±0.5px） |
| 面板最小宽 | **160** | 产品回落（避免挤扁，`menu-full` 调截图验证） |
| 箭头边长（示意） | **8** | `sizePopupArrow` 近似；P0 几何示意即可（±1px） |
| Focus ring outset | ≈ **1.5px** 可见 | 触发器可聚焦时必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 主色 / hover / active | `colorPrimary` + 变体 | 强调、选中、开态 |
| 危险菜单项 | `colorError` | `danger` item 文字 |
| 文本 / 次级文本 | `colorText` / `colorTextSecondary` | extra 快捷键用次级 |
| 边框 / 分割 / 容器底 | `colorBorder` / `colorSplit` / `colorBgContainer`（浮层可用 elevated） | 面板底+边 |
| 项 hover 底 | `controlItemBgHover` / 合成 | 禁止硬编码品牌色 |
| 禁用 | `colorDisabledText` | 无 hover 高亮；项不可点 |
| 浮层阴影 | `boxShadowSecondary`（有则用） | 无 Token 时允许弱阴影或缺省 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**导航**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `arrow` | 下拉框箭头是否显示 | boolean \ | { pointAtCenter: boolean } |
| `autoAdjustOverflow` | 下拉框被遮挡时自动调整位置 | boolean | true |
| `classNames` | 用于自定义 Dropdown 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> |
| `disabled` | 菜单是否禁用 | boolean | - |
| `destroyOnHidden` | 关闭后是否销毁 Dropdown | boolean | false |
| `popupRender` | 自定义弹出框内容 | (menus: ReactNode) => ReactNode | - |
| `getPopupContainer` | 菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单滚动定位问题，试试修改为滚动的区域，并相对其定位。[示例]… | (triggerNode: HTMLElement) => HTMLEle… | () => document.body |
| `menu` | 菜单配置项 | [MenuProps](/components/menu-cn#api) | - |
| `placement` | 菜单弹出位置：`top` `topLeft` `topRight` `bottom` `bottomLeft` `… | string | `bottomLeft` |
| `styles` | 用于自定义 Dropdown 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom) ,… | (info: { props }) => Record<[SemanticDOM](#semantic-dom) , CSSProperties> |
| `trigger` | 触发下拉的行为，移动端不支持 hover | Array&lt;`click`\ | `hover`\ |
| `open` | 菜单是否显示 | boolean | - |
| `onOpenChange` | 菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发 | (open: boolean, info: { source: 'trig… | 'menu' }) => void |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
                     disabled ──► 忽略一切打开意图
mount ──► closed
   │
   ├─ trigger hover（默认） ──► open
   ├─ trigger click（若含 click）──► toggle open/closed
   ├─ trigger contextMenu（右键）──► open
   ├─ SetOpen(true) 受控/非受控 ──► open
   │
open ──► panel 可见（Portal / AnchoredPopup）
   ├─ 选可点 item ──► OnMenuClick(key) + 关闭（source=menu）
   ├─ 点 disabled / divider ──► 无 OnMenuClick；保持 open
   ├─ 外点（outside dismiss）──► 关闭（source=trigger）
   ├─ Esc ──► 关闭（source=trigger）
   ├─ hover 离开关闭：指针离开触发器且不在面板上 ──► 关闭
   ├─ 受控 open：用户意图只回调 OnOpenChange；显示态以 SetOpen 为准
   └─ 一级子菜单（Children 非空）──► 悬停/点击父项展开子列表（P0 最小；多级 gallery 见 P1）
```

**触发条件 + 容差（可断言）：**

- 开合：`trigger` 含 hover 时指针进入触发器即开，离开触发器且离开面板则关（DD-S8）；含 click 时点触发器 toggle；含 contextMenu 时右键开（DD-19b）。受控 `open` 下用户意图只走 `OnOpenChange(open, source)`，显示态以 `SetOpen` 为准（DD-S6）。
- 关闭源：选可点项关（`source=menu`），外点/Esc 关（`source=trigger`，DD-19a 语义）；点 disabled/divider 不关不断言 OnMenuClick。
- 定位：面板边与触发器边按 `placement` 12 向对齐，间距 4（±0.5px，DD-S7）；`autoAdjustOverflow=true` 时被遮挡翻转仍可见。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| DD-S1 | click 触发打开 | 菜单可见（`IsOpen()==true`） |
| DD-S2 | 选一项 | OnMenuClick(key)；关闭（`source=menu`） |
| DD-S3 | 外点 | 关闭（`source=trigger`） |
| DD-S4 | Esc | 关闭（`source=trigger`） |
| DD-S5 | disabled | 不打开（一切意图忽略） |
| DD-S6 | 受控 open=false | 保持关；意图走 OnOpenChange |
| DD-S7 | placement | 面板相对触发器方位正确，间距 4（±0.5px） |
| DD-S8 | hover 触发 | 悬停开；离开触发器且离开面板则关 |
| DD-S9 | 子菜单（一级 Children） | hover/点父项展开一层子列表；二级以下 P1 不测 |
| DD-S10 | 危险项 | 文字用 error 色（`colorError`） |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| panel/popup | 容器底 `colorBgElevated/Container` + 边 `colorBorder` + 圆角 8（`borderRadiusLG`）；内边距 4（`dropdownEdgeChildPadding`）；无全屏 mask（Dropdown ≠ Modal） |
| arrow | `arrow=true` 时在 placement 主轴侧绘制示意箭头（边长约 8，±1px）；`pointAtCenter` 时箭头指向触发器中心 |
| item（Menu 模型） | 文本 `colorText`（14px，横向 12/纵向 5）；hover 底 `controlItemBgHover`；`extra` 快捷键文案用次级色；`icon` 与 label 混排 |
| danger item | 标签 `colorError`（DD-S10/DD-11） |
| divider | 细分割线 `colorSplit`（`item.tsx` 含 divider 可见） |
| disabled 项 | `colorDisabledText`，无 hover 高亮，不可点 |
| open/close | 动画可关 / reduced-motion；**P0 瞬时切换** |
| disabled 触发 | 触发器禁用皮，不打开 |

**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 触发器可激活（button/link）；菜单容器 `menu`；项 `menuitem`（divider 用 `separator`，danger 项仍为 menuitem + error 色） |
| 名称 | 触发器可访问名 = 标签 / `AriaLabel`；菜单项名 = label 文案（extra 快捷键不进读屏名） |
| 焦点 | 触发器 Tab 可聚焦并显示 focus ring（outset ≈1.5px）；打开后 Esc 可关并回焦触发器 |
| 键盘 | click 模式 Enter/Space 切换开合（与 Button 一致）；contextMenu 模式 Shift+F10（或右键）可开；Esc 关闭 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 真实映射（gpui 侧落点） | 级别 |
| --- | --- | --- |
| 开合/选中关闭/外点/Esc（§6.4 DD-S1~S6/S8） | **对等**：`AnchoredPopup` + `OnOpenChange(open, source)`（menu/trigger 双源） | P0 L1 |
| 面板度量（§6.2 pad 12/5/间距 4/圆角 8） | **对等** | P0 L2 |
| `placement` 12 向 + `autoAdjustOverflow` | **对等**：`SetPlacement` + `SetAutoAdjustOverflow(true)` 走 flip/shift，被遮挡翻转仍可见 | P0 L1 |
| `trigger` hover/click/contextMenu | **对等**：`SetTriggerModes` 多选；右键经宿主右键事件开（`context-menu.tsx`） | P0 L1 |
| `getPopupContainer` 浮层容器 | **映射**：桌面 `Popup宿主 *core.Tree/Portal`（对等 body/滚动区挂载；滚动区内跟随定位，见 codepen 宿主示例） | P0 宿主 |
| 滚动宿主跟随 | **映射**：挂载到滚动区时面板随宿主滚动重算锚点；挂错宿主则错位（FAQ 挤压/定位） | P0 宿主 |
| `menu` 项模型（含一级 Children） | **对等**：复用 `kit.Menu` 项模型（`dropdown.tsx` Override vertical/selectable=false）；一级展开 P0，二级以下 P1 | P0 L1/P1 |
| `popupRender` 自定义内容 | P1 必做（`custom-dropdown.tsx`） | P1 |
| `destroyOnHidden` | **对等**：关后销毁面板节点（默认 false 保留） | P0 L1 |
| animation/transition 像素级 | P0 瞬时开合，像素级 P1 | P0 L1/P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `disabled` | 必须 |
| `open` | 必须 |
| `onOpenChange` | 必须 |
| `placement` | 必须 |
| `trigger` | 必须（含 `hover` / `click` / `contextMenu`；`context-menu.tsx` 右键主路径为 P0） |
| `menu` 项模型（依赖 Menu，见下） | **P0**：`Key/Label/Disabled/Divider/Danger/Extra/Icon/Children（一级）`；二级以下为 P1 |
| 官方主路径示例（P0，共 11） | 基本（`basic.tsx`）、额外节点（`extra.tsx`）、弹出位置（`placement.tsx`）、箭头（`arrow.tsx`）、其他元素（`item.tsx`，含 divider/disabled）、箭头指向（`arrow-center.tsx`）、触发方式（`trigger.tsx`）、触发事件（`event.tsx`，menu.onClick）、菜单隐藏方式（`overlay-open.tsx` 受控开合）、右键菜单（`context-menu.tsx`）、多级菜单一级（`sub-menu.tsx` 仅一级） |
| 度量 §6.2 | Token 断言（pad 12/5、间距 4±0.5、圆角 8） |
| a11y §6.6 | 触发器可聚焦 ring 可见；Esc 关并回焦；项 menuitem 语义 |
| §6.9 中 L1/L2 用例 | 测试通过 |

**逐例 P0/P1 对照表**（§2.4 全量；P0+P1=§6.8 非debug 11+10 例一次做完）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本 / 额外节点 / 弹出位置 / 箭头 / 其他元素 / 箭头指向 / 触发方式 / 触发事件 / 菜单隐藏方式 / 右键菜单 / 多级菜单（一级） | P0 | 触发+定位+Menu 一级+受控主路径 |
| 带下拉框的按钮（`dropdown-button.tsx`） | P1 | Button 紧凑组合本阶段一次做完 |
| 扩展菜单（`custom-dropdown.tsx`） | P1 | `popupRender` 自定义内容 P1必做 |
| 加载中状态（`loading.tsx`） | P1 | Button loading 组合，Dropdown 本体无 loading |
| 菜单可选选择（`selectable.tsx`） | P1 | `menu.selectable` 选中态一次做完 |
| 划词操作（`selection.tsx`） | P1 | 宿主文本选中联动 P1必做 |
| 自定义语义结构的样式和类（`style-class.tsx`） | P1 | 函数式语义深度一次做完 |
| 多级菜单二级以下（`sub-menu.tsx` 深层）/ `sub-menu-debug.tsx`（debug） | P1 | P0+P1 全保多级 |
| Menu 完整样式（`menu-full.tsx`，debug）/ `_InternalPanel`（`render-panel.tsx`，debug）/ Icon（`icon-debug.tsx`，debug） | P1 | 调试页，不验收 |

> **Menu 项模型依赖声明**：Dropdown 不自建菜单语义，`menu.items` 复用 **Menu** 项模型（`Key` 必填、`Label`、`Disabled`、`Divider`、`Danger`、`Extra` 快捷键文案、`Icon`、`Children`）。`selectable/multiple` 选中语义、`danger/disabled` 染色、分隔线均走 Menu 侧实现；Dropdown 只负责触发器 + 浮层开合 + `OnMenuClick(key)` + `source=menu/trigger` 关闭策略（源码 `dropdown.tsx` `OverrideProvider mode=vertical selectable=false`）。
> **多级菜单**：P0+P1 全保多级子菜单（`Children` 非空逐层展开）；悬停连展动效静态终态与官网一致；`sub-menu-debug` 仅参考不验收。

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做（`style-class.tsx`，见逐例表） |
| `popupRender` 自定义内容 | P1 必做（`custom-dropdown.tsx`，见逐例表） |
| `menu.selectable` 选中态 | P1 必做（`selectable.tsx`，见逐例表） |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | P1 必做（Button 组合/划词宿主，见逐例表） |
| debug 示例 | 不验收（仅参考；4 个 debug，见逐例表） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestDropdown_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Dropdown 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| DD-01 | L1 | NewDropdown 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| DD-02 | L1 | click 触发打开 | 菜单可见 |
| DD-03 | L1 | 选一项 | onClick；关闭 |
| DD-04 | L1 | 外点 | 关闭 |
| DD-05 | L1 | Esc | 关闭 |
| DD-06 | L1 | disabled | 不打开 |
| DD-07 | L1 | 受控 open=false | 关 |
| DD-08 | L1 | placement | 位置正确 |
| DD-09 | L1 | hover 触发 | 悬停开，离开关 |
| DD-10 | L1 | 一级子菜单（`Children`） | 可展开子项；完整多级 demo 属 P1 |
| DD-11 | L1 | 危险项 | 红色样式（`colorError`） |
| DD-12 | L1 | 复现官方示例「基本」（`basic.tsx`） | hover 触发器开；面板含 3 可点项；选中关并 OnMenuClick(key) |
| DD-13 | L1 | 复现官方示例「额外节点」（`extra.tsx`，5.21.0） | 项尾 extra 快捷键文案次级色可见；点击仍走 OnMenuClick |
| DD-14 | L1 | 复现官方示例「弹出位置」（`placement.tsx`） | 抽测 bottomLeft/topLeft/topRight 三方位，间距 4（±0.5px） |
| DD-15 | L1 | 复现官方示例「箭头」（`arrow.tsx`） | `arrow=true` 时主轴侧箭头可见；`pointAtCenter` 指向触发器中心 |
| DD-16 | L1 | 复现官方示例「其他元素」（`item.tsx`） | divider 线可见；disabled 项不可点不关；其余项可点关 |
| DD-17 | L1 | 复现官方示例「箭头指向」（`arrow-center.tsx`） | `arrow={pointAtCenter:true}` 箭头对中，方位仍对 |
| DD-18 | L1 | 复现官方示例「触发方式」（`trigger.tsx`） | click 模式点 toggle；hover 模式悬停开离开关 |
| DD-19 | L1 | 复现官方示例「触发事件」（`event.tsx`） | `menu.onClick` 收到 key；面板选中后关（source=menu） |
| DD-19a | L1 | 复现「菜单隐藏方式」（`overlay-open.tsx`）**P0** | 输入 `SetOpen(true)` 受控开 + `SetOnOpenChange/SetOnMenuClick`；选可点项回调 `OnMenuClick(key)` + `OnOpenChange(false, menu)`（显示态以回写 `SetOpen(false)` 为准）；可见谓词开时面板可见、回写关后消失，点 disabled/divider 不关不断言 |
| DD-19b | L1 | 复现「右键菜单」（`context-menu.tsx`）**P0** | `contextMenu` 触发可开；外点/Esc 可关 |
| DD-19c | L1 | 复现「多级菜单」（`sub-menu.tsx`）**P0 仅一级** | 一级 `Children` 可展；二级以下不测（P1） |
| DD-20 | L2 | 读取 §6.2 关键尺寸/间距 | pad 横 12/纵 5、间距 4、圆角 8（±0.5px，箭头 ±1px） |
| DD-21 | L2 | 默认皮颜色 | 面板底+边走 Token；danger 项 `colorError`；无硬编码品牌色 |
| DD-22 | L2 | disabled 外观 | 触发器禁用皮不打开；disabled 项无 hover 高亮不可点 |
| DD-23 | L1 | 键盘/焦点主路径 | 触发器 Tab 聚焦 ring 可见；click 模式 Enter/Space 切换；Esc 关并回焦 |
| DD-24 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| DD-25 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| DD-26 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
NewDropdown(triggerLabel string, items ...MenuItem) *Dropdown

// 菜单
SetItems(...MenuItem) / Items 字段
// MenuItem: Key, Label, Disabled, Divider, Danger, Extra, Icon, Children []MenuItem

// 触发器
SetTriggerLabel(string)          // 默认文本触发（Button/链接皮）
SetTrigger(core.Node)            // 自定义触发节点（可选）
SetTriggerModes(...DropdownTrigger)  // hover | click | contextMenu；可多选
// 别名 SetTrigger(mode) 单模式可接受

// 浮层
SetPlacement(DropdownPlacement)  // bottomLeft 默认；含 top/bottom/left/right 12 向
SetArrow(bool) / SetArrowConfig(show, pointAtCenter bool)
SetAutoAdjustOverflow(bool)      // 默认 true → AnchoredPopup flip/shift
SetOpen(bool)                    // 受控 open
SetDefaultOpen(bool)             // 非受控初值
SetOnOpenChange(func(open bool, source DropdownOpenSource))  // trigger | menu
SetOnMenuClick(func(key string)) // 菜单项点击（antd menu.onClick）

// 状态
SetDisabled(bool)

// 主题 / a11y / 挂树
SetTheme(*Theme) / Theme 字段 / SetFace
SetAriaLabel(string)
Node() core.Node
Popup() *primitive.AnchoredPopup  // 测试 / 高级宿主
IsOpen() bool
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Disabled | false |
| Placement | `bottomLeft` |
| Trigger | `[hover]`（antd 默认；移动端语义在桌面仍实现 hover） |
| Arrow | false / 不显示 |
| AutoAdjustOverflow | true |
| Open | false；未 `SetOpen` 前为非受控 |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
Trigger（Button/链接/自定义节点，role=button）
  └─ Portal（getPopupContainer 宿主，默认根树）
       └─ AnchoredPopup（placement 12 向 + autoAdjustOverflow flip/shift，间距 4）
            ├─ arrow?（pointAtCenter 对中）
            └─ Menu（vertical / selectable=false Override；P0 一级 Children）
                 ├─ item Pressable（hover 底 + danger/error 色 + extra 次级文案）
                 ├─ divider（colorSplit 线）
                 └─ submenu（一级：hover/点父项展子列表；二级以下 P1）
```

- 组合 `ui/primitive` + `ui/core` + `kit.Menu` 项渲染，禁止第二套事件/帧循环。
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token；`destroyOnHidden=true` 时关后销毁面板节点。
- 命中区域与布局盒一致（`hit == layout == paint`）；面板最小宽 160 防挤扁（FAQ #43025 用 max-content 语义）。
- 动画跟随 Host Tick；尊重 reduced-motion（P0 瞬时）。

### 6.12 完成定义（DoD）

同时满足即可宣布 **Dropdown 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/dropdown.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Dropdown 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
