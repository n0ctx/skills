"""Tests for er.py and the v3 checks in check_dossier.py. Run: python3 -m unittest discover -s scripts/tests"""
import contextlib
import copy
import io
import json
import os
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
import er  # noqa: E402
import check_dossier  # noqa: E402
import check_report  # noqa: E402

EXAMPLE = json.loads((SCRIPTS.parent / "examples" / "dossier.json").read_text(encoding="utf-8"))


def run(*argv):
    out, err = io.StringIO(), io.StringIO()
    with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
        code = er.main(list(argv))
    text = out.getvalue()
    return code, (json.loads(text) if text.strip() else None), err.getvalue()


class EnglishKeywordTests(unittest.TestCase):
    def test_technical_keywords_and_false_positives(self):
        for phrase in ("moving average", "MA 20", "EMA 20", "Bollinger", "BOLL",
                       "chip distribution", "chip peak", "support level", "resistance level",
                       "Fibonacci retracement", "golden ratio", "MACD", "KDJ", "RSI",
                       "position cost", "holding cost", "purchase cost", "your cost basis",
                       "user cost-basis", "cost-basis distribution", "break-even"):
            with self.subTest(phrase=phrase):
                self.assertIsNotNone(check_dossier.TA_TEXT.search(phrase))
        for phrase in ("EMA approved the drug", "cost curve", "industry cash cost curve",
                       "margin borrowers' cost basis", "financing cost rationale"):
            with self.subTest(phrase=phrase):
                self.assertIsNone(check_dossier.TA_TEXT.search(phrase))

    def test_d3_and_d8_english_keyword_checks(self):
        for basis, expect_err in (
            ("Cost-basis distribution shows holders buying", True),
            ("Cost basis of recent turnover", True),
            ("User cost basis shows recent buyers underwater", True),
            ("Industry cash cost curve forces high-cost capacity to shut down", False),
            ("Margin borrowers' cost basis rises with financing cost", False),
        ):
            with self.subTest(basis=basis):
                d = copy.deepcopy(EXAMPLE)
                d["decision"]["price_conditions"][0]["basis"] = basis
                d["decision"]["price_conditions"][0]["anchor_type"] = "financing_cost"
                c = check_dossier.Checker(d)
                c.run()
                d3_errors = [e for e in c.errors if e.startswith("D3 ")]
                self.assertEqual(bool(d3_errors), expect_err, d3_errors)
        for sizing, expect in (
            ("Cautiously Optimistic sizing", True),
            ("Decide According to Your Risk Appetite", True),
            ("Short term, watch sentiment; long term, watch fundamentals", True),
            ("Increase to 4% because long-term fundamentals improved", False),
            ("Increase to 4% because short-term sentiment improved", False),
        ):
            with self.subTest(sizing=sizing):
                d = copy.deepcopy(EXAMPLE)
                d["decision"]["sizing"] = sizing
                c = check_dossier.Checker(d)
                c.run()
                self.assertEqual(any(e.startswith("D8 ") for e in c.errors), expect, c.errors)

    def test_flow_labels(self):
        for phrase in ("large-order net inflow", "main capital net outflow", "main force net inflow",
                       "Main Capital outflow", "large-order flows"):
            with self.subTest(phrase=phrase):
                self.assertIsNotNone(check_report.PROXY_FLOW.search(phrase))
        for phrase in ("large orders booked from customers", "customer purchase orders rose"):
            with self.subTest(phrase=phrase):
                self.assertIsNone(check_report.PROXY_FLOW.search(phrase))


class LegacyChineseKeywordTests(unittest.TestCase):
    def test_chinese_keyword_checks_remain_active(self):
        for phrase in ("\u5747\u7ebf", "5\u65e5\u5747\u7ebf", "\u7b79\u7801\u5206\u5e03", "\u6301\u4ed3\u6210\u672c", "\u4f60\u7684\u6210\u672c", "\u56de\u672c"):
            with self.subTest(phrase=phrase):
                self.assertIsNotNone(check_dossier.TA_TEXT.search(phrase))
        for phrase in ("\u673a\u4f1a\u4e0e\u98ce\u9669\u5e76\u5b58", "\u5efa\u8bae\u5173\u6ce8", "\u8c28\u614e\u4e50\u89c2", "\u77ed\u671f\u770b\u60c5\u7eea", "\u957f\u671f\u770b\u57fa\u672c\u9762"):
            with self.subTest(phrase=phrase):
                d = copy.deepcopy(EXAMPLE)
                d["decision"]["sizing"] = phrase
                c = check_dossier.Checker(d)
                c.run()
                self.assertTrue(any(e.startswith("D8 ") for e in c.errors), c.errors)
        d = copy.deepcopy(EXAMPLE)
        d["decision"]["price_conditions"][0]["basis"] = "\u80a1\u4ef7\u7ad9\u4e0a\u652f\u6491\u4f4d\u540e\u7ee7\u7eed\u4e0a\u884c"
        c = check_dossier.Checker(d)
        c.run()
        self.assertTrue(any(e.startswith("D3 ") for e in c.errors), c.errors)
        d = copy.deepcopy(EXAMPLE)
        d["forecasts"][0]["expected"] = "\u4e0a\u8c03 8%–12%"
        c = check_dossier.Checker(d)
        c.run()
        self.assertFalse(any(e.startswith("D6 ") for e in c.warnings), c.warnings)
        self.assertIsNotNone(check_dossier.CATCH_ALL.match("\u5176\u4ed6"))
        self.assertIsNotNone(check_dossier.COMPARATIVE.search("\u9ad8\u4e8e 10%"))

    def test_chinese_flow_labels_remain_active(self):
        for phrase in ("\u5927\u5355", "\u4e3b\u529b\u8d44\u91d1", "\u4e3b\u529b\u51c0\u6d41\u5165", "\u4e3b\u529b\u8d44\u91d1\u51c0\u6d41\u51fa"):
            with self.subTest(phrase=phrase):
                self.assertIsNotNone(check_report.PROXY_FLOW.search(phrase))


class Base(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        self.home = self.root / "home"
        self.env = {k: os.environ.get(k) for k in ("EQUITY_RESEARCH_HOME", "HOME", "USERPROFILE")}
        os.environ.pop("EQUITY_RESEARCH_HOME", None)
        os.environ["HOME"] = os.environ["USERPROFILE"] = str(self.root / "user")
        (self.root / "user").mkdir()

    def tearDown(self):
        for k, v in self.env.items():
            if v is None:
                os.environ.pop(k, None)
            else:
                os.environ[k] = v
        self.tmp.cleanup()

    def write(self, name, data):
        p = self.root / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")
        return p

    def save(self, data, stamp, expect=0):
        code, out, err = run("save", str(self.write(f"draft-{stamp}.json", data)), "--home", str(self.home),
                             "--stamp", stamp)
        self.assertEqual(code, expect, err)
        return out, err

    def review_from_draft(self, stamp_hint):
        code, out, err = run("new", "CN", "000000", "--home", str(self.home), "--out", str(self.root / "d.json"))
        self.assertEqual(code, 0, err)
        draft = json.loads((self.root / "d.json").read_text(encoding="utf-8"))
        d = copy.deepcopy(EXAMPLE)
        d.update(draft)
        d["as_of"] = "2026-02-01T07:00:00Z"
        d["changes"] = f"Review {stamp_hint}"
        d["score"] = {"decided_at": "2026-01-15T07:00:00Z", "action": "buy", "price_then": 13.0, "price_now": 14.0,
                      "benchmark": "CSI 300", "benchmark_change": 0.01, "forecasts_hit": 0, "forecasts_total": 0,
                      "verdict": "Not yet due; no conclusion"}
        d["blind"] = {"mode": "procedural", "view": "Facts first: gross margin is recovering; inclined to maintain buy"}
        d["acceptance"]["manual"] = EXAMPLE["acceptance"]["manual"]
        return d


class HomeTests(Base):
    def test_precedence(self):
        self.assertEqual(er.resolve_home()[1], "default")
        (self.root / "user" / er.POINTER).write_text(json.dumps({"home": "~/vault/research"}), encoding="utf-8")
        home, src = er.resolve_home()
        self.assertEqual(home, self.root / "user" / "vault" / "research")
        os.environ["EQUITY_RESEARCH_HOME"] = str(self.home)
        self.assertEqual(er.resolve_home(), (self.home, "EQUITY_RESEARCH_HOME"))
        self.assertEqual(er.resolve_home("/x")[1], "--home")

    def test_where_probes_writes(self):
        code, out, _ = run("where", "--home", str(self.home))
        self.assertTrue(out["writable"])


class ChainTests(Base):
    def test_save_never_overwrites(self):
        self.save(EXAMPLE, "20260115T070000Z")
        _, err = self.save(EXAMPLE, "20260115T070000Z", expect=1)
        self.assertIn("overwrite", err)

    def test_save_rejects_failing_dossier(self):
        bad = dict(EXAMPLE, thesis="")
        _, err = self.save(bad, "20260115T070000Z", expect=1)
        self.assertIn("R5", err)

    def test_resume_carries_open_items_and_passes(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        self.assertEqual(d["prior"], "CN-000000/dossier-20260115T070000Z.json")
        self.assertEqual([f["id"] for f in d["forecasts"]], ["P1", "P2"])
        self.assertEqual(len(d["hypotheses"]), 2)
        out, _ = self.save(d, "20260201T070000Z")
        self.assertEqual(out["saved"], "CN-000000/dossier-20260201T070000Z.json")
        code, found, _ = run("find", "CN", "000000", "--home", str(self.home))
        self.assertFalse(found["fork"])
        self.assertEqual(found["heads"][0]["path"], out["saved"])

    def test_items_without_ids_are_not_collapsed(self):
        self.assertEqual(len(er.merge_by_id([{"claim": "a"}, {"claim": "b"}, {"claim": "a"}])), 2)

    def test_chinese_carried_forecast_keeps_no_d6_warning(self):
        base = copy.deepcopy(EXAMPLE)
        base["forecasts"][0]["expected"] = "\u4e0a\u8c03 8%–12%"
        out, _ = self.save(base, "20260115T070000Z")
        self.assertFalse(any(w.startswith("D6 ") for w in out["warnings"]), out["warnings"])
        d = self.review_from_draft("1")
        out, _ = self.save(d, "20260201T070000Z")
        self.assertFalse(any(w.startswith("D6 ") for w in out["warnings"]), out["warnings"])

    def test_rewording_a_carried_forecast_is_rejected(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        d["forecasts"][0]["expected"] = "up 0%–20%"
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("V3", err)
        d["forecasts"] = [f for f in d["forecasts"] if f["id"] != "P1"]
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("not carried", err)

    def test_restating_via_supersedes_is_allowed(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        d["forecasts"][0]["result"] = "superseded"
        d["forecasts"][0]["note"] = "Contract prices now reset semiannually, making the original forecast untestable"
        d["forecasts"].append({"id": "P3", "kind": "event", "metric": "Semiannual contract selling price adjustment", "expected": "up at least 5%",
                               "deadline": "2026-07-31", "result": None, "note": None, "supersedes": "P1"})
        self.save(d, "20260201T070000Z")

    def test_edited_prior_breaks_hash(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        prior = self.home / "CN-000000" / "dossier-20260115T070000Z.json"
        prior.write_text(prior.read_text(encoding="utf-8").replace("up 8%–12%", "up 0%–20%"), encoding="utf-8")
        d["forecasts"][0]["expected"] = "up 0%–20%"
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("hash", err)

    def test_fork_is_reported_and_merged(self):
        self.save(EXAMPLE, "20260115T070000Z")
        a = self.review_from_draft("a")
        b = self.review_from_draft("b")
        self.save(a, "20260201T070000Z")
        out, _ = self.save(b, "20260201T080000Z")
        self.assertIn("fork", out)
        _, found, _ = run("find", "CN", "000000", "--home", str(self.home))
        self.assertTrue(found["fork"])
        merged = self.review_from_draft("merge")
        self.assertEqual(len(merged["prior"]), 2)
        self.save(merged, "20260202T070000Z")
        _, found, _ = run("find", "CN", "000000", "--home", str(self.home))
        self.assertFalse(found["fork"])

    def test_blind_view_hides_judgment(self):
        self.save(EXAMPLE, "20260115T070000Z")
        _, found, _ = run("find", "CN", "000000", "--blind", "--home", str(self.home))
        head = found["heads"][0]
        self.assertIn("facts", head)
        self.assertNotIn("thesis", json.dumps(head, ensure_ascii=False))
        self.assertNotIn("open_forecasts", head)

    def test_due_lists_overdue_items(self):
        self.save(EXAMPLE, "20260115T070000Z")
        _, out, _ = run("due", "--within", "0", "--home", str(self.home))
        ids = {(i["type"], i["id"]) for i in out["items"]}
        self.assertIn(("forecast", "P1"), ids)  # deadline 2026-03-31 is in the past
        self.assertIn(("invalidation", "X2"), ids)


class AdoptTests(Base):
    def test_adopts_v1_and_v2_session_folders(self):
        s1 = self.root / "wb" / "2026-12-09" / "research"
        v1 = s1 / "A-600001" / "20261209T070713Z" / "record.json"
        v1.parent.mkdir(parents=True)
        v1.write_text(json.dumps({"schema_version": "1.0", "instrument": {"code": "600001.SH", "market": "A-share"},
                                  "prior_record": None, "thesis": "Old thesis", "action": "trim",
                                  "forecasts": [{"claim": "Selling pressure", "horizon": "1-3 months", "outcome": None}]},
                                 ensure_ascii=False), encoding="utf-8")
        (v1.parent / "report.html").write_text("<p>r</p>", encoding="utf-8")
        (s1 / "sources").mkdir()
        (s1 / "sources" / "a.pdf").write_text("pdf", encoding="utf-8")
        s2 = self.root / "wb" / "2026-12-15" / "research"
        v2 = s2 / "CN-600001" / "dossier-20261215T061800Z.json"
        v2.parent.mkdir(parents=True)
        v2.write_text(json.dumps({"schema_version": 2, "route": "review", "as_of": "2026-12-15T14:18:00+08:00",
                                  "instrument": {"code": "600001", "market": "CN"}, "prior": str(v1),
                                  "forecasts": [{"id": "f3", "metric": "m", "expected": "e", "deadline": "2027-01-31",
                                                 "result": None}]}, ensure_ascii=False), encoding="utf-8")
        (s2 / "scorecard.jsonl").write_text(json.dumps({"dossier": str(v1), "code": "600001",
                                                        "scored_at": "2026-12-15T06:18:00Z", "verdict": "ok"},
                                                       ensure_ascii=False) + "\n", encoding="utf-8")
        before = v2.read_bytes()
        code, out, err = run("adopt", str(s1), str(s2), "--home", str(self.home))
        self.assertEqual(code, 0, err)
        sd = self.home / "CN-600001"
        new_v2 = json.loads((sd / "dossier-20261215T061800Z.json").read_text(encoding="utf-8"))
        self.assertEqual(new_v2["prior"], "CN-600001/dossier-20261209T070713Z.json")
        self.assertEqual(new_v2["prior_sha256"], er.sha256(sd / "dossier-20261209T070713Z.json"))
        self.assertEqual(new_v2["score"]["dossier"], "CN-600001/dossier-20261209T070713Z.json")
        self.assertTrue(new_v2["score"]["legacy"])
        self.assertTrue((sd / "attachments" / "20261209T070713Z" / "report.html").is_file())
        self.assertTrue((sd / "attachments" / "20261209T070713Z" / "sources" / "a.pdf").is_file())
        self.assertEqual(v2.read_bytes(), before)
        _, found, _ = run("find", "CN", "600001", "--home", str(self.home))
        self.assertEqual([h["path"] for h in found["heads"]], ["CN-600001/dossier-20261215T061800Z.json"])
        code, out, _ = run("adopt", str(s1), str(s2), "--home", str(self.home))
        self.assertEqual({x["status"] for x in out["adopted"]}, {"already adopted"})
        _, card, _ = run("scorecard", "--home", str(self.home))
        self.assertEqual(len(card["rows"]), 1)


    def test_adopt_maps_legacy_market_labels(self):
        root = self.root / "legacy-labels"
        cases = [("\u0041\u80a1", "600001", "CN"), ("\u6e2f\u80a1", "00700", "HK"), ("\u7f8e\u80a1", "AAPL", "US")]
        paths = []
        for label, code, _ in cases:
            p = root / code / "20260101T000000Z" / "record.json"
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text(json.dumps({"schema_version": "1.0", "instrument": {"code": code, "market": label}},
                                    ensure_ascii=False), encoding="utf-8")
            paths.append(str(p.parent.parent))
        code, out, err = run("adopt", *paths, "--home", str(self.home))
        self.assertEqual(code, 0, err)
        expected_dirs = sorted(f"{m}-{c}" for _, c, m in cases)
        self.assertEqual(sorted(p.split("/")[0] for p in (row["to"] for row in out["adopted"])), expected_dirs)
        for _, ticker, mkt in cases:
            rc, found, ferr = run("find", mkt, ticker, "--home", str(self.home))
            self.assertEqual(rc, 0, ferr)
            self.assertFalse(found["fork"])
            self.assertEqual(len(found["heads"]), 1)
        code, again, err = run("adopt", *paths, "--home", str(self.home))
        self.assertEqual(code, 0, err)
        self.assertEqual({row["status"] for row in again["adopted"]}, {"already adopted"})


class LessonTests(Base):
    def add(self, *args):
        code, out, err = run("lesson", "add", "--home", str(self.home), *args)
        self.assertEqual(code, 0, err)
        return out

    def status(self):
        _, out, _ = run("lesson", "list", "--all", "--home", str(self.home))
        return out["lessons"][0]

    def test_promotion_needs_independent_cases(self):
        lid = self.add("--scope", "method", "--text", "Short-window price forecasts cannot be scored",
                       "--evidence", "CN-600001/dossier-20261215T061800Z.json")["lesson_id"]
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600001/dossier-20261220T061800Z.json")
        self.assertEqual(self.status()["status"], "candidate")  # same subject, same month: one case
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600002/dossier-20261220T061800Z.json")
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600001/dossier-20270120T061800Z.json")
        self.assertEqual(self.status()["status"], "active")
        self.add("--type", "counter", "--id", lid, "--evidence", "US-AAPL/dossier-20270201T000000Z.json",
                 "--text", "Quarterly-window price forecasts can be scored clearly")
        self.assertEqual(self.status()["status"], "contested")


if __name__ == "__main__":
    unittest.main()
