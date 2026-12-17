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

## 5. 变更同步

- 本页只聚合 + 管内存专项；规则定义变化时只改真源，本页只改链接。
- 新增一轮内存整改后：更新 §4 的已修/剩余清单，并在 [HISTORY.md](./HISTORY.md) 追加四必填轮次记录；`roundgate.sh`/`dockey.sh` 须退出 0。
