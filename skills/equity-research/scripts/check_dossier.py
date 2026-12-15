#!/usr/bin/env python3
"""Acceptance checks for an equity-research dossier (schema_version 3; 2 is read as legacy). Standard
library only.

Usage: python3 scripts/check_dossier.py path/to/dossier.json [--home DIR]   (on Windows: python or py)

A review dossier is compared with its prior, which is resolved under the research home (see er.py);
--home overrides the resolution.
Implements the items marked 脚本 in references/acceptance.md; item ids (F3, D3, ...) match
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
# Technical-analysis levels used as a reason. Deliberately narrow: words such as 成本价格,
# 现金成本线 or EMA (the drug regulator) are legitimate and must not match.
TA_TEXT = re.compile(
    r"均线|(?<![近过])\d+\s*日均?线(?![上下]销)|\b[Ee]?MA\s?\d+\b|移动平均|布林|\bBOLL\b|"
    r"筹码分布|筹码峰|支撑位|压力位|阻力位|黄金分割|MACD|KDJ|\bRSI\b|"
    r"持仓成本|买入成本|你的成本|用户成本|回本")
HEDGES = ["机会与风险并存", "风险与机会并存", "机遇与风险并存", "建议关注", "继续关注", "持续关注",
          "谨慎乐观", "保持观察", "观望", "静待", "逢低布局", "视情况而定", "根据自身风险偏好",
          "短期看情绪", "长期看基本面", "仅供参考"]
CATCH_ALL = re.compile(r"^\s*(其他|其它|杂项|other|others|misc\.?|miscellaneous)\s*$", re.I)
COMPARATIVE = re.compile(r"\d|高于|低于|不低于|不高于|超过|少于|上调|下调|突破|跌破|增长|下降|转正|转负|[<>≤≥]")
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
                self.exempt[item] = f"已登记缺口：{short(g.get('item'))}"
        for n in self.arr("not_applicable"):
            if text(n.get("reason")) and text(n.get("substitute")):
                self.exempt[n.get("item")] = f"不适用：{short(n.get('reason'))}"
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
            self.err("F1", "price.value 必须是数字，price.time 必须有值。")
        if not self.is_source(p.get("source")):
            self.err("F1", f"price.source={p.get('source')!r} 不在 sources 中。")
        t, a = parse_dt(p.get("time")), parse_dt(self.d.get("as_of"))
        if t and a and t.tzinfo is not None and a.tzinfo is not None and (a - t).days > 3:
            self.warn("F1", f"价格时间比 as_of 早 {(a - t).days} 天：确认没有更新的价格。")

    def F2(self):
        srcs = self.arr("sources")
        if not srcs:
            self.err("F2", "sources 为空。")
        seen = set()
        for s in srcs:
            sid = s.get("id")
            if not text(sid):
                self.err("F2", "有来源缺少 id。")
            elif sid in seen:
                self.err("F2", f"来源 id {sid} 重复。")
            seen.add(sid)
            if s.get("kind") not in SOURCE_KINDS:
                self.err("F2", f"来源 {sid} 的 kind={s.get('kind')!r} 不在 {sorted(SOURCE_KINDS)} 中。")
            for f in ("title", "date", "locator"):
                if not text(s.get(f)):
                    self.err("F2", f"来源 {sid} 缺少 {f}。")
        refs = [self.obj("price").get("source")]
        refs += [i.get("source") for i in self.arr("items", self.obj("profit_bridge"))]
        refs += [a.get("source") for a in self.arr("anomalies")]
        refs += [c.get("source") for c in self.arr("value_chain")]
        refs.append(self.obj("supply_demand").get("source"))
        for r in refs:
            if text(r) and r not in self.source_ids:
                self.err("F2", f"引用了不存在的来源 {r!r}。")

    def F3(self):
        b = self.obj("profit_bridge")
        items = self.arr("items", b)
        if not (num(b.get("from")) and num(b.get("to")) and items):
            self.err("F3", "profit_bridge 需要数字 from、to 和至少一项 items。")
            return
        if not all(num(i.get("amount")) and text(i.get("driver")) for i in items):
            self.err("F3", "profit_bridge 每一项都要有 driver 和有限数字 amount。")
            return
        unexplained = b.get("unexplained")
        if not num(unexplained):
            self.err("F3", "profit_bridge.unexplained 必须是有限数字（拆平时写 0）。")
            return
        delta = b["to"] - b["from"]
        gross = sum(abs(i["amount"]) for i in items) + abs(unexplained)
        # Flat profit can hide large offsetting drivers, so size tolerance by gross movement too.
        scale = max(abs(delta), 0.5 * gross, 1e-9)
        total = sum(i["amount"] for i in items) + unexplained
        if abs(total - delta) > 0.01 * scale + 1e-9:
            self.err("F3", f"利润桥对不平：各项加未解释合计 {total:g}，总变化 {delta:g}。")
        if abs(unexplained) > 0.2 * scale:
            self.err("F3", f"未解释部分 {unexplained:g} 超过变动规模 {scale:g} 的 20%：还有驱动没找到。")
        for i in items:
            if CATCH_ALL.match(i["driver"]) and abs(i["amount"]) > 0.2 * scale:
                self.err("F3", f"笼统项“{i['driver']}”占变动规模的两成以上：把它拆成具体驱动。")
        if len(items) < 2:
            self.warn("F3", "利润桥只有一项驱动：确认没有遗漏其他驱动。")

    def F4(self):
        kinds = {s.get("id"): s.get("kind") for s in self.arr("sources")}
        for i in self.arr("items", self.obj("profit_bridge")):
            if kinds.get(i.get("source")) != "primary":
                self.err("F4", f"利润桥“{short(i.get('driver'))}”的来源不是一手披露；换成原始公告，或登记缺口。")

    # R ------------------------------------------------------------------
    def R1(self):
        anomalies = self.arr("anomalies")
        if not anomalies:
            self.err("R1", "至少需要一条反常事实。")
        for a in anomalies:
            if not text(a.get("fact")) or not text(a.get("explanation")):
                self.err("R1", "每条反常事实都要有 fact 和 explanation。")
            if a.get("resolved") is not True:
                self.warn("R1", f"反常事实未被论点解释：{short(a.get('fact'), 40)}")

    def R2(self):
        hs = self.arr("hypotheses")
        if len(hs) < 2:
            self.err("R2", "至少需要两条竞争性解释。")
        ids = [h.get("id") for h in hs]
        if self.v3 and (not all(text(i) for i in ids) or len(set(ids)) != len(ids)):
            self.err("R2", "每条解释都要有唯一的 id（如 H1），跨版本保持不变。")
        for h in hs:
            claim = short(h.get("claim"))
            if not text(h.get("claim")) or not text(h.get("predicts")):
                self.err("R2", "每条解释都要有 claim 和 predicts。")
            ev = [*self.lst("evidence_for", h), *self.lst("evidence_against", h)]
            if not ev:
                self.err("R2", f"解释“{claim}”没有任何证据（evidence_for、evidence_against 必须是列表）。")
            for e in ev:
                if not (text(e) and (self.is_source(e.split()[0]) or len(e.strip()) >= 8)):
                    self.err("R2", f"解释“{claim}”的证据 {e!r} 既不是来源 id，也不是具体描述（至少 8 个字）。")
            if h.get("status") not in {"supported", "refuted", "open"}:
                self.err("R2", f"解释“{claim}”的 status 无效。")
        statuses = [h.get("status") for h in hs]
        if hs and all(s == "open" for s in statuses):
            self.warn("R2", "所有解释都仍是 open：还没找到能区分它们的证据。")
        elif len(hs) >= 2 and all(s == "supported" for s in statuses):
            self.warn("R2", "所有解释都被标为 supported：它们要么并不互相竞争，要么证据没有区分力。")

    def R3(self):
        ie = self.obj("implied_expectations")
        if not text(ie.get("method")):
            self.err("R3", "implied_expectations.method 为空。")
        for f in ("required", "normalized_estimate", "gap"):
            v = ie.get(f)
            if not (num(v) or (text(v) and re.search(r"\d", v))):
                self.err("R3", f"implied_expectations.{f} 需要数字。")

    def R4(self):
        ev = self.d.get("event_driven")
        if ev is False:
            return
        if ev is not True:
            self.err("R4", "event_driven 必须是 true 或 false。")
            return
        n = self.obj("narrative_check")
        vals = [n.get(f) for f in ("max_value", "market_cap_change", "residual")]
        if not text(n.get("narrative")) or not all(num(v) for v in vals):
            self.err("R4", "事件驱动时 narrative_check 要写 narrative，max_value、market_cap_change、residual 都要是数字。")
            return
        mv, mc, res = vals
        if abs((mc - mv) - res) > 0.05 * max(abs(mc), abs(mv), 1e-9):
            self.err("R4", f"residual={res:g} 与 market_cap_change − max_value = {mc - mv:g} 不符。")

    def R5(self):
        t = self.d.get("thesis")
        if not text(t):
            self.err("R5", "thesis 为空。")
            return
        if len(t) > 150:
            self.err("R5", f"thesis 有 {len(t)} 个字符，超过 150：压成一句话。")
        if len(t.strip()) < 15:
            self.warn("R5", "thesis 不到 15 个字：确认它写出了机制，而不只是方向。")
        self._hedges("R5", t)

    def R6(self):
        m = self.obj("mispricing")
        exists = m.get("exists")
        dec = self.obj("decision")
        if exists is True:
            if not (text(m.get("why_exists")) and text(m.get("how_it_closes"))):
                self.err("R6", "存在错误定价时要写 why_exists 和 how_it_closes。")
        elif exists is False:
            if not text(m.get("why_market_right")):
                self.err("R6", "没有错误定价时要写 why_market_right。")
            if dec.get("action") in {"buy", "add"}:
                if text(dec.get("non_alpha_reason")):
                    self.warn("R6", f"没有错误定价却建议 {dec.get('action')}，理由是：{short(dec.get('non_alpha_reason'), 40)}")
                else:
                    self.err("R6", f"没有错误定价却建议 {dec.get('action')}：要么写明 decision.non_alpha_reason（配置、再平衡、对冲等），要么改变行动。")
        else:
            self.err("R6", "mispricing.exists 必须是 true 或 false。")

    # D ------------------------------------------------------------------
    def D1(self):
        dec = self.obj("decision")
        if dec.get("action") not in ACTIONS:
            self.err("D1", f"decision.action={dec.get('action')!r} 不在 {sorted(ACTIONS)} 中。")
        for f in ("sizing", "execution", "horizon"):
            if not text(dec.get(f)):
                self.err("D1", f"decision.{f} 为空。")
        if text(dec.get("execution")) and TA_TEXT.search(dec["execution"]):
            self.warn("D1", "decision.execution 提到了技术指标或持仓成本：它们只能决定下单方式，不能决定是否行动。")

    def D2(self):
        raw = self.obj("decision").get("branches")
        branches = raw if isinstance(raw, list) else []
        if raw is not None and not isinstance(raw, list):
            self.err("D2", "decision.branches 必须是列表。")
        if len(branches) > 3:
            self.err("D2", f"条件分支有 {len(branches)} 条，最多三条。")
        for b in branches:
            if not (isinstance(b, dict) and text(b.get("trigger")) and text(b.get("action"))):
                self.err("D2", "每条分支都要有 trigger 和 action。")
            elif TA_TEXT.search(b["trigger"]):
                self.err("D2", f"分支触发条件用了技术指标或持仓成本：{short(b['trigger'], 40)}")

    def D3(self):
        dec = self.obj("decision")
        pcs = self.arr("price_conditions", dec)
        if not pcs and dec.get("action") not in {"avoid", None}:
            self.warn("D3", "没有任何价格条件：确认行动不依赖价位。")
        for pc in pcs:
            at, basis, price = pc.get("anchor_type"), pc.get("basis"), pc.get("price")
            if not isinstance(at, str) or at in BAD_ANCHORS:
                self.err("D3", f"价位 {price} 的锚 {at!r} 没有真实约束。")
            elif at not in ANCHORS:
                self.err("D3", f"价位 {price} 的 anchor_type={at!r} 不在允许列表中；其他真实约束用 other_constraint。")
            if not num(price) and at != "event":
                self.err("D3", "price_conditions 的 price 必须是数字（事件触发时 anchor_type 写 event）。")
            if not text(basis):
                self.err("D3", f"价位 {price} 缺少 basis。")
                continue
            if TA_TEXT.search(basis):
                self.err("D3", f"价位 {price} 的依据是技术指标或持仓成本：{short(basis, 40)}")
            if at == "other_constraint" and len(basis.strip()) < 15:
                self.err("D3", f"价位 {price} 用 other_constraint 时，basis 要写明谁在这个价位被迫或愿意交易、为什么。")
            if at == "traded_price" and not re.search(r"\d", basis):
                self.err("D3", f"价位 {price} 用 traded_price 时，basis 要写明是哪一天的什么成交价。")
        for side in ("up", "down"):
            mech = self.obj(side, self.obj("scenarios")).get("mechanism")
            if text(mech) and TA_TEXT.search(mech):
                self.err("D3", f"{side} 情景的机制用了技术指标或持仓成本。")

    def D4(self):
        sc = self.obj("scenarios")
        price = self.obj("price").get("value")
        required = ["down"] if self.base == "holding_check" else ["down", "up"]
        for side in ("down", "up"):
            s = sc.get(side)
            if not isinstance(s, dict):
                if side in required:
                    self.err("D4", f"缺少 {side} 情景。")
                continue
            if not (num(s.get("price")) and text(s.get("mechanism")) and text(s.get("condition"))):
                self.err("D4", f"{side} 情景要有数字 price、mechanism 和 condition。")
                continue
            if num(price):
                if side == "down" and not s["price"] < price:
                    self.err("D4", f"下行价 {s['price']} 不低于现价 {price}。")
                if side == "up" and not s["price"] > price:
                    self.err("D4", f"上行价 {s['price']} 不高于现价 {price}。")

    def D5(self):
        inv = self.arr("invalidation")
        if not inv:
            self.err("D5", "至少需要一条证伪条件。")
        ids = [i.get("id") for i in inv]
        if self.v3 and (not all(text(x) for x in ids) or len(set(ids)) != len(ids)):
            self.err("D5", "每条证伪条件都要有唯一的 id（如 X1），跨版本保持不变。")
        for i in inv:
            th = i.get("threshold")
            if not text(i.get("metric")) or not (num(th) or text(th)):
                self.err("D5", "证伪条件要有 metric 和 threshold。")
            if parse_day(i.get("deadline")) is None:
                self.err("D5", f"证伪条件“{short(i.get('metric'))}”的 deadline 不是日期。")
            if i.get("status") not in INVALIDATION_STATUS | {None}:
                self.err("D5", f"证伪条件“{short(i.get('metric'))}”的 status 只能是 {sorted(INVALIDATION_STATUS)}。")

    def D6(self):
        fs = self.arr("forecasts")
        if not fs:
            self.err("D6", "至少需要一条带截止日期的预测。")
        ids = set()
        for f in fs:
            fid = f.get("id")
            if not ((text(fid) or num(fid)) and text(f.get("metric")) and text(f.get("expected"))):
                self.err("D6", "预测要有 id、metric 和 expected。")
            if fid in ids:
                self.err("D6", f"预测 id {fid} 重复。")
            ids.add(fid)
            if text(f.get("expected")) and not COMPARATIVE.search(f["expected"]):
                self.warn("D6", f"预测 {fid} 的 expected 没有数字或比较：到期时可能无法判断命中与否。")
            day = parse_day(f.get("deadline"))
            if day is None:
                self.err("D6", f"预测 {fid} 的 deadline 不是日期。")
            elif self.as_of and day > self.as_of and f.get("result") not in (None, "superseded"):
                self.err("D6", f"预测 {fid} 还没到期，result 却不是 null。")
            elif self.d.get("route") != "review" and self.as_of and day < self.as_of:
                self.err("D6", f"预测 {fid} 的截止日早于 as_of。")
            if f.get("result") not in RESULTS | {None}:
                self.err("D6", f"预测 {fid} 的 result 只能是 null、hit、miss、unclear、superseded。")
            if self.v3 and f.get("kind") not in KINDS:
                self.err("D6", f"预测 {fid} 的 kind 只能是 {sorted(KINDS)}。")
            if self.v3 and f.get("kind") == "price" and day and self.as_of and 0 <= (day - self.as_of).days < 3:
                self.warn("D6", f"预测 {fid} 是三天内的价位预测：窗口太短时到期往往无法判断，换成事件或经营数字。")
            sup = f.get("supersedes")
            if sup is not None and not any(g.get("id") == sup and g.get("result") == "superseded" for g in fs):
                self.err("D6", f"预测 {fid} 声明取代 {sup}，但 {sup} 不在本底稿中，或它的 result 不是 superseded。")
        live = [f for f in fs if (parse_day(f.get("deadline")) or date.min) >= (self.as_of or date.min)
                and f.get("result") != "superseded"]
        if self.as_of and fs and not live:
            self.err("D6", "至少要有一条截止日不早于 as_of 的预测。")
        elif self.v3 and live and all(f.get("kind") == "price" for f in live):
            self.err("D6", "未到期的预测全是价位预测：至少写一条经营数字或事件预测，价格之外的现实变化才能检验论点。")

    def D7(self):
        alts = self.obj("decision").get("alternatives")
        if not isinstance(alts, list) or not [a for a in alts if text(a) or (isinstance(a, dict) and a)]:
            self.err("D7", "decision.alternatives 必须是至少一项的列表。")
            return
        for a in alts:
            if text(a) and len(a.strip()) < 8:
                self.err("D7", f"替代方案 {a!r} 没写为什么不如主要行动。")

    def D8(self):
        dec = self.obj("decision")
        fields = [dec.get(f) for f in ("sizing", "execution", "horizon")]
        fields += [b.get("action") for b in self.arr("branches", dec)]
        for f in fields:
            if text(f):
                self._hedges("D8", f)

    def _hedges(self, item, s):
        for h in HEDGES:
            if h in s:
                self.err(item, f"出现不承担判断的措辞“{h}”。")

    # G / I / V / A ------------------------------------------------------
    def G1(self):
        for g in self.arr("gaps"):
            name = short(g.get("item"))
            if not self.lst("sources_tried", g):
                self.err("G1", f"缺口“{name}”没写试过哪些来源。")
            if not text(g.get("effect")):
                self.err("G1", f"缺口“{name}”没写对结论的影响。")
            for w in self.lst("waives", g):
                if w not in EXEMPTABLE:
                    self.err("G1", f"缺口“{name}”不能豁免 {w}：只有 {sorted(EXEMPTABLE)} 可以登记为缺口。")
        for n in self.arr("not_applicable"):
            if n.get("item") not in EXEMPTABLE:
                self.err("G1", f"not_applicable 不能用于 {n.get('item')}。")
            if not (text(n.get("reason")) and text(n.get("substitute"))):
                self.err("G1", f"not_applicable {n.get('item')} 要写 reason 和 substitute（改用了什么方法）。")

    def I1(self):
        vc = self.arr("value_chain")
        if len(vc) < 3:
            self.err("I1", "value_chain 至少三个环节。")
        for s in vc:
            if not (text(s.get("segment")) and self.lst("players", s) and text(s.get("source"))):
                self.err("I1", f"环节 {s.get('segment')!r} 要有 players 和 source。")
            if s.get("revenue") is None and s.get("gross_margin") is None:
                self.err("I1", f"环节 {s.get('segment')!r} 缺少收入或毛利率。")

    def I2(self):
        b = self.obj("bottleneck")
        if not all(text(b.get(f)) for f in ("segment", "why", "breaks_if")):
            self.err("I2", "bottleneck 的 segment、why、breaks_if 都要填。")

    def I3(self):
        cs = self.arr("candidates")
        if not 3 <= len(cs) <= 5:
            self.err("I3", f"候选名单有 {len(cs)} 家，应为三到五家。")
        for c in cs:
            if not (text(c.get("name")) and text(c.get("why")) and text(c.get("next_check"))):
                self.err("I3", f"候选 {c.get('name')!r} 要有 why 和 next_check。")

    def I4(self):
        sd = self.obj("supply_demand")
        if not (text(sd.get("segment")) and text(sd.get("formula")) and isinstance(sd.get("inputs"), list) and sd["inputs"]):
            self.err("I4", "supply_demand 要写 segment、formula 和 inputs。")
        r = sd.get("result")
        if not (num(r) or (text(r) and re.search(r"\d", r))):
            self.err("I4", "supply_demand.result 需要数字。")

    def V1(self):
        if not self.d.get("prior") or not self.d.get("changes"):
            self.err("V1", "复查必须写 prior 和 changes。")
        if self.v3 and not self.d.get("prior_sha256"):
            self.err("V1", "复查必须写 prior_sha256（er.py new 会自动填写）。")

    def V2(self):
        for f in self.arr("forecasts"):
            day = parse_day(f.get("deadline"))
            if day and self.as_of and day <= self.as_of and f.get("result") is None:
                self.err("V2", f"预测 {f.get('id')} 已到期但未打分。")
        for i in self.arr("invalidation"):
            day = parse_day(i.get("deadline"))
            if day and self.as_of and day <= self.as_of and i.get("status") in {None, "pending"}:
                self.err("V2", f"证伪条件“{short(i.get('metric'))}”已到期，status 还没更新。")

    def V3(self):
        """Carried forecasts and invalidations must match the prior file word for word."""
        try:
            import er  # same directory
        except ImportError:
            self.warn("V3", "找不到 er.py，跳过与旧底稿的逐字比对。")
            return
        home = Path(self.home) if self.home else er.resolve_home()[0]
        refs, hashes = er.as_list(self.d.get("prior")), er.as_list(self.d.get("prior_sha256"))
        for n, ref in enumerate(refs):
            path = er.resolve_prior(ref, home, None)
            if path is None:
                self.warn("V3", f"在研究根目录 {home} 下找不到旧底稿 {ref}：未做逐字比对。")
                continue
            if n < len(hashes) and hashes[n] and er.sha256(path) != hashes[n]:
                self.err("V3", f"旧底稿 {ref} 的哈希与 prior_sha256 不符：旧文件被改过，或 prior 指错了文件。")
            prior = json.loads(path.read_text(encoding="utf-8-sig"))
            if prior.get("schema_version") not in (2, 3):
                self.warn("V3", f"旧底稿 {ref} 是 v1 记录，没有可比对的预测编号：逐字比对跳过，按原文人工核对。")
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
                self.err("V3", f"旧底稿的 {field} {short(k)} 没有带进新底稿：未到期也要原样保留，到期就打分。")
                continue
            changed = [f for f in fields if new.get(f) != old.get(f)]
            if changed:
                self.err("V3", f"{field} {short(k)} 的 {', '.join(changed)} 与旧底稿原文不同：重述请新开编号并写 supersedes。")

    def V4(self):
        s = self.d.get("score")
        if not isinstance(s, dict):
            self.err("V4", "复查必须写 score（原计分表的一行）：照建议做与什么都不做的结果对比。")
            return
        missing = [f for f in SCORE_FIELDS if s.get(f) is None]
        if missing:
            self.err("V4", f"score 缺少 {', '.join(missing)}。")

    def V5(self):
        b = self.d.get("blind")
        if not isinstance(b, dict) or b.get("mode") not in BLIND_MODES:
            self.err("V5", f"复查必须写 blind.mode（{sorted(BLIND_MODES)} 之一）：看旧论点之前有没有先独立判断。")
            return
        if b["mode"] == "none":
            self.warn("V5", "这次复查没有先做独立判断：结论可能锚定在旧论点上。")
        elif not text(b.get("view")):
            self.err("V5", "blind.view 为空：写下看旧论点之前形成的判断。")

    def facts(self):
        f = self.d.get("facts")
        if not isinstance(f, dict) or not f:
            self.warn("--", "facts 为空：下次续跑要重新整理业务结构和关键数字。")
        elif len(json.dumps(f, ensure_ascii=False)) > FACTS_SOFT_LIMIT:
            self.warn("--", f"facts 超过 {FACTS_SOFT_LIMIT} 字符：删掉过时或不影响结论的条目，续跑时每次都要读它。")

    def A1(self):
        acc = self.obj("acceptance")
        if acc.get("reviewer") not in REVIEWERS:
            self.err("A1", "acceptance.reviewer 必须是 subagent 或 self：反方审查没有记录。")
        done = {m.get("id"): m.get("status") for m in self.arr("manual", acc)}
        for mid in MANUAL.get(self.base, []):
            if mid not in done:
                self.err("A1", f"acceptance.manual 缺少人工检查 {mid}。")
            elif done[mid] not in {"pass", "gap"}:
                self.err("A1", f"人工检查 {mid} 的 status={done[mid]!r}：只有 pass 或 gap 可以交付。")

    def run(self):
        d = self.d
        if d.get("schema_version") == 2:
            self.warn("--", "schema_version 2 是旧版本：新底稿写 3。")
        elif d.get("schema_version") != 3:
            self.err("--", "schema_version 必须是 3。")
        route = d.get("route")
        if route not in ROUTES:
            self.err("--", f"route={route!r} 不在 {sorted(ROUTES)} 中。")
            return
        if route == "review" and self.base not in BASE_ROUTES:
            self.err("--", f"复查底稿要写 base_route（{sorted(BASE_ROUTES)} 之一），即被复查研究的路线。")
            return
        dt = parse_dt(d.get("as_of"))
        if dt is None:
            self.err("--", "as_of 不是有效的 ISO 日期时间。")
        elif dt.tzinfo is None:
            self.warn("--", "as_of 没有时区。")
        if not text(self.obj("instrument").get("name")):
            self.err("--", "instrument 必须是对象，并写 name。")
        if not text(d.get("confidence")):
            self.err("--", "缺少 confidence。")
        q = self.obj("question")
        if not (text(q.get("literal")) and text(q.get("real_decision"))):
            self.err("--", "question 要有 literal 和 real_decision。")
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
                self.err(item, f"字段类型错误，无法检查（{type(e).__name__}: {e}）。")
            if item in self.exempt and item in EXEMPTABLE and len(self.errors) > before:
                moved, self.errors = self.errors[before:], self.errors[:before]
                self.warnings += [f"{m}（{self.exempt[item]}）" for m in moved]


def main(path, home=None):
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    try:
        data = json.loads(Path(path).read_text(encoding="utf-8-sig"))
    except (OSError, ValueError) as e:
        print(f"ERROR  无法读取底稿：{e}")
        return 1
    if not isinstance(data, dict):
        print("ERROR  底稿顶层必须是 JSON 对象。")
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
