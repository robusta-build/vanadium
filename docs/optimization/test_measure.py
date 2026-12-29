import datetime, json, os, subprocess, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import measure

TZ = datetime.timezone.utc
STORY = "features/epic/feat/feat.story.md"
DAY = 86400.0
T0 = datetime.datetime(2026, 12, 3, tzinfo=TZ).timestamp()


def handback(hour, verdict, replies=(), cwd="/repo", story=STORY, day=0):
    """A reviewbot hand-back: replies are (id, judgement, reply) answering a previous Review."""
    prompt = ["Mode: atw", story]
    for oid, judgement, reply in replies:
        prompt += [f"Objection O{oid} {judgement}: something — src/a.py:1", f"Reply O{oid}: {reply}"]
    return {"ts": T0 + day * DAY + hour * 3600, "cwd": cwd, "prompt": "\n".join(prompt), "verdict": verdict}


def four(*lines, conformity="pass", quality="pass"):
    return "\n".join(["Status: DONE", f"conformity: {conformity}", f"quality: {quality}", "security: pass",
                      "performance: pass", *lines, "", "Status: DONE"])


def older(*lines):
    return "\n".join(["Status: DONE", "conformity: pass", "quality: fail", *lines])


def by_round(handbacks, bounds=None):
    bounds = bounds or [(datetime.datetime(2026, 12, 1, tzinfo=TZ), datetime.datetime(2026, 12, 31, tzinfo=TZ))]
    return {r["round"]: r for r in measure.review_rows(measure.review_items(handbacks), bounds)}


class VanadiumAgent(unittest.TestCase):
    def test_bare_name_after_any_plugin_prefix(self):
        self.assertEqual(measure.vanadium_agent("vanadium:tddman"), "tddman")
        self.assertEqual(measure.vanadium_agent("old-name:reviewbot"), "reviewbot")
        self.assertEqual(measure.vanadium_agent("codeman"), "codeman")

    def test_other_agents_are_not_vanadium(self):
        self.assertIsNone(measure.vanadium_agent("general-purpose"))
        self.assertIsNone(measure.vanadium_agent("main"))
        self.assertIsNone(measure.vanadium_agent("other:naming"))


class Forms(unittest.TestCase):
    def test_four_judgement_older_and_apart(self):
        items = measure.review_items([
            handback(1, four()), handback(2, older(), story="features/b/b.story.md"),
            handback(3, "Status: BLOCKED\nthe diff is empty", story="features/c/c.story.md")])
        self.assertEqual([i["form"] for i in items], ["four", "older", "apart"])

    def test_objection_line_outside_the_grammar_is_unreadable(self):
        items = measure.review_items([handback(1, four("- O1 withdrawn: the regex now reads it"))])
        self.assertEqual(items[0]["form"], "apart")

    def test_an_id_twice_is_unreadable(self):
        items = measure.review_items([handback(1, four("- O1 quality new: a — x:1", "- O1 quality new: b — x:2"))])
        self.assertEqual(items[0]["form"], "apart")

    def test_judgements_of_neither_form_are_unreadable(self):
        items = measure.review_items([handback(1, "conformity: pass\nsecurity: pass")])
        self.assertEqual(items[0]["form"], "apart")

    def test_prose_about_an_objection_is_not_an_objection_line(self):
        items = measure.review_items([handback(1, four("- O1 withdrawn", "- O1: fixed at src/a.py:3"),
                                               replies=[(1, "quality", "corrected: src/a.py:3")])])
        self.assertEqual(items[0]["form"], "four")


class Rounds(unittest.TestCase):
    def test_three_rounds_across_worktrees_raised_once(self):
        """
        One story, three rounds, the third launched from another worktree of the same repository.
        Round 1 raises O1 (quality); round 2 keeps it; round 3 withdraws it after a correction.
        """
        rows = by_round([
            handback(1, four("- O1 quality new: a — src/a.py:1"), cwd="/code/repo"),
            handback(2, four("- O1 quality kept: a — src/a.py:1"), [(1, "quality", "no: it holds")], cwd="/code/repo"),
            handback(3, four("- O1 withdrawn"), [(1, "quality", "corrected: src/a.py:1")],
                     cwd="/worktrees/repo/feat-x")])
        self.assertEqual(sorted(rows), [1, 2, 3])
        self.assertEqual([rows[r]["raisedQuality"] for r in (1, 2, 3)], [1, 0, 0])
        self.assertEqual(rows[2]["keptQuality"], 1)
        self.assertEqual(rows[3]["correctedQuality"], 1)

    def test_story_key_relative_to_cwd(self):
        items = measure.review_items([handback(1, four(), cwd="/code/repo", story="/code/repo/" + STORY),
                                      handback(2, four(), cwd="/wt/repo", story=STORY)])
        self.assertEqual({i["story"] for i in items}, {STORY})

    def test_a_story_reviewed_again_opens_a_new_round_1(self):
        items = measure.review_items([handback(1, four("- O1 quality new: a — x:1")),
                                      handback(2, four(), [(1, "quality", "corrected: x:1")]),
                                      handback(3, four())])
        self.assertEqual([i["round"] for i in items], [1, 2, 1])

    def test_relaunch_after_a_blocked_hand_back_is_round_1(self):
        rows = by_round([handback(1, "Status: BLOCKED\nno diff"), handback(2, four())])
        self.assertEqual(list(rows), [1])
        self.assertEqual((rows[1]["reviews"], rows[1]["countedApart"]), (1, 1))

    def test_same_replies_after_an_unreadable_review_stay_in_the_same_round(self):
        replies = [(1, "quality", "corrected: x:1")]
        items = measure.review_items([handback(1, four("- O1 quality new: a — x:1")),
                                      handback(2, four("- O1 gone"), replies),
                                      handback(3, four("- O1 withdrawn"), replies)])
        self.assertEqual([(i["form"], i["round"]) for i in items], [("four", 1), ("apart", 2), ("four", 2)])

    def test_follow_up_whose_first_rounds_are_deleted_is_unknown(self):
        rows = by_round([handback(1, four("- O2 withdrawn"), [(2, "security", "argued")])])
        self.assertEqual(list(rows), ["unknown"])
        self.assertEqual(rows["unknown"]["arguedAwaySecurity"], 1)

    def test_review_begun_before_the_period_keeps_its_round_and_counts_in_its_own_window(self):
        bounds = [(datetime.datetime(2026, 12, 4, tzinfo=TZ), datetime.datetime(2026, 12, 6, tzinfo=TZ))]
        rows = measure.review_rows(measure.review_items([
            handback(1, four("- O1 quality new: a — x:1")),
            handback(1, four("- O1 quality kept: a — x:1"), [(1, "quality", "no")], day=1)]), bounds)
        self.assertEqual([(r["round"], r["reviews"], r["raisedQuality"]) for r in rows], [(2, 1, 0)])

    def test_review_launched_by_hand_counts_like_the_others(self):
        hb = handback(1, four())
        hb["prompt"] = hb["prompt"].replace("Mode: atw\n", "")
        self.assertEqual(by_round([hb])[1]["reviews"], 1)

    def test_review_without_objection_counts_zero(self):
        row = by_round([handback(1, four())])[1]
        self.assertEqual((row["reviews"], row["reviewsFourJudgements"], row["raisedQuality"], row["leftOpenQuality"]),
                         (1, 1, 0, 0))


class States(unittest.TestCase):
    def test_grave_in_round_1_kept_unmarked_in_round_2_is_grave_in_round_1_only(self):
        rows = by_round([handback(1, four("- O1 security grave new: a — x:1")),
                         handback(2, four("- O1 security kept: a — x:1"), [(1, "security", "no")])])
        self.assertEqual((rows[1]["raisedGrave"], rows[2]["keptGrave"], rows[2]["keptSecurity"]), (1, 0, 1))

    def test_answered_but_missing_from_the_follow_up_is_kept(self):
        rows = by_round([handback(1, four("- O1 performance new: a — x:1")),
                         handback(2, four(), [(1, "performance", "argued")])])
        self.assertEqual(rows[2]["keptPerformance"], 1)
        self.assertEqual(rows[2]["keptGrave"], 0)

    def test_never_answered_in_the_last_review_is_left_open_in_that_round(self):
        rows = by_round([handback(1, four("- O1 quality new: a — x:1", "- O2 security grave new: b — y:1")),
                         handback(2, four("- O1 quality kept: a — x:1"), [(1, "quality", "no"), (2, "security",
                                                                                                "corrected: y:1")])])
        self.assertEqual((rows[1]["leftOpenQuality"], rows[1]["leftOpenSecurity"]), (0, 0))
        self.assertEqual((rows[2]["leftOpenQuality"], rows[2]["keptQuality"]), (1, 1))
        self.assertEqual(rows[2]["keptSecurity"], 1)

    def test_withdrawn_is_corrected_or_argued_away_with_the_judgement_of_its_objection(self):
        rows = by_round([handback(1, four("- O1 quality new: a — x:1", "- O2 conformity new: b — y:1")),
                         handback(2, four("- O1 withdrawn", "- O2 withdrawn"),
                                  [(1, "quality", "corrected: x:1"), (2, "conformity", "the AC says so")])])
        self.assertEqual((rows[2]["correctedQuality"], rows[2]["arguedAwayConformity"]), (1, 1))

    def test_withdrawn_without_objection_line_takes_its_last_review_line(self):
        hb = handback(2, four("- O1 withdrawn"), [(1, "quality", "corrected: x:1")])
        hb["prompt"] = hb["prompt"].replace("Objection O1 quality: something — src/a.py:1\n", "")
        rows = by_round([handback(1, four("- O1 performance new: a — x:1")), hb])
        self.assertEqual(rows[2]["correctedPerformance"], 1)

    def test_older_form_leaves_security_performance_and_grave_empty(self):
        rows = by_round([handback(1, older("- O1 quality new: a — x:1"))])
        self.assertEqual((rows[1]["raisedQuality"], rows[1]["raisedConformity"]), (1, 0))
        for col in ("raisedSecurity", "keptPerformance", "leftOpenSecurity", "raisedGrave", "keptGrave", "leftOpenGrave"):
            self.assertEqual(rows[1][col], "")

    def test_mixed_window_says_how_many_reviews_have_four_judgements(self):
        row = by_round([handback(1, older()), handback(2, four(), story="features/b/b.story.md")])[1]
        self.assertEqual((row["reviews"], row["reviewsFourJudgements"], row["raisedSecurity"]), (2, 1, 0))


class Output(unittest.TestCase):
    def test_rounds_ascending_unknown_last(self):
        rows = measure.review_rows(measure.review_items([
            handback(1, four(), [(1, "quality", "x")], story="features/u/u.story.md"),
            handback(1, four("- O1 quality new: a — x:1")),
            handback(2, four(), [(1, "quality", "corrected: x:1")])]),
            [(datetime.datetime(2026, 12, 1, tzinfo=TZ), datetime.datetime(2026, 12, 31, tzinfo=TZ))])
        self.assertEqual([r["round"] for r in rows], [1, 2, "unknown"])

    def test_detail_sums_give_reviews_csv_again(self):
        bounds = [(datetime.datetime(2026, 12, 1, tzinfo=TZ), datetime.datetime(2026, 12, 31, tzinfo=TZ))]
        items = measure.review_items([handback(1, four("- O1 quality new: a — x:1")),
                                      handback(2, older("- O3 conformity new: b — y:1"), story="features/b/b.story.md")])
        detail = measure.detail_rows(items, bounds)
        self.assertEqual({d["story"] for d in detail}, {STORY, "features/b/b.story.md"})
        self.assertEqual(sum(d["raisedQuality"] + d["raisedConformity"] for d in detail), 2)
        self.assertEqual(sum(d["reviews"] for d in detail), measure.review_rows(items, bounds)[0]["reviews"])

    def test_windows_by_cut(self):
        bounds = measure.window_bounds("2026-11-16", "2026-12-17", None, ["2026-11-30", "2026-12-08", "2026-12-12"], TZ)
        self.assertEqual([(s.date().isoformat(), e.date().isoformat()) for s, e in bounds],
                         [("2026-11-16", "2026-11-30"), ("2026-11-30", "2026-12-08"), ("2026-12-08", "2026-12-12"),
                          ("2026-12-12", "2026-12-17")])

    def test_cut_and_step_are_exclusive(self):
        p = subprocess.run([sys.executable, measure.__file__, "2026-12-01", "2026-12-02", "--step", "7",
                            "--cut", "2026-12-01"], capture_output=True, text=True)
        self.assertEqual(p.returncode, 2)


class Transcripts(unittest.TestCase):
    def test_reads_prompt_and_hand_back_of_a_reviewbot_run_under_any_prefix(self):
        with tempfile.TemporaryDirectory() as root:
            d = os.path.join(root, "proj", "session", "subagents")
            os.makedirs(d)
            lines = [
                {"type": "user", "cwd": "/repo", "timestamp": "2026-12-03T10:00:00Z",
                 "message": {"role": "user", "content": "Mode: atw\n" + STORY}},
                {"type": "assistant", "attributionAgent": "old-name:reviewbot", "agentId": "a1",
                 "timestamp": "2026-12-03T10:01:00Z",
                 "message": {"content": [{"type": "tool_use", "name": "SubagentHandback",
                                          "input": {"message": four()}}]}}]
            with open(os.path.join(d, "agent-a1.jsonl"), "w") as f:
                f.write("\n".join(json.dumps(x) for x in lines))
            with open(os.path.join(d, "agent-a2.jsonl"), "w") as f:
                f.write(json.dumps({**lines[1], "attributionAgent": "vanadium:tddman", "agentId": "a2"}))
            hbs = measure.read_handbacks(root)
        self.assertEqual(len(hbs), 1)
        self.assertEqual((hbs[0]["cwd"], hbs[0]["prompt"].splitlines()[1], hbs[0]["verdict"]), ("/repo", STORY, four()))
        self.assertEqual(hbs[0]["ts"], datetime.datetime(2026, 12, 3, 10, 1, tzinfo=TZ).timestamp())


if __name__ == "__main__":
    unittest.main()
