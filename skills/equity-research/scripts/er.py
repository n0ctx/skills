#!/usr/bin/env python3
"""Research-state CLI for the equity-research skill. Standard library only, Python 3.8+.

Usage: python3 scripts/er.py <command> [options]      (on Windows: python or py)

  where                         resolved research home, where it came from, whether it is writable
  find MARKET CODE [--blind]    latest dossier(s) of one subject: summary, open forecasts, forks
  due [--within DAYS]           unscored forecasts and pending invalidations due across all subjects
  new MARKET CODE [--out FILE]  draft for the next dossier, carrying state from the latest one
  save FILE [--report FILE]     check a finished dossier and store it in the home (never overwrites)
  adopt PATH...                 copy research left elsewhere (old layouts, session folders) into the home
  scorecard                     every scored decision, collected from review dossiers
  lesson add|list               cross-subject method lessons (status is computed, never written)
  note add|list                 data-source notes (how to fetch what, from where)

Every command accepts --home DIR and --json. The home is resolved in this order: --home,
$EQUITY_RESEARCH_HOME, the pointer file ~/.equity-research.json ({"home": "..."}), then
~/EquityResearch. GUI agent apps on macOS do not see shell variables, hence the pointer file.

Layout under the home: <MARKET>-<CODE>/dossier-<UTC stamp>.json (+ same-stem report), attachments
under <MARKET>-<CODE>/attachments/<stamp>/, and one file per event in _lessons/ and _sources/.
Every write creates a new file and nothing is rewritten, so synced copies on several machines
cannot overwrite each other; at worst two sessions fork one subject, which `find` reports.
"""
import argparse
import hashlib
import json
import os
import re
import secrets
import shutil
import sys
from datetime import date, datetime, timedelta, timezone
from pathlib import Path

POINTER = ".equity-research.json"
DEFAULT_DIR = "EquityResearch"
STAMP_RE = re.compile(r"(\d{8}T\d{6}Z)")
SUBJECT_RE = re.compile(r"^[A-Z]{2,4}-[A-Za-z0-9._-]+$")
MARKET_ALIASES = {"A-SHARE": "CN", "A-SHARES": "CN", "A": "CN", "SH": "CN", "SZ": "CN", "BJ": "CN", "SSE": "CN", "SZSE": "CN",
                  "HONG KONG": "HK", "HKEX": "HK", "US STOCKS": "US", "US EQUITIES": "US", "NASDAQ": "US", "NYSE": "US",
                  # Legacy Chinese market labels from old records, escaped to keep source ASCII-only.
                  "\u0041\u80a1": "CN", "\u6e2f\u80a1": "HK", "\u7f8e\u80a1": "US"}
SOURCE_NOTE_STALE_DAYS = 180
LESSON_ACTIVE_CASES = 3


class Fail(Exception):
    pass


# Home ---------------------------------------------------------------------------------------
def resolve_home(explicit=None):
    if explicit:
        return Path(explicit).expanduser(), "--home"
    env = os.environ.get("EQUITY_RESEARCH_HOME")
    if env:
        return Path(env).expanduser(), "EQUITY_RESEARCH_HOME"
    pointer = Path.home() / POINTER
    if pointer.is_file():
        try:
            home = json.loads(pointer.read_text(encoding="utf-8-sig")).get("home")
        except (OSError, ValueError, AttributeError):
            home = None
        if isinstance(home, str) and home.strip():
            return Path(home).expanduser(), str(pointer)
    return Path.home() / DEFAULT_DIR, "default"


def probe_writable(home):
    """Create and delete a file: some sandboxes refuse writes outside the workspace without an error
    until the first real write, so checking permissions bits is not enough."""
    try:
        home.mkdir(parents=True, exist_ok=True)
        probe = home / f".probe-{secrets.token_hex(4)}"
        probe.write_text("", encoding="utf-8")
        probe.unlink()
        return True
    except OSError:
        return False


# Dossier files ------------------------------------------------------------------------------
def stamp_now():
    return datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")


def subject_dir(home, market, code):
    return home / f"{market.upper()}-{code}"


def load(path):
    data = json.loads(Path(path).read_text(encoding="utf-8-sig"))
    if not isinstance(data, dict):
        raise Fail(f"{path} is not a JSON object at the top level")
    return data


def sha256(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def as_list(v):
    if v is None:
        return []
    return v if isinstance(v, list) else [v]


def resolve_prior(ref, home, near):
    """A prior is a path relative to the home. Older dossiers stored absolute paths from other machines
    or session folders; fall back to a file with the same stamp next to the dossier."""
    if not isinstance(ref, str) or not ref.strip():
        return None
    p = Path(ref)
    for cand in ([p] if p.is_absolute() else [home / p]):
        if cand.is_file():
            return cand
    m = STAMP_RE.search(ref)
    if m and near is not None:
        hit = near / f"dossier-{m.group(1)}.json"
        if hit.is_file():
            return hit
    return None


def dossiers(sdir):
    return sorted(sdir.glob("dossier-*.json")) if sdir.is_dir() else []


def heads(sdir, home):
    """Dossiers that no other dossier names as prior. More than one head means two sessions forked."""
    files = dossiers(sdir)
    named = set()
    for f in files:
        try:
            d = load(f)
        except (OSError, ValueError, Fail):
            continue
        for ref in as_list(d.get("prior")):
            hit = resolve_prior(ref, home, sdir)
            if hit:
                named.add(hit.resolve())
    return [f for f in files if f.resolve() not in named]


def subjects(home):
    if not home.is_dir():
        return []
    return sorted(p for p in home.iterdir() if p.is_dir() and SUBJECT_RE.match(p.name))


def forecasts_of(d):
    """v2/v3 `forecasts`; v1 records used claim/horizon without dates."""
    out = []
    for f in d.get("forecasts") or []:
        if isinstance(f, dict):
            out.append({"id": f.get("id"), "kind": f.get("kind"), "metric": f.get("metric") or f.get("indicator"),
                        "expected": f.get("expected") or f.get("claim") or f.get("falsification"), "deadline": f.get("deadline") or f.get("horizon"),
                        "result": f.get("result", f.get("outcome"))})
    return out


def invalidations_of(d):
    out = []
    for i in d.get("invalidation") or []:
        if isinstance(i, dict):
            out.append({"id": i.get("id"), "metric": i.get("metric"), "threshold": i.get("threshold"),
                        "deadline": i.get("deadline"), "status": i.get("status")})
        elif isinstance(i, str):
            out.append({"id": None, "metric": i, "threshold": None, "deadline": None, "status": None})
    return out


def action_of(d):
    dec = d.get("decision")
    return dec.get("action") if isinstance(dec, dict) else d.get("action")


def parse_day(v):
    if not isinstance(v, str):
        return None
    try:
        return date.fromisoformat(v[:10])
    except ValueError:
        return None


def summary(path, home):
    d = load(path)
    return {
        "path": rel(path, home),
        "schema_version": d.get("schema_version"),
        "route": d.get("route"),
        "as_of": d.get("as_of"),
        "thesis": d.get("thesis"),
        "action": action_of(d),
        "open_forecasts": [f for f in forecasts_of(d) if f["result"] is None],
        "pending_invalidation": [i for i in invalidations_of(d) if i["status"] in (None, "pending")],
        "facts_keys": sorted((d.get("facts") or {}).keys()) if isinstance(d.get("facts"), dict) else [],
    }


def rel(path, home):
    try:
        return Path(path).resolve().relative_to(home.resolve()).as_posix()
    except ValueError:
        return str(path)


# Commands -----------------------------------------------------------------------------------
def cmd_where(a, home, source):
    pointer = Path.home() / POINTER
    return {"home": str(home), "source": source, "exists": home.is_dir(), "writable": probe_writable(home),
            "pointer_file": str(pointer), "pointer_exists": pointer.is_file()}


def cmd_find(a, home, source):
    sdir = subject_dir(home, a.market, a.code)
    hs = heads(sdir, home)
    local = Path.cwd() / "research" / sdir.name
    local_files = [str(p) for p in dossiers(local)] if local.resolve() != sdir.resolve() else []
    out = {"subject": sdir.name, "home": str(home), "versions": len(dossiers(sdir)),
           "fork": len(hs) > 1, "heads": [], "outside_home": local_files}
    for h in hs:
        if a.blind:
            d = load(h)
            out["heads"].append({"path": rel(h, home), "as_of": d.get("as_of"), "instrument": d.get("instrument"),
                                 "facts": d.get("facts"), "sources": d.get("sources")})
        else:
            out["heads"].append(summary(h, home))
    return out


def cmd_due(a, home, source):
    horizon = date.today() + timedelta(days=a.within)
    items, undated = [], 0
    for sdir in subjects(home):
        for h in heads(sdir, home):
            d = load(h)
            for f in forecasts_of(d):
                if f["result"] is not None:
                    continue
                day = parse_day(f["deadline"])
                if day is None:
                    undated += 1
                elif day <= horizon:
                    items.append({"subject": sdir.name, "type": "forecast", "id": f["id"], "what": f["metric"],
                                  "deadline": day.isoformat(), "overdue": day <= date.today(), "dossier": rel(h, home)})
            for i in invalidations_of(d):
                if i["status"] not in (None, "pending"):
                    continue
                day = parse_day(i["deadline"])
                if day is None:
                    undated += 1
                elif day <= horizon:
                    items.append({"subject": sdir.name, "type": "invalidation", "id": i["id"], "what": i["metric"],
                                  "deadline": day.isoformat(), "overdue": day <= date.today(), "dossier": rel(h, home)})
    items.sort(key=lambda x: x["deadline"])
    return {"within_days": a.within, "items": items, "undated_open_items": undated}


CARRY_TOP = ("instrument", "user_context", "facts")


def cmd_new(a, home, source):
    sdir = subject_dir(home, a.market, a.code)
    hs = heads(sdir, home)
    if not hs:
        draft = {"schema_version": 3, "route": None, "instrument": {"name": None, "code": a.code,
                 "market": a.market.upper(), "currency": None}, "prior": None, "prior_sha256": None}
        return emit_draft(a, draft, sdir, [])
    priors = [load(h) for h in hs]
    latest = priors[-1]
    draft = {"schema_version": 3, "route": "review", "base_route": base_route_of(latest)}
    for k in CARRY_TOP:
        if k in latest:
            draft[k] = latest[k]
    draft["hypotheses"] = merge_by_id([h for p in priors for h in p.get("hypotheses") or [] if isinstance(h, dict)])
    # Only open items carry forward: a scored forecast already lives in the dossier that scored it.
    draft["forecasts"] = merge_by_id([f for p in priors for f in p.get("forecasts") or []
                                      if isinstance(f, dict) and f.get("result") is None])
    draft["invalidation"] = merge_by_id([i for p in priors for i in p.get("invalidation") or []
                                         if isinstance(i, dict) and i.get("status") in (None, "pending")], key="metric")
    refs = [rel(h, home) for h in hs]
    hashes = [sha256(h) for h in hs]
    draft["prior"] = refs[0] if len(refs) == 1 else refs
    draft["prior_sha256"] = hashes[0] if len(hashes) == 1 else hashes
    return emit_draft(a, draft, sdir, refs)


def base_route_of(d):
    r = d.get("route")
    return d.get("base_route") if r == "review" else r


def merge_by_id(items, key="id"):
    """Deduplicate items carried from forked heads. Items without an id (v2 hypotheses) are matched by
    their full content, so two different ones are never collapsed."""
    seen, out = set(), []
    for it in items:
        k = it.get("id") or it.get(key) or json.dumps(it, ensure_ascii=False, sort_keys=True)
        if k in seen:
            continue
        seen.add(k)
        out.append(it)
    return out


def emit_draft(a, draft, sdir, refs):
    text = json.dumps(draft, ensure_ascii=False, indent=2)
    if a.out:
        Path(a.out).write_text(text + "\n", encoding="utf-8")
    note = {"draft": a.out or "(stdout)", "subject": sdir.name, "prior": refs, "fork_merge": len(refs) > 1,
            "next": "fill in the draft, then: er.py save <draft> [--report <report>]"}
    if not a.out:
        print(text)
        return None
    return note


def cmd_save(a, home, source):
    src = Path(a.file)
    d = load(src)
    if d.get("schema_version") != 3:
        raise Fail("Only dossiers with schema_version 3 can be saved; use adopt for older versions")
    inst = d.get("instrument") if isinstance(d.get("instrument"), dict) else {}
    market, code = inst.get("market"), inst.get("code")
    if not (isinstance(market, str) and isinstance(code, str) and market and code):
        raise Fail("instrument.market and instrument.code are required")
    import check_dossier  # same directory; imported lazily so the other commands work without it
    c = check_dossier.Checker(d, home=home)
    c.run()
    if c.errors and not a.force:
        raise Fail("Dossier failed validation and was not saved:\n" + "\n".join("ERROR  " + e for e in c.errors))
    if not probe_writable(home):
        raise Fail(f"Research root {home} is not writable. Use --home to select a writable location (such as research/ in the workspace), "
                   f"and tell the user this research is outside the shared root and can later be brought in with adopt")
    sdir = subject_dir(home, market, code)
    sdir.mkdir(parents=True, exist_ok=True)
    stamp = a.stamp or stamp_now()
    target = sdir / f"dossier-{stamp}.json"
    if target.exists():
        raise Fail(f"{target} already exists; will not overwrite")
    current = [rel(h, home) for h in heads(sdir, home)]
    shutil.copyfile(src, target)
    out = {"saved": rel(target, home), "home": str(home), "warnings": c.warnings, "errors": c.errors}
    if a.report:
        rp = Path(a.report)
        dest = target.with_suffix(rp.suffix)
        shutil.copyfile(rp, dest)
        out["report"] = rel(dest, home)
    stale = [h for h in current if h not in as_list(d.get("prior"))]
    if stale:
        out["fork"] = f"Other versions are not referenced as prior by this dossier: {stale}. Merge them using new during the next review"
    return out


# Adopt --------------------------------------------------------------------------------------
def legacy_subject(d, path):
    inst = d.get("instrument") if isinstance(d.get("instrument"), dict) else {}
    code = str(inst.get("code") or "").strip()
    market = str(inst.get("market") or "").strip()
    m = re.match(r"^([A-Za-z0-9]+)\.(SH|SZ|BJ|HK|US)$", code, re.I)
    if m:
        code, market = m.group(1), market or m.group(2)
    if not code:
        m = re.match(r"^([A-Z]+)-(.+)$", path.parent.parent.name if path.name == "record.json" else path.parent.name)
        if m:
            market, code = m.group(1), m.group(2)
    market = MARKET_ALIASES.get(market.upper(), market.upper())
    if not (market and code):
        raise Fail(f"Cannot determine market and code from {path}")
    return market, code


def legacy_stamp(path):
    for part in (path.name, path.parent.name):
        m = STAMP_RE.search(part)
        if m:
            return m.group(1)
    raise Fail(f"No timestamp in the filename or directory name of {path}")


def find_dossier_files(p):
    p = Path(p)
    if p.is_file():
        return [p]
    return sorted([*p.rglob("dossier-*.json"), *p.rglob("record.json")])


def cmd_adopt(a, home, source):
    files = [f for p in a.paths for f in find_dossier_files(p)]
    if not files:
        raise Fail("No dossiers found (dossier-*.json or legacy record.json)")
    if not probe_writable(home):
        raise Fail(f"Research root {home} is not writable")
    plan = []
    for f in files:
        d = load(f)
        market, code = legacy_subject(d, f)
        plan.append((f, d, market, code, legacy_stamp(f)))
    # Map every original location to its new relative path first, so priors can be rewritten.
    newrel = {str(f.resolve()): f"{m}-{c}/dossier-{s}.json" for f, _, m, c, s in plan}
    done = []
    for f, d, market, code, stamp in sorted(plan, key=lambda x: x[4]):
        target = home / newrel[str(f.resolve())]
        target.parent.mkdir(parents=True, exist_ok=True)
        out = dict(d)
        out["adopted_from"] = str(f)
        prior_ref = d.get("prior") if "prior" in d else d.get("prior_record")
        new_priors = []
        for ref in as_list(prior_ref):
            mapped = newrel.get(str(Path(ref).resolve())) if isinstance(ref, str) and ref else None
            new_priors.append(mapped or ref)
        if new_priors:
            out["prior"] = new_priors[0] if len(new_priors) == 1 else new_priors
            hashes = [sha256(home / p) if (home / p).is_file() else None for p in as_list(out["prior"])]
            out["prior_sha256"] = hashes[0] if len(hashes) == 1 else hashes
        attach_scores(out, f, newrel)
        text = json.dumps(out, ensure_ascii=False, indent=2) + "\n"
        if target.exists():
            if target.read_text(encoding="utf-8-sig") == text:
                done.append({"from": str(f), "to": rel(target, home), "status": "already adopted"})
                continue
            raise Fail(f"{target} exists with different content; did not overwrite")
        target.write_text(text, encoding="utf-8")
        copy_attachments(f, target, stamp)
        done.append({"from": str(f), "to": rel(target, home), "status": "adopted"})
    return {"home": str(home), "adopted": done, "originals": "untouched"}


def attach_scores(out, f, newrel):
    """v2 kept a shared scorecard.jsonl beside the subject folders; v3 stores a review's score inside
    the review dossier. Move a legacy line to the review whose as_of matches its scored_at."""
    if out.get("score") is not None:
        return
    root = f.parent.parent if f.name.startswith("dossier-") else f.parent.parent.parent
    card = root / "scorecard.jsonl"
    if not card.is_file():
        return
    asof = parse_day(out.get("as_of"))
    for line in card.read_text(encoding="utf-8-sig").splitlines():
        try:
            row = json.loads(line)
        except ValueError:
            continue
        code = str((out.get("instrument") or {}).get("code") or "")
        if isinstance(row, dict) and str(row.get("code")) == code and parse_day(row.get("scored_at")) == asof:
            row = dict(row)
            row["dossier"] = newrel.get(str(Path(str(row.get("dossier"))).resolve()), row.get("dossier"))
            row["legacy"] = True
            out["score"] = row
            return


def copy_attachments(f, target, stamp):
    dest = target.parent / "attachments" / stamp
    if f.name == "record.json":
        siblings = [p for p in f.parent.iterdir() if p.name != "record.json"]
        # v1 kept fetched source files in <research>/sources, shared by the session.
        shared = f.parent.parent.parent / "sources"
        if shared.is_dir() and len([p for p in shared.parent.iterdir() if p.is_dir() and p.name != "sources"]) == 1:
            siblings.append(shared)
    else:
        siblings = [p for p in f.parent.glob(f.stem + ".*") if p != f]
    for s in siblings:
        if s.suffix in (".html", ".md") and f.name.startswith("dossier-"):
            dst = target.with_suffix(s.suffix)
        else:
            dest.mkdir(parents=True, exist_ok=True)
            dst = dest / s.name
        if dst.exists():
            continue
        (shutil.copytree if s.is_dir() else shutil.copyfile)(s, dst)


# Scorecard, lessons, notes ------------------------------------------------------------------
def cmd_scorecard(a, home, source):
    rows = []
    for sdir in subjects(home):
        for f in dossiers(sdir):
            score = load(f).get("score")
            if isinstance(score, dict):
                rows.append(dict(score, review=rel(f, home)))
    rows.sort(key=lambda r: str(r.get("scored_at")))
    return {"rows": rows}


def write_event(home, folder, payload, stamp=None):
    if not probe_writable(home):
        raise Fail(f"Research root {home} is not writable")
    d = home / folder
    d.mkdir(parents=True, exist_ok=True)
    stamp = stamp or stamp_now()
    path = d / f"{stamp}-{secrets.token_hex(3)}.json"
    payload = dict(payload, at=datetime.now(timezone.utc).isoformat(timespec="seconds"))
    path.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return rel(path, home)


def read_events(home, folder):
    d = home / folder
    out = []
    for p in sorted(d.glob("*.json")) if d.is_dir() else []:
        try:
            e = load(p)
        except (OSError, ValueError, Fail):
            continue
        out.append(e)
    return out


def case_key(evidence, home):
    """Independent case = a different subject or a different month. The same company re-reviewed in
    the same month is one case, however many dossiers it produced."""
    p = Path(str(evidence))
    m = STAMP_RE.search(p.name)
    return (p.parent.name, m.group(1)[:6] if m else p.name)


def lesson_status(events, home):
    lessons = {}
    for e in events:
        lid = e.get("lesson_id")
        if not lid:
            continue
        L = lessons.setdefault(lid, {"id": lid, "scope": None, "text": None, "support": set(), "counter": [],
                                     "retired": False})
        t = e.get("type")
        if t == "propose":
            L["scope"], L["text"] = e.get("scope"), e.get("text")
        if t in ("propose", "support"):
            L["support"].add(case_key(e.get("evidence"), home))
        elif t == "counter":
            L["counter"].append({"evidence": e.get("evidence"), "text": e.get("text")})
        elif t == "retire":
            L["retired"] = True
    out = []
    for L in lessons.values():
        if L["retired"]:
            status = "retired"
        elif L["counter"]:
            status = "contested"
        elif len(L["support"]) >= LESSON_ACTIVE_CASES:
            status = "active"
        else:
            status = "candidate"
        out.append({"id": L["id"], "scope": L["scope"], "text": L["text"], "status": status,
                    "cases": len(L["support"]), "counter": L["counter"]})
    return sorted(out, key=lambda x: ("active", "contested", "candidate", "retired").index(x["status"]))


def cmd_lesson(a, home, source):
    if a.action == "add":
        if a.type == "propose" and not (a.text and a.scope):
            raise Fail("propose requires --scope and --text")
        if a.type in ("propose", "support", "counter") and not a.evidence:
            raise Fail("--evidence is required: path to a dossier supporting or countering this lesson (relative to the research root)")
        lid = a.id or (f"L-{stamp_now()[:8]}-{secrets.token_hex(2)}" if a.type == "propose" else None)
        if not lid:
            raise Fail("support, counter, and retire require --id")
        path = write_event(home, "_lessons", {"type": a.type, "lesson_id": lid, "scope": a.scope, "text": a.text,
                                              "evidence": a.evidence})
        return {"written": path, "lesson_id": lid}
    ls = lesson_status(read_events(home, "_lessons"), home)
    return {"lessons": ls if a.all else [x for x in ls if x["status"] in ("active", "contested", "candidate")]}


def cmd_note(a, home, source):
    if a.action == "add":
        if not (a.source and a.text):
            raise Fail("note add requires --source and --text")
        return {"written": write_event(home, "_sources", {"market": a.market, "source": a.source, "text": a.text,
                                                         "verified_at": date.today().isoformat()})}
    out = []
    for e in read_events(home, "_sources"):
        if a.market and e.get("market") not in (a.market, None):
            continue
        day = parse_day(e.get("verified_at"))
        out.append(dict(e, stale=day is None or (date.today() - day).days > SOURCE_NOTE_STALE_DAYS))
    return {"notes": out}


# Entry --------------------------------------------------------------------------------------
def parser():
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--home")
    common.add_argument("--json", action="store_true")
    p = argparse.ArgumentParser(prog="er.py", description=__doc__.split("\n\n")[0])
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("where", parents=[common])
    s = sub.add_parser("find", parents=[common])
    s.add_argument("market")
    s.add_argument("code")
    s.add_argument("--blind", action="store_true", help="only facts, sources and as_of: no thesis, action or forecasts")
    s = sub.add_parser("due", parents=[common])
    s.add_argument("--within", type=int, default=14)
    s = sub.add_parser("new", parents=[common])
    s.add_argument("market")
    s.add_argument("code")
    s.add_argument("--out")
    s = sub.add_parser("save", parents=[common])
    s.add_argument("file")
    s.add_argument("--report")
    s.add_argument("--stamp", help=argparse.SUPPRESS)
    s.add_argument("--force", action="store_true", help="store despite checker errors (recorded in output)")
    s = sub.add_parser("adopt", parents=[common])
    s.add_argument("paths", nargs="+")
    sub.add_parser("scorecard", parents=[common])
    s = sub.add_parser("lesson", parents=[common])
    s.add_argument("action", choices=["add", "list"])
    s.add_argument("--type", choices=["propose", "support", "counter", "retire"], default="propose")
    s.add_argument("--id")
    s.add_argument("--scope", choices=["method", "market", "sector"])
    s.add_argument("--text")
    s.add_argument("--evidence")
    s.add_argument("--all", action="store_true")
    s = sub.add_parser("note", parents=[common])
    s.add_argument("action", choices=["add", "list"])
    s.add_argument("--market")
    s.add_argument("--source")
    s.add_argument("--text")
    return p


COMMANDS = {"where": cmd_where, "find": cmd_find, "due": cmd_due, "new": cmd_new, "save": cmd_save,
            "adopt": cmd_adopt, "scorecard": cmd_scorecard, "lesson": cmd_lesson, "note": cmd_note}


def main(argv=None):
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    a = parser().parse_args(argv)
    home, source = resolve_home(a.home)
    try:
        result = COMMANDS[a.cmd](a, home, source)
    except Fail as e:
        print(f"ERROR  {e}", file=sys.stderr)
        return 1
    if result is not None:
        print(json.dumps(result, ensure_ascii=False, indent=None if a.json else 2, default=str))
    return 0


if __name__ == "__main__":
    sys.exit(main())
