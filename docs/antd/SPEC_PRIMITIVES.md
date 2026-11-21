# spec 断言集 v2 映射表(SPEC_PRIMITIVES)

> **地位**:阶段 0 产出,2026-11-21 按 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md)
> §6.3 断言集换代重写。spec 用例块 `then[]` 里的每条断言只能引用本表的类/通道;
> 清单之外 = schema 校验红。**状态**:Available(引擎已有,可直接用)/
> Adapter(能力存在,缺统一入口)/ NEW(需新建,进阶段 1 基建工单)。
>
> **v1 → v2 变更(硬)**:
> - `pixel:(x,y)` **绝对坐标原语废弃**(DEV_MODE §6.1 铁律:禁绝对坐标)——
>   定位一律**锚 + frac 相对坐标**;像素判定改走 `color`/`colorRatio`/`colorDelta`
>   区域断言与扫描线描边断言;
> - golden 退役为一次性基线存档(V1),`golden: per-cell` 断言形态废除;
> - 行为剧本文法统一为 `<path> <op> <expect>`(括号注释移 note 字段);
> - skip 计数进报告并与 spec 豁免/不适用清单对账,超基线=红。


> **本章状态（2026-11-21）**：本文件为**产品真值参考**（外观/行为/配置规格，来源 antd 6.5.1）。组件尚未开发或开发中——**实现与验收一律以 [COMPONENT_DEV_MODE.md](COMPONENT_DEV_MODE.md) 七步闭环 + `examples/kit/<name>/spec.json`（v2）为准**；本文中任何 v1 时代的实现/验收描述（Mount/UpdateCtx/绑定契约/Golden/像素坐标）**一律作废不执行**，开发时按六源镜像重新生成。

## 1. 断言类(DEV_MODE §6.3 全集)

| 类 | 断言 | 语义 | 状态 | 本项目实现通道 |
| --- | --- | --- | --- | --- |
| 结构 | exists / absent / count | 节点存在/不存在/数量下限(全树或视口 scope) | **Adapter** | specprobe Semantics + structure:children 扩展 |
| 几何 | geometry | 相对参照方位/尺寸/邻接(rightOf/below/宽高区间/inViewport) | **Adapter** | geometry: 已有 size/width_ratio;**参照方位与 pos 走锚渲染坐标(NEW)** |
| 颜色 | color / colorRatio / colorDelta | 区域均色 / 目标色像素占比 / 相对起始帧变化占比 | **NEW** | 采样归位(从 examples/wrkit/golden.go 上移可复用层)+ 锚 rect 区域统计 |
| 描边 | borderWidth / borderColor | 扫描线测边框宽/行均色(1px 边框唯一可靠通道,L3) | **NEW** | 扫描线采样器(横/纵线 + 弧带) |
| 文本 | text | 节点子树文本子串 | **Adapter** | prim.Label 文本读取 + text: facts |
| 焦点 | focus | 焦点归属 | **Adapter** | scope StateFocused + FocusManager 直读 |
| 浮层 | overlay | 浮层计数(popup/tooltip/modal/toast 分带) | **NEW** | modal-host/notice-queue 栈计数口(阶段 1 建) |
| 滚动 | scroll | 页面级滚动偏移变化 | **NEW** | RenderViewport 偏移读取 |
| 对齐 | centeredIn / sideIn | 图标居中/方位 | **NEW** | geometry 派生(锚 rect 计算) |
| 组合 | template | 展开标准交互断言组(DEV_MODE §6.4) | **NEW** | ScriptEngine 模板展开(toggle/radio-select/overlay-dismiss/disabled-no-op 等) |
| L4 数值 | fact / token / state / a11y | 组件 resolve 面 / Token 值 / 状态位 / 无障碍 | **Available** | specprobe 现有文法原样保留:`fact:<key>` `token:<name>` `state:<bit>` `a11y:<field>` |

## 2. L4 数值通道文法(v1 保留,不变)

```
fact:<key>[.field]              组件提供的 facts(如 fact:root.margin_block)
geometry:<node>[.size|.width|.height|.width_ratio|.height_ratio]
token:<name>[.r|.g|.b|.a]       Theme Token 直读
state:<bit>                     hover|pressed|focused|disabled|loading|selected
a11y:role|.label|.tab_stop|.hit_defer
structure:children              子节点类型序列
text:.fontSize|.weight|.color|.lines
```

expect 语义:标量 ==(数值容差 1e-6)、`a|b|c` 备选集、`token:<name>` 引用。
行为剧本 then[] 文法:`<path> <op> <expect>`(ops:`== != >= <= > <`),
括号注释一律移 `note` 字段——**v1 的自由文本 then(如 `probe x=y(注)`)作废**。

## 3. 定位(target)文法(v2 新)

```
{ "anchor": "<交互锚|被动锚>", "index": 0, "frac": [0.5, 0.5] }
{ "text": "<子串过滤>" }
```

- 锚三件套(DEV_MODE §1#5):交互锚(参与命中)/被动锚(仅路径不挡交互)/
  index 锚(同锚第 n 个,序=构建顺序);
- 命名 kebab-case、组件名前缀(如 `tag-close`);
- **禁止绝对坐标**;`pixel:(x,y)` 废弃。

## 4. 废弃清单(v1 遗留,不得再引用)

| 废弃项 | 替代 |
| --- | --- |
| `pixel:(x,y).ink/.color[...]` | color/colorRatio(colorDelta) + 锚 rect |
| 像素 PNG 基线 | 数值指纹基线（自动生成+自动对账,零截图零签字) |
| `geometry:<node>.pos` Skip 态 | 锚渲染坐标(阶段 1 补) |
| 行为剧本自由文本 `probe x=y(注)` | `<path> <op> <expect>` + note 字段 |

## 5. 施工状态（2026-11-21 零侵入归位后）

1. ✅ **采样归位**:`application.Window.Snapshot`(RetainedSnapshot 重放)+`kit.Window` 面收拢;
2. ✅ **定位**:kit.TrackedRect 生产原语(示例层登记)+`uitest` id 寻址(组件实现零测试代码);
3. ✅ **断言类实现**:exists/count/geometry 参照方位/color/colorRatio/colorDelta/
   borderWidth/borderColor/overlay/scroll/centeredIn/sideIn/text/focus 全部落地(uitest/specprobe);
4. ✅ **审计执行器**:uitest/audit(runner+五模板)+uitest/run.go 双车道通用入口;
5. ✅ **G 系列生成器**:spectools gcase(官方形态即时提取);
6. ✅ **全量回归脚本**:spectools regression(双车道+真窗红线门)。
遗留:K1 渲染洞(滚动重绘,渲染线)、apiRows 机器断言、dark/compact seed。

> 原 v1 清单(geometry 节点级探针/ink_region/pattern_dots/状态色 NEW 等)并入本表
> 对应类;v1 原文见 git 历史。divider 试点重做时按本表写用例。
