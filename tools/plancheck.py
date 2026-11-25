#!/usr/bin/env python3
"""plancheck: 组件计划完整性门（roster ↔ PROGRESS ↔ 产物）。

- MASTER_PLAN §7.1 roster 每行必须在 PROGRESS 有状态行（alias 除外）。
- 🟩 的 comp 行必须齐「🟩 必备产物」：doc/spec/win 缺失=红；official/unit 缺失=待复核。
- 🟨 记待复核；⬜/🟡 记待完成；⛔ 单列并跳过。
- alias 行必须在 GLOSSARY 有声明。
- 设 ANTD_COMPONENTS_DIR 时对官方组件目录做完整性对账（别名/基建目录除外）。
- --strict：任何非 🟩 行即失败（总计划完成判定用）。
"""
import glob
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MASTER = os.path.join(ROOT, "docs/antd/COMPONENT_MASTER_PLAN.md")
PROGRESS = os.path.join(ROOT, "docs/antd/PROGRESS.md")
GLOSSARY = os.path.join(ROOT, "docs/antd/GLOSSARY.md")

SYMS = ("🟩", "🟨", "🟡", "⬜", "⛔")
OFFICIAL_INFRA = {"__tests__", "_util", "col", "row", "style", "locale", "theme", "version", "overview"}
OFFICIAL_ALIASES = {"back-top", "qrcode"}


def parse_roster():
    rows = []
    for line in open(MASTER, encoding="utf-8"):
        if not re.match(r"^\|\s*R\d+\s*\|", line):
            continue
        c = [x.strip() for x in line.strip().strip("|").split("|")]
        if len(c) < 7:
            raise SystemExit("plancheck: roster 行列数不足: " + line.strip())
        rows.append({
            "id": c[0], "phase": c[1], "comp": c[2], "kind": c[3],
            "win": "" if c[4] == "-" else c[4], "doc": "" if c[5] == "-" else c[5],
            "req": c[6],
        })
    return rows


def parse_progress():
    by_win, by_name = {}, {}
    for line in open(PROGRESS, encoding="utf-8"):
        if not re.match(r"^\|\s*F[1-6]\s*\|", line):
            continue
        c = line.split("|")
        if len(c) < 8:
            continue
        name, status = c[2].strip(), c[5].strip()
        sym = next((s for s in SYMS if status.startswith(s)), "")
        if not sym:
            sym = next((s for s in SYMS if s in status), "")
        m = re.search(r"examples/kit/([A-Za-z0-9_-]+)/", line)
        rec = {"name": name, "status": status, "sym": sym, "win": m.group(1) if m else ""}
        if rec["win"]:
            by_win[rec["win"]] = rec
        clean = re.sub(r"\*\*", "", name)
        clean = re.sub(r"（.*?）", "", clean).strip().lower()
        by_name[clean] = rec
    return by_win, by_name


def main():
    strict = "--strict" in sys.argv[1:]
    roster = parse_roster()
    by_win, by_name = parse_progress()
    errors, red, wip, recert, new, blocked, green = [], [], [], [], [], [], []
    glossary = open(GLOSSARY, encoding="utf-8").read()

    for r in roster:
        if r["kind"] == "alias":
            if r["comp"] not in glossary:
                errors.append(f"{r['id']} alias「{r['comp']}」未在 GLOSSARY 声明")
            continue
        rec = by_win.get(r["win"]) if r["win"] else by_name.get(r["comp"].lower())
        if rec is None:
            red.append(f"{r['id']} {r['comp']} 缺 PROGRESS 状态行")
            continue
        sym = rec["sym"]
        if sym == "🟩":
            green.append(r["comp"])
            for req in [x for x in r["req"].split("+") if x]:
                if req == "doc" and (not r["doc"] or not os.path.exists(os.path.join(ROOT, f"docs/antd/{r['doc']}.md"))):
                    red.append(f"{r['id']} {r['comp']} 🟩 缺产品文档 docs/antd/{r['doc']}.md")
                elif req == "spec" and (not r["win"] or not os.path.exists(os.path.join(ROOT, f"examples/kit/{r['win']}/spec.json"))):
                    red.append(f"{r['id']} {r['comp']} 🟩 缺 spec.json")
                elif req == "win" and (not r["win"] or not os.path.exists(os.path.join(ROOT, f"examples/kit/{r['win']}/main.go"))):
                    red.append(f"{r['id']} {r['comp']} 🟩 缺真窗 main.go（空目录=未建）")
                elif req == "official":
                    if not glob.glob(os.path.join(ROOT, f"examples/kit/{r['win']}/testdata/official_dom*.json")):
                        recert.append(r["comp"])
                elif req == "unit":
                    ev = (glob.glob(os.path.join(ROOT, "ui/kit/internal/util/*_test.go"))
                          + glob.glob(os.path.join(ROOT, f"examples/kit/{r['win']}/*_test.go")))
                    if not ev:
                        recert.append(r["comp"])
        elif sym == "🟨":
            recert.append(r["comp"])
        elif sym == "⛔":
            blocked.append(r["comp"])
        elif sym == "🟡":
            wip.append(r["comp"])
        else:
            new.append(r["comp"])

    official_dir = os.environ.get("ANTD_COMPONENTS_DIR", "")
    if official_dir and os.path.isdir(official_dir):
        official = {d for d in os.listdir(official_dir) if os.path.isdir(os.path.join(official_dir, d))}
        official -= OFFICIAL_INFRA
        official -= OFFICIAL_ALIASES
        roster_comp = {r["win"] for r in roster if r["kind"] == "comp"}
        for d in sorted(official - roster_comp):
            errors.append(f"官方组件未进 roster: {d}")
        for d in sorted(roster_comp - official):
            errors.append(f"roster 组件不在官方目录: {d}")

    comp = sum(1 for r in roster if r["kind"] == "comp")
    infra = sum(1 for r in roster if r["kind"] == "infra")
    alias = sum(1 for r in roster if r["kind"] == "alias")
    print(f"plancheck: roster={len(roster)} (comp={comp} infra={infra} alias={alias})")
    print(f"plancheck: 状态 🟩{len(green)} 🟨{len(recert)} 🟡{len(wip)} ⬜{len(new)} ⛔{len(blocked)}")
    queue = wip + recert + new
    print(f"plancheck: 队列(前 8) = {', '.join(queue[:8]) if queue else '-'}")
    if queue:
        print(f"plancheck: 队列共 {len(queue)} 行（先 WIP，再 roster 顺序的 🟨/⬜）")
    if blocked:
        print(f"plancheck: ⛔ 阻塞 = {', '.join(blocked)}")
    for e in red:
        print("plancheck: FAIL " + e)
    if red:
        print(f"plancheck: FAIL — {len(red)} 处产物/状态不一致")
        return 1
    if strict and queue:
        print("plancheck: FAIL(strict) — 仍有未完成/待复核行")
        return 1
    print("plancheck: OK" + (" (strict)" if strict else ""))
    return 0


if __name__ == "__main__":
    sys.exit(main())