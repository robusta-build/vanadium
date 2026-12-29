package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Scenario of reference: epic "e" owns vanadium/features/e/e.fix.md holding
// FIX-E-1 (P2, open), FIX-E-2 (P0, open), FIX-E-3 (P0, stamped), FIX-E-4 (no priority, open);
// harness-mechanics owns vanadium/features/h/h.fix.md holding FIX-H-1 (P1, open);
// an archived epic keeps vanadium/features/__done/old/old.fix.md holding FIX-OLD-1 (open).

const fixDocE = "vanadium/features/e/e.fix.md"

func headed(key, priority, fixed string) string {
	head := "## " + key + " — a defect"
	if priority != "" {
		head += " (" + priority + ")"
	}
	return head + "\n\n### Problem\n\nbroken\n\n- Fixed:" + fixed + "\n\n"
}

func fixRepo(t *testing.T) (*store, string) {
	t.Helper()
	s, dir := openRepo(t)
	mkdirPut(t, dir, fixDocE, "---\ninfix: E\n---\n# Fix\n\n"+
		headed("FIX-E-1", "P2", "")+headed("FIX-E-2", "P0", "")+headed("FIX-E-3", "P0", " 2026-12-01")+headed("FIX-E-4", "", ""))
	mkdirPut(t, dir, "vanadium/features/h/h.fix.md", "# Fix\n\n"+headed("FIX-H-1", "P1", ""))
	mkdirPut(t, dir, "vanadium/features/__done/old/old.fix.md", "# Fix\n\n"+headed("FIX-OLD-1", "", ""))
	return s, dir
}

func fixLaunch(t *testing.T, s StateStore, target string, reset bool) Launch {
	t.Helper()
	l, err := s.Launch(LaunchRequest{Preset: ATW, Target: target, Reset: reset})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func fixRuns(t *testing.T, s StateStore) []string {
	t.Helper()
	st, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range st.Fixes {
		line := f.Key + " " + string(f.Status) + " " + f.Document
		if f.Stop != nil {
			line += " " + strconv.Itoa(int(f.Stop.Motive)) + " " + f.Stop.Detail
		}
		out = append(out, line)
	}
	return out
}

func stampFixed(t *testing.T, dir, rel, key string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head := "## " + key + " "
	i := strings.Index(string(data), head)
	j := i + strings.Index(string(data[i:]), "- Fixed:") + len("- Fixed:")
	text := string(data[:j]) + " 2026-12-29" + string(data[j:])
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadFixDocumentReadsThePriorityOfTheHeadLine(t *testing.T) {
	text := headed("FIX-E-1", "P2", "") + headed("FIX-E-2", "P0", "") + headed("FIX-E-4", "", "") + "## FIX-E-5: colon form (P5)\n"
	var got []int
	for _, e := range ReadFixDocument(text) {
		got = append(got, e.Priority)
	}
	if want := []int{2, 0, -1, 5}; !reflect.DeepEqual(got, want) {
		t.Errorf("priorities %v, want %v", got, want)
	}
}

func TestIsFixTargetSeparatesKeysAndDocumentsFromSlugs(t *testing.T) {
	for target, want := range map[string]bool{
		"FIX-E-1": true, "FIX-E-1,FIX-H-1": true, "FIX-AGENT_LEVELS-12": true, "vanadium/features/e/e.fix.md": true,
		"e": false, "fix-e-1": false, "FIX-E-1,e": false, "FIX-E-1, FIX-H-1": false, "FIX-E": false,
	} {
		if got := IsFixTarget(target); got != want {
			t.Errorf("%q: %v", target, got)
		}
	}
}

func TestKeyTargetListsTheNamedKeysInTheOrderNamed(t *testing.T) {
	s, _ := fixRepo(t)
	if l := fixLaunch(t, s, "FIX-H-1,FIX-E-3,FIX-E-1,FIX-OLD-1", false); l.Outcome != Fresh {
		t.Fatalf("outcome %s", l.Outcome)
	}
	wantLines(t, fixRuns(t, s),
		"FIX-H-1 running vanadium/features/h/h.fix.md",
		"FIX-E-3 fixed "+fixDocE,
		"FIX-E-1 running "+fixDocE,
		"FIX-OLD-1 running vanadium/features/__done/old/old.fix.md")
	if st, _ := s.Read(); len(st.Stories) != 0 || st.Version != 5 {
		t.Errorf("stories %v, version %d", st.Stories, st.Version)
	}
}

func TestDocumentTargetSortsByPriorityThenLineUnprioritisedLast(t *testing.T) {
	s, dir := fixRepo(t)
	fixLaunch(t, s, fixDocE, false)
	want := []string{
		"FIX-E-2 running " + fixDocE,
		"FIX-E-3 fixed " + fixDocE,
		"FIX-E-1 running " + fixDocE,
		"FIX-E-4 running " + fixDocE,
	}
	wantLines(t, fixRuns(t, s), want...)
	abs := filepath.Join(dir, filepath.FromSlash(fixDocE))
	if _, err := s.Launch(LaunchRequest{Preset: ATW, Target: abs, Reset: true}); err != nil {
		t.Fatal(err)
	}
	wantLines(t, fixRuns(t, s), want...)
}

func TestFixTargetRefusalsWriteNothing(t *testing.T) {
	s, dir := fixRepo(t)
	mkdirPut(t, dir, "vanadium/features/k/k.fix.md", "# Fix\n\n"+headed("FIX-H-1", "P1", ""))
	mkdirPut(t, dir, "vanadium/features/__cancelled/c/c.fix.md", "# Fix\n\n"+headed("FIX-GONE-1", "", ""))
	for target, want := range map[string]string{
		"FIX-ZZ-1":                     "FIX-ZZ-1 is in no fix document",
		"FIX-GONE-1":                   "FIX-GONE-1 is in no fix document",
		"FIX-E-1,FIX-H-1":              "FIX-H-1 is in vanadium/features/h/h.fix.md and vanadium/features/k/k.fix.md",
		"vanadium/features/z/z.fix.md": "vanadium/features/z/z.fix.md is not a fix document",
	} {
		_, err := s.Launch(LaunchRequest{Preset: ATW, Target: target})
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != "target" || fe.Reason != want {
			t.Errorf("%s: got %v", target, err)
		}
	}
	if _, err := s.Launch(LaunchRequest{Preset: PMF, Target: "FIX-E-1"}); err == nil || err.Error() != "target: pmf runs an epic" {
		t.Errorf("pmf: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); !os.IsNotExist(err) {
		t.Error("a refusal wrote the state file")
	}
}

func TestSyncReadsFixedOverAStopAndAddsEntriesWrittenToADocumentTarget(t *testing.T) {
	s, dir := fixRepo(t)
	fixLaunch(t, s, fixDocE, false)
	if err := s.StopFix("FIX-E-2", Stop{EscalationBudgetExhausted, "FIX-E-2: red test impossible"}); err != nil {
		t.Fatal(err)
	}
	stampFixed(t, dir, fixDocE, "FIX-E-2")
	path := filepath.Join(dir, filepath.FromSlash(fixDocE))
	data, _ := os.ReadFile(path)
	_ = os.WriteFile(path, append(data, []byte(headed("FIX-E-5", "P0", "")+headed("FIX-E-6", "", " 2026-12-29"))...), 0o644)
	if _, err := s.Sync(); err != nil {
		t.Fatal(err)
	}
	wantLines(t, fixRuns(t, s),
		"FIX-E-2 fixed "+fixDocE,
		"FIX-E-3 fixed "+fixDocE,
		"FIX-E-5 running "+fixDocE,
		"FIX-E-1 running "+fixDocE,
		"FIX-E-4 running "+fixDocE)
}

func TestSyncStopsAnEntryItsDocumentLost(t *testing.T) {
	s, dir := fixRepo(t)
	fixLaunch(t, s, "FIX-H-1", false)
	put(t, filepath.Join(dir, "vanadium/features/h"), "h.fix.md", "# Fix\n")
	if _, err := s.Sync(); err != nil {
		t.Fatal(err)
	}
	wantLines(t, fixRuns(t, s), "FIX-H-1 stopped vanadium/features/h/h.fix.md 4 FIX-H-1: entry not found in vanadium/features/h/h.fix.md")
}

func TestResumeKeepsTheFixStatusesAndResetRestartsTheOpenEntries(t *testing.T) {
	s, _ := fixRepo(t)
	fixLaunch(t, s, "FIX-E-1,FIX-E-3,FIX-H-1", false)
	if err := s.StopFix("FIX-E-1", Stop{BrokenPlan, "FIX-E-1: plan"}); err != nil {
		t.Fatal(err)
	}
	if l := fixLaunch(t, s, "FIX-E-1,FIX-E-3,FIX-H-1", false); l.Outcome != Resumed {
		t.Fatalf("outcome %s", l.Outcome)
	}
	wantLines(t, fixRuns(t, s),
		"FIX-E-1 stopped "+fixDocE+" 4 FIX-E-1: plan",
		"FIX-E-3 fixed "+fixDocE,
		"FIX-H-1 running vanadium/features/h/h.fix.md")
	fixLaunch(t, s, "FIX-E-1,FIX-E-3,FIX-H-1", true)
	wantLines(t, fixRuns(t, s),
		"FIX-E-1 running "+fixDocE,
		"FIX-E-3 fixed "+fixDocE,
		"FIX-H-1 running vanadium/features/h/h.fix.md")
}

func TestStopFixRefusalsLeaveTheFileUnchanged(t *testing.T) {
	s, dir := fixRepo(t)
	fixLaunch(t, s, "FIX-E-1,FIX-E-3", false)
	before := readFile(t, dir)
	for name, c := range map[string]struct {
		key    string
		stop   Stop
		reason string
	}{
		"not in the run": {"FIX-H-1", Stop{BrokenPlan, "x"}, "stop.fix: not an entry of the run: FIX-H-1"},
		"fixed":          {"FIX-E-3", Stop{BrokenPlan, "x"}, "stop.fix: FIX-E-3 is fixed"},
		"motive":         {"FIX-E-1", Stop{UndelegatedOutsideEffect, "x"}, "stop.motive: a fix stop is motive 4 or 7"},
		"no detail":      {"FIX-E-1", Stop{BrokenPlan, " "}, "stop.detail: must not be empty"},
	} {
		if err := s.StopFix(c.key, c.stop); err == nil || err.Error() != c.reason {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if string(readFile(t, dir)) != string(before) {
		t.Error("a refusal wrote")
	}
}

func TestRunOverAndRunningCountTheFixEntries(t *testing.T) {
	stop := &Stop{BrokenPlan, "x"}
	cases := map[string]struct {
		state   State
		over    bool
		running []string
	}{
		"no story, no entry":  {State{}, false, nil},
		"an entry running":    {State{Fixes: []FixRun{{Key: "FIX-E-1", Status: FixFixed}, {Key: "FIX-E-2", Status: FixRunning}}}, false, []string{"FIX-E-2"}},
		"every entry settled": {State{Fixes: []FixRun{{Key: "FIX-E-1", Status: FixFixed}, {Key: "FIX-E-2", Status: FixStopped, Stop: stop}}}, true, nil},
		"stories then keys": {State{Stories: []StoryRun{{Story: "a", Status: StoryRunning}},
			Fixes: []FixRun{{Key: "FIX-E-1", Status: FixRunning}}}, false, []string{"a", "FIX-E-1"}},
	}
	for name, c := range cases {
		if got := RunOver(c.state); got != c.over {
			t.Errorf("%s: RunOver %v", name, got)
		}
		if got := c.state.Running(); !reflect.DeepEqual(got, c.running) {
			t.Errorf("%s: Running %v", name, got)
		}
	}
}

func TestAFixRunWithAnEntryStoppedReadsOverAndYieldsTheRunKey(t *testing.T) {
	s, _ := fixRepo(t)
	if _, err := s.StartRun("FIX-E-1,FIX-H-1", runAt, false); err != nil {
		t.Fatal(err)
	}
	fixLaunch(t, s, "FIX-E-1,FIX-H-1", false)
	if err := s.StopFix("FIX-E-1", Stop{EscalationBudgetExhausted, "FIX-E-1: red"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartRun("e", runAt, false); !errors.Is(err, ErrRunOpen) {
		t.Fatalf("FIX-H-1 still runs: %v", err)
	}
	if err := s.Update(func(st *State) error { st.Fixes[1].Status = FixFixed; return nil }); err != nil {
		t.Fatal(err)
	}
	started, err := s.StartRun("e", runAt, false)
	if err != nil || started.Closed == nil || started.Closed.Target != "FIX-E-1,FIX-H-1" {
		t.Fatalf("%+v %v", started, err)
	}
}

func TestVersionFourReadsWithoutFixesAndRefusesTheKey(t *testing.T) {
	v4 := `{"version": 4, "presets": ["atw"], "target": "e", "stories": []}`
	st, err := decodeState([]byte(v4))
	if err != nil || st.Fixes == nil || len(st.Fixes) != 0 || st.Version != 5 {
		t.Fatalf("%+v %v", st.Fixes, err)
	}
	_, err = decodeState([]byte(`{"version": 4, "presets": ["atw"], "target": "e", "fixes": []}`))
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "fixes" {
		t.Errorf("fixes under version 4: %v", err)
	}
	_, err = decodeState([]byte(`{"version": 6, "presets": ["atw"], "target": "e"}`))
	if err == nil || err.Error() != "version: 6 is newer than 5" {
		t.Errorf("version 6: %v", err)
	}
}

func TestTheFixesKeyFollowsTheStories(t *testing.T) {
	s, dir := fixRepo(t)
	fixLaunch(t, s, "FIX-E-1", false)
	var keys []string
	dec := json.NewDecoder(strings.NewReader(string(readFile(t, dir))))
	_, _ = dec.Token()
	for dec.More() {
		tok, _ := dec.Token()
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		_ = dec.Decode(&skip)
	}
	joined := strings.Join(keys, ",")
	if !strings.Contains(joined, "stories,fixes,settings") {
		t.Errorf("key order %s", joined)
	}
}

func TestAKeyNamedTwiceIsOneEntryOfTheRun(t *testing.T) {
	s, _ := fixRepo(t)
	fixLaunch(t, s, "FIX-E-1,FIX-H-1,FIX-E-1", false)
	wantLines(t, fixRuns(t, s),
		"FIX-E-1 running "+fixDocE,
		"FIX-H-1 running vanadium/features/h/h.fix.md")
}
