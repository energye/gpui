#!/usr/bin/env bash
# tools/roundgate.sh — 轮次收工机器门（COMPONENT_DEV_MODE §2.3.2 收工⑦/⑧）。
# 校验 docs/antd/PROGRESS.md 的「最新轮次记录」是否包含四必填块：
#   冗余复盘 / 根因 / 方案取舍 / 完美形态
# 缺失即非零退出（=本轮 ⑦ 未完成，禁止提交）。
# 用法: tools/roundgate.sh [path-to-PROGRESS.md]
set -euo pipefail

file="${1:-docs/antd/PROGRESS.md}"
if [ ! -f "$file" ]; then
  echo "roundgate: 文件不存在: $file"
  exit 2
fi

start=$(grep -nE '^### ' "$file" | tail -1 | cut -d: -f1 || true)
if [ -z "${start:-}" ]; then
  echo "roundgate: 未找到轮次记录标题（'### ' 行）: $file"
  exit 1
fi

block=$(tail -n +"$start" "$file")
miss=0
for k in "冗余复盘" "根因" "方案取舍" "完美形态"; do
  if ! printf '%s\n' "$block" | grep -q "$k"; then
    echo "roundgate: 最新轮次记录缺「$k」"
    miss=1
  fi
done

if [ "$miss" -ne 0 ]; then
  echo "roundgate: FAIL — 四必填块不全（冗余复盘/根因与修复层/方案取舍/完美形态），见 DEV_MODE §2.3.2 收工⑦。"
  exit 1
fi
echo "roundgate: OK — 最新轮次记录四必填块齐全"
exit 0