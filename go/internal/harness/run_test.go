package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

var runIDPattern = regexp.MustCompile(`^\d{8}T\d{6}Z-[0-9a-f]{4}$`)

var runAt = time.Date(2026, 12, 12, 10, 15, 0, 0, time.UTC)

func runKeyOf(t *testing.T, dir string) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := json.Unmarshal(readFile(t, dir), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestStartRunWritesARunOnlyFileWithoutState(t *testing.T) {
	s, dir := openRepo(t)
	got, err := s.StartRun("feat", runAt, false)
	if err != nil || got.Resumed || !runIDPattern.MatchString(got.ID) || !strings.HasPrefix(got.ID, "20261212T101500Z-") {
		t.Fatalf("got %+v %v", got, err)
	}
	m := runKeyOf(t, dir)
	if len(m) != 1 || m["run"] == nil {
		t.Fatalf("file %v", m)
	}
	if _, err := s.Read(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("a run-only file reads as no state, got %v", err)
	}
	if id := s.Run(); id == nil || *id != got.ID {
		t.Fatalf("run %v", id)
	}
	exclude := git(t, dir, "rev-parse", "--git-path", "info/exclude")
	raw, _ := os.ReadFile(filepath.Join(dir, exclude))
	if !strings.Contains(string(raw), "/"+StateFile+"*") {
		t.Fatalf("exclude %q", raw)
	}
}

func TestStartRunResumesTheSameTarget(t *testing.T) {
	s, _ := openRepo(t)
	first, _ := s.StartRun("feat", runAt, false)
	second, err := s.StartRun("feat", runAt.Add(time.Hour), false)
	if err != nil || !second.Resumed || second.ID != first.ID {
		t.Fatalf("got %+v %v", second, err)
	}
}

func TestStartRunRefusesAnotherTargetUnlessReset(t *testing.T) {
	s, dir := openRepo(t)
	first, _ := s.StartRun("feat", runAt, false)
	before := readFile(t, dir)
	_, err := s.StartRun("other", runAt.Add(time.Hour), false)
	var open *RunOpenError
	if !errors.Is(err, ErrRunOpen) || !errors.As(err, &open) || open.ID != first.ID || open.Target != "feat" {
		t.Fatalf("got %v", err)
	}
	if string(readFile(t, dir)) != string(before) {
		t.Fatal("a refusal writes nothing")
	}
	reset, err := s.StartRun("other", runAt.Add(time.Hour), true)
	if err != nil || reset.Resumed || reset.ID == first.ID {
		t.Fatalf("got %+v %v", reset, err)
	}
	if reset.Closed == nil || *reset.Closed != (RunKey{ID: first.ID, Target: "feat"}) {
		t.Fatalf("reset closes the run of feat: %+v", reset.Closed)
	}
}

// openRunOf starts the run of target, writes its state, then lets shape change that state.
func openRunOf(t *testing.T, s *store, target string, shape func(*State)) RunStart {
	t.Helper()
	started, err := s.StartRun(target, runAt, false)
	if err != nil {
		t.Fatal(err)
	}
	launch(t, s, ATW, target, false)
	if err := s.Update(func(st *State) error { shape(st); return nil }); err != nil {
		t.Fatal(err)
	}
	return started
}

func withoutRunKey(t *testing.T, data []byte) map[string]json.RawMessage {
	t.Helper()
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "run")
	return m
}

func TestStartRunClosesTheRunOfAnotherTargetThatReadsOver(t *testing.T) {
	shapes := map[string]func(*State){
		"valid run stop, story running": func(st *State) { st.Stop = &Stop{BrokenPlan, "x"} },
		"stories and none running":      func(st *State) { st.Stories[0].Status = StorySubmitted },
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			s, dir := openRepo(t)
			first := openRunOf(t, s, "B6", shape)
			before := readFile(t, dir)
			got, err := s.StartRun("B7", runAt.Add(time.Hour), false)
			if err != nil || got.Resumed || got.ID == first.ID || !runIDPattern.MatchString(got.ID) {
				t.Fatalf("got %+v %v", got, err)
			}
			if got.Closed == nil || *got.Closed != (RunKey{ID: first.ID, Target: "B6"}) {
				t.Fatalf("closed %+v", got.Closed)
			}
			after := readFile(t, dir)
			if !reflect.DeepEqual(withoutRunKey(t, before), withoutRunKey(t, after)) {
				t.Fatalf("the rest of the file changed:\n%s\n%s", before, after)
			}
			if key := s.runKey(); key == nil || *key != (RunKey{ID: got.ID, Target: "B7"}) {
				t.Fatalf("key %+v", key)
			}
			if l := launch(t, s, ATW, "B7", false); l.Outcome != Replaced || l.OldTarget != "B6" {
				t.Fatalf("launch %+v", l)
			}
		})
	}
}

func TestStartRunRefusesTheRunOfAnotherTargetThatDoesNotReadOverUnlessReset(t *testing.T) {
	setups := map[string]func(t *testing.T, s *store) string{
		"run-only file": func(t *testing.T, s *store) string {
			first, _ := s.StartRun("B6", runAt, false)
			return first.ID
		},
		"stopped state of an earlier target": func(t *testing.T, s *store) string {
			launch(t, s, ATW, "C", false)
			if err := s.Stop(Stop{BrokenPlan, "x"}); err != nil {
				t.Fatal(err)
			}
			first, _ := s.StartRun("B6", runAt, false)
			return first.ID
		},
		"own state listing no story": func(t *testing.T, s *store) string {
			return openRunOf(t, s, "B6", func(st *State) { st.Stories = []StoryRun{} }).ID
		},
		"a running story and no run stop": func(t *testing.T, s *store) string {
			return openRunOf(t, s, "B6", func(*State) {}).ID
		},
	}
	for name, setup := range setups {
		t.Run(name, func(t *testing.T) {
			s, dir := openRepo(t)
			id := setup(t, s)
			before := readFile(t, dir)
			_, err := s.StartRun("B7", runAt.Add(time.Hour), false)
			var open *RunOpenError
			if !errors.As(err, &open) || open.ID != id || open.Target != "B6" {
				t.Fatalf("got %v", err)
			}
			if string(readFile(t, dir)) != string(before) {
				t.Fatal("a refusal writes nothing")
			}
			got, err := s.StartRun("B7", runAt.Add(time.Hour), true)
			if err != nil || got.Closed == nil || *got.Closed != (RunKey{ID: id, Target: "B6"}) || got.ID == id {
				t.Fatalf("reset: %+v %v", got, err)
			}
		})
	}
}

func TestStartRunReadsAnUnreadableStateAsNotOver(t *testing.T) {
	s, dir := openRepo(t)
	raw := []byte(`{"run":{"id":"20261212T101500Z-3f9a","target":"B6"},"version":3}` + "\n")
	if err := os.WriteFile(filepath.Join(dir, StateFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartRun("B7", runAt, false); !errors.Is(err, ErrRunOpen) {
		t.Fatalf("got %v", err)
	}
	if string(readFile(t, dir)) != string(raw) {
		t.Fatal("a refusal writes nothing")
	}
}

func TestStartRunKeepsAnExistingStateAndAddsTheKey(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	got, err := s.StartRun("B6", runAt, false)
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.Read()
	if err != nil || st.Run == nil || st.Run.ID != got.ID || st.Run.Target != "B6" || st.Target != "B6" {
		t.Fatalf("got %+v %v", st, err)
	}
	if runKeyOf(t, dir)["run"] == nil {
		t.Fatal("run key written")
	}
}

func TestLaunchKeepsTheRunKeyInEveryOutcomeItWrites(t *testing.T) {
	s, _ := openRepo(t)
	got, _ := s.StartRun("B6", runAt, false)
	for _, c := range []struct {
		target  string
		reset   bool
		outcome LaunchOutcome
	}{{"B6", false, Fresh}, {"B6", false, Resumed}, {"B6", true, Reset}, {"B7", true, Reset}, {"B6", false, Replaced}} {
		if l := launch(t, s, ATW, c.target, c.reset); l.Outcome != c.outcome {
			t.Fatalf("launch %+v: outcome %s", c, l.Outcome)
		}
		if key := s.runKey(); key == nil || *key != (RunKey{ID: got.ID, Target: "B6"}) {
			t.Fatalf("launch %+v changed the run key: %+v", c, key)
		}
	}
}

func TestLaunchOfAnotherTargetThanTheRunKeyIsRefused(t *testing.T) {
	s, dir := openRepo(t)
	first := openRunOf(t, s, "B6", func(st *State) { st.Stop = &Stop{BrokenPlan, "x"} })
	before := readFile(t, dir)
	_, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "B7"})
	var open *RunOpenError
	if !errors.Is(err, ErrRunOpen) || !errors.As(err, &open) || open.ID != first.ID || open.Target != "B6" {
		t.Fatalf("got %v", err)
	}
	if string(readFile(t, dir)) != string(before) {
		t.Fatal("a refusal writes nothing")
	}
}

func TestLaunchRefusedByTheRunKeyLeavesTagAndExclusionUnchanged(t *testing.T) {
	s, dir := openRepo(t)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "x")
	raw := []byte(`{"run":{"id":"20261212T101500Z-3f9a","target":"B6"}}` + "\n")
	if err := os.WriteFile(filepath.Join(dir, StateFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: PMF, Target: "e"}); !errors.Is(err, ErrRunOpen) {
		t.Fatalf("got %v", err)
	}
	if string(readFile(t, dir)) != string(raw) {
		t.Fatal("state file changed")
	}
	if tagExists(dir, RollbackTag("e")) {
		t.Fatal("rollback tag set")
	}
	exclude, _ := os.ReadFile(filepath.Join(dir, git(t, dir, "rev-parse", "--git-path", "info/exclude")))
	if strings.Contains(string(exclude), StateFile) {
		t.Fatalf("exclusion added: %q", exclude)
	}
}

func TestLaunchOverARunOnlyFileIsFresh(t *testing.T) {
	s, _ := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if l := launch(t, s, ATW, "B6", false); l.Outcome != Fresh {
		t.Fatalf("got %+v", l)
	}
}

func TestUpdateOnARunOnlyFileReadsAbsent(t *testing.T) {
	s, _ := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if _, err := s.Sync(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
}

func TestFinishRemovesTheRunKeyOfAState(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	_, _ = s.StartRun("B6", runAt, false)
	if err := s.Finish(); err != nil {
		t.Fatal(err)
	}
	st, err := s.Read()
	if err != nil || !st.Finished || st.Run != nil {
		t.Fatalf("got %+v %v", st, err)
	}
	if s.Run() != nil {
		t.Fatal("no run id after finish")
	}
	if runKeyOf(t, dir)["run"] != nil {
		t.Fatal("key removed from the file")
	}
	again, _ := s.StartRun("B6", runAt.Add(time.Hour), false)
	if again.Resumed {
		t.Fatal("a new run after a finished one")
	}
}

func TestFinishDeletesARunOnlyFile(t *testing.T) {
	s, dir := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if err := s.Finish(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); !os.IsNotExist(err) {
		t.Fatalf("file still there: %v", err)
	}
}

func TestRunIsNilWithoutKeyOrWithAnUnreadableFile(t *testing.T) {
	s, dir := openRepo(t)
	if s.Run() != nil {
		t.Fatal("no file")
	}
	_ = os.WriteFile(filepath.Join(dir, StateFile), []byte("{not json"), 0o644)
	if s.Run() != nil {
		t.Fatal("unreadable file")
	}
}

func TestBeginRecordsTheRunAndMeasuredCarriesIt(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "20261212T101500Z-3f9a")
	writeReport(t, rs, "a1", validReport)
	if err := rs.Complete("a1", at0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if m["run"] != "20261212T101500Z-3f9a" {
		t.Fatalf("measured %v", m)
	}
}

func TestMissingWritesAnEmptyRunWithoutRunKey(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	if err := rs.Missing("a1", "vanadium:tddman", at0.Add(time.Minute), "no report"); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if v, ok := m["run"]; !ok || v != "" {
		t.Fatalf("measured %v", m)
	}
}

func TestARunOnlyFileIsValidJSONWhateverTheTarget(t *testing.T) {
	s, dir := openRepo(t)
	target := "a\x01b\"\\é"
	if _, err := s.StartRun(target, runAt, false); err != nil {
		t.Fatal(err)
	}
	m := runKeyOf(t, dir)
	if m["run"].(map[string]any)["target"] != target {
		t.Fatalf("got %v", m)
	}
}
