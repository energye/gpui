# 组件差异四类归一：方法与辅助清单

> 地位：**83 组件差异分类方法/总账/辅账真源（初版，2026-12-07）**。白名单 → [DIFF_WHITELIST.md](./DIFF_WHITELIST.md)；待办 → [DIFF_BACKLOG.md](./DIFF_BACKLOG.md)。

## 1. 口径

- **C11-B**：删掉该 API 用户感知不到，且纯 web CSS/class/DOM 机制（classNames/rootClassName/prefixCls/CSP/native ref/data-*/CSS 级联/play-state 等）；保留差异，不写 CSS/DOM。
- **平台不可做**：依赖浏览器运行时且桌面无对应机制（原生 form/htmlType、srcSet/crossOrigin、DOM portal/ref、canvas/svg 序列化、第三方式 HTML dnd、IME/剪贴板 MIME/File API 等）；只保留平台差异依据，可感知部分若可映射归 C11-A。
- **C11-A 待功能化**：web 表达可被桌面等价承接——ReactNode/children→Widget 槽、可感知 styles→typed Styles/token、tabIndex→FocusNode、aria→A11y、getPopupContainer→typed 容器、剪贴板/URL/文件→宿主 typed 接口、render props→Widget 回调。
- **真实能力缺口**：桌面可实际交付的外观/交互/动效/受控/数据/布局能力。
- **附：非组件能力项**：窗标准（一窗一种/组合窗）、测试基建（像素面/audit/指纹/officialcheck）、资产纪律（禁图/外源 URL）——不计入组件开发量。
- **附：已等价/弃用**：应在复核后删账，不应长期占 differences。

判定铁律：先问“去掉 API 用户能否感知差异”，能→C11-A/真实；不能→C11-B/平台。再问“Flutter/桌面有没有对应物”，有→功能化，答不出→永久平台差异。

## 2. 总账

- 原始条目 **556** = differences **298** + gaps **258**；其中 **144** 条 gap 是对某个 DIFF 的复述（已在白名单/待办行的“关联 gaps”列），去重后 **412** 条。
- 去重后：C11-B **84**、平台不可做 **37**、C11-A 待功能化 **32**、真实能力缺口 **168**、非组件项 **77**、已等价/待删 **14**。
- **2026-12-08 W3 Form scroll/List drag 收口后当前口径**：待办 **140** 条（C11-A **24** + 真实缺口 **116**），见 [DIFF_BACKLOG.md](./DIFF_BACKLOG.md)；本节其余数字为 2026-12-07 初版基线，后续以 BACKLOG 实时计数为准。
- 说明：真实缺口条目含跨组件重复（RTL/component-token/响应式等），不等于独立功能数；本轮为**规则+人工边界初版**，混合项已在判据注明永久子项。

## 3. 附：非组件能力项（77 条去重）

这些不进入组件白名单/待办：窗标准、测试基建、资产纪律。

| 组件 | 类型 | 编号 | 条目 | 判据 |
| --- | --- | --- | --- | --- |
| anim-image | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| anim-image | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| anim-image | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| avatar | DIFF | DIFF-006 | src 图像 | 非组件能力项（窗标准/测试基建/资产纪律） |
| avatar | GAP | — | src 图像窗演示（禁图资产） | 非组件能力项（资产/窗标准） |
| border-beam | DIFF | DIFF-001 | hover 仅悬浮显示（官方 hover demo 用 CSS :hover 控制 opacity/animation-play-state） | 非组件能力项（窗标准/测试基建/资产纪律） |
| card | DIFF | DIFF-003 | cover | 非组件能力项（窗标准/测试基建/资产纪律） |
| card | DIFF | DIFF-004 | Meta avatar | 非组件能力项（窗标准/测试基建/资产纪律） |
| card | GAP | — | cover 图像待图像通道 | 资产纪律 |
| card | GAP | — | Meta avatar 组合窗 | 窗标准 |
| color-model | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| color-model | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| color-model | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| date-engine | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| date-engine | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| date-engine | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| divider | GAP | — | dark/compact 主题待 seed 派生(独立轮) | 非组件能力项（测试/基建/覆盖） |
| divider | GAP | — | Component token 组合窗边界（CP 已收口，默认 margin 等价） | 非组件能力项（资产/窗标准） |
| divider | GAP | — | 字重渲染像素断言:引擎层已有真切黄金值(render/text/system_family_test.go);窗级 600 标题墨量对比断言待评估原语(脆弱,暂不加) | 非组件能力项（测试/基建/覆盖） |
| f0-content | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-content | DIFF | DIFF-002 | api-audit prim 函数面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-content | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| f0-decor | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-decor | DIFF | DIFF-002 | api-audit prim 函数面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-decor | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| f0-interact | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-interact | DIFF | DIFF-002 | api-audit behavior 函数面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-interact | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| f0-layout | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-layout | DIFF | DIFF-002 | api-audit prim 函数面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-layout | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| f0-motion | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-motion | DIFF | DIFF-002 | api-audit scope 函数面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-motion | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| f0-scope | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-scope | DIFF | DIFF-002 | api-audit scope 面挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| f0-scope | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| hello | DIFF | DIFF-001 | 像素面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| hello | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| hello | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| icon | GAP | — | dark/compact 组件级用例待回填（主题算法已建，G-08 随本轮回填 headless 面） | 测试覆盖项 |
| icon | GAP | — | iconfont/scriptUrl 官方在线 demo 读数对账依赖外网字体（离线等价断言覆盖，官方侧 DOM 对账仅 basic/two-tone/custom） | 官方读数依赖外网字体，属对账工具/资产边界 |
| image | DIFF | DIFF-001 | 图片内容 | 图片内容命中资产纪律 |
| image | GAP | — | 外源 URL | 非组件能力项（资产/窗标准） |
| input | GAP | — | Form.Item 组合（F5） | 组合窗标准（F5 已建） |
| input-number | GAP | — | Form.Item 组合（F5） | 组合窗标准（F5 已建） |
| locale | DIFF | DIFF-003 | api-audit 机械面无 props 文件（基座） | api-audit 无 props 基座属工具面，不属于组件能力 |
| modal-host | DIFF | DIFF-002 | 真窗 audit 车道 | 非组件能力项（窗标准/测试基建/资产纪律） |
| modal-host | DIFF | DIFF-003 | 像素指纹车道 | 非组件能力项（窗标准/测试基建/资产纪律） |
| modal-host | GAP | — | F4 渲染集成 | 非组件能力项（测试/基建/覆盖） |
| modal-host | GAP | — | 真窗 audit wrkit 适配 | 非组件能力项（测试/基建/覆盖） |
| modal-host | GAP | — | 像素指纹 | 非组件能力项（测试/基建/覆盖） |
| notice-queue | DIFF | DIFF-002 | api-audit 函数消费链/真窗 audit | 非组件能力项（窗标准/测试基建/资产纪律） |
| notice-queue | DIFF | DIFF-003 | 像素指纹车道 | 非组件能力项（窗标准/测试基建/资产纪律） |
| notice-queue | GAP | — | F4 渲染集成 | 非组件能力项（测试/基建/覆盖） |
| notice-queue | GAP | — | 真窗 audit wrkit 适配 | 非组件能力项（测试/基建/覆盖） |
| notice-queue | GAP | — | 像素指纹 | 非组件能力项（测试/基建/覆盖） |
| qr-code | DIFF | DIFF-004 | 真 HTTP icon 解码 | 非组件能力项（窗标准/测试基建/资产纪律） |
| qrcode | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| qrcode | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| qrcode | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| spin_min | DIFF | DIFF-001 | 像素面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| spin_min | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| spin_min | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| statistic | DIFF | DIFF-006 | Card 包裹组合 | 非组件能力项（窗标准/测试基建/资产纪律） |
| statistic | GAP | — | Card 组合另案 | 窗标准 |
| theme | DIFF | DIFF-004 | api-audit 机械面无 props 文件（基座） | api-audit 无 props 基座属工具面 |
| tour | DIFF | DIFF-001 | cover 图片/视频 | cover 图片/视频命中禁图/资产纪律 |
| tour-mask | DIFF | DIFF-002 | api-audit 函数消费链/真窗 audit | 非组件能力项（窗标准/测试基建/资产纪律） |
| tour-mask | DIFF | DIFF-003 | 像素指纹车道 | 非组件能力项（窗标准/测试基建/资产纪律） |
| tour-mask | GAP | — | F4 渲染集成 | 非组件能力项（测试/基建/覆盖） |
| tour-mask | GAP | — | 真窗 audit wrkit 适配 | 非组件能力项（测试/基建/覆盖） |
| tour-mask | GAP | — | 像素指纹 | 非组件能力项（测试/基建/覆盖） |
| upload-semantics | DIFF | DIFF-001 | 像素探针面 | 非组件能力项（窗标准/测试基建/资产纪律） |
| upload-semantics | DIFF | DIFF-002 | api-audit 函数消费链挂账 | 非组件能力项（窗标准/测试基建/资产纪律） |
| upload-semantics | GAP | — | 像素面挂账 | 非组件能力项（测试/基建/覆盖） |
| watermark | DIFF | DIFF-004 | image 外源 URL | 非组件能力项（窗标准/测试基建/资产纪律） |


### 2026-12-08 D2 增补：非组件能力项（从组件待办移出）

| 组件 | 类型 | 编号 | 条目 | 判据 |
| --- | --- | --- | --- | --- |
| calendar | DIFF | DIFF-005 | 内置农历算法 | 官方 demo 第三方 `lunar-typescript`，组件只提供 cellRender/fullCellRender 业务注入 |
| statistic | DIFF | DIFF-004 | animated demo 第三方 CountUp | 官方 demo 第三方 `react-countup`，非组件 API |
| qr-code | DIFF | DIFF-002 | Popover 容器 | 官方 demo 组合 Popover + QRCode，归组合窗 |
| upload | DIFF | DIFF-001 | 预览弹层 | 官方 demo 组合 Image preview；Upload 只保留 onPreview 回调，预览壳复用 ImagePreviewOverlay |
| icon | GAP | — | rtl 维度真窗镜像断言 | 测试覆盖项，不是组件能力 |
| divider | GAP | — | rtl 维度真窗镜像断言 | 测试覆盖项，不是组件能力 |

## 4. 附：已等价/弃用（14 条去重，建议删账）

| 组件 | 类型 | 编号 | 条目 | 判据 |
| --- | --- | --- | --- | --- |
| badge | GAP | — | 包裹件自动测量（显式 ChildW/H 等价） | typed 包裹等价 |
| calendar | DIFF | DIFF-002 | deprecated 别名 dateFullCellRender/dateCellRender/monthFullCellRender/monthCellRender | deprecated 别名，建议删账 |
| calendar | DIFF | DIFF-004 | 头部 Select/Radio.Group 外观 | 已是 kit typed 控件组合近似，声明的平台近似 |
| card | DIFF | DIFF-001 | bodyStyle/headStyle | CardStyles typed 已覆盖可感知背景面 |
| color-picker | DIFF | DIFF-002 | Color 方法表 | Color 方法与 typed 数据对象等价 |
| config-provider | DIFF | DIFF-006 | dropdownMatchSelectWidth（deprecated） | deprecated 或已声明语义等价，建议删账 |
| config-provider | DIFF | DIFF-007 | disabled（deprecated） | deprecated 或已声明语义等价，建议删账 |
| form | DIFF | DIFF-001 | 字段绑定语义 | Go typed FieldState 绑定为声明的桌面等价 |
| icon | DIFF | DIFF-002 | spin+rotate 并存 | spin+rotate 已按层叠加等价 |
| radio | DIFF | DIFF-012 | Radio.Button children 直出形式 | Options+OptionType=button 已为等价消费 |
| rate | DIFF | DIFF-004 | character 函数形态 | character 函数已映射 per-index typed map |
| segmented | DIFF | DIFF-005 | custom Node label | Node label 已降为文本+图标名等价 |
| transfer | GAP | — | deprecated 别名 | 已等价/弃用说明 |
| avatar | DIFF | DIFF-004 | maxStyle | C11 等价/typed MaxStyle 已实现，建议删账 |
