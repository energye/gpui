# Modal 对话框
> 来源：[Ant Design 6.5.x Modal](https://ant.design/components/modal)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：反馈（Feedback）  
> 说明：展示一个对话框，提供标题、内容区、操作区。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 控件外观
### 1.1 基础形态

展示一个对话框，提供标题、内容区、操作区。

**Modal** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 异步关闭 | 复现「异步关闭」视觉与布局 |
| 自定义页脚 | 自定义渲染/插槽外观 |
| 遮罩 | mask 层 |
| 加载中 | loading 指示与防重复 |
| 自定义页脚渲染函数 | 自定义渲染/插槽外观 |
| 使用 hooks 获得上下文 | 复现「使用 hooks 获得上下文」视觉与布局 |
| 国际化 | 复现「国际化」视觉与布局 |
| 手动更新和移除 | 复现「手动更新和移除」视觉与布局 |
| 自定义位置 | placement 方位 |
| 自定义页脚按钮属性 | 自定义渲染/插槽外观 |
| 自定义渲染对话框 | 自定义渲染/插槽外观 |
| 自定义模态的宽度 | 自定义渲染/插槽外观 |
| 静态方法 | 复现「静态方法」视觉与布局 |
| 静态确认对话框 | 复现「静态确认对话框」视觉与布局 |
| 销毁确认对话框 | 复现「销毁确认对话框」视觉与布局 |
| 自定义语义结构的样式和类 | 自定义渲染/插槽外观 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `centered`

- **说明**：垂直居中展示 Modal
- **类型**：boolean
- **默认值**：false

#### `classNames`

- **说明**：用于自定义 Modal 组件内部各语义化结构的 class，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `closable`

- **说明**：是否显示右上角的关闭按钮
- **类型**：boolean | [ClosableType](#closabletype)
- **默认值**：true

#### `closeIcon`

- **说明**：自定义关闭图标。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮
- **类型**：ReactNode
- **默认值**：<CloseOutlined />

#### `footer`

- **说明**：底部内容，当不需要默认底部按钮时，可以设为 `footer={null}`
- **类型**：ReactNode | (originNode: ReactNode, extra: { OkBtn: React.FC, CancelBtn: React.FC }) => ReactNode
- **默认值**：(确定取消按钮)
- **版本**：renderFunction: 5.9.0

#### `getContainer`

- **说明**：指定 Modal 挂载的节点，但依旧为全屏展示，`false` 为挂载在当前位置
- **类型**：HTMLElement | () => HTMLElement | Selectors | false
- **默认值**：document.body

#### `keyboard`

- **说明**：是否支持键盘 esc 关闭
- **类型**：boolean
- **默认值**：true

#### `mask`

- **说明**：遮罩效果
- **类型**：boolean | `{enabled: boolean, blur: boolean, closable?: boolean}`
- **默认值**：true
- **版本**：mask.closable: 6.3.0

#### `okType`

- **说明**：确认按钮类型
- **类型**：string
- **默认值**：`primary`

#### `style`

- **说明**：可用于设置浮层的样式，调整浮层位置等
- **类型**：CSSProperties
- **默认值**：-

#### `styles`

- **说明**：用于自定义 Modal 组件内部各语义化结构的行内 style，支持对象或函数
- **类型**：Record | (info: { props }) => Record
- **默认值**：-

#### `loading`

- **说明**：显示骨架屏
- **类型**：boolean
- **默认值**：-
- **版本**：5.18.0

#### `title`

- **说明**：标题
- **类型**：ReactNode
- **默认值**：-

#### `width`

- **说明**：宽度
- **类型**：string | number | [Breakpoint](/components/grid-cn#col)
- **默认值**：520
- **版本**：Breakpoint: 5.23.0

#### `zIndex`

- **说明**：设置 Modal 的 `z-index`
- **类型**：number
- **默认值**：1000
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `z-index` | 官方取值 `z-index` |

#### `onCancel`

- **说明**：点击遮罩层或右上角叉或取消按钮的回调
- **类型**：function(e)
- **默认值**：-

#### `content`

- **说明**：内容
- **类型**：ReactNode
- **默认值**：-

#### `icon`

- **说明**：自定义图标
- **类型**：ReactNode
- **默认值**：<ExclamationCircleFilled />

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

需要用户处理事务，又不希望跳转页面以致打断工作流程时，可以使用 `Modal` 在当前页面正中打开一个浮层，承载相应的操作。

另外当需要一个简洁的确认框询问用户时，可以使用 [`App.useApp`](/components/app-cn/) 封装的语法糖方法。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **异步关闭**（`async.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **自定义页脚**（`footer.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **遮罩**（`mask.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **加载中**（`loading.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
6. **自定义页脚渲染函数**（`footer-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
7. **使用 hooks 获得上下文**（`hooks.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
8. **国际化**（`locale.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
9. **手动更新和移除**（`manual.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
10. **自定义位置**（`position.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
11. **自定义页脚按钮属性**（`button-props.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
12. **自定义渲染对话框**（`modal-render.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
13. **自定义模态的宽度**（`width.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
14. **静态方法**（`static-info.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
15. **静态确认对话框**（`confirm.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
16. **销毁确认对话框**（`confirm-router.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
17. **自定义语义结构的样式和类**（`style-class.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `open` | 受控显隐 | 对话框是否可见 |
| `disabled` | 禁用 | 关闭图标是否禁用 |
| `loading` | 加载中 | 显示骨架屏 |
| `destroyOnHidden` | 隐藏销毁 | 关闭时销毁 Modal 里的子元素 |
| `onCancel` | 取消 | 点击遮罩层或右上角叉或取消按钮的回调 |
| `onOk` | 确定 | 点击确定回调 |
| `afterClose` | 关闭后 | Modal 完全关闭后的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 异步关闭 | `async.tsx` | 否 |
| 自定义页脚 | `footer.tsx` | 否 |
| 遮罩 | `mask.tsx` | 否 |
| 加载中 | `loading.tsx` | 否 |
| 自定义页脚渲染函数 | `footer-render.tsx` | 否 |
| 使用 hooks 获得上下文 | `hooks.tsx` | 否 |
| 国际化 | `locale.tsx` | 否 |
| 手动更新和移除 | `manual.tsx` | 否 |
| 自定义位置 | `position.tsx` | 否 |
| 调试使用 | `dark.tsx` | 是 |
| 自定义页脚按钮属性 | `button-props.tsx` | 否 |
| 自定义渲染对话框 | `modal-render.tsx` | 否 |
| 自定义模态的宽度 | `width.tsx` | 否 |
| 静态方法 | `static-info.tsx` | 否 |
| 静态确认对话框 | `confirm.tsx` | 否 |
| 销毁确认对话框 | `confirm-router.tsx` | 否 |
| 自定义语义结构的样式和类 | `style-class.tsx` | 否 |
| 嵌套弹框 | `nested.tsx` | 是 |
| \_InternalPanelDoNotUseOrYouWillBeFired | `render-panel.tsx` | 是 |
| 控制弹框动画原点 | `custom-mouse-position.tsx` | 是 |
| 线框风格 | `wireframe.tsx` | 是 |
| 组件 Token | `component-token.tsx` | 是 |

### 2.5 实例方法 / Ref

#### 方法

### 为什么 Modal 方法不能获取 context、redux 的内容和 ConfigProvider `locale/prefixCls/theme` 等配置？ {#faq-context-redux}

直接调用 Modal 方法，antd 会通过 `ReactDOM.render` 动态创建新的 React 实体。其 context 与当前代码所在 context 并不相同，因而无法获取 context 信息。

当你需要 context 信息（例如 ConfigProvider 配置的内容）时，可以通过 `Modal.useModal` 方法会返回 `modal` 实体以及 `contextHolder` 节点。将其插入到你需要获取 context 位置即可：

```tsx
const [modal, contextHolder] = Modal.useModal();

return (
  <Context1.Provider value="Ant">
    {/* contextHolder 在 Context1 内，它可以获得 Context1 的 context */}
    {contextHolder}
    <Context2.Provider value="Design">
      {/* contextHolder 在 Context2 外，因而不会获得 Context2 的 context */}
    </Context2.Provider>
  </Context1.Provider>
);
```

**异同**：通过 hooks 创建的 `contextHolder` 必须插入到子元素节点中才会生效，当你不需要上下文信息时请直接调用。

> 可通过 [App 包裹组件](/components/app-cn) 简化 `useModal` 等方法需要手动植入 contextHolder 的问题。

#### 方法

### 静态方法如何设置 prefixCls ？ {#faq-set-prefix-cls}

你可以通过 [`ConfigProvider.config`](/components/config-provider-cn#configproviderconfig-4130) 进行设置。

### 2.6 FAQ

## FAQ

### 为什么 Modal 关闭时，内容不会更新？ {#faq-content-not-update}

Modal 在关闭时会将内容进行 memo 从而避免关闭过程中的内容跳跃。也因此如果你在配合使用 Form 有关闭时重置 `initialValues` 的操作，请通过在 effect 中调用 `resetFields` 来重置。

### 为什么 Modal 方法不能获取 context、redux 的内容和 ConfigProvider `locale/prefixCls/theme` 等配置？ {#faq-context-redux}

直接调用 Modal 方法，antd 会通过 `ReactDOM.render` 动态创建新的 React 实体。其 context 与当前代码所在 context 并不相同，因而无法获取 context 信息。

当你需要 context 信息（例如 ConfigProvider 配置的内容）时，可以通过 `Modal.useModal` 方法会返回 `modal` 实体以及 `contextHolder` 节点。将其插入到你需要获取 context 位置即可：

```tsx
const [modal, contextHolder] = Modal.useModal();

return (
  
    {/* contextHolder 在 Context1 内，它可以获得 Context1 的 context */}
    {contextHolder}
    
      {/* contextHolder 在 Context2 外，因而不会获得 Context2 的 context */}
    
  
);
```

**异同**：通过 hooks 创建的 `contextHolder` 必须插入到子元素节点中才会生效，当你不需要上下文信息时请直接调用。

> 可通过 [App 包裹组件](/components/app-cn) 简化 `useModal` 等方法需要手动植入 contextHolder 的问题。

### 静态方法如何设置 prefixCls ？ {#faq-set-prefix-cls}

你可以通过 [`ConfigProvider.config`](/components/config-provider-cn#configproviderconfig-4130) 进行设置。

### 2.7 组合关系

- **依赖等级**：L3（浮层：居中对话框 + mask + z-index 栈 + ModalHost 命令式管线）。
- **等谁**：浮层定位（Portal/z-index）、Button（页脚 OK/Cancel）、Form（弹窗表单）、Skeleton（`loading` 骨架）。
- **文件归属**：`ui/kit/modal/`。
- **组合**：经 App 上下文消费命令式 `confirm`；嵌套弹框走 ModalHost 层叠。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| afterClose | Modal 完全关闭后的回调 | function | - | - | × |
| cancelButtonProps | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - | - | 6.0.0 |
| cancelText | 取消按钮文字 | ReactNode | `取消` | - | × |
| centered | 垂直居中展示 Modal | boolean | false | - | 5.24.0 |
| classNames | 用于自定义 Modal 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), string> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> | - | - | 5.10.0 |
| closable | 是否显示右上角的关闭按钮 | boolean \| [ClosableType](#closabletype) | true | - | 5.16.0 |
| closeIcon | 自定义关闭图标。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮 | ReactNode | &lt;CloseOutlined /> | - | 5.14.0 |
| confirmLoading | 确定按钮 loading | boolean | false | - | × |
| ~~destroyOnClose~~ | 关闭时销毁 Modal 里的子元素 | boolean | false | - | × |
| destroyOnHidden | 关闭时销毁 Modal 里的子元素 | boolean | false | 5.25.0 | × |
| ~~focusTriggerAfterClose~~ | 对话框关闭后是否需要聚焦触发元素。请使用 `focusable.focusTriggerAfterClose` 替代 | boolean | true | 4.9.0 | × |
| footer | 底部内容，当不需要默认底部按钮时，可以设为 `footer={null}` | ReactNode \| (originNode: ReactNode, extra: { OkBtn: React.FC, CancelBtn: React.FC }) => ReactNode | (确定取消按钮) | renderFunction: 5.9.0 | × |
| forceRender | 强制渲染 Modal | boolean | false | - | × |
| focusable | 对话框内焦点管理的配置 | `{ trap?: boolean, focusTriggerAfterClose?: boolean }` | - | 6.2.0 | 6.4.0 |
| getContainer | 指定 Modal 挂载的节点，但依旧为全屏展示，`false` 为挂载在当前位置 | HTMLElement \| () => HTMLElement \| Selectors \| false | document.body | - | × |
| keyboard | 是否支持键盘 esc 关闭 | boolean | true | - | × |
| mask | 遮罩效果 | boolean \| `{enabled: boolean, blur: boolean, closable?: boolean}` | true | mask.closable: 6.3.0 | 6.0.0，mask.closable: 6.3.0 |
| ~~maskClosable~~ | 点击蒙层是否允许关闭。请使用 `mask.closable` 替代。 | boolean | true | - | × |
| modalRender | 自定义渲染对话框 | (node: ReactNode) => ReactNode | - | 4.7.0 | × |
| okButtonProps | ok 按钮 props | [ButtonProps](/components/button-cn#api) | - | - | 6.0.0 |
| okText | 确认按钮文字 | ReactNode | `确定` | - | × |
| okType | 确认按钮类型 | string | `primary` | - | × |
| style | 可用于设置浮层的样式，调整浮层位置等 | CSSProperties | - | - | 5.7.0 |
| styles | 用于自定义 Modal 组件内部各语义化结构的行内 style，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), CSSProperties> \| (info: { props }) => Record<[SemanticDOM](#semantic-dom), CSSProperties> | - | - | 5.10.0 |
| loading | 显示骨架屏 | boolean | - | 5.18.0 | × |
| scrollLock | 弹窗打开时是否锁定body滚动 | boolean | true | 6.5.0 | × |
| title | 标题 | ReactNode | - | - | × |
| open | 对话框是否可见 | boolean | - | - | × |
| width | 宽度 | string \| number \| [Breakpoint](/components/grid-cn#col) | 520 | Breakpoint: 5.23.0 | × |
| wrapClassName | 对话框外层容器的类名 | string | - | - | × |
| zIndex | 设置 Modal 的 `z-index` | number | 1000 | - | × |
| onCancel | 点击遮罩层或右上角叉或取消按钮的回调 | function(e) | - | - | × |
| onOk | 点击确定回调 | function(e) | - | - | × |
| afterOpenChange | 打开和关闭 Modal 时动画结束后的回调 | (open: boolean) => void | - | 5.4.0 | × |

> `mask.closable` 优先于已废弃的 `maskClosable`（`useMergedMask`：`maskConfig.closable ?? maskClosable`）；kit 只收敛到新语义。

#### 注意

- `<Modal />` 默认关闭后状态不会自动清空，如果希望每次打开都是新内容，请设置 `destroyOnHidden`。
- `<Modal />` 和 Form 一起配合使用时，设置 `destroyOnHidden` 也不会在 Modal 关闭时销毁表单字段数据，需要设置 `<Form preserve={false} />`。
- `Modal.method()` RTL 模式仅支持 hooks 用法。

### Modal.method()

包括：

- `Modal.info`
- `Modal.success`
- `Modal.error`
- `Modal.warning`
- `Modal.confirm`

以上均为一个函数，参数为 object，具体属性如下：

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| afterClose | Modal 完全关闭后的回调 | function | - | 4.9.0 |
| ~~autoFocusButton~~ | 指定自动获得焦点的按钮。请使用 `focusable.autoFocusButton` 替代 | null \| `ok` \| `cancel` | `ok` | - |
| cancelButtonProps | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - | - |
| cancelText | 设置 Modal.confirm 取消按钮文字 | string | `取消` | - |
| centered | 垂直居中展示 Modal | boolean | false | - |
| className | 容器类名 | string | - | - |
| closable | 是否显示右上角的关闭按钮 | boolean \| [ClosableType](#closabletype) | false | - |
| closeIcon | 自定义关闭图标 | ReactNode | undefined | 4.9.0 |
| content | 内容 | ReactNode | - | - |
| focusable.autoFocusButton | 指定自动获得焦点的按钮 | null \| `ok` \| `cancel` | `ok` | 6.2.0 |
| footer | 底部内容，当不需要默认底部按钮时，可以设为 `footer: null` | ReactNode \| (originNode: ReactNode, extra: { OkBtn: React.FC, CancelBtn: React.FC }) => ReactNode | - | renderFunction: 5.9.0 |
| getContainer | 指定 Modal 挂载的 HTML 节点，false 为挂载在当前 dom | HTMLElement \| () => HTMLElement \| Selectors \| false | document.body | - |
| icon | 自定义图标 | ReactNode | <ExclamationCircleFilled /> | - |
| keyboard | 是否支持键盘 esc 关闭 | boolean | true | - |
| mask | 遮罩效果 | boolean \| `{enabled?: boolean, blur?: boolean, closable?: boolean}` | true | - |
| ~~maskClosable~~ | 点击蒙层是否允许关闭。请使用 `mask.closable` 替代。 | boolean | false | - |
| scrollLock | 弹窗打开时是否锁定body滚动 | boolean | true | 6.5.0 |
| okButtonProps | ok 按钮 props | [ButtonProps](/components/button-cn#api) | - | - |
| okText | 确认按钮文字 | string | `确定` | - |
| okType | 确认按钮类型 | string | `primary` | - |
| style | 可用于设置浮层的样式，调整浮层位置等 | CSSProperties | - | - |
| title | 标题 | ReactNode | - | - |
| width | 宽度 | string \| number | 416 | - |
| wrapClassName | 对话框外层容器的类名 | string | - | 4.18.0 |
| zIndex | 设置 Modal 的 `z-index` | number | 1000 | - |
| onCancel | 点击取消回调，参数为关闭函数，若返回 promise 时 resolve 为正常关闭, reject 为不关闭 | function(close) | - | - |
| onOk | 点击确定回调，参数为关闭函数，若返回 promise 时 resolve 为正常关闭, reject 为不关闭 | function(close) | - | - |
### ClosableType

| 参数       | 说明                   | 类型      | 默认值    | 版本 |
| ---------- | ---------------------- | --------- | --------- | ---- |
| afterClose | Modal 完全关闭后的回调 | function  | -         | -    |
| closeIcon  | 自定义关闭图标         | ReactNode | undefined | -    |
| disabled   | 关闭图标是否禁用       | boolean   | false     | -    |
| onClose    | 弹窗关闭即时调用       | Function  | undefined | -    |

```jsx
const modal = Modal.info();

modal.update({
  title: '修改的标题',
  content: '修改的内容',
});

// 在 4.8.0 或更高版本中，可以通过传入函数的方式更新弹窗
modal.update((prevConfig) => ({
  ...prevConfig,
  title: `${prevConfig.title}（新）`,
}));

modal.destroy();
```

- `Modal.destroyAll`

使用 `Modal.destroyAll()` 可以销毁弹出的确认窗（即上述的 `Modal.info`、`Modal.success`、`Modal.error`、`Modal.warning`、`Modal.confirm`）。通常用于路由监听当中，处理路由前进、后退不能销毁确认对话框的问题，而不用各处去使用实例的返回值进行关闭（`modal.destroy()` 适用于主动关闭，而不是路由这样被动关闭）

```jsx
import { browserHistory } from 'react-router';

// router change
browserHistory.listen(() => {
  Modal.destroyAll();
});
```

### Modal.useModal()

当你需要使用 Context 时，可以通过 `Modal.useModal` 创建一个 `contextHolder` 插入子节点中。通过 hooks 创建的临时 Modal 将会得到 `contextHolder` 所在位置的所有上下文。创建的 `modal` 对象拥有与 [`Modal.method`](#modalmethod) 相同的创建通知方法。

```jsx
const [modal, contextHolder] = Modal.useModal();

React.useEffect(() => {
  modal.confirm({
    // ...
  });
}, []);

return <div>{contextHolder}</div>;
```

`modal.confirm` 返回方法：

- `destroy`：销毁当前窗口
- `update`：更新当前窗口
- `then`：Promise 链式调用，支持 `await` 操作。该方法为 Hooks 仅有

```tsx
//点击 `onOk` 时返回 `true`，点击 `onCancel` 时返回 `false`
const confirmed = await modal.confirm({ ... });
```

### 导入方式

```js
import { Modal } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `afterClose` | Modal 完全关闭后的回调 | function | - | — |
| `cancelButtonProps` | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - | — |
| `cancelText` | 取消按钮文字 | ReactNode | `取消` | — |
| `centered` | 垂直居中展示 Modal | boolean | false | — |
| `classNames` | 用于自定义 Modal 组件内部各语义化结构的 class，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `closable` | 是否显示右上角的关闭按钮 | boolean \| [ClosableType](#closabletype) | true | - |
| `closeIcon` | 自定义关闭图标。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮 | ReactNode | <CloseOutlined /> | — |
| `confirmLoading` | 确定按钮 loading | boolean | false | — |
| `destroyOnClose` | 关闭时销毁 Modal 里的子元素 | boolean | false | — |
| `destroyOnHidden` | 关闭时销毁 Modal 里的子元素 | boolean | false | 5.25.0 |
| `focusTriggerAfterClose` | 对话框关闭后是否需要聚焦触发元素。请使用 `focusable.focusTriggerAfterClose` 替代 | boolean | true | 4.9.0 |
| `footer` | 底部内容，当不需要默认底部按钮时，可以设为 `footer={null}` | ReactNode \| (originNode: ReactNode, extra: { OkBtn: React.FC, CancelBtn: React.FC }) => ReactNode | (确定取消按钮) | renderFunction: 5.9.0 |
| `forceRender` | 强制渲染 Modal | boolean | false | — |
| `focusable` | 对话框内焦点管理的配置 | `{ trap?: boolean, focusTriggerAfterClose?: boolean }` | - | 6.2.0 |
| `getContainer` | 指定 Modal 挂载的节点，但依旧为全屏展示，`false` 为挂载在当前位置 | HTMLElement \| () => HTMLElement \| Selectors \| false | document.body | — |
| `keyboard` | 是否支持键盘 esc 关闭 | boolean | true | — |
| `mask` | 遮罩效果 | boolean \| `{enabled: boolean, blur: boolean, closable?: boolean}` | true | mask.closable: 6.3.0 |
| `maskClosable` | 点击蒙层是否允许关闭。请使用 `mask.closable` 替代。 | boolean | true | - |
| `modalRender` | 自定义渲染对话框 | (node: ReactNode) => ReactNode | - | 4.7.0 |
| `okButtonProps` | ok 按钮 props | [ButtonProps](/components/button-cn#api) | - | — |
| `okText` | 确认按钮文字 | ReactNode | `确定` | — |
| `okType` | 确认按钮类型 | string | `primary` | — |
| `style` | 可用于设置浮层的样式，调整浮层位置等 | CSSProperties | - | — |
| `styles` | 用于自定义 Modal 组件内部各语义化结构的行内 style，支持对象或函数 | Record \| (info: { props }) => Record | - | — |
| `loading` | 显示骨架屏 | boolean | - | 5.18.0 |
| `scrollLock` | 弹窗打开时是否锁定body滚动 | boolean | true | 6.5.0 |
| `title` | 标题 | ReactNode | - | — |
| `open` | 对话框是否可见 | boolean | - | — |
| `width` | 宽度 | string \| number \| [Breakpoint](/components/grid-cn#col) | 520 | Breakpoint: 5.23.0 |
| `wrapClassName` | 对话框外层容器的类名 | string | - | — |
| `zIndex` | 设置 Modal 的 `z-index` | number | 1000 | — |
| `onCancel` | 点击遮罩层或右上角叉或取消按钮的回调 | function(e) | - | — |
| `onOk` | 点击确定回调 | function(e) | - | — |
| `afterOpenChange` | 打开和关闭 Modal 时动画结束后的回调 | (open: boolean) => void | - | 5.4.0 |
| `autoFocusButton` | 指定自动获得焦点的按钮。请使用 `focusable.autoFocusButton` 替代 | null \| `ok` \| `cancel` | `ok` | — |
| `className` | 容器类名 | string | - | — |
| `content` | 内容 | ReactNode | - | — |
| `focusable.autoFocusButton` | 指定自动获得焦点的按钮 | null \| `ok` \| `cancel` | `ok` | 6.2.0 |
| `icon` | 自定义图标 | ReactNode | <ExclamationCircleFilled /> | — |
| `disabled` | 关闭图标是否禁用 | boolean | false | - |
| `onClose` | 弹窗关闭即时调用 | Function | undefined | - |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Modal** 的验收清单：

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
- 官方文档：https://ant.design/components/modal
- 中文文档：https://ant.design/components/modal-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/modal
- 驱动 gpui kit：`modal`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Modal** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/modal/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Modal）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 开合、遮罩/Esc、placement、确认/取消主路径 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Modal）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：展示一个对话框，提供标题、内容区、操作区。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

数值对齐 antd `components/modal/style`（非 wireframe）+ 全局 Token 默认算法。

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| 默认 width | **520** | API 默认（声明式 Modal） |
| 命令式 method width | **416** | Modal.method() 默认（源码 `index.zh-CN.md` L129） |
| 非居中 top 偏移 | **100** | style `top: 100`（`centered=false`） |
| 标题字号 | **16** | `titleFontSize` ← `fontSizeHeading5` |
| 正文字号 | **14** | `fontSize` |
| 内容区内边距 | **20** 上下 / **24** 左右 | `contentPadding` ← `paddingMD` + `paddingContentHorizontalLG` |
| 标题下间距 | **8** | `headerMarginBottom` ← `marginXS` |
| 页脚上间距 | **12** | `footerMarginTop` ← `marginSM` |
| 圆角 | **8** | `borderRadiusLG`（面板，非 `borderRadius=6`） |
| 边框线宽 | **1** | `lineWidth`（wireframe 分割线；默认皮无描边） |
| 关闭按钮尺寸 | **32** | `modalCloseBtnSize` ← `controlHeight` |
| Focus ring outset | ≈ **1.5px** 可见 | 可调，必须可见 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 面板底 | `colorBgElevated`（无则回落 `colorBgContainer`） | antd `contentBg` |
| 主色 / hover / active | `colorPrimary` + 变体 | OK primary、强调 |
| 错误 / 成功 / 警告 | `colorError` / `Success` / `Warning` | confirm type 图标色 |
| 文本 / 标题 / 次级 | `colorText` / `colorTextHeading` / `colorTextSecondary` | |
| 边框 / 分割 | `colorBorder` / `colorSplit` | wireframe 分割 |
| 禁用 | `colorDisabledBg` / `colorDisabledText` | 关闭图标 disabled |
| 浮层阴影 / 遮罩 | `boxShadow` / `colorBgMask` | 面板阴影 + 遮罩 0.45 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**反馈**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `afterClose` | Modal 完全关闭后的回调 | function | - |
| `cancelButtonProps` | cancel 按钮 props | [ButtonProps](/components/button-cn#api) | - |
| `cancelText` | 取消按钮文字 | ReactNode | `取消` |
| `centered` | 垂直居中展示 Modal | boolean | false |
| `classNames` | 用于自定义 Modal 组件内部各语义化结构的 class，支持对象或函数 | Record<[SemanticDOM](#semantic-dom), … | (info: { props }) => Record<[SemanticDOM](#semantic-dom), string> |
| `closable` | 是否显示右上角的关闭按钮 | boolean \ | [ClosableType](#closabletype) |
| `closeIcon` | 自定义关闭图标。5.7.0：设置为 `null` 或 `false` 时隐藏关闭按钮 | ReactNode | &lt;CloseOutlined /> |
| `confirmLoading` | 确定按钮 loading | boolean | false |
| `destroyOnHidden` | 关闭时销毁 Modal 里的子元素 | boolean | false |
| `footer` | 底部内容，当不需要默认底部按钮时，可以设为 `footer={null}` | ReactNode \ | (originNode: ReactNode, extra: { OkBtn: React.FC, CancelBtn: React.FC }) => ReactNode |
| `forceRender` | 强制渲染 Modal | boolean | false |
| `focusable` | 对话框内焦点管理的配置 | `{ trap?: boolean, focusTriggerAfterC… | - |
| `getContainer` | 指定 Modal 挂载的节点，但依旧为全屏展示，`false` 为挂载在当前位置 | HTMLElement \ | () => HTMLElement \ |
| `keyboard` | 是否支持键盘 esc 关闭 | boolean | true |
| `mask` | 遮罩效果 | boolean \ | `{enabled: boolean, blur: boolean, closable?: boolean}` |
| `modalRender` | 自定义渲染对话框 | (node: ReactNode) => ReactNode | - |

**配置优先级（通用）：** 受控 props（`value`/`open`/`checked`）> 显式非受控 `default*` > 组件默认 > ConfigProvider 全局默认。

### 6.4 交互状态机（L1）

```text
closed ── SetOpen(true) / 命令式 open ──► opening ──► open
  ▲                                              │
  │                                              ├── 焦点进入对话框（陷阱）
  │                                              ├── OK ──► onOk（可返回 Promise）
  │                                              │            ├── pending ──► confirmLoading
  │                                              │            └── resolve ──► 关（或业务保持 open）
  │                                              ├── Cancel / 右上角关闭 ──► onCancel ──► closing
  │                                              ├── Esc（keyboard=true）──► onCancel
  │                                              ├── mask 点击（maskClosable）──► onCancel
  │                                              └── destroyOnHidden：关闭后卸载子树
  └── closed ◄── afterClose ◄── closing ◄─────────┘
```

\*命令式 `Modal.confirm`：返回销毁函数；OK/Cancel 各自回调。

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| MDL-S1 | `open=true` | 遮罩+对话框可见；焦点进入 |
| MDL-S2 | 点 OK | `onOk` 一次 |
| MDL-S3 | `onOk` 返回 pending Promise | OK 按钮 `confirmLoading`；防重复点 |
| MDL-S4 | 点 Cancel / 关闭图标 | `onCancel`；关闭 |
| MDL-S5 | Esc 且 `keyboard=true` | 关闭 |
| MDL-S6 | 点 mask 且 `maskClosable=true` | 关闭 |
| MDL-S7 | `maskClosable=false` 点 mask | 不关闭 |
| MDL-S8 | `destroyOnHidden=true` 关闭后再开 | 子状态重置（不保留输入） |
| MDL-S9 | `footer=null` | 无默认按钮区 |
| MDL-S10 | `centered=true` | 垂直居中（非顶距布局；非居中时顶距 100 ±0.5px） |
| MDL-S11 | 默认 width | **520**（±0.5px） |
| MDL-S12 | `Modal.confirm` | 命令式显示；确认/取消回调 |

**可断言补充（MDL-S1/S10/S11）：** 几何一律 ±0.5px（默认宽 520、非居中顶距 100、标题 16、内容区内边距 20×24、标题下间距 8、页脚上间距 12、关闭钮 32）；`centered=true` 断言垂直居中且不套顶距 100，`centered=false` 断言顶距 100 ±0.5px。
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| mask | `colorBgMask` 半透明，点击策略走 `mask.closable`（默认可点关，MDL-S6/S7） |
| panel | 容器底 + 阴影 + 圆角 LG（8）；**默认宽 520**，非居中顶距 100 |
| confirm 管线 | `Modal.confirm/info/success/error/warning` 命令式：图标 + 标题/内容 + OK/Cancel，经 ModalHost 挂载 |
| open/close | 动画可关 / reduced-motion；P0 瞬时切换 |
| footer | 默认 Cancel + OK（primary）；`footer=null` 无按钮区 |
| disabled 关闭图标 | `closable.disabled` 时关闭图标降对比不可点 |


**动效：** 展开/入场须可关或尊重 reduced-motion；P0 可用瞬时切换。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 角色 | 面板 `role=dialog`；命令式 confirm 同 |
| 命名 | 每框名=title（title 为空时用 content 首句；两者皆空测试失败，可 `SetAriaLabel` 覆盖） |
| 键盘 | Tab 困在面板内循环；Esc 关闭（`keyboard=true`）；Enter 触发 OK（适用时） |
| 焦点环 | OK/Cancel/关闭按钮聚焦时 ring 可见；打开时焦点进面板，关闭回触发器（`focusTriggerAfterClose`） |
| 遮罩 | `mask=true` 朗读模态遮罩；`maskClosable=false` 时点 mask 不关且朗读提示 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 声明式 open/标题/内容/页脚/OK-Cancel 主路径 | **对等** | P0 L1 |
| mask 点击关闭（`mask.closable` 优先于废弃 `maskClosable`） | **对等** | P0 L1 |
| 命令式 `Modal.confirm/info/success/error/warning` 全家桶 | **映射**：kit 侧 ModalHost（`Confirm/Info/Success/Error/Warning` + Destroy/Update），桌面无 ReactDOM.render | P0 L1 |
| 焦点陷阱（`focusable.trap` 进 panel、Tab 约束、`focusTriggerAfterClose` 回触发器） | **映射**：P0 先验打开进焦点 + Esc/遮罩可关，完整 Trap 语义另起增量文档 | P0 降级 / P1 完整 |
| 尺寸/色 Token（宽 520、顶距 100、标题 16、圆角 8） | **对等** | P0 L2 |
| `getContainer=false`/挂载当前位置、`forceRender`、`scrollLock` 宿主级 | **映射**或 P1必做 | P1 |
| `modalRender`/鼠标位置/嵌套像素动效、`mask.blur` 真模糊 | **近似**或 P1必做 | P1 |
| Semantic classNames/styles 函数形态 | kit 语义钩子 | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

> 前置（增量规格，另起文档）：完整焦点陷阱语义（`focusable.trap` 的 Tab 约束、`focusTriggerAfterClose`）与 `ModalHost`（命令式 confirm 全家桶、zIndex 栈、嵌套层叠）；P0 先验声明式 `open` 主路径（打开进入焦点、Esc/遮罩关闭）。

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `open` / `SetOpen` | 受控开合；焦点陷阱进出 |
| `title` / `content` | 标题 + 内容区 |
| `footer` | 默认 OK/Cancel；`footer=null` 隐藏；自定义节点 / 渲染函数（OkBtn+CancelBtn） |
| `okText` / `cancelText` / `okType` | 按钮文案与类型（默认 primary） |
| `onOk` / `onCancel` / `afterClose` | 回调；Cancel/Esc/遮罩/关闭图标走 `onCancel` 并关闭 |
| `confirmLoading` | OK 按钮 loading；防重复点 |
| `loading` | 内容区骨架屏（body skeleton） |
| `closable` / 关闭图标 | 右上角关闭；可关 |
| `mask` / `maskClosable` | 遮罩显隐；点击遮罩关闭策略 |
| `keyboard` | Esc 关闭（默认 true） |
| `centered` | 垂直居中；默认 false → top=100 |
| `width` | 默认 **520** |
| `destroyOnHidden` | 关闭卸载子树 |
| `Modal.confirm`（+ Host hooks 等价） | 命令式确认框；OK/Cancel 回调；`icon` |
| 国际化文案 | `okText`/`cancelText` 可设（中/英等） |
| 官方主路径示例 | 基本、异步关闭、自定义页脚、遮罩、加载中、自定义页脚渲染函数、使用 hooks 获得上下文、国际化 |
| 度量 §6.2 | Token 断言 |
| a11y §6.6 | `role=dialog`、可访问名=title、焦点陷阱、Esc |
| §6.9 中 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 / 函数形态 | P1 必做 |
| `modalRender` / 自定义鼠标位置 / 嵌套 Modal 像素动效 | P1 必做 |
| 嵌套弹框（`nested.tsx`，debug） | P1：多层遮罩 + zIndex 栈 + 焦点返还栈，待 ModalHost 层叠管理前置 |
| `getContainer` / `forceRender` / `scrollLock` 宿主级 | P1 必做 |
| `okButtonProps` / `cancelButtonProps` 全量透传 | P1 必做（P0 仅文案/类型/loading） |
| `mask.blur` 真实模糊 | P1 必做（P0 可近似 dim / 无模糊） |
| ConfigProvider 全局默认 / locale 注入 | P1 必做 |
| 动画像素级 open/close | P1 必做（P0 瞬时） |
| debug 示例 | 不验收（仅参考） |
| 其余示例（P1，逐例去向） | 手动更新和移除（`manual.tsx`，命令式 update/destroy）、自定义位置（`position.tsx`，style 偏移）、自定义页脚按钮属性（`button-props.tsx`，ok/cancel 全量透传）、自定义渲染对话框（`modal-render.tsx`，modalRender）、自定义模态的宽度（`width.tsx`，width/Breakpoint 细皮）、静态方法（`static-info.tsx`，Modal.info）、静态确认对话框（`confirm.tsx`，Modal.confirm）、销毁确认对话框（`confirm-router.tsx`，destroyAll 路由）、自定义语义结构的样式和类（`style-class.tsx`，semantic 深度） |

### 6.9 验收用例表（可测）

> 测试名建议：`TestModal_PRD_<ID>` 或 gallery 场景 ID。  
> **P0+P1 相关用例全部通过** 才可宣称 Modal 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| MDL-01 | L1 | NewModal 默认创建 | 不崩溃；默认值符合 §6.10 / antd |
| MDL-02 | L1 | `open=true` | 遮罩+对话框可见；焦点进入 |
| MDL-03 | L1 | 点 OK | `onOk` 一次 |
| MDL-04 | L1 | `onOk` 返回 pending Promise | OK 按钮 `confirmLoading`；防重复点 |
| MDL-05 | L1 | 点 Cancel / 关闭图标 | `onCancel`；关闭 |
| MDL-06 | L1 | Esc 且 `keyboard=true` | 关闭 |
| MDL-07 | L1 | 点 mask 且 `maskClosable=true` | 关闭 |
| MDL-08 | L1 | `maskClosable=false` 点 mask | 不关闭 |
| MDL-09 | L1 | `destroyOnHidden=true` 关闭后再开 | 子状态重置（不保留输入） |
| MDL-10 | L1 | `footer=null` | 无默认按钮区 |
| MDL-11 | L1 | `centered=true` | 垂直居中（非顶距布局） |
| MDL-12 | L1 | 默认 width | **520** |
| MDL-13 | L1 | `Modal.confirm` | 命令式显示；确认/取消回调 |
| MDL-14 | L1 | 复现「基本」（`basic.tsx`）：`SetOpen(true)` 默认框 | 遮罩 + 宽 520 对话框可见，标题/内容/默认 Cancel+OK 齐 |
| MDL-15 | L1 | 复现「异步关闭」（`async.tsx`）：OK 返回 pending Promise | OK 按钮 `confirmLoading`，resolve 后关闭，期间重复点只记一次 |
| MDL-16 | L1 | 复现「自定义页脚」（`footer.tsx`）：`SetFooterNull` + 自定义节点 | 默认按钮区消失，自定义节点可见可点 |
| MDL-17 | L1 | 复现「遮罩」（`mask.tsx`）：`maskClosable` 真/假各点一次 mask | 真关闭假不关；`mask=false` 时无遮罩层 |
| MDL-18 | L1 | 复现「加载中」（`loading.tsx`）：`SetLoading(true)` 打开 | 内容区骨架屏可见，页脚按钮仍在 |
| MDL-19 | L1 | 复现「自定义页脚渲染函数」（`footer-render.tsx`）：`SetFooterRender` 包 OkBtn/CancelBtn | 渲染函数输出挂载，原 OK/Cancel 行为保留 |
| MDL-20 | L1 | 复现「使用 hooks 获得上下文」（`hooks.tsx`）：经 holder `Confirm` | 确认框出现，OK/Cancel 回调各走各 |
| MDL-21 | L1 | 复现「国际化」（`locale.tsx`）：设 `okText/cancelText` 中英两套 | 按钮文案跟随切换，无硬编码残留 |
| MDL-22 | L2 | 读取 §6.2 关键尺寸/间距 | 与表内数字一致（±0.5px，或文档写明容差） |
| MDL-23 | L2 | 默认皮颜色 | 无硬编码品牌色；走 Theme Token |
| MDL-24 | L2 | disabled 外观（适用者） | 禁用色；无 hover 高亮 |
| MDL-25 | L1 | 键盘/焦点主路径（适用者） | 可聚焦者 Focus ring 可见；激活键有效 |
| MDL-26 | L3 | 关键态基线 | 数值指纹基线对账绿 |
| MDL-27 | L4 | 与 ant.design 并排 | 指纹基线对账记录（必验） |
| MDL-28 | P1 | §6.8 P1 任一能力（若做） | 单独用例；Notes 标明 |
### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 建议契约，实现可微调命名但语义不可丢。

```text
NewModal(title string) *Modal

// 开合 / 内容
SetOpen(bool)
SetTitle(string)
SetContent(core.Node)
SetFooter(core.Node)            // 自定义页脚；与默认互斥
SetFooterNull()                 // antd footer={null}
SetFooterRender(fn)             // fn(ok, cancel core.Node) core.Node
SetFooterVisible(bool)          // 兼容：false→null，true→恢复默认

// 按钮
SetOkText / SetCancelText(string)
SetOkType(ButtonType)           // 默认 primary
SetConfirmLoading(bool)         // OK 按钮 loading

// 行为开关
SetClosable(bool)               // 默认 true
SetMask(bool)                   // 默认 true
SetMaskClosable(bool)           // 默认 true（≡ mask.closable）
SetKeyboard(bool)               // 默认 true
SetCentered(bool)               // 默认 false
SetWidth(float64)               // 显式宽度（含 0）；未 Set 时默认 520
SetTop(float64)                 // 非居中 top（含显式 0）；未 Set 时默认 100
SetTitleFontSize(float64)       // 显式标题字号（含 0）；未 Set 时默认 16
SetBodyGap(float64)             // 标题/正文间距（含 0）；未 Set 时默认 8
SetFooterGap(float64)           // 底栏按钮间距（含 0）；未 Set 时默认 8
SetLoading(bool)                // 内容骨架
SetDestroyOnHidden(bool)

// 回调
OnOk / OnCancel / AfterClose / OnOpenChange
// OK：只触发 OnOk，不自动关（受控；confirmLoading 时防重复）
// Cancel / Esc / mask / 关闭图标：OnCancel + SetOpen(false)

// 主题 / a11y / 挂树
SetTheme(*Theme) / SetFace(Face)
SetAriaLabel(string)            // 覆盖 dialog 可访问名（默认 title）
Node() core.Node
AttachTicker(*Tree) / Tick      // loading skeleton

// 命令式（hooks 等价）
NewModalHost() *ModalHost
host.Confirm/Info/Success/Error/Warning(ModalConfirmConfig) *ModalConfirmHandle
// Handle.Destroy / Update；Config 含 Title/Content/Icon/OkText/CancelText/OnOk/OnCancel
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Open | false |
| Width | 520 |
| Top（!Centered） | 100 |
| Closable / Mask / MaskClosable / Keyboard | true |
| Centered / Loading / ConfirmLoading / DestroyOnHidden | false |
| OkText / CancelText | `OK` / `Cancel`（可用 Set 做国际化） |
| OkType | primary |
| Footer | 默认 Cancel + OK |
| 其余 | 对齐 antd 6.5 §3 表 |

### 6.11 结构与绘制分层（实现提示）

```text
ModalRoot（声明式 open；命令式走 ModalHost）
  ├─ Portal（全屏层，zIndex 默认 1000）
  │    ├─ mask（colorBgMask；mask.closable 决定点 mask 关；mask=false 无遮罩）
  │    └─ panel（默认宽 520 ±0.5px；非居中顶距 100 ±0.5px；centered=true 垂直居中；圆角 8；标题 16/正文 14/内边距 20×24）
  │         ├─ header（title + close；closable.disabled 不可点）
  │         ├─ body（content；loading=true 骨架屏，页脚仍在）
  │         └─ footer（默认 Cancel + OK primary；footer=null 无区；FooterRender 包 OkBtn/CancelBtn 行为保留）
  ├─ 焦点落点（open 进 panel 首焦；Tab 困 panel 循环；Esc 关（keyboard=true）；关后回触发器 focusTriggerAfterClose）
  └─ ModalHost 命令式（Confirm/Info/Success/Error/Warning + Destroy/Update/then；经 holder 挂载，OK/Cancel 各走各回调）
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- 浮层统一 Portal / z-index；`rebuild()` 只读 Default/字段/Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 reduced-motion。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Modal 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/modal.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Modal 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
