#!/usr/bin/env python3
"""Check a character bible for completeness before rendering it into a card.

Structural only: it confirms the thirteen sections exist and carry the parts the
renderer and the probes depend on. It cannot tell whether the character is good.
Layout and rationale: references/character-bible.md.
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

SECTIONS = [
    "身份与此刻", "认知滤镜", "动机", "表层与真相", "矛盾", "情境反应", "情绪",
    "关系", "主线之外", "声音", "知识边界", "弧线", "外貌",
]
HEADING = re.compile(r"(?m)^##\s*(\d+)\s*[.、．]?\s*(\S[^\n]*)$")
LIST_ITEM = re.compile(r"(?m)^\s*(?:[-*+]|\d+[.、)])\s+\S")
TAGGED_SAMPLE = re.compile(r"(?m)^\s*(?:[-*+]\s*)?\[(?!推断\]|常驻\]|情境\]|背景\]|他人印象\])[^\]\n]+\]\s*\S")
CONDITION = re.compile(r"当[^。\n]{0,30}(?:时|的时候)|如果|只有|除非|一旦|只要|若是|的时候|情况下")
SALIENCE = re.compile(r"\[(常驻|情境|背景)\]")
LABELS = re.compile(r"高冷|冰山|腹黑|病娇|傲娇|天才|永远冷静|回避型|讨好型|\b[IE][NS][TF][JP]\b|MBTI|大五|Big ?Five")
OMITTED = re.compile(r"^\s*省略\s*[:：]")


def split_sections(text: str) -> dict[str, str]:
    """Map section name -> body for every recognised heading."""
    found: dict[str, str] = {}
    matches = list(HEADING.finditer(text))
    for i, m in enumerate(matches):
        title = m.group(2).strip()
        end = matches[i + 1].start() if i + 1 < len(matches) else len(text)
        body = text[m.end():end].strip()
        for name in SECTIONS:
            if title.startswith(name):
                found[name] = body
                break
    return found


def check(text: str) -> list[tuple[str, str]]:
    """Return (level, message) pairs, level in ERROR / WARN / INFO."""
    issues: list[tuple[str, str]] = []
    sections = split_sections(text)

    for name in SECTIONS:
        if name not in sections:
            issues.append(("ERROR", f"missing section: {name} (write `省略：<理由>` if it has nothing true to say)"))
        elif not sections[name]:
            issues.append(("ERROR", f"empty section: {name} — fill it or write `省略：<理由>`"))

    def body(name: str) -> str | None:
        b = sections.get(name)
        return None if b is None or not b or OMITTED.match(b) else b

    if (b := body("情境反应")) is not None:
        n = len(LIST_ITEM.findall(b))
        if n < 5:
            issues.append(("WARN", f"情境反应 has {n} list item(s); five to eight triggers give the card and the probes enough to work with"))

    if (b := body("矛盾")) is not None and not CONDITION.search(b):
        issues.append(("WARN", "矛盾 names forces but no condition (当/如果/只有…) saying when each side wins"))

    if (b := body("动机")) is not None:
        missing = [w for w, pat in (("怕", r"怕|恐惧|担心"), ("底线", r"底线|绝不|不会|不肯"))
                   if not re.search(pat, b)]
        if missing:
            issues.append(("WARN", f"动机 lacks {'、'.join(missing)} — models lose fears and moral limits first"))

    if (b := body("声音")) is not None:
        n = len(TAGGED_SAMPLE.findall(b))
        if n < 4:
            issues.append(("WARN", f"声音 has {n} situation-tagged sample line(s) like `- [被夸] “…”`; six to twelve across registers"))

    if (b := body("外貌")) is not None and not SALIENCE.search(b):
        issues.append(("WARN", "外貌 has no salience tags — mark concrete details [常驻] / [情境] / [背景]"))

    tags = SALIENCE.findall(text)
    if tags:
        counts = {t: tags.count(t) for t in ("常驻", "情境", "背景")}
        issues.append(("INFO", "salience tags: " + ", ".join(f"[{k}]×{v}" for k, v in counts.items())))
        resident = [ln.strip()[:40] for ln in text.splitlines() if "[常驻]" in ln]
        if resident:
            issues.append(("INFO", "[常驻] details go into every turn — confirm each should recur: " + " | ".join(resident)))

    labels = sorted(set(LABELS.findall(text)))
    if labels:
        issues.append(("WARN", f"personality labels ({'、'.join(labels)}) — they change what the model says, not what it does; write the behaviour"))

    inferred = [ln.strip().lstrip("-*+ ").strip()[:60] for ln in text.splitlines() if "[推断]" in ln]
    if inferred:
        issues.append(("INFO", f"{len(inferred)} line(s) marked [推断] — summarise them for the user to confirm:\n  " + "\n  ".join(inferred)))

    return issues


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("file", type=Path, help="bible .md, or - for stdin")
    args = ap.parse_args()
    try:
        text = sys.stdin.read() if str(args.file) == "-" else args.file.read_text(encoding="utf-8")
    except OSError as ex:
        print(f"FAIL: cannot read file: {ex}")
        return 2

    issues = check(text)
    for level, message in issues:
        print(f"{level}: {message}")
    errors = sum(1 for level, _ in issues if level == "ERROR")
    warns = sum(1 for level, _ in issues if level == "WARN")
    if not errors and not warns:
        print("PASS: bible structure complete")
        return 0
    print(f"\n{errors} error(s), {warns} warning(s)")
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
