# Icon 图标
> 来源：[Ant Design 6.5.x Icon](https://ant.design/components/icon)  
> 版本依据：Ant Design **v6.5.1**  
> 分类：通用（General）  
> 说明：语义化的矢量图形。  
> 用途：**gpui kit** 控件开发规格（外观 / 功能 / 配置对齐 antd 6.5）。

**1:1 产品验收（度量 / 状态机 / P0·P1 / 用例 / Go API）→ [§6](#6-11-产品需求增量gpui-验收规格)**。手写对齐 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。
---

> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件已开发（🟨 旧制验收）——真窗自动测试正按 v2 重认证（旧制 Golden 门禁已退役）；**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + spec v2 为准**，本文 v1 时代的实现/验收描述仅供历史参考。

## 1. 控件外观
### 1.1 基础形态

语义化的矢量图形。

**Icon** 的视觉由结构层（根容器 / 内容 / 装饰 / 浮层）与状态层（default / hover / active / focus / disabled / loading 等）组成。gpui kit 实现时需与 antd **6.5** 的尺寸节奏、圆角、颜色语义对齐。

### 1.2 文档示例对应的外观形态

| 示例名 | 形态/状态要点（kit 验收） |
| --- | --- |
| 基本用法 | 单色字形 + `spin`/`rotate`（`HomeOutlined/SettingFilled/SmileOutlined/SyncOutlined/LoadingOutlined`，见 `basic.tsx`） |
| 多色图标 | 双色字形：主色（+可选次色）参与绘制，`twoToneColor` 单色或 `[主, 次]`，全局 `setTwoToneColor` 兜底（`SmileTwoTone/HeartTwoTone/CheckCircleTwoTone`） |
| 自定义图标 | `component` 自定义 SVG 绘制优先于 `name`（`HeartSvg/PandaSvg` + `Icon component={HomeOutlined}`，映射 `SetPainter`） |
| 使用 iconfont.cn | 离线 `CreateFromIconfont` + `RegisterSource` 映射（不拉远程 `scriptUrl`，见 §6.7–§6.8） |
| 使用 iconfont.cn 的多个资源 | 多源注册，后源覆盖同名（对齐 `scriptUrl[]` 覆盖序） |

> 首批内建字形（P0 注册表，`primitive.GlobalIcons`）：`check`、`close`、`info-circle`、`warning`、`home`、`setting`、`smile`、`sync`、`loading`、`heart`、`star`、`search`、`plus`、`minus`、`edit`、`delete`、`left`、`right`、`up`、`down`、`file-text`、`close-circle`、`check-circle`、`exclamation-circle`；默认边长 `DefaultIconSize=16`（`Size==0` 时生效，见 §6.2.1/§6.10）。

### 1.3 外观相关配置逐项说明

下列配置会改变绘制结果，kit 应建立样式枚举或 token 映射：

#### `className`

- **说明**：设置图标的样式名
- **类型**：string
- **默认值**：-

#### `rotate`

- **说明**：图标旋转角度（IE9 无效）
- **类型**：number
- **默认值**：-

#### `style`

- **说明**：设置图标的样式，例如 `fontSize` 和 `color`
- **类型**：CSSProperties
- **默认值**：-

#### `twoToneColor`

- **说明**：仅适用双色图标。设置双色图标的主要颜色，或主要颜色和次要颜色
- **类型**：string | \[string, string]
- **默认值**：-

#### `component`

- **说明**：控制如何渲染图标，通常是一个渲染根标签为 `` 的 React 组件
- **类型**：ComponentType<CustomIconComponentProps>
- **默认值**：-

#### `extraCommonProps`

- **说明**：给所有的 `svg` 图标 `` 组件设置额外的属性
- **类型**：{ \[key: string]: any }
- **默认值**：{}
- **可选值与外观含义**：

  | 值 | 外观/语义 |
  | --- | --- |
  | `svg` | 官方取值 `svg` |

#### `scriptUrl`

- **说明**：[iconfont.cn](https://iconfont.cn/) 项目在线生成的 js 地址，`@ant-design/icons@4.1.0` 之后支持 `string[]` 类型
- **类型**：string | string\[]
- **默认值**：-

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

使用图标组件，你需要安装 [@ant-design/icons](https://github.com/ant-design/ant-design-icons) 图标组件包：

:::info{title=温馨提示}
使用 antd@6.x 版本时, 请确保安装配套的 `@ant-design/icons@6.x` 版本，避免版本不匹配带来的 Context 问题。详见 [#53275](https://github.com/ant-design/ant-design/issues/53275#issuecomment-2747448317)
:::

### 2.2 核心功能（按官方示例拆解）

1. **基本用法**（`basic.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
2. **多色图标**（`two-tone.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
3. **自定义图标**（`custom.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
4. **使用 iconfont.cn**（`iconfont.tsx`）— kit 需用对等 API 复现该示例的交互与展示。
5. **使用 iconfont.cn 的多个资源**（`scriptUrl.tsx`）— kit 需用对等 API 复现该示例的交互与展示。

### 2.4 示例全表

| 示例 | 源文件 | debug |
| --- | --- | --- |
| 基本用法 | `basic.tsx` | 否 |
| 多色图标 | `two-tone.tsx` | 否 |
| 自定义图标 | `custom.tsx` | 否 |
| 使用 iconfont.cn | `iconfont.tsx` | 否 |
| 使用 iconfont.cn 的多个资源 | `scriptUrl.tsx` | 否 |

### 2.5 实例方法 / Ref

#### 使用方法 {#how-to-use}

使用图标组件，你需要安装 [@ant-design/icons](https://github.com/ant-design/ant-design-icons) 图标组件包：

<InstallDependencies npm='npm install @ant-design/icons@6.x --save' yarn='yarn add @ant-design/icons@6.x' pnpm='pnpm install @ant-design/icons@6.x --save' bun='bun add @ant-design/icons@6.x'></InstallDependencies>

<!-- prettier-ignore -->
:::info{title=温馨提示}
使用 antd@6.x 版本时, 请确保安装配套的 `@ant-design/icons@6.x` 版本，避免版本不匹配带来的 Context 问题。详见 [#53275](https://github.com/ant-design/ant-design/issues/53275#issuecomment-2747448317)
:::

### 2.6 FAQ

## FAQ

### 为什么有时 icon 注入的样式会引起全局样式异常？{#faq-icon-bad-style}

相关 issue：[#54391](https://github.com/ant-design/ant-design/issues/54391)

启用 `layer` 时，icon 的样式可能会使 `@layer antd` 优先级降低，并导致所有组件样式异常。

这个问题可以通过以下两步解决：

1. 使用 `@ant-design/icons@6.x` 配合 `antd@6.x`。
2. 停止使用 `message`, `Modal` 和 `notification` 的静态方法，改为使用 hooks 版本或 App 提供的实例。

如果无法避免使用静态方法，可以在 App 组件下立刻使用任一一个 icon 组件，以规避静态方法对样式的影响。

```diff

  
    
+     {/* any icon */}
+     
      {/* your pages */}
    
  

```

### 2.7 组合关系

- **依赖等级**：**L0 无依赖原子件**（本组最底层）；不依赖组内其他件，被 Button/FloatButton 等引用。
- **等谁**：无，可最先实现；谁等它：图标消费方（不同文件，并行安全）。
- **文件归属**：`ui/kit/icon/`（只改自己文件，并行安全；注册表放 `ui/primitive` 由 icon 侧声明）。
- **ConfigProvider**：主题（默认色/双色全局）、locale 无关。
---
## 3. 配置（API）
通用属性参考：[Common props](https://ant.design/docs/react/common-props)。

以下为官方 API 全文，作为 kit 配置面与类型设计的权威清单。

## API

从 4.0 开始，antd 不再内置 Icon 组件，请使用独立的包 `@ant-design/icons`。

### 通用图标 {#common-icon}

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| className | 设置图标的样式名 | string | - | rotate | 图标旋转角度（IE9 无效） | number | - | spin | 是否有旋转动画 | boolean | false | style | 设置图标的样式，例如 `fontSize` 和 `color` | CSSProperties | - | twoToneColor | 仅适用双色图标。设置双色图标的主要颜色，或主要颜色和次要颜色 | string \| \[string, string] | - 
其中我们提供了三种主题的图标，不同主题的 Icon 组件名为图标名加主题做为后缀。

```jsx
import { StarOutlined, StarFilled, StarTwoTone } from '@ant-design/icons';

<StarOutlined />
<StarFilled />
<StarTwoTone twoToneColor="#eb2f96" />
```

### 自定义 Icon {#custom-icon}

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| component | 控制如何渲染图标，通常是一个渲染根标签为 `<svg>` 的 React 组件 | ComponentType&lt;CustomIconComponentProps> | - | rotate | 图标旋转角度（IE9 无效） | number | - | spin | 是否有旋转动画 | boolean | false | style | 设置图标的样式，例如 `fontSize` 和 `color` | CSSProperties | - 
### 关于 SVG 图标 {#about-svg-icons}

在 `3.9.0` 之后，我们使用了 SVG 图标替换了原先的 font 图标，从而带来了以下优势：

- 完全离线化使用，不需要从 CDN 下载字体文件，图标不会因为网络问题呈现方块，也无需字体文件本地部署。
- 在低端设备上 SVG 有更好的清晰度。
- 支持多色图标。
- 对于内建图标的更换可以提供更多 API，而不需要进行样式覆盖。

更多讨论可参考：[#10353](https://github.com/ant-design/ant-design/issues/10353)。

所有的图标都会以 `<svg>` 标签渲染，可以使用 `style` 和 `className` 设置图标的大小和单色图标的颜色。例如：

```jsx
import { MessageOutlined } from '@ant-design/icons';

<MessageOutlined style={{ fontSize: '16px', color: '#08c' }} />;
```

### 双色图标主色 {#set-two-tone-color}

对于双色图标，可以通过使用 `getTwoToneColor()` 和 `setTwoToneColor(colorString)` 来全局设置图标主色。

```jsx
import { getTwoToneColor, setTwoToneColor } from '@ant-design/icons';

setTwoToneColor('#eb2f96');
getTwoToneColor(); // #eb2f96
```

### 自定义 font 图标 {#custom-font-icon}

在 `3.9.0` 之后，我们提供了一个 `createFromIconfontCN` 方法，方便开发者调用在 [iconfont.cn](https://iconfont.cn/) 上自行管理的图标。

```jsx
import React from 'react';
import { createFromIconfontCN } from '@ant-design/icons';
import ReactDOM from 'react-dom/client';

const MyIcon = createFromIconfontCN({
  scriptUrl: '//at.alicdn.com/t/font_8d5l8fzk5b87iudi.js', // 在 iconfont.cn 上生成
});

ReactDOM.createRoot(mountNode).render(<MyIcon type="icon-example" />);
```

其本质上是创建了一个使用 `<use>` 标签来渲染图标的组件。

options 的配置项如下：

| 参数 | 说明 | 类型 | 默认值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| extraCommonProps | 给所有的 `svg` 图标 `<Icon />` 组件设置额外的属性 | { \[key: string]: any } | {} | scriptUrl | [iconfont.cn](https://iconfont.cn/) 项目在线生成的 js 地址，`@ant-design/icons@4.1.0` 之后支持 `string[]` 类型 | string \| string\[] | - 
在 `scriptUrl` 都设置有效的情况下，组件在渲染前会自动引入 [iconfont.cn](https://iconfont.cn/) 项目中的图标符号集，无需手动引入。

见 [iconfont.cn 使用帮助](https://iconfont.cn/help/detail?spm=a313x.7781069.1998910419.15&helptype=code) 查看如何生成 js 地址。

### 自定义 SVG 图标 {#custom-svg-icon}

如果使用 `webpack`，可以通过配置 [@svgr/webpack](https://www.npmjs.com/package/@svgr/webpack) 来将 `svg` 图标作为 `React` 组件导入。`@svgr/webpack` 的 `options` 选项请参阅 [svgr 文档](https://github.com/smooth-code/svgr#options)。

```js
// webpack.config.js
module.exports = {
  // ... other config
  test: /\.svg(\?v=\d+\.\d+\.\d+)?$/,
  use: [
    {
      loader: 'babel-loader',
    },
    {
      loader: '@svgr/webpack',
      options: {
        babel: false,
        icon: true,
      },
    },
  ],
};
```

如果使用 `vite`，可以通过配置 [vite-plugin-svgr](https://www.npmjs.com/package/vite-plugin-svgr) 来将 `svg` 图标作为 `React` 组件导入。`vite-plugin-svgr` 的 `options` 选项请参阅 [svgr 文档](https://github.com/smooth-code/svgr#options)。

```js
// vite.config.js
export default defineConfig(() => ({
  // ... other config
  plugins: [svgr({ svgrOptions: { icon: true } })],
}));
```

```jsx
import React from 'react';
import Icon from '@ant-design/icons';
import MessageSvg from 'path/to/message.svg'; // 你的 '*.svg' 文件路径

// import MessageSvg from 'path/to/message.svg?react'; // 使用vite 你的 '*.svg?react' 文件路径.
import ReactDOM from 'react-dom/client';

// in create-react-app:
// import { ReactComponent as MessageSvg } from 'path/to/message.svg';

ReactDOM.createRoot(mountNode).render(<Icon component={MessageSvg} />);
```

`Icon` 中的 `component` 组件的接受的属性如下：

| 字段 | 说明 | 类型 | 只读值 | 版本 | [全局配置](/components/config-provider-cn#component-config) |
| --- | --- | --- | --- | --- | --- |
| className | 计算后的 `svg` 类名 | string | - | fill | `svg` 元素填充的颜色 | string | `currentColor` | height | `svg` 元素高度 | string \| number | `1em` | style | 计算后的 `svg` 元素样式 | CSSProperties | - | width | `svg` 元素宽度 | string \| number | `1em` 
### 导入方式

```js
import { HomeOutlined } from '@ant-design/icons';
// 需 @ant-design/icons@6.x
```

### 配置项速查（解析自 API 表）

| 配置项 | 说明 | 类型 | 默认值 | 版本 |
| --- | --- | --- | --- | --- |
| `className` | 设置图标的样式名 | string | - | — |
| `rotate` | 图标旋转角度（IE9 无效） | number | - | — |
| `spin` | 是否有旋转动画 | boolean | false | — |
| `style` | 设置图标的样式，例如 `fontSize` 和 `color` | CSSProperties | - | — |
| `twoToneColor` | 仅适用双色图标。设置双色图标的主要颜色，或主要颜色和次要颜色 | string \| \[string, string] | - | — |
| `component` | 控制如何渲染图标，通常是一个渲染根标签为 `` 的 React 组件 | ComponentType<CustomIconComponentProps> | - | — |
| `extraCommonProps` | 给所有的 `svg` 图标 `` 组件设置额外的属性 | { \[key: string]: any } | {} | — |
| `scriptUrl` | [iconfont.cn](https://iconfont.cn/) 项目在线生成的 js 地址，`@ant-design/icons@4.1.0` 之后支持 `string[]` 类型 | string \| string\[] | - | — |

---
## 4. gpui kit 实现要点

> 1:1 验收以 **§6** 为准；本节为工程纪律补充。

实现 gpui kit 版 **Icon** 的验收清单：

1. **配置面**：`name` 注册解析、`size`、`color`、`rotate`、`spin`、双色（实例+全局）、`component→SetPainter`、离线 iconfont 多源（§6.3）。
2. **几何**：默认边长 16，`SetSize` 后布局 `size×size`（±0.5px）；`hit==layout==paint`。
3. **动效**：spin 走 Host Tick，reduced-motion 下停转；禁止自建帧循环。
4. **无障碍**：默认装饰（aria-hidden 等价）；`SetAriaLabel` 转有意义 img。
5. **示例矩阵**：P0 按 §6.8（5 例全收）、无 P1 示例；与 §4 例数打架以 §6.8 为准。

---
## 5. 参考链接
- 官方文档：https://ant.design/components/icon
- 中文文档：https://ant.design/components/icon-cn
- 源码：https://github.com/ant-design/ant-design/tree/master/components/icon
- 驱动 gpui kit：`icon`

---

## 6. 1:1 产品需求增量（gpui 验收规格）

> 本章把 antd **Icon**（`@ant-design/icons` 产品面）补成 **可开发、可测试、可验收** 的产品规格。  
> **1:1 含义**：与 Ant Design **6.5.1** 官方 demo 渲染对齐——数值指纹基线自动生成与对账（DEV_MODE §6.8，零截图零签字，差异以数字报告）。判色色占比、判形几何断言；颜色/尺寸/圆角/间距/边框/阴影/布局任一项数值差异超容差即不算对齐。  
> **手写对齐** [Button §6](./button.md#6-11-产品需求增量gpui-验收规格) 模板细度（度量档、状态机规则 ID、chrome、P0/P1、可测用例、Go API、DoD）。  
> 源码：`/home/yanghy/app/projects/ant-design/components/icon/`（`index.zh-CN.md` + demos）；图标实现来自 `@ant-design/icons`（antd 4+ 不再内置）。

### 6.1 对齐级别定义（Icon）

| 级别 | 名称 | 本控件含义 | 验收方式 |
| --- | --- | --- | --- |
| **L1** | 行为 | 注册名解析、尺寸、旋转、spin、双色、自定义绘制、离线 iconfont 映射 | Headless / behavior 测试 |
| **L2** | Token / 几何 | 默认尺寸与颜色走 Theme；符合 §6.2 | Token 断言 / 布局测 |
| **L3** | showcase 基线 | showcase多种式样按§6.8摆全进真窗；基线=数值指纹自动生成与对账（判色色占比/判形几何断言，差异以数字报告） | showcase/指纹对账 |
| **L4** | 官方对账必验（非可选） | 建/大改基线时跑指纹基线对账：无头浏览器渲染官方 demo 与真窗帧同提取器数值对比（DEV_MODE §6.8，零截图零签字） | 建/大改基线必验 |

**明确不做（Icon）：**

- 与官方渲染逐字节哈希一致（不做——数值指纹按容差对账，允字体光栅亚像素差）。  
- 为抠图破坏 `hit == layout == paint` 边界。  
- 浏览器-only 且桌面无等价映射的 API（见 §6.7 / §6.8 P1）。  
- 官方 **debug** 示例不验收（仅参考）。  
- 全量 `@ant-design/icons` 上千字形（P0 仅内建注册表 + 可扩展 Register）。  

> 控件说明：语义化的矢量图形；默认**装饰性**（不进 Tab）。

### 6.2 度量与 Design Token（L2 基线）

数值以 **Ant Design 默认算法 + 本库 Theme 默认** 为准（`scale=1`，常用种子：`controlHeight=32`、`fontSize=14`）。实现必须通过 Token 读取；下表为 Token 未覆盖时的回落。

#### 6.2.1 几何与组件 Token

| 项 | 默认值 | Token / 来源 |
| --- | --- | --- |
| **默认边长** | **16**（≈1em 产品常用） | `DefaultIconSize`；`Size==0` 时用此值（亦可读 `fontSize` 作参考，产品默认固定 16） |
| 线宽（内建字形） | ≈ `size×0.125`，夹在 1.6–2.5 | 字形几何，非控件边框 |
| 命中盒 | **边长 × 边长** | `hit == layout == paint` |
| 圆角 / Focus ring | 不适用（装饰 Icon 默认无焦点环） | 可交互宿主（Button 等）负责 |

#### 6.2.2 颜色 Token（语义）

| 用途 | Token 建议 | 备注 |
| --- | --- | --- |
| 默认单色 | `colorText` | `Color.A==0` 时回落 Theme |
| 双色主色 | `colorPrimary` 或 `SetTwoToneColor` | antd `twoToneColor` / 全局 `setTwoToneColor` |
| 双色次色 | generate(主色)[0] 不透明浅色，或显式 secondary | `SetTwoToneColors(primary, secondary)`；与官方 `getSecondaryColor` 同算法 |
| 禁用（适用者） | `colorDisabledText` | Icon 自身可选 `Disabled` 外观 |
| 强调 / 状态 | `colorError` / `Success` / `Warning` | 业务 `SetColor` 覆盖 |

禁止硬编码品牌色作为唯一默认皮。

### 6.3 关键配置与语义

下列为 **产品关键配置**。浏览器 CSS / React 字段映射到 kit 列于「桌面映射」。

| antd 配置 | 说明 | 桌面映射（kit） | 默认 |
| --- | --- | --- | --- |
| `type` / 图标名 | 注册表中的图标名 | `Name` / `SetName` | 构造参数 |
| `rotate` | 静态旋转角（度） | `SetRotate(deg)` | 0 |
| `spin` | 是否旋转动画 | `SetSpin(bool)` + Ticker | false |
| `style.fontSize` | 边长 | `SetSize` | **16** |
| `style.color` | 单色 | `SetColor` | Theme `colorText` |
| `twoToneColor` | 双色主色或 [主, 次] | `SetTwoToneColor` / `SetTwoToneColors`；全局 `SetTwoToneColorGlobal` | 全局主色 |
| `component` | 自定义 SVG 渲染 | `SetPainter(IconPainter)` | nil |
| `createFromIconfontCN` + `scriptUrl` | 远程 iconfont 脚本 | **离线** `CreateFromIconfont` + `RegisterSource`（不拉 CDN） | — |
| `className` | CSS 类名 | `ClassName` 字符串钩子（无 CSS 引擎） | "" |
| `extraCommonProps` | 透传 DOM | **P1 不做** | — |

**配置优先级：** 显式 `SetXxx` > 全局 two-tone 默认 > 组件默认 > Theme Token。

### 6.4 交互状态机（L1）

```text
resolve(name | painter) ──► paint glyph
rotate(deg) ──────────────► 静态角
spin=true ────────────────► Tick 累加相位（Clock.ReduceMotion → 停）
spin=false ───────────────► 相位冻结；仅 static rotate
```

| 规则 ID | 规则 | 期望 |
| --- | --- | --- |
| ICO-S1 | 已知名（注册表命中） | 绘出对应字形；布局 `size×size` |
| ICO-S2 | 未知名 | **不 panic**；绘占位（如菱形）或空绘 |
| ICO-S3 | `SetSize(24)` | 布局约 **24×24**（±0.5） |
| ICO-S4 | `spin=true` 且非 reduced-motion | 有效角度随 Tick 变化 |
| ICO-S5 | `Clock.ReduceMotion` + spin | **不转**（相位不推进） |
| ICO-S6 | `rotate=180` | 有效角含 180°（倒置） |
| ICO-S7 | `SetColor` | 单色字形使用该色（A>0） |
| ICO-S8 | 装饰默认 | **不进 Tab**；`HitDefer`；无强制 Role |
| ICO-S9 | `SetAriaLabel` 非空 | 有意义图：`Role=img`，Label=名 |
| ICO-S10 | `SetPainter` | 优先自定义绘制，忽略 name 字形 |
| ICO-S11 | two-tone | 主色（+ 可选次色）参与绘制 |
| ICO-S12 | Iconfont 多源 | 后注册源覆盖同名（对齐 antd 多 `scriptUrl`） |

### 6.5 视觉 chrome 规则（L2 摘要）

| 态 | 规则 |
| --- | --- |
| default | 边长 §6.2；色 `colorText`（或显式 Color） |
| spin | 绕中心旋转 **1s/圈**（linear，官方 `.anticon-spin` animationDuration `1s`，components/style/index.tsx）；reduced-motion 静止 |
| rotate | 静态角叠加在 spin 相位上：`effective = rotate + spinPhase×360` |
| two-tone | 主/次色；全局默认可 `SetTwoToneColorGlobal` |
| disabled | 若设 `Disabled`：`colorDisabledText`；无 hover 高亮 |
| 主题切换 | 默认色随 Theme 更新 |

**动效：** spin 用 `Tree.AddTicker` + `MarkNeedsPaint`；**禁止** `ContinuousRender`；尊重 reduced-motion。

### 6.6 无障碍（a11y）最低要求

| 项 | 要求 |
| --- | --- |
| 装饰默认 | 等价 `aria-hidden`：无 Label、不进 Tab、HitDefer |
| 有意义图标 | `SetAriaLabel` → `Role=img` + Label |
| 可点击图标 | 应由 **Button / FloatButton** 等宿主承载；纯 Icon 不做 click 状态机 |

### 6.7 平台边界（gpui vs 浏览器 antd）

| 能力 | 策略 | 级别 |
| --- | --- | --- |
| name / size / color / rotate / spin | **对等** | P0 L1 |
| twoToneColor（主 + 可选次） | **对等**（几何字形近似） | P0 L2 |
| component 自定义绘制 | **映射** `IconPainter` | P0 |
| iconfont / 多 scriptUrl | **映射** 离线 Register 多源（不拉 CDN） | P0 离线 |
| 远程 `//at.alicdn.com/...js` 注入 | **不做** | P1 |
| `className` / CSS `style` 全量 | 语义钩子 / size+color | P1 深度 |
| `extraCommonProps` / DOM 透传 | **不做** | P1 |
| 全量 ant icons SVG Path | 注册表扩展；真 SVG Path 引擎 | P1 |
| ConfigProvider 全局默认 | P1 必做 | P1 |
| 官网渲染对齐（指纹对账） | **不做** | — |

### 6.8 能力范围（P0 / P1 全做）

#### P0（本阶段必须 1:1，与P1一次做完）

| 配置 / 能力 | 说明 |
| --- | --- |
| `name` 注册解析 | 内建 + `Register` / 多源 |
| `size`（style.fontSize） | 默认 **16**；`SetSize` |
| `color`（style.color） | Theme Token；`SetColor` |
| `rotate` | 度；`SetRotate` |
| `spin` | Ticker；`AttachTicker` / OnMount；reduced-motion |
| `twoToneColor` | 实例 + 全局 `Set/GetTwoToneColorGlobal` |
| `component` | `SetPainter` 自定义绘制 |
| iconfont / 多源 | `CreateFromIconfont` + `RegisterSource`（离线；**不**拉远程 script） |
| 官方主路径示例 | 基本用法、多色、自定义、iconfont、多源（映射 API） |
| 度量 §6.2 | 默认 16；SetSize 布局 |
| a11y §6.6 | 装饰默认；AriaLabel |
| §6.9 中 **非 P1** 的 L1/L2 用例 | 测试通过 |

#### P1（本阶段必须 1:1，与 P0 同标准；真做不了的单测 Skip 写清平台原因）

| 配置 / 能力 | 说明 |
| --- | --- |
| 远程 iconfont.cn `scriptUrl` 网络加载 | P1 必做 |
| `extraCommonProps` / 真 DOM classNames | P1 必做 |
| 全量 SVG Path / 上千官方字形 | P1 必做 |
| spin 动画像素级 / 官网渲染对齐（指纹对账） | P1 必做 |
| ConfigProvider 全局 Icon 默认 | P1 必做 |
| 可聚焦交互 Icon（非装饰） | 宿主控件负责；纯 Icon 不做 |

**5 例→P0/P1 范围对应表**（§2.4 全量；5 例全收 P0，无 P1，官方无 debug 示例）：

| 示例 | 范围 | 原因 |
| --- | --- | --- |
| 基本用法/多色图标/自定义图标/使用 iconfont.cn/多个资源 | P0 | 注册解析+双色+自定义绘制+离线多源主路径，gallery 必备 |

### 6.9 验收用例表（可测）

> 测试名：`TestIcon_PRD_<ID>`。  
> **P0+P1 相关用例全部通过** 才可宣称 Icon 完成 1:1。

| ID | 级别 | 步骤 | 期望 |
| --- | --- | --- | --- |
| ICO-01 | L1 | `NewIcon("check")` 默认创建 | 不崩溃；Size=0→默认 16；Spin=false；Rotate=0；装饰 |
| ICO-02 | L1 | 已知名 `check` | `Known()` true；布局 16×16；可 paint |
| ICO-03 | L1 | 未知名 `no-such-icon-xyz` | 不 panic；`Known()` false；布局仍成立 |
| ICO-04 | L1 | `SetSize(24)` | 布局约 24×24（±0.5） |
| ICO-05 | L1 | `spin=true`，Tick 推进 | `Angle()` / 相位变化 |
| ICO-06 | L1 | ReduceMotion + spin | Tick 后相位**不变** |
| ICO-07 | L1 | `rotate=180` | `Rotate==180`；有效角含 180 |
| ICO-08 | L1 | `SetColor` 非零 | 存储色 A>0；glyph 使用该色 |
| ICO-09 | L1 | 装饰默认 | 不进 Tab；无 Focusable 角色要求 |
| ICO-10 | L1 | 官方「基本用法」 | 多 name + spin + rotate 并存不崩 |
| ICO-11 | L1 | 官方「多色图标」 | twoTone 主色/双色可设 |
| ICO-12 | L1 | 官方「自定义图标」 | Painter 绘制；Size 可变 |
| ICO-13 | L1 | 官方「iconfont」映射 | CreateFromIconfont + 注册 type 可 NewIcon |
| ICO-14 | L1 | 官方「多 scriptUrl」映射 | 双源；后源覆盖同名 |
| ICO-15 | L2 | 默认尺寸 | 未 SetSize → 布局 **16**（±0.5） |
| ICO-16 | L2 | 默认皮颜色 | `EffectiveColor` 走 Theme `colorText`（非硬编码品牌） |
| ICO-17 | L2 | `SetDisabled(true)` | 有效色为禁用文本 Token |
| ICO-18 | L1 | 有意义名 | `SetAriaLabel` → Role=img + Label |
| ICO-19 | L3 | 关键态基线 | 数值指纹基线对账（另测 / 可选） |
| ICO-20 | L4 | 与 ant.design 并排 | 数值指纹基线自动对账（零签字，DEV_MODE §6.8） |
| ICO-21 | P1 | 远程 scriptUrl / 全量 SVG 等 | Notes 标明；本阶段不做 |

> **P0 测试范围：** ICO-01…ICO-18（L1/L2）。ICO-19/20 为 L3/L4；ICO-21 为 P1。

### 6.10 产品 API 契约（Go kit 侧）

> 允许 breaking 旧 API；以下为 **产品需求层** 契约，实现可微调命名但语义不可丢。
> **2026-11-20 与实现对齐**：实现采用 **值语义 Props**（`IconProps` 构造 + `Update(ctx, props)` 换值，等价逐字段 SetXxx），分层为 `ui/kit` + `ui/kit/internal/prim`（本节旧稿的 `ui/core`/`ui/primitive` 引用为架构重构前形态）；全局双色签名为 **string**（与官方 `twoToneColor: string | [string,string]` 同形）。

```text
// —— 单图标（实际形态）——
NewIcon(name string) *IconInstance
BuildIcon(ctx scope.Ctx, props IconProps) *IconInstance

// 值语义：IconProps{Name, Size/SizeSet, Color/ColorSet, Rotate, Spin,
//   TwoTonePrimary/TwoToneSecondary/TwoToneSet/HasSecondary,
//   CustomPainter/CustomPainterID, Variant, Decorative/DecorSet,
//   Disabled, AriaLabel, ClassName, RegistryName}
//   → CreateFromIconfont 族经 family.NewIcon(typeName) 得 Props。
in.Update(ctx, next IconProps)   // 等价逐字段 SetXxx（DidUpdate 语义）
in.SetState(f func(*IconInstance))

Known() bool
EffectiveSize() float64
EffectiveColor() theme.Color     // 显式 Color > 全局双色主色 > Theme colorText/colorPrimary；Disabled→colorTextDisabled
EffectiveAngle() float64         // rotate + spinPhase*360（度）
SpinPhase() float64
Tick(dt float64) bool            // Host Tick；reduced-motion 停转
Role() string                    // AriaLabel 非空 → "img"（§6.6 口径）
TabStop() bool                   // 恒 false
HitDefer() bool                  // 装饰默认 true

// —— 全局双色 ——
SetTwoToneColorGlobal(c string)
SetTwoToneColorsGlobal(primary, secondary string)
GetTwoToneColorGlobal() string

// —— iconfont 离线族（antd createFromIconfontCN）——
CreateFromIconfont(IconfontOptions) *IconfontFamily
// IconfontOptions.Sources []string  // 多源 id，对齐 scriptUrl[] 覆盖序
// family.Register(typeName, IconDef | Painter)
// family.NewIcon(typeName) *Icon
RegisterIconSource(sourceID string, icons map[string]primitive.IconDef)

// —— 图标目录卡（官方 icon 总览页交互，2026-11-19 新增）——
IconCard(props IconCardProps) Widget
// IconCardProps{Name, Variant, Label, Size, CardW, CardH, OnClick(name), Disabled, AriaLabel, Face}
// hover/pressed/tap 走 behavior 五态机；外观绘制时读状态，无子树重建。
BuildIconCard(ctx scope.Ctx, p IconCardProps) *IconCardInstance
```

**默认值（未 Set 时）：**

| 字段 | 默认 |
| --- | --- |
| Size | **0 → Effective 16**（`DefaultIconSize`） |
| Color | A=0 → Theme `colorText` |
| Rotate | 0 |
| Spin | false |
| Decorative | **true** |
| Disabled | false |
| Painter | nil（走 name 注册表） |
| TwoTone | 全局 GetTwoToneColorGlobal（默认同 colorPrimary 语义） |
| Registry | `primitive.GlobalIcons` |

### 6.11 结构与绘制分层（实现提示）

```text
iconHost (RepaintBoundary 可选；OnMount/OnUnmount 绑 Ticker)
  └─ primitive.Icon  (Size / Color / RotateDeg / SpinPhase / Painter / TwoTone)
       paint: Push → RotateAbout(center) → glyph / painter → Pop
```

- 组合 `ui/primitive` + `ui/core`，禁止第二套事件/帧循环。  
- `rebuild()` 只读 Default / 字段 / Token。  
- 命中区域与布局盒一致（`hit == layout == paint`）。  
- 动画跟随 Host Tick；尊重 `Clock.ReduceMotion`。  

### 6.12 完成定义（DoD）

同时满足即可宣布 **Icon 1:1 完成**：

1. §6.8 **P0+P1** 全部实现（官方非debug一个不少，真做不了的单测Skip写清平台原因）。  
2. §6.9 中 **P0+P1** 用例全部通过。
3. L2 度量与 Token 断言通过（默认边长 16、默认色走 Theme）。  
4. L3 指纹基线对账绿（控件可见时必需，见§6.1）。
5. **示例程序** [`examples/ui_polish_gallery`](../../examples/ui_polish_gallery)：Icon 页覆盖 **§6.8 P0** 主路径（基本 / spin+rotate / two-tone / custom / iconfont 多源）。  
6. `coverage.go` Notes：P0+P1 已对齐 `docs/antd/icon.md` §6；P1 显式列出。  

---

**本章用法**：实现 `ui/kit` Icon 时以 **§6 为需求与验收**；§1–§3 为 antd 能力全集；§6.8 为范围定义（无裁剪）。细度样板见 [Button §6](./button.md#6-11-产品需求增量gpui-验收规格)。

**§6 修订说明（相对模板稿）：**  
- **§6.2**：默认边长明确为 **16**；去掉无关控件圆角/focus ring 硬套。  
- **§6.3 / §6.7 / §6.8**：浏览器 `className/style/component/scriptUrl/extraCommonProps` 改为桌面映射；**远程 scriptUrl / extraCommonProps / 全量 SVG** 降为 **P1**；离线多源 Register 为 P0。  
- **§6.4**：补 ICO-S9…S12（a11y / painter / two-tone / 多源覆盖）。  
- **§6.9**：P0 范围锁定 ICO-01…18；L3/L4/P1 分开。  
- **§6.10**：写出完整 Go API（含 IconfontFamily、全局 two-tone、Ticker）。

### 6.13 修订与跨线问题落位

| 日期 | 内容 |
| --- | --- |

| 2026-11-20 | **Icon 与 antd 官方全量复核五项收口**：①spin 周期 0.9s→**1s**（官方 `.anticon-spin` animationDuration `1s` linear，style/index.tsx；§6.5 补周期；新增 TestIconSpinPeriodMatchesAntd 钉死）；②补契约方法 `EffectiveColor()`（§6.10 声明而实现缺失：显式 Color > 全局双色主色 > Theme colorText/colorPrimary，Disabled→colorTextDisabled）；③**补齐 §6.9 P0 用例缺口**：ICO-01/02/03/10/15 五例显式测试落地，P0 集合 ICO-01…18 全覆盖（此前仅 13/18）；④palette.go 溯源注释修正：`#333/#E6E6E6` 是 IconBase 内部初始值，被 icons 包 index `setTwoToneColor(blue.primary)` 覆盖，运行时默认=`#1677ff` 系（kit 走 Theme colorPrimary 行为正确）；⑤§6.10 契约稿同步实际形态（值语义 Props+Update、kit+prim 分层、全局双色 string 签名、EffectiveColor 落位）。差异声明（不改）：spin+rotate 叠加（§6.5 已声明，官方 CSS 覆盖 rotate）、Role 条件渲染（§6.6 已声明，官方恒 role="img"）、默认 16px（§6.2.1，官方 1em 继承）、Disabled/ClassName 钩子/ReducedMotion（§6.7 平台边界）。 || 2026-11-20 | **用户复检三修复（拖拽高亮残留 / 滚轮步长短 / 滚轮完全失效回归）**：①**拖拽后高亮不隐藏**=pressed 位残留而非 hover——Up/Cancel 只发给当前 hit path（input_router.go 重新 hit-test），press-drag 把指针移出原卡后原卡永远收不到 Up，`pressedBg+hoverBorder` 与 hover 视觉同形（icon_card_state.go:120 pressed 优先于 hover）；正常点击（Down/Up 同卡）与滚轮（无 Down）不触发，与现象吻合。修=InputRouter 按 pointer id 记录 Down 时命中链（`downPaths`），Up/Cancel 对已离开路径的成员补发释放事件（去重防双发，Flutter GestureBinding 语义：up/cancel 派发给 down 时 hit test 结果）；currentTarget 补发限定 Move（Up 由 downPath 接管，消除文本框重复 Up）；Move 派发不变（hover 维护与选区自动滚动依赖）。测试：UpDispatchesToDownPath / UpOnceWhenStillOnPath / CancelDispatchesToDownPath 三用例 + embedder 全包绿。②**Wayland 滚轮步长短**=离散格数被丢弃——wl_pointer v1 绑定（wayland_pointer_linux.go ctor version=1）无 frame/axis_discrete（v5+ 事件），axis 连续值 ±10 直通 10px/格 vs X11 ±1→48px（4.8×差距）；`wlPtrAxisDiscreteCB` 原为空函数。修=axis/axis_discrete 按 frame 聚合，`wlPtrFrameCB` 成发送点：有格数→整数格（`wheelToScroll` 整数=格×WheelStepPx 48px，与 X11 对齐）；无格数→连续值直通（触摸板平滑像素级）。③**收口①后滚轮完全失效回归**=server 侧子资源版本跟随 seat 资源（libwayland get_pointer 无版本参数）——seat 只绑 v2（wayland_seat_linux.go）→ pointer 资源实际 v2，mutter 不发 frame → 聚合饿死（探针铁证：axis 15 条全到、frame 0 条）；`frameCapable` 原读本地 proxy 标记（ctor 传的 7）不反映 server。修=**seat 绑定版本 2→7**（pointer/keyboard/touch 三子资源 server 版本随之 v7，listener 表精确匹配：pointer 9/keyboard 6/touch 7 事件，v8+ 加 value120 系列会越界故封顶 7）；`frameCapable` 改用 seat 实际绑定版本判定，<5 回退 axis 直发。**真窗验收（GNOME Wayland 会话，GPUI_WHEEL_DBG 探针）**：axis 65 条→frame 65 次→push 整数格 65 个（+1×30/−1×35）→kit dispatch 65 次 scrollables=1，逐格 1:1 48px，内容确认滚动；探针修完即删。测试：wayland_wheel_test.go 七用例（格数优先/反向/多格/触摸板连续/横轴/PreV5 直发/双轴合一）全绿——期间踩 Go unsafe uintptr 拆开往返陷阱（spec 非法模式触发编译器别名错读，测试改为现场转换合法模式；产品回调链每帧从 C ABI 现场还原指针不受影响）。 |
| 2026-11-20 | **重写后三问题收口（用户复检：hover 高亮错位 / resize 黑闪 / 文字变粗不恢复；三者在旧版目录均不存在）**：①图标不在高亮中间=新 IconCard 摆位回归——glyph 槽画在 (8,8) 左上而高亮铺满整卡（实测卡心 115,703 vs 图标心 47.5,678.5）；修=按官方 CopyableIcon slot（inline-flex 居中列）+ 重写前目录几何恢复：glyph 底边钉 52 水平居中、label 按测宽居中 y=66（icon_card_render.go）；验证 hover 高亮心=图标心 dx=0.0px。②拖拽 resize 黑/内容切换闪烁=两层机制，修复均在底层（全窗口受益）：**层1 重写引入回归**——kit 窗 handleResize 调 applyScopePreservingScroll→SetCtx 无条件 MarkNeedsBuild 整树重建，848 卡页每次合并 resize 帧重建 0.5~1.2s（profile：catalogGroups 21%+iconCardState.Build 13%+SetText），resize-sync 等待被打穿→mutter 强制解拉伸露黑与正确帧交替；修=resize 只走布局层（Flutter MediaQuery 对齐：MediaQuery 只重建订阅者），handleResize 不再 SetCtx；风暴帧间隔 p90 662ms→181ms、呈现帧数 13→90（×7）。**层2 平台 sync 时序**（黑闪直接机制）——_NET_WM_SYNC_REQUEST 计数器在帧 submit 时推进，mutter 收到即解拉伸放大 X 窗口，而新尺寸帧还在 GPU 里渲染，暴露带露黑直到帧落地（黑与内容交替）；程序化 ConfigureRequest 风暴不走拉伸舞步故连拍抓不到（此前复现不出的原因），仅交互拖拽触发。修=计数器推进挂 PresentCompleteNotify（帧真上屏信号，x11_linux.go drainX），FIFO 计数防竞态（完成数>请求时提交数才释放，预请求帧的完成不误放）；无 Present 扩展/idle 帧回退立即推进（原行为）。黑闪机制消除，残余=拖拽显示旧内容拉伸（跟手性，归性能线）。**弯路记录（归渲染线）**：批提交优化（WithSharedEncoderBatch 包 phase-1 重录，ADR-017 通道）经二分确证引入滚动字形残缺（无批 110px/有批 19144px），已完整回退——encodeToEncoder 与离屏记录（BeginOffscreenPass）组合的编码正确性问题待查，重录批提交优化须先修该组合。③hover 后图标名变粗移出不恢复=引擎存量洞首次暴露——栅格缓存槽（recordLocal/record）flush 走非离屏分支，会话「同帧回归视图→LoadOpLoad」规则把槽误判成层 RT 回归，重录在旧栅格上叠画（PASSDBG f=172 三槽 colorOp=Load vr=true 铁证；墨量 138→194 收敛 +3/周期）；修=新增 render.FlushGPUWithViewOffscreen（Skia/Flutter RasterCache 契约：缓存纹理是录制纯函数恒清透明），record/recordLocal 换用；验证 4 周期墨量恒 138 逐行零差。金图因①布局变更重播种：native 1335ae45→0d87fdcc、GL 5a08cd83→443c0bc1，复验双 0.0000%，人工过目待签；残留 resize 帧间隔 p90=181ms（次因：resize 全量重录/重排成本）归性能优化线另立。 |
| 2026-11-20 | **滚动残影已修（截图 3 收口，问题③最终根因）**：逐帧插桩+84fps 连拍对账定位——合成面（GL 持久 FBO / wgpu 合成面）每帧都画对（窗口白背景层整幅 blit 洗刷，探针 `BGBLIT w=1202 h=802 emit=false`），残影在**呈现拷贝清单**：损伤发射不是「窗口与合成面实际差异」的超集——①整窗背景 blit `cur==lastBlit` 零发射；②滚出视口再回原位的层 `cur==lastBlit` 零发射；settle 序列（run3 f=1163-1167）合成 union 从 y15 起而 present union 从 y110/158 起，顶部段画了没拷，GL/EGL buffer-age 历史同样有洞，旋转后缓冲顶部永不再刷。修复（P6 P2 契约对齐 Flutter partial repaint，`ui/scene/textured.go` gate 段）：gate 活跃时合成剪裁区按「损伤片重刷」处理——`writeSliceBackdrop` 先铺窗口底色（不透明 source-over/半透明 BlendCopy，`PictureTextureCache.SetSliceBackdrop` 由 embedder 每帧传入）再画相交层，union 片 `TrackDamageRect` 整体报备（发射从此 ⊇ 表面变化集）。验证：滚轮 20+20 往返两轮、8+8+混合、拖拽+惯性甩动+滚回顶三种模式 XGetImage 对基准差值 134/132px（纯 spin 相位+1px AA 线，残影 0）；icon 双后端 golden 0.0000%；ui/scene 33 文件全绿（顺带修存量红 `textured_rerecord_by_test.go`：O4 归账清扫移出 `dc!=nil` 门，dc-less 缓存也扫死键）；ui/embedder 14 文件全绿；divider 抽查 0.5008% 与 HEAD 同值=存量漂移非本次引入。探针（GHOST*/BGDBG/WR_GHOSTDUMP 转储）按修完即删全部清除。 |
| 2026-11-19 | 滚动残影（截图 3，未修，两轮收窄）：**可靠复现**——深滚动往返（滚轮 20 格下+20 格上 ≈960px，与用户"方向性图标满屏后再滚半屏"吻合）后，顶部 y30-200 残留中间偏移（scrollY≈220）的整段内容，XGetImage 差值 3294-4912px 稳定不消退；滚轮/拖拽均有。**已排除**：纹理 LRU 逐出（WR_GONE 全程零逐出）、损伤覆盖洞（WR_DAMAGE_DBG 全量矩形对残影覆盖 100%）、呈现剪裁拷贝（compositeFullFrame→全量呈现修复落地后残影不变 3374/4912——呈现路径排除，修复保留：全量合成帧整窗呈现本就正确）、命中/Element 层。**已收窄到**：合成输出本身携带残影——滚动帧的层树滚动偏移或合成绘制时序存在不一致（全量合成帧画出的内容含中间偏移状态）。**下轮排查**：up-scroll 期间逐帧合成面转储+帧号对账（抓残影形成的那一帧），对照该帧 layer build 读到的 ScrollOffset 与 raster 收到的 packet；复现脚本 `/tmp/ghost_repro.py` 模式+放大差值定位法已验证。 |
| 2026-11-19 | 单旋转图标 CPU（问题②）：现象 一个 spin 图标常驻 60fps，4 核整机 ~10%（单核 50%，每帧 8.3ms）；定位 pprof 显示 `memoSubtreeNeedsPaint` 32%（每帧为 848 图标页建 ~万条目 dirtyMemo 哈希表）+ `ConsumeNeedsPaint` 全树走 9.8%+`baseOf` 13%；修复 ① memo 走查替换为边界自身脏标记（MarkNeedsPaint 冒泡停在最近 RepaintBoundary，边界 flag 本就涵盖子树非边界脏；像素正确性由 picture 级 NeedsRaster 独立驱动），② Consume 走查接口化（baseOf 断言消除），③ AddChild 补 MarkNeedsPaint 关闭新挂载冒泡孔；验证 三轮 pprof 42.4%→22.9%→19.6%（单核），渲染/kit 全测试绿，UI 线程热点只剩 GPU 提交。 |
| 2026-11-19 | 拖拽/滚动偶发渲染重叠（问题③，已解决）：初版三轮 XTEST 复现未果后，用户截图锁定真因——页面卡目录重复 331 张（见上行 covered 键口径）+ 滚轮 hoverPath 替换卡死（见上行 Leave-diff）叠加，滚动/悬停时新旧两份实例与残影交错；两项修复 + rest 组去重后，滚动往返页面顶部零重叠、全卡高亮填充 0。诊断教训：xwd 截图对 damage-present 窗有条纹伪影，像素证据一律用 XGetImage 直读。 |
| 2026-11-19 | 目录卡交互（问题①）：新增 `kit.IconCard`（icon_card_props/state/render/widget + 单测 ICO-C1..C4），官方总览页交互对齐——hover 底 `ColorPrimaryBg`+边框/字形/标签 `ColorPrimary`，press `ColorPrimaryBgHover`，tap 回调带图标名；外观绘制时读五态机状态（hover 翻转只重录该卡两小图，无子树重建）；示例层只传演示数据（组件示例边界合规）。顺带修 `InteractiveRegion.hitLocal` 坐标空间洞：旧实现拿窗口逻辑坐标对比父局部 offset，滚动页内 hover/pressed 永不翻转（tap 靠竞技场不受影响），现改用本轮命中下降的 region 局部点（Flutter localPosition 语义），全部 GestureDetector 消费者受益。XTEST 真窗验证 hover 翻转/press/tap/leave 五态与像素（XGetImage 直读 hover 填充=#e6f4ff 逐位干净）。 |
| 2026-11-19 | 目录卡交互（第二次重播种）：顺带修正旧组合缺陷——旧 `SizedBox(184,96)+DecoratedBox` 里 DecoratedBox 内容自适应收缩 ~86×76，边框只画内容盒，卡片右/下大片无框白底；kit 卡按声明尺寸画完整边框（槽位/行距/字形/标签位置逐位不动）。双后端重播种 0.0000%，SHA 见 `examples/kit/icon/README.md`；**人工过目待签**。 |
| 2026-11-18 | 滚动内容消失（视口裁剪坐标洞）：现象 `examples/kit/icon` 滚动时卡片字形整页消失；根因 新增视口裁剪用父局部 offset 对比内容空间 clip，嵌套行在 scrollY 超过其局部高度后被整体裁掉；修复 引擎层 `ui/rendering/flex.go` `cullChild` 与 `ui/rendering/layer_build.go` `outsideLayerClip` 统一改为父绝对内容原点参与对比；验证 XTEST 真窗驱动 native/GL 双后端轻滚+快滚 fling+拖拽+往返 100+ 帧内容零丢失，裁剪单测 `TestViewport_Cull*`/`TestBuildLayerTree_ViewportCull*` 绿。 |
| 2026-11-18 | Golden 重播种（auto-only 双后端 0.0000%）：三处前进式差异随新基线入库——① rotate=180 修复（旧旋转角叠加两次→360°，ICO-S6 现在真倒置）；② 双色默认色去硬编码，走 colorPrimary + generate 派生（实测像素 `#1677ff`/`#e6f4ff`，对齐 §6.2.2 与官方）；③ 32 个官方 `viewBox="0 0 1024 1024"` 图标按官方 viewBox 缩放（旧按 896 盒映射字形放大出格）。SHA-256 与验证记录见 `examples/kit/icon/README.md`；**人工过目待签**。 |
| 2026-11-18 | 跨线落位（文本线待办）：`ui/rendering/m1_noquadratic_test.go` `TestBoxesForRange_FullLinear_M1` 稳定红（2000 行 104µs→20000 行 2.19ms，比值 21.1/16.9 > 门禁 15），BoxesForRange 全文查询超线性；非本线（Icon），归文本排版线处理。2026-11-19 补记：同族时序门禁 `m1_paint`（逐字X查表 341>300）、`shaping_runs`（1.81>1.5）在机器高负载（pprof/压测并行）下抖动红、空闲连跑两轮全绿——同为文本线待办，与 Icon 线改动无关。 |
| 2026-09-15 | E5 落位（待修，见下）；验证 `TestEVerify_E5_IdleIconStaysRegistered`（`ui/kit/icon/e_verify_e5_test.go`）通过 = 问题存在，修完需反转期望。 |
| 2026-09-15 | 新增公开 API `PaintGlyph`（实现层：按钮前导图标/转圈复用，与 Icon 逐像素一致；未知名画占位不断墨）；新增注册字形 poweroff/download/ellipsis/ant-design（`p0Glyphs`）；锁 `icon_test` 全绿 + E5 验证见上行。 |
| 2026-09-15 | E5 已修：`Tick` 在 `!spin \|\| reduceMotion` 时回 false（`ui/kit/icon/icon.go:620`），`TickAll` 当场摘除；验证 `TestEVerify_E5_IdleIconAutoDrop`（`ui/kit/icon/e_verify_e5_test.go`，闲摘除/转着留/关转摘除/省动态不占位四断言）绿；图标包全绿。 |
| 2026-09-21 | E6 落位（待定方向，见下）；证据：`HITCH_DIAG=1` + `GODEBUG=gctrace=1` + `GOGC=800` 三跑对照（`examples/kit/icon`）。 |

**本线问题 E5（调度占位，已修 2026-09-15）：**
现象：`SetSpin(false)` 关掉转圈后，`Tick` 仍回 true，`TickAll` 后仍占着注册表
（`HasActive=true`），越积越多，持久模式一直以为在转；`WantsFrame=false` 故不烧帧、只占位。
位置：`ui/kit/icon/icon.go:620` `Tick`（`!spin || reduceMotion` 直接回 true）。
与真值差异：同库 Button 已对齐闲了回 false 自动摘除，Icon 漏了。
归属：图标组件自身（对齐 Button 惯例即可）。
待办：~~`Tick` 在 `!spin || reduceMotion` 时回 false；修完把验证测试改成期望摘除。~~已做（`TestEVerify_E5_IdleIconAutoDrop`）。

**本线问题 E6（滚动卡顿，2026-09-21 落位，待定方向）：**
现象：`examples/kit/icon` 目录滚动（自动巡馆/滚轮）时肉眼随机卡顿；其它滚动列
表同症，静态大窗（`examples/kit/f0-scope`，原 kit_f0_scope）也能复现 98ms 级卡顿，小窗（`ui_l1_scroll`
400x480）干净。
位置：提交之后（光栅执行 + 阻塞式 Fifo vsync present，`render/present_target.go:434`
阻塞式 vsync；`ui/embedder/hitch_diag.go` `HITCH_DIAG=1` 显示全部卡顿
`ui→submit=0.0ms`、`submit→done=40~98ms）。
与真值差异：60Hz 稳态要求 p95≤22ms；实测滚动帧损伤约 500k px、全屏帧约
960k~1.26M，iGPU（HD 520，`gpu_backend=integrated`、`gpu_ops` 约 185/帧、
`cpu_fallback_ops=0`，GPU 路径开着，不是 CPU 光栅）上单帧工作量逼近预算，
超一次就是 16.7ms 整数倍放大。HUD 是 10Hz 节流（`wrkit/hud.go` 默认
`minIntervalSec=0.1`），约每 6 帧一次全宽重录，不是逐帧。
归属：引擎 present/光栅链路（跨 Icon 线，见下方向）。
排除项（有数据）：GC 不是直接原因——`GODEBUG=gctrace=1` 显示 5 秒 7 次回收、
STW 均≤0.2ms（并发标记 2~8ms）；`GOGC=800` 近零回收仍 6 卡顿；静态窗仅 3 次
回收仍卡 98ms。滚动 bind/布局也不是直接原因——卡顿帧 `ui→submit` 全 0。
STAGE 三段拆分（2026-09-21 续查，`STAGE_DIAG=1` 临时计时，修完即删）：
慢帧一律 `rasterize≈0ms`、`composite=4~25ms`、`present≈total=20~48ms`；
逐帧约 14 次纹理重录（新进 1~2 行 × 6 图标 SVG 矢量重录 + 整形 + 转圈 + HUD）
加约 150 次 blit；`present-composite` 余量约 8~25ms（GPU flush + 阻塞 Fifo）。
结论：重录的是新行（行为正确、只录一次），贵的是每帧 14 次 SVG 矢量重录 +
150 次 blit + HUD 全宽逐帧重录；iGPU 上单帧 20ms 起，任何抖动都放大成肉眼卡顿。
resize 帧 40~98ms 另有 swapchain 重建 + 全屏成分，不计入滚动口径。
文档订正（2026-09-21 实证复查）：E6 初版两处措辞错，已改——“CPU 光栅”→
iGPU 负载（GPU 路径开着，见上）；“HUD 全宽逐帧重录”→10Hz 节流重录。
另两处确认：三跑两两快照对 diff，>48LSB 的 25~235px 全在掩码外（HUD 数字
y≈741~767、转圈相位 y≈113~121），掩码内 1~7px；掩码内单像素 74 跳变真因未
证明（候选：快照走纹理缓存，关闭时缓存状态逐跑不同），容差依据仍是假设，
待确定性修复后收紧。巡馆速度 10472px/1.4s≈136px/帧，约真人滚轮 30~70 倍；
30s 门禁 p95 主要量的是静止段，“滚动顺畅”声称偏弱，测试已拆分（见下）。
待办：测试拆分（覆盖巡馆与人速顺畅门禁分离）+ 图集（静态图标录一次全 blit，
转圈维持重录）+ HUD 慢模式 0.5s；修完重跑门禁 + 落修订行。
图集结论（2026-09-21，动手后回退）：像素级图集（离屏光栅化一次、
ImageBuf blit）**未通过像素一致性单测**，已回退——离屏字节正确，
但 DrawImage blit 把边缘 RGB 从 68 改成 42（同 alpha），最近邻亦然，
premul 格式亦然；FillPath 写与 DrawImage 写两条路在 alpha/gamma 约定上
不一致，治要动引擎图片管线全局，得不偿失（人速已绿，见下）。
替代结论：人速 3px/帧 slow 模式 5s 即全绿（fps 57.6/p95 17.8/损伤 0.09），
真人使用无需修；fast 巡馆（136px/帧≈50 倍）超 HD 520 预算属预期内，
门禁改信息性。转圈维持重录（仅 2 小层），文字整形缓存另立项。
根因续查（2026-09-21，REPLAY/LEAF 逐层排查，临时诊断码已删）：
前期两个判断被推翻——①“贴图记损伤”错：`DrawGPUTexture` 系从不记损伤，
suppress 方案未写即弃；②“转圈连带整卡”错：稳帧损伤只有 2 个转圈本身，
12 个顶部小块另有来源。带名排查（36 个回放键全是 0 尺寸
`box paint=true`，名如 `f1-icon-AlipayCircleFilled`，链上全是 0 尺寸，
锚到 `f1-icon-row-N`）：新挂载的行带着 `Init` 的脏位，`rebindWindowLocked`
只摆位置不做布局，下一轮布局跳过（行在视口外约束不变），行以 0x0 到达
光栅线程，`RasterExtra` 回放每帧重跑、零像素损伤——5000 次回放/6 秒、
损伤 0、时间照花。`OnPaint` 实现无罪（motion 窗不用图标同症只是同链路
拥塞的另一面），病在 `ui/rendering/virtual_list.go` 的 rebind。
修复（2026-09-21，`ui/rendering/virtual_list.go` 一处约 20 行，引擎层，
图标代码未动）：`rebindWindowLocked` 接行宽参数，新行当场布局、旧行清
陈旧脏位。验证：回放 5000→0（REPLAY 日志归零），损伤分布不变
（271 帧 2 矩形稳帧、66 帧全 0），slow 30s 门禁 fps 59.1/p95 16.9/
p99 17.2/损伤 0.004/Golden 严格 0/探针 3/3/tour 0/31/bind 7/142/
resize 回基线全绿；fast 5s 冒烟 Golden 0.0003%（约 2px，容差 10px 内）。
`ui/kit/prim.go` 的三段门面（总数/条目/绘制）是本次排查顺手补的公开
入口，无行为变化。