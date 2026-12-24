#!/usr/bin/env python3
"""Static checks for an equity-research report.html. Standard library only.

Usage: python3 scripts/check_report.py path/to/report.html
Exit code 1 when any error is found; warnings never fail the run.
"""
import re
import sys
from html.parser import HTMLParser
from pathlib import Path

TEMPLATE = Path(__file__).resolve().parent.parent / "assets" / "report-template.html"
KINDS = {"fact", "infer", "judge", "assume"}
SAMPLE_MARKERS = ["Fictional Example", "Example Precision", "000000.XX", 'class="sample"', "(Fictional)", "Competitor A", "Example Corp"]
PLACEHOLDERS = re.compile(r"\{\{|\}\}|\bTODO\b|\bTBD\b|XXX|[Ll]orem ipsum")
PROXY_FLOW = re.compile(
    r"\b(?:large[- ]order|main[- ]capital|main[- ]force)\s+(?:net\s+)?(?:inflows?|outflows?|flows?)\b"
    r"|\bmain[- ]capital\b"
    r"|\u5927\u5355|\u4e3b\u529b(\u8d44\u91d1)?\u51c0?\u6d41[\u5165\u51fa]|\u4e3b\u529b\u8d44\u91d1", re.I)
REMOTE = re.compile(r"(https?:)?//", re.I)
REMOTE_URL = re.compile(r"url\(\s*['\"]?(https?:)?//", re.I)


class Scan(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.ids, self.hrefs, self.external, self.kinds = set(), [], [], []
        self.number_inputs, self.bad_ranges, self.dup_ids = 0, [], set()
        self.visuals = set()

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if a.get("id"):
            if a["id"] in self.ids:
                self.dup_ids.add(a["id"])
            self.ids.add(a["id"])
        href = a.get("href") or ""
        if tag == "a" and href.startswith("#") and len(href) > 1:
            self.hrefs.append(href[1:])
        if tag == "script" and a.get("src"):
            self.external.append(f"<script src={a['src']}>")
        if tag == "link" and href and not href.startswith(("data:", "#")):
            self.external.append(f"<link href={href}>")
        for attr in ("src", "href", "xlink:href", "poster", "data"):
            val = a.get(attr) or ""
            if tag != "a" and REMOTE.match(val):
                self.external.append(f"<{tag} {attr}={val}>")
        if REMOTE_URL.search(a.get("style") or ""):
            self.external.append(f"<{tag} style=...url(remote)>")
        if tag == "tr" and "data-kind" in a:
            self.kinds.append((a.get("id") or "?", a["data-kind"]))
        chart = a.get("data-chart")
        if chart:  # the payoff axis and sensitivity table belong to the scenario simulator
            self.visuals.add("scenario" if chart in ("payoff", "sensitivity") else chart)
        classes = (a.get("class") or "").split()
        for c in ("chain", "tree", "timeline"):
            if c in classes:
                self.visuals.add(c)
        if a.get("data-module") in ("scenario", "valuation"):
            self.visuals.add(a["data-module"])
        kind = (a.get("type") or "").lower()
        if tag == "input" and kind == "number":
            self.number_inputs += 1
        if tag == "input" and kind == "range":
            try:
                lo, hi, val = float(a.get("min", 0)), float(a.get("max", 100)), float(a.get("value", "nan"))
                if not lo <= val <= hi:
                    self.bad_ranges.append(a.get("name") or a.get("id") or "?")
            except ValueError:
                self.bad_ranges.append(a.get("name") or a.get("id") or "?")


def block(html, tag):
    """All <tag> blocks joined, so an extra block before or after the template's one is tolerated."""
    return "\n".join(re.findall(rf"<{tag}\b[^>]*>(.*?)</{tag}>", html, re.S | re.I))


def squash(text):
    return re.sub(r"\s+", " ", text).strip()


def main(path):
    html = Path(path).read_text(encoding="utf-8")
    errors, warnings = [], []

    if TEMPLATE.exists():
        tpl = TEMPLATE.read_text(encoding="utf-8")
        if squash(block(tpl, "style")) not in squash(block(html, "style")):
            errors.append("The template <style> was not preserved verbatim: copy the entire template and only append new rules at the end of <style>; do not rewrite or minify existing rules.")
        if squash(block(tpl, "script")) not in squash(block(html, "script")):
            errors.append("The template <script> was not preserved verbatim: use the inline script from the template without rewriting it.")
    else:
        warnings.append(f"Template {TEMPLATE} not found; style and script checks skipped.")

    for marker in SAMPLE_MARKERS:
        if marker in html:
            errors.append(f"Template example content remains: {marker}")
    body = (re.search(r"<body\b[^>]*>(.*)</body>", html, re.S | re.I) or [None, html])[1]
    for m in PLACEHOLDERS.finditer(re.sub(r"<script.*?</script>", "", body, flags=re.S)):
        errors.append(f"Possible placeholder: {m.group(0)}")
    if re.search(r"@import", block(html, "style")) or REMOTE_URL.search(block(html, "style")):
        errors.append("<style> references a remote resource (@import or remote url()).")

    scan = Scan()
    scan.feed(html)
    errors += [f"External resource dependency: {e}" for e in scan.external]
    for target in sorted(set(scan.hrefs) - scan.ids):
        errors.append(f"In-page link #{target} has no matching id.")
    for rid, kind in scan.kinds:
        if kind not in KINDS:
            errors.append(f"Evidence row {rid} has data-kind={kind!r}, which is not in {sorted(KINDS)}.")
    for dup in sorted(scan.dup_ids):
        errors.append(f"Duplicate id: {dup}")
    for name in scan.bad_ranges:
        errors.append(f"Slider {name} has an invalid value or one outside its min–max range.")
    plain = re.sub(r"\s+", "", re.sub(r"<script.*?</script>|<style.*?</style>|<[^>]+>", " ", body, flags=re.S))
    if len(plain) > 1500 and len(scan.visuals) < 3:
        warnings.append(f"Only {len(scan.visuals)} visualization types ({', '.join(sorted(scan.visuals)) or 'none'}): substantive research normally uses at least three; see the component table in report-design.md.")
    if scan.number_inputs:
        warnings.append(f"There are {scan.number_inputs} number inputs: interactive parameters should use sliders with input type=\"range\".")
    text = re.sub(r"<script.*?</script>|<style.*?</style>|<[^>]+>", " ", body, flags=re.S)
    if PROXY_FLOW.search(text):
        warnings.append("The report mentions large-order or main-capital flows. Trade-size or 'main capital' flow labels are not evidence of participant behavior; confirm they are not used as such.")

    for e in errors:
        print(f"ERROR  {e}")
    for w in warnings:
        print(f"WARN   {w}")
    print(f"{len(errors)} error(s), {len(warnings)} warning(s)")
    return 1 if errors else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
