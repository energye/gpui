# Watermark 水印
> 来源：[Ant Design 6.5.x Watermark](https://ant.design/components/watermark)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：反馈（Feedback）  
> 说明：给页面的某个区域加上水印。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。
>
> **实现状态（2026-11-24 已实现标绿）**：v2 声明式 `ui/kit/watermark_{props,theme,tile,render,state}.go` 已闭环；真窗 `examples/kit/watermark/`（4 官方 demo + API 表 19 行）；四主题双车道 failed=0 + api-audit red=0 + 指纹四主题 Δ=0。印层叠在 children 之上但不吃命中（引擎 `RenderBox` HitTransparent 能力）。挂账 DIFF-001..004（portal/inherit 传导、onRemove、zIndex、外源 URL）。

## 1. 控件外观
### 1.1 基础形态

给页面的某个区域加上水印。

**Watermark** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本 | 复现「基本」视觉与布局 |
| 多行水印 | 复现「多行水印」视觉与布局 |
| 图片水印 | 复现「图片水印」视觉与布局 |
| 自定义配置 | 自定义渲染/插槽外观 |
| Modal 与 Drawer | 复现「Modal 与 Drawer」视觉与布局 |

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `width`

- **说明**：水印的宽度，`content` 的默认值为自身的宽度
- **类型**：number
- **默认值**：120
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `content` | 官方取值 `content` |

#### `height`

- **说明**：水印的高度，`content` 的默认值为自身的高度
- **类型**：number
- **默认值**：64
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `content` | 官方取值 `content` |

#### `zIndex`

- **说明**：追加的水印元素的 z-index
- **类型**：number
- **默认值**：999

#### `rotate`

- **说明**：水印绘制时旋转的角度，单位 °
- **类型**：number
- **默认值**：-22

#### `image`

- **说明**：图片源，优先级高于文字内容
- **类型**：string
- **默认值**：-

#### `inherit`

- **说明**：是否将水印传导给弹出组件如 Modal、Drawer
- **类型**：boolean
- **默认值**：true
- **版本**：5.11.0

#### `onRemove`

- **说明**：水印因 DOM 变更被移除时触发的回调
- **类型**：() => void
- **默认值**：-
- **版本**：6.0.0

#### `content`

- **说明**：水印文字内容
- **类型**：string | [WatermarkText](#watermarktext) | (string | [WatermarkText](#watermarktext))[]
- **默认值**：-
- **版本**：WatermarkText: 6.5.0

#### `font`

- **说明**：文字样式
- **类型**：[Font](#font)
- **默认值**：[Font](#font)

#### `gap`

- **说明**：水印之间的间距
- **类型**：\[number, number\]
- **默认值**：\[100, 100\]

#### `offset`

- **说明**：水印距离容器左上角的偏移量，默认为 `gap/2`
- **类型**：\[number, number\]
- **默认值**：\[gap\[0\]/2, gap\[1\]/2\]

#### `text`

- **说明**：单行文字内容
- **类型**：string
- **默认值**：-
- **版本**：6.5.0

#### `color`

- **说明**：字体颜色
- **类型**：[CanvasFillStrokeStyles.fillStyle](https://developer.mozilla.org/docs/Web/API/CanvasRenderingContext2D/fillStyle)
- **默认值**：rgba(0,0,0,.15)

#### `fontSize`

- **说明**：字体大小
- **类型**：number
- **默认值**：16

#### `fontFamily`

- **说明**：字体类型
- **类型**：string
- **默认值**：sans-serif

#### `fontStyle`

- **说明**：字体样式
- **类型**：`none` | `normal` | `italic` | `oblique`
- **默认值**：normal
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `none` | 官方取值 `none` |
  | `normal` | 官方取值 `normal` |
  | `italic` | 官方取值 `italic` |
  | `oblique` | 官方取值 `oblique` |

#### `textAlign`

- **说明**：指定文本对齐方向
- **类型**：[CanvasTextAlign](https://developer.mozilla.org/docs/Web/API/CanvasRenderingContext2D/textAlign)
- **默认值**：`center`
- **版本**：5.10.0

### 1.4 交互视觉状态（实现检查表）

| 状态 | 要求 |
| --- | --- |
| default | 默认色、边框、阴影符合 token |
| hover | 可交互控件需有悬停反馈 |
| active/pressed | 按下态对比或反馈（若适用） |
| focus | 可见 focus ring，键盘可达 |
| disabled | 降对比 + 禁止交互，布局稳定 |
| loading | 指示器 + 通常阻止重复触发 |
| error/warning | 与 status/Form 语义色一致 |

### 1.5 语义化 DOM 与主题

- 至少区分根容器、内容区、装饰/图标区；浮层再分 popup/mask。

- 颜色、圆角、间距、动效走 Design Token；支持亮暗色与品牌色。

- 动效可关（reduced-motion / 全局 motion、wave 配置）。
---
## 2. 功能
### 2.1 使用场景

- 页面需要添加水印标识版权时使用。
- 适用于防止信息盗用。

### 2.2 核心功能（按官方示例拆解）

1. **基本**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **多行水印**（`multi-line.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **图片水印**（`image.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **自定义配置**（`custom.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **Modal 与 Drawer**（`portal.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.3 行为 API 能力

| API | 能力 | 说明 |
| --- | --- | --- |
| `onRemove` | 移除 | 水印因 DOM 变更被移除时触发的回调 |

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本 | `basic.tsx` | 否 |
| 多行水印 | `multi-line.tsx` | 否 |
| 图片水印 | `image.tsx` | 否 |
| 自定义配置 | `custom.tsx` | 否 |
| Modal 与 Drawer | `portal.tsx` | 否 |
| Table 固定列 | `debug.tsx` | 是 |

### 2.6 FAQ

## FAQ

### 处理异常图片水印 {#faq-invalid-image}

当使用图片水印且图片加载异常时，可以同时添加 `content` 防止水印失效（自 5.2.3 开始支持）。

```typescript jsx

  

```

### 从 5.18.0 版本后，为什么添加了 `overflow: hidden` 样式？ {#faq-overflow-hidden}

在之前版本，用户可以通过开发者工具将容器高度设置为 0 来隐藏水印，为了避免这种情况，我们在容器上添加了 `overflow: hidden` 样式。当容器高度变化时，则内容也一同被隐藏。你可以通过覆盖样式来修改这个行为：

```tsx

```

### 2.7 组合关系

- **依赖等级**：L1（装饰层，不拦截命中）。
- **等谁**：无上游等待；经 `inherit`/`Wrap` 传导给 Modal/Drawer 内容。
- **文件归属**：`ui/kit/watermark/`。
- **组合**：mark 层 HitTransparent，children 可点；图片水印走 host 像素注入。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

通用属性参考：[通用属性](/docs/react/common-props)

> 自 `antd@5.1.0` 版本开始提供该组件。

### Watermark

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| width | 水印的宽度，`content` 的默认值为自身的宽度 | number | 120 | height | 水印的高度，`content` 的默认值为自身的高度 | number | 64 | inherit | 是否将水印传导给弹出组件如 Modal、Drawer | boolean | true | 5.11.0 | × |
| rotate | 水印绘制时，旋转的角度，单位 `°` | number | -22 | zIndex | 追加的水印元素的 z-index | number | 999 | image | 图片源，建议导出 2 倍或 3 倍图，优先级高 (支持 base64 格式) | string | - | content | 水印文字内容 | string \| [WatermarkText](#watermarktext) \| (string \| [WatermarkText](#watermarktext))[] | - | WatermarkText: 6.5.0 | × |
| font | 文字样式 | [Font](#font) | [Font](#font) | gap | 水印之间的间距 | \[number, number\] | \[100, 100\] | offset | 水印距离容器左上角的偏移量，默认为 `gap/2` | \[number, number\] | \[gap\[0\]/2, gap\[1\]/2\] | onRemove | 水印因 DOM 变更被移除时触发的回调 | `() => void` | - | 6.0.0 | × |

### WatermarkText

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| font | 自定义单行文字样式 | [Font](#font) | - | 6.5.0 |
| text | 单行文字内容 | string | - | 6.5.0 |

### Font

| 参数 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| color | 字体颜色 | [CanvasFillStrokeStyles.fillStyle](https://developer.mozilla.org/docs/Web/API/CanvasRenderingContext2D/fillStyle) | rgba(0,0,0,.15) | fontWeight | 字体粗细 | `normal` \| `lighter` \| `bold` \| `bolder` \| number | normal | fontStyle | 字体样式 | `none` \| `normal` \| `italic` \| `oblique` | normal 
### 导入方式

```js
import { Watermark } from 'antd';
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `width` | 水印的宽度，`content` 的默认值为自身的宽度 | number | 120 | — |
| `height` | 水印的高度，`content` 的默认值为自身的高度 | number | 64 | — |
| `inherit` | 是否将水印传导给弹出组件如 Modal、Drawer | boolean | true | 5.11.0 |
| `rotate` | 水印绘制时，旋转的角度，单位 `°` | number | -22 | — |
| `zIndex` | 追加的水印元素的 z-index | number | 999 | — |
| `image` | 图片源，建议导出 2 倍或 3 倍图，优先级高 (支持 base64 格式) | string | - | — |
| `content` | 水印文字内容 | string \| [WatermarkText](#watermarktext) \| (string \| [WatermarkText](#watermarktext))[] | - | WatermarkText: 6.5.0 |
| `font` | 文字样式 | [Font](#font) | [Font](#font) | — |
| `gap` | 水印之间的间距 | \[number, number\] | \[100, 100\] | — |
| `offset` | 水印距离容器左上角的偏移量，默认为 `gap/2` | \[number, number\] | \[gap\[0\]/2, gap\[1\]/2\] | — |
| `onRemove` | 水印因 DOM 变更被移除时触发的回调 | `() => void` | - | 6.0.0 |
| `text` | 单行文字内容 | string | - | 6.5.0 |
| `color` | 字体颜色 | [CanvasFillStrokeStyles.fillStyle](https://developer.mozilla.org/docs/Web/API/CanvasRenderingContext2D/fillStyle) | rgba(0,0,0,.15) | — |
| `fontSize` | 字体大小 | number | 16 | — |
| `fontWeight` | 字体粗细 | `normal` \| `lighter` \| `bold` \| `bolder` \| number | normal | — |
| `fontFamily` | 字体类型 | string | sans-serif | — |
| `fontStyle` | 字体样式 | `none` \| `normal` \| `italic` \| `oblique` | normal | — |
| `textAlign` | 指定文本对齐方向 | [CanvasTextAlign](https://developer.mozilla.org/docs/Web/API/CanvasRenderingContext2D/textAlign) | `center` | 5.10.0 |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Watermark** 的验收清单：

1. **配置面**：覆盖 §6.8 P0+P1 字段（与 §6.8 打架以 §6.8 为准）；P1 必须实现且命名与官网一致。
2. **视觉态**：default / hover / active / focus / disabled / loading。
3. **尺寸态**：small / medium / large（适用者）。
4. **受控/非受控**：value+onChange 与 defaultValue。
5. **数据驱动**：options / items / columns / treeData / fileList 等。
6. **无障碍**：焦点、角色、键盘、读屏。
7. **RTL**：placement / orientation 镜像。
8. **浮层**：z-index、挂载容器、遮挡、滚动。
9. **性能**：虚拟列表、防抖、减少重绘。
10. **主题**：Token 化；支持 reduced-motion。
11. **示例矩阵**：§6.8 P0+P1 示例均需可复现（官方非 debug 一个不少）。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/watermark
- 中文文档：https://ant.design/components/watermark-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/watermark
- 驱动 gpui kit：`watermark`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Watermark** 补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/watermark/`（`index.zh-CN.md` + `style/` + 组件实现）。

### 6.1 对齐级别定义（Watermark）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 展示形态与可选交互（复制/预览/关闭） | Headless / behavior 测试 |
| **L2** | Token / 几何 | 尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Watermark）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7，单测Skip写清平台原因）。  
- 官方 **debug** 示例不验收（仅参考）。  

> 控件说明：给页面的某个区域加上水印。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`）。实现优先 Token；下表为回落常量（与 `components/watermark` + `useClips` 对齐）。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| rotate 默认 | **-22**° | API |
| gap 默认 | **\[100, 100\]** | API |
| offset 默认 | **gap/2**（各轴） | API |
| mark 默认宽（image / 显式） | **120** | API `width` |
| mark 默认高（image / 显式） | **64** | API `height` |
| 文字 mark 宽/高 | 随 content 度量（未 Set width/height） | measureText |
| fontSize | **16** | `fontSizeLG` / Font |
| 多行行距 FontGap | **3** | `useClips.FontGap` |
| zIndex 默认 | **9**（kit paint 序，对应 antd 文档 999 / `zIndexPopupBase-1`） | API |
| 容器 | `position: relative` + 裁剪于自身盒 | 实现 |

> 水印为装饰层，**无** controlHeight / focus ring / 圆角控件 chrome 主路径。

#### 6.2.2 颜色 Token（语义）

| 用途 | Token / 默认 | 备注 |
| --- | --- | --- |
| 水印字色 | `Font.color` → 回落 **rgba(0,0,0,.15)**（antd `colorFill` 系） | 禁止硬编码品牌主色当唯一皮 |
| 主题切换 | `SetTheme` / ambient Theme 可覆盖字色 | Style.Text 可选覆盖 |
| children 区 | 不改写子树色 | 仅叠层 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**（完整以 §3 / 官方 API 为准）。分类：**反馈**。

| 配置 | 说明 | 类型（摘录） | 默认 |
| --- | --- | --- | --- |
| `content` | 水印文字：单行 string、多行 string[]、或带 per-line Font 的 WatermarkText | string \| WatermarkText \| 数组 | — |
| `image` | 图片源标签（host 解码）；优先级高于文字；失败可回落 content | string | — |
| `width` / `height` | 单枚 mark 宽高；文字未设时按 content 度量；image 默认 120×64 | number | 120 / 64（image） |
| `rotate` | 旋转角度（°） | number | **-22** |
| `gap` | 水印间距 \[x, y\] | \[number, number\] | **\[100, 100\]** |
| `offset` | 距容器左上偏移；未设 = gap/2 | \[number, number\] | gap/2 |
| `zIndex` | 叠层序 | number | 9（kit paint 序，对应 antd 文档 999 / `zIndexPopupBase-1`） |
| `font` | 全局文字样式（color/fontSize/…） | Font | 见 §6.2 |
| `inherit` | 是否将水印配置传导给弹出内容（可 Wrap 目标：Modal、Drawer；桌面经 `Wrap` 复制配置） | boolean | **true** |
| `onRemove` | 水印层被移除/剥离时回调 | `() => void` | — |
| children | 被覆盖的内容区 | Node | — |

**配置优先级：** 显式 SetXxx > 组件 Default 常量 > Theme Token 回落。

### 6.4 交互状态机（L1）

```text
                    ┌─ image OK ──────────► 图 mark 平铺
content/image ──►──┤
                    └─ 仅 content / 图失败+content ► 字 mark 平铺
无 content 且无 image ──► 无 mark（仍渲染 children）

gap / rotate / offset / font / size 变化 ──► 重绘 mark（children 树可稳定）
image 加载中 ──► Loading + Ticker（host SetPixels 后结束）
children 命中 ──► mark pointer-events:none（HitTransparent）
inherit=true ──► 可用同一配置 Wrap 到 Modal/Drawer 内容
onRemove / NotifyRemoved ──► 回调一次
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| WM-S1 | 文字 content | 可见水印（有 content 行） |
| WM-S2 | rotate 默认 -22 | 倾角写入并参与绘制 |
| WM-S3 | gap | 间距字段变化影响铺贴步长 |
| WM-S4 | image + 像素 | 图水印优先 |
| WM-S5 | children 可点 | mark 不阻断命中 |
| WM-S6 | 多行 content 数组 | 多行字 + FontGap |
| WM-S7 | inherit | 默认 true；false 时不自动传导 |
| WM-S8 | 图失败 + content | 回落文字（FAQ） |
### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | mark 字色/间距符合 §6.2；children 正常 |
| hover/active/focus | **不适用** mark（装饰、不拦截指针） |
| loading（image） | host 像素未到前 Loading+Ticker；可无视觉 spinner |
| 主题切换 | SetTheme / ambient 可影响字号 Token；色可 Style/Font 覆盖 |
| 图失败 | 有 content 则回落字 mark |

**动效：** 无入场动画要求；P0 瞬时重绘即可。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 根 / mark 层 | `role=presentation`（装饰）；不抢焦点 |
| 有意义操作 | 无（水印本身无操作）；children 自管 a11y |
| AriaLabel | 可选 SetAriaLabel；默认空 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| 主路径行为（§6.1 L1） | **对等** | P0 L1 |
| 尺寸/色 Token（§6.2） | **对等** | P0 L2 |
| 动画/波纹/CSS 特效 | **近似**或瞬时 | P1 |
| IME/剪贴板/滚动宿主（适用者） | **宿主** | P0 宿主 |
| 浏览器-only API | **映射**或 P1 不做 | P1 |
| Semantic classNames/styles | kit 语义钩子 | P1 |
| ConfigProvider 全局默认 | 随 ConfigProvider | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `content` / 多行 / WatermarkText 行级 font | 必须 |
| `image` + host `SetImagePixels` / 失败回落 content | 必须 |
| `width`/`height`/`rotate`/`gap`/`offset`/`font`/`zIndex` | 必须 |
| `inherit` + `Wrap`（Modal/Drawer 内容传导） | 必须（桌面映射） |
| `onRemove` / `NotifyRemoved` | 必须 |
| children 可点（mark HitTransparent） | 必须 |
| 官方主路径示例 | 基本、多行、图片、自定义、Modal 与 Drawer |
| 度量 §6.2 | Token/常量断言 |
| a11y §6.6 | 装饰层 presentation / aria-hidden 语义 |
| §6.9 中 L1/L2 **适用**用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| semantic classNames/styles 深度 | P1 必做 |
| MutationObserver 级防删 DOM 重建 | 浏览器-only；桌面用 NotifyRemoved |
| 真 HTTP 解码 image URL | host 职责；kit 只收像素 |
| alternate clip 与官网 canvas 逐像素 | P1 必做 |
| debug 示例 | 不验收（仅参考） |
| ConfigProvider 全局 watermark 默认 | P1 必做 |

### 6.9 验收用例表（可测）

> 测试名建议：`TestWatermark_PRD_<ID>` 或 gallery 场景 ID。  
> **P0 相关 L1/L2 适用用例全部通过** 才可宣称 Watermark 完成 1:1。  
> WM-15/16：水印为装饰层，**不适用** disabled/键盘主路径（标 N/A，不阻塞 P0）。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| WM-01 | L1 | NewWatermark 默认创建 | 不崩溃；rotate=-22、gap=100、inherit=true 等符合 §6.10 |
| WM-02 | L1 | 文字 content | HasMark；内容行非空 |
| WM-03 | L1 | rotate 默认 / 显式 | 默认 -22；可 SetRotate |
| WM-04 | L1 | gap | SetGap 后步长变化 |
| WM-05 | L1 | image + SetImagePixels | 图模式 HasMark |
| WM-06 | L1 | children 可点 | mark HitTransparent；子节点可命中 |
| WM-07 | L1 | 多行 content | ContentLines≥2 |
| WM-08 | L1 | 复现「基本」basic.tsx | content=Ant Design；可 Layout |
| WM-09 | L1 | 复现「多行」multi-line.tsx | 两行 + 行级 fontSize |
| WM-10 | L1 | 复现「图片」image.tsx | width/height/image |
| WM-11 | L1 | 复现「自定义」custom.tsx | font/gap/offset/rotate/zIndex 可配 |
| WM-12 | L1 | 复现「Modal 与 Drawer」portal.tsx | inherit 默认 true；Wrap 可挂到 Modal/Drawer 内容；inherit=false 可关 |
| WM-13 | L2 | §6.2 关键度量 | rotate/gap/fontSize/width/height/FontGap 与表一致（±0.5） |
| WM-14 | L2 | 默认字色 | 非品牌主色硬编码；Default 或 Theme 回落 |
| WM-15 | L2 | disabled（N/A） | 本控件无 disabled；跳过 |
| WM-16 | L1 | 键盘/焦点（N/A） | 装饰层不抢焦；跳过 |
| WM-17 | L3 | 关键态基线 | 数值指纹基线对账（本阶段不阻塞） |
| WM-18 | L4 | 与 ant.design 并排 | 数值指纹基线自动对账（零签字，DEV_MODE §6.8） |
| WM-19 | P1 | §6.8 P1 | Notes 标明 |

### 6.10 产品 API 契约（Go kit 侧）

> **允许 breaking** 旧 `NewWatermark(content, text)` / `SetText` / 单 `Gap`。语义对齐 antd 6.5。

```text
NewWatermark(child core.Node) *Watermark

// content（水印字，非 children）
SetContent(text string)
SetContentLines(lines ...WatermarkContentLine)   // text + 可选行级 Font
SetContentStrings(lines ...string)

// children
SetChild(n core.Node)

// mark 几何 / 样式
SetWidth / SetHeight / SetRotate / SetZIndex
SetGap(x, y) / SetOffset(x, y)   // offset 未设 → gap/2
SetFont(WatermarkFont) / SetFontColor / SetFontSize
SetImage(src string)
SetImagePixels(w, h int, rgba []byte)  // host 解码
NotifyImageError()                     // 失败 → 若有 content 则回落字

// 行为
SetInherit(bool)          // 默认 true
Wrap(child) *Watermark    // 复制 mark 配置到新实例（Modal/Drawer 内容）
SetOnRemove(fn)
NotifyRemoved()           // 触发 onRemove（防删/剥离映射）
SetLoading(bool)          // image 加载；Ticker

// 主题 / a11y / 树
SetTheme(*Theme) / SetFace / SetStyle / SetAriaLabel
Node() core.Node
HasMark() bool
ContentLines() []WatermarkContentLine
ResolvedGap() (x,y) / ResolvedOffset() / ResolvedRotate() / …
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Rotate | **-22** |
| Gap | **100, 100** |
| Offset | gap/2 |
| FontSize | **16**（fontSizeLG） |
| Font color | rgba(0,0,0,.15) |
| Width/Height（image） | 120 / 64 |
| Inherit | **true** |
| ZIndex | 9（kit paint 序，对应 antd 文档 999 / `zIndexPopupBase-1`） |
| Loading | false |

### 6.11 结构与绘制分层（实现提示）

```text
watermarkHost（相对容器 · 尺寸随 children）
  ├─ children（可点）
  └─ markLayer（HitTransparent · 平铺 rotate 字/图 · paint 在上）
```

> 平铺伪代码（`useClips.ts` + `index.tsx`）：步长=`mark+gap`，起点=`offset`（默认 `gap/2`），倾角 `-22°`：
> `for y=offsetY; y<H; y+=markH+gapY: for x=offsetX; x<W; x+=markW+gapX: draw(rotate(mark,-22°),x,y)`（另交错半格复写，见 `filledWidth=(cutW+gapX)*2`）。

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` 只读 Default/字段/Token；image 像素变更可只 MarkNeedsPaint。  
- **hit == layout == paint**；mark 不扩大命中盒。  
- Loading 用 `Tree.AddTicker`；静止 Remove。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Watermark 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（§6.2 关键数字）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：在对应控件页**增加或更新**示例，覆盖 **§6.8 P0+P1** 全部（官方非 debug 一个不少；细则见 [README · ui_polish_gallery](./README.md#示例程序examplesui_polish_gallery强制)）；P1 必须进 gallery，真做不了的单测 Skip 写清平台原因。
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/watermark.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Watermark 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
