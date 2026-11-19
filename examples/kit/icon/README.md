# kit/icon — P6 无壳 Icon 示例窗

按 `docs/antd/KIT_WINDOW_STANDARD.md` 白名单实现：窗内只有 Icon、基础布局/装饰容器、静态 `Text` 和滚动视口。

## 覆盖

- 官方 5 个 demo：基本用法 / 多色图标 / 自定义图标 / iconfont.cn / 多资源 iconfont。
- 全量注册表 848 个图标，按官方六分类直接入普通滚动页；不使用虚拟列表。
- 不引入其它组件做包装、分组、提示或装饰。

## 运行

```bash
export WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so LD_LIBRARY_PATH=$PWD/lib
go run ./examples/kit/icon                                   # 常驻人工
go run ./examples/kit/icon -auto-only                        # 5s 静态 Golden 门禁（Spin 冻结）
GPUI_ACCEPT_GOLDEN=1 go run ./examples/kit/icon -auto-only   # 重播种，人工过目
```

## 证据

- 注册表：848。
- Golden：native `testdata/showcase_icon_base.png`、GL `testdata/showcase_icon_base_go.png`；全窗 1200×800 = 960000px，各自 0.0000%。
- native SHA-256：`375b243229d4ded1372dfd39d0e6021b8fef0a91496731c10a6247ed8f7df68b`
- GL SHA-256：`79be0e9f2a6387e25e4310766d1685d1159863122588d5ceced738fffffa4130`
- auto-only 冻结 Spin 保证 Golden 稳定；人工窗仍可看到 Spin 动画。
- 手动运行可滚动查看全部目录；不写 Golden。
- 2026-11-19 交互卡（第二次重播种）：目录卡改 `kit.IconCard`（官方总览页交互：hover 浅蓝底 `ColorPrimaryBg` + 蓝边框/字形/标签，press `ColorPrimaryBgHover`，点击回调）；顺带修正旧组合缺陷——旧 `SizedBox(184,96)+DecoratedBox` 里 DecoratedBox 内容自适应收缩成 ~86×76，边框只画在内容盒上，卡片右/下大片无框白底，kit 卡按声明尺寸画出完整边框（布局槽位不变，行距/字形/标签位置逐位不动）。
- 2026-11-19 rest 组去重（第三次重播种）：`catalogGroups()` 的 `covered` 键口径错误——存 kebab 名（`ic.name`）查 Pascal 基名（`base`），永远查不中，rest 组（网站通用图标）把命名分组的 331 张卡全部重复编入（页面 1173 卡，其中 331 对同图标相邻/远距成对出现，hover 两份实例互相干扰 = 用户截图 2 的成对高亮）。修复后 842 卡每卡恰一实例。双后端重播种 0.0000%，native `1335ae45…` / GL `5a08cd83…`。**人工过目待签**。
- 2026-11-18 重播种：三处前进式差异随新基线入库（① `rotate=180` 修复，旧实现旋转角叠加两次看不出倒置；② 双色默认对齐官方调色板 `#1677ff`/`generate(#1677ff)[0]`=`#e6f4ff`，替代硬编码 `#333`/`#e6e6e6`；③ 32 个官方 `viewBox="0 0 1024 1024"` 图标按官方 viewBox 缩放，旧一律按 896 盒映射导致字形放大出格）。重播种前滚动真窗验证：native/GL 双后端滚轮轻滚+快滚 fling+拖拽+往返 100+ 帧，内容零丢失（视口裁剪坐标修正已在库内，`ui/rendering/flex.go` `cullChild`、`ui/rendering/layer_build.go` `outsideLayerClip` 用绝对内容原点）。
- 旧虚拟列表/tour/hover-select 门禁随旧示例移除；组件 1:1 行为后续按官方规格补齐。
