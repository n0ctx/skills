#!/usr/bin/env python3
"""Count how often given details recur in a roleplay transcript.

Feed it the probe transcript and the concrete details tagged in the bible.
It reports, per term, total mentions and how many {{char}} turns mention it.
There is no agreed normal rate; the counts are for a person to judge.
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path


def char_turns(text: str, char_label: str, user_label: str) -> list[str]:
    """Split a transcript on speaker labels and return the character's turns."""
    labels = "|".join(re.escape(x) for x in (char_label, user_label))
    marks = list(re.finditer(rf"(?m)^\s*({labels})\s*[:：]", text))
    if not marks:
        return [text]
    turns = []
    for i, m in enumerate(marks):
        end = marks[i + 1].start() if i + 1 < len(marks) else len(text)
        if m.group(1) == char_label:
            turns.append(text[m.end():end])
    return turns


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("file", type=Path, help="transcript, or - for stdin")
    ap.add_argument("--terms", required=True, help="comma-separated details, e.g. mole,ring,cigarette")
    ap.add_argument("--char", default="{{char}}", help="speaker label of the character (default {{char}})")
    ap.add_argument("--user", default="{{user}}", help="speaker label of the user (default {{user}})")
    args = ap.parse_args()
    try:
        text = sys.stdin.read() if str(args.file) == "-" else args.file.read_text(encoding="utf-8")
    except OSError as ex:
        print(f"FAIL: cannot read file: {ex}")
        return 2

    terms = [t.strip() for t in re.split(r"[,\uff0c\u3001]", args.terms) if t.strip()]
    turns = char_turns(text, args.char, args.user)
    if not re.search(rf"(?m)^\s*{re.escape(args.char)}\s*[:：]", text):
        print(f"WARN: no `{args.char}:` speaker labels found; counting the whole text, user lines included")
    print(f"{len(turns)} character turn(s)")
    for term in terms:
        total = sum(t.count(term) for t in turns)
        hit = sum(1 for t in turns if term in t)
        print(f"{term}: {total} mention(s) in {hit}/{len(turns)} turn(s)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
