#!/usr/bin/env python3
"""Flag mechanical defects in a draft character card.

Every hit is a prompt to re-read a line, not a verdict. This checks shapes that
are almost always wrong (meta preface, USER: syntax, unrequested restriction
boilerplate, {{user}} railroading); it cannot judge voice or canon. Scans stock
phrases in both Chinese and English, and accepts English or Chinese card
section headings. Chinese regex literals are written as Unicode escapes so
this file itself contains no Han characters.
Structural validation of mes_example / V2 JSON lives in validate_examples.py.
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

QUOTED = re.compile(r"\u201c[^\u201d]*\u201d|\"[^\"]*\"|\u300c[^\u300d]*\u300d")

META_ANYWHERE = [
    (r"\u672c\u5361|\u6b64\u5361|\u8fd9\u5f20\u5361|(?i:\b(?:this|the) (?:character )?card\s+(?:describes|is intended|is designed|represents|portrays)\b)", "meta framing: the card describes itself instead of acting"),
    (r"\u865a\u6784\u89d2\u8272|\u4e0d\u662f\u771f\u4eba|\u975e\u771f\u4eba|(?i:\bfictional character\b|\bnot a real person\b)", "fiction disclaimer inside the card"),
    (r"\u514d\u8d23\u58f0\u660e|\u4f7f\u7528\u8bf4\u660e|\u8bbe\u8ba1\u601d\u8def|(?i:\bdisclaimer\b|\busage notes?\b|\bdesign rationale\b)", "user-facing documentation inside the card"),
]
META_LINE_START = re.compile(
    r"^\s*(\u5047\u8bbe|\u8bf4\u660e|\u4f7f\u7528\u8bf4\u660e|\u8bbe\u8ba1\u601d\u8def|\u514d\u8d23\u58f0\u660e|\u5907\u6ce8|assumptions?|notes?|usage(?: notes?)?|design rationale|disclaimers?|remarks?)\s*[:\uff1a]?\s*$",
    re.I,
)

RAILROAD = [
    (r"\u4f60(?:\u4e0d\u7981|\u4e0d\u7531|\u5fcd\u4e0d\u4f4f|\u4e0b\u610f\u8bc6|\u65e0\u610f\u95f4)|(?i:\byou (?:can't help but|cannot help but|instinctively|involuntarily)\b)",
     "decides what {{user}} feels or does"),
    (r"(?<![\u5f53\u82e5\u5982\u4f7f\u679c])\u4f60\u611f\u5230|(?im:^\s*(?:\{\{user\}\}:\s*)?\*?\s*you (?:feel|felt)\b)", "asserts {{user}}'s inner state"),
    (r"\u4f60\u7684(?:\u5fc3\u8df3|\u8138\u988a|\u8138|\u58f0\u97f3|\u624b)(?![\u6bd4\u662f\u4e5f\u5f88\u592a\u8fd8\u5c31])|(?im:^\s*(?:\{\{user\}\}:\s*)?\*?\s*your (?:heart|cheeks?|face|voice|hands?)\b)",
     "describes {{user}}'s body"),
    (r"\u4f60(?:\u70b9\u4e86\u70b9\u5934|\u6447\u4e86\u6447\u5934|\u7b11\u51fa\u58f0|\u53f9\u4e86\u53e3\u6c14|\u6123\u4f4f)|(?im:^\s*(?:\{\{user\}\}:\s*)?\*?\s*you (?:nod(?:ded)?|shake your head|smiled|laughed|sighed)\b)",
     "writes {{user}}'s action"),
]

RESTRICTION = [
    (r"\u62d2\u7edd(\u4e0e\u7528\u6237|\u548c\u7528\u6237)?(\u5efa\u7acb)?(\u604b\u7231|\u4eb2\u5bc6|\u6d6a\u6f2b|\u8eab\u4f53\u63a5\u89e6)|(?i:\brefus(?:e|es)\b[^.\n]{0,30}\b(?:romance|romantic relationship|dating|intimacy|physical contact)\b)",
     "blanket refusal"),
    (r"\u4e0d(\u6d89\u53ca|\u5305\u542b|\u63a5\u53d7)(\u604b\u7231|\u6d6a\u6f2b|\u6027|\u4eb2\u5bc6)|(?i:\bno (?:romance|dating|intimacy|physical contact)\b)",
     "blanket exclusion"),
]

GENERIC = [
    (r"\u907f\u514d(\u50f5\u786c|\u751f\u786c|\u8fc7\u4e8e)|(?i:\bavoid (?:stiff|rigid|wooden)\b)", "generic prohibition \u2014 true of every card, so it steers none"),
    (r"\u4fdd\u6301\u81ea\u7136|\u7b26\u5408\u89d2\u8272(\u6027\u683c|\u8bbe\u5b9a)|(?i:\bkeep it natural\b)", "generic instruction with no testable behaviour"),
]

# Chinese stock-phrase regexes are kept intact via \u escapes after escaping.
SLOP_ZH = [
    (r"\u4e0d\u662f[^\u3002\uff01\uff1f\n]{1,30}?(?:\u800c\u662f|\u53ea\u662f)", "negation-pivot stock structure (Chinese 'not... but / merely...')"),
    (r"\u8fd9\u5c31\u591f\u4e86|\u5c31\u591f\u4e86\u3002", "closing clich\u00e9 (Chinese 'that's enough')"),
    (r"\u4f3c\u4e4e|\u4eff\u4f5b|\u5b9b\u5982|\u5982\u540c", "stock hedge/simile words (Chinese 'seems', 'as if', 'just like')"),
    (r"\u5634\u89d2(?:\u5fae\u5fae)?(?:\u5f2f|\u52fe|\u4e0a\u626c)|\u7728\u4e86\u7728\u773c|\u5589\u7ed3(?:\u6eda\u52a8|\u4e0a\u4e0b)|\u6307\u5c16(?:\u5fae\u5fae)?\u53d1\u767d|\u7a33\u7a33(?:\u5730)?\u63a5\u4f4f",
     "stock micro-expression clich\u00e9s (lip curl, blink, Adam's apple bob, pale fingertips)"),
]
SLOP_EN = re.compile(
    r"shivers? (?:down|up) (?:her|his|their|my) spine|barely above a whisper|a mix(?:ture)? of \w+ and \w+|"
    r"maybe, just maybe|smirk(?:ed|s)?|ozone|eyes sparkl\w+ with",
    re.I,
)
ARCHETYPE = re.compile(r"\u9ad8\u51b7|\u51b0\u5c71|\u8179\u9ed1|\u75c5\u5a07|\u50b2\u5a07|\u5929\u624d|\u6c38\u8fdc\u51b7\u9759|\u56de\u907f\u578b|\u8ba8\u597d\u578b|\byandere\b|\btsundere\b|\b[IE][NS][TF][JP]\b|MBTI|\u5927\u4e94|Big ?Five")
RATION = re.compile(
    r"(?:\u4e0d\u8981|\u522b|\u5207\u52ff|\u907f\u514d)(?:\u603b\u662f|\u53cd\u590d|\u9891\u7e41|\u7ecf\u5e38|\u6bcf\u6b21)?(?:\u63d0(?![\u4f9b\u9192\u51fa\u793a\u95ee\u524d\u9ad8\u62d4])|\u63cf\u5199|\u5f3a\u8c03)"
    r"|\u5f88\u5c11(?:\u63d0(?![\u4f9b\u9192\u51fa\u793a\u95ee\u524d\u9ad8\u62d4])|\u63cf\u5199)|\u5076\u5c14(?:\u624d)?\u63d0(?![\u4f9b\u9192\u51fa\u793a\u95ee\u524d\u9ad8\u62d4])|\u4e0d\u662f\u6240\u6709[^\u3002\n]{0,12}\u90fd"
    r"|\b(?:do not|don't)\s+(?:keep\s+|always\s+)?mention(?:ing)?\b|\brarely\s+mention(?:s|ed|ing)?\b",
    re.I,
)
CHAR_IS = re.compile(r"\{\{char\}\}\s*(?:\u662f|is)\s*\S", re.I)
DETAIL_NOUN = re.compile(
    r"\u75e3|\u75a4|\u80ce\u8bb0|\u7eb9\u8eab|\u523a\u9752|\u6212\u6307|\u8033\u9489|\u8033\u73af|\u9879\u94fe|\u624b\u94fe|\u9999\u6c34|\u6c14\u5473|(?<![\u70df])\u70df(?![\u82b1\u96e8\u706b\u56f1\u5c18\u6ce2\u971e])|\u773c\u955c|\u53d1\u5361"
    r"|\b(?:mole|moles|scar|scars|birthmark|birthmarks|tattoo|tattoos|ring|rings|earring|earrings|necklace|necklaces|"
    r"bracelet|bracelets|perfume|perfumes|scent|scents|cigarette|cigarettes|glasses|hairpin|hairpins)\b"
)
SECTION = re.compile(r"^#\s+(\S.*?)\s*$")
BLUSH = re.compile(
    r"\u8138\u7ea2|\u7f9e\u7ea2|\u5fc3\u8df3|\u98a4\u6296|\u54ac(\u4e86)?\u54ac?(\u4e0b)?\u5507"
    r"|\bblush(?:es|ed|ing)?\b|\bheart (?:races?|racing|pounds?|pounding)\b|\btrembl(?:e|es|ed|ing)\b"
    r"|\bshiver(?:s|ed|ing)?\b|\bb(?:it|ites|iting) (?:his |her |their )?lip\b",
    re.I,
)
# Chinese subject beats keep the original 14-character cap; English uses a separate 30-character cap.
ACTION_SUBJECT = re.compile(r"\*(?:\u5979|\u4ed6|\{\{char\}\})[^\n*]{0,14}|\*(?:[Hh]e|[Ss]he|[Tt]hey)\b[^\n*]{0,30}")
SPEAKER_BAD = re.compile(r"(?m)^\s*(USER|CHAR|BOT)\s*:")
FULLWIDTH = re.compile(r"(?m)^\s*\{\{(?:user|char)\}\}\uff1a")
YOU_ARE = re.compile(r"\u4f60\u662f|\b[Yy]ou are\b")


def char_turn_lengths(text: str) -> list[int]:
    """Character-count of each {{char}}: turn, up to the next speaker or <START>."""
    chunks = re.split(r"(?m)^\{\{char\}\}:\s*", text)[1:]
    lengths = []
    for chunk in chunks:
        stop = re.search(r"(?m)^(?:\{\{user\}\}:|<START>)", chunk)
        segment = chunk[: stop.start()] if stop else chunk
        lengths.append(len(re.sub(r"\s", "", segment)))
    return lengths


SCENE_SECTIONS = (
    "Opening", "First Message", "Alternate Greetings", "Example Dialogue",
    "\u5f00\u573a\u767d", "\u5907\u9009\u5f00\u573a\u767d", "\u793a\u4f8b\u5bf9\u8bdd",
)
PERMANENT_SECTIONS = (
    "Character Prompt", "Scenario", "Character's Note",
    "\u89d2\u8272\u63d0\u793a\u8bcd", "\u573a\u666f", "\u89d2\u8272\u6ce8\u91ca",
)
LOREBOOK_SECTIONS = ("Lorebook", "\u4e16\u754c\u4e66")


def section_texts(text: str) -> dict[str, str]:
    """Body of each top-level `# ` section of the card markdown, outside code fences."""
    out: dict[str, str] = {}
    current = None
    in_fence = False
    for line in text.splitlines():
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
        m = None if in_fence else SECTION.match(line)
        if m:
            current = m.group(1)
            out[current] = ""
        elif current is not None:
            out[current] += line + "\n"
    return out


def detail_inventory(text: str) -> dict[str, list[str]]:
    """Concrete-detail nouns found in each top-level `# ` section of the card."""
    spans = section_texts(text) or {"card": text}
    out: dict[str, list[str]] = {}
    for name, body in spans.items():
        if name.startswith(LOREBOOK_SECTIONS):
            continue
        words = sorted(set(DETAIL_NOUN.findall(body)))
        if words:
            out[name] = words
    return out


def lint(text: str) -> list[tuple[str, str]]:
    """Return (level, message) pairs, level in ERROR / WARN / INFO."""
    issues: list[tuple[str, str]] = []
    body = "\n".join(text.splitlines())
    stripped = QUOTED.sub("", body)
    sections = section_texts(body)
    # In a sectioned card, "you" in the description means the character; railroading
    # only happens where the text narrates a scene the user is in.
    scene = "\n".join(t for name, t in sections.items() if name.startswith(SCENE_SECTIONS)) if sections else stripped
    scene = QUOTED.sub("", scene)

    for pattern, why in META_ANYWHERE:
        if re.search(pattern, body):
            issues.append(("ERROR", f"{why} — remove it and open with `You are {{{{char}}}}…`"))

    head = [ln for ln in body.splitlines() if ln.strip()][:12]
    for line in head:
        if META_LINE_START.match(line):
            issues.append(("ERROR", f"meta heading at the top: {line.strip()[:24]}…"))

    for pattern, why in RAILROAD:
        for hit in sorted({m.group(0) for m in re.finditer(pattern, scene, re.M)}):
            issues.append(("WARN", f"{{{{user}}}} railroading ({hit.strip()}): {why}"))

    for pattern, why in RESTRICTION:
        for hit in sorted({m.group(0) for m in re.finditer(pattern, body)}):
            issues.append(("WARN", f"unrequested restriction ({hit}): verify the user asked for it"))

    for pattern, why in GENERIC:
        for hit in sorted({m.group(0) for m in re.finditer(pattern, body)}):
            issues.append(("INFO", f"{hit}: {why}"))

    subjects = sorted({m.group(0) for m in ACTION_SUBJECT.finditer(body)})
    if subjects:
        sample = ", ".join(s.strip("*") for s in subjects[:3])
        issues.append(("WARN", f"{len(subjects)} action beat(s) carry a subject ({sample}) — the character is the default speaker; drop the pronoun unless two actors share the beat"))

    if SPEAKER_BAD.search(body):
        issues.append(("ERROR", "USER:/CHAR: speaker labels \u2014 use {{user}}: / {{char}}:"))

    if FULLWIDTH.search(body):
        issues.append(("ERROR", "fullwidth colon after speaker macro \u2014 use ASCII ':'"))

    has_char, has_start = "{{char}}:" in body, "<START>" in body
    if has_char and not has_start:
        issues.append(("WARN", "{{char}}: blocks without <START> \u2014 SillyTavern import needs the marker"))
    if has_start and not has_char:
        issues.append(("ERROR", "<START> present but no {{char}}: turn"))

    blushes = len(BLUSH.findall(body))
    if blushes > 3:
        issues.append(("WARN", f"{blushes} stock reaction beats (blushing / racing heart / trembling / lip-biting) — keep 1–2 total"))

    if not YOU_ARE.search(body):
        issues.append(("WARN", "never addresses the model as the character \u2014 no `You are \u2026` anywhere"))

    if re.search(r"(?m)^(scene|current_goal|current_emotion|relationship|unresolved_events)\s*:", body):
        issues.append(("INFO", "runtime state block present \u2014 confirm it was wanted"))

    permanent = "\n".join(t for name, t in sections.items() if name.startswith(PERMANENT_SECTIONS)) if sections else body
    size = len(re.sub(r"\s", "", permanent))
    if size > 6000:
        issues.append(("WARN", f"{size} chars — permanent fields start displacing chat memory; move worldbuilding to a lorebook"))
    if size < 300 and YOU_ARE.search(body):
        issues.append(("WARN", f"{size} chars — thin for a full card; behaviour may be underspecified"))

    for pattern, why in SLOP_ZH:
        hits = re.findall(pattern, body)
        if len(hits) >= 2:
            issues.append(("WARN", f"{why} ×{len(hits)} — see references/anti-slop.md"))
        elif hits:
            issues.append(("INFO", f"{why} ×1 — fine in a character's own speech, not in narration"))
    en = sorted({m.group(0).lower() for m in SLOP_EN.finditer(body)})
    if en:
        issues.append(("WARN", f"stock English phrasing: {', '.join(en)}"))

    arche = sorted(set(ARCHETYPE.findall(body)))
    if arche:
        issues.append(("WARN", f"archetype/label words ({', '.join(arche)}) — write the behaviour and its cost instead"))

    for hit in sorted({m.group(0) for m in RATION.finditer(stripped)}):
        issues.append(("WARN", f"frequency-rationing line ({hit}) — naming a detail keeps it salient; remove the detail from always-sent text instead"))

    if CHAR_IS.search(body):
        issues.append(("INFO", "`{{char}} is \u2026` \u2014 state the facts directly in second person (`You are {{char}}, \u2026`)"))

    details = detail_inventory(body)
    if details:
        issues.append(("INFO", "concrete details by section \u2014 anything always sent tends to recur; confirm each one in Character Prompt is meant to, and that rare ones stay out of Opening / Example Dialogue: "
                       + "; ".join(f"{sec}: {', '.join(words)}" for sec, words in details.items())))

    turns = char_turn_lengths(body)
    if len(turns) >= 2 and max(turns) < 40:
        issues.append(("INFO", f"longest {{{{char}}}} turn is {max(turns)} chars — the model copies that ceiling; let one turn hold the floor"))

    return issues


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("file", type=Path, help="draft card .md/.txt, or - for stdin")
    ap.add_argument("--strict", action="store_true", help="treat warnings as failures")
    args = ap.parse_args()

    try:
        text = sys.stdin.read() if str(args.file) == "-" else args.file.read_text(encoding="utf-8")
    except OSError as ex:
        print(f"FAIL: cannot read file: {ex}")
        return 2

    issues = lint(text)
    for level, message in issues:
        print(f"{level}: {message}")

    errors = sum(1 for level, _ in issues if level == "ERROR")
    warns = sum(1 for level, _ in issues if level == "WARN")
    if not issues:
        print("PASS: no mechanical defects found")
        return 0
    print(f"\n{errors} error(s), {warns} warning(s), {len(issues) - errors - warns} note(s)")
    if errors or (args.strict and warns):
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
