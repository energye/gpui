# Drawer 抽屉
> 来源：[Ant Design 6.5.x Drawer](https://ant.design/components/drawer)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：反馈（Feedback）  
> 说明：屏幕边缘滑出的浮层面板。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

屏幕边缘滑出的浮层面板。

**Drawer** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基础抽屉 | 复现「基础抽屉」视觉与布局 |
| 自定义位置 | placement 方位 |
| 可调整大小 | 不同 size 档位 |
| 加载中 | loading 指示与防重复 |
| 额外操作 | 复现「额外操作」视觉与布局 |
| 渲染在当前 DOM | 复现「渲染在当前 DOM」视觉与布局 |
| 抽屉表单 | 复现「抽屉表单」视觉与布局 |
| 信息预览抽屉 | 复现「信息预览抽屉」视觉与布局 |
| 多层抽屉 | 复现「多层抽屉」视觉与布局 |
| 预设宽度 | 复现「预设宽度」视觉与布局 |
| 遮罩 | mask 层 |
| 关闭按钮位置 | placement 方位 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `bodyStyle`

- **说明**：抽屉内容区域样式，请使用 `styles.body` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `classNames`

- **说明**：用于自定义 Drawer 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `closable`

- **说明**：是否显示关闭按钮。可通过 `placement` 配置其位置
- **类型**：boolean | { closeIcon?: React.ReactNode; disabled?: boolean; placement?: 'start' | 'end' }
- **默认值**：true
- **版本**：placement: 5.28.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `start` | 逻辑起始侧 |
  | `end` | 逻辑结束侧 |

#### `contentWrapperStyle`

- **说明**：抽屉包裹层样式，请使用 `styles.wrapper` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `drawerStyle`

- **说明**：抽屉面板样式，请使用 `styles.section` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `extra`

- **说明**：抽屉右上角的操作区域
- **类型**：ReactNode
- **默认值**：-
- **版本**：4.17.0

#### `footer`

- **说明**：抽屉的页脚
- **类型**：ReactNode
- **默认值**：-

#### `footerStyle`

- **说明**：抽屉底部样式，请使用 `styles.footer` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `getContainer`

- **说明**：指定 Drawer 挂载的节点，**并在容器内展现**，`false` 为挂载在当前位置
- **类型**：HTMLElement | () => HTMLElement | Selectors | false
- **默认值**：body

#### `headerStyle`

- **说明**：抽屉头部的样式，请使用 `styles.header` 替换
- **类型**：CSSProperties
- **默认值**：-

#### `height`

- **说明**：高度，在 `placement` 为 `top` 或 `bottom` 时使用，请使用 `size` 替换
- **类型**：string | number
- **默认值**：378
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `placement` | 官方取值 `placement` |
  | `top` | 上方 |
  | `bottom` | 下方 |
  | `size` | 官方取值 `size` |

#### `keyboard`

- **说明**：是否支持键盘 esc 关闭
- **类型**：boolean
- **默认值**：true

#### `loading`

- **说明**：显示骨架屏
- **类型**：boolean
- **默认值**：false
- **版本**：5.17.0

#### `mask`

- **说明**：遮罩效果
- **类型**：boolean | `{ enabled?: boolean, blur?: boolean, closable?: boolean }`
- **默认值**：true
- **版本**：mask.closable: 6.3.0

#### `maskStyle`

- **说明**：抽屉遮罩样式，请使用 `styles.mask` 替代
- **类型**：CSSProperties
- **默认值**：-

#### `maxSize`

- **说明**：可拖拽的最大尺寸（宽度或高度，取决于 `placement`）
- **类型**：number
- **默认值**：-
- **版本**：6.0.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `placement` | 官方取值 `placement` |

#### `placement`

- **说明**：抽屉的方向
- **类型**：`top` | `right` | `bottom` | `left`
- **默认值**：`right`
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `top` | 上方 |
  | `right` | 右侧 |
  | `bottom` | 下方 |
  | `left` | 左侧 |

#### `push`

- **说明**：多层 Drawer 的推动行为，默认下层偏移 180
- **类型**：boolean | { distance: string | number }
- **默认值**：{ distance: 180 }
- **版本**：4.5.0+

#### `resizable`

- **说明**：是否启用拖拽改变尺寸
- **类型**：boolean | [ResizableConfig](#resizableconfig)
- **默认值**：-
- **版本**：boolean: 6.1.0

#### `rootStyle`

- **说明**：可用于设置 Drawer 最外层容器的样式，和 `style` 的区别是作用节点包括 `mask`
- **类型**：CSSProperties
- **默认值**：-

#### `size`

- **说明**：预设抽屉宽度（或高度），default `378px` 和 large `736px`，或自定义数字
- **类型**：'default' | 'large' | number | string
- **默认值**：'default'
- **版本**：4.17.0, string: 6.2.0
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `default` | 默认中性外观 |
  | `large` | 大尺寸（更高/更大字号/更宽内边距） |

#### `style`

- **说明**：Drawer 面板的样式，如需仅配置 body 部分，请使用 `styles.body`
- **类型**：CSSProperties
- **默认值**：-

#### `styles`

- **说明**：用于自定义 Drawer 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props })=> Record
- **默认值**：-

#### `title`

- **说明**：标题
- **类型**：ReactNode
- **默认值**：-

#### `width`

- **说明**：宽度，请使用 `size` 替换
- **类型**：string | number
- **默认值**：378
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `size` | 官方取值 `size` |

#### `zIndex`

- **说明**：设置 Drawer 的 `z-index`
- **类型**：number
- **默认值**：1000
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `z-index` | 官方取值 `z-index` |

#### `onClose`

- **说明**：点击遮罩层或左上角叉或取消按钮的回调
- **类型**：function(e)
- **默认值**：-

#### `onResizeStart`

- **说明**：开始拖拽调整大小时的回调
- **类型**：() => void
- **默认值**：-
- **版本**：6.0.0

#### `onResize`

- **说明**：拖拽调整大小时的回调
- **类型**：(size: number) => void
- **默认值**：-
- **版本**：6.0.0

#### `onResizeEnd`

- **说明**：结束拖拽调整大小时的回调
- **类型**：() => void
- **默认值**：-
- **版本**：6.0.0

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

抽屉从父窗体边缘滑入，覆盖住部分父窗体内容。用户在抽屉内操作时不必离开当前任务，操作完成后，可以平滑地回到原任务。

- 当需要一个附加的面板来控制父窗体内容，这个面板在需要时呼出。比如，控制界面展示样式，往界面中添加内容。
- 当需要在当前任务流中插入临时任务，创建或预览附加内容。比如展示协议条款，创建子对象。

> 开发者注意事项：
>
> 自 `5.17.0` 版本，我们提供了 `loading` 属性，内置 Spin 组件作为加载状态，但是自 `5.18.0` 版本开始，我们修复了设计失误，将内置的 Spin 组件替换成了 Skeleton 组件，同时收窄了 `loading` api 的类型范围，只能接收 boolean 类型。

### 2.2 核心功能（按官方示例拆解）

1. **基础抽屉**（`basic-right.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **自定义位置**（`placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **可调整大小**（`resizable.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **加载中**（`loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **额外操作**（`extra.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **渲染在当前 DOM**（`render-in-current.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **抽屉表单**（`form-in-drawer.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **信息预览抽屉**（`user-profile.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **多层抽屉**（`multi-level-drawer.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **预设宽度**（`size.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **遮罩**（`mask.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **关闭按钮位置**（`closable-placement.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `open` | 受控显隐 | Drawer 是否可见 |
| `loading` | 加载中 | 显示骨架屏 |
| `destroyOnHidden` | 隐藏销毁 | 关闭时销毁 Drawer 里的子元素 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基础抽屉 | `basic-right.tsx` | 否 |
| 自定义位置 | `placement.tsx` | 否 |
| 可调整大小 | `resizable.tsx` | 否 |
| 加载中 | `loading.tsx` | 否 |
| 额外操作 | `extra.tsx` | 否 |
| 渲染在当前 DOM | `render-in-current.tsx` | 否 |
| 抽屉表单 | `form-in-drawer.tsx` | 否 |
| 信息预览抽屉 | `user-profile.tsx` | 否 |
| 多层抽屉 | `multi-level-drawer.tsx` | 否 |
| 预设宽度 | `size.tsx` | 否 |
| 遮罩 | `mask.tsx` | 否 |
| 关闭按钮位置 | `closable-placement.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| ConfigProvider | `config-provider.tsx` | 是 |
| 无遮罩 | `no-mask.tsx` | 是 |
| _InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| 滚动锁定调试 | `scroll-debug.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |
| 语义结构调试 | `_semantic.tsx` | 是 |

### 2.7 组合关系

- **依赖等级**：L3（浮层：Portal 侧滑面板 + mask + z-index 定位）。
- **等谁**：浮层定位（Portal/z-index 栈）、Button/Input/Form（抽屉内表单与操作区）、Skeleton（`loading` 骨架屏）。
- **文件归属**：`ui/kit/drawer/`。
- **组合**：多层 Drawer 经 `push` 推移；Modal/Drawer 内浮层注意挂载容器。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| afterOpenChange | 切换抽屉时动画结束后的回调 | function(open) | - | ~~bodyStyle~~ | 抽屉内容区域样式，请使用 `styles.body` 替代 | CSSProperties | - | - | × |
| className | Drawer 容器外层 className 设置，如果需要设置最外层，请使用 rootClassName | string | - | classNames | 用于自定义 Drawer 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), string> | - | closable | 是否显示关闭按钮。可通过 `placement` 配置其位置 | boolean \| { closeIcon?: React.ReactNode; disabled?: boolean; placement?: 'start' \| 'end' } | true | placement: 5.28.0 | 5.15.0，placement: 6.1.1 |
| ~~contentWrapperStyle~~ | 抽屉包裹层样式，请使用 `styles.wrapper` 替代 | CSSProperties | - | - | × |
| ~~destroyOnClose~~ | 关闭时销毁 Drawer 里的子元素 | boolean | false | ~~destroyInactivePanel~~ | 关闭时销毁 Drawer 里的子元素，请使用 `destroyOnHidden` 替代 | boolean | false | - | × |
| destroyOnHidden | 关闭时销毁 Drawer 里的子元素 | boolean | false | 5.25.0 | × |
| ~~drawerStyle~~ | 抽屉面板样式，请使用 `styles.section` 替代 | CSSProperties | - | - | × |
| extra | 抽屉右上角的操作区域 | ReactNode | - | 4.17.0 | × |
| footer | 抽屉的页脚 | ReactNode | - | ~~footerStyle~~ | 抽屉底部样式，请使用 `styles.footer` 替代 | CSSProperties | - | - | × |
| forceRender | 预渲染 Drawer 内元素 | boolean | false | focusable | 抽屉内焦点管理的配置 | `{ trap?: boolean, focusTriggerAfterClose?: boolean }` | - | 6.2.0 | 6.4.0 |
| getContainer | 指定 Drawer 挂载的节点，**并在容器内展现**，`false` 为挂载在当前位置 | HTMLElement \| () => HTMLElement \| Selectors \| false | body | ~~headerStyle~~ | 抽屉头部的样式，请使用 `styles.header` 替换 | CSSProperties | - | ~~height~~ | 高度，在 `placement` 为 `top` 或 `bottom` 时使用，请使用 `size` 替换 | string \| number | 378 | keyboard | 是否支持键盘 esc 关闭 | boolean | true | loading | 显示骨架屏 | boolean | false | 5.17.0 | × |
| mask | 遮罩效果 | boolean \| `{ enabled?: boolean, blur?: boolean, closable?: boolean }` | true | mask.closable: 6.3.0 | 6.0.0，mask.closable: 6.3.0 |
| ~~maskClosable~~ | 点击蒙层是否允许关闭 | boolean | true | ~~maskStyle~~ | 抽屉遮罩样式，请使用 `styles.mask` 替代 | CSSProperties | - | - | × |
| maxSize | 可拖拽的最大尺寸（宽度或高度，取决于 `placement`） | number | - | 6.0.0 | × |
| open | Drawer 是否可见 | boolean | false | placement | 抽屉的方向 | `top` \| `right` \| `bottom` \| `left` | `right` | push | 用于设置多层 Drawer 的推动行为 | boolean \| { distance: string \| number } | { distance: 180 } | 4.5.0+ | × |
| resizable | 是否启用拖拽改变尺寸 | boolean \| [ResizableConfig](#resizableconfig) | - | boolean: 6.1.0 | × |
| rootStyle | 可用于设置 Drawer 最外层容器的样式，和 `style` 的区别是作用节点包括 `mask` | CSSProperties | - | size | 预设抽屉宽度（或高度），default `378px` 和 large `736px`，或自定义数字 | 'default' \| 'large' \| number \| string | 'default' | 4.17.0, string: 6.2.0 | × |
| style | Drawer 面板的样式，如需仅配置 body 部分，请使用 `styles.body` | CSSProperties | - | styles | 用于自定义 Drawer 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props })=> Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | title | 标题 | ReactNode | - | ~~width~~ | 宽度，请使用 `size` 替换 | string \| number | 378 | zIndex | 设置 Drawer 的 `z-index` | number | 1000 | onClose | 点击遮罩层或左上角叉或取消按钮的回调 | function(e) | - | drawerRender | 自定义渲染抽屉 | (node: ReactNode) => ReactNode | - | 5.18.0 | × |

### ResizableConfig

| 参数          | 说明                     | 类型                   | 默认值 | 版本  |
| ------------- | ------------------------ | ---------------------- | ------ | ----- |
| onResizeStart | 开始拖拽调整大小时的回调 | () => void             | -      | 6.0.0 |
| onResize      | 拖拽调整大小时的回调     | (size: number) => void | -      | 6.0.0 |
| onResizeEnd   | 结束拖拽调整大小时的回调 | () => void             | -      | 6.0.0 |

### 导入方式

```js
import { Drawer } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `afterOpenChange` | 切换抽屉时动画结束后的回调 | function(open) | - | — |
| `bodyStyle` | 抽屉内容区域样式，请使用 `styles.body` 替代 | CSSProperties | - | - |
| `className` | Drawer 容器外层 className 设置，如果需要设置最外层，请使用 rootClassName | string | - | — |
| `classNames` | 用于自定义 Drawer 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `closable` | 是否显示关闭按钮。可通过 `placement` 配置其位置 | boolean \| { closeIcon?: React.ReactNode; disabled?: boolean; placement?: 'start' \| 'end' } | true | placement: 5.28.0 |
| `contentWrapperStyle` | 抽屉包裹层样式，请使用 `styles.wrapper` 替代 | CSSProperties | - | - |
| `destroyOnClose` | 关闭时销毁 Drawer 里的子元素 | boolean | false | — |
| `destroyInactivePanel` | 关闭时销毁 Drawer 里的子元素，请使用 `destroyOnHidden` 替代 | boolean | false | - |
| `destroyOnHidden` | 关闭时销毁 Drawer 里的子元素 | boolean | false | 5.25.0 |
| `drawerStyle` | 抽屉面板样式，请使用 `styles.section` 替代 | CSSProperties | - | - |
| `extra` | 抽屉右上角的操作区域 | ReactNode | - | 4.17.0 |
| `footer` | 抽屉的页脚 | ReactNode | - | — |
| `footerStyle` | 抽屉底部样式，请使用 `styles.footer` 替代 | CSSProperties | - | - |
| `forceRender` | 预渲染 Drawer 内元素 | boolean | false | — |
| `focusable` | 抽屉内焦点管理的配置 | `{ trap?: boolean, focusTriggerAfterClose?: boolean }` | - | 6.2.0 |
| `getContainer` | 指定 Drawer 挂载的节点，**并在容器内展现**，`false` 为挂载在当前位置 | HTMLElement \| () => HTMLElement \| Selectors \| false | body | — |
| `headerStyle` | 抽屉头部的样式，请使用 `styles.header` 替换 | CSSProperties | - | — |
| `height` | 高度，在 `placement` 为 `top` 或 `bottom` 时使用，请使用 `size` 替换 | string \| number | 378 | — |
| `keyboard` | 是否支持键盘 esc 关闭 | boolean | true | — |
| `loading` | 显示骨架屏 | boolean | false | 5.17.0 |
| `mask` | 遮罩效果 | boolean \| `{ enabled?: boolean, blur?: boolean, closable?: boolean }` | true | mask.closable: 6.3.0 |
| `maskClosable` | 点击蒙层是否允许关闭 | boolean | true | — |
| `maskStyle` | 抽屉遮罩样式，请使用 `styles.mask` 替代 | CSSProperties | - | - |
| `maxSize` | 可拖拽的最大尺寸（宽度或高度，取决于 `placement`） | number | - | 6.0.0 |
| `open` | Drawer 是否可见 | boolean | false | — |
| `placement` | 抽屉的方向 | `top` \| `right` \| `bottom` \| `left` | `right` | — |
| `push` | 用于设置多层 Drawer 的推动行为 | boolean \| { distance: string \| number } | { distance: 180 } | 4.5.0+ |
| `resizable` | 是否启用拖拽改变尺寸 | boolean \| [ResizableConfig](#resizableconfig) | - | boolean: 6.1.0 |
| `rootStyle` | 可用于设置 Drawer 最外层容器的样式，和 `style` 的区别是作用节点包括 `mask` | CSSProperties | - | — |
| `size` | 预设抽屉宽度（或高度），default `378px` 和 large `736px`，或自定义数字 | 'default' \| 'large' \| number \| string | 'default' | 4.17.0, string: 6.2.0 |
| `style` | Drawer 面板的样式，如需仅配置 body 部分，请使用 `styles.body` | CSSProperties | - | — |
| `styles` | 用于自定义 Drawer 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props })=> Record | - | — |
| `title` | 标题 | ReactNode | - | — |
| `width` | 宽度，请使用 `size` 替换 | string \| number | 378 | — |
| `zIndex` | 设置 Drawer 的 `z-index` | number | 1000 | — |
| `onClose` | 点击遮罩层或左上角叉或取消按钮的回调 | function(e) | - | — |
| `drawerRender` | 自定义渲染抽屉 | (node: ReactNode) => ReactNode | - | 5.18.0 |
| `onResizeStart` | 开始拖拽调整大小时的回调 | () => void | - | 6.0.0 |
| `onResize` | 拖拽调整大小时的回调 | (size: number) => void | - | 6.0.0 |
| `onResizeEnd` | 结束拖拽调整大小时的回调 | () => void | - | 6.0.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Drawer** 的验收清单：

1. **配置面**：覆盖 §6.8 P0+P1 字段（与 §6.8 打架以 §6.8 为准）；P1 必须实现且命名与官网一致。
2. **视觉态**：default / hover / active / focus / disabled / loading。
3. **尺寸态**：small / medium / large（适用者）。
4. **受控/非受控**：value+onChange 与 defaultValue。
5. **数据驱动**：options / items / columns / treeData / fileList 等。
6. **无障碍**：焦点、角色、键盘、读屏。
7. **RTL**：placement / orientation 镜像。
8. **浮层**：z-index、挂载容器、遮挡、滚动。
9. **性能**：虚拟列表、防抖、减少重绘。
10. **主题**：Token 化；支持 reduced-motion。
11. **示例矩阵**：§6.8 P0+P1 示例均需可复现（官方非 debug 一个不少）。
12. **弹层专项**：autoAdjustOverflow、点击外部关闭、destroyOnHidden。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/drawer
- 中文文档：https://ant.design/components/drawer-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/drawer
- 驱动 gpui kit：`drawer`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Drawer** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/drawer/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Drawer）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 开合、遮罩/Esc、placement、确认/取消主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Drawer）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：屏幕边缘滑出的浮层面板。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 默认 width（`size=default` / 未设左右） | **378** | `DEFAULT_SIZE`；`size=large`→**736**，数字/`"378"`→该值 |
| 默认 height（top/bottom） | **378** | 同上主轴语义；`width/height` 已弃用→`size` |
| large size | **736** | `size='large'` 预设（源码 `Drawer.tsx`） |
| 字符串 `size`（百分比/vw） | 按容器解析 | antd 透传 CSS；kit **P1**（需容器度量，见 §6.8） |
| header padding | **16 24** | `padding` + `paddingLG`（`style/index.ts` header） |
| body padding | **24** | `paddingLG`（`style/index.ts` body） |
| footer padding | **纵 8 横 16** | `footerPaddingBlock=paddingXS` + `footerPaddingInline=padding` |
| 拖拽条 `draggerSize` | **4** | 组件 Token `draggerSize` |
| 多层推移 `push.distance` | **180** | 默认 `{distance:180}`；见 §6.8 P0 降级 |
| 遮罩 blur | `blur(4px)` | `mask-blur`；kit **P1**（无 backdrop 时降级纯色 mask，见 §6.8） |
| 标题字号 | **16** | `fontSizeLG` / 回落 |
| 字号 middle | **14** | `fontSize` |
| 圆角 | **0** | Drawer 贴边面板，非浮动卡片 |
| 边框线宽 | **1** | `lineWidth` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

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

下列为 **P0 产品关键配置**（完整能力以 §3 / 官方 API 为准）。分类：**反馈**。

| 配置 | 说明 | 类型（Go kit） | 默认 |
| --- | --- | --- | --- |
| `open` | Drawer 是否可见 | `bool` | `false` |
| `title` | 标题 / dialog 可访问名 | `string` | `""` |
| `placement` | 抽屉方向 | `DrawerPlacementTop/Right/Bottom/Left` | `right` |
| `size` | 预设或自定义主轴尺寸（**P0**：`default=378` / `large=736` / 数字 px；字符串百分比/vw 为 **P1**） | `DrawerSizeDefault/Large` + `SetSizePx` | `default=378` |
| `loading` | 内容区骨架屏 | `bool`，Ticker 驱动 | `false` |
| `closable` | 头部关闭按钮（含 `placement=start/end` 位置） | `bool` | `true` |
| `mask` | 是否显示遮罩（**P0**）；`blur` 为 **P1**（不支持时降级纯色 `colorBgMask`） | `bool` | `true` |
| `maskClosable` | 点击遮罩是否关闭 | `bool` | `true` |
| `keyboard` | Esc 是否关闭 | `bool` | `true` |
| `destroyOnHidden` | 关闭后卸载 body 子树 | `bool` | `false` |
| `extra` | 标题栏右侧操作区 | `core.Node` | `nil` |
| `footer` | 底栏 | `core.Node` | `nil` |
| `resizable` + `maxSize` | 拖拽边缘改主轴尺寸；`maxSize` 为拖拽上限钳制（**P0**，`SetResizeBounds`；不设=无上限） | `bool` + resize callbacks | `false` |
| `push` | 多层 Drawer 推移（**P0**：默认下层偏移 `distance=180`；**降级二选一**：不支持推移时层叠不推移亦算过） | `bool`\|`{distance}` | `{distance:180}` |
| `focusable.trap` | 焦点捕获（**P0**：open 进 panel、Esc 关、关后回触发器；**降级二选一**：不支持 Trap 时至少 Esc+mask 可关） | `bool` | `true` |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
closed ── open ──► 侧滑 panel + mask
             ├── close / Esc / mask ──► onClose
             ├── placement 四边 ──► 主轴尺寸 width/height
             ├── loading ──► body skeleton + Ticker
             ├── resizable drag ──► size 更新 + onResize（`maxSize` 钳制上限）
             ├── push ──► 多层下层偏移 180（或层叠降级）
             ├── focusable.trap ──► 焦点进 panel / 关后回触发器（或 Esc+mask 降级）
             └── destroyOnHidden ──► body 卸载
```

\*默认 width=378。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| DRW-S1 | open=true | 可见 |
| DRW-S2 | onClose 路径 | 关闭 |
| DRW-S3 | placement=top/right/bottom/left | 从对应边缘出；top/bottom 使用 height |
| DRW-S4 | maskClosable=false | 点 mask 不关 |
| DRW-S5 | Esc | keyboard=true 时关闭 |
| DRW-S6 | 默认宽 | 378 |
| DRW-S7 | footer | 底栏可见 |
| DRW-S8 | destroyOnHidden | 卸载子树 |
| DRW-S9 | loading=true | body 显示骨架屏，Ticker 驱动 |
| DRW-S10 | resizable=true | 拖拽边缘改变主轴尺寸并触发回调（`maxSize` 钳制） |
| DRW-S11 | push 多层 | 下层偏移约 180；层叠不推移降级亦可 |
| DRW-S12 | focusable.trap | open 焦点进 panel，关后回触发器；降级至少 Esc+mask 可关 |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| mask | `colorBgMask` 半透明；`blur(4px)` 无 backdrop 时降级纯色 mask（P1） |
| panel | 容器底 + 阴影；贴边面板圆角 0；**默认宽 378**，`large=736`，数字 px 可调 |
| resizable 拖拽条 | 边缘拖拽条宽 **4**（`draggerSize`），拖拽改主轴尺寸，`maxSize` 钳制上限 |
| push 多层 | 下层偏移 **180**（`distance`）；不支持推移时层叠不推移亦可 |
| open/close | 侧滑动画可关 / reduced-motion；P0 瞬时切换 |
| header | 标题 16 + 内边距 16×24；`closable=false` 时无关闭按钮 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 面板 `role=dialog` |
| 命名 | 每屉名=title（title 为空测试失败，可 `SetAriaLabel` 覆盖） |
| 键盘 | Esc 关闭（`keyboard=true`）；Tab 在 panel 内循环（`focusable.trap`，降级至少 Esc+mask 可关） |
| 焦点环 | 关闭按钮/extra 操作聚焦时 ring 可见；打开焦点进 panel，关闭回触发器 |
| 遮罩 | `mask=true` 朗读模态遮罩；`maskClosable=false` 时点 mask 不关 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| open/placement/closable/keyboard/destroyOnHidden 主路径 | **对等** | P0 L1 |
| `size` 数字 px（default=378/large=736） | **对等** | P0 L1+L2 |
| `size` 字符串百分比/vw（如 `size.tsx` 百分比行） | **映射**：需容器度量，P0+P1 全保 default/large/数字/百分比/vw | P1 |
| `mask.blur(4px)` 真实模糊 | **降级**：无 backdrop 时纯色 `colorBgMask`，模糊 P1 | P0 降级 / P1 完整 |
| resizable 拖拽 + `maxSize` 钳制 + push 180 推移 | **对等**（推移不支持时层叠降级） | P0 L1 |
| `getContainer=false`/渲染在当前 DOM | **映射**：浏览器 DOM 挂载语义，桌面容器内裁剪本阶段一次做完 | P1 |
| `closable.placement=start/end` 位置切换 | **P1 必做**（默认可关 + start/end 切换全做） | P1 |
| 尺寸/色 Token（§6.2） | **对等** | P0 L2 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `loading` | 必须（body 骨架 `Skeleton active paragraph rows=5`，见 `DrawerPanel.tsx`） |
| `size` | **P0**：`default=378` / `large=736` / 数字 px 必须；字符串百分比/vw 为 **P1**（需容器度量） |
| `mask` | **P0**：`enabled/closable` 必须；`blur(4px)` 为 **P1**（无 backdrop 降级纯色 mask） |
| `open` | 必须 |
| `title` | 必须 |
| `placement` | top / right / bottom / left 必须 |
| `closable` / `maskClosable` / `keyboard` | 关闭路径必须 |
| `destroyOnHidden` | 关闭卸载 body 必须 |
| `extra` / `footer` | 标题栏额外操作与底栏必须（footer 纵 8 横 16，见 §6.2.1） |
| `resizable` + `maxSize` | 可调整大小主路径 + 上限钳制必须（`SetResizeBounds`；`maxSize` 未设=无上限） |
| `push` | **P0**：默认 `distance=180` 多层推移；**降级二选一**：层叠不推移亦算过 |
| `focusable.trap` / `focusTriggerAfterClose` | **P0**：进 panel + Esc + 回触发器；**降级二选一**：无 Trap 时至少 Esc+mask 可关 |
| 官方主路径示例 | 基础抽屉、自定义位置、可调整大小、加载中、额外操作、抽屉表单、信息预览抽屉 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | 最低要求 |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| 动画像素级 / 复杂虚拟列表 | P1 必做 |
| 浏览器-only API 或桌面无等价项 | 单测 Skip 写清平台原因 |
| debug 示例 | 不验收（仅参考） |
| `getContainer=false` / 渲染在当前 DOM | 浏览器 DOM 挂载语义，桌面容器内裁剪本阶段一次做完 |
| `size` 字符串百分比/vw | **P1**：需容器度量，P0+P1 全保 default/large/数字/百分比/vw |
| `mask.blur` | **P1**：`backdrop blur(4px)`，不支持时降级纯色 mask |
| 关闭按钮位置 `closable.placement` | **P1**：`start/end` 位置切换（默认 start 可关 + end 切换全做） |
| 其余示例 | 多层抽屉（P0 行為見 `push`，动画像素级 P1）, 预设宽度字符串/百分比/vw（P1）, 遮罩 blur（P1） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestDrawer_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Drawer 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| DRW-01 | L1 | NewDrawer 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| DRW-02 | L1 | open=true | 可见 |
| DRW-03 | L1 | onClose 路径 | 关闭 |
| DRW-04 | L1 | placement=top/right/bottom/left | 面板出现在对应边缘；top/bottom 使用 height |
| DRW-05 | L1 | maskClosable=false | 点 mask 不关 |
| DRW-06 | L1 | Esc | keyboard=true 关闭；keyboard=false 不关闭 |
| DRW-07 | L1 | 默认宽 | 378 |
| DRW-08 | L1 | footer | 底栏可见 |
| DRW-09 | L1 | destroyOnHidden | 卸载子树 |
| DRW-10 | L1 | 复现官方示例「基础抽屉」（`basic-right.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-11 | L1 | 复现官方示例「自定义位置」（`placement.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-12 | L1 | 复现官方示例「可调整大小」（`resizable.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-13 | L1 | 复现官方示例「加载中」（`loading.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-14 | L1 | 复现官方示例「额外操作」（`extra.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-15 | P1 | 复现官方示例「渲染在当前 DOM」（`render-in-current.tsx`） | 桌面容器内裁剪本阶段一次做完 |
| DRW-16 | L1 | 复现官方示例「抽屉表单」（`form-in-drawer.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-17 | L1 | 复现官方示例「信息预览抽屉」（`user-profile.tsx`） | 交互与主视觉符合文档；无控制台级错误 |
| DRW-18 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| DRW-19 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| DRW-20 | L2 | loading 骨架色与动效 | 走 Theme Token；Ticker 驱动，不静止空转 |
| DRW-21 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| DRW-22 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| DRW-23 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| DRW-24 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```go
type DrawerPlacement string
const (
    DrawerPlacementTop DrawerPlacement = "top"
    DrawerPlacementRight DrawerPlacement = "right"
    DrawerPlacementBottom DrawerPlacement = "bottom"
    DrawerPlacementLeft DrawerPlacement = "left"
)

type DrawerSize string
const (
    DrawerSizeDefault DrawerSize = "default" // 378
    DrawerSizeLarge DrawerSize = "large"     // 736
)

func NewDrawer(title string) *Drawer
func (d *Drawer) Node() core.Node
func (d *Drawer) SetOpen(open bool)
func (d *Drawer) SetTitle(title string)
func (d *Drawer) SetContent(n core.Node)
func (d *Drawer) SetExtra(n core.Node)
func (d *Drawer) SetFooter(n core.Node)
func (d *Drawer) SetPlacement(p DrawerPlacement)
func (d *Drawer) SetSize(s DrawerSize)
func (d *Drawer) SetSizePx(px float64)
func (d *Drawer) SetLoading(v bool)
func (d *Drawer) SetClosable(v bool)
func (d *Drawer) SetMask(v bool)
func (d *Drawer) SetMaskClosable(v bool)
func (d *Drawer) SetKeyboard(v bool)
func (d *Drawer) SetDestroyOnHidden(v bool)
func (d *Drawer) SetResizable(v bool)
func (d *Drawer) SetResizeBounds(min, max float64)
func (d *Drawer) SetPadding(px float64)
func (d *Drawer) SetPaddingInsets(p primitive.EdgeInsets)
func (d *Drawer) SetFace(face text.Face)
func (d *Drawer) SetTheme(th *core.Theme)
func (d *Drawer) AttachTicker(t *core.Tree)
func (d *Drawer) Tick(dt float64) bool

// 回调字段
OnClose func()
OnOpenChange func(open bool)
AfterOpenChange func(open bool)
OnResizeStart func()
OnResize func(size float64)
OnResizeEnd func()

// 兼容旧名：SetWidth/SetHeight 作为 SetSizePx 的数字别名；不再作为主 API。
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Open | false |
| Placement | right |
| Size | default = 378 |
| Large size | 736 |
| Loading | false |
| Closable | true |
| Mask | true |
| MaskClosable | true |
| Keyboard | true |
| DestroyOnHidden | false |
| Padding | 24 |
| ZIndex | `OverlayZDrawer` |
| 其余 | P1 或对齐 antd 6.5 §3 表 |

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

同时满足即可宣布 **Drawer 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/drawer.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Drawer 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
