# examples/kit/divider — F1 Divider 真窗

8 个非 debug 官方 demo（horizontal / with-text / size / plain / vertical /
customize-style / variant / style-class）一窗展示；`component-token` debug 不进窗。
白底整窗、无壳、无 HUD；内容超出视口用滚轮/拖拽滚动。

## 运行

```bash
export WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so LD_LIBRARY_PATH=$PWD/lib

# 常驻人工看
go run ./examples/kit/divider

# 6 秒自检（逻辑探针 + 像素 + Golden + 静置帧门禁）
go run ./examples/kit/divider -auto-only

# 双后端 Golden
GPUI_BACKEND=go go run ./examples/kit/divider -auto-only
```

首播基线（人工过目后执行一次）：

```bash
GPUI_ACCEPT_GOLDEN=1 go run ./examples/kit/divider -auto-only
GPUI_BACKEND=go GPUI_ACCEPT_GOLDEN=1 go run ./examples/kit/divider -auto-only
```

三主题截图：

```bash
THEME=default GPUI_SNAPSHOT=$PWD/examples/kit/divider/testdata/showcase_divider_theme_default.png RUN_SECONDS=3 go run ./examples/kit/divider
THEME=dark    GPUI_SNAPSHOT=$PWD/examples/kit/divider/testdata/showcase_divider_theme_dark.png    RUN_SECONDS=3 go run ./examples/kit/divider
THEME=compact GPUI_SNAPSHOT=$PWD/examples/kit/divider/testdata/showcase_divider_theme_compact.png RUN_SECONDS=3 go run ./examples/kit/divider
```

## 段 / 探针 / 效果对照

| 段 | 逻辑探针 | 应该看到 |
| --- | --- | --- |
| 水平分割线 | `plain_height` `plain_line` | 实线 24px 上下边距，第二条虚线 |
| 带文字的分割线 | `with_text_height` `with_text_rails` `with_text_start` | 左/中/右三种标题；content margin 0 / 50px 生效 |
| 设置分割线的间距大小 | `size_small/medium/large` | 三档上下间距 8 / 16 / 24 |
| 分割文字使用正文样式 | `plain_title` | 标题 14px、常规字重、正文色 |
| 垂直分割线 | `vertical_size` | 行内 17×12.6，左右 8px 间距 |
| 样式自定义 | `styles_line` `customize_height` | 绿色 2px 线、虚线、垂直 60 高、根底色 |
| 变体 | `variant_solid/dashed/dotted` | 实线/虚线/点线可区分 |
| 自定义语义结构的样式和类 | `styles_line` | root/rail/content 覆盖生效；classNames 结构可挂载 |
| 全窗 | `pixels` `title_ink` `golden` | 线色 240/240/240、标题有墨、双后端 Golden 0.0000% |
| 静置 1s | `idle_frames` `idle_presents` `idle_schedules` | 三项全 0；非 0 即 `ok:false` 退出 1 |

无障碍：`a11y_name`（有 AriaLabel → separator + 名字）与 `a11y_decorative`
（无名字 → 不出现在语义树）；Divider 不抢焦点。

## 证据

- 快照：`testdata/showcase_divider.png`
- native 基线：`testdata/showcase_divider_base.png`
- GL 基线：`testdata/showcase_divider_base_go.png`
- 三主题：`testdata/showcase_divider_theme_{default,dark,compact}.png`
- 渲染策略：application pipeline 默认 retained；静态窗不常开 60Hz；指标只进 JSON。

## 组件源码

`ui/kit/divider_{props,state,render,theme,widget}.go`；无状态（无 SetState/Ticker），
只走 prim/behavior/scope/theme；绑定契约 `scope.Attach` + `DividerSubscribedAspects`。
