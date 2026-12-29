"""Cost per submitted story and objections per review round, from the Claude Code transcripts of this machine and the git
history of the projects they touched.

Design: vanadium/features/agent-iteration-4/review-rounds/review-rounds.design.md
Requirements: R-REVIEW_ROUNDS-01, R-REVIEW_ROUNDS-02, R-REVIEW_ROUNDS-03, R-REVIEW_ROUNDS-04, R-REVIEW_ROUNDS-05,
R-REVIEW_ROUNDS-21, R-REVIEW_ROUNDS-22, R-REVIEW_ROUNDS-23

Usage: python3 measure.py <start> <end> [--step <days> | --cut <date> ...] [--out <dir>] [--rows <file.csv.gz>]
                          [--detail <file.csv>] [--reviews-only]
Dates are local, <end> excluded. Without --step or --cut the period is one window. Writes <dir>/windows.csv,
<dir>/agents.csv and <dir>/reviews.csv; --reviews-only writes reviews.csv alone. --rows (one line per billed message) and
--detail (the counts of reviews.csv per story) name the projects: they are kept outside any repository.
"""
import argparse, collections, csv, datetime, glob, gzip, json, os, re, subprocess

PRICE = {  # USD per million tokens: input, cache write 5 min, cache write 1 h, cache read, output (Haiku: prompts under 100k)
    "claude-fable-5-2": (8, 10, 16, 0.20, 40), "claude-opus-5-5": (4, 5, 8, 0.20, 20),
    "claude-sonnet-5-5": (2, 2.5, 4, 0.10, 10), "claude-haiku-5-5": (0.10, 0.125, 0.20, 0.01, 0.50)}
BARE = {"boss", "storyman", "bsman", "designman", "tddman", "codebot", "codeman", "checkbot", "checker", "reviewbot", "docman",
        "donebot", "doneman", "epicman", "fixman", "bulkman", "wkbot", "wkman", "archiman"}
SUBMITTED = re.compile(r"^\+(status:\s*'?SUBMITTED|.*\*\*(Statut|Status)\s*:?\*\*.*\b(SUBMITTED|LANDED)\b)")
BEFORE = re.compile(r"^-(?:status:\s*'?([A-Za-z-]+)|.*\*\*(?:Statut|Status)\s*:?\*\*\s*:?\s*([A-Za-z-]+))")
FAIL = re.compile(r"(?im)^\s*[-*]?\s*(conformity|quality|security|performance)\s*:\s*fail\b")


JUDGEMENTS = ("conformity", "quality", "security", "performance")
STATES = ("raised", "kept", "corrected", "arguedAway", "leftOpen")
JUDGEMENT_LINE = re.compile(r"(?im)^\s*[-*]?\s*(conformity|quality|security|performance)\s*:\s*(?:pass|fail)\b")
OBJECTION_LINE = re.compile(r"^- O\d+ ")
OBJECTION = re.compile(r"^- O(\d+) (?:(conformity|quality|security|performance)( grave)? (new|kept): \S.*|(withdrawn))$")
PROMPT_OBJECTION = re.compile(r"^Objection O(\d+) (conformity|quality|security|performance)( grave)?:")
PROMPT_REPLY = re.compile(r"^Reply O(\d+):\s*(.*)$")
STORY_PATH = re.compile(r"[^\s`'\"()]+\.(?:story|fix)\.md")
REVIEW_COLUMNS = ["reviews", "reviewsFourJudgements", "countedApart"] + \
    [s + j.capitalize() for s in STATES for j in JUDGEMENTS] + ["raisedGrave", "keptGrave", "leftOpenGrave"]
FOUR_ONLY = [c for c in REVIEW_COLUMNS if c.endswith(("Security", "Performance", "Grave"))]


def vanadium_agent(agent):
    """The bare name of a Vanadium agent after any plugin prefix, or None for the main session and any other agent."""
    bare = agent.rsplit(":", 1)[-1]
    return bare if bare in BARE else None


def read_transcripts(t0, t1, tz):
    rows = {}  # message id -> row: a message is logged once per content block
    files = glob.glob(os.path.expanduser("~/.claude/projects/*/*.jsonl")) + \
        glob.glob(os.path.expanduser("~/.claude/projects/*/*/subagents/agent-*.jsonl"))
    for f in files:
        if os.path.getmtime(f) < t0:
            continue
        for line in open(f, encoding="utf-8", errors="ignore"):
            if '"assistant"' not in line:
                continue
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get("type") != "assistant":
                continue
            ts = datetime.datetime.fromisoformat(d["timestamp"].replace("Z", "+00:00")).timestamp()
            if not t0 <= ts < t1:
                continue
            m = d.get("message") or {}
            sub = d.get("isSidechain") or d.get("agentId")
            agent = d.get("attributionAgent") or ("subagent" if sub else "main")
            u = m.get("usage") or {}
            if not u or m.get("model") not in PRICE:
                continue
            cc = u.get("cache_creation") or {}
            rows[m.get("id") or d.get("requestId")] = {
                "ts": ts, "session": d.get("sessionId"), "cwd": d.get("cwd") or "", "agentId": d.get("agentId") or "",
                "agent": agent, "model": m.get("model"), "in": u.get("input_tokens", 0),
                "w5": cc.get("ephemeral_5m_input_tokens", u.get("cache_creation_input_tokens", 0)),
                "w1": cc.get("ephemeral_1h_input_tokens", 0), "read": u.get("cache_read_input_tokens", 0),
                "out": u.get("output_tokens", 0)}
    return list(rows.values())


def read_handbacks(root=os.path.expanduser("~/.claude/projects")):
    """Every reviewbot run on disk, whatever its date: first timestamp, cwd, prompt and hand-back."""
    runs = []
    for f in glob.glob(os.path.join(root, "*", "*", "subagents", "agent-*.jsonl")):
        with open(f, encoding="utf-8", errors="ignore") as lines:
            text = lines.read()
        if "reviewbot" not in text:
            continue
        prompt, cwd, first, verdict, reviewbot = None, "", None, "", False
        for line in text.splitlines():
            try:
                d = json.loads(line)
            except ValueError:
                continue
            m = d.get("message") or {}
            if prompt is None and d.get("type") == "user":
                c = m.get("content")
                prompt = c if isinstance(c, str) else "\n".join(
                    b.get("text", "") for b in c or [] if isinstance(b, dict) and b.get("type") == "text")
                cwd = d.get("cwd") or ""
            if d.get("type") != "assistant" or vanadium_agent(d.get("attributionAgent") or "") != "reviewbot":
                continue
            reviewbot = True
            ts = datetime.datetime.fromisoformat(d["timestamp"].replace("Z", "+00:00")).timestamp()
            first = ts if first is None else min(first, ts)
            for b in m.get("content") or []:
                if isinstance(b, dict) and b.get("type") == "text":
                    verdict = b.get("text", "")
                if isinstance(b, dict) and b.get("type") == "tool_use" and b.get("name") == "SubagentHandback":
                    verdict = str((b.get("input") or {}).get("message", ""))  # the Review is handed back, not printed
        if reviewbot and verdict:
            runs.append({"ts": first, "cwd": cwd, "prompt": prompt or "", "verdict": verdict})
    return runs


def read_review(verdict):
    """The form of a hand-back (four, older, apart) and, for a readable Review, its objection lines by id."""
    named = {m.group(1).lower() for m in JUDGEMENT_LINE.finditer(verdict)}
    form = {frozenset(JUDGEMENTS): "four", frozenset(JUDGEMENTS[:2]): "older"}.get(frozenset(named), "apart")
    lines = {}
    for line in verdict.splitlines():
        if not OBJECTION_LINE.match(line):
            continue
        m = OBJECTION.match(line.rstrip())
        if not m or m.group(1) in lines:
            return "apart", {}
        state = {"new": "raised", "kept": "kept"}.get(m.group(4), "withdrawn")
        lines[m.group(1)] = (state, m.group(2), bool(m.group(3)))
    return form, lines if form != "apart" else {}


def read_prompt(prompt, cwd):
    """The story key, the Objection lines (id -> judgement) and the Reply lines (id -> reply) of a reviewbot prompt."""
    path = STORY_PATH.search(prompt)
    story = ""
    if path:
        story = os.path.normpath(os.path.relpath(path.group(0), cwd) if os.path.isabs(path.group(0)) else path.group(0))
    objections, replies, answers = {}, {}, []
    for line in prompt.splitlines():
        line = line.strip()
        m = PROMPT_OBJECTION.match(line)
        if m:
            objections[m.group(1)] = m.group(2); answers.append(line)
        m = PROMPT_REPLY.match(line)
        if m:
            replies[m.group(1)] = m.group(2); answers.append(line)
    return story, objections, replies, sorted(answers)


def review_items(handbacks):
    """Each hand-back with its story, round, form and objection counts, chained per story in time order."""
    items = [dict(zip(("story", "objections", "replies", "answers"), read_prompt(h["prompt"], h["cwd"])), ts=h["ts"],
                  verdict=h["verdict"]) for h in handbacks]
    for i in items:
        i["form"], i["lines"] = read_review(i["verdict"])
        i["isReview"] = bool(JUDGEMENT_LINE.search(i["verdict"]))
    stories = collections.defaultdict(list)
    for n, i in enumerate(sorted(items, key=lambda i: i["ts"])):
        stories[i["story"] or f"#{n}"].append(i)
    for chain in stories.values():
        chain_rounds(chain)
        count_states(chain)
    return sorted(items, key=lambda i: i["ts"])


def chain_rounds(chain):
    previous, last_review = None, None
    for i in chain:
        if not i["replies"]:
            i["round"] = 1
        elif previous and previous["form"] == "apart" and previous["answers"] == i["answers"]:
            i["round"] = previous["round"]
        elif last_review and last_review["round"] != "unknown":
            i["round"] = last_review["round"] + 1
        else:
            i["round"] = "unknown"
        previous = i
        if i["isReview"]:
            last_review = i


def count_states(chain):
    readable = [i for i in chain if i["form"] != "apart"]
    judged = {}  # objection id -> judgement of its last Review line, within one review
    for n, i in enumerate(readable):
        c = i["counts"] = collections.Counter()
        if i["round"] == 1:
            judged = {}
        following = readable[n + 1] if n + 1 < len(readable) and readable[n + 1]["replies"] else None
        held = {}  # id -> (judgement, grave) of the objections still raised after this Review
        for oid, (state, judgement, grave) in i["lines"].items():
            if state == "withdrawn":
                judgement = i["objections"].get(oid) or judged.get(oid)
                if judgement:
                    kind = "corrected" if i["replies"].get(oid, "").startswith("corrected:") else "arguedAway"
                    c[kind + judgement.capitalize()] += 1
                continue
            c[state + judgement.capitalize()] += 1
            c[state + "Grave"] += grave
            held[oid] = (judgement, grave)
        for oid in i["replies"].keys() - i["lines"].keys():
            judgement = i["objections"].get(oid) or judged.get(oid)
            if judgement:
                c["kept" + judgement.capitalize()] += 1
                held[oid] = (judgement, False)
        for oid, (judgement, grave) in held.items():
            judged[oid] = judgement
            if not following or oid not in following["replies"]:
                c["leftOpen" + judgement.capitalize()] += 1
                c["leftOpenGrave"] += grave
        if i["form"] == "older":
            for col in FOUR_ONLY:
                c.pop(col, None)


def _cells(items):
    reviews = [i for i in items if i["form"] != "apart"]
    four = sum(1 for i in reviews if i["form"] == "four")
    row = {"reviews": len(reviews), "reviewsFourJudgements": four, "countedApart": len(items) - len(reviews)}
    for col in REVIEW_COLUMNS[3:]:
        row[col] = "" if not four and col in FOUR_ONLY else sum(i["counts"][col] for i in reviews)
    return row


def _round_order(r):
    return (1, 0) if r == "unknown" else (0, r)


def review_rows(items, bounds):
    """The lines of reviews.csv: one per window and round, rounds ascending, unknown last."""
    out = []
    for s, e in bounds:
        ws = [i for i in items if s.timestamp() <= i["ts"] < e.timestamp()]
        for r in sorted({i["round"] for i in ws}, key=_round_order):
            out.append({"start": s.date(), "end": e.date(), "round": r, **_cells([i for i in ws if i["round"] == r])})
    return out


def detail_rows(items, bounds):
    """The lines of the detail file: one per window, story and round."""
    out = []
    for s, e in bounds:
        ws = [i for i in items if s.timestamp() <= i["ts"] < e.timestamp()]
        for story, r in sorted({(i["story"], i["round"]) for i in ws}, key=lambda k: (k[0], _round_order(k[1]))):
            group = [i for i in ws if i["story"] == story and i["round"] == r]
            out.append({"start": s.date(), "end": e.date(), "story": story, "round": r, **_cells(group)})
    return out


def window_bounds(start, end, step, cuts, tz):
    """The windows of the period: one, every <step> days, or cut at each date."""
    day = lambda s: datetime.datetime.fromisoformat(s).replace(tzinfo=tz)
    d0, d1 = day(start), day(end)
    if cuts:
        edges = [d0] + sorted(c for c in map(day, cuts) if d0 < c < d1) + [d1]
        return list(zip(edges, edges[1:]))
    bounds, d = [], d0
    while d < d1:
        n = min(d + datetime.timedelta(days=step), d1) if step else d1
        bounds.append((d, n)); d = n
    return bounds


def cost(r):
    pi, p5, p1, pr, po = PRICE[r["model"]]
    return (r["in"] * pi + r["w5"] * p5 + r["w1"] * p1 + r["read"] * pr + r["out"] * po) / 1e6


def read_git(cwds, start, end):
    """First submit date per story, fix entries opened and stories reopened, per repository, over every branch."""
    repos = {}
    for cwd in cwds:
        if os.path.isdir(cwd):
            p = subprocess.run(["git", "-C", cwd, "rev-parse", "--path-format=absolute", "--git-common-dir"],
                               capture_output=True, text=True)
            if p.returncode == 0:
                repos[p.stdout.strip()] = cwd
    stories, fixes, reopened = {}, {}, {}
    for common in repos:
        log = subprocess.run(["git", "--git-dir", common, "log", "--all", "--since", start, "--until", end,
                              "--date=iso-strict", "--format=@@%H %ad", "-p", "--unified=0", "--",
                              ":(top,glob)**/*.story.md", ":(top,glob)**/*.fix.md"],
                             capture_output=True, text=True, errors="ignore").stdout
        date = path = before = None
        for line in log.splitlines():
            if line.startswith("@@") and not line.startswith("@@ "):
                date = line.split()[1]
                continue
            if line.startswith("+++ b/"):
                path, before = line[6:], None
                continue
            if not path:
                continue
            m = BEFORE.match(line)
            if m:
                before = (m.group(1) or m.group(2) or "").upper()
            key = (common, os.path.basename(path))
            if path.endswith(".story.md") and SUBMITTED.match(line) and before \
                    and not before.startswith(("SUBMITTED", "LANDED", "DONE")):  # a status moving to SUBMITTED, not a migration
                stories[key] = min(date, stories.get(key, date))
            if path.endswith(".story.md") and re.match(r"^\+.*\b(réouverte|reopened)\s*:", line):
                reopened[key] = min(date, reopened.get(key, date))
            if path.endswith(".fix.md") and re.match(r"^\+## FIX-", line):
                k = (common, line[4:].split()[0])
                fixes[k] = min(date, fixes.get(k, date))
    return stories, fixes, reopened, repos


def main():
    a = argparse.ArgumentParser()
    a.add_argument("start"); a.add_argument("end")
    windows = a.add_mutually_exclusive_group()
    windows.add_argument("--step", type=int); windows.add_argument("--cut", action="append")
    a.add_argument("--out", default="."); a.add_argument("--rows"); a.add_argument("--detail")
    a.add_argument("--reviews-only", action="store_true")
    o = a.parse_args()
    tz = datetime.datetime.now().astimezone().tzinfo
    bounds = window_bounds(o.start, o.end, o.step, o.cut, tz)
    d0, d1 = bounds[0][0], bounds[-1][1]

    items = review_items(read_handbacks())
    os.makedirs(o.out, exist_ok=True)
    review_cols = ["start", "end", "round"] + REVIEW_COLUMNS
    review_lines = review_rows(items, bounds)
    with open(f"{o.out}/reviews.csv", "w", newline="") as w:
        out = csv.DictWriter(w, fieldnames=review_cols); out.writeheader(); out.writerows(review_lines)
    if o.detail:
        with open(o.detail, "w", newline="") as w:
            out = csv.DictWriter(w, fieldnames=["start", "end", "story"] + review_cols[2:]); out.writeheader()
            out.writerows(detail_rows(items, bounds))
    if o.reviews_only:
        print(open(f"{o.out}/reviews.csv").read())
        return

    rows = read_transcripts(d0.timestamp(), d1.timestamp(), tz)
    sessions = {r["session"] for r in rows if vanadium_agent(r["agent"])}
    rows = [r for r in rows if r["session"] in sessions]  # sessions that launched at least one Vanadium agent
    stories, fixes, reopened, repos = read_git({r["cwd"] for r in rows}, o.start, o.end)
    when = lambda iso: datetime.datetime.fromisoformat(iso).timestamp()

    cols = ["start", "end", "sessions", "costUSD", "storiesSubmitted", "costPerStoryUSD", "vanadiumAgentsUSD", "mainUSD",
            "otherAgentsUSD", "opusShare", "outputTokensPerStory", "cacheWriteTokensPerStory", "cacheReadTokensPerStory",
            "agentRuns", "reviewbotRuns", "reviewsRefused", "objectionsRaised", "fixEntriesOpened", "storiesReopened"]
    with open(f"{o.out}/windows.csv", "w", newline="") as w, open(f"{o.out}/agents.csv", "w", newline="") as g:
        out = csv.DictWriter(w, fieldnames=cols); out.writeheader()
        per_agent = csv.writer(g); per_agent.writerow(["start", "end", "agent", "runs", "costUSD"])
        for s, e in bounds:
            ws = [r for r in rows if s.timestamp() <= r["ts"] < e.timestamp()]
            n = sum(1 for v in stories.values() if s.timestamp() <= when(v) < e.timestamp())
            total = sum(cost(r) for r in ws)
            agents = collections.Counter(); runs = collections.defaultdict(set)
            for r in ws:
                name = vanadium_agent(r["agent"]) or ("main" if r["agent"] == "main" else "other")
                agents[name] += cost(r); runs[name].add(r["agentId"])
            rv = [i for i in items if s.timestamp() <= i["ts"] < e.timestamp()]
            raised = [line for line in review_lines if line["start"] == s.date()]
            per = lambda x: round(x / n) if n else ""
            out.writerow({
                "start": s.date(), "end": e.date(), "sessions": len({r["session"] for r in ws}), "costUSD": round(total, 2),
                "storiesSubmitted": n, "costPerStoryUSD": round(total / n, 2) if n else "",
                "vanadiumAgentsUSD": round(sum(v for k, v in agents.items() if k not in ("main", "other")), 2),
                "mainUSD": round(agents["main"], 2), "otherAgentsUSD": round(agents["other"], 2),
                "opusShare": round(sum(cost(r) for r in ws if r["model"] == "claude-opus-5-5") / total, 3) if total else "",
                "outputTokensPerStory": per(sum(r["out"] for r in ws)),
                "cacheWriteTokensPerStory": per(sum(r["w5"] + r["w1"] for r in ws)),
                "cacheReadTokensPerStory": per(sum(r["read"] for r in ws)),
                "agentRuns": sum(len(v) for k, v in runs.items() if k not in ("main", "other")),
                "reviewbotRuns": len(rv), "reviewsRefused": sum(1 for i in rv if FAIL.search(i["verdict"])),
                "objectionsRaised": sum(line["raised" + j.capitalize()] or 0 for line in raised for j in JUDGEMENTS),
                "fixEntriesOpened": sum(1 for v in fixes.values() if s.timestamp() <= when(v) < e.timestamp()),
                "storiesReopened": sum(1 for v in reopened.values() if s.timestamp() <= when(v) < e.timestamp())})
            for k, v in agents.most_common():
                per_agent.writerow([s.date(), e.date(), k, len(runs[k]) if k not in ("main", "other") else "", round(v, 2)])
    if o.rows:
        with gzip.open(o.rows, "wt", newline="") as z:
            fields = ["ts", "session", "cwd", "agentId", "agent", "model", "in", "w5", "w1", "read", "out"]
            out = csv.DictWriter(z, fieldnames=fields); out.writeheader()
            for r in sorted(rows, key=lambda r: r["ts"]):
                out.writerow({**r, "ts": datetime.datetime.fromtimestamp(r["ts"], tz).isoformat(timespec="seconds")})
    print(open(f"{o.out}/windows.csv").read())


if __name__ == "__main__":
    main()
