# 组件差异四类归一：白名单（C11-B / 平台不可做）

> 地位：**差异处置白名单真源（初版）**。来源：`examples/kit/*/spec.json` 2026-12-07 工作区（已清理的 typography/select/cascader/message/notification/modal 六个组件除外，余 83 个有差异组件）；方法见 [DIFF_TRIAGE.md](./DIFF_TRIAGE.md)，待办见 [DIFF_BACKLOG.md](./DIFF_BACKLOG.md)。

本表共 **124 条去重条目**（原始差异/gaps 复述另有 149 条别名，记录在条目行的“关联 gaps”列）：C11-B **86** 条、平台不可做 **38** 条（2026-12-08 W1 去账增补 3 条误分类）。白名单表示**不排开发**：C11-B 不在 Go 侧造 CSS/DOM；平台项只保留桌面无浏览器运行时的依据。若其中某项的用户可感知能力可由 typed API 承接，它应在 [DIFF_BACKLOG.md](./DIFF_BACKLOG.md) 的 C11-A 待办中出现。

## C11-B（web/CSS/DOM 纯机制，永久）

| 组件 | 类型 | 编号 | 条目 | 方面 | 判据 | 关联 gaps/备注 |
| --- | --- | --- | --- | --- | --- | --- |
| alert | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| alert | DIFF | DIFF-003 | styles 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| alert | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| app | DIFF | DIFF-001 | component=false / 自定义渲染元素 | — | 自定义 React 元素替换属 DOM 机制；桌面用 Widget 组合 | component 自定义元素 DIFF-001 |
| app | DIFF | DIFF-003 | useApp 静态全局 | — | useApp 静态全局属 React Context 机制 | useApp 静态全局 DIFF-003 |
| auto-complete | DIFF | DIFF-003 | classNames/styles/dropdownStyle 等 web 机制面 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| badge | DIFF | DIFF-001 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| badge | DIFF | DIFF-002 | styles | — | styles 剩余 CSS 面 | — |
| border-beam | DIFF | DIFF-002 | classNames/styles（common props） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| border-beam | GAP | — | classNames/styles（C11） | — | web CSS/class 纯机制 | — |
| breadcrumb | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| button | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| button | DIFF | DIFF-003 | styles 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| button | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| calendar | DIFF | DIFF-001 | semantic classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| calendar | GAP | — | classNames/styles（C11） | — | web CSS/class 纯机制 | — |
| calendar | GAP | — | style-class（C11） | — | web CSS/class 纯机制 | — |
| card | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| checkbox | DIFF | DIFF-005 | classNames/styles 剩余面+className/style/title 行 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames 剩余面 DIFF-005 |
| collapse | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| config-provider | DIFF | DIFF-001 | prefixCls / iconPrefixCls（CSS 类名前缀） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| config-provider | DIFF | DIFF-002 | getPopupContainer / getTargetContainer（DOM 挂载点） | — | 原始 DOM 挂载点接口；能力已用 typed PopupContainer/TargetContainer | — |
| config-provider | DIFF | DIFF-003 | csp（Content Security Policy nonce） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| config-provider | DIFF | DIFF-008 | showEffect / triggerType（自定义波纹/触发时机） | — | showEffect/triggerType 为 wave CSS/触发机制 | — |
| date-picker | GAP | — | web 专属 React 函数/CSS（C11-B） | — | web CSS/class 纯机制 | — |
| descriptions | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| descriptions | DIFF | DIFF-005 | labelStyle/contentStyle 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| descriptions | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| divider | DIFF | DIFF-012 | classNames（web CSS 钩子） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| drawer | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| dropdown | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| empty | DIFF | DIFF-001 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| empty | DIFF | DIFF-003 | styles 剩余 CSS 面（filter/任意 CSSProperties） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| float-button | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| form | DIFF | DIFF-009 | semantic classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames/styles DIFF-009 |
| grid | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| icon | DIFF | DIFF-005 | className | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| image | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| input | DIFF | DIFF-005 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-005) |
| layout | DIFF | DIFF-002 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames/styles(DIFF-002) |
| list | DIFF | DIFF-004 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-004) |
| masonry | DIFF | DIFF-001 | semantic classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| masonry | GAP | — | classNames/styles C11 | — | web CSS/class 纯机制 | — |
| mentions | DIFF | DIFF-003 | classNames/styles/getPopupContainer 等 web 机制面 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames/styles(C11-B, DIFF-003) |
| mentions | DIFF | DIFF-005 | Option 子表字段（className/style/label/key/disabled） | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| menu | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| popconfirm | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| popover | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| progress | DIFF | DIFF-002 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-002) |
| qr-code | DIFF | DIFF-003 | classNames 语义类名 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| radio | DIFF | DIFF-005 | classNames/styles 剩余面+className/style/title/id 行 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames 剩余面 DIFF-005 |
| rate | DIFF | DIFF-005 | classNames/styles 剩余面 | — | classNames/styles 剩余 CSS 面 | classNames 剩余面 DIFF-005 |
| result | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| result | DIFF | DIFF-003 | styles 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| result | DIFF | DIFF-006 | style-class demo | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| result | GAP | — | style-class classNames C11 | — | web CSS/class 纯机制 | — |
| segmented | DIFF | DIFF-003 | classNames 语义类名 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| skeleton | DIFF | DIFF-002 | styles 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| skeleton | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| slider | DIFF | DIFF-007 | classNames/styles 剩余面 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames 剩余面 DIFF-007 |
| space | DIFF | DIFF-001 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames/styles(DIFF-001) |
| spin | DIFF | DIFF-004 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-004) |
| statistic | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| statistic | DIFF | DIFF-005 | valueStyle 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| statistic | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| switch | DIFF | DIFF-005 | classNames/styles 剩余面 | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames 剩余面 DIFF-005 |
| table | DIFF | DIFF-001 | semantic classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| table | GAP | — | 语义样式 C11 | — | CSS/class 机制 | — |
| tag | DIFF | DIFF-001 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| tag | DIFF | DIFF-002 | styles | — | styles 剩余 CSS 面 | — |
| tag | GAP | — | ConfigProvider token 注入待 F6（Styles 等价演示） | — | web CSS/class 纯机制 | — |
| theme | DIFF | DIFF-002 | CSS 变量动态主题 / 主题包（cssVar/theme bundle） | — | C11 web 机制声明（classNames/styles/portal/DOM 类） | CSS 变量 DIFF-002 |
| theme | DIFF | DIFF-003 | useToken 全局（无 ctx） | — | React Context 全局 useToken 属 web 机制 | useToken 全局 DIFF-003 |
| time-picker | GAP | — | web 专属函数/CSS（C11-B） | — | web CSS/class 纯机制 | — |
| timeline | DIFF | DIFF-002 | classNames | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| timeline | DIFF | DIFF-003 | styles 剩余 CSS 面 | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| timeline | DIFF | DIFF-005 | styles | — | 剩余 CSS 样式面属 web 机制；桌面可感知字段已按 typed styles/token 落地 | — |
| timeline | GAP | — | style-class C11 | — | web CSS/class 纯机制 | — |
| tooltip | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| tour | DIFF | DIFF-002 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-002) |
| transfer | DIFF | DIFF-001 | semantic classNames/styles/listStyle/operationStyle | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | — |
| transfer | GAP | — | classNames/styles C11 | — | web CSS/class 纯机制 | — |
| tree | DIFF | DIFF-003 | classNames/styles | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames(DIFF-003) |
| tree-select | DIFF | DIFF-002 | classNames/styles/portal/placement | — | web CSS/class 纯机制，桌面无 CSS/DOM 对应物 | classNames/portal(DIFF-002) |

| flex | DIFF | DIFF-001 | component/flex 简写 | — | 自定义 DOM 元素/CSS flex 简写，桌面无对应；布局走 Widget 组合/Flex 份额 | — |
| rate | DIFF | DIFF-007 | icon inline 行盒高度微差 | — | web CSS inline line-box 机制，桌面无行盒语义 | — |

## 平台不可做（桌面无浏览器运行时）

| 组件 | 类型 | 编号 | 条目 | 方面 | 判据 | 关联 gaps/备注 |
| --- | --- | --- | --- | --- | --- | --- |
| alert | DIFF | DIFF-004 | error-boundary demo | — | React error boundary 无桌面对应 | — |
| alert | GAP | — | error-boundary | — | React error boundary 无桌面对应 | — |
| auto-complete | DIFF | DIFF-005 | 键盘导航/IME 组合 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | IME 组合(DIFF-005；宿主/编辑器能力，键盘导航已实现) |
| avatar | DIFF | DIFF-001 | srcSet | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| avatar | DIFF | DIFF-002 | crossOrigin | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| avatar | DIFF | DIFF-003 | draggable | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| border-beam | DIFF | DIFF-003 | 宿主容器 border-radius / border-width 自动读取（DOM 计算样式） | — | 宿主 DOM computed style 自动读取无桌面对应 | 宿主圆角/边框 DOM 自动读取（DIFF-003） |
| carousel | DIFF | DIFF-003 | draggable 拖拽 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | draggable(DIFF-003) |
| color-picker | DIFF | DIFF-001 | 取色器（EyeDropper） | — | 平台/浏览器专属，桌面机制无对应 | 取色器/渐变(DIFF-001) |
| color-picker | DIFF | DIFF-003 | web 专属/浮层 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属/浮层(DIFF-003) |
| date-picker | DIFF | DIFF-002 | web 专属/平台函数（C11-B） | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| date-picker | GAP | — | allowEmpty 平台不适用 | — | 桌面无空值透明语义 | — |
| drawer | DIFF | DIFF-002 | web 专属/portal | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-002) |
| dropdown | DIFF | DIFF-002 | web 专属/contextMenu | — | browser contextMenu 机制；桌面右键菜单可另立能力 | web 专属/contextMenu(DIFF-002) |
| empty | DIFF | DIFF-002 | 外源 image URL（customize demo 远程 svg） | — | 外源 URL 拉取归宿主图像源；SrcBuf 已实现 | — |
| empty | GAP | — | 外源 URL 拉取（平台；SrcBuf 图像已实现） | — | 宿主图像源 | — |
| float-button | DIFF | DIFF-002 | draggable 拖拽 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | draggable(DIFF-002) |
| float-button | DIFF | DIFF-005 | htmlType 原生类型 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | htmlType(DIFF-005) |
| form | DIFF | DIFF-011 | component/tooltip/htmlFor/clearOnDestroy | — | component/tooltip/htmlFor 属 DOM/web 面；clearOnDestroy 生命周期可另补 | — |
| icon | DIFF | DIFF-001 | createFromIconfontCN 网络加载 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| icon | DIFF | DIFF-003 | vertical-align -0.125em 基线偏移 | — | 平台/浏览器专属，桌面机制无对应 | — |
| icon | DIFF | DIFF-004 | role 渲染 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| icon | DIFF | DIFF-006 | extraCommonProps | — | DOM 透传/属性机制无桌面对应 | — |
| input | DIFF | DIFF-006 | web 专属面 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-006) |
| mentions | DIFF | DIFF-004 | 键盘导航/IME 组合 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| mentions | DIFF | DIFF-008 | onResize | — | 平台/浏览器专属，桌面机制无对应 | onResize(DIFF-008) |
| menu | DIFF | DIFF-002 | web 专属面 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-002) |
| popconfirm | DIFF | DIFF-002 | web 专属面 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-002) |
| popover | DIFF | DIFF-002 | web 专属面 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-002) |
| qr-code | DIFF | DIFF-001 | download 导出 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | download(DIFF-001) |
| qr-code | DIFF | DIFF-005 | type 真 SVG 序列化 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | SVG序列化(DIFF-005) |
| segmented | DIFF | DIFF-004 | name radio input | — | HTML input name 属原生表单语义 | name radio(DIFF-004) |
| time-picker | DIFF | DIFF-002 | web 专属/平台函数（C11-B） | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | — |
| tooltip | DIFF | DIFF-002 | web 专属面 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属(DIFF-002) |
| tour | DIFF | DIFF-003 | getPopupContainer | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | getPopupContainer(DIFF-003) |
| upload | DIFF | DIFF-002 | web 专属/宿主文件交互 | — | 桌面无该浏览器运行时机制；能力若可感知应由宿主 typed API 承载 | web 专属/宿主(DIFF-002) |
| watermark | DIFF | DIFF-001 | inherit / portal 传导（Modal、Drawer） | — | portal/inherit DOM 传导无桌面对应 | portal/inherit 传导 DIFF-001 |

> 平台项说明：能力本身若可感知且能由宿主 typed API（打开链接/剪贴板/文件选择/图像源/焦点/浮层容器）承接，不因“平台”二字放弃；对应动作放在待办 C11-A。
| tag | DIFF | DIFF-003 | target | — | 浏览器 <a target> 导航语义无桌面运行时对应；href 已由 OnLinkClick typed 回调承接 | — |
