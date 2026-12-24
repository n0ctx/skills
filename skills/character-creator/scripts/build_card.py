#!/usr/bin/env python3
"""Build Character Card V2 JSON from card markdown.

Reads the layout in references/output-templates.md#card-markdown: top-level
headings Character Prompt, Scenario, Opening, Alternate Greetings,
Example Dialogue, Lorebook, Character's Note.
Fenced code blocks directly under a heading are unwrapped. The bible is never
part of the card and is ignored if present. Chinese headings and lorebook
meta labels are also accepted for backwards compatibility.
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

# Canonical English heading -> V2 field, plus accepted Chinese aliases.
FIELD_ALIASES = {
    "Character Prompt": "description",
    "Scenario": "scenario",
    "Opening": "first_mes",
    "First Message": "first_mes",
    "Alternate Greetings": "alternate_greetings",
    "Example Dialogue": "mes_example",
    "Lorebook": "character_book",
    "Character's Note": "depth_prompt",
    "\u89d2\u8272\u63d0\u793a\u8bcd": "description",
    "\u573a\u666f": "scenario",
    "\u5f00\u573a\u767d": "first_mes",
    "\u5907\u9009\u5f00\u573a\u767d": "alternate_greetings",
    "\u793a\u4f8b\u5bf9\u8bdd": "mes_example",
    "\u4e16\u754c\u4e66": "character_book",
    "\u89d2\u8272\u6ce8\u91ca": "depth_prompt",
}
EXPECTED_HEADINGS = "Character Prompt, Scenario, Opening, Alternate Greetings, Example Dialogue, Lorebook, Character's Note"
FENCE = re.compile(r"^```[^\n]*\n(.*?)\n?```$", re.S)
META = re.compile(r"^(keywords?|keys?|constant|\u5173\u952e\u8bcd|\u5e38\u9a7b)\s*[:\uff1a]\s*(.*)$", re.I)


def unwrap(body: str) -> str:
    body = body.strip()
    m = FENCE.match(body)
    return m.group(1).strip() if m else body


def split_headings(text: str, level: int) -> list[tuple[str, str]]:
    """Split on `#`*level headings that sit outside code fences.

    Returns (title, body) pairs; text before the first heading is dropped.
    """
    marker = re.compile(rf"^{'#' * level}\s+(\S.*?)\s*$")
    parts: list[tuple[str, list[str]]] = []
    in_fence = False
    for line in text.splitlines():
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
        m = None if in_fence else marker.match(line)
        if m:
            parts.append((m.group(1), []))
        elif parts:
            parts[-1][1].append(line)
    return [(title, "\n".join(lines)) for title, lines in parts]


def split_top(text: str) -> dict[str, str]:
    out: dict[str, str] = {}
    for title, body in split_headings(text, 1):
        key = title.split("/")[0].strip()
        if key in FIELD_ALIASES:
            out[FIELD_ALIASES[key]] = body
        else:
            print(f"WARN: ignored unknown heading `# {title}` — expected one of: {EXPECTED_HEADINGS}", file=sys.stderr)
    return out


def parse_book(body: str) -> list[dict]:
    entries = []
    for i, (title, entry_body) in enumerate(split_headings(unwrap(body), 2)):
        keys: list[str] = []
        constant = False
        content_lines = []
        for line in unwrap(entry_body).splitlines():
            meta = META.match(line.strip())
            if meta and not content_lines:
                label, value = meta.group(1).lower(), meta.group(2).strip()
                if label in ("keyword", "keywords", "keys", "\u5173\u952e\u8bcd"):
                    keys = [k.strip() for k in re.split(r"[,\uff0c\u3001]", value) if k.strip()]
                else:
                    constant = value.lower() in ("yes", "true", "1", "\u662f")
                continue
            content_lines.append(line)
        entries.append({
            "id": i + 1,
            "name": title,
            "comment": title,
            "keys": keys,
            "secondary_keys": [],
            "content": "\n".join(content_lines).strip(),
            "enabled": True,
            "constant": constant,
            "selective": False,
            "case_sensitive": False,
            "insertion_order": 100,
            "priority": 10,
            "position": "after_char",
            "extensions": {},
        })
    return entries


def build(text: str, name: str) -> dict:
    parts = split_top(text)
    if "description" not in parts or "first_mes" not in parts:
        raise ValueError("card markdown needs at least `# Character Prompt` and `# Opening`")
    greetings = [g.strip() for g in re.split(r"(?m)^---\s*$", unwrap(parts.get("alternate_greetings", ""))) if g.strip()]
    data = {
        "name": name,
        "description": unwrap(parts["description"]),
        "personality": "",
        "scenario": unwrap(parts.get("scenario", "")),
        "first_mes": unwrap(parts["first_mes"]),
        "mes_example": unwrap(parts.get("mes_example", "")),
        "creator_notes": "",
        "system_prompt": "",
        "post_history_instructions": "",
        "alternate_greetings": greetings,
        "tags": [],
        "creator": "",
        "character_version": "1.0",
        "extensions": {},
    }
    if "character_book" in parts:
        entries = parse_book(parts["character_book"])
        for e in entries:
            if not e["keys"] and not e["constant"]:
                print(f"WARN: lorebook entry `{e['name']}` has no keys and is not constant; it will never fire", file=sys.stderr)
        if entries:
            data["character_book"] = {"name": f"{name} lorebook", "entries": entries, "extensions": {}}
    note = unwrap(parts.get("depth_prompt", ""))
    if note:
        data["extensions"]["depth_prompt"] = {"prompt": note, "depth": 4, "role": "system"}
    return {"spec": "chara_card_v2", "spec_version": "2.0", "data": data}


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("file", type=Path, help="card markdown, or - for stdin")
    ap.add_argument("--name", required=True, help="character name for data.name")
    ap.add_argument("-o", "--output", type=Path, help="write JSON here instead of stdout")
    args = ap.parse_args()
    try:
        text = sys.stdin.read() if str(args.file) == "-" else args.file.read_text(encoding="utf-8")
        card = build(text, args.name)
    except (OSError, ValueError) as ex:
        print(f"FAIL: {ex}", file=sys.stderr)
        return 2
    out = json.dumps(card, ensure_ascii=False, indent=2)
    if args.output:
        args.output.write_text(out + "\n", encoding="utf-8")
        book = card["data"].get("character_book", {}).get("entries", [])
        print(f"wrote {args.output}: {len(card['data']['alternate_greetings'])} alternate greeting(s), "
              f"{len(book)} lorebook entr{'y' if len(book) == 1 else 'ies'}, "
              f"character's note {'yes' if 'depth_prompt' in card['data']['extensions'] else 'no'}")
    else:
        print(out)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
