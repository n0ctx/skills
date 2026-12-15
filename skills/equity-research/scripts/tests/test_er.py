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

EXAMPLE = json.loads((SCRIPTS.parent / "examples" / "dossier.json").read_text(encoding="utf-8"))


def run(*argv):
    out, err = io.StringIO(), io.StringIO()
    with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
        code = er.main(list(argv))
    text = out.getvalue()
    return code, (json.loads(text) if text.strip() else None), err.getvalue()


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
        d["changes"] = f"复查 {stamp_hint}"
        d["score"] = {"decided_at": "2026-01-15T07:00:00Z", "action": "buy", "price_then": 13.0, "price_now": 14.0,
                      "benchmark": "沪深300", "benchmark_change": 0.01, "forecasts_hit": 0, "forecasts_total": 0,
                      "verdict": "未到期，暂无结论"}
        d["blind"] = {"mode": "procedural", "view": "先看事实：毛利率已在修复，倾向维持买入"}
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
        self.assertIn("不覆盖", err)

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

    def test_rewording_a_carried_forecast_is_rejected(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        d["forecasts"][0]["expected"] = "上调 0%–20%"
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("V3", err)
        d["forecasts"] = [f for f in d["forecasts"] if f["id"] != "P1"]
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("没有带进新底稿", err)

    def test_restating_via_supersedes_is_allowed(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        d["forecasts"][0]["result"] = "superseded"
        d["forecasts"][0]["note"] = "合同改为半年调价，原预测无法检验"
        d["forecasts"].append({"id": "P3", "kind": "event", "metric": "半年度合同售价调整", "expected": "上调 5% 以上",
                               "deadline": "2026-07-31", "result": None, "note": None, "supersedes": "P1"})
        self.save(d, "20260201T070000Z")

    def test_edited_prior_breaks_hash(self):
        self.save(EXAMPLE, "20260115T070000Z")
        d = self.review_from_draft("1")
        prior = self.home / "CN-000000" / "dossier-20260115T070000Z.json"
        prior.write_text(prior.read_text(encoding="utf-8").replace("上调 8%–12%", "上调 0%–20%"), encoding="utf-8")
        d["forecasts"][0]["expected"] = "上调 0%–20%"
        _, err = self.save(d, "20260201T070000Z", expect=1)
        self.assertIn("哈希", err)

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
        v1.write_text(json.dumps({"schema_version": "1.0", "instrument": {"code": "600001.SH", "market": "A股"},
                                  "prior_record": None, "thesis": "旧论点", "action": "减持",
                                  "forecasts": [{"claim": "遇卖压", "horizon": "1-3个月", "outcome": None}]},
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


class LessonTests(Base):
    def add(self, *args):
        code, out, err = run("lesson", "add", "--home", str(self.home), *args)
        self.assertEqual(code, 0, err)
        return out

    def status(self):
        _, out, _ = run("lesson", "list", "--all", "--home", str(self.home))
        return out["lessons"][0]

    def test_promotion_needs_independent_cases(self):
        lid = self.add("--scope", "method", "--text", "短窗口价位预测无法打分",
                       "--evidence", "CN-600001/dossier-20261215T061800Z.json")["lesson_id"]
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600001/dossier-20261220T061800Z.json")
        self.assertEqual(self.status()["status"], "candidate")  # same subject, same month: one case
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600002/dossier-20261220T061800Z.json")
        self.add("--type", "support", "--id", lid, "--evidence", "CN-600001/dossier-20270120T061800Z.json")
        self.assertEqual(self.status()["status"], "active")
        self.add("--type", "counter", "--id", lid, "--evidence", "US-AAPL/dossier-20270201T000000Z.json",
                 "--text", "季度窗口的价位预测打分清楚")
        self.assertEqual(self.status()["status"], "contested")


if __name__ == "__main__":
    unittest.main()
