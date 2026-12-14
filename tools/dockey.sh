#!/usr/bin/env bash
# tools/dockey.sh — 文档体系门（README §6 / DEV_MODE §2.3.2 收工）。
# 校验：PROGRESS 只放状态（无轮次记录/能力登记）；HISTORY 承载历史；入口链接齐全。
set -euo pipefail
cd "$(dirname "$0")/.."
fail=0
say() { echo "dockey: $*"; }

P=docs/antd/PROGRESS.md
H=docs/antd/HISTORY.md
R=docs/antd/README.md

# 1) PROGRESS 不得含轮次记录（###）与能力登记节
if grep -q '^### ' "$P" 2>/dev/null; then say "PROGRESS 含 '### ' 轮次记录（应迁 HISTORY）"; fail=1; fi
if grep -q '^## 能力前置' "$P" 2>/dev/null; then say "PROGRESS 含能力登记（应迁 CAPABILITY_ROADMAP）"; fail=1; fi

# 2) 历史文件存在且非空
if [ ! -s "$H" ]; then say "HISTORY.md 缺失或为空"; fail=1; fi

# 3) 入口链接齐全
for k in CAPABILITY_ROADMAP.md ISSUES.md HISTORY.md GLOSSARY.md ACCEPTANCE.md; do
  if ! grep -q "$k" "$R" 2>/dev/null; then say "README 未链接 $k"; fail=1; fi
done

# 4) 被拆出的文件存在
for f in docs/antd/CAPABILITY_ROADMAP.md docs/antd/ISSUES.md docs/antd/GLOSSARY.md docs/antd/ACCEPTANCE.md; do
  if [ ! -s "$f" ]; then say "缺失/空：$f"; fail=1; fi
done


# 5) 核心文档须有「地位」头；DEV_MODE 不得自称产品真值
for f in COMPONENT_MASTER_PLAN COMPONENT_DEV_MODE PROGRESS API_LEDGER KIT_WINDOW_STANDARD CAPABILITY_ROADMAP ISSUES HISTORY GLOSSARY; do
  if ! grep -q '地位' "docs/antd/$f.md" 2>/dev/null; then say "缺『地位』头：$f.md"; fail=1; fi
done
if grep -q '本文件为\*\*产品真值参考\*\*' docs/antd/COMPONENT_DEV_MODE.md 2>/dev/null; then say "DEV_MODE 误称产品真值（应删）"; fail=1; fi


# 6) 核心文档不得自称产品真值；组件文档不得含实现状态行；PROGRESS 🟩 行须有 spec.json
CORE="COMPONENT_MASTER_PLAN COMPONENT_DEV_MODE PROGRESS API_LEDGER KIT_WINDOW_STANDARD CAPABILITY_ROADMAP ISSUES HISTORY GLOSSARY ALIGNMENT_AUDIT APP_USAGE_MODEL ARCHITECTURE ARCH_DIAGRAM WIDGET_MODEL"
for c in $CORE; do
  if grep -q '本文件为\*\*产品真值参考\*\*' "docs/antd/$c.md" 2>/dev/null; then say "核心文档错挂产品真值头：$c.md"; fail=1; fi
done
for f in docs/antd/*.md; do
  n=$(basename "$f" .md); isCore=0; for c in $CORE; do [ "$c" = "$n" ] && isCore=1; done
  if [ $isCore -eq 0 ] && grep -qE '^>.*\*\*实现状态' "$f" 2>/dev/null; then say "组件文档含实现状态行（应归 PROGRESS）：$n.md"; fail=1; fi
done
while IFS= read -r line; do
  status=$(printf '%s' "$line" | cut -d'|' -f6)
  printf '%s' "$status" | grep -q '^[[:space:]]*🟩' || continue
  case "$line" in *无窗*|*"—"*) continue;; esac
  d=$(printf '%s' "$line" | grep -oE 'examples/kit/[a-zA-Z0-9_-]+/' | head -1 || true)
  [ -z "$d" ] && continue
  if [ ! -f "${d}spec.json" ]; then say "PROGRESS 🟩 行缺 spec.json：$d"; fail=1; fi
done < "$P"


# 7) 文档覆盖（白名单豁免 infra/demo/别名目录）：组件须有产品文档 + PROGRESS 行
WL="anim-image color-model date-engine f0-content f0-decor f0-interact f0-layout f0-motion f0-scope f0-theme hello modal-host notice-queue qrcode spin-min tour-mask upload-semantics composition composition-empty-result"
is_wl(){ for w in $WL; do [ "$w" = "$1" ] && return 0; done; return 1; }
for s in examples/kit/*/spec.json; do
  d=$(basename "$(dirname "$s")")
  is_wl "$d" && continue
  if [ ! -f "docs/antd/$d.md" ]; then say "组件缺产品文档：docs/antd/$d.md（非白名单）"; fail=1; fi
  if ! grep -q "examples/kit/$d/" "$P"; then say "组件缺 PROGRESS 行：$d"; fail=1; fi
done

# 8) 计划完整性（roster ↔ PROGRESS ↔ 产物；待复核队列只报不红）
if command -v python3 >/dev/null 2>&1; then
  if ! python3 tools/plancheck.py; then say "plancheck FAIL（roster/PROGRESS/产物不一致）"; fail=1; fi
else
  say "python3 缺失，plancheck 无法执行"; fail=1
fi

if [ "$fail" -ne 0 ]; then say "FAIL — 文档体系不一致（见 README §6）"; exit 1; fi
say "OK — 文档体系一致（状态/历史/能力/问题 已归位，入口链接齐全）"
exit 0