#!/usr/bin/env python3
"""Check a character bible for completeness before rendering it into a card.

Structural only: it confirms the thirteen sections exist and carry the parts the
renderer and the probes depend on. It cannot tell whether the character is good.
Layout and rationale: references/character-bible.md. English headings and tags
are canonical; Chinese headings and tags are also recognised.
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

# Canonical English section name -> tuple of accepted heading prefixes (English + Chinese).
SECTION_ALIASES = {
    "Identity and Present": ("Identity and Present", "\u8eab\u4efd\u4e0e\u6b64\u523b"),
    "Perceptual Filter": ("Perceptual Filter", "\u8ba4\u77e5\u6ee4\u955c"),
    "Motivations": ("Motivation", "\u52a8\u673a"),
    "Surface and Truth": ("Surface and Truth", "\u8868\u5c42\u4e0e\u771f\u76f8"),
    "Contradictions": ("Contradiction", "\u77db\u76fe"),
    "Situational Reactions": ("Situational Reactions", "\u60c5\u5883\u53cd\u5e94"),
    "Emotion": ("Emotion", "\u60c5\u7eea"),
    "Relationships": ("Relationship", "\u5173\u7cfb"),
    "Outside the Plot": ("Outside the Plot", "Life Outside the Plot", "\u4e3b\u7ebf\u4e4b\u5916"),
    "Voice": ("Voice", "\u58f0\u97f3"),
    "Knowledge Boundary": ("Knowledge Boundary", "\u77e5\u8bc6\u8fb9\u754c"),
    "Arc": ("Arc", "\u5f27\u7ebf"),
    "Appearance": ("Appearance", "\u5916\u8c8c"),
}
SECTIONS = list(SECTION_ALIASES)
HEADING = re.compile(r"(?m)^##\s*(\d+)\s*[.\u3001\uff0e]?\s*(\S[^\n]*)$")
LIST_ITEM = re.compile(r"(?m)^\s*(?:[-*+]|\d+[.\u3001)])\s+\S")
TAGGED_SAMPLE = re.compile(
    r"(?m)^\s*(?:[-*+]\s*)?\[(?!(?:"
    r"inferred|core|situational|background|others['\u2019] impression|"
    r"\u63a8\u65ad|\u5e38\u9a7b|\u60c5\u5883|\u80cc\u666f|\u4ed6\u4eba\u5370\u8c61"
    r")\])[^\]\n]+\]\s*\S",
    re.I,
)
CONDITION = re.compile(
    r"\u5f53[^\u3002\u3002\n]{0,30}(?:\u65f6|\u7684\u65f6\u5019)|"
    r"\u5982\u679c|\u53ea\u6709|\u9664\u975e|\u4e00\u65e6|\u53ea\u8981|\u82e5\u662f|"
    r"\u7684\u65f6\u5019|\u60c5\u51b5\u4e0b|"
    r"\bwhen\b|\bwhenever\b|\bif\b|\bonly if\b|\bunless\b|\bonce\b|\bas soon as\b|\bin cases? where\b",
    re.I,
)
SALIENCE = re.compile(
    r"\[(core|situational|background|\u5e38\u9a7b|\u60c5\u5883|\u80cc\u666f)\]",
    re.I,
)
CANONICAL_TAG = {
    "core": "core", "\u5e38\u9a7b": "core",
    "situational": "situational", "\u60c5\u5883": "situational",
    "background": "background", "\u80cc\u666f": "background",
}
LABELS = re.compile(
    r"\u9ad8\u51b7|\u51b0\u5c71|\u8179\u9ed1|\u75c5\u5a07|\u50b2\u5a07|\u5929\u624d|"
    r"\u6c38\u8fdc\u51b7\u9759|\u56de\u907f\u578b|\u8ba8\u597d\u578b|\u5927\u4e94|"
    r"\byandere\b|\btsundere\b|\b[IE][NS][TF][JP]\b|MBTI|Big ?Five"
)
OMITTED = re.compile(r"^\s*(?:omitted|\u7701\u7565)\s*[:\uff1a]", re.I)
FEAR = re.compile(r"\u6015|\u6050\u60e7|\u62c5\u5fc3|\bfear\b|\bafraid\b|\bdread\b|\bfears\b", re.I)
BOTTOM_LINE = re.compile(
    r"\u5e95\u7ebf|\u7edd\u4e0d|\u4e0d\u4f1a|\u4e0d\u80af|"
    r"\bbottom line\b|\bnever\b|\bwill not\b|\bwon't\b",
    re.I,
)


def split_sections(text: str) -> dict[str, str]:
    """Map canonical English section name -> body for every recognised heading."""
    found: dict[str, str] = {}
    matches = list(HEADING.finditer(text))
    for i, m in enumerate(matches):
        title = m.group(2).strip()
        end = matches[i + 1].start() if i + 1 < len(matches) else len(text)
        body = text[m.end():end].strip()
        for name, prefixes in SECTION_ALIASES.items():
            if any(title.lower().startswith(p.lower()) for p in prefixes):
                found[name] = body
                break
    return found


def check(text: str) -> list[tuple[str, str]]:
    """Return (level, message) pairs, level in ERROR / WARN / INFO."""
    issues: list[tuple[str, str]] = []
    sections = split_sections(text)

    for name in SECTIONS:
        if name not in sections:
            issues.append(("ERROR", f"missing section: {name} (write `Omitted: <reason>` if it has nothing true to say)"))
        elif not sections[name]:
            issues.append(("ERROR", f"empty section: {name} — fill it or write `Omitted: <reason>`"))

    def body(name: str) -> str | None:
        b = sections.get(name)
        return None if b is None or not b or OMITTED.match(b) else b

    if (b := body("Situational Reactions")) is not None:
        n = len(LIST_ITEM.findall(b))
        if n < 5:
            issues.append(("WARN", f"Situational Reactions has {n} list item(s); five to eight triggers give the card and the probes enough to work with"))

    if (b := body("Contradictions")) is not None and not CONDITION.search(b):
        issues.append(("WARN", "Contradictions names forces but no condition (when / if / only when / \u2026) saying when each side wins"))

    if (b := body("Motivations")) is not None:
        missing = [w for w, pat in (("fear", FEAR), ("bottom line", BOTTOM_LINE)) if not pat.search(b)]
        if missing:
            issues.append(("WARN", f"Motivations lacks {', '.join(missing)} — models lose fears and moral limits first"))

    if (b := body("Voice")) is not None:
        n = len(TAGGED_SAMPLE.findall(b))
        if n < 4:
            issues.append(("WARN", f"Voice has {n} situation-tagged sample line(s) like `- [complimented] \"…\"`; six to twelve across registers"))

    if (b := body("Appearance")) is not None and not SALIENCE.search(b):
        issues.append(("WARN", "Appearance has no salience tags \u2014 mark concrete details [core] / [situational] / [background]"))

    tags = [CANONICAL_TAG[t.lower()] for t in SALIENCE.findall(text)]
    if tags:
        counts = {t: tags.count(t) for t in ("core", "situational", "background")}
        issues.append(("INFO", "salience tags: " + ", ".join(f"[{k}]×{v}" for k, v in counts.items())))
        resident = [ln.strip()[:40] for ln in text.splitlines()
                    if re.search(r"\[(core|\u5e38\u9a7b)\]", ln, re.I)]
        if resident:
            issues.append(("INFO", "[core] details go into every turn \u2014 confirm each should recur: " + " | ".join(resident)))

    labels = sorted(set(LABELS.findall(text)))
    if labels:
        issues.append(("WARN", f"personality labels ({', '.join(labels)}) — they change what the model says, not what it does; write the behaviour"))

    inferred = [ln.strip().lstrip("-*+ ").strip()[:60] for ln in text.splitlines()
                if re.search(r"\[(inferred|\u63a8\u65ad)\]", ln, re.I)]
    if inferred:
        issues.append(("INFO", f"{len(inferred)} line(s) marked [inferred] — summarise them for the user to confirm:\n  " + "\n  ".join(inferred)))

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
