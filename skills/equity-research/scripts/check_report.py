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
SAMPLE_MARKERS = ["虚构示例", "示例精密", "000000.XX", 'class="sample"', "（虚构）", "竞争者 A", "示例公司"]
PLACEHOLDERS = re.compile(r"\{\{|\}\}|\bTODO\b|\bTBD\b|XXX|[Ll]orem ipsum")
PROXY_FLOW = re.compile(r"大单|主力(资金)?净?流[入出]|主力资金")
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
            errors.append("模板 <style> 未原样保留：复制模板整份文件，只在 <style> 末尾追加新规则，不改写或压缩已有规则。")
        if squash(block(tpl, "script")) not in squash(block(html, "script")):
            errors.append("模板 <script> 未原样保留：请使用模板中的内联脚本，不要重写。")
    else:
        warnings.append(f"找不到模板 {TEMPLATE}，跳过样式与脚本核对。")

    for marker in SAMPLE_MARKERS:
        if marker in html:
            errors.append(f"残留模板示例内容：{marker}")
    body = (re.search(r"<body\b[^>]*>(.*)</body>", html, re.S | re.I) or [None, html])[1]
    for m in PLACEHOLDERS.finditer(re.sub(r"<script.*?</script>", "", body, flags=re.S)):
        errors.append(f"疑似占位符：{m.group(0)}")
    if re.search(r"@import", block(html, "style")) or REMOTE_URL.search(block(html, "style")):
        errors.append("<style> 引用了远程资源（@import 或远程 url()）。")

    scan = Scan()
    scan.feed(html)
    errors += [f"外部资源依赖：{e}" for e in scan.external]
    for target in sorted(set(scan.hrefs) - scan.ids):
        errors.append(f"页内链接 #{target} 没有对应 id。")
    for rid, kind in scan.kinds:
        if kind not in KINDS:
            errors.append(f"证据行 {rid} 的 data-kind={kind!r} 不在 {sorted(KINDS)} 中。")
    for dup in sorted(scan.dup_ids):
        errors.append(f"id 重复：{dup}")
    for name in scan.bad_ranges:
        errors.append(f"滑块 {name} 的 value 不在 min–max 范围内，或数值无效。")
    plain = re.sub(r"\s+", "", re.sub(r"<script.*?</script>|<style.*?</style>|<[^>]+>", " ", body, flags=re.S))
    if len(plain) > 1500 and len(scan.visuals) < 3:
        warnings.append(f"只有 {len(scan.visuals)} 种可视化（{', '.join(sorted(scan.visuals)) or '无'}）：实质性研究通常至少用三种，见 report-design.md 的组件表。")
    if scan.number_inputs:
        warnings.append(f"有 {scan.number_inputs} 个数字输入框：交互参数应使用滑块 input type=\"range\"。")
    text = re.sub(r"<script.*?</script>|<style.*?</style>|<[^>]+>", " ", body, flags=re.S)
    if PROXY_FLOW.search(text):
        warnings.append("报告出现“大单/主力资金流”：这类按单笔大小划分的数据不能作为任何参与者行为的证据，确认它没有被当作依据。")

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
