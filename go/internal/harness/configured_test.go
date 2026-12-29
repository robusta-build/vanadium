package harness

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/robusta-build/vanadium/go/internal/config"
)

func writeConfig(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "vanadium"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "vanadium", "vanadium.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchTakesVanadiumYamlOverDefaultAndPresetOverVanadiumYaml(t *testing.T) {
	s, dir := openRepo(t)
	writeConfig(t, dir, "settings: {rloqAnswer: human, pullRequest: false}\ndelivery: {tidy: true}\nbudgets: {fixRounds: 8, hookRelaunches: 9}\n")
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "e"}); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Read()
	if st.Settings.RloqAnswer != "human" || st.Settings.PullRequest || st.Budgets.FixRounds != 8 || st.Budgets.Minutes != 15 {
		t.Fatalf("%+v", st)
	}
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: PMF, Target: "e"}); err != nil {
		t.Fatal(err)
	}
	st, _ = s.Read()
	if st.Settings.PullRequest || st.Delivery.Tidy || st.Settings.RloqAnswer != "human" {
		t.Fatalf("pmf: %+v", st)
	}
}

func TestResumeAppliesARaisedBudgetAndKeepsCounters(t *testing.T) {
	s, dir := openRepo(t)
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "e"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := s.Bump(HookRelaunches); err != nil {
			t.Fatal(err)
		}
	}
	writeConfig(t, dir, "budgets: {hookRelaunches: 6}\n")
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "e"}); err != nil {
		t.Fatalf("raised budget should resume: %v", err)
	}
	st, _ := s.Read()
	if st.Budgets.HookRelaunches != 6 || st.Counters.HookRelaunches != 3 {
		t.Fatalf("%+v", st)
	}
}

func TestInvalidVanadiumYamlLaunchWritesNothing(t *testing.T) {
	s, dir := openRepo(t)
	writeConfig(t, dir, "budgets: {fixRounds: -1}\n")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
	_, err := seededLaunch(t, s, LaunchRequest{Preset: PMF, Target: "e"})
	var ke *config.KeyError
	if !errors.As(err, &ke) || ke.Key != "budgets.fixRounds" {
		t.Fatalf("got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, StateFile)); !os.IsNotExist(statErr) {
		t.Fatal("state file written")
	}
	if tagExists(dir, RollbackTag("e")) {
		t.Fatal("tag set")
	}
	if hasExcludeLine(dir) {
		t.Fatal("exclude written")
	}
}

func TestEffectiveSourcesAndOrder(t *testing.T) {
	budget := 12.5
	fix := 8
	got := Effective(config.Config{Budgets: config.BudgetsOverride{FixRounds: &fix}, Replay: config.ReplayOverride{Budget: &budget}})
	want := map[string]string{"settings.rloqAnswer": "default boss", "budgets.fixRounds": "vanadium.yaml 8", "replay.budget": "vanadium.yaml 12.5", "delivery.tidy": "default true"}
	if len(got) != 9 || got[0].Key != "settings.rloqAnswer" || got[8].Key != "replay.budget" {
		t.Fatalf("%v", got)
	}
	for _, v := range got {
		if w, ok := want[v.Key]; ok && string(v.Source)+" "+v.Value != w {
			t.Errorf("%s: %s %s, want %s", v.Key, v.Source, v.Value, w)
		}
	}
	if Effective(config.Config{})[8].Value != "25" {
		t.Fatal("default replay budget")
	}
}

func TestReplayBudgetOrder(t *testing.T) {
	dir := newRepo(t)
	src := replaySource{top: dir}
	if b, err := replayBudget(ReplayInput{}, src); err != nil || b != 25 {
		t.Fatalf("%v %v", b, err)
	}
	writeConfig(t, dir, "replay: {budget: 7}\n")
	if b, _ := replayBudget(ReplayInput{}, src); b != 7 {
		t.Fatalf("from file: %v", b)
	}
	if b, _ := replayBudget(ReplayInput{Budget: 3}, src); b != 3 {
		t.Fatalf("flag: %v", b)
	}
	writeConfig(t, dir, "replay: {budget: -1}\n")
	if _, err := replayBudget(ReplayInput{}, src); err == nil {
		t.Fatal("invalid file accepted")
	}
}

func TestReplayBudgetIgnoresARootFileOfTheFormerLayout(t *testing.T) {
	dir := newRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "vanadium.yaml"), []byte("replay: {budget: 7}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := replayBudget(ReplayInput{}, replaySource{top: dir}); err != nil || b != 25 {
		t.Fatalf("%v %v", b, err)
	}
}

func TestLaunchIgnoresARootFileOfTheFormerLayout(t *testing.T) {
	s, dir := openRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "vanadium.yaml"), []byte("budgets: {fixRounds: -1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if l := launch(t, s, ATW, "B1", false); l.Outcome != Fresh {
		t.Fatalf("got %+v", l)
	}
}
