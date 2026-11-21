# 组件库实现进度台账（唯一状态真源）

> **首要目标（2026-11-20 起）**：全部组件按 [COMPONENT_MASTER_PLAN.md](COMPONENT_MASTER_PLAN.md) 开发——与 antd 6.5.1 官方完全一样（spec v2 三块 + `--audit` 全自动验证 + 四象限完整形态对齐）；组件标绿前置条件：spec v2 落地 + `--audit` 门禁全绿 + 数值指纹基线自动生成与对账绿（DEV_MODE §9/§6.8，零截图零签字；golden PNG 已按 V1 退役）。
> **开发模式（2026-11-21 收编）**：立项/实现/验收/回归干法一律按 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md)（七步闭环 + 六类轮次 + 规则注册表）；每轮完成按文末轮次记录模板追加记录。

> 地位：本表是“干到哪了”的唯一答案。排期单源 = [COMPONENT_MASTER_PLAN.md](COMPONENT_MASTER_PLAN.md) §8；“干完没”只认本表。（旧 F0_FOUNDATION_PLAN/F0_GATE_CHECK 已删除，2026-11-21 收敛）
> 更新纪律：代码绿了表没绿 = 没干完。每一波/每个组件/每个大件完成时，必须在同一批里把本表对应行的状态、证据、验证 commit 一起更新，不许只改代码不改表。
> 当前态（2026-11-21）：F0/G 大件旧制全绿（🟨，待按 DEV_MODE 重认证）；Divider v2 试点进行中（唯一真窗红 = K1 渲染洞，见 §4.5）；下一组件 Tag（F1 波次）。

## 状态图例

| 符号 | 意思 | 怎么才算 |
| --- | --- | --- |
| ⬜未开 | 没动手 | 源码证据不存在 |
| 🟡进行中 | 正在写 | 部分证据有了，自动验收还没全绿 |
| 🟩已绿 | 自动验收齐 | spec v2 + `--audit` failed=0 + 数值指纹基线对账绿（DEV_MODE §9，零签字） |
| 🟨旧制已绿 | 旧流程验收齐（2026-11-21 前） | 单测+真窗+Golden 三证据齐；按 DEV_MODE 重认证后改 🟩（存量复审硬规见 AGENTS） |

## 源码对照方法（新会话先跑这三条，不猜）

```text
1. 地基落了没：git ls-files ui/kit/internal ui/theme examples/kit/f0-* | sort
2. 某组件落了没：git ls-files ui/kit/<前缀>_* examples/kit/<名> | sort
3. 单测真绿没：go test ./ui/kit/ -run 'Test<组件>' -count=1（逐文件跑，禁止一次全量）
```

状态 🟩/🟨 的行，其“验证 commit”列必须能 `git show <commit> --stat` 看到源码+单测+真窗+本表四样，缺一样就是假绿。

## 1. F0 地基（前一波不绿后一波不开）

| 步骤 | 源码证据（必须存在） | 单测证据 | 真窗证据 | 状态 | 验证 commit | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| F0-1 主题与范围 | `ui/theme/seed*.go` + `ui/kit/internal/scope/{ctx,states,resolve}.go` + `ui/kit/scope.go` 公开门面 | `seed_ant_test.go`、`scope` 各 `_test.go` 全绿（逐文件跑） | `examples/kit/f0-scope/`（三套主题一切换全局生效；-auto-only 全绿 + Golden 差异0 + 调大小回基线） | 🟨旧制已绿 | 本次提交 | 种子与 antd 6.5.1 逐项对；真窗第二跑 3/3 + Golden 0 + resize 回 1200x800 |
| F0-2 布局+装饰 | `ui/kit/internal/prim/{layout,decor}.go` + `ui/kit/prim.go` 公开门面 | `layout_test.go` 约束矩阵、`layout_edge_test.go` 边界、`decor_test.go` 混合公式（逐文件跑全绿） | `examples/kit/f0-layout/`、`examples/kit/f0-decor/`（-auto-only 全绿 + Golden 差异0 + 调大小回基线；F0-1 scope 回归绿） | 🟨旧制已绿 | 本次提交 | layout 3/3探针+bind8/1000+fps57；decor 3/3探针+混合公式+fps采而不判（静态正确性，F0-5再判）；未动他线文件 |
| F0-3 内容 | `ui/kit/internal/prim/content.go` + `ui/kit/prim.go` 内容门面 | `content_test.go`（估算+合并+三态+图标，逐文件跑全绿） | `examples/kit/f0-content/`（-auto-only 全绿 6/6 + Golden 差异0 + 调大小回基线；F0-1/F0-2回归绿） | 🟨旧制已绿 | 本次提交 | 文字三区墨量≥60+图片到图报错各只标脏一格+fps58；未动他线文件 |
| F0-4 交互+触发 | `ui/kit/internal/behavior/{interactive,field,overlay_trigger}.go` + `ui/kit/behavior.go` 公开门面 | 三个 `_test.go`（五态/受控/外点关，逐文件跑全绿） | `examples/kit/f0-interact/`（-auto-only 全绿 15/15 + Golden 差异0 + 调大小回基线；F0-1/F0-2/F0-3回归绿） | 🟨旧制已绿 | 本次提交 | 点击计1/禁用0/防重0+受控只回调+拼写提交一次+四向精确翻转+外点关Esc+焦点锁+环只键盘亮+命中一致+浮层只脏一格+fps58；未动他线文件 |
| F0-5 动效语义性能方向+门禁 | `ui/kit/internal/behavior/{motion,semantics,performance,direction}.go` + `ui/kit/internal/gate/{props,state,wiring,token}.go` + `ui/kit/{behavior,gate}.go` 门面 + `ui/scheduler/ticker.go` 收尾合并修 + `docs/antd/F0_GATE_CHECK.md` 门禁命令 | 五个 `_test.go` + `ticker_late_add_test.go`（逐文件跑全绿）+ 门禁自检（接线ok/自有硬编码ok/构建ok） | `examples/kit/f0-motion/`（-auto-only 全绿 17/17 + Golden 差异0 + 调大小回基线 + 省画retained/damage_union/damage0.09 + 光栅0.22ms；F0-1~F0-4回归绿） | 🟨旧制已绿 | 本次提交 | 转圈真转+省动效全停+波纹点后散+有名有角色+RTL镜像+四门禁自检+fps59.7；底层修在调度器收尾合并处；未动他线文件 |
| F0-6 六窗全绿收口 | 六窗 `main.go` + Golden 基线（各窗 `testdata/showcase_*_base.png` 已入库） | — | 六窗 `-auto-only` 全绿（scope3/3、layout3/3、decor3/3、content6/6、interact15/15、motion17/17，Golden全0差异，调大小回基线）+ 主题三套各10/10三张Golden + Wayland嵌套首跑（backend=wayland验明正身，fps10.6门禁红非窗问题） | 🟨旧制已绿 | 本次提交 | 缺口记账：Wayland门禁口径+尺寸对齐未定；未动他线文件 |

## 2. F1–F6 组件（每行一组件，源码对不上即假绿）

证据模板（每行通用）：源码 `ui/kit/<前缀>_*.go`（五段齐，多词前缀一律小写下划线）→ 单测 `ui/kit/<前缀>_*_test.go` + `testdata/` → 真窗 `examples/kit/<短横线名>/`（源码下划线、目录短横线，如 `float_button_*.go` ↔ `examples/kit/float-button/`；带限定词的拆窗规则见行备注）→ 验收：`--audit` 用例报告 failed=0（DEV_MODE §9）+ 数值指纹基线自动生成与对账（零截图零签字，DEV_MODE §6.8）+ 组件级性能四阈值。

| 波 | 组件 | 源码前缀 | 真窗目录 | 状态 | 验证 commit | 备注 |
| --- | --- | --- | --- | --- | --- |
| F1 | Icon | `icon_` | `examples/kit/icon/` | 🟨旧制已绿 | 本次提交 | 五段齐+官方848全量1:1（icons-svg4.6.0 o447/f251/t150）+单测7文件逐文件绿+真窗可滚目录149行全tour+4探针+Golden结构零差异+resize回1200x800+retained/damage0.0003+8s自检两后端绿（native fps60/p95-18，go fps59.7/p95-17.8）+双色悬停选中走绿+卡片绿底绿边+列表跟窗（list_follows_window）+图标标题14px；**P6 白名单重设计 2026-11-18**：`examples/kit/icon` 改为无壳白名单页，官方 5 demo + 848 全量普通滚动目录，移除旧虚拟列表/tour/hover-select门禁；native/GL Golden 960000px 0.0000%；组件 1:1 行为补齐另行进行；**Spin 修在组件层**：`kit.Icon` state 自注册 ticker，Tick 只同步 transform+paint，auto-only 冻结 Spin 保 Golden；**滚动卡顿**：`RenderFlex` 增加 viewport clip culling，离屏卡片不进 paint walk；**滚动条**：`RenderViewport` 增加可见 overlay scrollbar；CPU profile 显示主要成本仍在 GPU present/纹理合成，不在示例业务逻辑；**滚动消失修复验证 2026-11-18**：XTEST 真窗驱动 native/GL 双后端轻滚+快滚 fling+拖拽+往返 100+ 帧内容零丢失（裁剪用绝对内容原点，`ui/rendering/flex.go` cullChild / `layer_build.go` outsideLayerClip）；**Golden 重播种**：三处前进式差异（rotate=180、双色官方调色板 #1677ff/#e6f4ff、32 个 1024-viewBox 尺寸）入库；**2026-11-19 三问题收口**：① 单 spin 图标 CPU 50%→19.6% 单核（dirtyMemo 哈希表→边界脏标记 O(1)、ConsumeNeedsPaint 接口化、AddChild 补 paint 冒泡），② 用户截图 1 渲染重叠根因=页面卡目录重复 331 张（catalogGroups covered 键口径错误，rest 组重复编入命名分组图标）已去重，③ 用户截图 2 高亮成对不消失根因=重复卡实例互相干扰 + 滚轮替换 hoverPath 后 Leave 合成不跑（routePointer Leave-diff 扩到全部命中重算事件）+ hitLocal 坐标空间洞修复；目录卡改 `kit.IconCard` 五态交互；第三次重播种 native `1335ae45…` / GL `5a08cd83…` 双后端 0.0000%；**2026-11-20 滚动残影收口（用户截图 3）**：根因=呈现损伤发射对「窗口↔合成面实际差异」有洞（整窗背景 blit/滚出视口回原位层 `cur==lastBlit` 零发射，settle 帧 present union 缺顶部段），合成面本身每帧画对；修复=P6 gate 活跃分支改损伤片重刷（先铺窗口底色再画相交层 + union 片整体报备，Flutter partial-repaint 契约，见 ENGINE_PHASE_P6_DAMAGE_COMPOSITE.md 修订表）；滚轮往返/混合/拖拽惯性三模式 XGetImage 对基准 134/132px=纯 spin 相位残影 0，双后端 golden 0.0000%，ui/scene 33 文件+ui/embedder 14 文件全绿（顺带修存量红 textured_rerecord_by_test）；**2026-11-20 重写后三问题收口**：①IconCard 摆位回归修复（glyph 居中+label 测宽居中，官方 slot 对齐）；②resize 黑闪两层修复——层1 kit 窗 handleResize 不再 SetCtx 整树重建（帧间隔 p90 662→181ms、帧数×7）；层2 平台 sync 时序：_NET_WM_SYNC_REQUEST 计数器推进从 submit 挂到 PresentCompleteNotify（帧真上屏才解拉伸，FIFO 计数防竞态，x11_linux.go），黑闪机制消除；批提交优化尝试经二分确证引入滚动字形残缺已回退（发现归渲染线）；③hover 文字变粗修复（新增 render.FlushGPUWithViewOffscreen，栅格缓存槽重录恒清透明，4 周期墨量零差）；金图第四次重播种 native 0d87fdcc / GL 443c0bc1 双 0.0000%；**2026-11-20 复检三修复全收口**：①拖拽后高亮残留=pressed 位残留（Up/Cancel 只发当前 hit path，press-drag 后原卡收不到 Up）——InputRouter 按指针 id 记录 Down 命中链、Up/Cancel 对离链成员补发（Flutter GestureBinding 语义，embedder 层全窗口受益）；②Wayland 滚轮步长 4.8× 短=wl_pointer v1 无 frame/axis_discrete（连续值 ±10 直通）——axis/discrete 按 frame 聚合，整数格×WheelStepPx 48px 与 X11 对齐、触摸板连续直通；③收口②后滚轮全失效回归=server 子资源版本跟随 seat 资源（seat 只绑 v2→pointer 实际 v2 无 frame）——seat 绑定 2→7 三子资源 listener 表精确匹配，frameCapable 改用 seat 实际版本、<5 回退直发；真窗验收 GNOME Wayland 探针：axis 65→frame 65→push 整数格 65（+30/−35）→kit dispatch 65 逐格 1:1，内容确认滚动；探针修完即删；wayland_wheel_test.go 七用例+embedder 三用例全绿（详见 antd/icon.md 修订表）|
| F1 | Typography | `typography_` | `examples/kit/typography/` | 🟨旧制已绿 | 本次提交 | 库层 3a02b235 + 真窗 e6138554；五段+件1绑定契约（scope.Instance+Attach，SetState 走 relay expanded→Layout/copied·editing→Paint）+Token 阶梯 38/30/24/20/16 对数钉死（genFontSizes(14) 公式复算一致）+prim 装饰线门面；单测 13 绿（PRD 映射+省略二分 TYP-S4/S5+绑定负向）+真窗 11/11 探针绿（copy/edit 状态机+title 阶梯+六卡墨量）+Golden 两跑逐位 0.0000%（593024px）+resize 回基线；官方 10 例一窗（P0 8+P1 后缀/表格）；金图播种（title 重叠/middle 横穿/段落越界四处摆盘修正后）；剪贴板宿主写入后补（状态机已验）；**P6 无壳迁移 2026-11-18**：kit App/Window + ScrollView/Stack，旧 HUD/shell 移除；11/11 探针 + 全窗 Golden 960000px 0.0000%，新基线 sha256 `7c59094c…`；旧深色壳基线移出仓库 |
| F1 | Divider | `divider_` | `examples/kit/divider/` | 🟡进行中（v2 试点） | 6cb08f7e 前批 + 本批 | **v2 试点重认证（2026-11-21，DEV_MODE Step 8）**：spec v2 三块（六源镜像 api12/语义官方名 root·rail·content/29 选择器全量/5 token/14 官方用例映射 + 对标卡 + 用例块 10 分区 19 用例）+ 窗翻新五件（功能 API 表 12 行 + 9 官方 demo 卡 + 滚动 + 说明文本，示例层 TrackedRect 登记）+ fixtures 单源表 33 实例（全局 id=窗渲染与审计共用）+ 漂移守卫（登记数==表长）+ **单文件收敛（main.go/main_test.go/spec.json 三件，official.json/skeleton/探针/v1 残留全删）**。**双车道终态（2026-11-21）**：headless 22 用例 19 过+3 显式真窗跳过；真窗 21 过 **1 诚实红**（DIV-S-h4 滚轮往返被 K1 渲染洞阻塞：ScrollBy 400→presents 4/40 帧→画面字节级零变化，全帧 colorDelta=0——用例如实暴露不假绿）。机器面：uitest 通用入口（RunHeadless/RunReal+Controller=组件公开 API+窗口平台能力）+ kit.Window 注入面（InjectPointer/InjectKey 归一化同构）+ ScrollToRect（视口外自动滚入全显示）+ retained 静态窗主动泵帧。旧 v1 矩阵门禁退役（git 历史）；G-03/04/05/06/09 展示组件不适用已按 SKIP 纪律记档；遗留：K1 渲染洞（渲染线）、apiRows 机器断言、dark/compact、指纹基线自动生成（无签字） |
| F1 | Tag | `tag_` | `examples/kit/tag/` | ⬜未开 | — | — |
| F1 | Badge | `badge_` | `examples/kit/badge/` | ⬜未开 | — | — |
| F1 | Avatar | `avatar_` | `examples/kit/avatar/` | ⬜未开 | — | 组popover走D类 |
| F1 | Card | `card_` | `examples/kit/card/` | ⬜未开 | — | — |
| F1 | Empty | `empty_` | `examples/kit/empty/` | ⬜未开 | — | — |
| F1 | Result | `result_` | `examples/kit/result/` | ⬜未开 | — | — |
| F1 | Statistic | `statistic_` | `examples/kit/statistic/` | ⬜未开 | — | 倒计时走 Motion 计时 |
| F1 | Descriptions | `descriptions_` | `examples/kit/descriptions/` | ⬜未开 | — | — |
| F1 | Timeline | `timeline_` | `examples/kit/timeline/` | ⬜未开 | — | — |
| F1 | Image（展示态） | `image_` | `examples/kit/image/`（展示一窗；预览浮层走 D 类另验，不另起窗） | ⬜未开 | — | 预览浮层走D类 |
| F1 | Alert | `alert_` | `examples/kit/alert/` | ⬜未开 | — | — |
| F2 | Button（标杆） | `button_` | `examples/kit/button/` | ⬜未开 | — | 标杆五样收口缺一不开后续 |
| F2 | Switch | `switch_` | `examples/kit/switch/` | ⬜未开 | — | — |
| F2 | Checkbox | `checkbox_` | `examples/kit/checkbox/` | ⬜未开 | — | — |
| F2 | Radio | `radio_` | `examples/kit/radio/` | ⬜未开 | — | — |
| F2 | Rate | `rate_` | `examples/kit/rate/` | ⬜未开 | — | 半区命中 L2 加 |
| F2 | Slider | `slider_` | `examples/kit/slider/` | ⬜未开 | — | 拖动吸附六项 |
| F2 | Segmented | `segmented_` | `examples/kit/segmented/` | ⬜未开 | — | — |
| F2 | FloatButton | `float_button_` | `examples/kit/float-button/` | ⬜未开 | — | — |
| F3 | Input | `input_` | `examples/kit/input/` | ⬜未开 | — | OTP 多框联动 |
| F3 | InputNumber | `input_number_` | `examples/kit/input-number/` | ⬜未开 | — | — |
| F3 | Select | `select_` | `examples/kit/select/` | ⬜未开 | — | 虚拟行高耦合+`bind_count` 门禁；popupMatch=false 关虚拟、无障碍降级（语义/焦点节点） |
| F3 | AutoComplete | `auto_complete_` | `examples/kit/auto-complete/` | ⬜未开 | — | — |
| F3 | Mentions | `mentions_` | `examples/kit/mentions/` | ⬜未开 | — | — |
| F3 | Cascader | `cascader_` | `examples/kit/cascader/` | ⬜未开 | — | 懒加载异步（树数据，依赖 E 类 Tree 异步小件） |
| F3 | TreeSelect | `tree_select_` | `examples/kit/tree-select/` | ⬜未开 | — | 依赖 E 类 Tree（勾选联动+异步） |
| F3 | DatePicker | `date_picker_` | `examples/kit/date-picker/` | ⬜未开 | — | 依赖 G4 |
| F3 | TimePicker | `time_picker_` | `examples/kit/time-picker/` | ⬜未开 | — | 依赖 G4 |
| F3 | ColorPicker | `color_picker_` | `examples/kit/color-picker/` | ⬜未开 | — | 依赖 G5 |
| F3 | Upload | `upload_` | `examples/kit/upload/` | ⬜未开 | — | 依赖 G6 |
| F4 | Tooltip | `tooltip_` | `examples/kit/tooltip/` | ⬜未开 | — | 定位底座先行 |
| F4 | Popover | `popover_` | `examples/kit/popover/` | ⬜未开 | — | — |
| F4 | Popconfirm | `popconfirm_` | `examples/kit/popconfirm/` | ⬜未开 | — | — |
| F4 | Dropdown | `dropdown_` | `examples/kit/dropdown/` | ⬜未开 | — | 多级延后 |
| F4 | Menu（弹出态） | `menu_` | `examples/kit/menu/`（内嵌+弹层同一窗分段，弹层挂载另验） | ⬜未开 | — | — |
| F4 | Modal | `modal_` | `examples/kit/modal/` | ⬜未开 | — | 依赖 G1 |
| F4 | Drawer | `drawer_` | `examples/kit/drawer/` | ⬜未开 | — | 依赖 G1 |
| F4 | Message | `message_` | `examples/kit/message/` | ⬜未开 | — | 依赖 G2 |
| F4 | Notification | `notification_` | `examples/kit/notification/` | ⬜未开 | — | 依赖 G2 |
| F4 | Tour | `tour_` | `examples/kit/tour/` | ⬜未开 | — | 依赖 G3 |
| F5 | Layout | `layout_` | `examples/kit/layout/` | ⬜未开 | — | — |
| F5 | Grid | `grid_` | `examples/kit/grid/` | ⬜未开 | — | — |
| F5 | Flex | `flex_` | `examples/kit/flex/` | ⬜未开 | — | — |
| F5 | Space | `space_` | `examples/kit/space/` | ⬜未开 | — | — |
| F5 | Splitter | `splitter_` | `examples/kit/splitter/` | ⬜未开 | — | 拖拽分栏 |
| F5 | Affix | `affix_` | `examples/kit/affix/` | ⬜未开 | — | 滚动宿主链路（与 Anchor/表头 sticky 共用，见 Table） |
| F5 | Anchor | `anchor_` | `examples/kit/anchor/` | ⬜未开 | — | 同上滚动宿主链路 |
| F5 | Breadcrumb | `breadcrumb_` | `examples/kit/breadcrumb/` | ⬜未开 | — | — |
| F5 | Pagination | `pagination_` | `examples/kit/pagination/` | ⬜未开 | — | — |
| F5 | Steps | `steps_` | `examples/kit/steps/` | ⬜未开 | — | — |
| F5 | Tabs | `tabs_` | `examples/kit/tabs/` | ⬜未开 | — | 滑动线+溢出 |
| F5 | Calendar | `calendar_` | `examples/kit/calendar/` | ⬜未开 | — | 依赖 G4 |
| F5 | Table | `table_` | `examples/kit/table/` | ⬜未开 | — | 标准包法+虚拟；sticky 与 Affix/Anchor 共滚动宿主链路 |
| F5 | List | `list_` | `examples/kit/list/` | ⬜未开 | — | — |
| F5 | Tree | `tree_` | `examples/kit/tree/` | ⬜未开 | — | 勾选拖拽虚拟 |
| F5 | Transfer | `transfer_` | `examples/kit/transfer/` | ⬜未开 | — | — |
| F5 | Collapse | `collapse_` | `examples/kit/collapse/` | ⬜未开 | — | 高度动画 |
| F5 | Carousel | `carousel_` | `examples/kit/carousel/` | ⬜未开 | — | 定时切先行 |
| F5 | Spin | `spin_` | `examples/kit/spin/` | ⬜未开 | — | — |
| F5 | Skeleton | `skeleton_` | `examples/kit/skeleton/` | ⬜未开 | — | — |
| F5 | Watermark | `watermark_` | `examples/kit/watermark/` | ⬜未开 | — | 平铺+守卫 |
| F5 | Progress | `progress_` | `examples/kit/progress/` | ⬜未开 | — | — |
| F5 | Masonry | `masonry_` | `examples/kit/masonry/` | ⬜未开 | — | 瀑布分配 |
| F5 | Form（联调） | `form_` | `examples/kit/form/` | ⬜未开 | — | 校验时机+联动 |
| F1 | QRCode | `qrcode_` | `examples/kit/qr-code/` | ⬜未开 | — | 依赖 G7 编码库（G7 无独立消费窗，随本行验收） |
| F5 | BorderBeam（自有扩展） | `border_beam_` | `examples/kit/border-beam/` | ⬜未开 | — | 自有 Token，不占 antd 对齐口 |
| F6 | Util（无 UI） | —（不进 kit，按类型对照） | —（无窗，单测即证据） | ⬜未开 | — | 纯函数移植 |
| F6 | ConfigProvider | `config_provider_` | `examples/kit/config-provider/` | ⬜未开 | — | Ctx 6 件 |
| F6 | App | `app_` | `examples/kit/app/` | ⬜未开 | — | 依赖 G1/G2 |
| F6 | Theme | `theme_` | `examples/kit/theme/` | ⬜未开 | — | 换肤 |
| F6 | Locale | `locale_` | `examples/kit/locale/` | ⬜未开 | — | 文案表 |

## 3. G1–G7 大件（与 F0 并行，不挡小组件）

| 大件 | 源码证据 | 状态 | 验证 commit | 备注 |
| --- | --- | --- | --- | --- |
| G1 弹窗宿主 | `ui/kit/modal_host_*.go` + `examples/kit/modal-host/`（Modal/Drawer 接入待 F4） | 🟨旧制已绿 | 本次提交 | 栈1000/1010/1020+单关保序+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800 |
| G2 消息队列 | `ui/kit/notice_queue_*.go` + `examples/kit/notice-queue/`（Message/Notification 接入待 F4） | 🟨旧制已绿 | 本次提交 | 顶8/宽384/角24+maxCount丢最旧+同key更新+悬停冻结+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800（占位结构已确认，最终像素待F4） |
| G3 漫游打洞 | `ui/kit/tour_mask_*.go` + `examples/kit/tour-mask/`（Tour 接入待 F4） | 🟨旧制已绿 | 本次提交 | 洞跟目标+gap6/r2+面板520/z1001+受控current+mask关仍绘洞+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800（占位结构已确认，最终像素待F4） |
| G4 日期引擎 | `ui/kit/date_engine_*.go` + `examples/kit/date-engine/`（DatePicker/Calendar 接入待 F3/F5） | 🟨旧制已绿 | 本次提交 | 闰年周起始全对+多格式首个展示+佛历+disabled矩阵+Range排序+多选+预设函数+受控面板+可换实现；真窗第二跑3/3+Golden 0+resize回1200x800 |
| G5 颜色模型 | `ui/kit/color_model_*.go` + `examples/kit/color-model/`（ColorPicker 接入待 F3） | 🟨旧制已绿 | 本次提交 | HSB来回±1+受控对象精度+拖中回调松手提交+渐变stops排序+三开关+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800（占位结构已确认，最终像素待F3） |
| G8 动图 | `ui/kit/anim_image_*.go` + `examples/kit/anim-image/`（Image/Carousel 接入待后续） | 🟨旧制已绿 | 本次提交 | `BuildAnimatedImage` 装配（解码器所有权交 `RenderImage`，Paint 期推进 D19）；状态机 Tick 返回「是否继续驱动」（播完/暂停/未挂树/减弱动效自停自摘）+ NextWake 睡眠截止；循环按容器真值不改写；真窗三卡三循环档（keep 无限/prev 2 轮/once 单播），auto-only 5s：逻辑 keep 推进+once 自停末帧、像素暖色 3/3、金图三连 0.0000%（401920px 冻结帧位）、fps 57.6 p95 18.6 正常关闭 |
| G6 上传语义 | `ui/kit/upload_*.go` + `examples/kit/upload/`（Upload 接入待 F3） | 🟨旧制已绿 | 本次提交 | uid补齐+LIST_IGNORE+beforeUpload三返回+受控忽略+maxCount替换截断+默认Tick渐进+业务三回调+宿主三件+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800 |
| G7 二维码编码库 | `ui/kit/qrcode_*.go` + `examples/kit/qrcode/`（QRCode 接入待 F5） | 🟨旧制已绿 | 本次提交 | skip2纯Go后端可换+白边剥离绘制层加+boost自动抬升+M升H实数+四态cover+刷新一次+静态吃主题；真窗第二跑3/3+Golden 0+resize回1200x800 |

## 4. 新会话定位流程（照做就不丢）

1. 读本表，看到哪行不是 ⬜。
2. 跑源码对照三条命令，抽查该行证据文件真存在、单测真绿。
3. 报出“已完成到哪、下一项是什么”，等用户确认再动手。
4. 完成一项就更新本表同行（状态+验证 commit），同一批提交。

## 4.5 跨线问题登记（归位纪律：非本线问题记此，切对应线解决后回填）

| # | 问题 | 证据链 | 归属线 | 状态 |
| --- | --- | --- | --- | --- |
| K1 | **呈现通道系统性洞（2026-11-21 终态定稿）**：①新窗首帧 idle 空计划→0 present→排帧链饿死→**窗口不显示**（divider `go run` 实报，用户确认）；②滚动偏移变化→呈现帧**纯黑**（RetainedSnapshot=1200×800 纯黑 PNG 实证，强制重绘快照却有完整内容——**呈现路径与内容录制路径分裂**）。另修复两个伴生 bug：divider main.go 重写丢失 `_ "render/gpu"` 注册（无 GPU 后端→永不呈现，已修）；示例目录 6 个死锁僵尸进程（SIGTERM 无效，强制清理后显存回到 4MiB）。**L0 首呈门禁已建**（uitest.RunReal: presents≥1 否则硬失败） | 最小复现：①纯色盒 400×300/1200×800 窗 → frames=1 presents=0（确定×3）；②wheel 注入 → PageScrollY 388 变化确认、presents 2→6、RetainedSnapshot 前后**字节级相同（纯黑）**、强制重绘快照同窗有完整内容；③二分：HEAD 提交态 presents=1 ×2 vs 同源码副本 presents=0 ×3（时序竞态） | 渲染/嵌入线（present/retained-packet 路径：为什么常规呈现帧内容为空——walkPresentTree 非强制的 needs-paint 判定对首帧/滚动脏的覆盖） | 🔴 未修——**调试必须迁隔离嵌套环境**（真桌面经今日几十窗已状态退化：HEAD 二进制亦开始挂死，真机继续测违反桌面安全红线）；L0 门禁保持诚实红，修复后回绿 |

## 5. 轮次记录（DEV_MODE 附录模板，每轮一条追加）

```markdown
### 第 N 轮：<Comp> <做了什么>（批次，状态变化）
- **实现**：新增/修复了什么（API、视觉、交互逐条）
- **spec**：用例从 X 例 → Y 例（分区×数量）
- **性能**：mount __ms / 首帧 __ms / 稳态 __ms / 重绘 __ms（达标情况）
- **坑与教训**：踩了什么坑、根因、修法（供规则注册表增补）
- **未做（如实标注）**：____
- **提交**：[<Comp>] 提交号
```

### 模式换代记录（2026-11-21）

- 开发模式规范收编为 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md)（唯一干法真源）；master plan 流程章替换为指向 DEV_MODE；SPEC_PRIMITIVES 换代为断言集 v2 映射表（`pixel:(x,y)` 绝对坐标废弃、golden 退役一次性存档）。
- 官方完整形态机器盘点落地：`spectools ingest`（API 2119 / demo 1125 / 选择器 2538 / token 806 / 测试用例 3074 / 动效 85 / 语义节点 258），作为对标卡底稿与双向对账基准（018ee345；**当期落盘的 72 份 official.json 已于收敛删除，改即时提取——示例目录唯一验收文件=spec.json**）。
- **阶段 0 文档换代完成**（8642ef94）；**阶段 1 缺口基建完成**（0034298b + 1993a805）：锚机制（交互/被动/index 三件套）、断言集 v2（十五类+扫描线+色占比）、audit 执行器核心（模板/内置清理/证据帧/退出码=失败数）、全量回归脚本（双车道+真窗红线门只认显式 opt-in）、G 系列生成器、locale 机制层（antd zh_CN/en_US 文案镜像）、8 条缓动 token 黄金值。
- 阶段 1 遗留归位：dark/compact seed 派生归独立轮（主题引擎改动+§6 全量回归）；divider spec.json 遗留 performance 块随阶段 2 spec v2 重做处置。
- 阶段 2 试点重认证（divider spec v2 + 真窗 Driver 接线）开工。
- **状态图例换代（2026-11-21）**：`✅已签字` 退役——标绿 = 自动验收齐（spec v2 + `--audit` failed=0 + 数值指纹基线对账，零签字）；旧制全绿行改 `🟨旧制已绿`，按 DEV_MODE 重认证后改 `🟩`；Divider v2 试点按真况改 `🟡进行中`（真窗 1 例诚实红被 K1 阻塞）。`F0_SIGNOFF.md` 同批删除（签字单随签字制退役，缺口记账留本表 F0-6 备注）。
