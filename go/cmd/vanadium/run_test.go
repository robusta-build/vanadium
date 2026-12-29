package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/robusta-build/vanadium/go/internal/cli"
)

func runRun(dir string, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = runCommand{Cwd: dir}.Run(args, cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

var createdLine = regexp.MustCompile(`^created \d{8}T\d{6}Z-[0-9a-f]{4}\n$`)

func TestRunIsRegistered(t *testing.T) {
	for _, c := range commands() {
		if c.Name() == "run" {
			return
		}
	}
	t.Fatal("run is not registered")
}

func TestRunStartCreatesThenResumesTheSameRun(t *testing.T) {
	dir := harnessRepo(t)
	code, out, errOut := runRun(dir, "start", "feat")
	if code != 0 || !createdLine.MatchString(out) || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	id := strings.TrimPrefix(strings.TrimSpace(out), "created ")
	code, out, _ = runRun(dir, "start", "feat")
	if code != 0 || out != "resumed "+id+"\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestRunStartOfAnotherTargetExitsFiveAndWritesNothing(t *testing.T) {
	dir := harnessRepo(t)
	_, out, _ := runRun(dir, "start", "feat")
	id := strings.TrimPrefix(strings.TrimSpace(out), "created ")
	before, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	code, out, errOut := runRun(dir, "start", "other")
	if code != 5 || out != "" || errOut != "vanadium run: run "+id+" of feat is open in this worktree\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	if string(after) != string(before) {
		t.Fatal("the file changed")
	}
	code, out, _ = runRun(dir, "start", "other", "--reset")
	closed, created, _ := strings.Cut(out, "\n")
	if code != 0 || closed != "closed "+id+" feat" || !createdLine.MatchString(created) {
		t.Fatalf("reset: %d %q", code, out)
	}
}

func TestRunStartClosesTheRunOfAnotherTargetThatReadsOver(t *testing.T) {
	dir := harnessRepo(t)
	_, out, _ := runRun(dir, "start", "B6")
	id := strings.TrimPrefix(strings.TrimSpace(out), "created ")
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	if code, _, errOut := runHarness(dir, "stop", "--motive", "4", "--detail", "x"); code != 0 {
		t.Fatalf("stop: %d %q", code, errOut)
	}
	code, out, errOut := runRun(dir, "start", "B7")
	closed, created, _ := strings.Cut(out, "\n")
	if code != 0 || errOut != "" || closed != "closed "+id+" B6" || !createdLine.MatchString(created) {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B7"); code != 0 || out != "replaced B6 by B7\n" {
		t.Fatalf("write: %d %q %q", code, out, errOut)
	}
}

func TestHarnessWriteOfAnotherTargetThanTheRunKeyExitsFiveUnlessReset(t *testing.T) {
	dir := harnessRepo(t)
	_, out, _ := runRun(dir, "start", "B6")
	id := strings.TrimPrefix(strings.TrimSpace(out), "created ")
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	state := filepath.Join(dir, ".harness-state.json")
	before, _ := os.ReadFile(state)
	code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B7")
	if code != 5 || out != "" || errOut != "vanadium harness: run "+id+" of B6 is open in this worktree\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if after, _ := os.ReadFile(state); string(after) != string(before) {
		t.Fatal("the file changed")
	}
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B7", "--reset"); code != 0 || out != "reset B7\n" {
		t.Fatalf("reset: %d %q %q", code, out, errOut)
	}
	if code, out, _ := runRun(dir, "start", "B6"); code != 0 || out != "resumed "+id+"\n" {
		t.Fatalf("the key is kept as found: %d %q", code, out)
	}
}

func TestARunEndingOnADependencyOutsideTheRunFinishesAndFreesTheWorktree(t *testing.T) {
	dir := harnessRepo(t)
	for _, s := range []struct{ folder, slug, dependsOn string }{{"other", "far", ""}, {"e", "a", "dependsOn: far\n"}} {
		folder := filepath.Join(dir, "vanadium", "features", s.folder, s.slug)
		_ = os.MkdirAll(folder, 0o755)
		body := "---\nlastUpdate: 2026-12-01\nfeature: " + s.slug + "\ninfix: X\nstatus: ACTIVE\n" + s.dependsOn + "---\n"
		_ = os.WriteFile(filepath.Join(folder, s.slug+".story.md"), []byte(body), 0o644)
	}
	runRun(dir, "start", "e")
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "e"); code != 0 || out != "fresh e\n" {
		t.Fatalf("write: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := runHarness(dir, "finish"); code != 0 {
		t.Fatalf("finish: %d %q", code, errOut)
	}
	if code, out, _ := runRun(dir, "start", "B7"); code != 0 || !createdLine.MatchString(out) {
		t.Fatalf("no run left to close: %d %q", code, out)
	}
}

func TestRunStartAcceptsTheFlagBeforeTheTarget(t *testing.T) {
	dir := harnessRepo(t)
	if code, out, _ := runRun(dir, "start", "--reset", "feat"); code != 0 || !createdLine.MatchString(out) {
		t.Fatalf("%d %q", code, out)
	}
}

func TestRunStartUsageErrorsExitOne(t *testing.T) {
	dir := harnessRepo(t)
	for _, args := range [][]string{{}, {"stop"}, {"start"}, {"start", "a", "b"}, {"start", "a", "--bogus"}, {"start", " "}} {
		code, out, errOut := runRun(dir, args...)
		if code != 1 || out != "" || !strings.HasPrefix(errOut, "vanadium run: ") || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
}

func TestRunStartOutsideARepositoryExitsTwo(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	code, out, errOut := runRun(dir, "start", "feat")
	if code != 2 || out != "" || !strings.HasPrefix(errOut, "vanadium run: ") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestRunStartOnALockedFileExitsFour(t *testing.T) {
	dir := harnessRepo(t)
	lock := filepath.Join(dir, ".harness-state.json.lock")
	if err := os.WriteFile(lock, []byte("held"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runRun(dir, "start", "feat")
	if code != 4 || out != "" || !strings.HasPrefix(errOut, "vanadium run: ") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestRunStartOverARunOnlyFileThenHarnessWriteAndFinish(t *testing.T) {
	dir := harnessRepo(t)
	_, out, _ := runRun(dir, "start", "B6")
	id := strings.TrimPrefix(strings.TrimSpace(out), "created ")
	if code, _, errOut := runHarness(dir, "read"); code != 3 {
		t.Fatalf("a run-only file reads as no state: %d %q", code, errOut)
	}
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B6"); code != 0 || out != "fresh B6\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if code, out, _ := runRun(dir, "start", "B6"); code != 0 || out != "resumed "+id+"\n" {
		t.Fatalf("write keeps the run: %d %q", code, out)
	}
	if code, _, errOut := runHarness(dir, "finish"); code != 0 {
		t.Fatalf("%d %q", code, errOut)
	}
	if code, out, _ := runRun(dir, "start", "B6"); code != 0 || !createdLine.MatchString(out) || strings.Contains(out, id) {
		t.Fatalf("a new run after finish: %d %q", code, out)
	}
}

func TestRunStartThenFinishDeletesARunOnlyFile(t *testing.T) {
	dir := harnessRepo(t)
	runRun(dir, "start", "B6")
	if code, _, errOut := runHarness(dir, "finish"); code != 0 {
		t.Fatalf("%d %q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness-state.json")); !os.IsNotExist(err) {
		t.Fatalf("file kept: %v", err)
	}
}
