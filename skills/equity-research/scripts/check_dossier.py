#!/usr/bin/env python3
"""Acceptance checks for an equity-research dossier (schema_version 3; 2 is read as legacy). Standard
library only.

Usage: python3 scripts/check_dossier.py path/to/dossier.json [--home DIR]   (on Windows: python or py)

A review dossier is compared with its prior, which is resolved under the research home (see er.py);
--home overrides the resolution.
Implements the items marked "script" in references/acceptance.md; item ids (F3, D3, ...) match
that file. Exit code 1 when any error is found; warnings never fail the run. Errors in an
item listed in a gap's `waives` or in `not_applicable` become warnings, if that item may be
exempted (see EXEMPTABLE).
"""
import json
import math
import re
import sys
from datetime import date, datetime
from pathlib import Path

ROUTES = {"holding_check", "company", "industry", "review"}
BASE_ROUTES = {"holding_check", "company", "industry"}
ACTIONS = {"buy", "add", "hold", "trim", "sell", "wait", "avoid"}
SOURCE_KINDS = {"primary", "data_vendor", "secondary", "media", "user"}
ANCHORS = {"valuation", "issuance_price", "buyback", "incentive_price", "block_trade",
           "pledge_line", "financing_cost", "book_value", "traded_price", "deal_price",
           "conversion_price", "cost_curve", "other_constraint", "event"}
BAD_ANCHORS = {"moving_average", "bollinger", "chip_distribution", "user_cost", "technical"}
# Technical-analysis levels used as a reason. Deliberately narrow: cost prices,
# cash cost curves, and bare EMA (the European Medicines Agency) are legitimate and must not match.
# Chinese alternatives are kept verbatim (as Unicode escapes) so legacy Chinese dossiers are still checked.
TA_TEXT = re.compile(
    r"\u5747\u7ebf|(?<![\u8fd1\u8fc7])\d+\s*\u65e5\u5747?\u7ebf(?![\u4e0a\u4e0b]\u9500)|\b[Ee]?MA\s?\d+\b|\u79fb\u52a8\u5e73\u5747|\u5e03\u6797|\bBOLL\b|\u7b79\u7801\u5206\u5e03|\u7b79\u7801\u5cf0|\u652f\u6491\u4f4d|\u538b\u529b\u4f4d|\u963b\u529b\u4f4d|\u9ec4\u91d1\u5206\u5272|MACD|KDJ|\bRSI\b|\u6301\u4ed3\u6210\u672c|\u4e70\u5165\u6210\u672c|\u4f60\u7684\u6210\u672c|\u7528\u6237\u6210\u672c|\u56de\u672c|"
    r"\bmoving averages?\b|\b(?:MA|EMA)\s*\d+\b|\b(?:Bollinger|BOLL)\b|"
    r"\bchip (?:distribution|peak)\b|\b(?:support|resistance) levels?\b|"
    r"\b(?:Fibonacci retracement|golden ratio|MACD|KDJ|RSI)\b|"
    r"\b(?:position|holding|purchase) costs?\b|\bbreak[- ]even\b|"
    r"\b(?:your|user(?:'s)?)\s+cost[- ]basis\b|"
    r"\bcost[- ]basis (?:distribution|distributions|histogram|chart|peak|analysis|of recent turnover)\b", re.I)
HEDGES = ["\u673a\u4f1a\u4e0e\u98ce\u9669\u5e76\u5b58", "\u98ce\u9669\u4e0e\u673a\u4f1a\u5e76\u5b58", "\u673a\u9047\u4e0e\u98ce\u9669\u5e76\u5b58", "\u5efa\u8bae\u5173\u6ce8", "\u7ee7\u7eed\u5173\u6ce8", "\u6301\u7eed\u5173\u6ce8", "\u8c28\u614e\u4e50\u89c2", "\u4fdd\u6301\u89c2\u5bdf", "\u89c2\u671b", "\u9759\u5f85", "\u9022\u4f4e\u5e03\u5c40", "\u89c6\u60c5\u51b5\u800c\u5b9a", "\u6839\u636e\u81ea\u8eab\u98ce\u9669\u504f\u597d", "\u77ed\u671f\u770b\u60c5\u7eea", "\u957f\u671f\u770b\u57fa\u672c\u9762", "\u4ec5\u4f9b\u53c2\u8003", "opportunities and risks coexist", "risks and opportunities coexist",
          "opportunities and risks go hand in hand", "recommend watching", "continue watching",
          "continue monitoring", "cautiously optimistic", "remain on watch", "stay on the sidelines",
          "wait and see", "buy on dips", "depends on the situation", "according to your risk appetite",
          "short term, watch sentiment; long term, watch fundamentals", "for reference only"]
CATCH_ALL = re.compile(r"^\s*(\u5176\u4ed6|\u5176\u5b83|\u6742\u9879|other|others|misc\.?|miscellaneous|general items?)\s*$", re.I)
COMPARATIVE = re.compile(r"\d|\u9ad8\u4e8e|\u4f4e\u4e8e|\u4e0d\u4f4e\u4e8e|\u4e0d\u9ad8\u4e8e|\u8d85\u8fc7|\u5c11\u4e8e|\u4e0a\u8c03|\u4e0b\u8c03|\u7a81\u7834|\u8dcc\u7834|\u589e\u957f|\u4e0b\u964d|\u8f6c\u6b63|\u8f6c\u8d1f|[<>≤≥]|\b(?:above|below|higher|lower|at least|at most|exceeds?|more than|less than|up|down|raise(?:d)?|cut|grow|growth|declines?|rises?|falls?|turns? (?:positive|negative))\b", re.I)
RESULTS = {"hit", "miss", "unclear", "superseded"}
KINDS = {"operating", "event", "price"}
BLIND_MODES = {"isolated", "procedural", "none"}
SCORE_FIELDS = ("decided_at", "action", "price_then", "price_now", "benchmark", "benchmark_change",
                "forecasts_hit", "forecasts_total", "verdict")
FACTS_SOFT_LIMIT = 12000  # characters of JSON; beyond this every resume pays for stale detail
INVALIDATION_STATUS = {"pending", "triggered", "not_triggered"}
REVIEWERS = {"subagent", "self"}
EXEMPTABLE = {"F1", "F3", "F4", "R1", "R2", "R3", "R4"}

STOCK_ITEMS = ["F1", "F2", "F3", "F4", "R1", "R2", "R3", "R4", "R5", "R6",
               "D1", "D2", "D3", "D4", "D5", "D6", "D7", "D8", "G1", "A1"]
INDUSTRY_ITEMS = ["F2", "R5", "D5", "D6", "G1", "I1", "I2", "I3", "I4", "A1"]
MANUAL = {
    "holding_check": ["M1", "M2", "M3", "M4", "M5", "M6", "M7"],
    "company": ["M1", "M2", "M3", "M4", "M5", "M6", "M7"],
    "industry": ["M1", "M2", "M3", "M4", "M7"],
}


def num(v):
    return isinstance(v, (int, float)) and not isinstance(v, bool) and math.isfinite(v)


def text(v):
    return isinstance(v, str) and v.strip() != ""


def short(v, n=30):
    return str(v)[:n]


def parse_dt(v):
    if not isinstance(v, str):
        return None
    try:
        return datetime.fromisoformat(v.replace("Z", "+00:00"))
    except ValueError:
        try:
            return datetime.combine(date.fromisoformat(v[:10]), datetime.min.time())
        except ValueError:
            return None


def parse_day(v):
    dt = parse_dt(v)
    return dt.date() if dt else None


class Checker:
    def __init__(self, d, home=None):
        self.d, self.errors, self.warnings = d, [], []
        self.home = home
        self.v3 = d.get("schema_version") == 3
        self.source_ids = {s.get("id") for s in self.arr("sources") if isinstance(s.get("id"), str)}
        self.as_of = parse_day(d.get("as_of"))
        route = d.get("route")
        self.base = d.get("base_route") if route == "review" else route
        self.exempt = {}
        for g in self.arr("gaps"):
            for item in g.get("waives") or [] if isinstance(g.get("waives"), list) else []:
                self.exempt[item] = f"Registered gap: {short(g.get('item'))}"
        for n in self.arr("not_applicable"):
            if text(n.get("reason")) and text(n.get("substitute")):
                self.exempt[n.get("item")] = f"Not applicable: {short(n.get('reason'))}"
        self.current = None

    def err(self, item, msg):
        self.errors.append(f"{item} {msg}")

    def warn(self, item, msg):
        self.warnings.append(f"{item} {msg}")

    def obj(self, key, src=None):
        v = (self.d if src is None else src).get(key)
        return v if isinstance(v, dict) else {}

    def arr(self, key, src=None):
        v = (self.d if src is None else src).get(key)
        return [x for x in v if isinstance(x, dict)] if isinstance(v, list) else []

    def lst(self, key, src):
        v = src.get(key)
        return v if isinstance(v, list) else []

    def is_source(self, v):
        return isinstance(v, str) and v in self.source_ids

    # F ------------------------------------------------------------------
    def F1(self):
        p = self.obj("price")
        if not num(p.get("value")) or not text(p.get("time")):
            self.err("F1", "price.value must be a number and price.time must be populated.")
        if not self.is_source(p.get("source")):
            self.err("F1", f"price.source={p.get('source')!r} is not in sources.")
        t, a = parse_dt(p.get("time")), parse_dt(self.d.get("as_of"))
        if t and a and t.tzinfo is not None and a.tzinfo is not None and (a - t).days > 3:
            self.warn("F1", f"The price predates as_of by {(a - t).days} days: confirm that no newer price is available.")

    def F2(self):
        srcs = self.arr("sources")
        if not srcs:
            self.err("F2", "sources is empty.")
        seen = set()
        for s in srcs:
            sid = s.get("id")
            if not text(sid):
                self.err("F2", "A source is missing its id.")
            elif sid in seen:
                self.err("F2", f"Duplicate source id {sid}.")
            seen.add(sid)
            if s.get("kind") not in SOURCE_KINDS:
                self.err("F2", f"Source {sid} has kind={s.get('kind')!r}, which is not in {sorted(SOURCE_KINDS)}.")
            for f in ("title", "date", "locator"):
                if not text(s.get(f)):
                    self.err("F2", f"Source {sid} is missing {f}.")
        refs = [self.obj("price").get("source")]
        refs += [i.get("source") for i in self.arr("items", self.obj("profit_bridge"))]
        refs += [a.get("source") for a in self.arr("anomalies")]
        refs += [c.get("source") for c in self.arr("value_chain")]
        refs.append(self.obj("supply_demand").get("source"))
        for r in refs:
            if text(r) and r not in self.source_ids:
                self.err("F2", f"Reference to nonexistent source {r!r}.")

    def F3(self):
        b = self.obj("profit_bridge")
        items = self.arr("items", b)
        if not (num(b.get("from")) and num(b.get("to")) and items):
            self.err("F3", "profit_bridge requires numeric from and to values and at least one item.")
            return
        if not all(num(i.get("amount")) and text(i.get("driver")) for i in items):
            self.err("F3", "Every profit_bridge item requires a driver and a finite numeric amount.")
            return
        unexplained = b.get("unexplained")
        if not num(unexplained):
            self.err("F3", "profit_bridge.unexplained must be a finite number (use 0 when fully reconciled).")
            return
        delta = b["to"] - b["from"]
        gross = sum(abs(i["amount"]) for i in items) + abs(unexplained)
        # Flat profit can hide large offsetting drivers, so size tolerance by gross movement too.
        scale = max(abs(delta), 0.5 * gross, 1e-9)
        total = sum(i["amount"] for i in items) + unexplained
        if abs(total - delta) > 0.01 * scale + 1e-9:
            self.err("F3", f"Profit bridge does not reconcile: items plus unexplained total {total:g}, versus total change {delta:g}.")
        if abs(unexplained) > 0.2 * scale:
            self.err("F3", f"Unexplained amount {unexplained:g} exceeds 20% of the change magnitude {scale:g}: drivers remain unidentified.")
        for i in items:
            if CATCH_ALL.match(i["driver"]) and abs(i["amount"]) > 0.2 * scale:
                self.err("F3", f"Catch-all item {i['driver']!r} exceeds 20% of the change magnitude: break it down into specific drivers.")
        if len(items) < 2:
            self.warn("F3", "The profit bridge has only one driver: confirm no other drivers were omitted.")

    def F4(self):
        kinds = {s.get("id"): s.get("kind") for s in self.arr("sources")}
        for i in self.arr("items", self.obj("profit_bridge")):
            if kinds.get(i.get("source")) != "primary":
                self.err("F4", f"The source for profit bridge driver {short(i.get('driver'))!r} is not a primary disclosure; use the original filing or register a gap.")

    # R ------------------------------------------------------------------
    def R1(self):
        anomalies = self.arr("anomalies")
        if not anomalies:
            self.err("R1", "At least one anomalous fact is required.")
        for a in anomalies:
            if not text(a.get("fact")) or not text(a.get("explanation")):
                self.err("R1", "Every anomalous fact requires fact and explanation.")
            if a.get("resolved") is not True:
                self.warn("R1", f"Anomalous fact not explained by the thesis: {short(a.get('fact'), 40)}")

    def R2(self):
        hs = self.arr("hypotheses")
        if len(hs) < 2:
            self.err("R2", "At least two competing hypotheses are required.")
        ids = [h.get("id") for h in hs]
        if self.v3 and (not all(text(i) for i in ids) or len(set(ids)) != len(ids)):
            self.err("R2", "Each hypothesis needs a unique id (such as H1) that remains stable across versions.")
        for h in hs:
            claim = short(h.get("claim"))
            if not text(h.get("claim")) or not text(h.get("predicts")):
                self.err("R2", "Each hypothesis requires claim and predicts.")
            ev = [*self.lst("evidence_for", h), *self.lst("evidence_against", h)]
            if not ev:
                self.err("R2", f"Hypothesis {claim!r} has no evidence (evidence_for and evidence_against must be lists).")
            for e in ev:
                if not (text(e) and (self.is_source(e.split()[0]) or len(e.strip()) >= 8)):
                    self.err("R2", f"Evidence {e!r} for hypothesis {claim!r} is neither a source id nor a specific description (at least 8 characters).")
            if h.get("status") not in {"supported", "refuted", "open"}:
                self.err("R2", f"Hypothesis {claim!r} has an invalid status.")
        statuses = [h.get("status") for h in hs]
        if hs and all(s == "open" for s in statuses):
            self.warn("R2", "All hypotheses remain open: no distinguishing evidence has been found.")
        elif len(hs) >= 2 and all(s == "supported" for s in statuses):
            self.warn("R2", "All hypotheses are marked supported: either they do not compete or the evidence does not distinguish them.")

    def R3(self):
        ie = self.obj("implied_expectations")
        if not text(ie.get("method")):
            self.err("R3", "implied_expectations.method is empty.")
        for f in ("required", "normalized_estimate", "gap"):
            v = ie.get(f)
            if not (num(v) or (text(v) and re.search(r"\d", v))):
                self.err("R3", f"implied_expectations.{f} must be numeric.")

    def R4(self):
        ev = self.d.get("event_driven")
        if ev is False:
            return
        if ev is not True:
            self.err("R4", "event_driven must be true or false.")
            return
        n = self.obj("narrative_check")
        vals = [n.get(f) for f in ("max_value", "market_cap_change", "residual")]
        if not text(n.get("narrative")) or not all(num(v) for v in vals):
            self.err("R4", "For event-driven research, narrative_check requires narrative and numeric max_value, market_cap_change, and residual.")
            return
        mv, mc, res = vals
        if abs((mc - mv) - res) > 0.05 * max(abs(mc), abs(mv), 1e-9):
            self.err("R4", f"residual={res:g} does not match market_cap_change − max_value = {mc - mv:g}.")

    def R5(self):
        t = self.d.get("thesis")
        if not text(t):
            self.err("R5", "thesis is empty.")
            return
        if len(t) > 150:
            self.err("R5", f"thesis has {len(t)} characters, over 150: condense it into one sentence.")
        if len(t.strip()) < 15:
            self.warn("R5", "thesis has fewer than 15 characters: confirm it describes a mechanism, not just a direction.")
        self._hedges("R5", t)

    def R6(self):
        m = self.obj("mispricing")
        exists = m.get("exists")
        dec = self.obj("decision")
        if exists is True:
            if not (text(m.get("why_exists")) and text(m.get("how_it_closes"))):
                self.err("R6", "When mispricing exists, provide why_exists and how_it_closes.")
        elif exists is False:
            if not text(m.get("why_market_right")):
                self.err("R6", "When no mispricing exists, provide why_market_right.")
            if dec.get("action") in {"buy", "add"}:
                if text(dec.get("non_alpha_reason")):
                    self.warn("R6", f"No mispricing exists but {dec.get('action')} is recommended, because: {short(dec.get('non_alpha_reason'), 40)}")
                else:
                    self.err("R6", f"No mispricing exists but {dec.get('action')} is recommended: provide decision.non_alpha_reason (allocation, rebalancing, hedging, etc.) or change the action.")
        else:
            self.err("R6", "mispricing.exists must be true or false.")

    # D ------------------------------------------------------------------
    def D1(self):
        dec = self.obj("decision")
        if dec.get("action") not in ACTIONS:
            self.err("D1", f"decision.action={dec.get('action')!r} is not in {sorted(ACTIONS)}.")
        for f in ("sizing", "execution", "horizon"):
            if not text(dec.get(f)):
                self.err("D1", f"decision.{f} is empty.")
        if text(dec.get("execution")) and TA_TEXT.search(dec["execution"]):
            self.warn("D1", "decision.execution mentions technical indicators or holding cost: these may determine order execution, not whether to act.")

    def D2(self):
        raw = self.obj("decision").get("branches")
        branches = raw if isinstance(raw, list) else []
        if raw is not None and not isinstance(raw, list):
            self.err("D2", "decision.branches must be a list.")
        if len(branches) > 3:
            self.err("D2", f"There are {len(branches)} conditional branches; at most three are allowed.")
        for b in branches:
            if not (isinstance(b, dict) and text(b.get("trigger")) and text(b.get("action"))):
                self.err("D2", "Each branch requires trigger and action.")
            elif TA_TEXT.search(b["trigger"]):
                self.err("D2", f"Branch trigger uses a technical indicator or holding cost: {short(b['trigger'], 40)}")

    def D3(self):
        dec = self.obj("decision")
        pcs = self.arr("price_conditions", dec)
        if not pcs and dec.get("action") not in {"avoid", None}:
            self.warn("D3", "No price conditions: confirm the action does not depend on price.")
        for pc in pcs:
            at, basis, price = pc.get("anchor_type"), pc.get("basis"), pc.get("price")
            if not isinstance(at, str) or at in BAD_ANCHORS:
                self.err("D3", f"Anchor {at!r} for price {price} has no real constraint.")
            elif at not in ANCHORS:
                self.err("D3", f"Price {price} has anchor_type={at!r}, which is not allowed; use other_constraint for other real constraints.")
            if not num(price) and at != "event":
                self.err("D3", "price_conditions price must be numeric (use anchor_type event for an event trigger).")
            if not text(basis):
                self.err("D3", f"Price {price} is missing basis.")
                continue
            if TA_TEXT.search(basis):
                self.err("D3", f"Price {price} is based on a technical indicator or holding cost (negative phrases such as 'no moving average' also trigger this keyword check): {short(basis, 40)}")
            if at == "other_constraint" and len(basis.strip()) < 15:
                self.err("D3", f"For price {price} with other_constraint, basis must explain who is forced or willing to trade at this price and why.")
            if at == "traded_price" and not re.search(r"\d", basis):
                self.err("D3", f"For price {price} with traded_price, basis must specify the date and the traded price used.")
        for side in ("up", "down"):
            mech = self.obj(side, self.obj("scenarios")).get("mechanism")
            if text(mech) and TA_TEXT.search(mech):
                self.err("D3", f"The {side} scenario mechanism uses a technical indicator or holding cost.")

    def D4(self):
        sc = self.obj("scenarios")
        price = self.obj("price").get("value")
        required = ["down"] if self.base == "holding_check" else ["down", "up"]
        for side in ("down", "up"):
            s = sc.get(side)
            if not isinstance(s, dict):
                if side in required:
                    self.err("D4", f"Missing {side} scenario.")
                continue
            if not (num(s.get("price")) and text(s.get("mechanism")) and text(s.get("condition"))):
                self.err("D4", f"The {side} scenario requires numeric price, mechanism, and condition.")
                continue
            if num(price):
                if side == "down" and not s["price"] < price:
                    self.err("D4", f"Downside price {s['price']} is not below current price {price}.")
                if side == "up" and not s["price"] > price:
                    self.err("D4", f"Upside price {s['price']} is not above current price {price}.")

    def D5(self):
        inv = self.arr("invalidation")
        if not inv:
            self.err("D5", "At least one invalidation condition is required.")
        ids = [i.get("id") for i in inv]
        if self.v3 and (not all(text(x) for x in ids) or len(set(ids)) != len(ids)):
            self.err("D5", "Each invalidation condition needs a unique id (such as X1) that remains stable across versions.")
        for i in inv:
            th = i.get("threshold")
            if not text(i.get("metric")) or not (num(th) or text(th)):
                self.err("D5", "Invalidation conditions require metric and threshold.")
            if parse_day(i.get("deadline")) is None:
                self.err("D5", f"Invalidation condition {short(i.get('metric'))!r} has a deadline that is not a date.")
            if i.get("status") not in INVALIDATION_STATUS | {None}:
                self.err("D5", f"Invalidation condition {short(i.get('metric'))!r} status must be one of {sorted(INVALIDATION_STATUS)}.")

    def D6(self):
        fs = self.arr("forecasts")
        if not fs:
            self.err("D6", "At least one forecast with a deadline is required.")
        ids = set()
        for f in fs:
            fid = f.get("id")
            if not ((text(fid) or num(fid)) and text(f.get("metric")) and text(f.get("expected"))):
                self.err("D6", "Forecasts require id, metric, and expected.")
            if fid in ids:
                self.err("D6", f"Duplicate forecast id {fid}.")
            ids.add(fid)
            if text(f.get("expected")) and not COMPARATIVE.search(f["expected"]):
                self.warn("D6", f"Forecast {fid} expected has no number or comparison: it may be impossible to score at its deadline.")
            day = parse_day(f.get("deadline"))
            if day is None:
                self.err("D6", f"Forecast {fid} deadline is not a date.")
            elif self.as_of and day > self.as_of and f.get("result") not in (None, "superseded"):
                self.err("D6", f"Forecast {fid} is not yet due but result is not null.")
            elif self.d.get("route") != "review" and self.as_of and day < self.as_of:
                self.err("D6", f"Forecast {fid} deadline is before as_of.")
            if f.get("result") not in RESULTS | {None}:
                self.err("D6", f"Forecast {fid} result must be null, hit, miss, unclear, or superseded.")
            if self.v3 and f.get("kind") not in KINDS:
                self.err("D6", f"Forecast {fid} kind must be one of {sorted(KINDS)}.")
            if self.v3 and f.get("kind") == "price" and day and self.as_of and 0 <= (day - self.as_of).days < 3:
                self.warn("D6", f"Forecast {fid} is a price forecast within three days: very short windows are often impossible to score at expiry; use an event or operating metric instead.")
            sup = f.get("supersedes")
            if sup is not None and not any(g.get("id") == sup and g.get("result") == "superseded" for g in fs):
                self.err("D6", f"Forecast {fid} claims to supersede {sup}, but {sup} is absent from this dossier or its result is not superseded.")
        live = [f for f in fs if (parse_day(f.get("deadline")) or date.min) >= (self.as_of or date.min)
                and f.get("result") != "superseded"]
        if self.as_of and fs and not live:
            self.err("D6", "At least one forecast must have a deadline on or after as_of.")
        elif self.v3 and live and all(f.get("kind") == "price" for f in live):
            self.err("D6", "All outstanding forecasts are price forecasts: include at least one operating metric or event forecast so changes beyond price can test the thesis.")

    def D7(self):
        alts = self.obj("decision").get("alternatives")
        if not isinstance(alts, list) or not [a for a in alts if text(a) or (isinstance(a, dict) and a)]:
            self.err("D7", "decision.alternatives must be a list with at least one item.")
            return
        for a in alts:
            if text(a) and len(a.strip()) < 8:
                self.err("D7", f"Alternative {a!r} does not explain why it is inferior to the primary action.")

    def D8(self):
        dec = self.obj("decision")
        fields = [dec.get(f) for f in ("sizing", "execution", "horizon")]
        fields += [b.get("action") for b in self.arr("branches", dec)]
        for f in fields:
            if text(f):
                self._hedges("D8", f)

    def _hedges(self, item, s):
        for h in HEDGES:
            if h in s.lower():
                self.err(item, f"Noncommittal wording found: {h!r}.")

    # G / I / V / A ------------------------------------------------------
    def G1(self):
        for g in self.arr("gaps"):
            name = short(g.get("item"))
            if not self.lst("sources_tried", g):
                self.err("G1", f"Gap {name!r} does not list sources tried.")
            if not text(g.get("effect")):
                self.err("G1", f"Gap {name!r} does not explain its effect on the conclusion.")
            for w in self.lst("waives", g):
                if w not in EXEMPTABLE:
                    self.err("G1", f"Gap {name!r} cannot waive {w}: only {sorted(EXEMPTABLE)} can be registered as gaps.")
        for n in self.arr("not_applicable"):
            if n.get("item") not in EXEMPTABLE:
                self.err("G1", f"not_applicable cannot be used for {n.get('item')}.")
            if not (text(n.get("reason")) and text(n.get("substitute"))):
                self.err("G1", f"not_applicable {n.get('item')} requires reason and substitute (the alternative method used).")

    def I1(self):
        vc = self.arr("value_chain")
        if len(vc) < 3:
            self.err("I1", "value_chain requires at least three segments.")
        for s in vc:
            if not (text(s.get("segment")) and self.lst("players", s) and text(s.get("source"))):
                self.err("I1", f"Segment {s.get('segment')!r} requires players and source.")
            if s.get("revenue") is None and s.get("gross_margin") is None:
                self.err("I1", f"Segment {s.get('segment')!r} is missing revenue or gross margin.")

    def I2(self):
        b = self.obj("bottleneck")
        if not all(text(b.get(f)) for f in ("segment", "why", "breaks_if")):
            self.err("I2", "bottleneck requires segment, why, and breaks_if.")

    def I3(self):
        cs = self.arr("candidates")
        if not 3 <= len(cs) <= 5:
            self.err("I3", f"The candidate list has {len(cs)} companies; it should have three to five.")
        for c in cs:
            if not (text(c.get("name")) and text(c.get("why")) and text(c.get("next_check"))):
                self.err("I3", f"Candidate {c.get('name')!r} requires why and next_check.")

    def I4(self):
        sd = self.obj("supply_demand")
        if not (text(sd.get("segment")) and text(sd.get("formula")) and isinstance(sd.get("inputs"), list) and sd["inputs"]):
            self.err("I4", "supply_demand requires segment, formula, and inputs.")
        r = sd.get("result")
        if not (num(r) or (text(r) and re.search(r"\d", r))):
            self.err("I4", "supply_demand.result must be numeric.")

    def V1(self):
        if not self.d.get("prior") or not self.d.get("changes"):
            self.err("V1", "A review requires prior and changes.")
        if self.v3 and not self.d.get("prior_sha256"):
            self.err("V1", "A review requires prior_sha256 (er.py new fills it automatically).")

    def V2(self):
        for f in self.arr("forecasts"):
            day = parse_day(f.get("deadline"))
            if day and self.as_of and day <= self.as_of and f.get("result") is None:
                self.err("V2", f"Forecast {f.get('id')} is due but unscored.")
        for i in self.arr("invalidation"):
            day = parse_day(i.get("deadline"))
            if day and self.as_of and day <= self.as_of and i.get("status") in {None, "pending"}:
                self.err("V2", f"Invalidation condition {short(i.get('metric'))!r} is due but its status has not been updated.")

    def V3(self):
        """Carried forecasts and invalidations must match the prior file word for word."""
        try:
            import er  # same directory
        except ImportError:
            self.warn("V3", "er.py not found; skipping verbatim comparison with the prior dossier.")
            return
        home = Path(self.home) if self.home else er.resolve_home()[0]
        refs, hashes = er.as_list(self.d.get("prior")), er.as_list(self.d.get("prior_sha256"))
        for n, ref in enumerate(refs):
            path = er.resolve_prior(ref, home, None)
            if path is None:
                self.warn("V3", f"Prior dossier {ref} not found under research root {home}: verbatim comparison was not performed.")
                continue
            if n < len(hashes) and hashes[n] and er.sha256(path) != hashes[n]:
                self.err("V3", f"Prior dossier {ref} hash does not match prior_sha256: the old file was changed or prior points to the wrong file.")
            prior = json.loads(path.read_text(encoding="utf-8-sig"))
            if prior.get("schema_version") not in (2, 3):
                self.warn("V3", f"Prior dossier {ref} is a v1 record without comparable forecast IDs: verbatim comparison skipped; check manually against the original.")
                continue
            self._carried(prior, "forecasts", "id", ("metric", "expected", "deadline"), lambda x: x.get("result") is None)
            self._carried(prior, "invalidation", "id", ("metric", "threshold", "deadline"),
                          lambda x: x.get("status") in (None, "pending"))

    def _carried(self, prior, field, key, fields, is_open):
        mine = self.arr(field)
        for old in self.arr(field, prior):
            if not is_open(old):
                continue
            k = old.get(key) or old.get("metric")
            new = next((m for m in mine if (m.get(key) or m.get("metric")) == k), None)
            if new is None:
                self.err("V3", f"Prior dossier {field} {short(k)} was not carried into the new dossier: retain it verbatim even if not yet due and score it when due.")
                continue
            changed = [f for f in fields if new.get(f) != old.get(f)]
            if changed:
                self.err("V3", f"{field} {short(k)} has {', '.join(changed)} different from the prior dossier: use a new id and supersedes to restate it.")

    def V4(self):
        s = self.d.get("score")
        if not isinstance(s, dict):
            self.err("V4", "A review requires score (one row of the original scorecard): compare the outcome of following the recommendation with doing nothing.")
            return
        missing = [f for f in SCORE_FIELDS if s.get(f) is None]
        if missing:
            self.err("V4", f"score is missing {', '.join(missing)}.")

    def V5(self):
        b = self.d.get("blind")
        if not isinstance(b, dict) or b.get("mode") not in BLIND_MODES:
            self.err("V5", f"A review requires blind.mode (one of {sorted(BLIND_MODES)}): whether an independent judgment was formed before reading the prior thesis.")
            return
        if b["mode"] == "none":
            self.warn("V5", "This review did not first form an independent judgment: its conclusion may be anchored to the prior thesis.")
        elif not text(b.get("view")):
            self.err("V5", "blind.view is empty: record the judgment formed before reading the prior thesis.")

    def facts(self):
        f = self.d.get("facts")
        if not isinstance(f, dict) or not f:
            self.warn("--", "facts is empty: the business structure and key figures must be reconstructed next time research resumes.")
        elif len(json.dumps(f, ensure_ascii=False)) > FACTS_SOFT_LIMIT:
            self.warn("--", f"facts exceeds {FACTS_SOFT_LIMIT} characters: remove outdated items or items that do not affect the conclusion; it must be read every time research resumes.")

    def A1(self):
        acc = self.obj("acceptance")
        if acc.get("reviewer") not in REVIEWERS:
            self.err("A1", "acceptance.reviewer must be subagent or self: adversarial review is not recorded.")
        done = {m.get("id"): m.get("status") for m in self.arr("manual", acc)}
        for mid in MANUAL.get(self.base, []):
            if mid not in done:
                self.err("A1", f"acceptance.manual is missing manual check {mid}.")
            elif done[mid] not in {"pass", "gap"}:
                self.err("A1", f"Manual check {mid} has status={done[mid]!r}: only pass or gap can be delivered.")

    def run(self):
        d = self.d
        if d.get("schema_version") == 2:
            self.warn("--", "schema_version 2 is obsolete: use 3 for new dossiers.")
        elif d.get("schema_version") != 3:
            self.err("--", "schema_version must be 3.")
        route = d.get("route")
        if route not in ROUTES:
            self.err("--", f"route={route!r} is not in {sorted(ROUTES)}.")
            return
        if route == "review" and self.base not in BASE_ROUTES:
            self.err("--", f"A review dossier requires base_route (one of {sorted(BASE_ROUTES)}), the route of the research being reviewed.")
            return
        dt = parse_dt(d.get("as_of"))
        if dt is None:
            self.err("--", "as_of is not a valid ISO datetime.")
        elif dt.tzinfo is None:
            self.warn("--", "as_of has no timezone.")
        if not text(self.obj("instrument").get("name")):
            self.err("--", "instrument must be an object with name.")
        if not text(d.get("confidence")):
            self.err("--", "Missing confidence.")
        q = self.obj("question")
        if not (text(q.get("literal")) and text(q.get("real_decision"))):
            self.err("--", "question requires literal and real_decision.")
        items = INDUSTRY_ITEMS if self.base == "industry" else STOCK_ITEMS
        if route == "review":
            items = items + ["V1", "V2"] + (["V3", "V4", "V5"] if self.v3 else [])
        if self.v3 and self.base != "industry":
            self.facts()
        for item in items:
            before = len(self.errors)
            try:
                getattr(self, item)()
            except Exception as e:  # one malformed field must not hide every other result
                self.err(item, f"Invalid field type; cannot check ({type(e).__name__}: {e}).")
            if item in self.exempt and item in EXEMPTABLE and len(self.errors) > before:
                moved, self.errors = self.errors[before:], self.errors[:before]
                self.warnings += [f"{m} ({self.exempt[item]})" for m in moved]


def main(path, home=None):
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    try:
        data = json.loads(Path(path).read_text(encoding="utf-8-sig"))
    except (OSError, ValueError) as e:
        print(f"ERROR  Cannot read dossier: {e}")
        return 1
    if not isinstance(data, dict):
        print("ERROR  The dossier must be a JSON object at the top level.")
        return 1
    c = Checker(data, home=home)
    c.run()
    for e in c.errors:
        print(f"ERROR  {e}")
    for w in c.warnings:
        print(f"WARN   {w}")
    print(f"{len(c.errors)} error(s), {len(c.warnings)} warning(s)")
    return 1 if c.errors else 0


if __name__ == "__main__":
    args = sys.argv[1:]
    home_arg = None
    if "--home" in args:
        i = args.index("--home")
        home_arg = args[i + 1] if i + 1 < len(args) else None
        args = args[:i] + args[i + 2:]
    if len(args) != 1:
        sys.exit(__doc__)
    sys.exit(main(args[0], home_arg))
