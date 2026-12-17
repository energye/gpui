# 优化规则汇总（聚合索引 + 内存专项实操）

> 地位：**优化/性能规则的聚合索引**——把散落在 AGENTS 与 DEV_MODE 的优化规则汇到一处并链接到真源（**定义不在此处**，冲突以被链接真源为准）；另含 2026-12 内存整改轮沉淀的**内存专项实操口径**（此部分为本页唯一真源）。
> 权威级：规则条文以链接真源为准；内存专项实操口径以本文为准。
> 更新触发：AGENTS / DEV_MODE 中优化条文变化、新增一轮内存整改并沉淀新口径。

## 1. 真源地图（优化相关条文在哪）

| 主题 | 真源（定义处） | 一句话 |
| --- | --- | --- |
| 动手门槛（先证明再动手） | [AGENTS.md](../../AGENTS.md) §动手修门槛 | 复现结果（步骤+数据+行号）+ 标准方案（成熟库/真源），缺一不动手 |
| 性能阈值 / 编码红线 / 病态处置 | [COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) §11 | 四阈值 + 六条编码红线 + 隔离复现→梯度对照→算法级修复→三证 |
| 性能红线（合入项） | [AGENTS.md](../../AGENTS.md) §性能红线 | 首帧/滚动帧率/单帧显存超了不合入；功能越多越卡是回归 |
| 渲染层对齐与复用 | [AGENTS.md](../../AGENTS.md) §实现和修复流程纪律 | 统一对齐 Skia / Flutter；优先复用；存量不对齐要重构 |
| 收敛 / 删除依据 | [AGENTS.md](../../AGENTS.md) §能力存留与删除依据 | 只删重复副本与三支柱外死代码；零消费者也保留 |
| 渲染分层归位 | [AGENTS.md](../../AGENTS.md) §渲染分层归位 | 通用图形算法放 render；组件专属归组件；第三方库优先 |
| 后端解耦 / 资源账本 | [AGENTS.md](../../AGENTS.md) §渲染层后端解耦 §资源谁建谁放 | render 不写具体后端类型；VRAM 账本双端记账 |
| 节点录制覆盖 | [AGENTS.md](../../AGENTS.md) §节点录制覆盖 | 新 RenderObject 必须 Record/Volatile/structural 三选一 |
| 每轮开工/收工检查单 | [COMPONENT_DEV_MODE.md](./COMPONENT_DEV_MODE.md) §2.3.2 | 六类轮次、用例先红、冗余复盘、根因层、更优解检索、四必填块 |
| 内存整改轮记录 | [HISTORY.md](./HISTORY.md)（2026-12-17 三节） | 已修项、实测前后数字、剩余项登记 |

## 2. 优化通用流程（每项都按此走）

1. **先复现**：最小可复现（headless 脚本 / 计数器 / pprof 快照），拿到「改前」实测数字与文件行号；没有复现不动手。
2. **量化收益**：同口径、同机器、改前改后各跑一次；不止看启动峰值，稳态看 120s 斜坡（`ProcessTracker` 口径）。
3. **算法级修复**：优先改算法/结构（如单字面解析、零拷贝视图、显式生命周期），不调参掩盖（DEV_MODE §11.3）。
4. **三证齐全**：视觉/语义不回归 + 性能/内存达标 + 全窗回归绿；新增回归测试**先红后绿**。
5. **归位与留痕**：修在能力所在层；未做的如实写进轮次记录「未做（如实标注）」，不许口头记（AGENTS §新问题归位）。

## 3. 内存专项实操口径（本页真源）

### 3.1 测量口径（拆开看，别看一个总数）

| 口径 | 怎么读 | 用途 |
| --- | --- | --- |
| RSS / PSS | `/proc/<pid>/smaps_rollup`、`smaps` 分映射 | 进程总占用；PSS 区分共享/私有 |
| 匿名页 vs 文件页 | `Anonymous` / `Private_Dirty` vs `Private_Clean` / 文件映射 | 文件页（字体 mmap、驱动 .so）可回收可共享；匿名页才是真持有 |
| Go 堆存活 vs 映射 | `GODEBUG=gctrace=1`、`pprof -inuse_space` | 存活堆 × ~2 = 映射（GOGC 余量） |
| 分配峰值 | `pprof -alloc_space`、`runtime.MemStats.TotalAlloc` | 抓「一次分配很大但存活小」的瞬时尖峰 |
| 驱动/环境占用 | smaps 里的 `libLLVM`、`libnvidia-*`、`libvulkan_*` | 分清代码问题与环境问题，别把环境当缺陷 |

**口径纪律**：比较必须同口径——同一窗、同一后端（native / `GPUI_BACKEND=go`）、同一测量方式；用不同程序测出的数字不能直接相加（2026-12 轮就因「独立小程序测链」与「真窗 profile」混用高估过一次，已修正）。

### 3.2 常见根因模式（按出现频率）

1. **一次性解析整集合 / 整文件**：TTC 把 10 个字面全解析、CSD 标题栏 `os.ReadFile` 整份读进堆 → 用 `NewLoaders` 取单字面、用 `ParseReaderAt`/mmap 惰性读。
2. **从 mmap 复制表进堆**：go-text `findTableBuffer` 把整张 CFF 表拷进堆 → 显式 opt-in 的零拷贝视图（`ViewTables()`）；注意把返回切片当写缓冲复用的调用方（`Describe`/`fontscan`）必须留在复制路径。
3. **临时对象不关闭**：`render.NewContext` 在 filter 缓存未命中分支创建后从不 `Close()` → `registerGPUContext` 强引用常驻；补 `Close()` 并加 `GPUContextCount` 回归断言。
4. **CPU-only 路径漏门**：`GOGPU_RENDER_MODE=cpu` 下仍经 accelerator 上传掩码，惰性打开 Vulkan 设备 → 在 `gpuPathAvailable`/掩码同步处补 CPU-only 门。
5. **设备换绑丢释放**：`SetDeviceProvider` 换绑自建设备时 `releaseOwnedDevice` 传了 false → 按新旧设备是否同一实例决定释放。
6. **预热整条 fallback 链**：把从不被选中的字重档也 `NewFont` → 收益小（实测 ~0.4MB），不为它单独改逻辑。
7. **缓存/池无上限或无清理**：`FilterResultCache` 无字节上限、`fieldCache`/`maskR8.planes` 关闭不清 → 先量化再决定，量不出来不动。

### 3.3 判定「正向通用」的三条

1. 同一命令、同一机器、改前改后各跑一次，差值可重复；
2. 至少两个不同内容的窗 + native/go 两个后端都改善（只在一个窗/一个后端变好不算通用）；
3. 全仓 `go build ./...` 绿 + headless 92 窗回归 `pass=true` + 相关包单测不回归（既有红须与基线逐项对照）。

### 3.4 已验证的陷阱

- **零拷贝前先审计写路径**：把 `RawTable` 返回切片当 dst 复用的调用方（`font.Describe`、`fontscan/footprint.go`）会向只读 mmap 写 → 必须显式 opt-in（`ViewTables()`），不能默认开启。
- **递归里的 `defer`**：`compositeWalk` 递归内 `defer tmp.Close()` 会拖到整棵子树遍历结束 → 改「用完立即 Close」。
- **计时类测试会被后台编译干扰**：跑整包时并发 `go build` 会拉高 `TestCaretBuild_NoQuadratic` / `V4 1e6 击键` 计时；对照基线重跑单独验证。
- **测试夹具要保活**：用 `runtime.KeepAlive` 固定被测对象，否则 GC 后测出 0 的假象。

## 4. 已修与剩余（链接 HISTORY）

- 已修：`a06c0327`（字体链 4 项 + CPU-only 门 + 设备释放）、`70325177`（filter 缓存未命中临时 Context 泄漏）、`45c38f77`（go-text 轮廓表惰性解析：wqy 常驻 13.0→1.3MB、默认字体链 8.7→4.3MB）、`532f9753`（go-text extentsCache 稀疏化：默认字体链 4.3→2.9MB）、`4e025eec`（hint 层 CFF 索引紧凑化：CJK CFF 首次解析 2.71MB→0.01MB、CFF2 0.75MB→0.01MB）、`[引擎] go-text HVAR/VVAR 惰性解析`（NotoSansSC-VF 构造增量 1.39→0.46MB）。
- 剩余（已登记）：`f9069bde` 未完成项——warmHbFonts ~0.43MB 不做、5 项未量化卫生项（未复现为可见内存增长，先量再定）。


## 6. 代码质量整改台账（可读性 / 扩展性，2026-12-17 立项）

> 来源：2026-12-17 两轮代码审查（可读性/扩展性 + 渲染引擎与双 GPU 后端实现）。按 §2 流程逐项开工：**先复现量化 → 修复 → 三证齐全 → 留痕**；每项过「冗余复盘 / 根因与修复层 / 方案取舍 / 完美形态四象限」四必填块。
> 状态图例：⬜未开 / 🟡进行中 / 🟩已收口（门禁全绿 + 记录入 HISTORY）/ ⏸不做（写明理由）。

| ID | 问题（现象） | 证据（file:line / 实测） | 验收判据 | 优先级 | 状态 |
| --- | --- | --- | --- | --- | --- |
| Q1 | 文档注释整块重复（复制粘贴残留） | 521 个重复 doc 块 / 67 文件；样例 `render/context_layer_pass.go:35,64,120,151,185,215,287`（`Push`/`Pop`/`Identity` 等注释重复 2×）、`render/context_style.go:28-347`（18 处）、`gpu/gwgpu/gles/command_encoder.go`（31 处）、`gpu/webgpu/device_convert.go`（18 处）；0 个含 `//go:`/`nolint` 指令 | 重复块 521→0；`go build ./...` 绿；headless 92 窗回归绿；无行为变化（纯注释） | P0 | 🟩 |
| Q2 | 内部批次编号（P0/R7/batch 1d/M7）混入公开代码注释 | 595 处（`render/*.go` + `render/internal/gpu/*.go` + `gpu/gwgpu/gles/*.go` + `gpu/rwgpu/*.go`）；样例 `render/blendmode.go:21` `(P2.4e)`、`render/budget.go:15` `P2.4b 预算统一`、`render/canvas.go:68` `(P3.7 batch 1d)` | 公开代码注释内不再出现内部批次编号（改为行为描述或删）；门禁同 Q1 | P1 | 🟩 |
| Q3 | 调试打印残留（裸 `fmt.Fprintf(os.Stderr, ...)` 与 slog 体系并存） | 37 处（非 example/test）：`render/present_frame.go` 13、`render/internal/gpu/render_session.go` 8、`render/present_swapchain.go` 4、`render/present_construct.go` 4、`render/internal/gpu/gpu_render_context.go` 2、`render/paragraph.go:313` 1、`render/context_gpu.go:661` 1、`render/p43_timing.go` 1、`render/internal/gpu/p43_timing.go` 1；`render/logger.go` 已有 slog 体系；无测试依赖这些输出 | 调试输出统一走 `render.Logger()`（debug 级别）或删除；无裸 `os.Stderr` 调试打印；门禁同 Q1 | P1 | 🟩 |
| Q4 | GLES 后端 Linux/Windows 平台孪生文件整文件复制 | `gpu/gwgpu/gles` 7 对（`device`/`queue`/`adapter`/`api`/`resource`/`init`/`adapter_context`）：同名函数 96 个，其中 48 个字节级完全相同（`device.go` 52 个中 32 个相同；`queue` 11 中 6；`adapter` 8 中 7）；`_linux.go` 合计 3528 行；差异函数在扩大（`CreateQuerySet` 45 vs 6 行） | 共享函数抽到无 build tag 的公共文件；两平台文件只剩真实平台差异；`GOOS=windows go build ./gpu/...` + linux 构建与测试均绿 | P1 | 🟩 |
| Q5 | 组件层两套上下文并存混用（`BuildContext` 访问器 vs `ScopeCtx()` 投影） | `ui/kit/build_context.go:33` 七个访问器（Theme/Size/Disabled/Dir/Motion/Locale/Face）+ `ScopeCtx()`；`ui/kit/*.go` 中 `ctx.Theme()/Dir()/Disabled()...` 152 处 vs `ctx.ScopeCtx().xxx` 17 处；同函数并存样例 `ui/kit/alert_widget.go:198`（一行两次 `ctx.ScopeCtx().Motion`） | 二选一收口（保留单一出口或单一结构体）；全组件门禁 + 全窗回归绿 | P2 | 🟩 |
| Q6 | GPU 能力探测分散（`*Aware` 可选接口 + 散落类型断言） | `render/*.go` 12 个 `*Aware` 接口（`MSAAAware`/`MaskAware`/`ClipAware`/`RRectClipAware`/`PathClipAware`/`LCDLayoutAware`/`AdapterAware`/`ComputePipelineAware`/`PipelineModeAware`/`ForceSDFAware`/`DeviceProviderAware`/`GPURenderContextProvider`）+ 13 处 `.(interface{...})` 断言；`hal` 另有 `MaxStagingBufferSizer`/`CrossThreadTextureWriter`/`PixelPresenter` 等 8 个可选接口 | 能力清单成文（`hal` 契约文档/能力表），可选能力尽量收口到接口；新增后端可按清单核对不漏项；门禁绿 | P2 | ⬜ |
| Q7 | 渲染层 CPU/GPU 双轨判定散落 | `render/*.go`：`Accelerator()` 48 处 + `gpuCtxOps()` 71 处 + `gpuPathAvailable()/CPUOnlyMode()/c.cpuOnly` 41 处；每个绘制方法各自判断走 GPU 还是 CPU | 收口成单一入口（如 `c.gpuOps()` 优先每-context 回退全局）；行为不变；`render` 包测试 + 回归绿 | P2 | ⬜ |
| Q8 | `render.Context` 字段与公开面过大、职责混装 | `render/context.go` 96 个字段 / 结构体 242 行；`render.Context` 公开方法 253 个（20+ 个 `context_*.go`） | 字段按职责内嵌分组（state/transform/layer/mask/damage/diag）；公开 API 不变；门禁绿 | P3 | ⬜ |
| Q9 | god file / 超长函数 | >200 行函数 91 个：`render/internal/gpu/filter_gpu_graph.go:1038` 728 行、`ui/embedder/pipeline_app.go:1460` 692 行、`ui/scene/textured.go:1590` 616 行、`render/internal/gpu/gpu_render_context.go:3084` 565 行、`render/internal/gpu/render_session.go:1884` 449 行、`render/context_layer_stack.go:215` 350 行、`render/text/hint/cffcs.go:229` 399 行；`render_session.go` 7792 行 164 函数、`gpu_render_context.go` 5255 行 145 函数 | 按职责拆文件/抽私有子函数；同包拆分零 API 变化；门禁绿 | P3 | ⬜ |
| Q10 | 后端实现契约无成文真源（锁模型/线程归属/销毁语义两套） | `gpu/rwgpu` 全局锁 `gpuMu` 32 处（`gpu/rwgpu/buffer.go:145` 等）；`gpu/gwgpu/gles` 每上下文锁 + `runtime.LockOSThread` + `MakeCurrent`（`gpu/gwgpu/gles/adapter_context.go:156`，`.Lock()` 51 处）；`hal.Device` 48 方法两后端覆盖不同（`gles` 142/150 hal 方法、`rwgpu` 58/150，缺 `Destroy*` 因引用计数） | `gpu/hal/doc.go` 增「后端实现契约」一节（锁/线程/销毁/错误），两后端逐项核对；纯文档零行为变化 | P2 | 🟩 |
| Q11 | 组件实现风格两套混用 + `Normalize()` 仪式样板 | 79 个 State `Build` 返回 `Widget` vs 40 个文件 `return renderObjectWidget{...}`（instance 式，61 个 `*Instance`）；`ScopeCtx().Normalize()` 79 处；`ui/kit/widget.go:27` `type Widget interface{}` + `element.go` type switch/reflect | 在 `ARCHITECTURE.md` 写明两种模式判据并在组件文件头标注模式；`Normalize` 样板可收口；门禁绿 | P3 | ⬜ |
| Q12 | 两后端各自维护转换层 | `gpu/rwgpu/convert.go` 333 行 + `enums.go` 573 行 + `gputypes_aliases.go` 378 行；`gpu/webgpu/device_convert.go` 592 行；同一 hal 枚举在两处各自映射 | 转换单点化并核对两后端映射同义；门禁绿 | P3 | ⬜ |

**执行顺序**：Q1 → Q2 → Q3（纯清理、零行为、风险最低）→ Q4（GLES 孪生合并）→ Q10（后端契约文档）→ Q5/Q6/Q7 → Q8/Q9/Q11/Q12。
**每项收工门**：`go build ./...` + 相关包测试 + headless 92 窗回归（触及引擎/共享件时补双后端真窗回归）+ `tools/roundgate.sh`/`tools/dockey.sh` 退出 0 + HISTORY 四必填轮次记录。

## 5. 变更同步

- 本页只聚合 + 管内存专项 + 代码质量整改台账（§6）；规则定义变化时只改真源，本页只改链接。
- 代码质量整改（§6）：开工/收口时更新本表状态列；收口项在 [HISTORY.md](./HISTORY.md) 追加四必填轮次记录。
- 新增一轮内存整改后：更新 §4 的已修/剩余清单，并在 [HISTORY.md](./HISTORY.md) 追加四必填轮次记录；`roundgate.sh`/`dockey.sh` 须退出 0。
