# 组件库域公开 API 总账（ui/kit + ui/rendering + uitest）

> **地位**：AGENTS.md「API 文档同步纪律」所指的**组件库域总账**——`ui/kit`、
> `ui/rendering`、`uitest`（独立测试包）三处公开 API 逐条记账（分类/签名/接线
> 状态/来源 commit）。机器校验：`apidoc` 目前只覆盖 render/engine 两域；ui 域
> 机器覆盖列为阶段 2 工单，未覆盖期间靠本表人工维护 + 评审抽查。
> **零侵入归位（2026-11-21）**：测试机器（specprobe/audit）全部迁 `uitest/` 独立包；
> ui/kit 与 ui/rendering 不含测试专用 API；窗口注入/快照/滚动定位 = 窗口平台能力
> （生产语义，自动化/远程/无障碍共用）。


> **地位/管什么**：ui 域**公开 API 总账**（逐条 + 三态 implemented/diff/absent）；组件进度→PROGRESS，能力前置→CAPABILITY_ROADMAP。

## 1. 元素测量（ui/kit/track.go，生产原语）

| API | 签名 | 状态 | 备注 |
| --- | --- | --- | --- |
| kit.TrackedRect | `func TrackedRect(name string, child Widget) Widget` | ✅ 生产（divider 窗 35 处登记） | 跨重建稳定 id；unmount 自动注销 |
| kit.TrackedRects | `func TrackedRects(root rendering.RenderObject) map[string]rendering.Rect` | ✅ 生产 | 偏移累计=hit-test 同坐标系 |
| kit.TrackedNodes / TrackedIDs / TrackedNode | 注册表读取 | ✅ 原子验证 | exists/count 前缀语义 |

## 1.1 ui/rendering 绘制定位与装饰层（2026-11-24 手动 paint 收敛轮）

| API | 签名 | 状态 | 备注 |
| --- | --- | --- | --- |
| rendering.PaintContext.PaintChildAt | `func (pc *PaintContext) PaintChildAt(child RenderObject, x, y float64)` | ✅ 生产（33 kit 文件 38 处手动画字） | 游离节点按局部坐标绘制（父容器定位职责）；修前 SetOffset+Paint 的字全部堆在盒原点 |
| rendering.Base.SetHitTransparent / HitTransparent | `func (b *Base) SetHitTransparent(v bool)` / `func (b *Base) HitTransparent() bool` | ✅ 生产（watermark 印层） | 装饰层命中透传（pointer-events:none 语义） |
| kit.ScopeCtx.Face（scope.Ctx 字段） | `Face text.Face` | ✅ 生产（kit 全部手绘标签/测量探针） | 继承字体面：BuildContext.ScopeCtx() 从 tree.face 填入；无 face 的标签不出墨（修前大量组件文字不可见） |

## 2. 窗口平台能力（ui/application + ui/kit，生产语义）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| application.Window.Snapshot | ui/application/app.go | ✅ 原子验证（divider 真帧断言） | RetainedSnapshot 重放；非 UI 线程安全 |
| kit.Window.InjectPointer / InjectKey | ui/kit/window.go | ✅ 原子验证 | 宿主路由同构（router.Route） |
| kit.Window.ScrollToRect | ui/kit/window.go | ✅ 原子验证 | 视口外自动滚入全显示（V5） |
| kit.Window.PageScrollY / PageScrollable | ui/kit/window.go | ✅ 原子验证 | scroll 断言通道真值 |
| kit.Window.RootNode / HeadlessTree / HeadlessTreeWithTheme | ui/kit | ✅ 生产/原子验证 | 活树检查/无窗建树 |
| kit.Window.FrameStats / FrameStats.Built·Completed | ui/kit/window.go | ✅ 原子验证（`TestWindowFrameStats`） | 帧计数 + 最后 UI 构建/栅格完成帧 ID（K31 因果快照同步；`embedder.FrameCounters` 同步 +Built/+Completed） |
| kit.WidgetState + State 位别名 | ui/kit/widget.go | ✅ 生产 | W3 状态位公开面 |

## 3. 测试机器（uitest 独立包，仅测试用）

| API | 位置 | 状态 | 备注 |
| --- | --- | --- | --- |
| uitest/specprobe.AssertionV2 / EvalV2 / EvalContext | uitest/specprobe/assert_v2.go | ✅ 原子验证（15 类断言+L4） | Controller 供给模型（Rects/Texts/Facts） |
| uitest/specprobe sample 助手 | uitest/specprobe/sample.go | ✅ 原子验证 | 区域均色/色占比/帧差/扫描线/CollectText |
| uitest/specprobe.ResolveRect | uitest/specprobe | ✅ 原子验证 | id→rect 解析（驱动消费面） |
| uitest/audit.Runner / Report | uitest/audit/runner.go | ✅ 原子验证（8 假驱动测试） | 退出码=失败数；证据帧；豁免→warn |
| uitest/audit 模板 | uitest/audit/template.go | ✅ 原子验证 | toggle/overlay-dismiss/disabled-no-op/select-open-close/scroll-roundtrip |
| uitest.RunHeadless / RunReal / Controller | uitest/run.go | ✅ 原子验证（divider 试点双车道） | 通用入口：Controller=组件公开 API 面 |

## 4. 已删除（零侵入归位清退，git 历史可查）

| API | 原位置 | 去向 |
| --- | --- | --- |
| rendering.SetAnchor/AnchorOf/CollectAnchors/ResolveAnchorPoint/AnchorHit | ui/rendering/anchor.go | 删除——锚机制被 TrackedRect+uitest 寻址替代 |
| kit.TagAnchor/AnchorWidget/ResolveTarget/AnchorHits/AnchorTarget | ui/kit/anchor.go | 删除——同上（TargetRef 移入 uitest/audit） |
| ui/kit/specprobe / ui/kit/audit 两包 | ui/kit | 迁 uitest/（组件库零测试机器） |
| divider 组件内 TagAnchor 锚声明 | ui/kit/divider_render.go | 删除——组件实现零测试代码 |

## 5. locale + 主题动效 token（1993a805，不变）

| API | 位置 | 状态 |
| --- | --- | --- |
| kit.LocaleTable / RegisterLocale / LocaleText | ui/kit/locale.go | ✅ 原子验证（4 单测） |
| Tokens.MotionEaseOutCirc…MotionEaseOutQuint（8 条） | ui/theme/tokens.go | ✅ 生产（黄金值钉死） |

## 6. 机器覆盖缺口（阶段 2 工单）

- `scripts/apidoc` 只扫 `render/`、`engine/` 两域；**ui/kit、ui/rendering、uitest 无机器覆盖**。
- 工单：apidoc 增加 `ui` 域扫描（kit+rendering 顶层符号 + uitest 导出面 vs 本表核对），非零退出=漏记账。

## 修订表

| 日期 | 修订 |
| --- | --- |
| 2026-11-21 | 初版：收录锚机制/断言集 v2/audit/locale/easing token 五批公开 API（0034298b、1993a805、e54b3a02） |
| 2026-11-21 | **零侵入归位重写**：测试机器迁 uitest；rendering/kit 锚 API 清退；TrackedRect/窗口平台能力入账（本批） |
| 2026-11-23 | Slider v2（第二十一个 🟩）：kit slider 四件套 + behavior drag 通道（OnDragMove/OnDragEnd）+ uitest drag op（DragRef/injectDrag）+ spectools schema op.drag |
| 2026-11-23 | QRCode v2（第二十二个 🟩，F1 收官）：qrcode 命令式全重写为声明式（QRCode Widget + QRCodeProps.Styles/IconBuf/StatusRender→Widget + RenderType）；spectools isSepRow 对齐冒号 + api-audit pascal 缩写白名单 |
| 2026-11-23 | Segmented v2（第二十三个 🟩，F2 第七件）：kit segmented 四件套（声明式 Widget + 单 paint 面）；theme +ColorTextLabel token |
| 2026-11-23 | FloatButton v2（第二十四个 🟩，F2 收官）：kit float_button 五件套（FloatButton/Group/BackTop 声明式）；Window +ScrollToTop |
| 2026-11-23 | Input v2（第二十五个 🟩，F3 开门）：kit input 五件套（Input/TextArea/Search/Password/OTP/Group 声明式）；theme +ControlOutline/ColorErrorOutline/ColorWarningOutline |
| 2026-11-23 | InputNumber v2（第二十六个 🟩，F3 第二件）：kit input_number 四件套；spectools prepareComponentTokenKeys 读 token.ts |
| 2026-11-23 | Select v2（第二十七个 🟩，F3 第三件）：kit select 四件套（声明式+下拉叠层）；theme +ControlItemBgHover/ControlItemBgActive |
| 2026-11-23 | AutoComplete v2（第二十八个 🟩，F3 第四件）：kit auto_complete 三件套（可输入+建议下拉，复用 Select 几何） |
| 2026-11-23 | Mentions v2（第二十九个 🟩，F3 第五件）：kit mentions 三件套（多行输入+@ 建议下拉，复用 Select 几何） |
| 2026-11-23 | DatePicker v2（第三十个 🟩，F3 第六件）：kit date_picker 四件套（date 单面板+日历网格 G4 生成） |
| 2026-11-24 | TimePicker v2（第三十一个 🟩，F3 第七件）：kit time_picker 三件套（时/分/秒三列选择，复用 DatePicker 面板 token） |
| 2026-11-24 | ColorPicker v2（第三十二个 🟩，F3 第八件）：kit color_picker 四件套（饱和度方块+滑块+预设，复用 G5 ColorModelColor） |
| 2026-11-24 | Upload v2（第三十三个 🟩，F3 第九件）：kit upload 声明式组件（复用 G6 UploadInstance）；G6 能力窗目录归位 upload→upload-semantics |
| 2026-11-24 | Tooltip v2（第三十四个 🟩，F4 开门）：kit tooltip 四件套；Window +SetOverlayCount/OverlayCounts（K4 接线）；ingest/coverage embed 展开 |
| 2026-11-24 | Popover v2（第三十五个 🟩，F4 第二件）：kit popover 四件套（title/content/wireframe 气泡，复用 Tooltip 共享面） |
| 2026-11-24 | Popconfirm v2（第三十六个 🟩，F4 第三件）：kit popconfirm 三件套（title/description+确认取消按钮，复用 Popover 几何） |
| 2026-11-24 | Dropdown v2（第三十七个 🟩，F4 第四件）：kit dropdown 三件套（菜单列表弹层+禁用/分隔线） |
| 2026-11-24 | Menu v2（第三十八个 🟩，F4 第五件）：kit menu 三件套（vertical/inline/horizontal 列表+SubMenu 内嵌展开+多选）；84 token 镜像 |
| 2026-11-24 | Modal v2（第三十九个 🟩，F4 第六件）：kit modal 三件套（遮罩+面板+页脚按钮，复用 G1 ComputeModalHostPanel）；modal band K4 采集 |
| 2026-11-24 | Drawer v2（第四十个 🟩，F4 第七件）：kit drawer 三件套（遮罩+四向侧边面板+Esc 关闭）；drawer band K4 采集 |
| 2026-11-24 | Message v2（第四十一个 🟩，F4 第八件）：kit message_props + MessageHost（复用 G2 NoticeQueue + OpenToast 投影）；message band K4 采集 |
| 2026-11-24 | Notification v2（第四十二个 🟩，F4 第九件）：kit notification_props + NotificationHost（复用 G2 + OpenCard 投影）；notification band K4 采集 |
| 2026-11-24 | Tour v2（第四十三个 🟩，F4 收官件）：kit tour_props/render/state（复用 G3 打洞语义 + TourToMaskProps 投影）；tour band K4 采集 |
| 2026-11-24 | Tree v2（第四十四个 🟩，F5 树形件）：kit tree_props/theme/render/state（initComponentToken verbatim + 展平/展开/选中/勾选父子联动）；解锁 Cascader/TreeSelect |
| 2026-11-24 | Cascader v2（第四十五个 🟩，F3 级联件）：kit cascader_props/theme/render/state（prepareComponentToken verbatim + 触发框复用 Input + 多列级联下拉） |
| 2026-11-24 | TreeSelect v2（第四十六个 🟩，F3 树选择件）：kit tree_select_props/theme/render/state（Tree initComponentToken + 触发框复用 Input + 树下拉复用 Tree） |
| 2026-11-24 | Flex v2（第四十七个 🟩，F5 布局件）：kit flex_props/widget；**引擎 ui/rendering/flex.go +FlexJustify（六态）+Wrap（多行）+RenderFlex.Justify/Wrap 字段**；prim +FlexLayoutJustify/NewFlexBoxJustify |
| 2026-11-24 | Space v2（第四十八个 🟩，F5 布局件）：kit space_props/widget（复用 Flex + separator 插槽） |
| 2026-11-24 | Layout v2（第四十九个 🟩，F5 布局骨架）：kit layout_props/theme/widget（Layout/Header/Sider/Content/Footer，Sider 可折叠）；**收敛**：Tree/TreeSelect 树算法并入 ui/kit/tree_algo.go 泛型单一实现 |
| 2026-11-24 | Grid v2（第五十个 🟩，F5 栅格）：kit grid_props/widget（GridRow/GridCol 24 栏 + 响应式数字断点）；**收敛**：crossAlign 转换抽 flexCrossAlign 单一实现（Flex/Grid/Space 共用） |
| 2026-11-24 | Breadcrumb v2（第五十一个 🟩，F5 导航）：kit breadcrumb_props/theme/render/state（项+分隔符 + 末项当前页 + 点击导航） |
| 2026-11-24 | Pagination v2（第五十二个 🟩，F5 导航）：kit pagination_props/theme/render/state（页码列表+省略号+simple+size chip+showTotal） |
| 2026-11-24 | Steps v2（第五十三个 🟩，F5 导航）：kit steps_props/theme/render/state（水平/垂直步骤条 + 四态图标 + dot + percent） |
| 2026-11-24 | Progress v2（第五十四个 🟩，F5 反馈）：kit progress_props/theme/render/state（line/circle/dashboard + steps 分段 + success + status） |
| 2026-11-24 | Spin v2（第五十五个 🟩，F5 反馈）：kit spin_props/theme/render/state（圆弧环 + 描述 + percent + fullscreen + delay） |
| 2026-11-24 | Collapse v2（第五十六个 🟩，F5 反馈）：kit collapse_props/theme/render/state（header+body 展开/收起 + 手风琴 + ghost + 尺寸） |
| 2026-11-24 | Carousel v2（第五十七个 🟩，F5 反馈）：kit carousel_props/theme/render/state（当前面板 + 指示点 + 箭头 + 切换） |
| 2026-11-24 | Tabs v2（第五十八个 🟩，F5 导航）：kit tabs_props/theme/render/state（标签栏 + 内容面板 line/card + activeKey 切换） |
| 2026-11-24 | Splitter v2（第五十九个 🟩，F5 布局）：kit splitter_props/theme/render/state（可拖拽分隔面板 + 水平/垂直 + min/max 阈值） |
| 2026-11-24 | List v2（第六十个 🟩，F5 数据）：kit list_props/theme/render/state（header+items+footer + 分割线/边框/网格）；**theme +PaddingContentVertical/VerticalLG** |
| 2026-11-24 | Affix v2（第六十一个 🟩，F5 导航）：kit affix_props/theme/render/state（固定态判定 + onChange） |
| 2026-11-24 | Anchor v2（第六十二个 🟩，F5 导航）：kit anchor_props/theme/render/state（锚点链接列表 + 嵌套 + 高亮 + 点击） |
| 2026-11-24 | **手动 paint 定位根修轮**：`rendering.PaintContext.PaintChildAt` 新增（游离节点局部坐标绘制）+ `Base.SetHitTransparent`（装饰层命中透传）+ `kit.ScopeCtx.Face`（继承字体面，修「无 face 标签不出墨」）；kit 33 文件 38 处 `SetOffset+Paint` 收敛到 PaintChildAt；全窗四主题指纹基线重播 |
| 2026-11-24 | Transfer v2（第六十七个 🟩，F5 数据）：kit transfer_props/theme/render（双栏+全选半选+搜索+虚拟列表+actions/oneWay/status/PanelRender+分页） |
| 2026-11-24 | Calendar v2（第六十八个 🟩，F5 数据）：kit calendar_props/theme/widget（头部年·月选择+月/年切换 + 日面板 6×7 / 年面板 12 月格，复用 G4 日期引擎） |
| 2026-11-25 | **基座子树 ctx 继承（InheritedWidget 等价）**：`buildContext` 按 element 祖先链解析 `scopeProvider`（ProvideScope）覆盖后的有效 scope（Theme/Size/Dir/Locale/Motion…）；`elementBase.init` 绑定所属 element；零缓存（provider props 变更即时可见）。ConfigProvider 前置能力，`scope_provider_test.go` 验证子树覆盖+分支不串味 |
| 2026-11-25 | Util（F6 第一件，无 UI/单测即证据）：`ui/kit/internal/util` 移植 colors/is/toList/transKeys/capitalize/easings（浏览器/React 专属不移植） |
| 2026-11-25 | ConfigProvider 组件本体（F6，provider）：`ConfigProvider(ConfigProviderProps)` + `scopeProvider`（theme/size/direction/locale/disabled/variant/浮层容器/renderEmpty/holderRender 子树覆盖）；探针真窗+spec 已建（四主题门禁绿）；**实现面复核：3 implemented（theme/direction/componentDisabled），其余待组件接线（DIFF-009）**；组合窗待接线后做 |
| 2026-11-25 | 「组件读 ctx」接线 pilot：Input 按「显式 props > ConfigProvider ctx > 默认」消费 ctx.Size/Variant/Disabled（input_state.scopeProps）；input_scope_test 以 headless 几何证明 size 优先级（large(ctx)/small(prop)/default 三档有序）；余下输入族/组件分批接线 |
| 2026-11-24 | Masonry v2（第六十六个 🟩，F5 布局）：kit masonry_props/widget（最短列分配/断点列/gutter/onLayoutChange；纯 Stack 组合） |
| 2026-11-24 | Table v2（第六十五个 🟩，F5 数据）：kit table 五件套 + **引擎双轴滚动/ScrollSticky/ScrollChain/ScrollWindow-VirtualWindow/GestureBox+DragDelta**；46 卡全量非 debug |
| 2026-11-24 | Form v2（第六十四个 🟩，F5 录入）：kit form 六件套（数据域/校验状态机/builder 字段绑定/三段式布局/Form.List）；基座修焦点建树顺序+输入焦点生命周期+指针转发编辑内核；Input +OnFocus/OnBlur；uitest 断言 +w/h 宽高界 |
| 2026-11-24 | **视觉显形根修 + 绝对像素守卫轮**：Align/AbsoluteBox 无界轴收缩（子尺寸/包围盒）、RenderBox.FillParent（无子装饰盒填充）、Rate 默认 CharacterIcon=star；63 窗 P-INK ×4 主题 + 2 条 kit 源码门禁 |
| 2026-11-24 | Watermark v2（第六十三个 🟩，F5 装饰）：kit watermark 五件套（平铺数学 useClips verbatim + 印层 HitTransparent + 多行/图片印） |


## 2026-11-25 修订（ConfigProvider 组件本体 + 基座子树 ctx 继承；F6）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（config_provider 新） | ConfigProvider 公开 API | +`ConfigProvider(props)`；`ConfigProviderProps`（Child/Theme `*theme.Tokens`/Size·SizeSet/Direction·DirectionSet/Locale·LocaleSet/ComponentDisabled `*bool`/Variant·VariantSet/PopupContainer·TargetContainer `*ScopeTargetRef`/PopupMatchWidth `*bool`/PopupOverflow·PopupOverflowSet/RenderEmpty `ScopeEmptyFn`/HolderRender `ScopeHolderFn`/TrackID）；实现内部 `scopeProvider`（ProvideScope）。provider 无自有外观，Build 透传 Child |
| kit 基座 | `ui/kit`（element/build_context 改） | 子树 ctx 继承 | buildContext 按 element 祖先链懒解析 scopeProvider 覆盖后的有效 scope；`scope_provider_test.go` + `config_provider_test.go` 覆盖嵌套/隔离 |
| 挂账 | — | prefixCls / ConfigProvider.config 静态方法 | C11（无 CSS 前缀）/依赖 message·modal·notification（G1/G2 未建） |

## 2026-11-24 修订（Calendar v2 新组件闭环轮——第六十八个 🟩，F5 数据）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（calendar_props/theme/widget 新） | Calendar 公开 API | +`Calendar(props)`；`CalendarProps`（Value·ValueSet/DefaultValue·DefaultSet/Mode·ModeSet/Fullscreen·FullscreenSet/ShowWeek/DisabledDate/ValidRange·ValidRangeSet/CellRender/FullCellRender/HeaderRender/Locale/LocaleName/Disabled/Loading/Width/OnChange/OnSelect/OnPanelChange/Controller/TrackID）；`CalendarMode`（month/year）；`CalendarCellInfo`（Type/InView/IsToday/Selected）；`CalendarSelectInfo`（Source）；`CalendarHeaderConfig`（Value/Type/OnChange/OnTypeChange）；`CalendarLocale`；`CalendarController`（Value/Mode/PanelYear/PanelMonth/SelectCount/ChangeCount/PanelChangeCount/LastSource/SelectedDay/WeekStart/Fullscreen/ShowWeekArg/DaysInView/DayDisabled/Geo）；`DefaultCalendarProps`/`CalendarFullscreen`/`CalendarLocaleResolved`/`CalendarWeekStart`/`CalendarIsDisabled`/`ResolveCalendar`/`CalendarCellHeight` |
| kit 示例 | `examples/kit/calendar`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十八个 🟩；8 官方展示卡（component-token F6/style-class C11/_semantic 工具）；api 17 逐名；P-INK 四主题 |

## 2026-11-24 修订（Transfer v2 新组件闭环轮——第六十七个 🟩，F5 数据）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（transfer_props/theme/render 新） | Transfer 公开 API | +`Transfer(props)`；`TransferProps`（DataSource/TargetKeys·TargetKeysSet/DefaultTargetKeys/SelectedKeys·SelectedKeysSet/Actions/Disabled/Titles/ShowSearch/SearchPlaceholder/FilterOption/Render/PanelRender/ShowSelectAll/SelectAllLabels/OneWay/Status/Pagination/PageSize/ShowSizeChanger/Footer/Locale/OnChange/OnSelectChange/OnSearch/Width·Height/Controller/TrackID）；`TransferItem`（Key/Title/Description/Disabled/Data/Children）；`TransferPanelState`（Direction/Items/Selected/Disabled/OnItemSelect/OnItemSelectAll）；`TransferLocale`；`TransferController`（TargetKeys/SelectedKeys/MoveCount/LastDirection/LeftCount/RightCount/SearchValue/MountedRows）；`ResolveTransfer`；`TransferLocaleResolved(props, lang)`（locale 默认文案随 ctx.Locale） |
| kit 示例 | `examples/kit/transfer`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十七个 🟩；10 官方卡（tree-transfer DIFF-003）；api 32 逐名；P-INK 四主题 |

## 2026-11-24 修订（Masonry v2 新组件闭环轮——第六十六个 🟩，F5 布局）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（masonry_props/widget 新） | Masonry 公开 API | +`Masonry(props)`；`MasonryProps`（Columns/ResponsiveColumns/Breakpoint/GapX/GapY/Items/ItemRender/Children/Fresh/OnLayoutChange/Width/TrackID）；`MasonryItem`（Key/Data/Height/Column/Render）；`MasonryChild`；`MasonryPlacement`；`MasonryColumns`/`MasonryWidth`/`MasonryLayout` |
| kit 示例 | `examples/kit/masonry`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十六个 🟩；5 官方非 debug 卡；api 13 逐名；P-INK 四主题 |

## 2026-11-24 修订（Table v2 新组件闭环轮——第六十五个 🟩，F5 数据；引擎双轴滚动 + ScrollSticky）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（viewport/paint_context 改，scroll_link 新） | 滚动能力 | `RenderViewport.AllowHorizontal`/`MaxScrollX`/横向滚条；`PaintContext.ScrollChainX/Y`（嵌套累计）；`RenderViewport.OnScroll`；+`RenderScrollLink`/`NewRenderScrollLink`（FollowX/PinY，绘制+命中同源，Volatile 边界） |
| kit 原语 | `ui/kit/widgets_components.go`/`virtual_window.go`/`interactive_widget.go`/`internal/behavior` | 布局/滚动/手势 | +`ScrollViewBoth(child, fixedH, onScroll, onViewport)`；+`ScrollStickyX`/`ScrollPinY`；+`ScrollWindow`/`VirtualWindow`（可视窗口虚拟列表）；+`GestureBox`/`GestureProps`（tap/tapAt/dragMove/dragDelta/dragEnd/state/DragCapture）；`InteractiveConfig.DragCapture`（独立 pan 抢先滚动，拖拽手柄/表头拖拽） |
| kit | `ui/kit`（table_props/theme/model/render/state 新） | Table 公开 API | +`Table(props)`；`TableProps`（Columns/Rows/RowKey/RowClassName/OnRow/Bordered/Size/Loading/Title/Footer/ShowHeader/Sticky/Scroll/RowSelection/Expandable/Pagination/Summary/EmptyWidget/Breakpoint/RowHoverable/TableLayout/OnChange/OnSorterChange/OnFilterChange/DragSorting/OnRowDrag/OnColumnDrag/Controller/Width/TrackID）；`TableColumn`（Key/Title/TitleWidget/DataIndex/Width/MinWidth/Align/Ellipsis/Fixed/Hidden/Responsive/Render/Sorter/SortOrder/SortDirections/SortIcon/Filters/FilteredValue/FilterMultiple/OnFilter/FilterDropdown/FilterIcon/ColSpan/RowSpan/Children）；`TableFilter`/`TableRowSelection`/`TableExpandable`/`TableScroll`/`TablePagination`/`TableRowHandlers`/`TableFilterState`/`TableSorterState`/`TablePaginationState`/`TableCheckboxProps`；`TableController`（SelectedKeys/CurrentPage/PageSize/VisibleRows/MountedRows/TotalRows/ActiveSorters/ActiveFilters/ExpandedKeys/RowKeys/SetPage/SetFilter）；`ResolveTable`/`DefaultTableProps` |
| kit 示例 | `examples/kit/table`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十五个 🟩；46 官方非 debug demo 卡；api 112 逐名；P-INK 四主题 |

## 2026-11-24 修订（Form v2 新组件闭环轮——第六十四个 🟩，F5 录入；联调窗 + 基座焦点/输入修复）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（form_props/theme/rules/model/layout/state 新） | Form 公开 API | +`Form(props)`/`FormItem`/`FormList`/`FormErrorList`；`FormProps`（Layout/Disabled/Size/Variant/Colon/LabelAlign/LabelWrap/RequiredMark/LabelCol/WrapperCol/InitialValues/ValidateTrigger/ValidateMessages/Name/Preserve/Controller/Children(builder)/Width/Hooks/TrackID）；`FormItemProps`（Name/Label/Rules/Required·RequiredSet/ValidateTrigger/Dependencies/ValuePropName/InitialValue/Help/Extra/Hidden/NoStyle/Colon/LabelCol/WrapperCol/Layout/LabelAlign/ValidateFirst/Normalize/Children(builder)）；`FormRule`（Required/Type/Min/Max/Len/Pattern/Whitespace/Enum/Message/Validator/WarningOnly）；`FormListProps`/`FormListField`/`FormListOperation`；`FormInstance`（Get/Set/SetSilent/Blur/Reset/Validate/ValidateOnly/Submit/ErrorFields/GetFieldError/IsFieldTouched）；`ResolveForm`/`DefaultFormValidateMessages`/`FormErrorsText` |
| kit 基座 | `ui/kit/window.go`/`input_state.go`/`input_render.go`/`internal/behavior/interactive_region.go` | 焦点/输入修复 | 窗口 FocusManager/InputRouter **先于建树**；输入焦点节点按身份重注册并沿用原焦点；InteractiveRegion +`OnPointerForward`（点击转发编辑内核聚焦/定位光标）；`InputProps` +`OnFocus/OnBlur` |
| uitest | `uitest/specprobe`+`scripts/spectools/schema.json`+`uitest/run.go` | 断言/操作 | geometry +`w_min/w_max/h_min/h_max`；typeText 驱动实现保留（本机 Wayland IME 路径观察中，暂无 spec 使用） |
| kit 示例 | `examples/kit/form`（新） | doc.Page 联调窗 + spec v2 + fp 车道 | 第六十四个 🟩；9 官方 demo（基本/方法/布局/禁用/变体/必选/尺寸/校验时机/动态增减）；api 68 逐名 + 7 文档行；P-INK 四主题 |

## 2026-11-24 修订（视觉显形根修 + 绝对像素守卫轮——引擎无界约束语义）

> **体检来源**：给存量窗补绝对像素守卫时，10 组窗在登记矩形内零墨迹；根因是同一族「无界约束」布局缺陷 + 一处默认值缺陷。

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（align/absolute/box 改） | 布局语义 | `RenderAlignBox`/`AbsoluteBox` 无界轴不再撑到 1e9：Align 收缩到子尺寸（Flutter RenderPositionedBox），AbsoluteBox 取已放置子节点包围盒；`RenderBox.FillParent` 新增（无子盒按有界父约束填充；无界轴 0） |
| kit | `ui/kit/internal/prim/decor.go` | DecoratedBox | 无子且无显式尺寸的装饰盒启用 FillParent（背景/边框不再缩成 0×0） |
| kit | `ui/kit/rate_theme.go` | Rate 默认星 | 默认 CharacterIcon="star"（官方 StarFilled 等价）；修前每颗星是空文本（宽 0） |
| 示例/规格 | 61 窗 spec.json | P-INK 用例 | 每主题一条绝对像素墨迹守卫（colorRatio 实测 hex / inkBand）；message/notification 浮层宿主豁免 |
| 门禁 | `ui/kit/paint_discipline_test.go`（新） | 源码纪律 | 禁 kit 直接 Paint；LabelProps 必须带 Face |

## 2026-11-24 修订（Watermark v2 新组件闭环轮——第六十三个 🟩，F5 装饰）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（watermark_props/theme/tile/render/state 新） | Watermark 公开 API | +`Watermark(props)`（声明式）；`WatermarkProps`（Width/Height/Rotate·RotateSet/Gap·GapSet/Offset·OffsetSet/Content/ContentLines/Image/Font/Child/ChildW·ChildH/TrackID）；`WatermarkFont`（Color/FontSize/FontWeight/FontWeightNum/FontFamily/FontStyle/TextAlign）；`WatermarkText`（Text/Font）；`WatermarkRotate`/`WatermarkGap`/`WatermarkOffset`/`WatermarkBox`；`ResolveWatermark`（逐行 font 覆盖 + 行高累计）；`ComputeWatermarkTile`/`WatermarkTileCount`（官方 useClips verbatim）；`WatermarkInstance`（MarkCount/MarkSize/TileSize/Rotate/Gap/Offset/LineCount/HasImage） |
| kit 示例 | `examples/kit/watermark`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十三个 🟩；4 官方 demo（基本/多行/图片/自定义）；api 19 逐名；coverage PASS（token 0——官方 style/ 不存在） |


## 2026-11-24 修订（手动 paint 定位根修轮——PaintChildAt 收敛 + HitTransparent）

> **问题**：真实窗实测两个手动画的标签分别 SetOffset(y=10)/y=70，内存帧扫行墨量只出现一条墨带（rows 2–17）——`RenderText.Paint` 只认父容器给的绘制原点，节点自身 Offset 从不被读；kit 里 38 处「手动 paint 文字」全是这个写法，~30 个组件的文字实际堆在各自盒子的左上角（门禁只断 fact/exists/geometry + 指纹自恰，未暴露）。
> **第二个同族洞（同轮实测量出）**：手绘标签大量没挂 face——`RenderText` 的 effectiveFace 为 nil 时整段文字不出墨（label 窗口扫墨=0）；button/tag/checkbox/radio/switch/rate/list/select/tabs/steps/… 的文字此前不可见。修法=face 进继承上下文（`scope.Ctx.Face`，BuildContext.ScopeCtx 从 tree.face 填入），全部手绘标签与测量探针取 `in.ctx.Face`（测量与绘制同面，宽度才一致）。
> **根因**：树内子节点由父容器 `WithOrigin(childOffset)` 定位；游离节点（手动画的 label）没有父容器，必须由调用方显式给坐标；字体面同理必须显式继承。

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（paint_context/node/box 改） | 定位/命中 API | +`PaintContext.PaintChildAt(child, x, y)`（游离节点按局部坐标画，内部走 WithOrigin）；+`Base.SetHitTransparent/HitTransparent` + `RenderBox.HitTest` 早退（装饰层只画不吃命中） |
| kit | `ui/kit` 33 文件（收敛） | 手动 paint 统一 | 38 处 `lbl.SetOffset(...); lbl.Paint(pc)` → `pc.PaintChildAt(lbl, x, y)`；layout_widget 的「挂在树上的子节点」保留 SetOffset（父容器定位，正确） |
| 验证 | 单测 + 指纹 | 防回归 | ui/rendering `TestRenderBox_HitTransparentOverlayLetsContentHit`/`TestPaintContext_PaintChildAtAppliesLocalOffset`/`...InsideOriginNests`；ui/kit `TestPaintChildAt_PositionsDetachedLabels`（两标签基线差≈60）；受影响 30 窗 × 4 主题指纹基线重播并 check Δ=0 |


## 2026-11-24 修订（Anchor v2 新组件闭环轮——第六十二个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（anchor_props/theme/render/state 新） | Anchor 公开 API | +`Anchor(props)`（声明式）；`AnchorProps`（Items/Direction/Affix·AffixSet/OffsetTop/Bounds/TargetOffset·TargetOffsetSet/CurrentAnchor/ShowInkInFixed/OnChange/OnClick/Width/TrackID）；`AnchorItem`（Key/Href/Title/Children）；`AnchorAffix`/`AnchorTargetOffset`/`AnchorActiveKey`；`ResolveAnchor` verbatim；`AnchorInstance`（链接列表 + 嵌套缩进 + 当前项 ink 条/主色 + 点击 onClick/onChange，direction horizontal/vertical，key 兜底 href） |
| kit 示例 | `examples/kit/anchor`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十二个 🟩；4 官方 demo（基本/嵌套/指定高亮/水平）；api 19 逐名；coverage PASS（token 6） |

## 2026-11-24 修订（Affix v2 新组件闭环轮——第六十一个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（affix_props/theme/render/state 新） | Affix 公开 API | +`Affix(props)`（声明式）；`AffixProps`（OffsetTop·OffsetTopSet/OffsetBottom·OffsetBottomSet/ScrollY/ChildHeight/ViewportH/OnChange/TrackID）；`AffixOffsetTop`/`AffixAffixed`/`AffixZIndex`；`ResolveAffix` verbatim；`AffixInstance`（按给定 ScrollY 判定固定态 + onChange，固定态主色底+边框） |
| kit 示例 | `examples/kit/affix`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十一个 🟩；4 官方 demo（基本/底部/已固定/回调）；api 4 逐名；coverage PASS（token 1） |

## 2026-11-24 修订（List v2 新组件闭环轮——第六十个 🟩，F5 数据）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（list_props/theme/render/state 新） | List 公开 API | +`List(props)`（声明式）；`ListProps`（Items/Header/Footer/Bordered·BorderedSet/Split·SplitSet/Size/ItemLayout/Loading/LoadMore/EmptyText/GridColumn/GridGutter/Width/TrackID）；`ListItem`（Title/Description/Avatar/Extra/Actions）；`ListSplit`/`ListEmptyText(props, lang)`（locale 随 ctx.Locale）；`ResolveList` verbatim；`ListInstance`（header+items+footer+loadMore+空态+loading 骨架，itemLayout/avatar/extra/actions/分割线/边框/网格 gutter） |
| theme | `ui/theme`（tokens/algorithm） | +PaddingContentVertical(=sizeSM=12)/PaddingContentVerticalLG(=sizeMS=16) | 官方 alias.ts:129/131 派生，标准能力补齐，黄金测试仍绿 |
| kit 示例 | `examples/kit/list`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第六十个 🟩；4 官方 demo（基本/边框/竖直/网格）；api 32 逐名；coverage PASS（token 13） |

## 2026-11-24 修订（Splitter v2 新组件闭环轮——第五十九个 🟩，F5 布局）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（splitter_props/theme/render/state 新） | Splitter 公开 API | +`Splitter(props)`（声明式）；`SplitterProps`（Panels/Orientation/Vertical/Collapsible/Lazy/DestroyOnHidden/OnResize/OnResizeEnd/OnResizeStart/Width/Height/TrackID）；`SplitterPanel`（DefaultSizePct/MinPct/MaxPct/Resizable·ResizableSet/Collapsible）；`SplitterIsVertical`/`SplitterInitialSizes`/`SplitterPanelResizable`；`ResolveSplitter` verbatim；`SplitterInstance`（面板百分比排 + 拖拽条 OnDragMove 调整相邻面板 min/max 钳制 + OnResize/Start/End，水平/垂直，destroyOnHidden/lazy） |
| kit 示例 | `examples/kit/splitter`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十九个 🟩；4 官方 demo（基本/垂直/阈值/三面板）；api 20 逐名；coverage PASS（token 4） |

## 2026-11-24 修订（Tabs v2 新组件闭环轮——第五十八个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tabs_props/theme/render/state 新） | Tabs 公开 API | +`Tabs(props)`（声明式）；`TabsProps`（Items/ActiveKey·ActiveKeySet/DefaultActiveKey/Type/Size/TabPlacement/Centered/TabBarGutter·TabBarGutterSet/DestroyOnHidden/HideAdd/OnChange/OnTabClick/OnEdit/Width/ContentHeight/TrackID）；`TabItem`（Key/Label/Children/Disabled/Icon/Closable/ForceRender）；`TabsGutter`/`TabsActiveKey`；`ResolveTabs` verbatim；`TabsInstance`（标签栏+内容面板，line ink bar/card 边框，activeKey 切换/centered/tabPlacement/icon/closable/受控只回调） |
| kit 示例 | `examples/kit/tabs`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十八个 🟩；4 官方 demo（基本/卡片/居中/禁用）；api 36 逐名（含 DropdownProps 表行）；coverage PASS（token 33） |

## 2026-11-24 修订（Carousel v2 新组件闭环轮——第五十七个 🟩，F5 反馈）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（carousel_props/theme/render/state 新） | Carousel 公开 API | +`Carousel(props)`（声明式）；`CarouselProps`（Panels/Current·CurrentSet/DefaultCurrent/Autoplay/AutoplaySpeed/Dots·DotsSet/DotPlacement/Arrows/Fade/Effect/Infinite·InfiniteSet/Draggable/Speed/Easing/AdaptiveHeight/Width/Height/OnChange/BeforeChange/TrackID）；`CarouselPanel`（Title/Body）；`CarouselDots`/`CarouselInfinite`/`CarouselCurrent`；`ResolveCarousel` verbatim；`CarouselInstance`（当前面板居中 + 指示点 bottom/top + 箭头切换 infinite 循环） |
| kit 示例 | `examples/kit/carousel`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十七个 🟩；4 官方 demo（基本/带箭头/顶部指示点/渐变）；api 16 逐名；coverage PASS（token 8） |

## 2026-11-24 修订（Collapse v2 新组件闭环轮——第五十六个 🟩，F5 反馈）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（collapse_props/theme/render/state 新） | Collapse 公开 API | +`Collapse(props)`（声明式）；`CollapseProps`（Items/ActiveKey·ActiveKeySet/DefaultActiveKey/Accordion/Bordered·BorderedSet/Collapsible/Ghost/Size/ExpandIconPlacement/DestroyOnHidden/DestroyInactivePanel/OnChange/Width/TrackID）；`CollapseItem`（Key/Label/Children/Extra/ShowArrow·ShowArrowSet/ForceRender/Collapsible）；`CollapseBordered`/`CollapseHasKey`/`CollapseToggleKey`；`ResolveCollapse` verbatim；`CollapseInstance`（header+body 堆叠、header 点击切换、手风琴互斥、ghost/bordered、expandIconPlacement、extra、forceRender/destroyOnHidden） |
| kit 示例 | `examples/kit/collapse`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十六个 🟩；4 官方 demo（基本/手风琴/幽灵/小尺寸）；api 23 逐名；coverage PASS（token 10） |

## 2026-11-24 修订（Spin v2 新组件闭环轮——第五十五个 🟩，F5 反馈）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（spin_props/theme/render/state 新） | Spin 公开 API | +`Spin(props)`（声明式）；`SpinProps`（Spinning·SpinningSet/Size/Description/Tip/Percent·PercentSet/Fullscreen/Delay/Indicator/TrackID）；`SpinIsSpinning`/`SpinDescription`/`SpinDotSize`；`ResolveSpin` verbatim；`SpinInstance`（圆弧环 + 描述 + percent + fullscreen 遮罩底 + delay 延时门控，spinning=false 不渲染） |
| kit 示例 | `examples/kit/spin`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十五个 🟩；4 官方 demo（基本/带描述/尺寸/百分比）；api 11 逐名；coverage PASS（token 5） |

## 2026-11-24 修订（Progress v2 新组件闭环轮——第五十四个 🟩，F5 反馈）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（progress_props/theme/render/state 新） | Progress 公开 API | +`Progress(props)`（声明式）；`ProgressProps`（Percent/Type/Status/ShowInfo·ShowInfoSet/StrokeColor/RailColor/TrailColor/StrokeLinecap/Size·SizePx·SizePxSet/Format/Success/Steps/Rounding/StrokeWidth/GapDegree·GapDegreeSet/GapPosition/TrackID）；`ProgressSuccess`（Percent/StrokeColor）；`ProgressShowInfo`/`ProgressText`/`ProgressLineHeight`/`ProgressCircleDiameter`/`ProgressStrokeWidth`/`ProgressGapDegree`；`ResolveProgress` verbatim；`ProgressInstance`（line 轨道+填充+steps+success+信息/circle-dashboard 圆弧+中心信息，strokeLinecap/rounding/gapPosition 消费） |
| kit 示例 | `examples/kit/progress`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十四个 🟩；4 官方 demo（线形/分段/环形/状态）；api 20 逐名；coverage PASS（token 9） |

## 2026-11-24 修订（Steps v2 新组件闭环轮——第五十三个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（steps_props/theme/render/state 新） | Steps 公开 API | +`Steps(props)`（声明式）；`StepsProps`（Items/Current·CurrentSet/Initial/Status·StatusSet/Orientation/Type/Size/TitlePlacement/Percent·PercentSet/MaxCount/Responsive/Width/OnChange/TrackID）；`StepsItem`（Title/SubTitle/Description/Content/Icon/Disabled/Status·StatusSet）；`StepsStatus` 常量（wait/process/finish/error）；`StepsIsVertical`/`StepsItemStatus`；`ResolveSteps` verbatim；`StepsInstance`（水平/垂直 + 四态图标圆 + 连接线 + dot + percent + initial 偏移 + responsive 转垂直，点击切步） |
| kit 示例 | `examples/kit/steps`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十三个 🟩；4 官方 demo（基本/错误态/点状/垂直）；api 25 逐名；coverage PASS（token 19） |

## 2026-11-24 修订（Pagination v2 新组件闭环轮——第五十二个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（pagination_props/theme/render/state 新） | Pagination 公开 API | +`Pagination(props)`（声明式）；`PaginationProps`（Total/Current·CurrentSet/DefaultCurrent/PageSize·PageSizeSet/DefaultPageSize/Size/Simple/ShowSizeChanger/ShowQuickJumper/ShowTotal/ShowLessItems/HideOnSinglePage/Disabled/PageSizeOptions/Align/OnChange/OnShowSizeChange/TrackID）；`PaginationCurrent`/`PaginationPageSize`/`PaginationPageCount`/`PaginationItemSize`；`ResolvePagination` verbatim；`PaginationInstance`（页码计算首末+当前±窗口+省略号/simple/prev-next 边界禁用/size chip 循环/showTotal/点击切页） |
| kit 示例 | `examples/kit/pagination`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十二个 🟩；4 官方 demo（基本/多页/小尺寸/禁用）；api 23 逐名；coverage PASS（token 21） |

## 2026-11-24 修订（Breadcrumb v2 新组件闭环轮——第五十一个 🟩，F5 导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（breadcrumb_props/theme/render/state 新） | Breadcrumb 公开 API | +`Breadcrumb(props)`（声明式）；`BreadcrumbProps`（Items/Separator·SeparatorSet/DropdownIcon/ItemRender/TrackID）；`BreadcrumbItem`（Title/Href/Path/OnClick/Menu/IsSeparator）；`BreadcrumbSeparator`（默认 "/"）；`ResolveBreadcrumb` 官方 prepareComponentToken verbatim；`BreadcrumbInstance`（项+分隔符交替/末项当前页/链接色/自定义分隔符项/menu 下拉标记/点击命中 onClick） |
| kit 示例 | `examples/kit/breadcrumb`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十一个 🟩；4 官方 demo（基本/分隔符/带图标/带下拉）；api 15 逐名；coverage PASS（token 7） |

## 2026-11-24 修订（Grid v2 新组件闭环轮——第五十个 🟩，F5 栅格）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（grid_props/widget 新） | Grid 公开 API | +`GridRow`/`GridCol`（声明式 24 栏栅格）；`GridProps`（GutterDefault/TrackID 组件根）；`RowProps`（Gutter/GutterV/Justify·JustifySet/Align·AlignSet/Wrap·WrapSet/Width/TrackID）；`ColProps`（Span·SpanSet/Offset/Order·OrderSet/Push/Pull/Flex·FlexSet/XS~XXXL/TrackID）；`GridBreakpoint` 常量 + `GridBreakpointWidth` + `ResolveColSpan`（响应式数字断点）/`RowWrap`；`GridColumns`=24 |
| kit | `ui/kit`（flex_widget.go） | **收敛**：+flexCrossAlign | FlexAlign→prim.CrossAlign 单一转换，Flex/Grid/Space 三处共用（删 Grid crossOfGrid 死代码） |
| kit 示例 | `examples/kit/grid`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第五十个 🟩；4 官方 demo（基本/间隔/偏移/对齐）；api 17 逐名 |

## 2026-11-24 修订（Layout v2 新组件闭环轮——第四十九个 🟩，F5 布局骨架 + 收敛轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（layout_props/theme/widget 新） | Layout 公开 API | +`Layout`/`Header`/`Sider`/`Content`/`Footer`（声明式布局骨架）；`LayoutProps`（HasSider/TrackID）；`HeaderProps`/`ContentProps`/`FooterProps`；`SiderProps`（Width/CollapsedWidth/Collapsed·CollapsedSet/DefaultCollapsed/Collapsible/ReverseArrow/Theme/Trigger/TriggerSet/Breakpoint/ZeroWidthTriggerStyle/OnCollapse/OnBreakpoint/TrackID）；`ResolveLayout` verbatim；`SiderInstance`/`BuildSider`（可折叠 trigger 交互） |
| kit | `ui/kit`（tree_algo.go 新） | **收敛**：树算法单一实现 | Tree 与 TreeSelect 的展平/全部键/勾选父子联动/半选/祖先补齐原为两份平行实现，收敛为泛型 `treeAllExpandableKeys`/`treePreorderKeys`/`treeCheckedAfterToggle`/`treeIsHalfChecked`/`treeWithAncestorsKeys`（访问器注入 key/kids/disableCheckbox）；两组件收敛为薄包装；节点类型（Key vs Value 官方差异）保留不合并 |
| kit 示例 | `examples/kit/layout`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十九个 🟩；4 官方 demo（基本/侧边栏/浅色侧栏/可收起）；api 15 逐名；coverage PASS（token 19） |

## 2026-11-24 修订（Space v2 新组件闭环轮——第四十八个 🟩，F5 布局件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（space_props/space_widget 新） | Space 公开 API | +`Space(props, children...)`（声明式间距容器）；`SpaceProps`（Size/SizePx·SizePxSet/Vertical/Orientation/Wrap/Align/Separator/Split/Block/TrackID）；`SpaceSize` 常量（small/middle/large）；`ResolveSpaceGap`（small=paddingXS/middle=padding/large=paddingLG）/`SpaceIsVertical`；children 间插入 separator 走 Flex 布局 |
| kit 示例 | `examples/kit/space`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十八个 🟩；4 官方 demo（基本/大小/垂直/分隔符）；api 12 去重逐名；coverage PASS（token 3+resetStyle） |

## 2026-11-24 修订（Flex v2 新组件闭环轮——第四十七个 🟩，F5 布局件；引擎 justify+wrap 补齐）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 引擎 | `ui/rendering`（flex.go） | +FlexJustify 枚举（Start/Center/End/SpaceBetween/SpaceAround/SpaceEvenly）+RenderFlex.Justify/Wrap 字段 +layoutWrap 多行流式布局 +ComputeFlexLayout justify 参数 | CSS justify-content + flex-wrap: wrap 引擎级实现；默认 Start/无 wrap=历史行为（向后兼容，现有 flex 测试零改动仍绿）；+7 条单测 |
| prim | `ui/kit/internal/prim`（layout.go） | +FlexLayoutJustify/NewFlexBoxJustify | justify+wrap 的 kit 入口 |
| kit | `ui/kit`（flex_props/flex_widget 新） | Flex 公开 API | +`Flex(props, children...)`（声明式布局容器）；`FlexProps`（Vertical/Orientation/Wrap/Justify·JustifySet/Align·AlignSet/Gap/GapPx·GapPxSet/Width/TrackID）；`FlexJustify`/`FlexAlign`/`FlexGapSize` 常量；`ResolveFlexGap`（small=paddingXS/medium=padding/large=paddingLG）/`FlexIsVertical` |
| kit 示例 | `examples/kit/flex`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十七个 🟩；4 官方 demo（基本/对齐/间隙/换行）；api 8 逐名；coverage PASS（token 4） |

## 2026-11-24 修订（TreeSelect v2 新组件闭环轮——第四十六个 🟩，F3 树选择件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tree_select_props/theme/render/state 新） | TreeSelect 公开 API | +`TreeSelect(props)`（声明式）；`TreeSelectProps`（TreeData/Value·ValueSet/DefaultValue/Placeholder/Size/Variant·VariantSet/Status/Disabled/AllowClear·AllowClearSet/Multiple/TreeCheckable/TreeCheckStrictly/TreeDefaultExpandAll/TreeDefaultExpandedKeys/TreeExpandedKeys·TreeExpandedKeysSet/ShowSearch/ShowCheckedStrategy/ListHeight/Open·OpenSet/DefaultOpen/Prefix/Width/OnChange/OnOpenChange/TrackID）；`TreeSelectNode`（Value/Title/Children/Disabled/DisableCheckbox/Selectable·SelectableSet）；`ResolveTreeSelect` 复用 Tree initComponentToken；`TreeSelectInstance`（触发框复用 Input + 树下拉复用 Tree，switcher 展开/checkbox 勾选父子联动/单选多选/showCheckedStrategy 标签聚合） |
| kit 示例 | `examples/kit/tree-select`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十六个 🟩；4 官方 demo（基本/可勾选/多选/默认展开）；api 71 去重逐名；coverage PASS（token 4） |

## 2026-11-24 修订（Cascader v2 新组件闭环轮——第四十五个 🟩，F3 级联件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（cascader_props/theme/render/state 新） | Cascader 公开 API | +`Cascader(props)`（声明式）；`CascaderProps`（Options/Value·ValueSet/DefaultValue/Placeholder/Size/Variant·VariantSet/Status/Disabled/AllowClear·AllowClearSet/ChangeOnSelect/ExpandTrigger/Open·OpenSet/DefaultOpen/Multiple/ShowSearch/DisplayRender/Prefix/Width/OnChange/OnOpenChange/TrackID）；`CascaderOption`（Value/Label/Children/Disabled）；`CascaderResolveDisplay` 默认 "/" 拼接；`ResolveCascader` 官方 prepareComponentToken verbatim；`CascaderInstance`（触发框复用 Input 几何 + 多列级联下拉叠层，点击有子→展开列/叶子→取值关闭/changeOnSelect 每级取值/expandTrigger hover-click/allowClear） |
| kit 示例 | `examples/kit/cascader`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十五个 🟩；4 官方 demo（基本/默认值/禁用选项/点选每级）；api 57 去重逐名；coverage PASS（token 8） |

## 2026-11-24 修订（Tree v2 新组件闭环轮——第四十四个 🟩，F5 树形件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tree_props/theme/render/state 新） | Tree 公开 API | +`Tree(props)`（声明式）；`TreeProps`（TreeData/Checkable/CheckStrictly/Selectable·SelectableSet/Multiple/DefaultExpandAll/DefaultExpandParent/DefaultExpandedKeys/ExpandedKeys·ExpandedKeysSet/DefaultSelectedKeys/SelectedKeys·SelectedKeysSet/DefaultCheckedKeys/CheckedKeys·CheckedKeysSet/BlockNode/ShowLine/ShowIcon/AutoExpandParent/Disabled/Width/OnSelect/OnCheck/OnExpand/TrackID）；`TreeNode`（Key/Title/Children/Disabled/DisableCheckbox/Selectable·SelectableSet/Icon）；`ResolveTree` 官方 initComponentToken verbatim；`TreeInstance`（展平可见行+switcher 展开+checkbox 勾选父子联动+选中底 blockNode/内容宽+showLine 连接线+autoExpandParent，OnTapAt 三通道命中） |
| kit 示例 | `examples/kit/tree`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十四个 🟩；4 官方 demo（基本/受控/块级/连接线）；api 51 去重逐名；coverage PASS（token 9） |

## 2026-11-24 修订（Tour v2 新组件闭环轮——第四十三个 🟩，F4 收官件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tour_props/render/state 新） | Tour 公开 API | +`Tour(props)`（声明式）；`TourProps`（Open·OpenSet/Current·CurrentSet/Steps/Arrow·ArrowSet/CloseIcon·CloseIconSet/DisabledInteraction/Gap·GapSet/Keyboard·KeyboardSet/Placement·PlacementSet/Mask·MaskSet/MaskColor*/Type/ZIndex·ZIndexSet/ScrollIntoViewOptions/IndicatorsRender/ActionsRender/Locale/ViewportW·H/OnChange/OnClose/OnFinish/TrackID）；`TourStepProps`（Target·TargetSet/Arrow·ArrowSet/CloseIcon·CloseIconSet/Cover·CoverSet/Title/Description/Placement·PlacementSet/OnClose/Mask·MaskSet/Type·TypeSet/NextButtonProps/PrevButtonProps/ScrollIntoViewOptions）；`TourButtonProps`；`TourToMaskProps`/`TourStepsToMask` 投影 G3；`TourInstance`（打洞遮罩 FillDRRect + 卡片 title/description/cover/indicators/actions/close 分区，OnTapAt 路由 G3 Next/Prev/Close/ClickHole） |
| kit 示例 | `examples/kit/tour`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十三个 🟩；4 官方 demo（基本/主色/无遮罩/右侧放置）；api 26 去重逐名；coverage PASS（token 9 含 arrow contentRadius/limitVerticalRadius） |

## 2026-11-24 修订（Notification v2 新组件闭环轮——第四十二个 🟩，F4 第九件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（notification_props/render/state 新） | Notification 公开 API | +`NotificationHost(props)`（声明式）；`NotificationProps`（Title/Description/Type/Duration·DurationSet/Key/Placement·PlacementSet/Closable·ClosableSet/ShowProgress/PauseOnHover·PauseOnHoverSet/IconName/Actions/OnClose/Width）；`NotificationHostInstance.OpenCard` 投影到 G2 NoticeQueueNotificationConfig；角落卡片渲染 |
| kit 示例 | `examples/kit/notification`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十二个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Message v2 新组件闭环轮——第四十一个 🟩，F4 第八件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（message_props/render/state 新） | Message 公开 API | +`MessageHost(props)`（声明式）；`MessageProps`（Content/Duration·DurationSet/Type/IconName/Key/PauseOnHover·PauseOnHoverSet/OnClose/MaxCount/Width）；`MessageHostInstance.OpenToast(MessageProps)` 投影到 G2 NoticeQueueMessageConfig；顶部居中 toast 渲染 |
| kit 示例 | `examples/kit/message`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十一个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Drawer v2 新组件闭环轮——第四十个 🟩，F4 第七件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（drawer_props/render/state 新） | Drawer 公开 API | +`Drawer(props)`（声明式）；`DrawerProps`（Open·OpenSet/Title/Content/Footer/Extra/Placement/Size·SizeSet/Closable·ClosableSet/Mask·MaskSet/MaskClosable/Keyboard·KeyboardSet/ViewportW·ViewportH/OnClose/AfterOpenChange）；`DrawerPlacement`（right/left/top/bottom）；`DrawerSize`；实例全屏遮罩+侧边面板+Esc 关闭 |
| kit 示例 | `examples/kit/drawer`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第四十个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Modal v2 新组件闭环轮——第三十九个 🟩，F4 第六件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（modal_props/render/state 新） | Modal 公开 API | +`Modal(props)`（声明式）；`ModalProps`（Open·OpenSet/Title/Content/OkText/CancelText/OkType/Width·WidthSet/Centered/Closable·ClosableSet/Mask·MaskSet/MaskClosable/Keyboard·KeyboardSet/Footer·FooterSet/ConfirmLoading/ViewportW·ViewportH/OnOk/OnCancel/AfterClose）；`ModalToHostConfig` 投影到 G1 配置；实例全屏遮罩+面板 |
| kit 示例 | `examples/kit/modal`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十九个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Menu v2 新组件闭环轮——第三十八个 🟩，F4 第五件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（menu_props/render/state 新） | Menu 公开 API | +`Menu(props)`（声明式）；`MenuProps`（Items/Mode/Theme/Selectable·SelectableSet/Multiple/SelectedKeys·SelectedSet/DefaultSelectedKeys/OpenKeys·OpenSet/DefaultOpenKeys/InlineIndent/Width/OnClick/OnSelect/OnOpenChange）；`MenuItem`（Kind 四态/Key/Label/Icon/Disabled/Children）；`MenuMode`；实例菜单列表+SubMenu 内嵌展开+选中高亮 |
| kit 示例 | `examples/kit/menu`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十八个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Dropdown v2 新组件闭环轮——第三十七个 🟩，F4 第四件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（dropdown_props/render/state 新） | Dropdown 公开 API | +`Dropdown(props)`（声明式）；`DropdownProps`（Items/Arrow·ArrowSet/Disabled/Placement/Trigger/Open·OpenSet/Child/OnClick/OnOpenChange）；`DropdownMenuItem`（Key/Label/Icon/Disabled/Divider）；实例菜单列表弹层 |
| kit 示例 | `examples/kit/dropdown`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十七个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Popconfirm v2 新组件闭环轮——第三十六个 🟩，F4 第三件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（popconfirm_props/render/state 新） | Popconfirm 公开 API | +`Popconfirm(props)`（声明式）；`PopconfirmProps`（Title/Description/OkText/CancelText/OkType/ShowCancel·ShowCancelSet/Icon/Disabled/Placement/Open·OpenSet/DefaultOpen/Trigger/Child/OnConfirm/OnCancel/OnOpenChange）；`PopconfirmShowCancel`；实例气泡（图标+title+description+取消/确认按钮 OnTapAt 分区） |
| kit 示例 | `examples/kit/popconfirm`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十六个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Popover v2 新组件闭环轮——第三十五个 🟩，F4 第二件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（popover_props/theme/render/state 新） | Popover 公开 API | +`Popover(props)`（声明式）；`PopoverProps`（Title/Content/Placement/Arrow·ArrowSet/Color/Wireframe/Open·OpenSet/DefaultOpen/Trigger/MouseEnterDelay/MouseLeaveDelay/Child/OnOpenChange）；`ResolvePopover` 官方 prepareComponentToken verbatim；实例气泡（title 行+wireframe 分隔线+content 多行+arrow） |
| kit 示例 | `examples/kit/popover`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十五个 🟩；4 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Tooltip v2 新组件闭环轮——第三十四个 🟩，F4 开门件 + K4 接线 + ingest embed 修复）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tooltip_props/theme/render/state 新） | Tooltip 公开 API | +`Tooltip(props)`（声明式）；`TooltipProps`（Title/Placement/Arrow·ArrowSet/Color/Open·OpenSet/DefaultOpen/Trigger/MouseEnterDelay/MouseLeaveDelay/Child/OnOpenChange）；`TooltipPlacement`；`TooltipPlacementOf`/`TooltipArrowVisible`；`ResolveTooltip` 官方 prepareComponentToken verbatim；实例气泡面+placement 偏移 |
| kit | `ui/kit`（window.go） | +`Window.SetOverlayCount(band,n)`/`OverlayCounts()` | 窗口级浮层计数注册表（生产语义：自动化/远程/a11y 读浮层栈深度）；K4 采集源 |
| uitest | `uitest`（run.go） | real driver `Overlays` 从空 map 改 `d.win.OverlayCounts()` | K4 overlay 断言采集接线（Tooltip 首用） |
| spectools | `scripts/spectools`（ingest.go/coverage.go） | `<embed src="./shared/...">` 就地展开 | tooltip/popover/popconfirm/skeleton 共享表纳入对账；skeleton spec 补 classNames/styles |
| kit 示例 | `examples/kit/tooltip`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十四个 🟩；5 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（Upload v2 新组件闭环轮——第三十三个 🟩，F3 第九件 + G6 目录归位）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（upload_kit_widget.go/upload_component.go 新） | Upload 声明式组件 | +`Upload(props)`（声明式，复用 G6 UploadProps）；`UploadInstanceWidget`/`BuildUploadWidget`/`ResolveUploadPaint`/`UploadPaintResolved`；text/picture-card 文件列表渲染+触发+移除+拖拽区 |
| kit 示例 | `examples/kit/upload`（新，F3 组件窗）+ `examples/kit/upload-semantics`（G6 能力窗归位） | doc.Page 窗 + spec v2 + fp 车道 | 第三十三个 🟩；5 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（ColorPicker v2 新组件闭环轮——第三十二个 🟩，F3 第八件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（color_picker_props/theme/render/state 新） | ColorPicker 公开 API | +`ColorPicker(props)`（声明式）；`ColorPickerProps`（Value·ValueSet/DefaultValue/Disabled/DisabledAlpha/AllowClear/ShowText/Format/Size/Variant/Status/Presets/Open·OpenSet/Width/OnChange/OnOpenChange）；`ColorPickerFormat`；`ColorPickerFormatString`；`ResolveColorPicker` 官方 mergeToken verbatim；实例颜色面板（饱和度方块点击取色+滑块+预设） |
| kit 示例 | `examples/kit/color-picker`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十二个 🟩；6 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-24 修订（TimePicker v2 新组件闭环轮——第三十一个 🟩，F3 第七件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（time_picker_props/render/state 新） | TimePicker 公开 API | +`TimePicker(props)`（声明式）；`TimePickerProps`（Value·ValueSet/DefaultValue/Placeholder/Format/Size/Variant/Status/Disabled/AllowClear/Open·OpenSet/Use12Hours/HourStep/MinuteStep/SecondStep/ShowNow/Width/OnChange/OnOpenChange）；`TimePickerStep`；实例时/分/秒三列面板（复用 DatePicker time 几何） |
| kit 示例 | `examples/kit/time-picker`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十一个 🟩；6 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..004 |


## 2026-11-23 修订（DatePicker v2 新组件闭环轮——第三十个 🟩，F3 第六件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（date_picker_props/theme/render/state 新） | DatePicker 公开 API | +`DatePicker(props)`（声明式）；`DatePickerProps`（Picker/PickerSet/Value·ValueSet/DefaultValue/Placeholder/Format/Size/Variant/Status/Disabled/AllowClear/Open·OpenSet/Width/MinDate/MaxDate/DisabledDate/OnChange/OnOpenChange）；`DatePickerPicker`；`DatePickerPickerKind`/`DatePickerIsDateDisabled`；`ResolveDatePicker` 官方 initPanelComponentToken verbatim；实例日历面板 6×7 网格 |
| kit 示例 | `examples/kit/date-picker`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第三十个 🟩；5 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..005 |


## 2026-11-23 修订（Mentions v2 新组件闭环轮——第二十九个 🟩，F3 第五件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（mentions_props/render/state 新） | Mentions 公开 API | +`Mentions(props)`（声明式）；`MentionsProps`（Options/Value·ValueSet/DefaultValue/Placeholder/Size/Variant/Status/Disabled/AllowClear/Prefix/Split/Rows/Width/OnChange/OnSearch/OnSelect）；`MentionsPrefix`/`MentionsSplit`；实例多行输入内核+@ 触发建议下拉+选后拼接 prefix+name+split |
| kit 示例 | `examples/kit/mentions`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十九个 🟩；5 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..005 |


## 2026-11-23 修订（AutoComplete v2 新组件闭环轮——第二十八个 🟩，F3 第四件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（auto_complete_props/render/state 新） | AutoComplete 公开 API | +`AutoComplete(props)`（声明式）；`AutoCompleteProps`（Options/Value·ValueSet/DefaultValue/Placeholder/Size/Variant/Status/Disabled/AllowClear/Backfill/Open·OpenSet/DefaultOpen/ListHeight/Width/OnChange/OnSelect/OnOpenChange）；实例可输入触发框+建议下拉叠层+输入过滤+backfill |
| kit 示例 | `examples/kit/auto-complete`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十八个 🟩；5 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..005 |


## 2026-11-23 修订（Select v2 新组件闭环轮——第二十七个 🟩，F3 第三件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（select_props/theme/render/state 新） | Select 公开 API | +`Select(props)`（声明式）；`SelectProps`（Options/Value·ValueSet/DefaultValue/Mode/Placeholder/Size/Variant/Status/Disabled/AllowClear/ShowSearch/**NotFoundContent·NotFoundContentSet**/Open·OpenSet/MaxCount/MaxTagCount/Prefix/ListHeight/Width/OnChange/OnSelect/OnDeselect/OnOpenChange）；`SelectOption`；`SelectMode`（single/multiple/tags）；`ResolveSelect` 官方 prepareComponentToken verbatim；`SelectIsMultiple`/`SelectHas`/`SelectResolveValue` |
| theme | `ui/theme`（tokens.go/algorithm.go） | +`Tokens.ControlItemBgHover`/`ControlItemBgActive` | antd alias.ts:96/97 = colorFillTertiary/colorPrimaryBg；Select optionActiveBg/optionSelectedBg 依赖 |
| kit 示例 | `examples/kit/select`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十七个 🟩；7 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..007 |


## 2026-11-23 修订（InputNumber v2 新组件闭环轮——第二十六个 🟩，F3 第二件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_number_props/theme/render/state 新） | InputNumber 公开 API | +`InputNumber(props)`（声明式）；`InputNumberProps`（Value/ValueSet/DefaultValue/Min/Max/Step/Precision/Controls/Disabled/ReadOnly/Placeholder/Size/Variant/Status/Prefix/Suffix/DecimalSeparator/Width/OnChange/OnStep）；`ResolveInputNumber` 官方 prepareComponentToken verbatim；`FormatInputNumber`/`InputNumberClamp`/`InputNumberStep`；实例步进器 stepBy |
| spectools | `scripts/spectools/coverage.go` | `prepareComponentTokenKeys` 读 token.ts 回退 | style/index.ts 仅 import 转发时读同目录 token.ts（input-number/button token 定义在独立 token.ts） |
| kit 示例 | `examples/kit/input-number`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十六个 🟩；6 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..008 |


## 2026-11-23 修订（Input v2 新组件闭环轮——第二十五个 🟩，F3 开门件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_props/theme/render/state/family 新） | Input 公开 API | +`Input(props)`/`InputTextArea`/`InputSearch`/`InputPassword`/`InputOTP`/`InputGroup`（声明式）；`InputProps`（Value/ValueSet/DefaultValue/Placeholder/Size/Variant/Status/Disabled/AllowClear/Prefix/Suffix/ShowCount/MaxLength/Count/Width/OnChange/OnPressEnter/OnClear/OnSuffixTap/Styles）；`InputTextAreaProps`/`InputSearchProps`/`InputPasswordProps`/`InputOTPProps`/`InputGroupProps`；`ResolveInput` 官方 initComponentToken verbatim；`InputBorderColor`/`InputActiveShadowColor`；实例内嵌 textinput.Box 编辑内核 |
| theme | `ui/theme`（tokens.go/algorithm.go） | +`Tokens.ControlOutline`/`ColorErrorOutline`/`ColorWarningOutline` | antd alias.ts getAlphaColor(colorXxxBg,colorBgContainer)；Input 焦点环依赖 |
| kit 示例 | `examples/kit/input`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十五个 🟩；11 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..007 |


## 2026-11-23 修订（FloatButton v2 新组件闭环轮——第二十四个 🟩，F2 波次收官）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（float_button_props/theme/render/state/group 新） | FloatButton 公开 API | +`FloatButton(props)`/`FloatButtonGroup(props)`/`FloatButtonBackTop(props)`（声明式）；`FloatButtonProps`（Type/Shape/Icon/Content/Disabled/Badge/OnClick/TrackID）；`FloatButtonGroupProps`（Shape/Type/Trigger/Open·OpenSet/Placement/CloseIcon/Disabled/Children/OnOpenChange）；`FloatButtonBackTopProps`（VisibilityHeight/Duration/OnClick）；`FloatButtonBadge`；`ResolveFloatButton` 官方 mergeToken verbatim；`FloatButtonIsMenuMode`/`FloatButtonBackTopVisible` |
| kit | `ui/kit`（window.go） | +`Window.ScrollToTop(durationMs)` | FloatButton.BackTop 回顶语义（页面滚回 0） |
| kit 示例 | `examples/kit/float-button`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十四个 🟩；11 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..007 |


## 2026-11-23 修订（Segmented v2 新组件闭环轮——第二十三个 🟩，F2 第七件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（segmented_props/theme/render/state 新） | Segmented 公开 API | +`Segmented(props) Widget`（声明式）；`SegmentedProps`（Options/Value·ValueSet/DefaultValue·DefaultSet/Block/Disabled/Size/Vertical/Orientation/Shape/Name/OnChange/Styles/TrackID）；`SegmentedOption`（Label/Value/Icon/Disabled/Tooltip）；`SegmentedStyles`（RootBg/RootRadius/ItemBg/IconColor/LabelColor）；`SegmentedValue`（any）；`ResolveSegmented` 官方 genSegmentedStyle verbatim；`SegmentedInstance`（单 paint 面 + OnTapAt 命中反查）；`SegmentedValueEqual`/`SegmentedIsVertical`/`SegmentedResolveInitialValue` |
| theme | `ui/theme`（tokens.go/algorithm.go） | +`Tokens.ColorTextLabel` 字段 | antd alias.ts:69 = colorTextSecondary（Segmented itemColor 依赖） |
| kit 示例 | `examples/kit/segmented`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十三个 🟩；13 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；挂账 DIFF-001..005 |


## 2026-11-23 修订（QRCode v2 新组件闭环轮——第二十二个 🟩，F1 收官 + 命令式全重写）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（qrcode_state.go 重写） | +`QRCode(props) Widget`（声明式入口） | Flutter W1-W7：qrcodeWidget/CreateState/Build 纯函数；cover 层 Stack 组合；expired 整块 Interactive 刷新；loading ticker 推 spin |
| kit | `ui/kit`（qrcode_props.go） | QRCodeProps +`Styles`/`IconBuf`/`TrackID` 字段；`QRCodeStatusRender` 签名 `func(info) Widget`（原 string）；+`QRCodeStyles`（RootBg/RootBorder/CoverBg/CoverColor）；`ResolveQRCodeLocale` zh 真值修正（二维码过期/点击刷新/已扫描） | 命令式全重写（用户裁决）；statusRender 扩 Node 形态 |
| kit | `ui/kit`（qrcode_render.go） | `QRCodeInstance` 改产 base paint 面；+`RenderType()`/`Update`/`Values`/`Generate`/`CoverText`/`ClickRefresh`/`SetOnRefresh`/`HolderContent` 查询门面 | 声明式实例；base 画根框+矩阵+icon excavate，cover 归 widget 层 |
| kit | `ui/kit`（qrcode_theme.go） | +`ResolveQRCodeStyled(seed, props)` | Styles 覆盖消费；border=colorSplit、root=colorWhite、cover@0.96 |
| spectools | `scripts/spectools/coverage.go` | `isSepRow` 认对齐冒号（`:--`/`:---:`） | qr-code/color-picker 表头 `:--` 分隔行不泄漏为 prop |
| spectools | `scripts/spectools/api_audit.go` | `pascal` 缩写白名单（qr→QR/ui→UI/id→ID/url→URL） | qr-code→QRCodeProps 与实现 struct 命名对齐 |
| kit 示例 | `examples/kit/qr-code`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第二十二个 🟩；10 官方 demo 卡；四主题 audit failed=0 + 指纹 Δ=0；命令式全重写；挂账 DIFF-001..005 |


## 2026-11-23 修订（Slider v2 新组件闭环轮——第二十一个 🟩，F2 第六件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（slider_props/theme/render/state 新） | Slider 公开 API | SliderProps（Min/Max/Step/Value·ValueSet 三态受控/DefaultValue/Dots/Disabled/Width 显式轨道宽/OnChange/OnAfterChange/Styles.TrackColor·HandleColor/TrackID）；ResolveSlider 官方 slider/style/index.ts prepareComponentToken verbatim（handleSize=controlHeightLG/4=10/hover=controlHeightSM/2=12、railSize=4·dotSize=8·rootH=12 Fixed、handleLineWidth=lineWidth+1=2/hover+1.5、railBg=colorFillTertiary/trackBg=colorPrimaryBorder、disabled handle=FastColor onBackground 实色化）+SliderRange 归一化+SliderSnap 吸附（handle 中心对位 [handle/2,w-handle/2]→[min,max]→step 取整）+SliderHandleX 反算;SliderInstance 实例模式（rail/track/handle/dots 全 paint 面读活态零重建；OnTapAt 点击跳转+OnDragMove 拖动吸附+OnDragEnd 收尾三通道） |
| behavior | `ui/kit/internal/behavior`（interactive_region.go） | +`InteractiveRegion.OnDragMove`/`OnDragEnd`（导出字段） | press-drag 通道：按下期间每次 Move 带 region-local 命中点（OnDragMove）+ up/cancel 收尾一次（OnDragEnd）；nil-gated（未设的存量组件零行为变化）；与 OnTapAt 同一 local 空间（Rate 半区命中/Slider 吸附共用底层命中点） |
| uitest | `uitest/audit`（case.go） | +`DragRef`/`Op.Drag` | press-drag-release 操作（from→to TargetRef）；声明式用例拖动断言通道 |
| uitest | `uitest`（run.go） | +`genericRealDriver.injectDrag`（行为修订） | from→to 8 步插值，每步等一帧 present（拖动吸附按真实 move 序列驱动），up 走 down-time path |
| spectools | `scripts/spectools/schema.json` | +`op.drag`（from/to targetRef） | 声明式用例 schema 纳入 drag 操作 |
| kit 示例 | `examples/kit/slider`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第二十一个 🟩；官方对账 restyle red=0 unmatched=0；四主题 audit failed=0（default skipped=0；dark/compact/dark-compact 各 skipped=6=B-* theme 门控）；坑记档：spec 猜值必红第四度——点击中心 expect 160 实为 50（range 0..100，x=160→usable155/310=50%）、拖动终点 expect 192 实为 60；tap 的 mouseup 触发 onChangeComplete(=OnDragEnd) 一次（官方语义），after_count 按鼠标松开累计（B-sl1 tap 1 + B-sl2 drag 1 = 2） |



| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`StrokeRectBorder`（函数） | CSS border-box 内缩+绝对坐标物理网格对齐的直角/圆角边框描边（L3 crisp-border 原语；decor/icon_card 已切用） |
| rendering | `ui/rendering`（draw.go） | +`FillBorderBands`（函数） | 逐边边框填充带（设备像素对齐 + skip 四边——border-collapse 语义） |
| rendering | `ui/rendering`（layer_build.go） | viewport 层构建 +滚动条 overlay 层 | 非导出；视口右缘 10px 滑块/轨道（key=0 全矢量重放），修"滑块不显示" |
| rendering | `ui/rendering`（scrollable.go） | Scrollable +`handleScrollbarDrag`（非导出方法）+ thumbDrag/thumbGrabDY 字段（非导出） | 滑块拖拽+轨道点击跳转交互 |
| rendering | `ui/rendering`（viewport.go） | RenderViewport +builtScrollX/Y/builtScrollValid（非导出）；SetScrollOffset X 恒 0（行为修订） | 垂直视口水平偏移恒 0（Flutter 垂直 ScrollView 语义） |
| rendering | `ui/rendering`（viewport.go） | NewRenderViewport 初始化 `maxScrollX=-1` 哨兵；setScrollOffset 对 maxScrollX<0（未布局）先放行正偏移、Layout 夹紧；MaxScrollX() 未设返回 0（行为修订，非导出语义） | K5：布局前 SetScrollOffset 不再把编辑框长单行光标偏移钳成 0 |
| rendering | `ui/rendering`（text_layout.go/layout_cache.go/layout_update.go） | `buildCaretsForLineWithRuns`/`materializeWrappedRow`/`rowLines(Parts)`/`partLines`/`rowSpan`/`wrapSpan` 增 `fontSize,approxCharW` 参数（内部）；删死函数 `buildCaretsForLine` | K5：无 face 估算字宽由写死 10.0 改为 `fontSize*approxCharW`，与 measureLine/naturalWidth 同源；行缓存 key 补 `aw` |
| scene | `ui/scene`（layer.go） | ClipRectLayer +`FullAreaDamage` 字段 | 滚动位移帧全区域 damage 预测标记 |
| scene | `ui/scene`（textured.go） | +`snapTranslateX/Y`（非导出函数）；光栅期纯平移物理取整 | Flutter snapOffsetToPixel 语义 |
| prim | `ui/kit/internal/prim`（decor.go） | DecorSpec +`NoSides`/`FixedW`/`FixedH` 字段；边框分支改 FillBorderBands（直角） | 逐边边框 + 装饰盒尺寸钉住 |
| embedder | `ui/embedder`（pipeline_app.go） | PipelineApp +`RetainedSnapshotImage`/`CompositeSurfaceImage`（方法）；RetainedSnapshot 抽 replayComposite 共享闭包 | 内存读帧（V1 禁图证据通道）+ 滚动帧全区域 damage |
| application | `ui/application`（app.go） | Window +`SnapshotImage`/`CompositeSurfaceImage`（方法） | 透传 |
| kit | `ui/kit`（window.go） | Window +`SnapshotImage`/`CompositeSurfaceImage`（方法） | 透传 |
| uitest | `uitest/audit`（case.go/driver.go/run.go） | Op +`ScrollTop` 字段（executor-builtin）；cleanupOps 每例前后滚回顶部 | K3：用例间滚动残留会让后一例锚点被 ScrollY 换算到画外 → 区域空（TY-r1 root） |
| uitest | `uitest/run.go` | Driver.SaveEvidence 语义改数字指纹 JSON；captureFrame 内存读帧 | 禁图硬规（用户裁决） |
| 示例框架 | `examples/internal/doc`（doc.go） | tableRow +lastRow 参数与 NoSides 摆边；API 行文本 | border-collapse 语义 |
| kit | `ui/kit`（cascader_props.go / cascader_render.go / cascader_state.go） | Cascader 补齐：CascaderOption +`IsLeaf`；CascaderProps +`MultiValue/MultiValueSet/DefaultMultiValue/OnChangeMulti/MaxTagCount/ShowSearch/SearchValue/SearchValueSet/Filter/OnSearch/NotFoundContent/NotFoundContentSet/OnClear/LoadData`；-`ExpandTrigger`（仅 click 展开）；CascaderInstance +`MultiValue()/SearchText()`；state.Build 初始 open 也登记出流面板 | F3 Cascader 收口：多选/搜索/异步加载/locale 空态（2026-11-27） |

行为修订（API 面零增删）：①`ui/rendering` 行盒语义切 CSS/Flutter（见 RENDER_API_CATALOG render/text 行 2026-11-21 注）；②字重链装族（同上）；③垂直视口 scrollX 恒 0；④光栅期纯平移物理取整。

## 2026-11-21 修订（typography v2 回归补齐轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（typography_theme.go） | ResolvedTypography：`Bold bool` **删除**，+`Weight text.FontWeight` | 字重真源接线：Title/Strong→600（antd fontWeightStrong=600，typography mixins getTitleStyle）；其余 0=face default。Bold 原字段零消费者，接口全量切换制一次切换 |
| kit | `ui/kit`（typography_widget.go/typography_state.go） | BuildTypography/applyResolved 接线 `SetFontWeight`（非导出调用面） | applyResolved 无条件双向往返（0=face default 是真实目标态，Strong true→false 必须去粗） |
| uitest | `uitest/run.go` | genericRealDriver.EvalContext/resolvePoint 锚矩形视口换算（行为修订，API 面零增删） | 布局树 Offset=页面坐标、Snapshot/指针注入=视口坐标——滚动后快照扫描与点击注入统一减 ScrollY（typography TY-r4 暴露的执行器洞） |

行为修订（API 面零增删）：①typography 窗内 Title/Strong 真切 600 字重（依赖既有字重链）；②uitest 真窗断言坐标系统一为视口系（headless ScrollY=0 不受影响）。

## 2026-11-21 修订（旧标准废止 + api-audit 执法轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 工具 | `scripts/spectools`（api_audit.go） | +`cmdAPIAudit`（api-audit 子命令） | spec.api 逐行 ↔ kit props 字段+消费链三态对账（C10）；props-shell=红不是 DIFF |
| 文档 | DEV_MODE §6.8/C9/C10/§9、MASTER_PLAN、AGENTS | API 实现面层第六真相源 + 两条规则 + 门禁执法行；旧验收制废止声明 | 计划层堵"镜像≠落实"假绿洞（typography 空壳实测入规） |

行为修订（API 面零增删）：旧验收制（-auto-only/PNG-Golden/探针）废止删除，历史组件一律 v2 重认证。

## 2026-11-21 修订（Flutter 语义口径轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（typography_props.go） | TypographyProps **删除** `ClassNames`/`Styles`（map） | web CSS 钩子照抄字段（C11 裁决）；原零消费空壳，语义结构样式经 token 直出 |
| kit | `ui/kit`（divider_props.go） | DividerProps **删除** `ClassNames`（map） | 同上；类型化 DividerStyles 保留（正确的 Flutter 语义覆盖面） |
| 工具 | `scripts/spectools`（api_audit.go） | api-audit diff 态承接 web-only 语义等价标注（DIFF-012） | divider api-audit red=0；typography 17 红=真欠账（Flutter 语义修复批次） |

## 2026-11-21 修订（divider 标绿轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| uitest | `uitest/fingerprint`（新包） | `Extract`/`WriteBaseline`/`LoadBaseline`/`Diff`/`CompareStyles`/`RectDiff`/`StyleRow`（色值网格/墨迹行带/基线对账/样式对账） | §10.1 数字证据提取器；位图只在管道内消化 |
| examples | `examples/kit/divider`（fp_restyle.go 新） | `-fp baseline/check/restyle` 三通道 | 我方回归基线+官方↔我方对账入口 |
| scripts | `scripts/browserbase/`（新） | entry_divider.jsx/bundle_divider.mjs/read_divider.mjs | 官方 demo esbuild 打包+playwright DOM 读数器（node_modules 不入库） |

## 2026-11-21 修订（typography 清红标绿轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（text.go/text_picture.go） | RenderText +`Italic` 字段/`SetItalic`/`IsOverflowed`；italicSkew 三路挂载（paint/record/paintRuns） | 合成斜体（Flutter fallback 口径 skew −0.25，advance 不变）+省略状态查询（Truncated+MaxWidth 自然宽双判定） |
| kit | `ui/kit`（typography_render.go 新） | buildTypographyRoot 组装根 + 操作符钮/展开钮/suffix 文本/Link 点击区 | Flutter 组合语义：chip=DecoratedBox 收缩、操作符=InteractiveRegion+antd 图标（copy/edit/check）、Copied 态切勾 |
| kit | `ui/kit`（typography_theme.go） | ChipBg/ChipBorder 对齐官方 getResetStyles 常量 + KbdBg 新字段 | rgba(150,150,150,0.1/0.06)+border rgba(100,100,100,0.2) |
| kit | `ui/kit`（typography_state.go） | TypographyInstance +root/lastEllipsed；Node() 返回组装根；applyExpansion/applyResolved MaxLines+Italic 双向同步 | 绑定 relay 打组装根 |
| uitest | `uitest/fingerprint`（lane.go 新） | `Lane`（通用基线车道：就绪等待+帧缓冲读回+基线/check） | divider fpRun 重构接入；typography 基线首采 31 墨带 Δ=0 |

## 2026-11-21 修订（typography 真窗交互对标轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（flex.go） | Flex.Layout 非 flex 子项 main 轴 **Unbounded** 测量（行为修订） | Flutter RenderFlex.performLayout 对齐：嵌套 Flex 收缩取自然宽，flex share 不被拉伸宽吃光（typography 操作符行实测） |
| behavior | `ui/kit/internal/behavior`（interactive_region.go） | InteractiveRegion.HitTest 区域语义修正（行为修订） | bounds 内命中一律归 region（Flutter GestureDetector）；嵌套 region 内层优先；纯 OnPaint 盒 bounds 自命中 |
| kit | `ui/kit`（typography_state.go） | 受控 ToggleExpand 的 OnExpand 改传目标态（行为修订） | antd onExpand info.expanded=点击后目标值 |

## 2026-11-21 修订（dark/compact 主题派生轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme`（seed.go 新） | `Seed` 类型 + `DefaultSeed()` | antd 6.5.1 seed.ts 逐字镜像（13 预设色+颜色/字体/线/动效/圆角/尺寸/控件/zIndex/开关种子） |
| theme | `ui/theme`（algorithm.go 新） | `DefaultAlgorithm(Seed) Tokens` / `DarkAlgorithm(Seed, Tokens) Tokens` / `CompactAlgorithm(Seed, Tokens) Tokens` | 官方派生流水线 1:1（themes/{default,dark,compact}/index.ts + shared/gen*.ts + util/alias.ts）；生产（DefaultTokens 经此派生，kit 全量消费） |
| theme | `ui/theme`（algorithm.go） | `DarkTokens()` / `CompactTokens()` / `DarkCompactTokens()` | 三套主题便捷入口（暗/紧凑/暗+紧凑叠加）；已验证待接线（组件暗色用例随各组件轮回填，theme_dark_test.go 消费断言绿） |
| theme | `ui/theme`（palette.go 新） | `GeneratePalette(Color, dark bool) [10]Color` + `PresetBaseColors` | @ant-design/colors generate() 1:1 移植（HSV 阶梯+暗色 darkColorMap 混色）；生产（genColorMap 消费）；PresetBaseColors 待 Tag 等组件消费；260 预设调色板值对官方 JSON 全匹配 |
| theme | `ui/theme`（fastcolor.go 新） | 内部 fc 颜色数学（不公开） | @ant-design/fast-color 等价（HSL/HSV 转换/lighten/darken/mix/setA/格式化，jsRound=Math.round 语义） |
| theme | `ui/theme`（tokens.go） | Tokens +`ColorShadow` +`ColorPrimaryBorderHover` 字段 | 官方 map token 补全（阴影派生源/暗色 primaryBgHover 源） |
| theme | `ui/theme`（tokens.go） | `DefaultTokens()` 硬编码字面量→算法派生（行为修订） | 单一实现收敛；全字段对官方 node 提取值 130/130 匹配；修正三处存量转录误差：colorSplit rgba(0,0,0,0.06)→rgba(5,5,5,0.06)（util/getAlphaColor 反解混合）、colorErrorBorder #ffa39e→#ffccc7（官方 errorColors[3]）、boxShadow 改官方多行原文格式；渲染像素零漂移（divider/typography fp Δ=0） |
| theme | `ui/theme`（testdata/） | tokens_{default,dark,compact,dark_compact}.json + seed.json | node 跑真实 antd 6.5.1 包提取（scripts/browserbase/extract_tokens.mjs，styletruth token 层首实例）；黄金值测试 algorithm_test.go 逐字段对账 |

## 2026-11-22 修订（官方对账工具通用化轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| scripts | `scripts/spectools`（styletruth.go 新） | `styletruth` 子命令（--tokens / --component [--theme/--demos/--profile/--width/--selector/--out]） | DEV_MODE §6.8 官方真值提取编排入口；token 层+DOM 计算样式读数层；产物落 testdata/official_dom_<theme>.json |
| scripts | `scripts/browserbase`（bundle_demo.mjs/read_demo.mjs 新） | 通用打包器（官方 index.md demo 目录解析+四主题）+ 通用读数器（generic 55 项 computed style+伪元素+结构树 / divider 旧契约+card 字段）+ chromium 缓存回退 | 任意组件官方侧数字真值；divider 专用版退役（bundle_divider/entry_divider/read_divider git rm） |
| kit示例 | `examples/kit/divider`（fp_restyle.go） | 卡感知配对（matchKey +card）+ 豁免按卡名/实例文本挂（marginExempt/titleColorExempt），删全局索引硬编码 | demo 顺序无关（官方序/旧序双跑 red=0/112 行实证）；DIFF-013/014 语义不变 |
| kit 示例 | `examples/kit/{divider,icon}/testdata` | official_dom_default.json（divider +dark） | 官方侧 DOM 读数真值入 testdata（对账可复跑，零截图） |

## 2026-11-22 修订（Icon v2 重认证轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（icon_props.go） | IconProps **删** ClassName/RegistryName（接口全量切换） | 零消费空壳（C9/C11：className=web CSS 钩子 DIFF-005；RegistryName 死字段）；全仓零引用实证 |
| kit | `ui/kit`（icon_registry.go） | NewIcon 作用域解析（lookupIconSourceScoped 新内部函数）；SetTwoToneColorGlobal/SetTwoToneColorsGlobal 直赋语义（行为修订） | IconfontOptions.Sources 消费（scriptUrl[] 序 last-wins，旧全局查找越界）；全局色空串清空 bug 修（官方 setTwoToneColor 直赋） |
| uitest | `uitest/audit`（runner.go） | CaseReport +`Assertions []AssertionEvidence`（逐断言 kind/value/ok/skip） | V2 报告明细必查落地：pass 用例也落证据值（旧报告仅 status 无法核读断言真求值） |
| uitest | `uitest`（run.go） | waitForPresents 新内部函数；injectHover/injectClick 改等呈现帧（行为修订） | 状态改变注入等 Presents（上屏可观测信号）而非 Frames（构建）——快照新鲜度 flake 根因修（DEV_MODE V13） |
| uitest | `uitest/fingerprint`（fingerprint.go） | WriteBaseline 自建目录 | 新组件首播种不再因目录缺失红 |
| scripts | `scripts/spectools`（api_audit.go） | Func./Options. 标注分支 + 多 props 文件主 struct 定位 | 函数型/配置结构型 API 消费链对账；多组件 props 文件（IconProps+IconCardProps）取含主 struct 者 |
| scripts | `scripts/spectools`（specgen.go） | 骨架键名 tokenDefaults/styleFns（camelCase 修） | 旧 snake_case 产物 schema 校验红 |
| kit 示例 | `examples/kit/icon` |窗 v2 重写（doc.Page 五件套+fixtures 单源 20+842+API 表 13 行+fp/restyle 车道）；specauto v1 退役 | 第三个 🟩 v2 组件；官方 DOM 对账 20 行 0 红（fp_restyle.go 新，嵌套 span 矩形去重） |

## 2026-11-22 修订（三家暗色/紧凑用例回填轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| uitest | `uitest`（run.go） | `ThemeTokens(name)` 新；`RunHeadless`/`RunReal` +themeName 参数（接口全量切换）；MoveOut/ScrollTo/Wheel 等呈现帧（行为修订，V13 扩全族） | 四主题车道；滚动/状态改变注入等 Presents（偏移变化判据，no-op 不等） |
| uitest | `uitest/audit`（case.go/runner.go） | Case +`Theme`；Runner +`Theme`；runCase given 前置先执行再取 colorDelta 基线（行为修订） | 用例主题门控；基线竞态根因修（given 前取基线读到滚动前帧） |
| uitest | `uitest/specprobe`（specprobe.go） | tokenField 硬编码白名单→反射通用映射（行为修订） | camelCase→Tokens 字段全量覆盖（旧白名单漏 fontSizeHeading*/marginXXS 致期望静默不解析） |
| kit 示例 | `examples/kit/{divider,typography,icon}` | -theme flag三车道通用 + fp 主题基线分文件；divider themeFor 手工覆盖**删除**（收敛算法派生） | 四象限×三主题：headless 12/12+真窗 12/12+fp 12/12 全绿 |
| kit 示例 | `examples/kit/*/spec.json` | G-08 主题用例 +9 + 暗色真窗像素 +3；23 处字面量期望 token 化；主题敏感像素用例 default 门控 | schema case.theme 字段（enum 含 default） |

## 2026-11-22 修订（Tag v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tag_props/tag_theme/tag_render/tag_state/tag_widget 新） | Tag/CheckableTag/CheckableTagGroup 全家族公开 API | TagProps（variant/color/closable/closeIcon/onClose prevent/disabled/href+OnLinkClick/Styles/MotionEntrance/TrackID）；CheckableTagProps 完全受控；GroupProps 单/多选×受控/非受控；ResolveTag/ResolveCheckableTag/GroupToggle/GroupChecked fact 面 |
| theme | `ui/theme`（algorithm.go） | `OnBackground`/`WithLightness`/`BlendAlphaColor` 公开 + Tokens +ColorInfoBg/ColorInfoBorder/ColorBorderDisabled | FastColor.onBackground 合成/HSL l=0.95 自定义色底/getAlphaColor 反解；三官方 map token 补全（黄金对账 133 字段） |
| kit | `ui/kit`（track.go） | `TrackNode`/`UntrackNode` 公开 | 测量原语 render 层面（组件内部锚：close 热区/Group 选项） |
| kit | `ui/kit`（window.go） | `Window.Rebuild` 公开 + pageScrollable 跳 detached | 宿主受控翻指针后刷 props 流（Flutter 宿主 setState 等价）；detached viewport 泄漏防护 |
| kit | `ui/kit`（widget.go/element.go/state.go/widgets_components.go） | renderChildUpdater 接口 + singleChildElement.refreshRender updater 分支 + StateWithUpdate.DidUpdateWidget(old,next)（签名全量切换）+ ScrollView.updateRenderChild | **viewport 持久化修复**：祖先刷新不再重建 viewport（scroll 状态存活+命中同步+Scrollable 不泄漏）；受控 props 流到 State |
| uitest | `uitest`（run.go） | WaitFor 通用 frames:N + ms:N（行为修订） | 旧只认 frames:30 其余落 3 帧——动画时长等待假红根因 |
| scripts | `scripts/spectools`（api_audit.go） | Struct.Field 通用标注面（props 文件任意导出 struct） | 组件家族多 Props 对账（Tag 四 struct；旧只认主 Props） |
| kit 示例 | `examples/kit/tag`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 + scroll_rebuild 回归守卫 | 第四个 🟩；官方对账 355 行 0 红 |

## 2026-11-22 修订（Badge v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（badge_props/theme/render/state 新） | Badge/Ribbon 公开 API | BadgeProps（count/dot/status/color/size/overflow/showZero/offset/title/text/Child+ChildW/H/Styles/Href+OnLinkClick）；RibbonProps（text/color/placement/Child）；ResolveBadge/ResolveRibbon fact 面 |
| kit | `ui/kit`（interactive_widget.go 新） | `Interactive` widget 原语 | GestureDetector 语义 widget 面（链接徽标/可点击件复用） |
| theme | `ui/theme`（algorithm.go） | `ParseCSSColor` 公开 | hex/rgb/rgba/hsl/hsla/hwb 全 CSS 色语法（FastColor 等价；官方 colorful hsl/hwb 真值） |
| kit 示例 | `examples/kit/badge`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第五个 🟩；官方对账 125 行 0 红 |

## 2026-11-22 修订（Avatar v2 新组件闭环轮）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（avatar_props/theme/state 新） | Avatar/AvatarGroup 公开 API | AvatarProps（shape/size/sizeNum/icon/children/SrcBuf/gap/onError/Styles）；AvatarStyles（Bg/Color）；ResolveAvatar/AvatarTextScale/ResolveAvatarGroup；square radius=borderRadius token（不随数值尺寸变） |
| kit 示例 | `examples/kit/avatar`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第六个 🟩；官方对账 51 行 0 红；fixtures 精确镜像官方 demo |

## 2026-11-22 修订（Card v2 新组件闭环轮——第七个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`DrawRoundRectShadow`（函数） | Flutter 标准（Impeller spot 模型）圆角矩形投影门面：render.Canvas.DrawShadow 已在 Canvas 接口（P4.1），kit/组件侧由此统一走标准阴影，不再手写近似；elevation 逻辑像素、色传 0.25 spot 系数前值（黑 0.64→有效 0.16） |
| kit | `ui/kit`（card_props/theme/render/state 新） | Card/CardGrid 公开 API | CardProps（Title/Extra/ExtraHref/OnExtraClick/Actions/Bordered/Variant/Hoverable/Size/Type/Loading/Children/Body/Meta/W/H/Styles/TrackID）；CardMetaProps（Title/Description）；CardStyles（HeaderBg/BodyBg/BorderColor 类型化 C11）；CardGridProps；DefaultCardProps/DefaultCardGridProps；ResolveCard/ResolveCardGrid→ResolvedCard/ResolvedCardGrid；BuildCard(ctx,props,face)→CardInstance（Outer/Size/updateProps 实例模式） |
| kit | `ui/kit`（theme tokens） | +ColorFillAlter/ColorTextDescription/BoxShadowCard | alias 层三 token（algorithm.go applyAlias），officialMap 黄金对账同步进三字段 |
| kit 示例 | `examples/kit/card`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第七个 🟩；官方对账 22 行 0 红（variant×type 签名匹配）；fixtures 11 card+3 grid 单源 |
| kit | `ui/kit`（widgets_components.go） | −SpaceBetween（未接线删除） | 本轮曾为 card head 新增，render 实例模式后零消费者，按实现冗余删除 |

## 2026-11-22 修订（Empty v2 新组件闭环轮——第八个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（draw.go） | +`ParseSVGPath`（函数） | render.ParseSVGPath 薄转发：组件内置矢量插图（path-d verbatim）直绘通道，无位图回程 |
| kit | `ui/kit`（empty_props/theme/image/widget 新） | Empty 公开 API | EmptyProps（Image 内置矢量枚举/Description/DescriptionSet/Footer/Styles/TrackID）；EmptyStyles（RootBg/RootRadius/ImageHeight/DescriptionColor/FooterMarginTop）；EmptyImageDefault/EmptyImageSimple 常量；ResolveEmpty；内置插图 painter（path-d verbatim+包级缓存） |
| kit | `ui/kit`（theme tokens） | +OpacityImage | seed opacityImage=1（官方黄金对账进 officialMap） |
| kit 示例 | `examples/kit/empty`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第八个 🟩；官方对账 12 行 0 红 0 unmatched |

## 2026-11-22 修订（Result v2 新组件闭环轮——第九个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（result_props/theme/image/illustrations/widget 新） | Result 公开 API | ResultProps（Status 七态/Icon/Title/SubTitle/Extra/Children/Styles/TrackID）；ResultStyles（IconColor）；ResultStatus* 七常量；ResolveResult+resultImageFit；404/500/403 插画 tsx verbatim 矢量数据（160 glyph）+painter |
| kit | `ui/kit`（widgets.go） | +`TextLineHeight`（TextOption） | 显式 CSS 行高倍率（heading 面 Result title 等；LabelProps.LineMult 透传） |
| kit | `ui/kit`（theme tokens） | +LineHeightHeading1/2/3 | genFontSizes heights[4..6]（heading 阶梯行高；官方黄金对账进 officialMap） |
| kit 示例 | `examples/kit/result`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第九个 🟩；官方对账 33 行 0 红 0 unmatched |

## 2026-11-22 修订（Statistic v2 新组件闭环轮——第十个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（statistic_props/theme/widget 新） | Statistic/StatisticTimer 公开 API | StatisticProps（Value any/Precision 三态/GroupSeparator/DecimalSeparator/Prefix/Suffix/Formatter/loading/Styles）；StatisticTimerProps（ValueMs/Format date-engine token HH/mm/ss/D/H/m/s/Type countdown·countup/RunningSet 演示冻结/OnFinish/OnChange）；FormatStatisticValue/FormatStatisticTimer；ResolveStatistic |
| kit 示例 | `examples/kit/statistic`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十个 🟩；官方对账 26 行 0 红（段式配对含 skeleton 段计数） |

## 2026-11-22 修订（Descriptions v2 新组件闭环轮——第十一个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（descriptions_props/theme/widget 新） | Descriptions 公开 API | DescriptionsProps（Title/Extra/Bordered/Column/Layout/Size/Colon 三态/Items/Styles/TrackID）；DescriptionsItem（Label/Content/ContentWidget/Span）；ResolveDescriptions+splitDescriptionsRows；等分 flex 行=官方 table fixed 像素等价 |
| kit 示例 | `examples/kit/descriptions`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十一个 🟩；官方对账 42 行 0 红（段式配对） |

## 2026-11-22 修订（Timeline v2 新组件闭环轮——第十二个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（timeline_props/theme/widget 新） | Timeline 公开 API | TimelineProps（Mode 三态/Pending/PendingDot/Reverse/Items）；TimelineItem（Color 四态/Content/ContentWidget/Dot 图标名/Label/Loading）；ResolveTimeline+TimelineItemColor；head 列 Column flex（dot 固定+rail 吃满行高=官方 tail 语义） |
| kit 示例 | `examples/kit/timeline`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十二个 🟩；官方对账 10 行 0 红 0 unmatched |

## 2026-11-22 修订（Image v2 新组件闭环轮——第十三个 🟩）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（image_props/theme/widget 新） | Image 公开 API | ImageProps（SrcBuf 内存缓冲/FallbackBuf/Width/Height/Alt→debug 消费/Placeholder 垫层/Preview 面挂账/Styles.Radius）；ResolveImage 尺寸推导；RenderImage 节点+error→fallback 链 |
| kit 示例 | `examples/kit/image`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十三个 🟩；官方对账 6 行 0 红 0 unmatched；缓冲程序生成（禁图资产落法） |

## 2026-11-22 修订（Alert v2 新组件闭环轮——第十四个 🟩，F1 展示批量收官）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（alert_props/theme/widget 新） | Alert 公开 API | AlertProps（Type 四态/Title/Description/ShowIcon/Icon/Closable/CloseText/Variant/Action/OnClose/Styles/TrackID）；AlertType*/AlertVariant* 常量；ResolveAlert 四态色映射+AlertDefaultIconName；close=Interactive 真交互+TrackedRect 独立锚 |
| kit 示例 | `examples/kit/alert`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十四个 🟩；官方对账 37 行 0 红（段式配对）；closable 点击真窗断言 |

## 2026-11-22 修订（K6 引擎洞根修轮——RenderBox tight child 约束 opt-in）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering`（box.go） | +`RenderBox.TightChild`（导出字段） | Layout 时 FixedW/H>0 对 child 传 tight(固定-pad) 约束（Flutter SizedBox tighten 语义）；opt-in（NewSizedBox 启用）——默认 loosened 保嵌套视口/滚动宿主可用空间语义 |
| kit | `ui/kit/alert_widget.go` | Alert root 切铺满 | section flex:1 + close 贴右缘（K6 通后官方块级语义达成） |

## 2026-11-22 修订（Rate v2 新组件闭环轮——第二十个 🟩，F2 第五件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（rate_props/theme/render/state 新） | Rate 公开 API | RateProps（Value/ValueSet 三态/DefaultValue/Count/AllowHalf/AllowClear·AllowClearSet/Disabled/CharacterIcon·CharacterText·CharacterIconsByIndex·CharacterTextsByIndex 四态字符面/Size 三档/OnChange/Styles.StarColor·StarBg）；ResolveRate 官方 prepareComponentToken verbatim（starSize=controlHeight*0.625 三档/starColor=yellow6=pal[5]/starBg=colorFillContent）+RateStarStep 半区命中解析+ColorHex/ColorRGBA 序列化门面；RateInstance 三层 opacity 活态（bg/active/左半 clip） |
| behavior | `ui/kit/internal/behavior` | +OnTapAt/HitPoint/ObserveTapAt | InteractiveRegion 命中点通道（arena-winning tap 携 region-local 命中点——组合面控件按坐标解析语义：Rate 半区命中/Slider 吸附共用）；ObserveTapAt 为 test 门面 |
| kit 示例 | `examples/kit/rate`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第二十个 🟩；官方对账 24 行 0 红 0 unmatched（starColor rgb(250,219,20) 同源/large 行盒 25.88=anticon inline line-box DIFF-007 豁免）；坑记档：Color fact 对非 token 期望须保留 Color 结构体（"#..." 期望被 resolveExpectValue 转 Color）/半透明 fill 色用 rgba 串（hex 丢 alpha）/per-theme 几何阶梯需 theme 门控（compact starSize 17.5 中心点击=星 4） |

## 2026-11-22 修订（Radio v2 新组件闭环轮——第十九个 🟩，F2 第四件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（radio_props/theme/render/state 新） | Radio 公开 API | RadioProps（Checked/CheckedSet 三态/DefaultChecked/Disabled/Label/Value/Button/BtnFirst·BtnLast 位次旗标/OnChange/Styles.DotColor·LabelColor）；RadioOption/RadioGroupProps（Options/Value·ValueSet/DefaultValue/Disabled/ButtonStyle outline·solid/OptionType default·button/Size 三档/OnChange）；ResolveRadio 官方 prepareComponentToken verbatim（radioSize=fontSizeLG、dotSize=-(4+lineWidth)*2 非 wireframe）+ResolveRadioButtonFace（三档高/圆角/内距+outline/solid 消费+位次圆角）；RadioInstance 实例模式（圆盒/圆点/按钮面读活态零重建）+radioGroupState selectOption 单值 |
| rendering | `ui/rendering/draw.go` | +FillRRectRadii/StrokeRRectRadii | per-corner 圆角 rrect 填充/描边门面（render.NewRRectRadii 薄转发——Radio.Button 组内首尾圆角语义；官方 border-start/End-radius 面） |
| theme | `ui/theme` | +ControlItemBgActiveDisabled | 官方 alias.ts:99=colorFill 派生；黄金对账进 officialMap（Radio.Button checked-disabled 底色） |
| kit 示例 | `examples/kit/radio`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十九个 🟩；官方对账 20 行 0 红 0 unmatched（large 首钮 TL/BL=8 radiusLG 读数；单选组合 icon 组合卡 DIFF-002 豁免）；checkbox 四主题指纹重播种（卡过滤修复后窗内容变化合法重播种）+冷缓存首跑栅格抖动复跑 3/3 绿放行记档 |

## 2026-11-22 修订（Checkbox v2 新组件闭环轮——第十八个 🟩，F2 第三件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（checkbox_props/theme/render/state 新） | Checkbox 公开 API | CheckboxProps（Checked/CheckedSet 三态/DefaultChecked/Indeterminate/Disabled/Label 文本等价/Value/OnChange/Styles.BoxBg·BoxBorderColor·LabelColor/TrackID）；CheckboxOption/CheckboxGroupProps（Options/Value·ValueSet/DefaultCheckedValues/Disabled/OnChange）；ResolveCheckbox 官方 genCheckboxStyle verbatim（box=controlInteractiveSize、勾笔 lineWidthBold、半选 fontSizeLG/2、文案 paddingXS、组列距 marginXS）+CheckMarkSegs 折线；CheckboxInstance 实例模式 + checkboxGroupState toggleOption 值列表（受控不落库） |
| kit 示例 | `examples/kit/checkbox`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十八个 🟩；官方对账 42 行 0 红 0 unmatched（勾笔 ::after 5.7×9.14/半选 8px 方块逐位）；坑记档：字符串替换改 fixture 时括号数错位静默失配（cb#7 活值镜像/cb#9 TrackID 两处）——python 批量改码必须核对替换命中数 |

## 2026-11-22 修订（Switch v2 新组件闭环轮——第十七个 🟩，F2 第二件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（switch_props/theme/render/state 新） | Switch 公开 API | SwitchProps（Checked/CheckedSet 三态受控+value 别名合并/DefaultChecked 三态+defaultValue 别名合并/CheckedChildren/UncheckedChildren 文本等价/Disabled/Loading mergedDisabled/Size medium+small（legacy default 同 medium）/OnChange/OnClick/Styles.TrackBg/TrackID）；SwitchSize* 常量；ResolveSwitch 官方 prepareComponentToken verbatim（trackHeight=fontSize×lineHeight、padding=2 固定、innerMin/Max=handle/2 与 handle+padding×3）+MeasureSwitchTrackWidth 单一来源；SwitchInstance 实例模式（region 五态机+状态解析油漆：轨道四态底/把手位/按压 -30% 拉伸/文字摆位活移零重建；loading 把手 spinner 静态油漆） |
| kit 示例 | `examples/kit/switch`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十七个 🟩；官方对账 42 行 0 红 0 unmatched（medium loading 图标根字号 14/small 9 DOM 实证）；样式类 demo antd-style 不可 bundle（Empty 轮同坑）走 demo 子集提取 |

## 2026-11-22 修订（Button v2 新组件闭环轮——第十五个 🟩，F2 开门件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（button_props/theme/render/state 新） | Button 公开 API | ButtonProps（Color 三主色/Variant 六态/Size 三档/Disabled/Loading/Block/Ghost/Icon/IconPlacement/AutoInsertSpace 三态/OnTap/Styles/TrackID）；ButtonVariant*/ButtonColor*/ButtonSize* 常量；ResolveButton color→三元组+variant 消费矩阵 verbatim；ButtonInstance（region 五态机+状态解析油漆零重建） |
| kit | `ui/kit`（theme tokens） | +PaddingContentHorizontal/PaddingContentVerticalSM/PaddingContentHorizontalLG/ColorTextLightSolid | 官方 alias 派生（sizeLG/sizeXS/colorWhite），黄金对账进 officialMap |
| kit 示例 | `examples/kit/button`（新） | doc.Page 窗 + spec v2 + fp/restyle 车道 | 第十五个 🟩；官方对账 25 行 0 红 0 unmatched（ghost 组合语义实证） |

## 2026-11-22 修订（Skeleton v2 新组件闭环轮——第十六个 🟩，F5 落地）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（skeleton_props/theme/render/state 新） | Skeleton 公开 API | SkeletonProps（Loading/Active/Avatar/Title 三态/Paragraph 三态/Round/TitleWidthPct/ParagraphRows/Children/Styles/TrackID）；SkeletonStyles（Bg）；ResolveSkeleton 官方 defaults verbatim；SkeletonInstance（avatar 圆+title 条+paragraph 行布局） |
| kit | `ui/kit`（theme tokens） | +ColorFillContent | 官方 alias colorFillSecondary 派生（黄金对账进 officialMap） |
| kit 示例 | `examples/kit/skeleton`（新） | doc.Page 窗 + spec v2 + fp 车道 | 第十六个 🟩；loading 面解锁（Card/Statistic/Alert loading face 可接） |

## 2026-11-25 修订（ConfigProvider locale 收口：Select 空态）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（select_props/render/state） | Select 公开 API +`NotFoundContent`·`NotFoundContentSet`；`SelectInstance.onChanged`（内部） | 空 options/无匹配默认走官方 `renderEmpty('Select')` 等价（Empty small + `Empty.description` locale）；显式覆盖不画插图；修复“展开只改状态不重建树”导致下拉/空态不渲染 |
| kit 示例 | `examples/kit/select` | 基本卡空态实例 sel#8/sel#9 + SEL-09/SEL-10 真窗用例；fp 四主题重基线 | audit 四主题 failed=0；DIFF-007 如实（搜索输入挂账）、DIFF-008（ReactNode→string C11-B） |
| kit 示例 | `examples/kit/config-provider` | cc-locale 增 Select 空态组合 + CTX-locale 用例；漂移守卫修真（demos 6→10、sections 8→12）；fp 四主题重基线 | en-US 空态真窗断言通过；ConfigProvider 维持 🟨（官方读数待补） |

## 2026-11-25 修订（Typography 官方读数重认证 第 1 修）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme`（tokens/algorithm/test） | +`LineHeightHeading4`·`LineHeightHeading5` | 官方 genFontMapToken lineHeights[3]/[2]；补齐全梯（1.2105/1.2667/1.3333/1.4/1.5），四主题黄金对账 |
| kit | `ui/kit`（typography_theme/widget/test） | `ResolvedTypography` +`LineMult`；Title 用 lineHeightHeading{Level}，Paragraph 用 lineHeight；secondary 色改 `ColorTextDescription` | 官方 typography mixins/getTitleStyle + style/index.ts `-secondary` 真值；旧实现标题用正文倍数、secondary 用 0.65 均为 1:1 缺陷 |
| kit 示例 | `examples/kit/typography` | facts +`line_height`；spec +TY-t3/TY-b4 行高用例；官方 DOM 读数产 `testdata/official_dom_default.json`（10 demo） | 官方读数对账第 1 轮：值层尺寸/字重/颜色/行高对齐；demo 实例覆盖差（表格/可编辑变体）另行挂账 |

## 2026-11-25 修订（Typography 官方读数重认证 第 2 修）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（typography_props/theme） | `TypographyEllipsis` +`Symbol` | 官方 ellipsis.symbol；空=locale 默认展开 |
| kit 示例 | `examples/kit/typography` | 表格改普通 Text 单元格；editable/copyable/basic 官方实例补齐（fixtures 57→71）；新增 TY-tab2/TY-e2/TY-c2/TY-b9 文本用例 | 官方读数可比面 0 unmatched（内容文本 62 全映射） |
| 文档/状态 | CAPABILITY/PROGRESS | Typography 富子节点/容器能力登记；Typography 转 ⛔，跳过回补 | 官方 5 个容器包装元素无对应（ul/blockquote/pre/wrapper），能力解除后回补 🟩 |

## 2026-11-25 修订（FloatButton 第2步：组件层 + 核心窗实例）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（float_button_props/group） | `FloatButtonGroupProps` +`Icon` | 官方 group icon（菜单/placement 触发器）；关闭态 CloseOutlined |
| kit | `ui/kit`（float_button_theme/render） | `FloatButtonResolved` +`BorderWidth`/`BorderColor`/`ContentLineHeight`；paintIcon 改真 glyph（prim.PaintIconGlyph）；content 自动换行/自动高/icon14/1px border | 官方 content 40×54/40×40、icon 18/14、border 1px；不再色块占位 |
| kit 示例 | `examples/kit/float-button` | type 2（primary/default）、shape 2（square/circle primary）、content 3、官方图标名；移除非官方「禁用」卡（sections 13→12）；P-INK 重校准 + fp 四主题重基线 | 值层/核心实例对齐；badge/组/菜单/placement/controlled/shadow 下一批 |

## 2026-11-25 修订（FloatButton 第3步：官方组合窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit 示例 | `examples/kit/float-button` | badge（dot + 两组 count/custom/overflow/BackTop）、group（circle3/square4 含 BackTop）、menu（click/hover primary closed）、placement（四向 2 子件+方向 icon）、controlled（circle/square open 3 子件）；fixtures 10→13；facts +badge_custom | 静态组成对齐；open 浮层/hover/shadow/tooltip 下一批 |

## 2026-11-25 修订（Input 第2步：组件层 + 核心窗实例）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_props/theme/render/family） | `InputProps` +`Multiline`；`InputTextAreaProps` +`AllowClear`/`OnClear`；前缀/后缀/clear/password/search 图标改真 glyph（prim）；文本前后缀；underlined 底边线/borderless 透明底；textarea clear 顶右/多行布局 | 官方 prefix/suffix/clear/eye/search 真图标；underlined/borderless 值层；TextArea allowClear |
| kit 示例 | `examples/kit/input` | size 3（含 medium+prefix）、status 4（error/warning/prefix）、variant 4（filled/borderless/underlined/outlined）、affix 文本￥/RMB+禁用、clear 卡 Input+TextArea；移除非官方「禁用」卡（sections 13→12，fixtures 8→16） | 核心实例接近官方；search/password/OTP/autosize/group/count 变体下一批 |

## 2026-11-25 修订（Input 第3步：家族变体窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit 示例 | `examples/kit/input` | password 4 型（默认/无 toggle/禁用/可见）、OTP 6 型（len8/filled/mask/separator/disabled）、textarea rows4+maxLength、autosize 3 型、search allowClear + loading 卡；官方读数重生成（12 cards/385 elements） | 家族静态变体对齐；Search enterButton 按钮/spinner、group/count/focus/addon/align、OTP formatter 下一批 |

## 2026-11-25 修订（Input 第4步：OTP formatter/count/focus）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_props/family） | `InputOTPProps` +`Formatter func(string)string`（初始/键入/满格 onChange 均格式化；otpFormat 单入口） | 官方 OTP formatter 1:1（DIFF-007 收窄为函数分隔符/裁剪 C11） |
| kit 示例 | `examples/kit/input` | OTP formatter(upcase)、定制计数能力（count show/max）、聚焦卡；官方读数重生成 13 cards/411 elements（advance-count 因 runes2 外部依赖不入读数） | 静态/家族对齐；Search 附加按钮/compact/spinner 转能力前置 |

## 2026-11-25 修订（InputNumber 第2步 + 输入内核按键消费）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_number_props/theme/render） | `InputNumberProps` +`Formatter`/`Parser`/`Keyboard`/`Mode`；spinner 左右 action 布局；真图标/文本 affix + 布局宽度；键入文本 `commitText` 解析提交 | 官方 variant/status/presuffix/formatter/keyboard/spinner 对齐 |
| ui | `ui/textinput` + `ui/embedder` | `Box.SetKeyHook`（组件优先消费键）；`routeKey` 把编辑/控制键投给焦点 `TextEditTarget.OnKey` | 修复编辑键从未到达 Box（↑/↓/Enter/Backspace/Delete/Home/End/Page 等），全输入族受益 |
| kit 示例 | `examples/kit/input-number` | 12 卡（新增 variant/status/presuffix/formatter/keyboard/spinner）；官方读数 12 cards/318 elements | 静态能力对齐；鼠标滚轮/聚焦 demo 下一批 |

## 2026-11-25 修订（InputNumber 第3步：changeOnWheel + onPressEnter）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_number_props/render） | +`ChangeOnWheel` / `OnPressEnter`；wheel/Enter 在 Box key/wheel hook（消费滚轮不滚页） | 官方 change-on-wheel 3→4、Enter 回调 1:1 |
| ui | `ui/textinput` + `ui/embedder` + `ui/kit/internal/behavior` | `Box.SetWheelHook`；`WheelConsumer` 路由（命中链先问消费，消费即 break 不滚页）；`InteractiveRegion.OnWheel` + `InteractiveConfig.OnWheel` | 区域/盒双通道消费；滚轮路由能力落地 |
| kit 示例 | `examples/kit/input-number` | 鼠标滚轮卡 + 真窗 wheel 3→4；Enter 回调用例；官方读数 13 cards/330 | 静态+交互覆盖 |

## 2026-11-25 修订（InputNumber 第4步：changeOnBlur + 聚焦窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（input_number_props/render） | +`ChangeOnBlur`（默认 true：键入只更新内部值，失焦钳制/格式化并单次 onChange）；聚焦卡 | 官方 changeOnBlur 语义 + focus demo 输入 |
| ui | `ui/textinput` | `Box.SetFocusHook`（组件观察焦点变化） | changeOnBlur 钩子 |
| kit 示例 | `examples/kit/input-number` | 聚焦卡（官方 focus demo 输入）；官方读数 14 cards/358 | 静态/交互对齐 |

## 2026-11-25 修订（Select 第1步：官方读数 + 官方窗卡）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit 示例 | `examples/kit/select` | 清除/禁用实例并入基本卡；新增 形态变体/自定义状态/最大选中数量 官方卡；fixtures 10→17；官方读数 9 cards/386 | 静态官方组成；suffix/search/overlay 等下一批 |

## 2026-11-25 修订（Select 第2步：ShowSearch 真输入 + prefix/suffix）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（select_props/render/state） | +`SuffixIcon`/`OnSearch`；搜索 textinput Box（过滤/↑↓/Enter/Esc、焦点注册）、prefix 文本/图标 + suffixIcon 真 glyph + 真箭头/clear | 官方 search/suffix demo 1:1 静态+输入 |
| kit 示例 | `examples/kit/select` | 前后缀官方卡（6 实例）；搜索真键入用例；fixtures 17→23，sections 10→11 | 官方读数 9 cards/386；搜索 Lu 回调证据 |

## 2026-11-25 修订（AutoComplete 第1步：官方读数 + 2 官方卡）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit 示例 | `examples/kit/auto-complete` | 禁用实例并入基本卡；新增 自定义状态/多种形态 官方卡；fixtures 5→11，sections 7→8；官方读数 6 cards/62 | 静态官方组成；自定义类别/render-panel/联动下一批 |

## 2026-11-25 修订（AutoComplete 第2步：分组 + 动态搜索 + 键盘）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（select_props） | `SelectOption` +`Extra string`（行右侧附加文案）+`Options []SelectOption`（非空=一层分组，Label=组标题）；零值安全（扁平选项零回归） | 官方 options 一层嵌套 group + certain-category 计数 |
| kit | `ui/kit`（auto_complete_props/render/state） | `AutoCompleteProps` +`OnSearch`/`OnClear`/`NotFoundContent`·`NotFoundContentSet`/`FilterOption`·`FilterOptionSet`/`DefaultActiveFirstOption`·`DefaultActiveFirstOptionSet`/`PopupWidth`；持久编辑器（不再每次 refresh 重建，修实时输入归零缺陷）；分组标题+Extra 渲染；↑↓高亮/Enter 选中回填/Esc 关闭；onChanged 宿主重建 | 官方 onSearch/filterOption/notFound/defaultActiveFirstOption/popupMatchSelectWidth/certain·uncertain-category 能力落地 |
| kit 示例 | `examples/kit/auto-complete` | 新增 确定类目（ac#11 分组+Extra）/ 不确定类目（动态 onSearch 演示，stateful 生成建议）官方卡；fixtures 11→12，sections 8→10，cases 12→17 | 真窗 --audit 四主题绿；不确定类目 typeText 动态证据 |

## 2026-11-25 修订（AutoComplete children 自定义输入能力轮：TextArea 触发器）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（auto_complete_props/render） | `AutoCompleteProps` +`MultiLine bool`（TextArea 式多行触发器，Enter 换行/方向键移光标不选建议）+`TriggerHeight float64`（多行触发器高度）；复用 `textinput.NewMultiLineInputBox`（mentions 同款），非新文本引擎 | 官方 custom demo 的 `<TextArea>` children 等价落地（C11-A 能力型）；任意 children 元素/富文本 label 仍 DIFF-004 |
| kit 示例 | `examples/kit/auto-complete` | 新增 自定义输入组件（ac-custom：TextArea 多行 + onSearch 动态建议）官方卡；sections 10→11，cases 17→19 | 真窗 --audit 四主题绿（AC-cus2 多行 typeText 动态） |

## 2026-11-25 修订（Mentions @ 触发 + 键盘 能力闭环）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（mentions_props/render/state） | `MentionsProps` +`OnClear`/`OnOpenChange`；持久编辑器（修 refresh 重建 + OnChange 被 b.sync 覆盖致 @ 触发不工作的根因）；前缀 token 实时过滤 + 键盘 ↑↓/Enter 插入/Esc + 触发框点击聚焦 + 选后替换 token；onChanged 宿主重建 | 官方 basic/@/键盘 主路径 1:1（overlay/placement 仍 DIFF） |
| kit 示例 | `examples/kit/mentions` | @触发打开建议 + 键盘 Enter 插入 真窗用例；官方读数 8 demo → testdata/official_dom_default.json；cases 13→14 | trigger 高度 medium32/small24 官方对上 |

## 2026-11-25 修订（Cascader 运行期开合/展开重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（cascader_render/state） | 内部 `onChanged`→SetState 重建（非公开 API）：toggle/commit/clear/展开列后通知宿主，修「运行期点击开合/展开/选中不刷新（旧 code 只 repaint 不重建，新列树/弹层尺寸挂不上）」根因 | 公开 API 面不变；运行期交互真渲染 |
| kit 示例 | `examples/kit/cascader` | 新增非受控关闭实例 ca#4（基本卡）+ 真窗点击开合用例 CA-b2（is_open + 几何 184×104 证明弹层挂载）；official_dom_default.json（8 demo） | trigger 184×32/尺寸 24/32/40 官方对上 |

## 2026-11-25 修订（TreeSelect 运行期开合/展开/勾选/选中重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tree_select_render/state） | 内部 `onChanged`→SetState 重建（非公开 API）：toggle/selectNode/toggleCheck/switcher 展开/clear 后 notifyChanged，修「运行期开合/展开列/勾选/单选关闭不刷新（旧只 repaint，新行树/canvas 不挂载）」根因 | 公开 API 面不变；运行期交互真渲染 |
| kit 示例 | `examples/kit/tree-select` | 新增非受控关闭实例 ts#4（基本卡）+ 真窗点击开合用例 TS-b2（is_open + 几何证明弹层挂载）；fixtures 4→5，cases 11→12；official_dom_default.json（9 demo） | trigger 高度 32 官方对上 |

## 2026-11-25 修订（DatePicker 运行期开合/选中重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（date_picker_render/state） | 内部 `onChanged`→SetState 重建（非公开 API）：toggle/selectDate 后 notifyChanged，修「运行期开合/选日期后日历面板不挂载（state SizedBox 固定旧尺寸+旧 canvas）」根因 | 公开 API 面不变；运行期开合/选中真渲染 |
| kit 示例 | `examples/kit/date-picker` | 强化 B-dp1 展开用例（加几何 h∈[150,400] 断言，证明面板真挂载）；official_dom_default.json（9 demo） | trigger 高度 32 官方对上 |

## 2026-11-25 修订（TimePicker 运行期开合重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（time_picker_render/state） | 内部 `onChanged`→SetState 重建（非公开 API）：toggle 后 notifyChanged，修「开合后时/分/秒面板不挂载（SizedBox 固定旧尺寸）」根因；列格选择走 repaint（面板不改变尺寸，高亮/文本随重绘） | 公开 API 面不变；运行期开合真渲染 |
| kit 示例 | `examples/kit/time-picker` | 强化 B-tp1 展开用例（加几何 h∈[150,400] 证明面板真挂载）；official_dom_default.json（8 demo） | trigger 高 32/40 官方对上 |

## 2026-11-25 修订（ColorPicker 运行期开合重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（color_picker_render/state） | 内部 `onChanged`→SetState 重建（非公开 API）：toggle 后 notifyChanged，修「开合后颜色面板不挂载（SizedBox 固定旧尺寸）」根因；饱和度方块取色走 repaint（面板尺寸不变，色块/handler/预览随重绘） | 公开 API 面不变；运行期开合真渲染 |
| kit 示例 | `examples/kit/color-picker` | 强化 B-cp1 展开用例（加几何 h∈[200,500] 证明面板真挂载）；official_dom_default.json（8 demo） | trigger 32×32/小 24×24 官方对上 |

## 2026-11-25 修订（Upload 运行期加/移除文件重建 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（upload_kit_widget/component） | 内部 `onChanged`→SetState 重建（非公开 API）：onTapAt 加/移除文件后 notifyChanged，修「运行期加/移除文件后列表与高度不刷新（SizedBox 固定旧尺寸）」根因 | 公开 API 面不变；运行期文件列表变更真渲染 |
| kit 示例 | `examples/kit/upload` | 新增真窗 UP-r1 移除文件用例（点击行移除→rect 高 96→64 几何证明重建）；official_dom_default.json（9 demo） | 官方 demos 读数生成 |

## 2026-11-26 修订（F4 弹层宿主 foundation：PopupHost）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_host.go`（新） | +`PopupHost`（全窗 in-tree 弹层宿主，overlay.Resolve placement/flip）+`PopupEntry`（Anchor/Width/Height/Placement/Content）+`ResolvePopupPlacement`（规范入口） | F4 数据录入弹层通用宿主；已验证待接线（组件迁移下一步） |
| rendering | `ui/rendering/absolute.go` | `AbsoluteBox` +`Passthrough bool`（无子命中时自身不占点，指针穿透） | 全窗弹层层专用；默认 false 惰性零回归 |

## 2026-11-26 修订（F4 stage2 基座：PopupRegistry）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_registry.go`（新） | +`PopupRegistry`（并发安全弹层登记表：Set/Clear/Entries/Len/SetOnChange）；`Window` +`popups` 字段 +`Window.Popups()`；`PopupHost` 视口未设时回退 `ctx.Window().Size()` | 弹层宿主读表出流 + 开合联动；已验证待接线（组件迁移下一步），默认无消费者零回归 |

## 2026-11-26 修订（F4 stage2：AutoComplete 迁出流弹层）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（popup_host/auto_complete_render/state） | `PopupHost` 改有状态（读 Window.Popups() + 响应重建）；AutoComplete 弹层迁到 PopupHost 出流（触发框 paint 回填绝对锚点、事件里 Set/Clear 登记、Size 只算 trigger） | AutoComplete 弹层可翻转浮动；其余组件照此模板迁移 |
| 示例 | `examples/kit/auto-complete` | 页根 Stack(doc.Page, PopupHost)；B-ac1 加 popup_count/popup.h 断言 | 首个 F4 出流弹层组件样板 |

## 2026-11-26 修订（F4 stage2：TimePicker 迁出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（time_picker_render/state） | TimePicker 面板迁 PopupHost 出流（triggerAbs 回填 + 事件 Set/Clear + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 2 个 F4 出流弹层组件 |
| 示例 | `examples/kit/time-picker` | 页根 Stack(doc.Page, PopupHost)；B-tp1 改 popup 登记事实 | — |

## 2026-11-26 修订（F4 stage2：DatePicker 迁出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（date_picker_render/state） | 日历面板迁 PopupHost 出流（triggerAbs 回填 + 事件 Set/Clear + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 3 个 F4 出流弹层组件 |
| 示例 | `examples/kit/date-picker` | 页根 Stack(doc.Page, PopupHost)；B-dp1 改 popup 登记事实 | — |

## 2026-11-26 修订（F4 stage2：ColorPicker 迁出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（color_picker_render/state） | 色板面板迁 PopupHost 出流（triggerAbs 回填 + 事件 Set/Clear + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 4 个 F4 出流弹层组件 |
| 示例 | `examples/kit/color-picker` | 页根 Stack(doc.Page, PopupHost)；B-cp1 改 popup 登记事实 | — |

## 2026-11-26 修订（F4 stage2：Cascader 迁出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（cascader_render/state） | 级联多列面板迁 PopupHost 出流（triggerAbs + 事件 Set/Clear + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 5 个 F4 出流弹层组件 |
| 示例 | `examples/kit/cascader` | 页根 Stack(doc.Page, PopupHost)；CA-b2 改 popup 登记事实；4 P-INK 重校为触发框 colorBorder | V9 存量用例改写 |

## 2026-11-26 修订（F4 stage2：TreeSelect 迁出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（tree_select_render/state） | 树下拉迁 PopupHost 出流（triggerAbs + 事件 Set/Clear + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 6 个 F4 出流弹层组件 |
| 示例 | `examples/kit/tree-select` | 页根 Stack(doc.Page, PopupHost)；TS-b2 改 popup 登记事实；4 P-INK 重校为触发框 colorBorder | V9 存量用例改写 |

## 2026-11-26 修订（F4 纠错：AutoComplete 真窗几何 + 锚点/外点关闭）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit`（popup_host/registry/window） | `PopupEntry` +`ID`/`OnDismiss`；`PopupHost` 弹层包 `TrackedRect(id)`；`AbsRenderRect`（偏移累加，滚动正确）；`Window.dismissOutsidePopups` + `DismissAllPopups` | 弹层可审计定位 + 外点/跨用例关层 + 滚动正确锚点 |
| uitest | `uitest/run.go` | `CloseOverlays` 由 no-op 改为 `DismissAllPopups` | 每用例清残留出流弹层 |
| kit | `ui/kit/auto_complete_render` | refresh 前捕获布局后锚点；OnDismiss;去 paint 快照 | AutoComplete 真窗真实定位 |
| 示例 | `examples/kit/auto-complete` | B-ac1 加真窗几何 `below+size+in_view` | 弹层真屏幕矩形验证（非 fact） |

## 2026-11-26 修订（F4 纠错：TimePicker 真窗几何 + 锚点/外点关闭）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_picker_render` | 布局后锚点捕获 + OnDismiss/dismiss；去 paint 快照 | 真窗真实定位 + 外点关 |
| 示例 | `examples/kit/time-picker` | B-tp1 加真窗几何 below+size+in_view | 面板真屏幕矩形验证 |

## 2026-11-26 修订（F4 纠错：DatePicker + ColorPicker 真窗几何 + 锚点/外点关闭）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_render`/`color_picker_render` | 布局后锚点捕获 + OnDismiss/dismiss；去 paint 快照 | 真窗真实定位 + 外点关 |
| 示例 | `examples/kit/date-picker`/`color-picker` | 各加真窗几何 below+size+in_view | 面板真屏幕矩形验证 |

## 2026-11-26 修订（F4 纠错：Cascader + TreeSelect 真窗几何 + 锚点/外点关闭 + default-open）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/cascader_render`/`tree_select_render` | 布局后锚点捕获 + OnDismiss/dismiss；去 paint 快照 | 真窗真实定位 + 外点关 |
| 示例 | `examples/kit/cascader`/`tree-select` | default-open 静态开卡改关闭；打开用例改 click-open + popup_count + 真窗几何 below+in_view | 出流弹层只在交互时渲染 |

## 2026-11-26 修订（F4 补：AutoComplete flip-above 真窗断言）

| 域 | 示例 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/auto-complete` | 新增 AC-flip 真窗用例（滚动贴底→弹层 above 触发框 + in_view） | flip-above 真窗几何证据（无代码改动） |

## 2026-11-26 修订（F4 迁移：Mentions 出流）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_render/state` | @ 建议下拉迁 PopupHost 出流（布局后锚点 + OnDismiss/dismiss + Size 只算 trigger；onTapAt 拆 onPanelTapAt） | 第 7 个 F4 出流弹层组件 |
| 示例 | `examples/kit/mentions` | 页根 Stack(doc.Page, PopupHost)；B-men1 加 popup_count+真窗几何 below+in_view | — |

## 2026-11-26 修订（officialcheck v0 工具）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 工具 | `scripts/spectools` | +`officialcheck` 子命令（rect 尺寸层，映射驱动，官方 official_dom vs 我方声明值，checked/matched/unmatched/red/ok） | CAPABILITY P1 对账机器门 v0；AutoComplete 首目标 0 红 |
| testdata | `examples/kit/auto-complete/testdata/officialcheck_default.json` | 映射：6 官方卡触发框高=32 | — |

## 2026-11-26 修订（AutoComplete 虚拟滚动）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/interactive_widget` | `GestureProps.OnWheel`（→ InteractiveConfig.OnWheel） | 弹层列表虚拟滚动；默认 nil 零影响 |
| kit | `ui/kit/auto_complete_render` | 虚拟滚动 scrollY + 可见行绘制 + 滚轮钳制 + 命中偏移 | P1 DIFF-002（能力实现，默认开） |
| 测试 | `ui/kit/auto_complete_virtual_test.go` | 虚拟滚动钳制/消费单测 | — |

## 2026-11-26 修订（Mentions 虚拟滚动）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_render` | @ 建议列表虚拟滚动（scrollY + 可见行 + 滚轮钳制 + 命中偏移） | 复用 GestureProps.OnWheel |
| 测试 | `ui/kit/mentions_virtual_test.go` | 虚拟滚动钳制/消费单测 | — |

## 2026-11-26 修订（Mentions readonly）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_props/render` | `MentionsProps.ReadOnly`（→ Editor.SetReadOnly） | 只读：可聚焦不可编辑、正常外观、不出 @ |
| 示例 | `examples/kit/mentions` | 禁用卡加只读实例 men#5；MEN-ro1/ro2 用例 | 事实 + 真窗键入被拦 |

## 2026-11-26 修订（Mentions placement）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_props/render` | `MentionsProps.Placement`（→ overlay.Placement → PopupHost Resolve） | 弹层多方向定位（top/…） |
| 示例 | `examples/kit/mentions` | 新增"弹出位置"卡 men#6(placement=top)；MEN-pl1/pl2 + 真窗 above 几何 | — |

## 2026-11-26 修订（修 kit 输入框黑底：Box.SetOwnChrome）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| textinput | `ui/textinput/box.go` | `Box.SetOwnChrome(bool)`（关闭 Box 自绘深色底/边框；构造默认 true） | kit 输入框自画 antd chrome，避免深色内填盖白底 |
| kit | `ui/kit`（input/input_number/select/auto_complete/mentions_render） | 建盒后 `SetOwnChrome(false)` | 修内框黑底/字不可见 |

## 2026-11-27 修订（AutoComplete API 面收口 + 官方回调）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/auto_complete_props` | `AutoCompleteProps` +`OnFocus func()`/`OnBlur func()`（焦点链）/`OnInputKeyDown func(input.KeyEvent)`（焦点节点全键通道，可打印字符经输入路由器不入 Box.OnKey）/`OnPopupScroll func(offset float64)`/`PopupRender func(defaultContent Widget) Widget`（官方 popupRender/dropdownRender 的 Widget 插槽，C11-A） | 官方 onFocus/onBlur/onInputKeyDown/onPopupScroll/popupRender 落地 |
| kit | `ui/kit/auto_complete_render/state` | `NotifyInputKey`（输入层事件转发）+ `ScrollY`；状态层焦点节点 `OnFocusChange`/`OnKey` 链式包装（保留既有回调）；`inputKeyFromFocus` 焦点层→输入层键映射 | 复用 Input 的焦点接线范式；未改引擎/共享件 |
| 示例 | `examples/kit/auto-complete` | 说明文案纠正（移除"未实现 flip/虚拟滚动"陈旧表述）+ f0 回调计数事实 + AC-focus/AC-key/AC-blur 真窗用例 | 四主题双车道 + fp 重基线 Δ=0 |
| 测试 | `ui/kit/auto_complete_callbacks_test.go` | onInputKeyDown 映射/转发、onPopupScroll 钳制偏移、popupRender 内容插槽单测 | — |
| 文档 | spec.json | api 逐行三态精化（classNames/styles/virtual/getPopupContainer→DIFF-003；dropdownMatchSelectWidth/onDropdownVisibleChange/dropdownRender→别名 implemented；showSearch→OnSearch/FilterOption；onFocus/onBlur/onInputKeyDown/onPopupScroll/popupRender→implemented） | api-audit red=0（32 implemented + 9 diff） |

## 2026-11-27 修订（Mentions API 面补缺 + async/notFound + getMentions）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_props` | `MentionsProps` +`FilterOption func(query string, option SelectOption) bool`（nil=官方默认 value 包含；恒 true 等价官方 false）/`NotFoundContent`+`NotFoundContentSet`/`ValidateSearch func(text, split string) bool`/`OnFocus`/`OnBlur`/`OnPopupScroll func(offset float64)`/`Loading bool` | 官方 filterOption/notFoundContent/validateSearch/onFocus/onBlur/onPopupScroll + async demo loading |
| kit | `ui/kit/mentions_props` | +`MentionsGetMentions(value string, prefixes []string, split string) []MentionsEntity` + `type MentionsEntity{Prefix,Value}` | 官方静态 Mentions.getMentions（Form 组合校验） |
| kit | `ui/kit/mentions_render` | onSearch 改为「每次 measure-text 变化」触发（原只在开合触发，async 供数不工作）；notFound = Empty(SIMPLE) 面板（复用 empty_image 单实现）；loading 行（静态圆弧）；filteredOptions 支持 FilterOption/Loading；popupHeight 含 notFound/loading | 官方行为对齐；无逐帧成本 |
| 示例 | `examples/kit/mentions` | 新增 尺寸/状态/形态变体/异步加载 4 卡（窗 10 卡）；facts（height/status/variant/focus/blur/async）+ 7 条用例 | 四主题双车道 + fp 重基线 |
| 示例 | `examples/kit/composition` | 新增 Form×Mentions 组合卡（官方 form demo）：Form.Item + Mentions 字段 + getMentions 校验 + 必填 | 组合验证窗独立类别 |
| 测试 | `ui/kit/mentions_api_test.go` | filterOption（默认/自定义/false 等价）、validateSearch、loading 行消费、notFound 面板、getMentions | — |

## 2026-11-27 修订（引擎文本 max-width 语义：shrink-to-fit）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 引擎 | `ui/rendering/text.go` | `RenderText.measureSize`：`MaxWidth` 配 `MaxLines/Ellipsis` 时不再强制撑满 cap；仅 `len(lines)>1 || IsOverflowed()` 填满，否则收缩到内容宽 | CSS/Flutter `max-width`（至多）语义；修 Form 短标签把尾随冒号挤入控件列（composition dark 2 findings→0） |
| 测试 | `ui/rendering/text_maxwidth_test.go` | `TestMeasureSize_MaxWidthShrinkToFit`（短文本+Ellipsis 收缩 / 超长截断填满 / 换行填满） | — |

## 2026-11-27 修订（TreeSelect 收口：搜索/异步加载/locale + 多选 tag）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_props` | `TreeSelectNode` +`IsLeaf`；`TreeSelectProps` +`ShowSearchSet`/`SearchValue`·`SearchValueSet`/`TreeNodeFilterProp`/`Filter func(input string, node TreeSelectNode) bool`/`OnSearch`/`LoadData func(node TreeSelectNode)`/`NotFoundContent`·`NotFoundContentSet`/`MaxTagCount`/`AutoClearSearchValue`·`AutoClearSearchValueSet`/`OnClear`；helper `TreeSelectShowSearch`（多选/勾选默认 true）、`TreeSelectAutoClearSearch`（默认 true）、`TreeSelectNotFound`（默认 "No data"） | 官方 showSearch/searchValue/filterTreeNode/treeNodeFilterProp/loadData/notFoundContent/onClear/maxTagCount/autoClearSearchValue/isLeaf 落地 |
| kit | `ui/kit/tree_select_theme` | `TreeSelectResolved` +`MultipleItemBg`（colorFillSecondary）/`MultipleItemHeight`（=min(controlHeight-2·paddingXXS, controlHeight-2·lineWidth)）；-`ShowArrowPad`（箭头改官方 `right≈paddingInline+fontSizeIcon` 口径） | 多选 tag 几何复用 Select/Input 同源 token |
| kit | `ui/kit/tree_select_render` | 搜索：`buildRows`/`matchNode`（默认按 value；`Filter`/`TreeNodeFilterProp` 覆盖；命中保留祖先）、触发框内持久 `textinput.Box`（`SetOwnChrome(false)`+KeyHook，`inputSyncing` 守卫）、Esc 关/Enter 选首项；异步：`beginLoad`/`loadingKey` + 静态 spinner，宿主回填后 `updateProps` 自动清 loading 并展开；空态：空面板画 `NotFoundContent`；多选：tag 链 + "+N"；`paintIcon` 真图标（DownOutlined/CloseCircleFilled，前缀走 `PaintAffix` 真正消费） | 能力全部落在组件层；无新造第二套算法 |
| kit | `ui/kit/tree_select_render` | `SearchText`/`RowCount` 查询口 | 审计 facts 取数 |
| kit | `ui/kit/tree_select_state` | `Build` 调 `syncPopup`（初始 open/defaultOpen 即登记出流面板） | 与 Cascader 同修 |
| 示例 | `examples/kit/tree-select` | 窗 4→7 卡（+搜索 ts#5 / 空态 ts#6 / 异步宿主 ts#7）；facts `rows`/`search_len`/`lazy_loading`/`lazy_loaded`；用例 +6（搜索/异步/空态 三区）；修既有漂移守卫 `namespacedFacts` 少传参编译失败 | 四主题双车道 + fp 重基线 |
| 测试 | `ui/kit/tree_select_render_test.go` | 搜索保留祖先/title 过滤/自定义 Filter/loadData 回填清 loading/autoClearSearch/notFound 默认与自定义 | — |

## 2026-11-27 修订（DatePicker date 面板：官方几何/翻月/周头/locale/点选/清除）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` | `DatePickerProps` +`OnClear func()` | allowClear 清除回调（清除图标独立热区） |
| kit | `ui/kit/date_picker_theme` | `DatePickerResolved` +`PanelHeight`/`PanelRadius`/`CellPadV`/`DatePanelPadH`/`BodyPadV`/`WeekdayHeight`/`RowHeight`；`PanelWidth` 252→288（`cellWidth*7+2*pickerDatePanelPaddingHorizontal`） | 官方 panel.ts 算式 verbatim |
| kit | `ui/kit/date_picker_render` | 面板重写：header ‹› 翻月（`shiftMonth`）、周头（`WeekHeader`）、今天环、标准网格 `MonthDateEngineMatrix`、选中 pill 24×24、点选关闭；触发框 `CalendarOutlined`/`CloseCircleFilled` 真图标 + 清除热区；`ViewMonth`/`WeekStart`/`WeekHeader` 查询口 | date 面板能力收口（其余 picker 模式仍 diff） |
| kit | `ui/kit/date_picker_state` | `Build` 调 `syncPopup` + `SetOverlayCount("date-picker")` | 初始 open 首帧即出面板 |
| 示例 | `examples/kit/date-picker` | +dp#6 可交互面板（默认 2026-09-10/allowClear/三回调）；facts +panel_height/weekday_h/view/week_start/live6_*；用例 +2（清除/点选）| 四主题双车道 + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | 面板度量(288×308/周头行高 36)/locale 周头/网格首日+今天/翻月/点选+清除 | — |
| 文档 | spec.json | `picker` 降级 diff（仅 date 面板）；`onClear`→implemented；DIFF-002/004/005 文案校正 | api-audit red=0（38 implemented/74 diff） |

## 2026-11-27 修订（窗口自测补强：搜索焦点 + 翻月回调）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_render` / `cascader_render` | +`SearchFocusNode() *focus.FocusNode` | 供状态层把搜索编辑器节点登记到窗口焦点管理器（K8） |
| kit | `ui/kit/tree_select_state` / `cascader_state` | Build 注册 `w.FocusManager().Register`、Dispose 注销 | 真窗键入可达（此前 RequestFocus 静默失败） |
| kit | `ui/kit/date_picker_props` / `date_picker_render` | +`OnPanelChange func(view DateEngineDate)`；`shiftMonth` 触发 | 官方 onPanelChange 的 value 面（mode 待面板族） |
| 示例 | `examples/kit/tree-select` | +ts#8（非受控搜索）、异步卡移首屏；真窗用例 +3（键入/Esc/异步回填） | 四主题 audit + fp 重基线 |
| 示例 | `examples/kit/date-picker` | 真窗用例 +1（header 翻月） | 四主题 audit + fp check |

## 2026-11-27 修订（TimePicker 收口：列滚动/disabledTime/12h/清除/locale）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_picker_props` | +`DisabledTime func(now DateEngineDate) DateEngineDisabledTime`、`OnClear func()` | 官方 disabledTime/onClear 落地 |
| kit | `ui/kit/time_picker_render` | 每列独立滚动（`scroll[4]`/`maxScroll`/`centerScroll`/`onPanelWheel`/偏移点击映射）、`columnValues`（步长/12h/上下午）、`pickValue`（禁用守卫/AM-PM 映射）、`setNow`、`clear`、真图标、locale 占位；查询口 `ScrollOffset/PanelColumns/PanelSize` | 修复「只画 8 行、>7 不可达」根因 |
| kit | `ui/kit/date_engine_theme` | `DateEngineLocaleText` +`TimePlaceholder`/`MeridiemAM`/`MeridiemPM`（zh/en） | 时间占位与上下午文案 |
| kit | `ui/kit/date_engine_format` | 格式 +`h`（1–12）/`a`（上下午）令牌；解析接受 `h` | 12h 显示与回读 |
| kit | `ui/kit/time_picker_state` | `Build` 调 `syncPopup` + `SetOverlayCount("time-picker")` | 初始 open 首帧出面板 |
| 示例 | `examples/kit/time-picker` | +tp#7（交互）/tp#8（disabledTime）首屏卡；facts panel_columns/width/height/text/live7_*/live8_hour；用例 +4 真窗（开合/点选/清除/禁用） | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/time_picker_render_test.go` | 滚动可达 16 点/禁用守卫/上下午/清除/meridiem 格式 5 例 | — |

## 2026-11-27 修订（DatePicker 面板族：month/year/quarter + header 下钻）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_theme` | `DatePickerResolved` +`WithoutTimeCellHeight`/`YearMonthCellWidth`/`QuarterContentHeight`/`YearPanelCellHeight`；+`DatePickerPanelSize(r, picker)`；`PanelWidth` 公式（288）不变 | 官方 panel.ts 面板族 token |
| kit | `ui/kit/date_picker_render` | `kind/mode` + `panelSize`（按模式）/`shiftPanel`（月/年/十年）/`drill`/`selectMonth/selectYear/selectQuarter/commit`；`paintMonthPanel/paintYearPanel/paintQuarterPanel/paintMonthYearCell`；`DisplayFormat`/`PanelKind`/`PanelMode` 查询口；触发框默认格式按 picker | 面板族与切换 |
| kit | `ui/kit/date_picker_props` | `DefaultDatePickerProps.Format` 置空（默认格式由 picker 派生） | month `YYYY-MM`/year `YYYY`/quarter `YYYY-[Q]Q`/week `YYYY-wo` |
| 示例 | `examples/kit/date-picker` | +dp#7/#8/#9（month/year/quarter）；facts kind/panel_w/panel_h/text、live7_month；用例 +3（尺寸/选月/下钻） | 四主题 audit + fp 重基线 |

## 2026-11-27 修订（DatePicker picker=week 面板）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_theme` | +`WeekPadH`（paddingSM=12）；`DatePickerPanelSize` week → 8×cell+2×12=312 |
| kit | `ui/kit/date_picker_render` | week 分支：周号首列/选中周整行/点任一日提交该周周首（locale 周起）/`YYYY-wo` 默认格式 | picker=week 落地 |
| 示例 | `examples/kit/date-picker` | 「周选择」独立段（首屏）+ dp#10；真窗用例 DP-p4；facts live10_* | 四主题 audit + fp 重基线 |

## 2026-11-27 修订（DatePicker showTime + 时间列共享模型）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_columns.go`（新） | `timeColumnsModel`：`count/values/indexOf/label/disabled/apply`（时/分/秒/上下午/步长） | TimePicker 与 DatePicker showTime 共用单一实现 |
| kit | `ui/kit/time_picker_render` | 列语义委托模型（`columnValues/selectedIndex/pickValue` 等），行为不变 | 去重复实现 |
| kit | `ui/kit/date_picker_props` | +`ShowTime bool`/`TimeFormat`/`DisabledTime func(now)`/`OnOk func(value)` | 官方 showTime 面 |
| kit | `ui/kit/date_picker_render` | showTime 联合面板：`paintTimeColumns`（列/页脚此刻·确定）/`pickTime`/`centerTimeScroll`/`setNowTime`/`commitCurrent`；`PanelSize()`；格式 `YYYY-MM-DD HH:mm:ss`；选中日期保时间不关 | 日期+时间组合 |
| 示例 | `examples/kit/date-picker` | dp#11（首屏）+ facts live11_* + 真窗 DP-p5；panel_w/h 改用 `PanelSize()` | 四主题 audit + fp 重基线 |

## 2026-11-27 修订（DatePicker RangePicker + 共享网格绘制）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_range.go`（新） | `DatePickerRangeProps`（Value/ValueSet/DefaultValue/Placeholder[2]/Format/Size/Variant/Status/Disabled/AllowClear/Open/Min/Max/DisabledDate/OnChangeRange/OnOpenChange/OnClear/Width/TrackID）、`DatePickerRange(props)`、`BuildDatePickerRange`、`DatePickerRangeInstance`（Value/IsOpen/ViewMonths/Size/Outer） | 区间选择组件 |
| kit | `ui/kit/date_picker_render` | 抽取共享绘制 `paintDateGrid`/`paintPanelHeaderAt`/`paintIconAt`/`measureLabel`/`paintLabelAt`；DatePicker 改用共享实现 | 单一网格实现 |
| 示例 | `examples/kit/date-picker` | 「区间选择」首屏段 + rp#0；facts（view/start/end/live）与 RP-g1/RP-b1 用例 | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | Range 正序/倒序交换/双屏翻月/清除 | — |

## 2026-11-27 修订（DatePicker mode/needConfirm/onPanelChange(mode)）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` | +`Mode/ModeSet`、`NeedConfirm/NeedConfirmSet`、`DatePickerNeedConfirm`；`OnPanelChange` 签名 → `(view, mode)` | 官方 mode/needConfirm 面 |
| kit | `ui/kit/date_picker_render` | `dpModeToEngine/modePicker`；受控 mode 在 Build/updateProps 重放；needConfirm=false 隐藏页脚 + 即时 onChange/即时提交 | 视图与确认语义 |
| 示例 | `examples/kit/date-picker` | dp#12（受控 month）+ facts `mode`/`live0_mode`/`live6_mode`；DP-p1/DP-p3 断言补 mode | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | 受控 mode 回显 / onPanelChange mode / needConfirm=false | — |

## 2026-11-27 修订（DatePicker presets）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` | +`DatePickerPreset{Label,Value,ValueFunc,Resolve}`、`DatePickerProps.Presets`/`DatePickerRangeProps.Presets` | 官方 presets |
| kit | `ui/kit/date_picker_render` / `date_picker_range` | 左列绘制/点击分流/内容平移；`applyPreset`；`presetsPad`（120）；`PanelSize` 含列 | 快捷项 |
| 示例 | `examples/kit/date-picker` | dp#13（presets）+ 真窗 DP-pre1；facts `live13_day`/`rp.presets_panel_w` | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | 单/区间预设、ValueFunc、面板宽 | — |

## 2026-11-27 修订（DatePicker multiple）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` | +`Multiple/ValueMultiple/ValueMultipleSet/DefaultMultiple/MaxTagCount/OnChangeMultiple` | 官方 multiple |
| kit | `ui/kit/date_picker_render` | `multi` 活值/`toggleMulti`/`paintMultiTags`/grid `multi` 参数（共享）/clear 多选 | 多日期 |
| 示例 | `examples/kit/date-picker` | dp#14（预设 2 项、MaxTagCount1）+ 真窗 DP-mu1；fact `live14_len` | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | toggle on/off、保持展开、清空 | — |

## 2026-11-27 修订（DatePicker RangePicker order）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_range` | +`Order/OrderSet`、`DatePickerRangeOrder`（默认 true 自动升序） | 官方 order |
| 测试 | `ui/kit/date_picker_render_test.go` | order=false 保序 / 默认交换 | — |

## 2026-11-27 修订（DatePicker RangePicker activeBar）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` / `date_picker_range_render` | +`ActiveBar/ActiveBarSet`、`DatePickerRangeActiveBar`、`ActiveBarSide()`；trigger 底 2px 主色条 | 官方 activeBar |
| 测试 | `ui/kit/date_picker_render_test.go` | 活动端 -1/0/1 与开关 | — |

## 2026-11-27 修订（DatePicker RangePicker 时间范围）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` / `date_picker_range_render` | +`ShowTime/TimeFormat/DisabledTime`；双时间块（`paintTimePanels`）/`pickTime`/`commitRange`/`centerTime`；面板 576×560 | 官方 range showTime |
| 测试 | `ui/kit/date_picker_render_test.go` | 尺寸/格式/选日期不关/两端时间/OK 提交 | — |

## 2026-11-27 修订（DatePicker locale 覆盖）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_props` / `date_picker_render` | +`Locale`（组件级覆盖 scope）、`localeName()`、`HeaderText()` | 官方 locale 语义（ConfigProvider 级在桌面等价） |
| 示例 | `examples/kit/date-picker` | facts `dp.locale_en_header/week_start/zh_header`（不加卡） | 零指纹变化 |

## 2026-11-27 修订（hover 指针移动通道 + 区间预览）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 行为 | `ui/kit/internal/behavior` | `InteractiveConfig.OnHoverPoint func(x,y)`（Move 且 hovered 时回调区域局部点） | 共享 hover 通道（Tooltip/Popover 可复用） |
| kit | `ui/kit/interactive_widget.go` | `GestureProps.OnHoverPoint` 接线 | 组合控件可用 |
| kit | `ui/kit/date_picker_range_render` | `hover` 预览：`onPanelHover/PreviewRange/repaint`；band=[start,hover] | 官方 range hover 预览 |
| 测试 | `ui/kit/date_picker_render_test.go` | `TestDatePickerRangeHoverPreview` | — |

## 2026-11-27 修订（弹层坐标空间/滚轮消费）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit/浮层 | `ui/kit/popup_host.go` | 解析前锚点减 `PageScrollY`（页面→窗口坐标） | K9 主因修复 |
| kit/窗口 | `ui/kit/window.go` | 外点关闭判定同样换算 | K9 |
| 路由 | `ui/embedder/input_router.go` | WheelConsumer 消费后不再下发全局 `OnPointer` sink | K10 结案 |

## 2026-11-27 修订（RangePicker pickStart 语义）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_range_render` | `pickStart` 初值/updateProps 语义：无起点或两端已满 → 起点阶段 | antd 二次选择语义（K9 残留根因） |

## 2026-11-27 修订（DatePicker 键入编辑，K11 第一刀）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_render/state` | 触发框持久 `textinput.Box`；`InputText/parseCommit/onInputKey`；FocusNode 注册；值文本单次绘制 | 官方可键入日期（单选） |
| 测试 | `ui/kit/date_picker_render_test.go` | `TestDatePickerTypedInput`（ISO/斜杠/非法回填） | — |
| 示例 | `examples/kit/date-picker` | 真窗 DP-t1 键入提交用例 + facts live0_day/month | — |

## 2026-11-27 修订（K11 续刀）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/typed_input.go`（新） | `typedInput`（Box/Resize/Text/SetText/FocusNode/Place） | 三选择器共用键入编辑 |
| kit | `ui/kit/date_picker_props` | +`Mask`（9=数字占位，提交前校验） | 官方 mask |
| kit | `ui/kit/date_picker_render` | DP 改共享 typedInput；`matchMask` | — |
| kit | `ui/kit/time_picker_render/state` | 键入（parseCommit/onInputKey/displayValue/焦点注册/单次绘制） | 时间键入 |
| kit | `ui/kit/date_picker_range_render` | 双编辑器（分侧解析/双焦点注册/单次绘制/两端齐备提交） | 区间键入 |
| 引擎 | `ui/kit/date_engine_format` | `a` 令牌解析（AM/PM/上午/下午）+ 解析后应用 12h；无年份格式中性日期兜底；解析缓存按 locale 区分 | 12h/时间片段解析 |
| 示例 | date-picker/time-picker | dp#15 mask 卡；facts（live15/live7_minute） | 卡/数据 |
| 测试 | `ui/kit/date_picker_render_test.go` | meridiem/mask/TP/RP 键入 4 组单测 | — |

## 2026-11-27 修订（typedInput 聚焦全选）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/typed_input.go` | 聚焦钩子内 `Editor.SelectAll()`（键入替换旧值） | antd 输入语义；K13 追加问题修复 |
| 示例 | `examples/kit/date-picker` | 恢复 RP-t1（两端键入真窗）通过 | TP-t1/DP-mask1 暂撤（K13 续查） |

## 2026-11-27 修订（typedInput 点击即全选；K13 结案）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/typed_input.go` | +`SelectAll()`；三组件点击聚焦路径显式 RequestFocus+SelectAll | 已聚焦时 RequestFocus 为 no-op 的补偿 |
| 示例 | `examples/kit/date-picker` | 「掩码」独立段（dp#15 置首屏）；恢复 DP-mask1 | 卡超窗修复 |
| 示例 | `examples/kit/time-picker` | 恢复 TP-t1（键入时间） | — |

## 2026-11-27 修订（RTL 镜像语义）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/date_picker_render` | `rtl/gridCX/logicalFromX`；header 图标/导航反转；日期/月/年/季绘制与命中镜像 | scope.Dir=RTL |
| kit | `ui/kit/date_picker_range_render` | 左右屏交换 + 网格镜像（`rtl()`） | 区间 RTL |
| kit | `ui/kit/time_picker_render` | `colX/colFromX`（时间列顺序镜像，滚轮取列同步） | 时间 RTL |
| 测试 | `ui/kit/date_picker_render_test.go` | LTR↔RTL 点击对照、RTL 表头语义 | — |

## 2026-11-27 修订（真窗 RTL 车道 v0）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/date-picker` / `time-picker` | +`-dir ltr|rtl`、`-rtl-check`（真窗自检：镜像点击→回调观测→JSON/退出码） | RTL 真窗证据车道 |

## 2026-11-27 修订（audit dir 车道）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 断言机器 | `uitest/audit` | `Case.Dir`（json `dir`）+ runner 按 `GPUI_AUDIT_DIR` 过滤；不匹配记 skip | LTR/RTL 双车道 |
| 示例 | date-picker/time-picker | `-dir rtl`/`-rtl-check` 设 `GPUI_AUDIT_DIR=rtl`；主 spec +RTL 用例（d1/d2/r1、t1） | RTL 并入正式门禁 |

## 2026-11-27 修订（验证债：K9/K10 单测 + K12 取帧）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit（内部） | `ui/kit/popup_host.go`/`window.go` | `popupAnchorWindow`/`popupHitInEntry`（未导出，PopupHost 与外点判定共用） | K9 公式收敛 + 单测 |
| 测试 | `ui/kit/popup_coords_test.go`、`ui/embedder/input_router_test.go` | 滚动换算矩阵 / 滚轮消费不下发 sink | K9/K10 常驻单测 |
| 断言机器 | `uitest/run.go` | 取帧均匀帧重取（≤3 次，Invalidate+等 1 帧） | K12 |

## 2026-11-27 修订（K8 收尾）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/cascader` | +ca#8（非受控搜索首屏卡）+ facts live8_query/open；K8-t1/t2 真窗用例；CA-m2 断言按 K9 翻转口径调整 | 键入通道真窗验证 |

## 2026-11-27 修订（TimePicker Range/needConfirm/extraFooter/locale）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_picker_props` | 单选 +`NeedConfirm/NeedConfirmSet`、`RenderExtraFooter Widget`、`Locale`、`TimePickerNeedConfirm`；新增 `TimePickerRangeProps`（双值/占位/格式/步长/12h/NeedConfirm/Order/OnCalendarChange/RenderExtraFooter/Locale/OnChangeRange/OnClear）、`TimePickerRangeOrder/NeedConfirm`、`DefaultTimePickerRangeProps` | 官方 Range/needConfirm/footer/locale |
| kit | `ui/kit/time_picker_render` | 单选 needConfirm（草稿+确定+还原）、extraFooter 插槽（Column+SizedBox）、localeName、`OKText/PlaceholderText` | — |
| kit | `ui/kit/time_picker_range_render`（新） | `TimePickerRange(props)`、`BuildTimePickerRange`、实例（Value/IsOpen/InputTexts/InputFocusNodes/PanelSize/Size/Outer） | 区间时间选择 |
| 示例 | `examples/kit/time-picker` | 「区间选择」「确认与底部」首屏段 + tpr#0/tp#9/tp#10 + facts + 4 条真窗用例 | 四主题 audit + fp 重基线 |
| 测试 | `ui/kit/date_picker_render_test.go` | needConfirm/locale/Range 选时提交/键入/order+calendar 5 组 | — |

## 2026-11-27 修订（TimePicker 转绿收尾三项）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_picker_props` | 单选 +`HideDisabledOptions`/`ChangeOnScroll`/`Prefix` | 官方三项落地 |
| kit | `ui/kit/time_picker_render` | `columnValues` 过滤禁用项（绘制/点击/滚动/索引同源）；`applyWheelValue`（滚轮改值保持偏移）；`contentX`（前缀）；`TimePickerRangeProps` 见前修订 | 收尾 |
| 测试 | `ui/kit/date_picker_render_test.go` | `TestTimePickerHideDisabledAndScroll`（过滤/滚轮改值/前缀原点） | — |

## 2026-11-27 修订（ColorPicker 渐变/locale 基础件）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_props` | +`Gradient/GradientStops/GradientStopsSet/GradientPresets/Locale/OnChangeGradient`；`ColorPickerLocaleText/ResolveColorPickerLocale` | 渐变基础/locale |
| kit | `ui/kit/color_picker_render` | 渐变触发条/预设条/首段编辑回调；预设命中（单色/渐变）；面板高度纳入预设行；`GradientText/PresetsText` | — |
| kit | `ui/kit/color_picker_theme` | small 高度按选择器内容口径（K14）；面板高度含预设行 | — |
| 测试 | `ui/kit/date_picker_render_test.go` | `TestColorPickerGradientLocale` | — |

## 2026-11-27 修订（ColorPicker 渐变 stop 编辑器 + K15/K16）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_props` | +`OnClear func()`；`Width` 语义改 0=内容自适应（>`0` 覆盖） | allowClear 真清除；K15 触发框宽 |
| kit | `ui/kit/color_picker_theme` | `ColorPickerResolved` +`TriggerBlock`；`ResolveColorPicker` 触发框几何（色块 controlHeightSM/XS/LG + 2*paddingXXS；default 32/24/40，compact 29/22/36）；`ColorPickerPanelHeight` 渐变行 +16 / disabledAlpha 少一行滑块 | K15 校准 |
| kit | `ui/kit/color_picker_render` | 渐变 stop 编辑器（点轨道新增/拖手柄改位/拖出 130px 删除/active 选中，最少两段）；`clearHitRect/clearValue`；`valueOwned` 非受控保活；`gradApply/gradPublish`（拖动中不重建手势节点） | 官方 GradientColorBar 指针语义 |
| kit | `ui/kit/track` | +`MarkTrackedWindowSpace(id)` / `TrackedWindowSpace(id)` | 测量契约：窗口空间节点不做页面滚动换算 |
| kit | `ui/kit/popup_host` | PopupHost 包 `TrackedRect` 时标记 window-space（K16） | 弹层锚点读数=渲染放置值 |
| uitest | `uitest/run.go` | `EvalContext`/`resolvePoint` 页面→窗口换算跳过 window-space id | 弹层内点击落点修正 |
| 示例 | `examples/kit/color-picker` | 新增「渐变」卡（cp#6..cp#9）与「清除颜色」卡（cp#10）；facts live_stop_count/live_stops_css/live_cleared/has_value；真窗用例 7 条 | 四主题 audit/指纹重基线 |
| 测试 | `ui/kit/color_picker_gradient_test.go`（新）+`popup_host_test.go` | 触发框四主题尺寸/自适应宽/面板高/新增/拖动/拖出删除/clear/保活；弹层 window-space 标记 | — |

## 2026-11-28 修订（ColorPicker 面板颜色输入 + 单色/渐变切换）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_props` | +`Mode`/`ModeOptions`/`DisabledFormat`/`OnFormatChange`；`ColorPickerModeSingle/Gradient`；`ColorPickerNextFormat`；locale +`SingleColor/GradientColor` | 官方 mode / format |
| kit | `ui/kit/color_picker_theme` | `ColorPickerResolved` +`OpRowH/InputRowH/InputFont/InputGap/StepperW/AlphaInputW/InputBorder/FillTertiary`；`ColorPickerShowOperation`；`ColorPickerPanelHeight` 纳入操作栏/输入行 | 面板布局 |
| kit | `ui/kit/color_picker_render` | `PanelHeight()`；面板画布叠放输入编辑器（popup content=panelCanvas）；模式切换/输入提交/步进器/format 循环；`applyEditedColor` 单一提交口 | — |
| kit | `ui/kit/color_picker_input.go`（新） | 操作栏/输入区几何、`displayStops`、`applyEditedColor`、段选与输入命中、`PanelFocusNodes` | 官方 operation/ColorInput |
| kit | `ui/kit/color_picker_state` | 面板输入焦点节点按集合差量登记/注销 | 键盘路由 |
| 示例 | `examples/kit/color-picker` | cp#6 +ModeOptions、cp#0 live hex/rgb/format、`panel_h` facts；新增模式/输入/format 真窗用例 | 四主题 audit |
| 测试 | `ui/kit/color_picker_gradient_test.go` | 模式切换/输入提交/format 循环/渐变模式输入 4 组 | — |

## 2026-11-28 修订（ColorPicker 转绿：RTL + onChangeComplete）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_props` | +`OnChangeComplete func(ColorModelValue)` | 官方 onChangeComplete（聚合值） |
| kit | `ui/kit/color_picker_render` | 完成事件出口 `currentValue/emitComplete`（取色块点击/渐变新增/拖动结束/删除触发；输入/预设/清除不触发） | — |
| kit | `ui/kit/color_picker_input` | RTL 镜像基元 `rtl/mxBox/mxCenter/ltrX`（命中反射回 LTR 几何） | 方向布局 |
| 示例 | `examples/kit/color-picker` | `-dir rtl` 车道 + `GPUI_AUDIT_DIR=rtl`；cp#11 complete 夹具；RTL 四例 + complete 一例 | — |
| 测试 | `ui/kit/color_picker_gradient_test.go` | `TestColorPickerRTLMirror`/`TestColorPickerChangeComplete` | — |

## 2026-11-28 修订（Upload 收口：官方 9 卡 + 主题分档几何 + locale/RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/upload_kit_widget.go` | +`ResolveUploadLocale(lang string) (trigger, dragText, dragHint, upload string)`；`UploadPaintResolved` 新增导出字段 `ButtonPadX/ButtonGap/RowPitch/ItemHeight/ItemPadX/ActionSize/CardGap/CardInset/CardThumb/ThumbSize/ProgressLine/DragPad/DragRadius/DragIcon/DragHeight/DragTitle/DragHint/SpanPad/InnerPad/GapIconText/GapTextHint/TitleLine/HintLine/ThumbBg/RadiusLGx`（旧 `RowHeight` 移除、`CardSize` 改 102） | 几何对齐官方 6.5.1 DOM 且按主题分档 |
| kit | `ui/kit/upload_props.go` | `DefaultUploadProps()` 行为变更：`TriggerLabel/DragText/DragHint` 默认值由写死英文改为空串（绘制时走 locale，显式 props 仍优先） | 不写死用户可控文案 |
| kit | `ui/kit/locale.go` | locale 表新增键 `Upload.trigger` / `Upload.dragText` / `Upload.dragHint` / `Upload.uploadButton`（zh-CN + en-US） | 官方 zh/en 文案 |
| 示例 | `examples/kit/upload` | 11 夹具 up#0..#10 + 9 官方卡；facts `row_height/card_size/list_type/upload_type/max_count/file_count/statuses/trigger_visible/live_*`；`-dir rtl` 车道；新增 `officialcheck_{default,dark,compact,dark-compact}.json`（各 12 行） | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/upload_*_test.go` + `ui/kit/testdata/upload_cases.json` | defaults 三文案改空（locale 驱动） | — |

## 2026-11-28 修订（Tooltip 收口：PopupHost 出流 + 12 向定位 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tooltip_props.go` | +`TooltipLeftTop`/`TooltipLeftBottom`/`TooltipRightTop`/`TooltipRightBottom`（placement 常量补齐 12 向，官方同名） | 官方 placement 12 向 |
| kit | `ui/kit/tooltip_theme.go` | `TooltipResolved` +`MinHeight`；`ResolveTooltip`：`PadV=paddingSM/2`（4→6/4）、`ArrowSize` 8→16、`MinHeight=controlHeight`；自定义 `Color` 时文字按官方 util.ts 亮度规则取 `#FFF/#000` | 官方 6.5.1 DOM 读数 |
| kit | `ui/kit/tooltip_render.go` | 气泡迁 F4 `PopupHost` 出流（`PopupEntry` 注册/`ResolvePopupPlacement` 12 向 + flip/shift）；箭头菱形绘制 `paintArrow/arrowBox`；`tooltipOverlayPlacement`；hover `mouseEnterDelay/mouseLeaveDelay` 走窗口 ticker（`tooltipDelayTicker`/`SetWindow`/`cancelDelay`）；+`PopupID()`；`BubbleOffset` 间距 8→12（保留给 Popover/Popconfirm 共享面） | F4 弹层能力 |
| kit | `ui/kit/tooltip_state.go` | 触发区交互壳（捕获布局后 render object 作锚点）+ open 时登记/关闭清除 popup + K4 计数 + 首帧未布局重试一次 | — |
| tooling | `scripts/browserbase/{bundle_demo,read_demo}.mjs` + `scripts/spectools/{styletruth,officialcheck}.go` | bundle：每卡 `getPopupContainer`（弹层落在卡内）+ `token:{motion:false}`（读数取最终态）；read：`--hover` 派发 mouseover/mouseenter 打开悬停弹层；styletruth：`--hover` 透传；officialcheck：+`prop`/`expect_text` computed-style 层（padding/圆角/字号/底色） | 读数管线（后续 Popover/Dropdown 复用） |
| 示例 | `examples/kit/tooltip` | 5 官方卡（基本/位置/箭头展示/多彩文字提示/禁用）+ 21 夹具（12 向 + 右缘/贴底翻转探针 + 多彩三色）；facts 增 min_height/fg/bubble_w/bubble_h/popup_count；`official_dom_*.json` + `officialcheck_*.json` 四主题 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/tooltip_placement_test.go`（新） | 几何四主题（PadV/MinHeight/字号/气泡高/箭头盒）、12 向映射、箭头边位、贴底翻转、亮度文字 | — |

## 2026-11-28 修订（Popover 收口：PopupHost 出流 + 线框内距 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_chrome.go`（新，共享件） | +`PopupArrowBox(actual, ow, oh, anchorCx, anchorCy, originX, originY, box)`；+`hoverDelay`（`Schedule/Cancel`，窗口帧 ticker 托管 enter/leave 延时） | Tooltip/Popover 单一箭头/延时实现（后续 Dropdown/Menu 复用） |
| kit | `ui/kit/tooltip_render.go` | 箭头改调共享 `PopupArrowBox`；延时改用共享 `hoverDelay`（行为不变，删本组件第二份实现） | 收敛：去重复副本 |
| kit | `ui/kit/popover_theme.go` | `PopoverResolved` 新增 `TitlePadTop/TitlePadBottom/TitlePadH/ContentPadV/ContentPadH/BorderWidth/LineHeight/ArrowSize`；`InnerPadding` 固定 12（官方 innerPadding）；`PadH` 保留=`padding`（Popconfirm 共享面沿用）；线框内距按官方公式（(controlHeight-fontHeight)/2 上下、底减 1 给分隔线） | 官方 6.5.1 DOM 读数 |
| kit | `ui/kit/popover_render.go` | 气泡迁 F4 `PopupHost` 出流（12 向 + flip/shift）；`Outer()` 改回触发区 render root；箭头菱形 `paintArrow`；+`PopoverArrowVisible`/`PopupID()`/`SetWindow()`；`BubbleOffset` 间距 8→12（共享面保留）；内容行尾空行剔除 | F4 弹层能力 |
| kit | `ui/kit/popover_state.go` | 触发区交互壳（布局后锚点捕获）+ popup 登记/清理 + K4 计数 + 首帧未布局重试一次 | — |
| 示例 | `examples/kit/popover` | 4 官方卡（基本/位置/箭头展示/线框风格）+ 18 夹具（12 向 + 翻转探针 + 线框常显面板）；facts 增 title_pad_top/content_pad_v/arrow_size/bubble_w/bubble_h、`pop.hover_open`/`pop.wire_open`；`official_dom_*.json` + `officialcheck_*.json` 四主题 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/popover_placement_test.go`（新）+ `ui/kit/tooltip_placement_test.go` | 普通/线框四主题尺寸、线框内距、箭头开关；Tooltip 箭头边位改共享函数 | — |

## 2026-11-28 修订（Popconfirm 收口：PopupHost 出流 + 官方读数 + 气泡内按钮命中）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popconfirm_theme.go`（新） | +`ResolvePopconfirm(seed, props) PopconfirmResolved`（Pad/Radius/FontSize/LineHeight/IconW/IconH/DescGap/MsgGap/BtnGap/BtnH/BtnRadius/BtnPadX/ArrowSize + 颜色）；+`PopconfirmIconName(name)`（Pascal/kebab → 官方 `name|theme`，默认 exclamation-circle|filled） | 官方 6.5.1 读数（图标/标题/按钮几何） |
| kit | `ui/kit/popconfirm_props.go` | +`IconColor`/`NoIcon`；`OkText/CancelText` 默认改空 → locale（Popconfirm.okText/cancelText，zh 确定/取消、en OK/Cancel）；+`ResolvePopconfirmLocale(lang)` | 文案不写死 + 图标可定制 |
| kit | `ui/kit/popconfirm_render.go` | 气泡迁 F4 `PopupHost` 出流（12 向 + flip/shift）；图标用 `prim.PaintAntdIcon` 绘制（默认 colorWarning，IconColor 覆盖）；标题有描述时 fontWeightStrong（无描述 normal）；气泡内容 `GestureBox` 路由确认/取消命中（`OnConfirm/OnCancel` 后关闭）；+`PopupID()`/`SetWindow()`；`Outer()` 改回触发区；`BubbleOffset` 间距 8→12 | F4 弹层能力 |
| kit | `ui/kit/popconfirm_state.go` | 触发区交互壳（click 默认 / hover；Disabled 不响应）+ popup 登记/清理 + K4 计数 + 首帧未布局重试一次 | — |
| tooling | `scripts/browserbase/read_demo.mjs` + `scripts/spectools/styletruth.go` | +`--click`（逐卡点触发件一次 → 立即快照 → 合并；避免后点关前卡）；`collectGeneric` 抽为共享函数 | 点击型浮层读数通道（Dropdown/Menu 复用） |
| 示例 | `examples/kit/popconfirm` | 3 官方卡（基本/位置/自定义 Icon 图标）+ 16 夹具（12 向 + 翻转探针 + 自定义图标）；facts 增图标/间距/按钮几何、`popc.open0`/`popc.confirmed`/`popc.canceled`；`official_dom_*.json` + `officialcheck_*.json` 四主题 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/popconfirm_placement_test.go`（新） | 四主题几何（图标/按钮/气泡高）、图标名解析（Pascal/kebab/未知回退）、locale 默认文案 | — |

## 2026-11-28 修订（Dropdown 收口：菜单出流 + 官方读数 + 指针移入保持）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_host.go`（共享件） | `PopupEntry` +`Gap`（弹层与锚点偏移，0=默认 12）/+`OnHoverInside`；+`ResolvePopupPlacementGap(anchor,ow,oh,vw,vh,want,gap)` | Dropdown 偏移 4；hover 型弹层保持 |
| kit | `ui/kit/window.go`（共享件） | PointerMove → `hoverInsidePopups`（指针落入弹层时回调 `OnHoverInside`，取消“离开触发区即关”的待定动作） | 允许指针移入菜单 |
| kit | `ui/kit/dropdown_props.go` | `DropdownMenuItem` +`Danger`；`DropdownProps` +`MouseEnterDelay/MouseLeaveDelay`（默认 0.15/0.1，rc-trigger 官方） | 危险项 + hover 延时 |
| kit | `ui/kit/dropdown_theme.go`（新） | +`ResolveDropdown(seed, props) DropdownResolved`（Pad/Radius/ItemH/ItemPadV/ItemPadH/ItemRadius/IconSize/IconW/IconGap/ArrowSize/Gap + 颜色） | 官方 6.5.1 menu 读数 |
| kit | `ui/kit/dropdown_render.go` | 菜单迁 F4 `PopupHost` 出流（Gap=4；min-width=触发区宽；12 向 + flip/shift）；图标 `PaintAntdIcon` 实绘；危险/禁用配色；菜单项命中（GestureBox OnTapAt）；箭头菱形（默认不显示）；+`DropdownArrowVisible`/`PopupID()`/`SetWindow()`；`Outer()` 改回触发区；`MenuOffset` 间距 8→4 | F4 弹层能力 |
| kit | `ui/kit/dropdown_state.go` | 触发区交互壳（hover 延时 / click；contextMenu/manual/disabled 不响应）+ popup 登记/清理 + K4 计数 + 首帧未布局重试一次 | — |
| 示例 | `examples/kit/dropdown` | 3 官方卡（基本/弹出位置/箭头）+ 17 夹具（4 项含图标禁用/禁用/危险 + 12 向 + 翻转探针）；facts 增菜单/项/图标几何、`dd.open0`/`dd.clicked`/`dd.clicks`；`official_dom_*.json` + `officialcheck_*.json` 四主题 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/dropdown_placement_test.go`（新） | 四主题菜单几何 + 箭头默认隐藏 | — |

## 2026-11-28 修订（Menu 收口：三模式 + 子菜单浮层出流 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/menu_props.go` | `MenuProps` +`Popup`（子菜单浮层内的纵向菜单口径） | 浮层内距/圆角/缩进口径 |
| kit | `ui/kit/menu_theme.go`（新） | +`ResolveMenu(seed, props) MenuResolved`（三模式行高/外边距/圆角/内距/缩进/组标题/浮层内距 + 颜色 + dark 主题）；+`MenuGroupPadHAt`/`MenuItemPadHAt` | 官方 6.5.1 menu 读数（含 compact 35/40.25/28 档） |
| kit | `ui/kit/menu_render.go` | 三模式重排（横向行内平铺+下划线；内嵌递归缩进+组标题+子菜单就地展开；垂直列表）；子菜单浮层迁 F4 `PopupHost`（下开/右开、间隙 0、朝向侧 padding、指针移入保持、`OnHoverPoint` 开浮层）；图标 `PaintAntdIcon` 实绘；组标题/选中/危险配色；`Outer()` 改为触发/菜单根；+`SetWindow`；`RowHeight` 返回模式行高（移除硬编码 40 与左 3px 指示条） | F4 弹层能力 |
| kit | `ui/kit/menu_state.go` | 菜单根包裹（Popup 锚点源）+ popup 登记/清理 + K4 计数 | — |
| 示例 | `examples/kit/menu` | 3 官方卡（顶部导航/内嵌菜单/垂直菜单）+ 3 夹具；facts 覆盖模式/行高/缩进/组标题/浮层登记/live 选中与展开；`official_dom_*.json` + `officialcheck_*.json` 四主题 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/menu_placement_test.go`（新） | 三模式几何、浮层口径、dark 主题 | — |

## 2026-11-28 修订（Modal 收口：内容驱动几何 + 官方读数 + Esc 拦截）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme/algorithm.go` | `PaddingContentHorizontal` 由 sizeLG(24) 修正为 sizeMS(16)（官方 theme/util/alias.ts；`PaddingContentHorizontalLG` 仍 sizeLG）；`algorithm_test.go` 增 `paddingContentHorizontal`/`paddingContentHorizontalLG` 两行黄金对账 | 修正 Button paddingInline 15、Modal 页脚按钮内距 15 |
| kit | `ui/kit/modal_host_theme.go` | +`ModalChrome`；+`ResolveModalChrome(seed) ModalChrome`（内容内距 paddingMD/paddingContentHorizontalLG、header 行高与下距 marginXS、body 行高/段距、footer 上距 marginSM、按钮高/内距/圆角/间距、关闭按钮尺寸/内缩/图标、面板·遮罩·按钮色） | 官方 6.5.1 modal 读数（default/compact 双档） |
| kit | `ui/kit/modal_host_render.go` | +`ModalPanelLayout`（面板 + header/body/footer 带 + close/ok/cancel 矩形）；+`ComputeModalPanel(...)` 内容驱动面板高（三段正文 218、compact 190；header/body、body/footer 边距按 margin collapse）；移除 `ComputeModalHostPanel`（由 `ComputeModalPanel` 承接；`ResolveModalHostWidth`/`ZIndexForDepth` 保留） | 组件与宿主共用单点几何 |
| kit | `ui/kit/modal_render.go` | 标题 16/24·600、正文多段渲染、关闭图标描线、页脚按钮几何（高 32/28、内距 15/11、圆角 6、间距 8/4、右内距 24/16）；onOk/onCancel/关闭/遮罩只回调不改开合（官方语义）；+`Layout()` / `PressEsc()` / `HandleKey(input.KeyEvent)`；面板/正文色走 `ModalChrome` | 官方读数对齐 |
| kit | `ui/kit/modal_state.go` | modal 打开时向窗口注册 Esc 拦截（keyboard 选项门控），关闭/Dispose 移除 | Esc 关闭链路 |
| kit | `ui/kit/window.go`（共享件） | +`AddKeyHandler(fn func(input.KeyEvent) bool) func()`（顶层优先，返回移除函数）；+`dispatchKey`（拦截器 true 即吞掉，之后才到 `OnKey` 观察者） | Modal/Drawer Esc 通道 |
| 示例 | `examples/kit/modal` | 2 官方卡（基本 / 自定义模态的宽度 1000+居中）；三段正文夹具；facts 覆盖 panel_x/y/w/h、内距、header/footer、按钮、关闭、回调计数；`official_dom_*.json` + `officialcheck_*.json` 四主题各 20 行 | 四主题读数 0 红 0 unmatched |
| 测试 | `ui/kit/modal_host_render_test.go` | 改走 `ComputeModalPanel`（内容驱动）；`testdata/modal_host_cases.json` centered 期望改 291/218 | — |

## 2026-11-28 修订（Drawer 收口：官方读数 + header/body/footer 几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/drawer_theme.go`（新） | +`DrawerChrome`；+`ResolveDrawerChrome(seed)`（header padding padding/paddingLG、标题 fontSizeLG/lineHeightLG、关闭 fontSizeLG+paddingXS、正文 paddingLG、footer paddingXS/padding、边线 lineWidth + 面板/遮罩/边线色） | 官方 6.5.1 drawer 读数（default/compact 双档） |
| kit | `ui/kit/drawer_render.go` | +`DrawerLayout`（panel/header/close/title/body/footer）；+`ComputeDrawerLayout(p, chrome)`（四向贴边、默认 378/大号 736、header 高含 1px 下边线）；title 16/24·600、extra 右对齐、关闭叉描线、header/footer 边线；onClose/关闭叉/遮罩只回调不改开合；+`Layout()` / `HandleKey(input.KeyEvent)`；`CloseByKeyboard()` 只回调 | 官方读数对齐 |
| kit | `ui/kit/drawer_state.go` | drawer 打开时向窗口注册 Esc 拦截（keyboard 门控），关闭/Dispose 移除 | 复用 `Window.AddKeyHandler` |
| 示例 | `examples/kit/drawer` | 2 官方卡（基础抽屉 / 自定义尺寸 736）；三段正文夹具；facts 覆盖 panel 几何/header/body/关闭/回调计数；`official_dom_*.json` + `officialcheck_*.json` 四主题各 12 行 | 四主题读数 0 红 0 unmatched |
| 工具 | `scripts/browserbase/read_demo.mjs` | portal 采集根新增 `.ant-drawer`（rc-drawer 根类） | Drawer 读数可达 |

## 2026-11-28 修订（Message 收口：内容宽 toast + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/message_theme.go`（新） | +`MessageChrome`；+`ResolveMessageChrome(seed)`（行高 controlHeightLG、内距 (controlHeightLG−fontSize×lineHeight)/2 / paddingSM、图标 fontSizeLG、间距 marginXS、堆叠距 margin、圆角 borderRadiusLG + 颜色） | 官方 6.5.1 message 读数（default/compact 双档） |
| kit | `ui/kit/message_render.go` | toast 宽 max-content（内距×2+图标+间距+实测文本）、画布取最大宽逐条居中、新版在顶；图标改 `prim.PaintAntdIcon` 官方矢量（check/close/exclamation/info/loading）；+`Widths()`/`RowHeight()`/`StackGap()` | 官方读数对齐 |
| kit | `ui/kit/message_state.go` | +`MessageStack(props, initial []MessageProps)`（首建用 `OpenToast` 播种，保留 K4 计数） | 声明式种子入口 |
| 示例 | `examples/kit/message` | 2 官方卡（其他提示类型三条堆叠 / 加载中）；facts 覆盖宽度/行高/内距/图标/间距/类型；`official_dom_*.json` + `officialcheck_*.json` 四主题各 8 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-28 修订（Notification 收口：内容驱动卡片几何 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/notification_theme.go`（新） | +`NotificationChrome`；+`ResolveNotificationChrome(seed)`（卡宽 384、内距 paddingMD/paddingContentHorizontalLG、标题/描述字号行高、段距 marginXS、图标 fontSizeLG×lineHeightLG + marginSM、关闭 controlHeightLG×0.55、堆叠距 margin、操作小按钮几何、进度 2px + 颜色） | 官方 6.5.1 notification 读数（default/compact 双档） |
| kit | `ui/kit/notification_render.go` | 卡片内容驱动高 + 标题/描述测量折行、新版在顶、类型图标 `PaintAntdIcon` 实绘、操作小按钮（primary/链接式）、关闭叉、进度条；+`CardHeights()`/`CanvasWidth()`/`StackGap()` | 官方读数对齐 |
| kit | `ui/kit/notification_state.go` | +`NotificationStack(props, initial []NotificationProps)`（首建 `OpenCard` 播种，保留 K4 计数） | 声明式种子入口 |
| 示例 | `examples/kit/notification` | 2 官方卡（自定义按钮 / 带有图标的通知提醒框）；右对齐摆位；facts 覆盖宽度/高度/内距/图标/操作/关闭；`official_dom_*.json` + `officialcheck_*.json` 四主题各 13 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-28 修订（Tour 收口：fit-content 引导卡 + 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tour_theme.go`（新） | +`TourChrome`；+`ResolveTourChrome(seed)`（最大宽 520、内距 padding/paddingXS、标题/描述字号行高、关闭 fontSize×lineHeight、指示点 6+间距 6、小按钮 controlHeightSM/内距 8−lineWidth/圆角 SM/间距 marginXS、面板到洞口 12、箭头 16 + 颜色） | 官方 6.5.1 tour 读数（default/compact 双档） |
| kit | `ui/kit/tour_mask_render.go`（G3 共享） | +`ComputeTourPanelFit(...)`（内容定宽面板、edge clamp 0）；定位数学抽出 `placeTourPanel`，`ComputeTourMaskPanel` 改走同一 helper（margin 16，行为不变） | G3/G4 单点定位 |
| kit | `ui/kit/tour_render.go` | 面板 fit-content + 内容驱动高、header/description/footer 三带布局、标题 600、指示器/小按钮/关闭叉/16×16 菱形箭头实绘；+`HeaderHeight()`/`FooterHeight()`；Next/Prev/指示器/遮罩路由沿用 G3 语义 | 官方读数对齐 |
| 示例 | `examples/kit/tour` | 2 官方卡（基本三目标 / 非模态）；facts 覆盖打洞/面板/用色/按钮/指示器 + next/change/close 计数；`official_dom_*.json` + `officialcheck_*.json` 四主题各 21 行 | 四主题读数 0 红 0 unmatched |
| 工具 | `scripts/browserbase/read_demo.mjs` | portal 采集根新增 `.ant-tour` | Tour 读数可达 |

## 2026-11-28 修订（Layout 收口：骨架几何 + Flex stretch 修正）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering/flex.go` | cross-stretch 补作用于非 flex 子项（保持自然主轴尺寸、交叉轴 tight 到 flex 行尺寸），对齐 Flutter RenderFlex | Layout Sider 在自动高行填满行高根因 |
| kit | `ui/kit/layout_widget.go` | Header 补 padding 0·paddingInline；Content 去 24 内距；`Sider` 改有状态（`siderState` + `siderBodyWidget`），`SiderInstance` 增 `SetOnChange`/`Update`，触发条底部 expander 布局 + 点击切换（200↔80、OnCollapse） | 官方骨架几何/交互 |
| 示例 | `examples/kit/layout` | 2 官方卡（基本结构/侧边布局）；facts 覆盖 header/footer/sider/trigger 几何与颜色、收起回调；`official_dom_*.json` + `officialcheck_*.json` 四主题各 10 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-28 修订（Grid 收口：固定列宽 + gutter 内距 + 断点修正）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/grid_widget.go` | 列宽改 `span/24×行宽` 固定宽（删尾部 spacer）；offset 等宽占位；gutter 改列内距 gutter/2（水平）/gutterV/2（垂直）；justify/align 由引擎 Flex 真生效 | 官方 Row/Col 模型 |
| kit | `ui/kit/grid_props.go` | `ResolveColSpan` 的 xs 改为上限断点（<576），sm..xxxl 维持 min-width | 官方 responsiveArray 语义 |
| 示例 | `examples/kit/grid` | 3 官方卡（基础栅格/区块间隔/对齐）；facts 覆盖栏数/span/列宽/gutter/断点表/justify；`official_dom_*.json` + `officialcheck_*.json` 四主题各 3 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Flex 收口：gap token 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/flex` | 4 官方卡（基本布局/对齐方式/设置间隙/自动换行）；facts 覆盖 gap token 三档、对齐/换行、wrap 每行块数；色块改吃 `ctx.Theme()`；`official_dom_*.json` + `officialcheck_*.json` 四主题各 4 行 | 四主题读数 0 红 0 unmatched（gap 8/16/24，compact 4/8/16 与官方一致） |

## 2026-11-29 修订（Space 收口：preset gap 官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/space` | 4 官方卡（基本用法/间距大小/垂直间距/分隔符）；facts 覆盖三档 gap token、垂直/分隔符/子项数；色块改吃 `ctx.Theme()`；`official_dom_*.json` + `officialcheck_*.json` 四主题各 2 行 | 四主题读数 0 红 0 unmatched（gap 8/4 与官方一致） |

## 2026-11-29 修订（Splitter 收口：拖拽条几何 + 面板内容）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/splitter_theme.go` | `SplitterResolved` 字段改为 LineColor/LineHover/HandleColor/PreviewColor（controlItemBgHover·controlItemBgActive·colorFill·colorPrimary）；BarSize 2 / TriggerSize 6 / DraggableSize 20 | 官方 style 读数 |
| kit | `ui/kit/splitter_render.go` | 面板透明 + AbsoluteBox 承载内容子盒；拖拽就地重排（不重建树）；分隔线 + 20px 手柄实绘；起始条锁定（2×容差）；lazy/destroyOnHidden 真消费；`BuildSplitter(ctx,p,children...)` | 官方拖拽条几何 |
| kit | `ui/kit/splitter_state.go` | `Splitter(props, children...)` 面板内容按序对应；multi-child body widget | 内容承载 |
| 示例 | `examples/kit/splitter` | 2 官方卡（基本用法 40/60 min20 max70 / 垂直方向 50/50）；facts 覆盖几何/占比/颜色 + 拖拽回调；`official_dom_*.json` + `officialcheck_*.json` 四主题各 4 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Affix 收口：固定几何 + 滚动跟随）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/window.go`（共享件） | +`AddScrollHandler(fn func(y float64)) func()` + `notifyScroll`（wheel 滚动与 ScrollToRect/ScrollToTop 后通知） | Affix 滚动跟随通道 |
| kit | `ui/kit/affix_props.go` | `AffixProps` +`Top`（页面锚点）/+`Width`（包裹宽）；固定判定改为元素锚点模型；+`AffixFixedTop/AffixFixedBottom` | 官方 fixed 语义 |
| kit | `ui/kit/affix_render.go` | `AffixInstance` 改为纯几何快照（Affixed/Size/ZIndex/FixedTop/FixedBottom），移除占位绘制 | 几何单点 |
| kit | `ui/kit/affix_state.go` | `Affix(props, children...)`：订阅窗口滚动重建；固定时内容按视口偏移摆放；`onChange` 仅在固定态变化时回调 | 滚动跟随 + 内容承载 |
| 示例 | `examples/kit/affix` | 2 官方卡（基本 / 固定状态改变的回调）；facts 覆盖固定态/几何/zIndex/回调；`official_dom_*.json` + `officialcheck_*.json` 四主题 3-4 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Anchor 收口：官方竖线/链接几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/anchor_theme.go` | `AnchorResolved` +LineWidth（lineWidthBold 2）/SecondaryPadBlock（paddingXXS/2）/TitleMarginBlock（fontSize/14×3）/LineColor（colorSplit）；BallSize=fontSizeLG/2 | 官方 style 读数 |
| kit | `ui/kit/anchor_props.go` | `AnchorActiveKey` 初始仅认受控 CurrentAnchor（官方初始无高亮） | 官方行为 |
| kit | `ui/kit/anchor_render.go` | 竖直 2px 分割线 + 链接起点 2+16、组标题下边距/嵌套内距进行高、水平底线 1px + 选中下划线 2px、affix 时 ink 仅 showInkInFixed 显示 | 官方几何 |
| 示例 | `examples/kit/anchor` | 2 官方卡（基本 / 横向 Anchor）；facts 覆盖行高/内距/线宽/颜色/链接数 + 点击回调布尔；`official_dom_*.json` + `officialcheck_*.json` 四主题各 6 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Breadcrumb 收口：条目/分隔符几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/breadcrumb_render.go` | 条目宽=文字宽（去额外内距）、分隔符左右 marginXS、行高=fontSize×lineHeight；`itemRender` 经 `itemText` 参与测量/绘制；`href`/`path` 参与可点击判定 | 官方几何与字段消费 |
| 示例 | `examples/kit/breadcrumb` | 2 官方卡（基本 / 分隔符）；facts 覆盖条目数/分隔符/行高/间距/三色 + 点击回调布尔；`official_dom_*.json` + `officialcheck_*.json` 四主题各 7 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Pagination 收口：页码项/prev-next 几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/pagination_render.go` | 页码项白底 + 选中主色描边、未选中不描边；prev/next 改 12px `left/right` anticon（disabled colorTextDisabled）；省略号无底无框 | 官方几何 |
| 示例 | `examples/kit/pagination` | 2 官方卡（基本 / 更多）；facts 覆盖页数/当前页/项尺寸/间距/圆角/颜色 + next 切页回调；`official_dom_*.json` + `officialcheck_*.json` 四主题各 9 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Steps 收口：图标/标题/描述带几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/steps_theme.go` | +TitleFontSize（fontSizeLG）/TitleLine（lineHeightLG×fontSizeLG）/ContentFont/ContentLine/RailWidth；WaitIconBg 改 `ColorFillQuaternary` | 官方 style 读数 |
| kit | `ui/kit/steps_render.go` | 水平模式标题 16/24 垂直居中、描述固定在图标下方并按状态着色、副标题 14/22 左距 8、图标去描边（勾/序号/等待三态）、rail 1px、item 宽按宿宽均分、容器高 = 图标+22 | 官方几何 |
| 示例 | `examples/kit/steps` | 2 官方卡（基本用法 / 步骤运行错误）；facts 覆盖图标/标题/描述/rail/高度 + 点击回调；`official_dom_*.json` + `officialcheck_*.json` 四主题各 10 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Tabs 收口：line 标签/ink/栏距几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tabs_theme.go` | +`NavGap`（horizontalMargin 下距 = margin 16/8） | 官方 style 读数 |
| kit | `ui/kit/tabs_render.go` | line 标签去水平内距、宽=文字宽；栏底 1px colorSplit + ink 2px；contentY = 栏高 + NavGap；内容面板无底色；bodyH 缺省取行高 | 官方几何 |
| 示例 | `examples/kit/tabs` | 2 官方卡（基本 / 卡片式页签）；facts 覆盖标签数/高/间距/字号/ink + 点标签切页；`official_dom_*.json` + `officialcheck_*.json` 四主题各 10 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Calendar 收口：头/周头/日期格几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/calendar_theme.go` | +`WeekRowH`（weekHeight + paddingXXS = 22/19.75） | 官方 th 行高 |
| kit | `ui/kit/calendar_widget.go` | 周头行高/字号/色；日期格左右内缩 4 + 顶边 2px（常态 colorSplit、今天/选中 primary）；值左对齐；他月值 disabled 色；选中底 primaryBg | 官方几何 |
| kit | `ui/kit/calendar_props.go` | `CalendarController.Geo()` +headerh/weekrowh/cellpad/borderw | facts |
| 示例 | `examples/kit/calendar` | 农历钩子→农历日历；新增几何 facts 用例与年面板选月切月真窗用例；`official_dom_*.json` + `officialcheck_*.json` 四主题各 12 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Table 收口：单元格几何 + 底色合成修正）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/table_theme.go` | `RowExtent` = 内距×2 + 行高 + lineWidth（55/37）；`tableSolid` 改为直接构造 Color 并按 8bit 取整（修正 RGBA 单位错导致的近黑表头） | 官方读数 |
| kit | `ui/kit/table_render.go` | 加载遮罩底色改用 Color 直接构造（同型单位错） | 修正 |
| kit | `ui/kit/typography_theme.go` | code/kbd ChipBg/ChipBorder/KbdBg 3 处 `theme.RGBA(150/255…)` 单位错修正为 Color | 跨线同型修正 |
| 示例 | `examples/kit/table` | facts +tb.geo.pad_block/pad_inline/row_h/font/header_bg/border；spec 新增 default/dark/compact 几何用例；`official_dom_*.json` + `officialcheck_*.json` 四主题各 10 行 | 四主题读数 0 红 0 unmatched |
| 测试 | `examples/kit/typography/testdata/spec_golden/*` | 颜色修正后四主题指纹重基线 | 自比 Δ=0 |

## 2026-11-29 修订（List 收口：条目/内距/边框几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/list_theme.go` | +`SplitLine`/`Radius`；内距按尺寸与 bordered 解析（12·0 / bordered 24 / sm 8·16 / lg 16·24）；条目高 = 内距×2 + 行高 + 分割线（+ 描述行）；header 44→47（含线） | 官方读数 |
| kit | `ui/kit/list_render.go` | 去条目/表头/页脚额外 8 缩进；header 字号 14；footer 高不含分割线；bordered 根边框圆角 8 | 官方几何 |
| 示例 | `examples/kit/list` | 2 官方卡（简单列表 / 基础列表）；facts 覆盖内距/行高/圆角/颜色；`official_dom_*.json` + `officialcheck_*.json` 四主题各 8 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Tree 收口：选中底/展开器几何）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_render.go` | 选中底从内容区起（不含 switcher/checkbox；blockNode 才铺满行）；展开器改官方 10px caret 矢量；单选重复点击不再取消选中 | 官方几何/行为 |
| 示例 | `examples/kit/tree` | facts +geo.row_h/row_full/indent/switcher/switcher_gap/checkbox/pad/radius/select_bg + 展开/点选计数；spec 新增 default/compact 几何与点选/折叠真窗用例；`official_dom_*.json` + `officialcheck_*.json` 四主题各 11 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Transfer 收口：栏高/内宽/头项内距/操作钮箭头）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/transfer_render.go` | 栏定高=ListH（body=ListH−头−2 边框，158·163）；内容宽=ListW−2（边框内缩，178）；头 padT 8·6/padL·R 12·8/padB 9·7 + 下拉箭头/计数/右对齐标题；项 padT 5·4/padL·R 12·8 + 勾选间距 marginXS；操作钮默认图标箭头 icon-only 24·21 + marginXXS 间距，整栏高居中 | 官方几何/行为 |
| kit | `ui/kit/transfer_props.go` | `DefaultTransferProps` 去 `Actions` 默认（官方未指定=图标箭头，非 ">" 文本） | 官方行为 |
| 示例 | `examples/kit/transfer` | `tr.large-data.mounted` 事实 9→7（体高对齐 158）；`official_dom_*.json` + `officialcheck_*.json` 四主题各 15 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Collapse 收口：头部 4 值内距/large 字号/容器结构/chevron）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/collapse_theme.go` | `CollapseResolved` 拆 HeaderPadT/R/B/L（medium 12·16·12·16、small 8·12·8·8、large 16·24·16·16）+ FontSize/LineHeight 随 size（large→fontSizeLG/lineHeightLG）+ IconGapStart(0·4·8)/IconGapEnd(marginSM) | 官方 prepareComponentToken verbatim |
| kit | `ui/kit/collapse_render.go` | 图标/标题位置用 resolve 内距；容器底 fillAlter 圆角 8 + 外边框 + 项底分隔线 + 内容白底+顶线；箭头改 `prim.PaintAntdIcon(right/down)` chevron | 官方几何/结构 |
| 示例 | `examples/kit/collapse` | benchmark 几何更新（头高 46/38/57.1、4 值内距）；`official_dom_*.json` + `officialcheck_*.json` 四主题各 10 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Carousel 收口：点间隔/点色/箭头 + officialcheck tag 过滤）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/carousel_theme.go` | DotColor=colorBgContainer@0.2 / DotActiveColor=colorBgContainer；ArrowBg 透明（此前 0.3 黑/纯白写死） | 官方 slick-dots/slick-arrow verbatim |
| kit | `ui/kit/carousel_render.go` | 点间隔 2×dotGap（marginInline 两侧）；箭头改 `prim.PaintAntdIcon(left/right)` 白 chevron | 官方几何/结构 |
| 工具 | `scripts/spectools/officialcheck.go` | `ocCheck` 增可选 `Tag`（按元素标签名精确隔离；空=不过滤，向后兼容） | 同 cls 跨标签复用隔离 |
| 示例 | `examples/kit/carousel` | `P-INK dark/dark-compact` min_ratio→0.0003；benchmark 注记；`official_dom_*.json`+`officialcheck_*.json` 四主题各 7 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Spin 收口：四点旋转符/colorPrimary/percent 环）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/spin_theme.go` | DotColor/DescColor=colorPrimary（此前 colorTextDescription）；+DescGap=paddingSM | 官方 .ant-spin-section color=colorPrimary |
| kit | `ui/kit/spin_render.go` | 圆弧环→四点旋转符 `paintDots`（item=(dotSize−2)/2、scale0.75、菱形四向）；percent `paintProgress` 环进度+百分比；描述 gap=paddingSM | 官方 spin 结构 verbatim |
| 示例 | `examples/kit/spin` | P-INK 四主题改 colorPrimary（#1677ff/#1668dc）；benchmark 注记；`official_dom_*.json`+`officialcheck_*.json` 四主题各 5 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Skeleton 收口：avatar 40/形状/末行规则/round 圆角/填宽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/skeleton_theme.go` | AvatarSize=controlHeightLG(40)；+AvatarSquare（hasTitle&&!hasParagraph）；末行 61% 规则（rows≥3 或 !avatar||!title）；round→borderRadius(6) | 官方 getAvatarBasicProps/Paragraph CSS verbatim |
| kit | `ui/kit/skeleton_render.go` | 骨架填满父宽（RenderBox.FillParent + paint 按 size.Width 百分比）；avatar 方/圆；title/para 间距官方 verbatim | .ant-skeleton width:100% |
| 示例 | `examples/kit/skeleton` | `skel#4.block_radius` 8→6；`skeleton_theme_test` round 期望 seed.Radius；benchmark 注记；`official_dom_*.json`+`officialcheck_*.json` 四主题各 4 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Watermark 收口：canvas 组件官方 truth=算法+默认值 golden）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 工具 | `scripts/browserbase/read_demo.mjs` | 采集 props 增 `backgroundSize`/`backgroundPosition`（加法，空值不影响既有） | 官方印块 size 可读 |
| kit 测试 | `ui/kit/watermark_test.go` | +`TestComputeWatermarkTile_OfficialImageDemo`（130×30 rotate-22 gap100 → 463×176 == 官方 image demo backgroundSize 463） | 图片印 font-无关 tile 官方对齐 |
| 示例 | `examples/kit/watermark` | `official_dom_*.json` 四主题（含 backgroundSize 读数）；our_rects_default | canvas 印无 DOM rect，truth=算法 golden + backgroundSize |

## 2026-11-29 修订（Progress 收口：线容器 line-height1 / 圈字号公式）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/progress_render.go` | 线容器高=max(bar,fontSize)（indicator line-height:1，14·12）+ 文本 `LineMult:1`；圆圈百分比字号=d×0.15+6（官方 Circle.tsx） | 官方 line-height/圈字 verbatim |
| 示例 | `examples/kit/progress` | benchmark 几何注记（线容器高/圈字号/圈 stroke）；`official_dom_*.json`+`officialcheck_*.json` 四主题各 9 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（Masonry 收口：basic 对齐官方配置 + 列布局 golden + 官方列宽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/masonry` | basic demo 3列/900 → 官方 4列·16gap·1136（列宽 272）；spec 事实 cols 4/height 422 | 对齐官方 basic demo |
| 示例 | `examples/kit/masonry/testdata` | `official_dom_*.json`+`officialcheck_*.json` 四主题各 2 行（容器 1136/列宽 272） | 四主题读数 0 红 0 unmatched |
| 引擎测试 | `ui/kit/masonry_test.go` | 列布局算法（colW 公式/最短列/断点列/显式列）golden（既有） | antd verbatim |

## 2026-11-29 修订（Form 收口：item/label/control 几何官方读数）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/form` | `official_dom_*.json`+`officialcheck_*.json` 四主题各 5 行（项高 32·28/项下距 24·16/标签 200×32·28/控制 400）；spec_golden 指纹重基线（共享 Input/theme 漂移） | 四主题读数 0 红 0 unmatched |
| kit | `ui/kit/form_theme.go`/`form_layout.go` | 几何 antd-verbatim（本已实现，本轮零改动）；spannedWidth=width*span/24 + LabelHeight | labelHeight=controlHeight/itemMargin=marginLG/cols 8·16 |

## 2026-11-29 修订（QRCode 收口：画布 border-box / 内距 paddingSM）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/qrcode_render.go` | `ComputeQRCodeLayout(edge, pad, bordered, iconW, iconH, hasIcon)` 增 pad 参数；content 按 border-box（edge−2·pad−2·border） | 官方 border-box 画布 134/142 |
| kit | `ui/kit/qrcode_theme.go` | +`QRCodePadSize(seed, bordered)` = bordered?paddingSM:0 | 官方内距 = paddingSM（12/8） |
| 示例 | `examples/kit/qr-code` | 示例 facts 调用补 pad；spec content 136→134/176→174、G-05 移除 theme 变项；`official_dom_*.json`+`officialcheck_*.json` 四主题各 7 行 | 四主题读数 0 红 0 unmatched |

## 2026-11-29 修订（ConfigProvider 收口：provider facts-golden 车道）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/config-provider` | `official_dom_*.json` 四主题（theme/size/locale demo 记录）；provider 无自身几何 → 官方读数按子组件归属 | 基础设施 facts+golden 车道 |
| kit | `ui/kit/config_provider.go`/`config_provider_test.go` | cascade 六项（theme/locale/size/direction/disabled/variant）+ 嵌套隔离单测（既有，本轮零改动） | scope 级联为真值 |

## 2026-11-29 修订（App 新建：AppShell 外壳 + useApp 控制器）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/app_props.go` | +`AppProps`（Child/Width/Height/MessageMax/NotificationPlacement/Controller/TrackID） | 官方 App 配置面（message/notification/component） |
| kit | `ui/kit/app_component.go` | +`App` 组件（名 `AppShell`，避运行时 App 冲突）/`AppInstance`/`AppController`（useApp 等价） | 外壳 + message/notification/modal 子树实例 |
| 示例 | `examples/kit/app` | 新建窗：2 官方 demo（basic/config）+ API 表 + 四主题双车道/fp | ⬜→🟩 |

## 2026-11-29 修订（Theme 新建：换肤基座窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/theme` | 新建窗：主题算法/自定义主色/Token 读数 3 demo + API 表 + 四主题双车道/fp | ⬜→🟩（基座 facts-golden 车道） |
| 说明 | `ui/theme` | Seed/default·dark·compact 算法/Tokens（既有，F0-1 golden）；本窗仅演示 + spec | 基座 API 已在 ui/theme |

## 2026-11-29 修订（Locale 新建：文案表基座窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/locale` | 新建窗：中文/English/注册自定义 3 demo + API 表 + 四主题双车道/fp + text 断言 | ⬜→🟩（基座 facts+text 车道） |
| 说明 | `ui/kit/locale.go` | LocaleText/RegisterLocale/LocaleTable + zh-CN/en-US 表（既有，F0-1 基座）；本窗仅演示 + spec | 基座 API 已在 ui/kit |

## 2026-12-06 修订（Message/Notification duration 时钟 + OverlayBand）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/notice_queue_props.go` | `NoticeQueueProps` +`OverlayBand string` | 多宿主窗口独立 overlay 计数带（默认按 message/notification，示例按 fixture 设置） |
| kit | `ui/kit/message_state.go` / `message_render.go` | `MessageHostInstance.HasTimed` + 宿主 ticker | duration 自动关闭真正推进 Core.Tick（此前仅静态渲染） |
| kit | `ui/kit/message_props.go` / `message_render.go` | `MessageProps` +`OnClick func()`；宿主 InteractiveRegion 命中 | 官方 onClick：点 toast 只回调不关闭；keyed toast 悬停 pauseOnHover |
| kit | `ui/kit/notification_props.go` / `notification_render.go` | `NotificationProps` +`OnClick func()`；宿主命中区（close/action/card） | 关闭按钮→ClickNotificationClose、操作按钮→ClickNotificationAction、卡片→ClickNotification；keyed 悬停冻结 |
| kit | `ui/kit/notification_state.go` / `notification_render.go` | `NotificationHostInstance.HasTimed/HasProgress/MarkProgressPaint` + 宿主 ticker | duration 自动关闭 + ShowProgress 进度条逐帧重绘 |
| kit | `ui/kit/message_render.go` / `notification_render.go` | `MessageHostInstance.Animating/advanceAnim`、`NotificationHostInstance.Animating/advanceAnim` | message-fade / notification-fade 进入离开相位（motionDurationMid；reduced-motion 瞬时） |
| 工具 | `uitest/audit/template.go` | +`overlay-countdown` 模板 | 浮层计数出现→等待→归零（自动关闭末端证据，duration 未接线必红） |

## 2026-12-06 修订（Empty SrcBuf 自定义图片）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/empty_props.go` / `empty_widget.go` | `EmptyProps` +`SrcBuf *render.ImageBuf` | 官方 image URL 的桌面等价（内存 ImageBuf/RenderImage，无网络/文件；覆盖内置矢量） |
| 示例 | `examples/kit/empty` | customize 卡改用程序生成渐变 SrcBuf + fact has_src | 禁图纪律下验证自定义图片末端（真窗审计+官方读数 3 项 0 红） |
| kit | `ui/kit/empty_props.go` / `empty_widget.go` | `EmptyStyles` +`ImageGrayscale/ImageHueRotate` | 官方 style-class `styles.image.filter` grayscale/hue-rotate 类型化（RenderColorFilter 矩阵） |

## 2026-12-06 修订（Result component token Styles 等价面）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/result_props.go` / `result_theme.go` | `ResultStyles` +`TitleFontSize/SubTitleFontSize/IconFontSize/ExtraMarginTop` | 官方 Result ComponentToken 四项（titleFontSize/subtitleFontSize/iconFontSize/extraMargin）的 Styles 等价映射 |
| 示例 | `examples/kit/result` | 新增「组件 Token」卡（30/16/48/8）+ facts | component-token demo 单件窗等价覆盖（DIFF-005 清零） |

## 2026-12-06 修订（Button×Empty/Result 组合验证窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/composition-empty-result` | 新建组合验证窗：Empty footer Button（customize）+ Result extra 双按钮（error）+ 3 行组合契约 | 组合窗独立类别；真窗点击各 1 次、按钮高 32、四主题双车道+fp+lint 0；Empty/Result DIFF-004 清零 |

## 2026-12-06 修订（Divider italic/margin + thenable/inline 去账）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/internal/prim/content.go` | `TextStyle` +`Italic bool`（Merge/NewLabel → RenderText.SetItalic） | 共享文字层斜体透传；Divider styles.content.italic 消费 |
| kit | `ui/kit/divider_props.go` / `divider_theme.go` / `divider_render.go` | `DividerStyleOverride` +`Margin *float64`；标题 `Italic` 入 render | 官方 token margin 与 styles.content.fontStyle italic 等价映射（DIFF-013/014 清零） |
| 台账 | message/notification/flex spec | 删 thenable(DIFF-002)/inline(DIFF-002) | Handle.Done/Then/Destroy 已实现；官方 Flex 无 inline prop（去假账，无 API 变更） |

## 2026-12-06 修订（wave 波纹能力回填）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/wave_paint.go` | +`wavePaint` 共享绘制器 | antd Wave box-shadow 0→6px/opacity .2→0/2s；Button/Checkbox/Radio/Switch 复用 |
| kit | `ui/kit/button_props.go` | `ButtonProps` +`Wave *bool` | 官方全局 wave 配置的桌面类型化开关（nil=默认开） |
| 组件 | button/checkbox/radio/switch | wave 接入（OnTap 后启动 + state ticker） | DIFF-001 清零；单测 `TestButtonWaveStartsAndSettles`/`TestCheckboxRadioSwitchWave` |

## 2026-12-07 修订（弹层 zoom 动效：Tooltip/Popover/Popconfirm）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_motion.go` | +`popupZoomContent` 包装 | opacity 0→1 + 中心 scale 0.8→1（motionDurationFast，reduced 吸附） |
| 组件 | tooltip/popover/popconfirm | 实例 motion/closing/animating + 动效 ticker | 出入场 zoom-big-fast；离场期间保留气泡待淡出后注销；DIFF-004 清零 |

## 2026-12-07 修订（Modal/Drawer 出入场动效）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 组件 | `ui/kit/modal_render.go` / `modal_state.go` | motion/closing/animating + ticker；mask fade + panel zoom | 官方 Modal 缩放淡入等价（0.2→1，motionDurationMid） |
| 组件 | `ui/kit/drawer_render.go` / `drawer_state.go` | motion/closing/animating + ticker；mask fade + panel 侧滑 | 官方 Drawer 四向滑入滑出；离场保持 Visible 到结束 |

## 2026-12-07 修订（PopupHost slide-up 动效）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popup_host.go` / `popup_motion.go` | `PopupEntry` +`Motion`；PopupHost enter/leave 相位 + ghost + ticker；`popupFadeWidget` | 官方下拉 slide-up（opacity+8px 上滑，motionDurationMid）；离场 ghost 保留但不再登记 TrackedRect |
| 组件 | dropdown/menu/select/cascader/tree-select/auto-complete/mentions | PopupEntry 设 `Motion:"slide-up"` | Dropdown/Menu/Select/Cascader/TreeSelect 动效差异清零；Date/Time 因锚点时序未启用 |

## 2026-12-07 修订（Checkbox 键盘/autoFocus）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/checkbox_props.go` | `CheckboxProps` +`AutoFocus bool` | 官方 autoFocus；Tab 入组、Space 切换、focus ring（lineWidthFocus+colorPrimaryBorder） |

## 2026-12-07 修订（Select loading/选中图标 + 虚拟滚动去账）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/select_props.go` / `select_render.go` | `SelectProps` +`Loading/LoadingIcon/MenuItemSelectedIcon` | 后缀 loading 图标、下拉选中行图标；虚拟滚动开关语义原已实现（去 DIFF-002 假账） |
| 台账 | `examples/kit/auto-complete/spec.json` | 删 DIFF-001/002（浮层定位/虚拟滚动均已在源码实现） | 去假账，无代码改动 |

## 2026-12-07 修订（Tree/TreeSelect 虚拟滚动与异步加载）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_props.go` / `tree_render.go` | `TreeProps` +`Height/Virtual·VirtualSet/LoadData/LoadedKeys·LoadedKeysSet/OnLoad`；`TreeNode.IsLeaf` | 视口虚拟滚动（VirtualRange）+ loadData 异步展开/加载态 |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` | +`Virtual/VirtualSet/OnPopupScroll/LoadedKeys·Set/OnLoad`；scrollY 虚拟列表 | 下拉虚拟滚动 + 受控 loadedKeys/滚动回调；maxCount 聚合保留差异 |

## 2026-12-07 修订（Tree fieldNames/titleRender/switcherLoadingIcon）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_props.go` / `tree_render.go` | `TreeProps` +`TreeDataRaw/FieldNames/TreeFieldNames`、`TitleRender func(TreeNode)string`、`SwitcherLoadingIcon string` | fieldNames raw map 归一化、titleRender 文本等价、异步加载图标名；DIFF-002 仅剩交互回调/字段扩展 |
| kit | `ui/kit/tree_props.go` / `tree_render.go` | `TreeProps` +`FilterTreeNode func(TreeNode) bool`/`ExpandAction string`/`OnDoubleClick`/`OnRightClick func(TreeNode)`/`OnScroll func(float64)` | 过滤节点高亮（colorPrimary + fontWeightStrong；disabled 不染）+ click/doubleClick 展开动作 + 双击/右键回调 + 滚动回调；`treeHasSwitcher` 单点供 Tree/TreeSelect 共用，无第二套 |
| kit | `ui/kit/tree_props.go` / `tree_render.go` / `tree_state.go` | `TreeProps` +`Motion *bool`；`TreeInstance` 展开/收起过渡（enter/leave 相位 + ghost 行 + `advanceMotion`）；`treeState` motion ticker | 官方 CSSMotion collapse：height+opacity、motionDurationMid、appear=false；`motion=false`/reduced-motion 瞬现；复用 `segEaseInOut` 官方缓动，无第二套状态机 |

## 2026-12-07 修订（Tabs animated / Rate onHoverChange）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tabs_props.go` / `tabs_render.go` / `tabs_state.go` | `TabsProps` +`Animated *TabsAnimated`；`TabsAnimated`（Disabled/InkBar·InkBarSet/TabPane）；`TabsInkAnimated`/`TabsPaneAnimated` | 官方 `animated` 默认 `{inkBar:true,tabPane:false}`；inkBar left/width motionDurationSlow 滑动 + tabPane opacity 交叉（显式开）；reduced-motion 瞬切 |
| kit | `ui/kit/rate_props.go` / `rate_render.go` / `rate_state.go` | `RateProps` +`OnHoverChange func(value float64)` | 官方 onHoverChange：hover 预览值回调（离开=0）；配合 hover 星预览 + 1.1 scale |

## 2026-12-07 修订（Alert AfterClose / 高度过渡节点）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/alert_props.go` / `alert_widget.go` | `AlertProps` +`AfterClose func()`；state smooth-closed（height/opacity 相位 + ticker） | 官方 closable.afterClose：关闭动画结束后回调；reduced-motion 即时收尾 |
| rendering | `ui/rendering/height_transition.go` | +`RenderHeightTransition`（Progress/OffsetTop）、`NewHeightTransition` | 自然布局子内容 + 按 Progress 报高并裁剪；`structuralNode()`，子内容边界为缓存单元 |

## 2026-12-07 修订（Progress 渐变/active 动效）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/progress_props.go` / `progress_gradient.go` | `ProgressProps` +`StrokeGradient *ProgressGradient`；`ProgressGradient`（From/To/Direction/Stops） | 官方 strokeColor object 双形式（from/to/direction 与百分比多停靠点）；line 沿进度方向线性、circle/dashboard 水平线性（SVG x1=100%→x2=0%） |
| kit | `ui/kit/progress_render.go` / `progress_state.go` | `ProgressInstance` active 扫光相位（2.4s/motionEaseOutQuint）+ percent 轨道过渡（0.3s/EaseInOutCirc）+ `progressState` ticker | 官方 status=active track:after keyframes（仅 line）+ track transition；环弧角度单位修正（StrokeArc 弧度） |
| kit | `ui/kit/progress_theme.go` | `ProgressResolved` +`BgContainer` | active 扫光色 = colorBgContainer |

## 2026-12-08 修订（Carousel autoplay dotDuration）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/carousel_props.go` / `carousel_render.go` | `CarouselProps` +`DotDuration bool` | 官方 `autoplay={{dotDuration:true}}`：激活指示点 width 0→dotActiveWidth/ease-out/autoplaySpeed 进度填充；reduced-motion 冻结 |

## 2026-12-08 修订（Form hasFeedback / feedbackIcons）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/form_props.go` / `form_state.go` / `form_feedback.go` | `FormProps` +`FeedbackIcons *FormFeedbackIcons`；`FormItemProps` +`HasFeedback bool`/`FeedbackIcons *FormFeedbackIcons`；`FormFeedbackIcons`（Success/Error/Warning/Validating 图标名） | 官方 hasFeedback 四态图标 + zoomIn 入场（motionDurationMid/EaseOutBack）+ validating 1s 转圈；全局/Item 级图标名覆盖 |

## 2026-12-08 修订（Image 渐进加载水彩墨水占位）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/image_props.go` / `image_progress.go` / `image_widget.go` | `ImageProps` +`PlaceholderProgress *ImageProgressConfig`；`ImageProgressConfig`（Percent/PercentSet/Text） | 官方 placeholder={{progress:true|{percent,render}}}：5 墨团 inkFlow1/2/3（3s 基频、负延迟错相、blur 40px）+ 6px 渐变进度轨流光；reduced-motion 冻结 |

## 2026-12-08 修订（A6 Popup pointAtCenter）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tooltip_props.go` / `popover_props.go` / `popconfirm_props.go` | `TooltipProps`/`PopoverProps` +`ArrowPointAtCenter bool`；`PopconfirmProps` +`Arrow bool`/`ArrowSet bool`/`ArrowPointAtCenter bool` | 官方 arrow 的显示开关与 `{pointAtCenter:true}`：角位箭头指向锚点中心；默认保持固定 12/8 内缩 |
| kit | `ui/kit/popup_chrome.go` | +`PopupArrowBoxPoint(...)`，`PopupArrowBox` 改为其默认 false 包装 | 共享箭头盒定位单点，Tooltip/Popover/Popconfirm 统一消费 |

## 2026-12-08 修订（A1 component-token 共享覆盖框架）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme/component_tokens.go` / `tokens.go` | `Tokens` +`Components *ComponentTokenSet`；`ComponentTokenSet`；`Tokens.WithComponentTokens`/`LookupComponentToken`；`ComponentTokenNumber/Color/String` | 官方 `theme.components` 的共享覆盖框架：map[组件名]map[token名]字符串值，数字/颜色/字符串 helper 解析并回退官方默认 |
| kit | `ui/kit/config_provider_props.go` / `config_provider.go` | `ConfigProviderProps` +`Components map[string]map[string]string` | provider 子树叶合并组件级 token 覆盖，不突变父 Tokens |
| kit | `ui/kit/button_theme.go` | `ResolveButton` 消费 Button 组件 token（contentFontSize/SM/LG、paddingInline/SM/LG、fontWeight、iconGap、onlyIconSize/SM/LG、default/primary/danger/solid/text/ghost 色组） | 首批 pilot；默认值与官方 prepareComponentToken 对齐（paddingInlineLG 修正为 paddingContentHorizontal-lineWidth） |

## 2026-12-08 修订（A2 ConfigProvider Virtual 级联首批）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/internal/scope/ctx.go` | `Ctx` +`Virtual bool`（默认 true）、`WithVirtual` | ConfigProvider virtual 全局开关进 scope 继承链 |
| kit | `ui/kit/config_provider_props.go` / `config_provider.go` | `ConfigProviderProps` +`Virtual *bool` | provider 设置 virtual 默认；nil=不改 |
| kit | `ui/kit/select_render.go` / `tree_render.go` / `tree_select_render.go` | 组件虚拟滚动默认继承 `ctx.Virtual`；显式 `VirtualSet` 仍优先 | Select/Tree/TreeSelect 首批消费；其余组件分批接入 |

## 2026-12-08 修订（A2 PopupMatchWidth/PopupOverflow + Form scope 级联）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/scope.go` | +`ScopePopupMatchWidth(ctx, def)`、`ScopePopupOverflowScroll(ctx)` | ConfigProvider popup 字段的共享解析 helper |
| kit | `ui/kit/popup_host.go` | `PopupEntry` +`Overflow ScopeOverflowMode`；PopupHost Resolve 按 scroll 关闭 flip/shift | popupOverflow=scroll 语义共享消费 |
| kit | `ui/kit/auto_complete_render.go` / `select_render.go` | `popupWidth()` 支持 `popupMatchWidth=false` 内容宽；PopupEntry 带 Overflow | Select/AutoComplete 首批；其余下拉组件按同 helper 接入 |
| kit | `ui/kit/form_state.go` / `form_rules.go` | `formPropsFromScope`（size/variant/disabled）；`DefaultFormValidateMessagesEn`；locale=en 切英文校验文案 | Form 级联首批；Form 显式 props 优先 |

## 2026-12-08 修订（A3 统一 locale 语言包）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/locale.go` / `locale_data.go` / `locale_data.json` | 内置 72 个官方 antd 语言包（go:embed，扁平 dotted key，en-US 203 键）；+`BuiltinLocaleLanguages()` 返回内置 72 tag；+`LocaleLanguages()` 返回已注册 tag（含自定义） | 生成来源 `antd/es/locale/*.js`（6.5.1）；zh/en 的 kit 专属键覆盖在官方表之上，不丢其余官方键；`LocaleText` 查询语义不变（本语言→zh-CN→key） |
| kit | `ui/kit/form_rules.go` / `form_state.go` | +`FormValidateMessagesForLocale(lang)`；`DefaultFormValidateMessages`/`En` 改为语言包读取；Form 校验文案按 `ctx.Locale` 取 `Form.defaultValidateMessages.*` 全表 | `${label}` 映射 `${name}`；缺失键回退 zh-CN 官方文案；覆盖 required/enum/whitespace/types/string/number/array/pattern |
| kit | `ui/kit/date_engine_theme.go` / `color_picker_props.go` | `ResolveDateEngineLocale`/`ResolveColorPickerLocale` 改读统一语言包（DatePicker.lang/TimePicker/ColorPicker） | 日期占位/今天/确定/清除/时间占位随语言；周/月名数组仅当语言包自带时覆盖，否则保留内建 zh/en 表；ColorPicker Presets 为 kit 专属键 |

## 2026-12-08 修订（A4 响应式断点共享面）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/responsive.go` | `Breakpoint` 常量（xxxl..xs）；`ScreenMap`/`ScreenSizeMap`；`ResponsiveArray`/`BreakpointMin`/`BreakpointMax`/`BreakpointValid`；`ScreensOf(width)`/`BreakpointOf(width)`/`BreakpointBelow(width,bp)`；`MatchScreen`/`MatchScreenInt` | 官方 `_util/responsiveObserver` 的桌面等价：宽度→断点图，最大命中优先；`xs` 为上限断点（<576） |
| kit | `ui/kit/window.go` | +`Window.ScreenWidth()`/`Window.Screens()`/`Window.Breakpoint()`；resize 跨断点单次重建（非逐像素，ScreenWidth 优先最后 resize 宽） | 替代 matchMedia 订阅：断点跨越时重建读断点的组件，同断点内只重排 |
| kit | `ui/kit/avatar_props.go` / `avatar_theme.go` | `AvatarProps` +`SizeMap ScreenSizeMap`/`Screens ScreenMap` | 官方 `size={xs:24,...}`：命中尺寸 → 容器/图标=size/2/文字=size/2；显式 SizeNum 优先 |
| kit | `ui/kit/descriptions_props.go` / `descriptions_widget.go` | `DescriptionsProps` +`ColumnMap map[string]int`/`Screens`；+`DescriptionsColumn(p)`/`DescriptionsDefaultColumnMap` | 官方 `column: Record<Breakpoint>`：显式 Column → 用户 map → 官方默认 map（xxxl4/xxl3/xl3/lg3/md3/sm2/xs1） |
| kit | `ui/kit/pagination_props.go` | `PaginationProps` +`Responsive bool`/`Screens`/`SizeSet`；+`PaginationSize(p)` | 官方 responsive：未显式尺寸且 xs→small（item 24） |
| kit | `ui/kit/layout_props.go` / `layout_widget.go` | `SiderProps` +`Screens ScreenMap`；+`SiderBreakpointCollapsed(p)`/`SiderInstance.Width()`；`OnBreakpoint(broken)` 在断点结果变化时派发 | 官方 `breakpoint` 的 max-width 自动收拢；用户 trigger 开关不被逐帧覆盖（断点结果变化才重施/回调） |

## 2026-12-08 修订（A5 Sortable 拖拽内核）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| behavior | `ui/kit/internal/behavior/sortable.go` | `Sortable`（From/To/Active）；`Start/Update/UpdateBy/End/Cancel`；`SortableMove[T](items,from,to)` | 共享拖拽索引内核：from→to 跟踪、按 item 单位换算、clamp 到 [0,count)、End 一次提交；数据重排泛型 helper 返回新切片不改源 |
| kit | `ui/kit/upload_kit_widget.go` | Upload 文本列表拖拽改走 `behavior.Sortable`（rowAt→Start/Update，End→ReorderFiles+OnReorder） | 移除私有 dragFrom/dragRow/dragging 三字段 |
| kit | `ui/kit/table_state.go` / `table_render.go` | Table 行拖拽（OnDragDelta→Start+UpdateBy(rowExtent)）与列拖拽（dragColumnTo→Start+Update，dropColumn→End）走共享内核 | 行/列两套索引计算收敛，删除私有 dragRow 状态 |
| kit | `ui/kit/tree_render.go` | Tree 拖拽行索引经共享内核跟踪（Start/Update，End/Cancel 收尾） | 节点 key/dropPos 语义保留在组件层 |

## 2026-12-08 修订（A7 ImagePreviewOverlay 共享壳）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/image_preview_overlay.go` | +`ImagePreviewOverlayProps`/`ImagePreviewOverlay(props)` 共享无状态预览壳（mask + 居中缩放/旋转图 + 工具栏 + PreviewGroup 左右切换/计数） | 状态（open/current/scale/rotate/tx/ty）留在调用方；壳只渲染快照并上报 Close/Zoom/Rotate/Step/Drag 动词 |
| kit | `ui/kit/image_widget.go` | Image 预览改为委托共享壳，删除内联 mask/图片/工具栏/组导航与私有 toolBtn | 行为/几何不变；Upload 因禁图纪律无位图通道，仅保留 OnPreview 回调，壳可复用 |

## 2026-12-08 修订（W3 Button：Group/loading delay/linear-gradient）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/button_props.go` / `button_group.go` | +`ButtonGroupProps{Size,Children}` / `ButtonGroup(props)`；`ButtonProps` +`LoadingDelayMS int`；`ButtonStyles` +`Gradient *ButtonGradient`；+`ButtonGradient{From,To}` | 官方 Button.Group（已废弃到 Space.Compact）：SpaceCompact 拼边 + ConfigProvider 级联 large/small；loading.delay 毫秒定时；linear-gradient demo 的 typed 135deg 渐变面 |
| kit | `ui/kit/button_state.go` / `button_render.go` | loading delay 定时器（Window.Post 回 UI 线程，Loading=false 复位/Dispose 停表）；rest 态渐变填充（hover/pressed/disabled 回退实色面） | 行为面：延迟到点才出 spinner；渐变只在非 hover/pressed/disabled 显示（对齐官方 ::before opacity） |

## 2026-12-08 修订（W3 Table：分页多位置）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/table_props.go` / `table_render.go` | `TablePagination` +`Position []string`；常量 `TablePaginationTopLeft/TopCenter/TopRight/BottomLeft/BottomCenter/BottomRight/TopStart/TopEnd/BottomStart/BottomEnd/None`；`tablePaginationPlacements`/`tablePaginationJustify`/`tablePaginationWidget` | 官方 pagination.position/placement 多位置（position Left/Right 与 placement Start/End 同义）：最多一上一下，none 隐藏，非法回退 bottomRight；对齐 left/center/right 经 Flex.Justify；空=bottomRight |

## 2026-12-08 修订（W3 Radio：纵向/block + 相邻边框折叠）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/radio_props.go` / `radio_state.go` | `RadioGroupProps` +`Orientation string`/`Vertical bool`/`Block bool`/`Width float64`；+`RadioGroupVertical(p)`（导出）；`radioGroupSpacing` | orientation=vertical（vertical 为 deprecated 别名，显式 horizontal 优先）；Block 时块级行按 Width 铺满；Radio.Button 相邻间距 -1px 折叠双边缝（官方 marginInlineStart:-1） |

## 2026-12-08 修订（W3 Descriptions：span filled/响应式 + item labelStyle）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/descriptions_props.go` / `descriptions_theme.go` / `descriptions_widget.go` | `DescriptionsItem` +`SpanFilled bool`/`SpanMap map[string]int`/`LabelStyle *DescriptionsItemLabelStyle`；+`DescriptionsItemLabelStyle{Color,Bg}`；`descriptionsItemSpan`/`descriptionsRowSpans`；`splitDescriptionsRows(items,column,screens)` | 官方 span='filled'（填满当前行并换行）与 span 断点对象（MatchScreenInt）；行内 span clamp/末项补满按官方 useRow；item.labelStyle 类型化单项字色/底色覆盖 |

## 2026-12-08 修订（W3 Statistic：countup 启动路径）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/statistic_widget.go` | +`statisticTimerNeedsTicker(p,finished)`；Build 对 countdown/countup 统一启动 ticker（RunningSet=false 冻结、countdown finished 停止），headless 无窗口时安全跳过 | 修复 countup 只有 Tick 语义、Build 启动条件只认 countdown 的缺口；Timer 实时推进两类型均可用 |

## 2026-12-08 修订（W3 Table：筛选/排序进阶）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/table_props.go` / `table_render.go` | `TableColumn` +`FilterMode`/`FilterSearch`/`FilterSearchFunc`/`FilterOnClose`/`ShowSorterTooltip`/`SorterTooltipTarget`；`TableFilter` +`Children`；`TableProps` +`ShowSorterTooltip`/`SorterTooltipTarget`；+`tableFilterMode`/`tableFilterOnClose`/`tableSorterTooltip`/`tableSorterTooltipText` | 组件默认筛选面板：filterMode menu/tree（tree 组+叶子勾选、搜索过滤）、filterSearch search box（自定义 SearchFunc）、filterOnClose 关闭时提交；表头 sorter tooltip（locale triggerAsc/triggerDesc/cancelSort；列覆盖 table；默认 true） |
| 说明 | — | filterDropdownProps | Coverable DropdownProps 全覆盖仍挂 DIFF-008；full-header tooltip 触发面落 sorter icon（桌面 hover 区无 pointer-events:none） |

## 2026-12-08 修订（W3 Calendar：键盘/焦点导航）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/calendar_widget.go` / `calendar_props.go` / `calendar_theme.go` | 日历根注册 `focus.FocusNode`（单节点 roving focus，Tab 可达）；`calendarKeyNavigate` 纯函数；`CalendarCellInfo` +`Focused bool`；`CalendarResolved` +`FocusWidth/FocusColor`（scope.ResolveFocusRing）；`CalendarController.FocusedDay()` | Month 面板：←/→ 日、↑/↓ 周、PageUp/PageDown 月、Enter/Space 选中；Year 面板：←/→ 月、↑/↓ 3 月、PageUp/PageDown 年、Enter 选中；焦点跨月/年时更新 panel；焦点格画 focus ring；点击日期格请求焦点 |

## 2026-12-08 修订（W3 Timeline：horizontal/titleSpan/per-item placement）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/timeline_props.go` / `timeline_widget.go` | `TimelineProps` +`Orientation`/`TitleSpan`/`TitleSpanPercent`/`Width`；`TimelineItem` +`Title`/`Placement`/`Position`；+`TimelineItemPlacement`/`timelineTitleSpan`/`buildTimelineHorizontal` | Orientation horizontal 独立横向轨道布局（同侧 start/end、alternate 上下交错，rail 分段首尾半格+dot 居中）；titleSpan 按官方仅作用垂直（dot 中心距 px / 百分比×宿主宽）；per-item placement/position 覆盖 mode/奇偶，legacy position left/right 归一 start/end |

## 2026-12-08 修订（W3 Form：scrollToFirstError + Form.List 拖拽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/form_props.go` / `form_model.go` / `form_state.go` / `window.go` | `FormProps` +`ScrollToFirstError bool`；`FormInstance.ScrollToField(name) bool`/`ScrollCount()`；`formScrollTicker`（一帧等待 layout 后 `formFieldAnchor`+`Window.ScrollToTracked`，最多 4 帧）；`FormItem` 自动 `TrackedRect` 字段锚；`Window.ScrollToTracked(id,margin)`；`FormListProps` +`DragSorting`/`DragRowHeight`；`FormListField` +`DragHandle func() Widget` | 提交失败滚动到首错（field anchor ID = root TrackID#fieldPath）；Form.List 行拖拽手柄复用 A5 `behavior.Sortable`（Start/UpdateBy/End→listMove），锚点 `TrackID#drag-<index>` |

## 2026-12-08 修订（W3 Form：fields 受控 / preserve 精细）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/form_props.go` / `form_model.go` / `form_state.go` | +`FormFieldData`（Name/Value/ValueSet/Touched/Validating/Errors/Warnings）；`FormProps` +`Fields []FormFieldData`/`FieldsSet bool`；`FormItemProps` +`Preserve *bool`；`FormInstance` +`SetFields`/`GetFieldsValuePreserve`；`OnFieldsChange` 改 `func(changed, all []FormFieldData)`；`formFieldsSignature` 仅 props 变化时应用受控 store；`GetFieldsValue` 只含注册字段 | fields 受控 store（redux 等价）：store value/touched/errors 入表单，校验/变更平铺 FieldData 回传；preserve item override Form（false 删除、true 保留）；getFieldsValue(true) 等价面含未注册保留值 |

## 2026-12-08 修订（W4 Alert：custom title/icon + 对齐 styles）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/alert_props.go` / `alert_widget.go` | `AlertProps` +`TitleWidget Widget`/`IconWidget Widget`/`SuccessIcon`/`InfoIcon`/`WarningIcon`/`ErrorIcon`/`CloseIcon Widget`；`AlertStyles` +`RootAlign`/`IconMarginTop`/`ActionMarginTop`/`CloseMarginTop`；root flex 对齐可配 | TitleWidget 覆盖 Title（rich message）；IconWidget 覆盖 Icon 且 ShowIcon=false 也渲染（官方 custom-icon）；per-type icon 槽；CloseIcon 非 nil 即可关闭；custom-title-alignment 的 root/icon/action/close 对齐用 typed styles |

## 2026-12-08 修订（W4 Checkbox：children 组合 + Group Grid span）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/checkbox_props.go` / `checkbox_state.go` | `CheckboxProps` +`Children Widget`（rich children，点击子区域 toggle）；`CheckboxOption` +`LabelWidget Widget`；`CheckboxGroupProps` +`Children []CheckboxGroupChild`/`Width float64`；+`CheckboxGroupChild{Span,Value,Build(checked,onChange)}` | 官方 children ReactNode 槽：Checkbox 子区组合 + Group option LabelWidget；Group typed children 按 24 栅格 span 布局（Build 注入组 checked/onChange），锚 `TrackIDchild<i>` |

## 2026-12-08 修订（W4 Collapse：custom expandIcon/extra）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/collapse_props.go` / `collapse_state.go` / `collapse_render.go` | `CollapseProps` +`ExpandIcon func(active bool) Widget`；`CollapseItem` +`ExtraWidget Widget` | custom expand icon 以状态层 overlay 叠在自绘 header 上（hitTransparent，不吞点击），active 驱动图标；默认箭头停绘；ExtraWidget 右对齐 overlay；锚 `TrackID#icon-<key>`/`#extra-<key>` |

## 2026-12-08 修订（W4 List：renderItem/pagination/虚拟/响应式）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/list_props.go` / `list_render.go` / `list_state.go` | `ListProps` +`RenderItem func(item,index) Widget`/`RowKey`/`Pagination *ListPagination`/`Virtual`/`Height`/`GridColumnMap`/`Screens`/`XS..XXXL`/`Controller`；+`ListPagination{Current,PageSize,ShowTotal,ShowSizeChanger,Position,Align,OnChange}`；+`ListController`；`ListInstance.ItemRect/ScrollOffset`；`ListGridColumn` | renderItem Widget overlay（行锚 TrackID#item<key>）；分页组合复用 Pagination（position top/bottom、align）；Virtual 自绘窗口（ScrollY+VirtualRange 只画可见行，wheel 滚动）；响应式列显式字段/Map 经 MatchScreenInt |

## 2026-12-08 修订（W4 Steps：iconRender）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/steps_props.go` / `steps_render.go` / `steps_state.go` | `StepsProps` +`IconRender func(item StepsItem,index int,status StepsStatus) Widget`；`StepsInstance.IconRect(index)` | iconRender Widget 以 HitTransparent overlay 覆盖内置步骤图标（状态注入），默认 paintIcon 停绘；锚 `TrackID#icustom<i>`；步骤点击保留 |

## 2026-12-08 修订（W4 Menu：item Label/Extra Widget 槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/menu_props.go` / `menu_render.go` / `menu_state.go` | `MenuItem` +`LabelWidget Widget`/`ExtraWidget Widget` | label 槽覆盖文本绘制（hitTransparent 保留菜单选择），extra 槽右对齐 overlay；锚 `TrackID#label-<key>`/`#extra-<key>`；子菜单/分组递归检测 |

## 2026-12-09 修订（W4 Drawer：多级 push + resizable）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/drawer_props.go` / `drawer_render.go` / `drawer_theme.go` | `DrawerProps` +`Resizable bool`/`MaxSize float64`/`OnResizeStart func()`/`OnResize func(size float64)`/`OnResizeEnd func()`；+`Push bool`/`PushDistance float64`；+`DrawerPushDistance(p)`；`DrawerLayout` +`Dragger rendering.Rect`；`DrawerInstance.Size()`；`DrawerChrome` +`DraggerSize`/`Primary`；实例 live size + `layoutProps`/`relayout` + 拖拽手柄悬停/拖动绘制 | resizable 内缘 4px 手柄（right/left/top/bottom），拖动实时改宽/高+maxSize 钳制；push 父面板按官方 wrapper translate 内移（默认 180）；多级两级独立开合/命中 |
| kit | `ui/kit/internal/behavior/interactive_region.go` | `InteractiveRegion.OnDragStart(x,y)`（Down 区域局部点，手柄起始判定） | 拖拽起始回调，不影响既有 OnDragMove/OnDragEnd 通道 |

## 2026-12-09 修订（W4 Input：OTP 函数分隔符 + 裁剪）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/input_props.go` / `input_family.go` | `InputOTPProps` +`SeparatorWidget Widget`/`SeparatorRender func(index int) Widget`；OTP state live `cells` + `otpPatchCells`/`otpCells`/`otpSeparator`/`otpLength`；`InputOTP` 分隔符每格间渲染、函数按 index 调用 | 官方 OTP `separator` ReactNode/function 的 Go 等价（function 优先）；多字符粘贴按格铺开、按 rune 裁到 length，初始 value/defaultValue 同样裁剪；`OnInput` 稀疏数组、满格变化才 `OnChange` |
| 示例 | `examples/kit/input/main.go` / `spec.json` | OTP 卡新增 p7 函数分隔符（tracked `otp#7-sep#i`）与 p8 超长初始值裁剪；spec `IN-otp4` | 函数分隔符 3 个索引（length=4）；裁剪演示 `EXCEED-RANGE`→`EXCEED` |

## 2026-12-09 修订（W4 InputNumber：bordered/classNames + formatter info）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/input_number_props.go` / `input_number_theme.go` / `input_number_render.go` | `InputNumberProps` +`Bordered bool`/`BorderedSet bool`；+`InputNumberFormatterInfo{UserTyping,Input}`；`Formatter` 改 `func(float64, InputNumberFormatterInfo) string`；+`FormatInputNumberInfo`；实例 `typing/inputText` 传入 formatter | 官方 bordered 弃用别名（false→borderless，显式 variant 优先）；formatter info 覆盖展示/失焦/步进路径；classNames 保持 C11 |

## 2026-12-09 修订（W4 Layout：自定义 trigger + 零宽 trigger）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/layout_props.go` / `layout_theme.go` / `layout_widget.go` | `SiderProps` +`TriggerWidget Widget`/`ZeroWidthTriggerStyle *SiderZeroWidthTriggerStyle`；+`SiderZeroWidthTriggerStyle{Top,Width,Height,Background,Color,Radius}`；`LayoutResolved` +`ZeroTriggerWidth/Height/Radius`；`SiderInstance.TriggerRect/ZeroWidth`；`state` 持有 custom trigger element tree；零宽 trigger TrackNode | `collapsedWidth==0` 零宽浮动 trigger（40×40/top header/贴边/点击切换）；custom Widget trigger 在底部/零宽浮层渲染；断点 below 仍显示 |

## 2026-12-09 修订（W4 Masonry：自动高度测量 + Fresh 重测）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/masonry_props.go` / `masonry_widget.go` | `MasonryItem.Height`/`MasonryChild.Height` 文档改为 0=自动测高；`MasonryState.measured` 缓存；`measureItem` 独立 element tree 测自然高；`Fresh` 每次 Build 重测 | 自动高度测量 + Fresh 重排；显式 Height 优先；无新引擎节点 |

## 2026-12-09 修订（W4 Mentions：autoSize + prefix 数组）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_props.go` / `mentions_render.go` | `MentionsProps` +`AutoSize bool`/`MinRows int`/`MaxRows int`/`Prefixes []string`；+`MentionsPrefixes`；`MentionsInstance.Height/autoRows`；mentionQuery 返回实际前缀 | autoSize 按文本行数/换行测量并 min/max 钳制；prefix string[] 驱动触发/过滤/OnSearch/OnSelect |

## 2026-12-09 修订（W4 Pagination：itemRender 渲染槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/pagination_props.go` / `pagination_state.go` / `pagination_render.go` | `PaginationProps` +`ItemRender PaginationItemRender`；`PaginationItemType`（page/prev/next）；`PaginationInstance.SetCustomItems`；state 透明 Positioned overlay | itemRender Widget 槽替换 page/prev/next；nil 保留内置；点击走底层分页命中 |

## 2026-12-09 修订（W4 Slider：tooltip autoAdjustOverflow）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/slider_props.go` / `slider_render.go` | `SliderTooltipProps` +`AutoAdjustOverflow`/`AutoAdjustOverflowSet`；+`SliderTooltipAutoAdjust`；`syncTooltipNow` 设置 PopupEntry Overflow | 官方 autoAdjustOverflow 默认 true；false 时保留 placement、不做 viewport flip/shift；getPopupContainer 保持平台差异 |

## 2026-12-09 修订（W4 Spin：custom indicator + 包裹内容）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/spin_props.go` / `spin_state.go` | `SpinProps` +`Indicator Widget`/`Children []Widget`；spinState 包裹内容 Stack+Center | 自定义指示符替代内置 spinner；children spin 时居中叠层、不 spin 时仅内容；fullscreen 近似面保留 |

## 2026-12-09 修订（W4 Splitter：collapsible/draggerIcon/doubleClick）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/splitter_props.go` / `splitter_render.go` / `splitter_state.go` | `SplitterPanel` +`CollapsibleStart/CollapsibleEnd`；`SplitterProps` +`DraggerIcon Widget`/`OnCollapse`/`OnDraggerDoubleClick`；`SplitterInstance` collapse zones/collapseAt；state 每 bar draggerIcon element tree | 折叠/恢复与 onCollapse；自定义拖拽图标；300ms 双击回调 |

## 2026-12-09 修订（W4 Transfer：tree-transfer/onScroll/selectionsIcon）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/transfer_props.go` / `transfer_render.go` | `TransferProps` +`SelectionsIcon Widget`/`OnScroll func(direction,offset)`；header 自定义图标；ScrollViewBoth 回调接 OnScroll | selectionsIcon 下拉图标；列表滚动回调；tree-transfer 采用 PanelRender+Tree 示例 |
| 示例 | `examples/kit/transfer/main.go` | tree-transfer 卡（Tree 树形勾选映射）、custom-select-all selectionsIcon、large-data onScroll | 组合窗复用 Tree；TR-tree1/TR-d2 验证 |

## 2026-12-09 修订（W4 Progress：percentPosition + gapPlacement）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/progress_props.go` / `progress_render.go` | +`ProgressPercentPosition{Align,Type}`；`ProgressProps` +`PercentPosition`/`GapPlacement`；+`ProgressPercentPositionResolved`/`ProgressGapPlacement`；line paint 信息位置分支；dashboard gap 方向 | percentPosition inner/outer×start/center/end；gapPlacement top/bottom/start/end（默认 bottom，旧 gapPosition 兼容） |

## 2026-12-09 修订（W4 ColorPicker：format 选择器下拉）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_input.go` / `color_picker_render.go` | ColorPicker 面板 +formatOpen/formatOptions/formatDropdownRects/toggleFormat/setFormat；`FormatOpen/FormatRect` 事实；panelHeight 随下拉扩展 | format 下拉 HEX/HSB/RGB 选择、OnFormatChange；旧 cycleFormat 兼容 |

## 2026-12-09 修订（W4 Rate：tooltips 浮层）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/rate_props.go` / `rate_render.go` / `rate_state.go` | `RateProps` +`Tooltips []string`；RateInstance tooltip face/PopupRegistry/SetWindow/updateTooltip/clearTooltip；state 窗口接线 | 每星 tooltip 经 PopupHost 出流，悬停/切换/离开同步 |

## 2026-12-09 修订（W4 Popover：ContentWidget 插槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popover_props.go` / `popover_render.go` / `popover_state.go` | `PopoverProps` +`ContentWidget Widget`；`PopoverInstance.SetContentSize/contentRect/popupContentWidget`；state detached measure | 自定义内容 Widget 参与气泡尺寸并嵌入 content 区域；Content 文本仍兼容 |

## 2026-12-09 修订（W4 Popconfirm：Content/Icon Widget 槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popconfirm_props.go` / `popconfirm_render.go` / `popconfirm_state.go` | `PopconfirmProps` +`ContentWidget Widget`/`IconWidget Widget`；`SetWidgetSizes`/`popupContentWidget`；state detached measure | Content 覆盖消息区、Icon 替换内置图标；无槽保持原 face 直出 |

## 2026-12-09 修订（W4 Tooltip：Content/Icon Widget 槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tooltip_props.go` / `tooltip_render.go` / `tooltip_state.go` | `TooltipProps` +`ContentWidget Widget`/`IconWidget Widget`；+`TooltipHasContent`；`SetContentSize`/`popupContentWidget`；state detached measure | 自定义内容/图标进入气泡并按尺寸布局；无槽保持原 face 直出 |

## 2026-12-09 修订（W4 Dropdown：子菜单/嵌套/额外节点）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/dropdown_props.go` / `dropdown_render.go` | `DropdownMenuItem` +`Children []DropdownMenuItem`/`Extra string`；`DropdownInstance` submenu face/subPopupID/onMenuHover/onSubTap | 一级子菜单 Right popup、extra 右对齐文本；根/子菜单共用 paintItems |

## 2026-12-10 修订（W4 Tabs：editable-card 增删）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tabs_props.go` / `tabs_render.go` / `tabs_theme.go` | `TabsProps` +`AddIcon`/`RemoveIcon`；`TabItem` +`ClosableSet`/`CloseIcon`；`TabsInstance` closeRects/addRect/closeRegions/addRegion + CloseCount/AddFrac/CloseFrac | nav-add 40×40 + tab-remove 热点；OnEdit add/remove 接通；cardGutter=2、colorBorderSecondary |

## 2026-12-10 修订（W4 Switch：按压 inner 文字微移）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/switch_theme.go` / `switch_render.go` | `ResolvedSwitch` +`PressShift float64` | 官方 :active inner margin：默认 4 / small 2；文字活动行按压微移 |

## 2026-12-10 修订（W4 Watermark：zIndex 负值叠层）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/watermark_props.go` / `watermark_theme.go` / `watermark_state.go` | `WatermarkProps` +`ZIndex`/`ZIndexSet`；`WatermarkZIndex`；`WatermarkResolved` +`ZIndex`/`MarkBelow`；`WatermarkInstance` ZIndex/MarkBelow | 负值印层沉到内容之下，正/零保持默认上层 |

## 2026-12-10 修订（W4 Tabs：overflow/placement/自定义 bar）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tabs_props.go` / `tabs_render.go` / `tabs_more.go` / `tabs_state.go` / `tabs_theme.go` | `TabsMore`/`TabsIndicator`/`TabsBarExtra`/`TabsBarInfo`；`TabsProps` +More/Indicator/TabBarExtra/TabBarRender/DestroyInactiveTabPane/OnMoreOpenChange；`TabsInstance` placement/barW/bodyW/moreRect/moreHidden/MoreOpen/MoreVisible/MoreHiddenCount/MoreFrac/SetBarExtras/SetCustomBar/SetPopups/SyncMorePopup/SelectKey | top/bottom/left/right 布局、more 折叠菜单、indicator size/align、extras 与 renderTabBar 组合 |

## 2026-12-10 修订（C11 宿主链接：Button/FloatButton/Menu）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/button_props.go` / `button_render.go` | `ButtonProps` +Href/Target/OnLinkClick(url,target) | 点击先 OnTap 后宿主打开 URL |
| kit | `ui/kit/float_button_props.go` / `float_button_render.go` | `FloatButtonProps` +Href/Target/OnLinkClick(url,target) | 同上 |
| kit | `ui/kit/menu_props.go` / `menu_render.go` | `MenuItem` +Href；`MenuProps` +OnLinkClick(url) | 选中锚点项触发宿主回调 |

## 2026-12-10 修订（C11 Widget 槽：Badge/Divider/Breadcrumb）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/badge_props.go` / `badge_render.go` / `badge_theme.go` | `BadgeProps` +`CountWidget Widget` | count ReactNode 药丸插槽，测量后定宽 |
| kit | `ui/kit/divider_props.go` / `divider_widget.go` | `DividerProps` +`ChildrenWidget Widget`；dividerWidget 转 Stateful | children ReactNode 两 rail 布局 |
| kit | `ui/kit/breadcrumb_props.go` / `breadcrumb_render.go` / `breadcrumb_state.go` | `BreadcrumbProps` +`ItemRenderWidget func(item,index) Widget`；实例 SetItemWidgetWidths/ItemWidgetRect | itemRender Widget 叠加 |

## 2026-12-10 修订（C 接线：Card Body/loading、Statistic loading、Tag wrap）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/card_props.go` / `card_render.go` / `card_state.go` | CardProps bodyW/bodyH 内部测量字段；CardInstance BodyRect；cardState bodyTree | Widget Body + loading Skeleton 槽 |
| kit | `ui/kit/statistic_widget.go` | loading 内容接 Skeleton(active, paragraph rows=4) | 官方 Statistic loading |
| kit | `ui/kit/tag_props.go` / `tag_state.go` | CheckableTagGroupProps +`Wrap`/`MaxWidth` | 官方 Flex.Wrap 等价折行 |

## 2026-12-10 修订（Tabs→Card 薄适配）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/card_props.go` / `card_state.go` / `card_render.go` | `CardTabItem`；`CardProps` +TabList/TabProps/ActiveTabKey/ActiveTabKeySet/DefaultActiveTabKey/OnTabChange/TabBarExtraContent；CardInstance HeadTabsRect；cardState tabsTree | tabList 头部 Tabs 薄适配 |
| kit | `ui/kit/tabs_props.go` / `tabs_render.go` | `TabsProps` 内部 `barOnly` | 仅画标签栏供 Card 头部复用 |

## 2026-12-10 修订（Image/AutoComplete/TreeSelect 渲染槽）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/image_props.go` / `image_preview_overlay.go` / `image_widget.go` | `ImagePreviewConfig` +Cover/Actions/CloseIcon/ImageRender；`ImageRenderInfo` | 预览蒙层/工具栏/关闭/图像包裹 |
| kit | `ui/kit/auto_complete_props.go` / `auto_complete_render.go` / `auto_complete_state.go` | `AutoCompleteProps.OptionRender`；实例 OptionOverlayRects/SetOptionOverlay | 建议行 Widget 槽 |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` / `tree_select_state.go` | `TreeSelectProps.NodeRender`；实例 NodeOverlayRects/SetNodeOverlay | 树标题行 Widget 槽 |

## 2026-12-10 修订（Affix/BackTop ScrollTarget + ConfigProvider autoInsertSpace）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` | `TreeSelectProps` +TreeIcon/SwitcherIcon；`TreeSelectNode` +Icon | 节点/展开图标文本等价 |
| kit | `ui/kit/scroll_target.go` | `ScrollTarget` 接口 | 自定义滚动容器宿主契约 |
| kit | `ui/kit/affix_props.go` / `affix_state.go` | `AffixProps.Target` | 接入 scroll target 订阅/读数 |
| kit | `ui/kit/float_button_props.go` / `float_button_group.go` | `FloatButtonBackTopProps.Target` | 接入显隐/回顶目标 |
| kit | `ui/kit/config_provider_props.go` / `config_provider.go` / `internal/scope/ctx.go` / `button_render.go` | `ConfigProviderProps.AutoInsertSpaceInButton`；Ctx 字段 + Aspect | Button 全局相邻 CJK 空格 |

## 2026-12-10 修订（Table 滚动 API/列默认/locale）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/table_props.go` / `table_state.go` / `table_render.go` / `table_model.go` | `TableColumnDefaults`/`TableLocale`/`TableScrollTo`；TableProps +ColumnDefaults/Locale/SortDirections/OnScroll/ScrollToFirstRowOnChange；TableController ScrollTo/ScrollTop/ScrollLeft/NativeElement | typed 滚动/ref 面、列默认、locale 覆盖 |

## 2026-12-10 修订（TreeSelect showArrow/suffixIcon）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` | `TreeSelectProps` +ShowArrow/SuffixIcon | 触发箭头隐藏/替换，reserve 同步 |

## 2026-12-10 修订（A1 component-token 剩余组件接入）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme/component_tokens.go` | `ComponentTokenPadding` | CSS padding 简写 → 纵向/横向 px |
| kit | alert/calendar/descriptions/skeleton/statistic/table/timeline/image/avatar/badge theme | Resolve 读取 ComponentTokenNumber/Color/Padding | 组件 token 覆盖面 |

## 2026-12-10 修订（A2 ConfigProvider RenderEmpty）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/internal/scope/ctx.go` / `config_provider.go` / `empty_widget.go` / `select_render.go` / `list_render.go` | scope.Ctx +RenderEmptySet；Empty/Select/List 读取 Ctx.RenderEmpty | 全局空态回调消费 |

## 2026-12-10 修订（Radio wireframe/focus/name）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| theme | `ui/theme/tokens.go` / `algorithm.go` | `Tokens.Wireframe` | seed wireframe 透传 |
| kit | `ui/kit/radio_props.go` / `radio_state.go` / `radio_theme.go` | RadioGroupProps +Name/OnFocus/OnBlur/Controller；RadioGroupController Name/Focus/Blur；wireframe 解析 | 组焦点回调/ref、wireframe 面 |

## 2026-12-10 修订（Avatar maxPopover）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/avatar_props.go` / `avatar_state.go` | AvatarGroupProps +MaxPopoverPlacement/MaxPopoverTrigger/OnMaxPopoverChange | +N 折叠头像 Popover 浮层 |

## 2026-12-10 修订（Skeleton 子组件/宽度数组/RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/skeleton_props.go` / `skeleton_theme.go` / `skeleton_render.go` | `ParagraphWidths`；`SkeletonElementProps` + SkeletonAvatar/Button/Input/Image/Node/Element；element fields；RTL 镜像 | 子组件与数组宽度 |

## 2026-12-10 修订（Alert banner/RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/alert_props.go` / `alert_theme.go` / `alert_widget.go` | AlertProps +Banner/ShowIconSet；banner Resolve；RTL 方向感知间距 | 横幅面与 RTL |

## 2026-12-10 修订（Timeline variant/RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/timeline_props.go` / `timeline_theme.go` / `timeline_widget.go` | TimelineProps +Variant；ResolvedTimeline +DotBorderWidth；RTL 镜像 | outlined 圆环/filled 实心、RTL 布局 |

## 2026-12-10 修订（Badge RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/badge_state.go` | badgeIndicatorLeft/ribbonLeft + RTL 镜像 | 指示点与 Ribbon 的 RTL 定位 |

## 2026-12-14 修订（Checkbox RTL/focus/name）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/checkbox_props.go` / `checkbox_state.go` / `checkbox_render.go` | `CheckboxProps` +OnFocus/OnBlur/Controller；`CheckboxController`（Focus/Blur/NativeElement）；`CheckboxGroupProps` +Name；RTL 盒/文案镜像 | 官方 ref 焦点/DOM 句柄桌面等价、分组标识与 RTL；autoFocus 接线回归修复 |

## 2026-12-14 修订（Descriptions RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/descriptions_widget.go` | bordered 分隔竖线换边 + 非 bordered 行尾内距随 ctx.Dir 镜像 | RTL 单元格行内边界 |

## 2026-12-14 修订（Statistic RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/statistic_widget.go` | prefix/suffix 内距随 ctx.Dir 镜像（statisticAffixPad） | 前缀/后缀 RTL 行内边界 |

## 2026-12-14 修订（Image RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/image_preview_overlay.go` | preview 工具条/前后切换锚点随 ctx.Dir 镜像（imagePreviewToolX/imagePreviewNavX） | 预览浮层 RTL 定位 |

## 2026-12-14 修订（Tag RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tag_render.go` | resolveTagInlineLayout：icon/label/close 随 ctx.Dir 重排（RTL close 左/icon 右） | Tag 行内 RTL 布局 |

## 2026-12-14 修订（Card RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/card_render.go` / `card_state.go` | cardTextX/cardExtraX/cardActionX 方向感知；CardGrid 文本随 RowSpacing 方向 | head/body/actions/Grid 的 RTL 布局 |

## 2026-12-14 修订（Button RTL）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/button_render.go` | resolveButtonInlineLayout：icon/text 随 ctx.Dir 读序、iconPlacement end 与 block 居中镜像 | Button 行内 RTL 布局 |

## 2026-12-14 修订（Rate 焦点/键盘回调）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/rate_props.go` / `rate_state.go` / `rate_render.go` | RateProps +OnFocus/OnBlur/OnKeyDown；RateKeyEvent | 官方焦点/键盘回调面 |

## 2026-12-14 修订（Splitter collapsibleIcon）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/splitter_props.go` / `splitter_state.go` / `splitter_render.go` | SplitterProps +CollapsibleIcon；SplitterCollapseIcon{Start,End Widget}；自定义折叠图标 element tree 叠层 | 官方 collapsibleIcon 渲染槽 |

## 2026-12-14 修订（Transfer operations 别名）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/transfer_props.go` / `transfer_render.go` | TransferProps +Operations；TransferActions actions||operations 兼容 | 官方 deprecated operations 别名 |

## 2026-12-14 修订（Grid push/pull）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering/transform.go` | RenderTransform +DX/DY/SetTranslation（paint/record/hit 同步） | 纯平移渲染能力 |
| kit | `ui/kit/grid_widget.go` | Col push/pull → gridPushPullDX 平移包裹，不占布局 | 官方 push/pull 相对位移 |

## 2026-12-14 修订（Watermark onRemove）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/watermark_props.go` / `watermark_state.go` | WatermarkProps +OnRemove；Dispose 单次生命周期回调 | 官方 onRemove（MutationObserver 归平台） |

## 2026-12-14 修订（Space compact 系）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering/compact_box.go` | CompactBox +Vertical/RTL/FillWidth（布局/分隔线/绘制） | 垂直/方向/块级紧凑拼 |
| kit | `ui/kit/space_props.go` / `space_compact.go` | SpaceProps +Direction；SpaceCompactProps（Direction/Orientation/Vertical/Size/Block）；SpaceCompact(props,...) | 官方 Space.Compact 配置面与 direction 别名 |

## 2026-12-14 修订（BorderBeam outset）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/border_beam_props.go` / `border_beam_theme.go` | BorderBeamProps +OutsetText；borderBeamOutset 解析 number|px-string/负值 | 官方 outset 外扩语义 |
| rendering | `ui/rendering/border_beam.go` | Outset 负值不再钳 0（向外扩绘制） | 外扩环几何 |

## 2026-12-14 修订（Button danger legacy）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/button_props.go` / `button_theme.go` | ButtonProps +Danger；ResolveButton 空 Color 时 danger→ColorDanger | 官方 danger boolean legacy 别名 |

## 2026-12-14 修订（Steps maxCount）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/steps_props.go` / `steps_render.go` / `steps_state.go` | StepsCollapseIndexes/StepsDisplayItems；省略步原点映射、onChange 回原索引、IconRender 按显示项叠加 | 官方 maxCount 折叠聚合 |

## 2026-12-14 修订（Carousel adaptiveHeight/waitForAnimate）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/carousel_props.go` / `carousel_render.go` | CarouselProps +WaitForAnimate；adaptiveHeight 按当前面板行盒算高；动画中按 waitForAnimate 忽略 goto | 官方自适应高度/切换等待 |

## 2026-12-14 修订（Slider getPopupContainer 去账）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `examples/kit/slider/spec.json` | getPopupContainer → absent 平台声明 | 桌面无 DOM 挂载点，autoAdjustOverflow 已接 |

## 2026-12-14 修订（Popconfirm 异步关闭）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/popconfirm_props.go` / `popconfirm_render.go` | PopconfirmProps +OnConfirmAsync；pending 通道轮询/loading 弧/成功后关闭 | 官方 onConfirm promise 语义 |

## 2026-12-14 修订（Breadcrumb menu 下拉）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/breadcrumb_props.go` / `breadcrumb_render.go` / `breadcrumb_state.go` | BreadcrumbItem.Menu *BreadcrumbMenu；DropdownIcon 文本箭头；PopupHost 菜单浮层/点击回调 | 官方 menu 下拉面（dropdownProps 平台） |

## 2026-12-14 修订（Spin fullscreen）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/spin_render.go` / `spin_state.go` | SpinInstance SetWindow/SyncPopup；fullscreen 视口尺寸+PopupHost 全窗遮罩；页内零占位 | 官方 fullscreen 面 |

## 2026-12-14 修订（Anchor 滚动联动）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/anchor_props.go` / `anchor_render.go` / `anchor_state.go` | AnchorItem +TargetID；AnchorTargetID/AnchorScrollActive；AddScrollHandler 滚动高亮；点击 ScrollToTracked | 官方滚动联动/点击滚动 |

## 2026-12-14 修订（Anchor affix）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/anchor_state.go` | Affix=true 时复用 Affix 包裹；TrackedRect 捕获页面 Top，滚动吸顶 | 官方 affix 固定 |

## 2026-12-14 修订（Anchor replace/target）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/anchor_props.go` / `anchor_render.go` | AnchorProps +Replace/Target/OnNavigate；AnchorItem +Target/Replace；getContainer 平台声明 | 官方 replace/target typed 导航语义 |

## 2026-12-14 修订（Menu 水平 overflow）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/menu_render.go` | horizontal 宽度不足时末尾收纳 … 子菜单（隐藏项复用既有 PopupHost 子菜单） | 官方水平 overflow 折叠 |

## 2026-12-14 修订（TreeSelect maxCount）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` | TreeSelectProps +MaxCount；TreeSelectMaxCountActive；selectNode/toggleCheck 超限忽略 | 官方 maxCount 选数上限 |

## 2026-12-14 修订（Card hoverable 三层阴影）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| rendering | `ui/rendering/draw.go` | +DrawBoxShadow（CSS offset/blur/spread 圆角矩形阴影层） | 通用多层 box-shadow 原语 |
| kit | `ui/kit/card_render.go` / `card_state.go` | hoverable 三层 boxShadowCard；CardGrid hover 同三层 | 官方 hover 阴影 |

## 2026-12-14 修订（Steps inline/navigation/panel）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/steps_props.go` / `steps_render.go` | StepsProps +Variant；inline 紧凑圆点行、navigation 居中导航块+箭头+主色下划线、panel 卡片块+主色边；filled/outlined 分支 | 官方三类型与 variant |

## 2026-12-15 修订（Mentions loading 转圈）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/mentions_render.go` / `mentions_state.go` | loading spinner phase + advanceLoading；state 绑定 kitMotionTicker | 官方 async loading 真实转圈（reduced-motion 冻结） |

## 2026-12-15 修订（Table filterDropdownProps）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/table_props.go` / `table_render.go` | +TableFilterDropdownProps{Placement,DropdownRender}；列级消费；full-header tooltip 包整表头 | 官方筛选下拉属性与全表头排序提示 |

## 2026-12-15 修订（Form defaultField）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/form_props.go` / `form_rules.go` | FormRule +DefaultField；Type=array 时逐元素递归校验（[]any/[]string） | 官方 defaultField 数组元素规则 |

## 2026-12-15 修订（ColorPicker 面板绘制）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/color_picker_render.go` | 饱和度块横向白→透明/纵向透明→黑双渐变；透明度条棋盘格；色相/透明度手柄；handler hover 缩放 + panelHover | 官方面板视觉 |

## 2026-12-15 修订（Form validateStatus/messageVariables/trigger）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/form_props.go` / `form_state.go` / `form_rules.go` / `form_feedback.go` | FormItemProps +ValidateStatus/Trigger；FormRule +MessageVariables；FormFieldState +Status 强制/CommitValue | 官方向可交付钩子（React 渲染钩子保留平台） |

## 2026-12-15 修订（classNames C11-B 批量去账）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `examples/kit/input-number|pagination|splitter/spec.json` | classNames/styles 差异保留 DIFF-003 作为永久 C11-B；移出真实缺口 backlog | 桌面无 CSS class，按 C11-B 口径记账 |

## 2026-12-15 修订（TreeSelect 自定义渲染面）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/tree_select_props.go` / `tree_select_render.go` / `tree_select_state.go` | +TagRender Widget 槽（tag overlay tree）、TreeLine 连线、TreeExpandAction=click、TreeNodeLabelProp；displayKeys 分离 | tagRender/treeLine/expand/label 字段映射 |

## 2026-12-15 修订（宿主三件套渲染集成去账）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `examples/kit/modal-host|notice-queue|tour-mask/spec.json` | DIFF-001 渲染树集成移除；保留真窗 audit/指纹声明 | ModalHost Build+实例渲染；Message/Notification/Tour 消费者接线 |

## 2026-12-15 修订（Tag 动态添加归组合窗）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 示例 | `examples/kit/composition/` | 新增「Tag 动态添加（官方 animation 组合）」演示：关闭删除 + New Tag 展开 Input，Enter/失焦新增 | 组合验证窗口径，不扩 Tag 组件 API |

## 2026-12-15 修订（TimePicker use12Hours 默认格式 + A 令牌）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/time_picker_props.go` / `time_picker_render.go` / `time_picker_range_render.go` | `DefaultTimePickerProps`/`DefaultTimePickerRangeProps` 的 `Format` 默认改为空（按 `Use12Hours` 解析 `HH:mm:ss` / `h:mm:ss a`）；`TimePickerInstance` +`DisplayFormat()`；键入候选补 12 小时制格式 | 官方 TP-08：use12Hours 默认 format=`h:mm:ss a` |
| kit | `ui/kit/date_engine_format.go` | 格式 token +`A`（AM/PM，显示/解析同 `a`）；解析缓存键修正为 format+locale | 官方 12hours demo 第二例 `h:mm:ss A` |

## 2026-12-16 修订（K31 审计因果帧同步）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| 窗口平台 | `ui/embedder/pipeline_app.go`、`ui/kit/window.go` | `FrameCounters`/`FrameStats` +`Built`/`Completed`（最后 UI 构建帧 ID / 最后栅格完成帧 ID） | 调用方据此做因果等待：操作之后构建的帧完成才取快照（K31） |
| 测试机器 | `uitest/run.go` | `waitForCausalFrame`/`injectSynced`/`waitFreshFrame`（替代 `waitForPresents`）；`waitForFrames` 因果计数；`WaitFor ms:N` 后补泵帧 | 注入与快照因果同步，杜绝操作前在途帧满足等待 |
| 测试机器 | `uitest/audit/runner.go` | colorDelta 失败 `Diag` +`anchor_pixel_diff`/`anchor_rect_assert`/`anchor_rect_baseline` | 失败帧与基线锚点区像素差诊断 |

## 2026-12-17 修订（缺口补齐：ctx.Disabled 级联 / Popover TitleWidget / Select optionRender / locale 回退 / renderEmpty 扩展）

| 域 | 包 | 新增/变更 | 说明 |
| --- | --- | --- | --- |
| kit | `ui/kit/checkbox_state.go`、`radio_state.go`、`switch_state.go`、`slider_state.go`、`rate_state.go`、`tree_state.go`、`transfer_render.go`、`float_button_state.go`、`float_button_group.go` | 各组件 Build 合并 `ctx.Disabled()` 到 props（Transfer/FloatButtonGroup 增内部 `disabled()` 合并态） | 官方 antd `DisabledContext` 消费方补齐：ConfigProvider `componentDisabled` 级联（8 组件） |
| kit | `ui/kit/popover_props.go` / `popover_render.go` / `popover_state.go` | `PopoverProps` +`TitleWidget Widget`；`PopoverInstance.SetTitleSize/titleRect`；`popupContentWidget` 标题槽；state detached measure | 官方 `title?: ReactNode` 等价 Widget 槽；Title 文本仍兼容 |
| kit | `ui/kit/select_props.go` / `select_render.go` / `select_state.go` | `SelectProps` +`OptionRender func(option SelectOption, index int) Widget`；`SelectInstance.OptionOverlayRects/SetOptionOverlay`；state `buildOptionOverlay` | 官方 `optionRender` 下拉行 Widget 槽（与 AutoComplete 同模式） |
| kit | `ui/kit/calendar_widget.go`、`tour_props.go` / `tour_render.go`、`modal_host_state.go` | Calendar `localeName(ctx)` 回退 `ctx.Locale`；Tour `Locale` 默认空 + `TourInstance.locale` 回退；ModalHost `openLocked/updateEntry` 调 `ResolveModalHostConfirmText` 填 OK/Cancel | ConfigProvider locale 级联补齐（3 组件） |
| kit | `ui/kit/table_render.go`、`tree_select_render.go`、`cascader_render.go`、`mentions_render.go`、`transfer_render.go` | 空态文案读 `ctx.RenderEmpty("Table"/"Select"/"Cascader"/"Transfer")`；TreeSelect/Cascader 新增 `emptyText()` 解析口 | 官方 `renderEmpty` 消费方补齐（5 组件） |
| 工具 | `scripts/spectools/domtruth.go` / `typegen.go` / `seqgen.go` / `main.go` | 新增三子命令：官方 `__snapshots__`→结构骨架、antd `.d.ts`→Props 字段清单（`--check` 对账 spec.api）、官方 tests fireEvent→when[] 步骤骨架 | COMPONENT_DEV_MODE §6.8 剩余三工具落地 |
