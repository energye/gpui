# kit/typography — G7 Typography 真窗（P6 无壳迁移）

官方 §2.4 非 debug 10 例一窗摆完（P0 8 例 + P1 后缀/表格同窗），三证据门禁。

## 窗形态

- KIT 无壳：白底整窗，无 HUD/legend；`kit.App/Window` 创建，`ScrollView + Stack + Positioned` 摆位。
- 两列八卡：basic / title / decor / ellipsis / middle / copy-edit / suffix / table。
- 迁移后示例只 import `ui/kit` 与 `ui/theme`（`render/gpu` 仅做后端注册）。

## 证据

- 逻辑探针 11 项：copy_ok / edit_ok / edit_cancel_ok / title_ladder / body_14 / 六卡墨量 ink_*（≥60px）。
- 像素断言：六卡文字墨量探针（白底差 >24/255 计墨）。
- Golden：`testdata/showcase_typography_base.png`，全窗 1200×800 = 960000px；
  基线 SHA-256：`7c59094c27d28345b3f3f6c783c134f696140c9bba0e6f87b620b6ce886e9daf`。
- 2026-11-18 用户确认 P6 无壳新基线；旧深色壳基线已移出仓库（留档 `/tmp/typography_golden_pre_p6/`）。
- 门禁：`-auto-only` 5s，11/11 + Golden 0.0000%；第二跑逐位一致。

## 运行

```bash
export WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so LD_LIBRARY_PATH=$PWD/lib
RUN_SECONDS=5 go run ./examples/kit/typography        # 常驻人工
go run ./examples/kit/typography -auto-only            # 5s 门禁
GPUI_ACCEPT_GOLDEN=1 go run ./examples/kit/typography -auto-only  # 重播种（人工过目后）
```

## 迁移说明

- `TypographyProps.MaxWidth` 用于无壳固定列宽下的换行/省略（0 = 不约束）。
- 内容/证据数字未缩：10 例、11 项逻辑/墨量探针、Golden 全窗。
