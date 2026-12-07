# 组件差异四类归一：待办清单（C11-A / 真实能力缺口）

> 地位：**可执行差异待办真源（初版）**。来源：`examples/kit/*/spec.json` 2026-12-07 工作区（余 83 个有差异组件）；方法见 [DIFF_TRIAGE.md](./DIFF_TRIAGE.md)，永久白名单见 [DIFF_WHITELIST.md](./DIFF_WHITELIST.md)。

去重后待办 **212 条**：C11-A 待功能化 **32** 条、真实能力缺口 **180** 条（原始条目含 gaps 复述共 299 条）。C11-A = web 表达可功能化为 Widget/typed Styles/Focus/A11y/宿主接口；真实缺口 = 桌面可实际交付的能力、动效、受控/高级配置。混合条目按主待办归档，并在判据注明永久子项。

## C11-A 待功能化（Widget/typed Styles/Focus/A11y/宿主接口）

| 组件 | 类型 | 编号 | 条目 | 方面 | 判据 | 关联 gaps/备注 |
| --- | --- | --- | --- | --- | --- | --- |
| affix | DIFF | DIFF-002 | target 自定义容器 | 组件专属能力 | target 滚动容器可转 typed 容器/宿主滚动接口 | target 自定义容器(DIFF-002) |
| alert | DIFF | DIFF-006 | custom-title-alignment/icon 自定义 ReactNode | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | — |
| auto-complete | DIFF | DIFF-004 | 自定义渲染面（children 任意元素/optionRender/富文本 label/dataSource） | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | 富文本 Node label/optionRender/dataSource 弃用别名(DIFF-004；可读内容以文本+Extra 等价，popupRender 已以 PopupRender 实现) |
| badge | DIFF | DIFF-003 | href 导航 | 宿主链接/文件/剪贴板 | 浏览器链接语义可映射为宿主 typed 打开 URL 接口 | — |
| badge | DIFF | DIFF-004 | 包裹件 | 其他组件能力 | Child/ChildW/H 包裹件能力已有 typed 形态；组合窗限制另列 | — |
| badge | DIFF | DIFF-005 | count ReactNode | Widget/渲染槽 | count ReactNode 可转 Count widget/icon typed 面 | — |
| breadcrumb | DIFF | DIFF-002 | itemRender/params 路由 | Widget/渲染槽 | itemRender 转 Widget 插槽；params 路由按需 typed | itemRender/params(DIFF-002) |
| button | GAP | — | href | 宿主链接/文件/剪贴板 | 桌面可映射宿主打开 URL typed 回调 | — |
| checkbox | DIFF | DIFF-002 | children ReactNode 组合 face | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | children 组合 DIFF-002 |
| checkbox | DIFF | DIFF-010 | Group children 内嵌 Grid span 布局面 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | Grid span DIFF-010 |
| collapse | DIFF | DIFF-002 | custom icon/extra 渲染 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | custom icon/extra(DIFF-002) |
| config-provider | DIFF | DIFF-005 | warning / autoInsertSpaceInButton | typed styles/token | autoInsertSpace 可感知；warning 为开发期 web 提示 | — |
| divider | DIFF | DIFF-001 | children 类型 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | — |
| float-button | DIFF | DIFF-004 | href/target 链接 | 宿主链接/文件/剪贴板 | 浏览器链接语义可映射为宿主 typed 打开 URL 接口 | href(DIFF-004) |
| float-button | DIFF | DIFF-006 | BackTop target 滚动宿主 | 组件专属能力 | BackTop 滚动宿主可转 typed 容器/回顶接口 | BackTop target(DIFF-006) |
| image | DIFF | DIFF-002 | classNames / React 渲染函数族 | Widget/渲染槽 | React 渲染函数族可转 Widget/typed 插槽；classNames 永久 | — |
| list | DIFF | DIFF-001 | renderItem 自定义渲染 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | renderItem(DIFF-001) |
| menu | DIFF | DIFF-005 | item 渲染面 | 其他组件能力 | web 渲染表达可功能化为 Widget/typed 面 | item 渲染面 extra/href(DIFF-005) |
| popover | DIFF | DIFF-005 | 内容控件插槽 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | 内容控件插槽(DIFF-005) |
| qr-code | DIFF | DIFF-002 | Popover 容器 | 组件专属能力 | Popover 容器转 typed Popup/Widget | Popover容器(DIFF-002) |
| skeleton | DIFF | DIFF-004 | children 混合 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | — |
| skeleton | GAP | — | children 混合 | Widget/渲染槽 | web 渲染表达可转 Widget/typed 面 | — |
| steps | DIFF | DIFF-003 | classNames/iconRender | Widget/渲染槽 | classNames 永久；iconRender 应转 Widget 插槽 | classNames/iconRender(DIFF-003) |
| table | DIFF | DIFF-002 | React 组合面（columnDefaults/components/onHeaderRow/getPopupContainer/locale/column） | Widget/渲染槽 | React column/components 组合面转 Widget/typed 面 | — |
| table | DIFF | DIFF-003 | 命令式/滚动联动 API（TableRef nativeElement/scrollTo/onScroll/scrollToFirstRowOnChange/Table sortDirections） | 组件专属能力 | 命令滚动 API 可转 typed ScrollTo/OnScroll；nativeElement 部分平台 | — |
| table | DIFF | DIFF-009 | Table ref（nativeElement/scrollTo） | 组件专属能力 | Table ref 可转 typed 滚动词；nativeElement 平台 | — |
| table | GAP | — | React 组合面 | 其他组件能力 | Widget/typed 组合面 | — |
| table | GAP | — | 表 ref | 其他组件能力 | typed 滚动/引用面；nativeElement 平台 | — |
| tag | DIFF | DIFF-003 | target | 宿主链接/文件/剪贴板 | 浏览器链接语义可映射为宿主 typed 打开 URL 接口 | — |
| tag | DIFF | DIFF-004 | href 导航 | 焦点/键盘 | 浏览器链接语义可映射为宿主 typed 打开 URL 接口 | — |
| tree-select | DIFF | DIFF-003 | 自定义渲染/图标/字段映射 | Widget/渲染槽 | web 渲染表达可功能化为 Widget/typed 面 | 自定义渲染(DIFF-003) |
| upload | DIFF | DIFF-001 | 预览弹层 | 组件专属能力 | 预览弹层可转 PopupHost/Widget 面；禁图资产另列 | 预览弹层(DIFF-001) |

## 真实能力缺口（桌面可交付）

| 组件 | 类型 | 编号 | 条目 | 方面 | 判据 | 关联 gaps/备注 |
| --- | --- | --- | --- | --- | --- | --- |
| form | DIFF | DIFF-007 | shouldUpdate/getValueProps/getValueFromEvent/validateStatus/messageVariables/trigger | 数据/受控/高级配置 | 混合：React 渲染优化钩子为永久机制；messageVariables/validateStatus/trigger 可交付 | shouldUpdate 等钩子 DIFF-007 |
| affix | DIFF | DIFF-001 | 实时滚动联动 | 其他组件能力 | 桌面可实现的能力缺口 | 实时滚动联动(DIFF-001) |
| alert | DIFF | DIFF-001 | smooth-closed 动效 | 动效/过渡 | 桌面可实现的能力缺口 | — |
| alert | DIFF | DIFF-005 | banner/loop-banner | 其他组件能力 | 桌面可实现的能力缺口 | — |
| alert | DIFF | DIFF-007 | afterClose | 动效/过渡 | 桌面可实现的能力缺口 | — |
| alert | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| alert | GAP | — | banner/loop-banner | 其他组件能力 | 桌面可实现的能力缺口 | — |
| alert | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| alert | GAP | — | smooth-closed 动效 | 动效/过渡 | 桌面可实现的能力缺口 | — |
| anchor | DIFF | DIFF-001 | 滚动联动高亮 | 其他组件能力 | 桌面可实现的能力缺口 | 滚动联动高亮(DIFF-001) |
| anchor | DIFF | DIFF-002 | affix 固定 | 其他组件能力 | 桌面可实现的能力缺口 | affix 固定(DIFF-002) |
| anchor | DIFF | DIFF-003 | horizontal/replace/target | 宿主链接/文件/剪贴板 | horizontal/replace/history 与 target 滚动容器为真实能力 | horizontal/replace/target(DIFF-003) |
| app | DIFF | DIFF-002 | ConfigProvider 级联 theme/locale/size | 数据/受控/高级配置 | 桌面可实现的能力缺口 | ConfigProvider 级联 DIFF-002 |
| avatar | DIFF | DIFF-005 | maxPopover | 组件专属能力 | 桌面可实现的能力缺口 | — |
| avatar | DIFF | DIFF-007 | responsive 断点尺寸 | 响应式/布局 | 响应式断点可映射窗口尺寸（若产品需要） | — |
| avatar | GAP | — | ConfigProvider 待 F6 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| avatar | GAP | — | Group maxPopover 待 F4 | 组件专属能力 | 桌面可实现的能力缺口 | — |
| avatar | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| avatar | GAP | — | fallback onError 触发待图像通道 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| badge | GAP | — | ConfigProvider token 待 F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| badge | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| badge | GAP | — | Switch/Input 动态控制待 F2/F3 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| badge | GAP | — | zoom enter/leave 动画（count 变化）待回填 | 动效/过渡 | 桌面可实现的能力缺口 | — |
| border-beam | DIFF | DIFF-004 | outset 支持字符串/负值（外扩） | 其他组件能力 | 桌面可实现的能力缺口 | — |
| breadcrumb | DIFF | DIFF-001 | dropdown menu 下拉 | 拖拽/排序 | 桌面可实现的能力缺口 | dropdown menu(DIFF-001) |
| button | DIFF | DIFF-005 | component-token | 组件级 token(F6) | component-token 组件级 token 覆盖未建（F6） | — |
| button | DIFF | DIFF-006 | href/Group/danger legacy/loading delay/htmlType/prefixCls | 宿主链接/文件/剪贴板 | 混合项：Group/loading delay 为真实能力；href 映射宿主 URL；htmlType/prefixCls 为平台/C11 永久 | — |
| button | DIFF | DIFF-007 | linear-gradient 主按钮渐变 | 组件专属能力 | 桌面可实现的能力缺口 | — |
| button | GAP | — | Group | 其他组件能力 | 桌面可实现的能力缺口 | — |
| button | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| button | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| button | GAP | — | linear-gradient | 组件专属能力 | 桌面可实现的能力缺口 | — |
| button | GAP | — | loading delay | 组件专属能力 | 桌面可实现的能力缺口 | — |
| button | GAP | — | preset 20 色 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| calendar | DIFF | DIFF-003 | 完整 locale 文案 / 周起始可配 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| calendar | DIFF | DIFF-005 | 内置农历算法 | 组件专属能力 | 内置农历算法为可交付能力（或业务注入） | — |
| calendar | DIFF | DIFF-006 | component-token / style-class 演示 | typed styles/token | component-token 演示依赖 F6；style-class 部分 C11-B | — |
| calendar | DIFF | DIFF-007 | 键盘导航/焦点（G-06） | 焦点/键盘 | 键盘导航可交付 | — |
| calendar | GAP | — | component-token（F6） | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| calendar | GAP | — | 农历算法（业务注入） | 组件专属能力 | 桌面可实现的能力缺口 | — |
| card | DIFF | DIFF-005 | loading | 组件专属能力 | 桌面可实现的能力缺口 | — |
| card | DIFF | DIFF-006 | tabs 系列 | 焦点/键盘 | 桌面可实现的能力缺口 | — |
| card | DIFF | DIFF-007 | hoverable 阴影 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| card | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| card | GAP | — | loading Skeleton 待 F5 | 组件专属能力 | 桌面可实现的能力缺口 | — |
| card | GAP | — | tabs 待 F5 | 焦点/键盘 | 桌面可实现的能力缺口 | — |
| carousel | DIFF | DIFF-001 | 切换动效 fade/scrollx | 动效/过渡 | 桌面可实现的能力缺口 | 切换动效(DIFF-001) |
| carousel | DIFF | DIFF-002 | autoplay 定时 | 动效/过渡 | 桌面可实现的能力缺口 | autoplay(DIFF-002) |
| checkbox | DIFF | DIFF-006 | RTL direction | 其他组件能力 | 桌面可实现的能力缺口 | RTL DIFF-006 |
| checkbox | DIFF | DIFF-007 | onBlur/onFocus/blur()/focus()/nativeElement/名称（ref 焦点与 DOM 面） | 焦点/键盘 | 焦点/blur 回调可交付；nativeElement/ref 部分平台 | onFocus/onBlur DIFF-007 |
| checkbox | DIFF | DIFF-008 | Group name | 数据/受控/高级配置 | 桌面可实现的能力缺口 | Group name DIFF-008 |
| checkbox | DIFF | DIFF-009 | 勾笔 ::after 旋转 L 形绘面 | 其他组件能力 | 桌面可实现的能力缺口 | ::after 绘面 DIFF-009 |
| collapse | DIFF | DIFF-001 | 展开动画 | 动效/过渡 | 桌面可实现的能力缺口 | 展开动画(DIFF-001) |
| color-picker | DIFF | DIFF-007 | 面板绘制近似 | 其他组件能力 | 面板绘制近似属视觉能力 | — |
| color-picker | DIFF | DIFF-008 | format 选择器 | 组件专属能力 | format 选择器为可感知下拉能力 | — |
| config-provider | DIFF | DIFF-004 | virtual（列表虚拟滚动开关） | 虚拟滚动 | 桌面可实现的能力缺口 | — |
| config-provider | DIFF | DIFF-009 | componentSize / locale / variant / popupMatchSelectWidth / popupOverflow / renderEmpty / getPopup(Container)·getTargetContainer（部分消费者已接线） | A11y | 组件级 ctx/token 消费接线未全（F6/接线） | — |
| descriptions | DIFF | DIFF-001 | table fixed 布局 | 焦点/键盘 | 桌面可实现的能力缺口 | — |
| descriptions | DIFF | DIFF-003 | span=filled/ScreenSize | 响应式/布局 | 桌面可实现的能力缺口 | — |
| descriptions | DIFF | DIFF-004 | responsive 断点列数 | 响应式/布局 | 桌面可实现的能力缺口 | — |
| descriptions | DIFF | DIFF-006 | item.labelStyle | typed styles/token | 桌面可实现的能力缺口 | — |
| descriptions | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| descriptions | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| descriptions | GAP | — | per-item 样式 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| descriptions | GAP | — | responsive 断点 | 响应式/布局 | 桌面可实现的能力缺口 | — |
| descriptions | GAP | — | span filled | 响应式/布局 | 桌面可实现的能力缺口 | — |
| divider | DIFF | DIFF-002 | dotted 画法 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| divider | DIFF | DIFF-003 | with-text rail 宽度口径 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| divider | GAP | — | rtl 维度待真窗镜像断言(阶段 2 真窗接线后补) | 其他组件能力 | 桌面可实现的能力缺口 | — |
| drawer | DIFF | DIFF-001 | 多级抽屉/resizable | 拖拽/排序 | 桌面可实现的能力缺口 | 多级/拖拽(DIFF-001) |
| dropdown | DIFF | DIFF-001 | 子菜单/嵌套与额外节点 | 其他组件能力 | 桌面可实现的能力缺口 | 子菜单/extra(DIFF-001) |
| empty | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| flex | DIFF | DIFF-001 | component/flex 简写 | 响应式/布局 | 桌面可实现的能力缺口 | component/flex 简写(DIFF-001) |
| float-button | DIFF | DIFF-007 | 菜单模式弹出动效 | 动效/过渡 | 桌面可实现的能力缺口 | 菜单动效(DIFF-007) |
| form | DIFF | DIFF-004 | fields 受控 / preserve 精细 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | fields 受控 DIFF-004 |
| form | DIFF | DIFF-005 | scrollToFirstError/scrollToField | 数据/受控/高级配置 | 桌面可实现的能力缺口 | scrollToFirstError DIFF-005 |
| form | DIFF | DIFF-006 | feedbackIcons / hasFeedback 动效 | 动效/过渡 | 桌面可实现的能力缺口 | feedback 图标 DIFF-006 |
| form | DIFF | DIFF-010 | ConfigProvider form 默认级联 | 其他组件能力 | 桌面可实现的能力缺口 | ConfigProvider DIFF-010 |
| form | DIFF | DIFF-012 | Form.List 拖拽排序 | 拖拽/排序 | 桌面可实现的能力缺口 | List 拖拽 DIFF-012 |
| grid | DIFF | DIFF-001 | push/pull 相对位移 | 响应式/布局 | 桌面可实现的能力缺口 | push/pull(DIFF-001) |
| grid | DIFF | DIFF-002 | 响应式对象写法 | 其他组件能力 | 桌面可实现的能力缺口 | 响应式对象(DIFF-002) |
| icon | GAP | — | ConfigProvider token 注入待 F6 | 组件级 token(F6) | 组件级 token 注入能力（F6） | — |
| icon | GAP | — | rtl 维度待真窗镜像断言（独立轮） | 其他组件能力 | 桌面可实现的能力缺口 | — |
| image | DIFF | DIFF-004 | 渐进加载动画 | 动效/过渡 | 渐进加载动画为可交付能力；外源 URL 平台 | — |
| image | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| image | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| image | GAP | — | 渐进动画 | 动效/过渡 | 桌面可实现的能力缺口 | — |
| input | DIFF | DIFF-007 | OTP 函数分隔符/裁剪 | 其他组件能力 | OTP 分隔符/裁剪为可感知格式化能力 | OTP formatter(DIFF-007) |
| input-number | DIFF | DIFF-003 | classNames/bordered | typed styles/token | classNames 永久；bordered 为可感知形态 | classNames(DIFF-003) |
| input-number | DIFF | DIFF-006 | formatter info 参数 | 数据/受控/高级配置 | formatter info 参数为可感知格式化能力 | formatter函数(DIFF-006) |
| layout | DIFF | DIFF-001 | 响应式 breakpoint | 响应式/布局 | 桌面可实现的能力缺口 | 响应式 breakpoint(DIFF-001) |
| layout | DIFF | DIFF-003 | 自定义 trigger/zero-width | 其他组件能力 | 桌面可实现的能力缺口 | 自定义 trigger(DIFF-003) |
| list | DIFF | DIFF-002 | drag-sorting 拖拽排序 | 拖拽/排序 | 桌面可实现的能力缺口 | drag-sorting(DIFF-002) |
| list | DIFF | DIFF-003 | pagination/虚拟滚动/响应式 | 虚拟滚动 | 桌面可实现的能力缺口 | pagination/虚拟/响应式(DIFF-003) |
| locale | DIFF | DIFF-001 | 全量 50+ antd 语言包 | 其他组件能力 | 桌面可实现的能力缺口 | 全量语言包 DIFF-001 |
| locale | DIFF | DIFF-002 | Form validateMessages 全表 / locale 深合并 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | 深合并 DIFF-002 |
| masonry | DIFF | DIFF-002 | fresh 尺寸监听 / 自动高度测量 | 其他组件能力 | 尺寸监听/自动高度测量属布局能力 | fresh 监听 DIFF-002 |
| mentions | DIFF | DIFF-006 | autoSize 自适应高度 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | autoSize 自适应高度(DIFF-006) |
| mentions | DIFF | DIFF-007 | prefix 数组（string[]） | 数据/受控/高级配置 | 桌面可实现的能力缺口 | prefix 数组(DIFF-007) |
| mentions | DIFF | DIFF-009 | async loading 指示与官方 async demo 资产 | 组件专属能力 | loading 转圈为可交付动效；async 头像/网络资产另列 | loading 静态圆弧 + async 头像/网络资产(DIFF-009) |
| menu | DIFF | DIFF-001 | 水平 overflow/折叠 | 组件专属能力 | 桌面可实现的能力缺口 | 水平 overflow/折叠(DIFF-001) |
| modal-host | DIFF | DIFF-001 | 渲染树集成 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| notice-queue | DIFF | DIFF-001 | 渲染树集成 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| pagination | DIFF | DIFF-003 | classNames/itemRender/responsive | Widget/渲染槽 | classNames 永久；itemRender 插槽与 responsiv 为真实能力 | classNames/itemRender(DIFF-003) |
| popconfirm | DIFF | DIFF-001 | 浮层自定义对齐/箭头指向中心 | 其他组件能力 | 桌面可实现的能力缺口 | align/pointAtCenter(DIFF-001) |
| popconfirm | DIFF | DIFF-005 | 异步关闭/promise 与内容控件 | Widget/渲染槽 | 异步关闭/promise 为真实能力；内容/icon Widget 槽可 C11-A 承接 | 异步关闭/内容控件(DIFF-005) |
| popover | DIFF | DIFF-001 | 浮层自定义对齐/箭头指向中心 | 其他组件能力 | 桌面可实现的能力缺口 | align/pointAtCenter(DIFF-001) |
| progress | DIFF | DIFF-001 | 渐变/active 动效 | 动效/过渡 | 桌面可实现的能力缺口 | 渐变/active(DIFF-001) |
| progress | DIFF | DIFF-003 | percentPosition/gapPlacement | 浮层对齐/placement | 桌面可实现的能力缺口 | percentPosition(DIFF-003) |
| radio | DIFF | DIFF-007 | onFocus/onBlur/ref focus()/blur() | 焦点/键盘 | 桌面可实现的能力缺口 | 焦点回调 DIFF-007 |
| radio | DIFF | DIFF-008 | Group name | 数据/受控/高级配置 | 桌面可实现的能力缺口 | Group name DIFF-008 |
| radio | DIFF | DIFF-009 | orientation/vertical 纵向布局面 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | vertical DIFF-009 |
| radio | DIFF | DIFF-010 | 相邻按钮边框 -1px 折叠 | 其他组件能力 | 相邻边框 -1px 折叠属可感知布局差 | -1px 边框折叠 DIFF-010 |
| radio | DIFF | DIFF-011 | Group block/badge 内嵌面 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | block/badge DIFF-011 |
| radio | DIFF | DIFF-013 | wireframe | 其他组件能力 | 桌面可实现的能力缺口 | wireframe DIFF-013 |
| radio | DIFF | DIFF-014 | OptionType onChange/required/属性列头（选项级 web 回调面） | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| rate | DIFF | DIFF-001 | tooltips 浮层 | 组件专属能力 | 桌面可实现的能力缺口 | tooltips DIFF-001 |
| rate | DIFF | DIFF-002 | hover 星预览+scale(1.1) 动效 | 动效/过渡 | 桌面可实现的能力缺口 | hover 预览 DIFF-002 |
| rate | DIFF | DIFF-003 | onFocus/onBlur/onKeyDown 回调 | 焦点/键盘 | 焦点/键盘回调为桌面可交付能力 | — |
| rate | DIFF | DIFF-007 | icon inline 行盒高度微差 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| result | DIFF | DIFF-001 | 404/403/500 插画 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| result | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| skeleton | DIFF | DIFF-001 | active 脉冲动效 | 动效/过渡 | 桌面可实现的能力缺口 | — |
| skeleton | DIFF | DIFF-003 | 独立骨架子组件 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| skeleton | DIFF | DIFF-005 | active ticker | 动效/过渡 | 桌面可实现的能力缺口 | — |
| skeleton | DIFF | DIFF-006 | paragraph.width 数组面 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| skeleton | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| skeleton | GAP | — | active ticker | 动效/过渡 | 桌面可实现的能力缺口 | — |
| skeleton | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| skeleton | GAP | — | 独立子组件 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| slider | DIFF | DIFF-001 | tooltip 平台面（getPopupContainer/autoAdjustOverflow） | 组件专属能力 | autoAdjustOverflow 可交付；getPopupContainer 平台 | tooltip 平台面 DIFF-001 |
| space | DIFF | DIFF-002 | compact 系/direction 别名 | 其他组件能力 | 桌面可实现的能力缺口 | compact/direction(DIFF-002) |
| spin | DIFF | DIFF-001 | 转圈动画 | 动效/过渡 | 桌面可实现的能力缺口 | 转圈动画(DIFF-001) |
| spin | DIFF | DIFF-002 | 包裹内容/fullscreen | 其他组件能力 | 桌面可实现的能力缺口 | 包裹/fullscreen(DIFF-002) |
| spin | DIFF | DIFF-003 | custom indicator | 其他组件能力 | 桌面可实现的能力缺口 | custom indicator(DIFF-003) |
| splitter | DIFF | DIFF-001 | collapsible 折叠 | 其他组件能力 | 桌面可实现的能力缺口 | collapsible(DIFF-001) |
| splitter | DIFF | DIFF-002 | lazy 延迟渲染 | 其他组件能力 | 桌面可实现的能力缺口 | lazy(DIFF-002) |
| splitter | DIFF | DIFF-003 | classNames/draggerIcon/doubleClick | typed styles/token | classNames 永久；draggerIcon/doubleClick 为真实能力 | classNames/draggerIcon(DIFF-003) |
| statistic | DIFF | DIFF-001 | Timer 实时推进 | 组件专属能力 | 桌面可实现的能力缺口 | — |
| statistic | DIFF | DIFF-003 | loading Skeleton | 组件专属能力 | 桌面可实现的能力缺口 | — |
| statistic | DIFF | DIFF-004 | animated demo 第三方 CountUp | 其他组件能力 | 桌面可实现的能力缺口 | — |
| statistic | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| statistic | GAP | — | animated CountUp 第三方 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| statistic | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| statistic | GAP | — | loading Skeleton F5 | 组件专属能力 | 桌面可实现的能力缺口 | — |
| steps | DIFF | DIFF-001 | inline/navigation/panel 类型 | 其他组件能力 | 桌面可实现的能力缺口 | inline/navigation/panel(DIFF-001) |
| steps | DIFF | DIFF-002 | maxCount 聚合 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | maxCount(DIFF-002) |
| switch | DIFF | DIFF-007 | 按压 inner 文字微移面 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| table | DIFF | DIFF-007 | pagination placement/position | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| table | DIFF | DIFF-008 | 筛选/排序进阶（filterMode/filterSearch/filterOnClose/filterDropdownProps/showSorterTooltip） | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| table | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| table | GAP | — | 分页位置 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| table | GAP | — | 筛选进阶 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| tabs | DIFF | DIFF-001 | 切换动效 | 动效/过渡 | 桌面可实现的能力缺口 | 切换动效(DIFF-001) |
| tabs | DIFF | DIFF-002 | editable-card 增删 | 焦点/键盘 | 桌面可实现的能力缺口 | editable-card 增删(DIFF-002) |
| tabs | DIFF | DIFF-003 | overflow 折叠/placement/自定义 bar | 浮层对齐/placement | 桌面可实现的能力缺口 | overflow/placement/自定义 bar(DIFF-003) |
| tag | GAP | — | Group flex wrap 待引擎能力 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| tag | GAP | — | RTL 独立轮 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| tag | GAP | — | 动态添加 Input 部分待 F3 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| tag | GAP | — | 拖拽排序（draggable demo）依赖拖拽能力未建（C12 待回填） | 拖拽/排序 | 桌面可实现的能力缺口 | — |
| theme | DIFF | DIFF-001 | 组件级 token override（ConfigProvider components:{Button:{...}}） | 组件级 token(F6) | 桌面可实现的能力缺口 | 组件级 token DIFF-001 |
| timeline | DIFF | DIFF-001 | pending spin | 组件专属能力 | 桌面可实现的能力缺口 | — |
| timeline | DIFF | DIFF-004 | horizontal orientation/titleSpan | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| timeline | DIFF | DIFF-006 | placement/position/variant per-item | A11y | 桌面可实现的能力缺口 | — |
| timeline | GAP | — | RTL | 其他组件能力 | 桌面可实现的能力缺口 | — |
| timeline | GAP | — | component-token F6 | 组件级 token(F6) | 桌面可实现的能力缺口 | — |
| timeline | GAP | — | horizontal orientation | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| timeline | GAP | — | per-item placement/variant | A11y | 桌面可实现的能力缺口 | — |
| timeline | GAP | — | titleSpan | 响应式/布局 | 桌面可实现的能力缺口 | — |
| tooltip | DIFF | DIFF-001 | 浮层自定义对齐/箭头指向中心 | 其他组件能力 | 桌面可实现的能力缺口 | align/pointAtCenter(DIFF-001) |
| tour | DIFF | DIFF-004 | 动效/locale | 动效/过渡 | tour 动效/文案为可交付能力 | 动效(DIFF-004) |
| tour-mask | DIFF | DIFF-001 | 渲染树集成 | 其他组件能力 | 桌面可实现的能力缺口 | — |
| transfer | DIFF | DIFF-002 | deprecated 别名 operations / selectionsIcon 自定义下拉图标 | Widget/渲染槽 | deprecated 别名可删；selectionsIcon 自定义下拉图标为真实能力 | — |
| transfer | DIFF | DIFF-003 | tree-transfer 树形穿梭 | 组件专属能力 | 桌面可实现的能力缺口 | tree-transfer DIFF-003 |
| transfer | DIFF | DIFF-004 | onScroll 列表滚动回调 | 其他组件能力 | 列表滚动回调为可交付能力 | — |
| transfer | GAP | — | onScroll | 其他组件能力 | 桌面可实现的能力缺口 | — |
| tree-select | DIFF | DIFF-001 | maxCount 聚合限制 | 数据/受控/高级配置 | 桌面可实现的能力缺口 | — |
| upload | DIFF | DIFF-003 | 裁剪/OSS 直传 | 其他组件能力 | 桌面可实现的能力缺口 | 裁剪/OSS(DIFF-003) |
| watermark | DIFF | DIFF-002 | onRemove / MutationObserver | 宿主链接/文件/剪贴板 | onRemove 生命周期可交付；MutationObserver 平台机制 | onRemove DIFF-002 |
| watermark | DIFF | DIFF-003 | zIndex | 其他组件能力 | zIndex 叠放可交付 | zIndex DIFF-003 |

## 按组件统计（去重条目；按待办量排序）

| 组件 | C11-A | 真实缺口 | C11-B | 平台 | 非组件/待删 |
| --- | --- | --- | --- | --- | --- |
| button | 1 | 9 | 3 | 0 | 0 | 0 |
| table | 5 | 5 | 2 | 0 | 0 | 0 |
| skeleton | 2 | 8 | 2 | 0 | 0 | 0 |
| descriptions | 0 | 9 | 3 | 0 | 0 | 0 |
| alert | 1 | 7 | 3 | 2 | 0 | 0 |
| timeline | 0 | 8 | 4 | 0 | 0 | 0 |
| radio | 0 | 7 | 1 | 0 | 0 | 1 |
| statistic | 0 | 7 | 3 | 0 | 2 | 0 |
| badge | 3 | 4 | 2 | 0 | 0 | 1 |
| avatar | 0 | 6 | 0 | 3 | 3 | 0 |
| card | 0 | 6 | 1 | 0 | 4 | 1 |
| calendar | 0 | 6 | 3 | 0 | 0 | 2 |
| checkbox | 2 | 4 | 1 | 0 | 0 | 0 |
| tag | 2 | 4 | 3 | 0 | 0 | 0 |
| form | 0 | 6 | 1 | 1 | 0 | 1 |
| image | 1 | 4 | 1 | 0 | 2 | 0 |
| divider | 1 | 3 | 1 | 0 | 3 | 0 |
| rate | 0 | 4 | 1 | 0 | 0 | 1 |
| transfer | 0 | 4 | 2 | 0 | 0 | 1 |
| anchor | 0 | 3 | 0 | 0 | 0 | 0 |
| splitter | 0 | 3 | 0 | 0 | 0 | 0 |
| tabs | 0 | 3 | 0 | 0 | 0 | 0 |
| float-button | 2 | 1 | 1 | 2 | 0 | 0 |
| config-provider | 1 | 2 | 4 | 0 | 0 | 2 |
| list | 1 | 2 | 1 | 0 | 0 | 0 |
| spin | 0 | 3 | 1 | 0 | 0 | 0 |
| steps | 1 | 2 | 0 | 0 | 0 | 0 |
| mentions | 0 | 3 | 2 | 2 | 0 | 0 |
| icon | 0 | 2 | 1 | 4 | 2 | 1 |
| locale | 0 | 2 | 0 | 0 | 1 | 0 |
| popconfirm | 0 | 2 | 1 | 1 | 0 | 0 |
| result | 0 | 2 | 4 | 0 | 0 | 0 |
| affix | 1 | 1 | 0 | 0 | 0 | 0 |
| progress | 0 | 2 | 1 | 0 | 0 | 0 |
| tree-select | 1 | 1 | 1 | 0 | 0 | 0 |
| input-number | 0 | 2 | 0 | 0 | 1 | 0 |
| popover | 1 | 1 | 1 | 1 | 0 | 0 |
| grid | 0 | 2 | 1 | 0 | 0 | 0 |
| watermark | 0 | 2 | 0 | 1 | 1 | 0 |
| breadcrumb | 1 | 1 | 1 | 0 | 0 | 0 |
| menu | 1 | 1 | 1 | 1 | 0 | 0 |
| layout | 0 | 2 | 1 | 0 | 0 | 0 |
| carousel | 0 | 2 | 0 | 1 | 0 | 0 |
| upload | 1 | 1 | 0 | 1 | 0 | 0 |
| color-picker | 0 | 2 | 0 | 2 | 0 | 1 |
| collapse | 1 | 1 | 1 | 0 | 0 | 0 |
| dropdown | 0 | 1 | 1 | 1 | 0 | 0 |
| masonry | 0 | 1 | 2 | 0 | 0 | 0 |
| drawer | 0 | 1 | 1 | 1 | 0 | 0 |
| flex | 0 | 1 | 0 | 0 | 0 | 0 |
| qr-code | 1 | 0 | 1 | 2 | 1 | 0 |
| switch | 0 | 1 | 1 | 0 | 0 | 0 |
| pagination | 0 | 1 | 0 | 0 | 0 | 0 |
| auto-complete | 1 | 0 | 1 | 1 | 0 | 0 |
| theme | 0 | 1 | 2 | 0 | 1 | 0 |
| tour | 0 | 1 | 1 | 1 | 1 | 0 |
| notice-queue | 0 | 1 | 0 | 0 | 5 | 0 |
| app | 0 | 1 | 2 | 0 | 0 | 0 |
| border-beam | 0 | 1 | 2 | 1 | 1 | 0 |
| modal-host | 0 | 1 | 0 | 0 | 5 | 0 |
| slider | 0 | 1 | 1 | 0 | 0 | 0 |
| tooltip | 0 | 1 | 1 | 1 | 0 | 0 |
| tour-mask | 0 | 1 | 0 | 0 | 5 | 0 |
| input | 0 | 1 | 1 | 1 | 1 | 0 |
| empty | 0 | 1 | 2 | 2 | 0 | 0 |
| space | 0 | 1 | 1 | 0 | 0 | 0 |
| f0-interact | 0 | 0 | 0 | 0 | 3 | 0 |
| hello | 0 | 0 | 0 | 0 | 3 | 0 |
| qrcode | 0 | 0 | 0 | 0 | 3 | 0 |
| f0-decor | 0 | 0 | 0 | 0 | 3 | 0 |
| f0-motion | 0 | 0 | 0 | 0 | 3 | 0 |
| upload-semantics | 0 | 0 | 0 | 0 | 3 | 0 |
| segmented | 0 | 0 | 1 | 1 | 0 | 1 |
| anim-image | 0 | 0 | 0 | 0 | 3 | 0 |
| date-picker | 0 | 0 | 1 | 2 | 0 | 0 |
| tree | 0 | 0 | 1 | 0 | 0 | 0 |
| spin_min | 0 | 0 | 0 | 0 | 3 | 0 |
| f0-scope | 0 | 0 | 0 | 0 | 3 | 0 |
| f0-layout | 0 | 0 | 0 | 0 | 3 | 0 |
| date-engine | 0 | 0 | 0 | 0 | 3 | 0 |
| time-picker | 0 | 0 | 1 | 1 | 0 | 0 |
| color-model | 0 | 0 | 0 | 0 | 3 | 0 |
| f0-content | 0 | 0 | 0 | 0 | 3 | 0 |
