#!/usr/bin/env python3
"""Validate SillyTavern-style dialogue examples or Character Card V2 JSON (incl. lorebook and Character's Note).

Structural check only; not a measure of character quality or canon accuracy.
"""
from __future__ import annotations

import argparse
import json
import re
from pathlib import Path

SPEAKER = re.compile(r"^\s*\{\{(user|char)\}\}:\s*", re.IGNORECASE)
FULLWIDTH = re.compile(r"^\s*\{\{(?:user|char)\}\}：", re.IGNORECASE)
REQUIRED_V2 = ("name", "description", "personality", "scenario", "first_mes", "mes_example")
NON_EMPTY_V2 = ("name", "description", "first_mes")


def validate_examples(text: str) -> list[str]:
    errors = []
    blocks = [part.strip() for part in re.split(r"(?m)^<START>\s*$", text) if part.strip()]
    if not re.search(r"(?m)^<START>\s*$", text):
        return ["Missing standalone <START> marker before examples."]
    preface = text.split("<START>", 1)[0].strip()
    if preface:
        errors.append("Unexpected content before first <START> marker.")
    for i, block in enumerate(blocks, 1):
        speakers = []
        for line in block.splitlines():
            if FULLWIDTH.match(line):
                errors.append(f"Block {i}: use ASCII ':' after speaker macro.")
            m = SPEAKER.match(line)
            if m:
                speakers.append(m.group(1).lower())
        if not speakers or "user" not in speakers or "char" not in speakers:
            errors.append(f"Block {i}: needs {{user}} and {{char}} role labels.")
        if speakers and speakers[0] != "user":
            errors.append(f"Block {i}: start with {{user}} for portable examples.")
        if any(a == b for a, b in zip(speakers, speakers[1:])):
            errors.append(f"Block {i}: repeated speaker label in sequence.")
    return errors


def validate_v2(card: dict) -> list[str]:
    errors = []
    if card.get("spec") != "chara_card_v2" or card.get("spec_version") != "2.0":
        errors.append("Expected spec=chara_card_v2 and spec_version=2.0.")
    data = card.get("data")
    if not isinstance(data, dict):
        return errors + ["data must be an object."]
    for key in REQUIRED_V2:
        if not isinstance(data.get(key), str):
            errors.append(f"Missing data.{key} (must be a string, may be empty).")
        elif key in NON_EMPTY_V2 and not data[key].strip():
            errors.append(f"Empty data.{key}.")
    if isinstance(data.get("mes_example"), str) and data["mes_example"].strip():
        errors.extend(validate_examples(data["mes_example"]))
    greetings = data.get("alternate_greetings", [])
    if not isinstance(greetings, list) or not all(isinstance(g, str) and g.strip() for g in greetings):
        errors.append("alternate_greetings must be a list of non-empty strings.")
    book = data.get("character_book")
    if book is not None:
        entries = book.get("entries") if isinstance(book, dict) else None
        if not isinstance(entries, list):
            errors.append("character_book.entries must be a list.")
        else:
            for i, entry in enumerate(entries, 1):
                if not isinstance(entry, dict):
                    errors.append(f"character_book entry {i} must be an object.")
                    continue
                keys = entry.get("keys")
                if not entry.get("constant") and (not isinstance(keys, list) or not any(str(k).strip() for k in keys)):
                    errors.append(f"character_book entry {i}: needs keys unless constant.")
                if not isinstance(entry.get("content"), str) or not entry["content"].strip():
                    errors.append(f"character_book entry {i}: empty content.")
    note = data.get("extensions", {}).get("depth_prompt") if isinstance(data.get("extensions"), dict) else None
    if note is not None and not (isinstance(note, dict) and isinstance(note.get("prompt"), str) and isinstance(note.get("depth"), int)):
        errors.append("extensions.depth_prompt needs a string prompt and an integer depth.")
    return errors


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("file", type=Path, help="mes_example .txt or Character Card V2 .json")
    args = ap.parse_args()
    try:
        txt = args.file.read_text(encoding="utf-8")
        issues = validate_v2(json.loads(txt)) if args.file.suffix.lower() == ".json" else validate_examples(txt)
    except (OSError, ValueError, TypeError) as ex:
        print(f"FAIL: cannot read or parse file: {ex}")
        return 2
    if issues:
        for issue in issues:
            print(f"FAIL: {issue}")
        return 1
    print("PASS: structural format check")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
