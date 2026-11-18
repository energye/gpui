# examples/kit/hello — UI kit 最小使用样板

只用 `ui/kit` + `ui/theme`（主题数据）：创建应用、开一扇窗、用内置组件、写一个 StatefulWidget。
不出现 `platform` / `embedder` / `rendering` / `scheduler`。

## 运行

```bash
export WGPU_NATIVE_PATH=$PWD/lib/libwgpu_native.so LD_LIBRARY_PATH=$PWD/lib

# 常驻，关窗退出
go run ./examples/kit/hello

# 5 秒自检：3 次点击 + 一次 resize 回基线 + 切暗色主题
GPUI_SNAPSHOT=tmp/hello_auto.png go run ./examples/kit/hello -auto-only

# 定时退出（正常关闭流程）
RUN_SECONDS=5 go run ./examples/kit/hello

# 3 秒后保存最终帧
GPUI_SNAPSHOT=tmp/hello.png RUN_SECONDS=3 go run ./examples/kit/hello
```

## 窗内是什么

| 段 | 内容 | 应该看到 |
| --- | --- | --- |
| 标题 | `Hello gpui` | 32px 深色标题 |
| 说明 | 只 import ui/kit… | 14px 次级文字 |
| 点击卡片 | `点击 +1（当前 N）` | 点一下计数 N+1；有边框圆角卡片 |
| 主题链接 | `切换主题（当前 default/dark）` | 点一下全窗切默认/暗色 |
| 底部提示 | 改窗口大小… | 内容保持居中，回 800×600 不错位 |

## 截图

- `testdata/hello_default.png`：默认主题、计数 0。
- `testdata/hello_dark.png`：auto-only 结束帧（计数 3、暗色、回 800×600）。

## auto-only

`-auto-only` 只做确定性演示：三次 `State.SetState`、一次 700×500→800×600 resize、一次主题切换；不注入鼠标事件。
真实点击/悬停由常驻窗人工验收（单窗、正常关闭）。
