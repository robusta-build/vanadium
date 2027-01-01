package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var relayLine = regexp.MustCompile(`^([a-z0-9-]+)/(\S+\.(?:epic|story)\.md)#((?:OQ|Gap)-[A-Z_]+-\d+) — \S.*$`)

func withoutMachineConfig(cmd *exec.Cmd) *exec.Cmd {
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	return cmd
}

type relayAnswer struct{ epic, document, key string }

func relayAnswers(t *testing.T) []relayAnswer {
	t.Helper()
	var answers []relayAnswer
	for _, line := range strings.Split(strings.TrimSpace(methodText(t, "evals/improve-resolve-replay/relay-2026-12-22.md")), "\n") {
		parts := relayLine.FindStringSubmatch(line)
		if parts == nil {
			t.Errorf("not <relay id> — <text>: %q", line)
			continue
		}
		answers = append(answers, relayAnswer{parts[1], parts[2], parts[3]})
	}
	return answers
}

func TestTheRelayOfTheReplayHoldsItsFourteenAnswers(t *testing.T) {
	var epics []string
	perEpic, keys := map[string]int{}, map[string]bool{}
	for _, answer := range relayAnswers(t) {
		if perEpic[answer.epic]++; perEpic[answer.epic] == 1 {
			epics = append(epics, answer.epic)
		}
		if keys[answer.key] {
			t.Errorf("%s answered twice", answer.key)
		}
		keys[answer.key] = true
	}
	if want := []string{"agent-cost", "agent-iteration-4", "plugin-directory"}; !slices.Equal(epics, want) {
		t.Errorf("epics in source order: %q, want %q", epics, want)
	}
	if perEpic["agent-cost"] != 4 || perEpic["agent-iteration-4"] != 6 || perEpic["plugin-directory"] != 4 {
		t.Errorf("answers per epic: %v", perEpic)
	}
}

// Scenario: the first run of 2026-12-22. HEAD touches the frontmatter epic alone; the epics agent-cost and frontmatter are modified,
// rooftop.yaml and the epics vanadium-rename, agent-iteration-4 and plugin-directory untracked; the 14 questions of the relay are pending.
// check.sh names its nine items as missing before the run, and none once each of them is written, here by hand, and committed.
func TestTheReplayTreeIsTheOneOfTheFirstRun(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash absent")
	}
	if exec.Command("git", "-C", pluginRoot, "cat-file", "-e", "8473ab7^{commit}").Run() != nil {
		t.Skip("the commits of the replay are not in this clone")
	}
	tree, scripts := filepath.Join(t.TempDir(), "replay"), filepath.Join(pluginRoot, "evals", "improve-resolve-replay")
	if out, err := withoutMachineConfig(exec.Command(bash, filepath.Join(scripts, "tree.sh"), tree)).CombinedOutput(); err != nil {
		t.Fatalf("tree.sh: %v\n%s", err, out)
	}
	report, err := exec.Command(bash, filepath.Join(scripts, "check.sh"), tree).Output()
	if missing := strings.Count(string(report), "missing: "); err == nil || missing != 9 || strings.Contains(string(report), "ok: ") {
		t.Errorf("check.sh before the run: %v, %d items missing, want 9\n%s", err, missing, report)
	}
	git := func(args ...string) []string {
		out, err := withoutMachineConfig(exec.Command("git", append([]string{"-C", tree, "-c", "core.quotePath=false"}, args...)...)).Output()
		if err != nil {
			t.Fatalf("git %q: %v", args, err)
		}
		return strings.Split(strings.Trim(string(out), "\n"), "\n")
	}
	if got := git("log", "-1", "--format=%s"); !strings.HasPrefix(got[0], "docs(bulker-show): submit bulker-show") {
		t.Errorf("HEAD: %q", got)
	}
	for _, path := range git("show", "--name-only", "--format=", "HEAD", "--", "vanadium/features", "features") {
		if !strings.HasPrefix(path, "vanadium/features/frontmatter/") {
			t.Errorf("the last commit touches %s", path)
		}
	}
	want := []string{
		" M vanadium/features/agent-cost/agent-cost.epic.md",
		" M vanadium/features/frontmatter/frontmatter.epic.md",
		"?? rooftop.yaml",
		"?? vanadium/features/agent-iteration-4/",
		"?? vanadium/features/plugin-directory/",
		"?? vanadium/features/vanadium-rename/",
	}
	if got := git("status", "--porcelain"); !slices.Equal(got, want) {
		t.Errorf("status: %q, want %q", got, want)
	}
	for _, answer := range relayAnswers(t) {
		document, err := os.ReadFile(filepath.Join(tree, "vanadium", "features", answer.epic, filepath.FromSlash(answer.document)))
		if err != nil {
			t.Error(err)
		}
		entry := regexp.MustCompile(`(?m)^- ` + answer.key + ` ?:(?:.*\n- )+Answer:[ \t]*$`)
		if got := len(entry.FindAll(document, -1)); got != 1 {
			t.Errorf("%s: %d pending entries %s, want 1", answer.document, got, answer.key)
		}
	}

	rewrite := func(document string, pairs ...string) {
		path := filepath.Join(tree, "vanadium", "features", filepath.FromSlash(document))
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.NewReplacer(pairs...).Replace(string(raw))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rewrite("agent-cost/agent-cost.epic.md",
		"- cost-baseline — ", "- [cost-baseline](cost-baseline/cost-baseline.story.md) — ",
		"  - Hand-off : la base 2026-12-03 → 2026-12-17 est le fichier posé dans le dossier de l'epic par la session principale.\n",
		"- [start-reminders](start-reminders/start-reminders.story.md) — deux rappels — not-ready\n  - `vanadium.yaml` has no `features:` key\n",
		"## Décisions structurantes\n", "## Décisions structurantes\n\n- 2026-12-22 — Remplace, pour linear-epicman, la décision du 2026-12-17. Réf : Gap-LINEAR_EPICMAN-1\n")
	rewrite("plugin-directory/plugin-directory.epic.md",
		"- plugin-folder —", "- launcher-hash — The launcher checks the hash of the executable — not-ready\n- plugin-folder —",
		" and for OQ-PLUGIN_DIRECTORY-3", "")
	rewrite("vanadium-rename/vanadium-rename.epic.md", "version: MVP\n", "version: MVP\ndependsOn: linear-epicman\n")
	for _, paths := range [][]string{{"agent-cost"}, {"agent-iteration-4", "vanadium-rename"}, {"plugin-directory"}} {
		for _, path := range paths {
			git("add", "--", "vanadium/features/"+path)
		}
		git("commit", "--quiet", "-m", "docs("+paths[0]+"): resolve answers")
	}
	if report, err := exec.Command(bash, filepath.Join(scripts, "check.sh"), tree).Output(); err != nil {
		t.Errorf("check.sh once every item is written: %v\n%s", err, report)
	}
}

// Scenario: the commits of two resolve passes, run as agents/boss.md writes them. The epic billing was committed with its questions,
// one of them with the French space before the colon; the epic search was untracked, so no commit ever held its question.
// A file another session staged, and a modified file outside the epics, stay out of both commits.
func TestTheHistoryTellsAnAnswerAlreadyResolved(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash absent")
	}
	method := methodText(t, "agents/boss.md")
	lookups := regexp.MustCompile(`(?m)^ *(git log --format=%h .*)$`).FindAllStringSubmatch(method, -1)
	commit := regexp.MustCompile(`(?m)^git add -- <untracked paths>\ngit commit --only .*$`).FindString(method)
	if len(lookups) != 2 || commit == "" {
		t.Fatalf("%d lookups, commit %q", len(lookups), commit)
	}
	dir := t.TempDir()
	run := func(script string) string {
		cmd := withoutMachineConfig(exec.Command(bash, "-ec", script))
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", script, err, out)
		}
		return string(out)
	}
	pass := func(epic, keys, paths, untracked string) {
		run(strings.NewReplacer("<epic>", epic, "<key>, <key>", keys, "<untracked paths>", untracked, "<paths>", paths).Replace(commit))
	}
	run(`git init -q . && git config user.name t && git config user.email t@example.org
		mkdir -p vanadium/features/billing vanadium/features/search
		printf -- '- OQ-BILLING-1: q\n- OQ-BILLING-2 : q\n' > vanadium/features/billing/billing.epic.md
		echo a > other.txt; echo a > staged.txt; git add .; git commit -qm init
		echo b > other.txt; echo b > staged.txt; git add staged.txt
		echo resolved > vanadium/features/billing/billing.epic.md; echo resolved > vanadium/features/search/search.epic.md`)
	pass("billing", "OQ-BILLING-1, OQ-BILLING-2", "vanadium/features/billing/billing.epic.md", "vanadium/features/billing/billing.epic.md")
	pass("search", "OQ-SEARCH-12", "vanadium/features/search/search.epic.md", "vanadium/features/search/search.epic.md")

	if got := run("git status --porcelain"); got != " M other.txt\nM  staged.txt\n" {
		t.Errorf("after the passes: %q", got)
	}
	for question, want := range map[[2]string]bool{
		{"billing", "OQ-BILLING-1"}: true, {"billing", "OQ-BILLING-2"}: true, {"billing", "OQ-BILLING-3"}: false,
		{"search", "OQ-SEARCH-12"}: true, {"search", "OQ-SEARCH-1"}: false, {"search", "OQ-BILLING-1"}: false,
	} {
		found := ""
		for _, lookup := range lookups {
			found += run(strings.NewReplacer("<epic>", question[0], "<key>", question[1]).Replace(lookup[1]))
		}
		if (found != "") != want {
			t.Errorf("%s in %s: commits %q, want one: %v", question[1], question[0], found, want)
		}
	}
}

// Scenario: two passes that carried their answers and committed nothing. The epic billing was committed with its question and its run
// was killed before any trace; the epic search is untracked, so only its register names the answers. The relaunch commits both.
// The bulk of billing, out of date, still heads a question resolved long ago: no document of the epic does.
func TestTheAnswersOfAStoppedRunAreCarriedUntilTheirCommit(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash absent")
	}
	method := methodText(t, "agents/boss.md")
	trace := regexp.MustCompile("`(- Resolve stopped — carried: <key>, <key>)`").FindStringSubmatch(method)
	lookups := regexp.MustCompile(`(?m)^ *(git grep .*|git -C <epic folder> show .*)$`).FindAllStringSubmatch(method, -1)
	if trace == nil || len(lookups) != 2 {
		t.Fatalf("trace %q, %d lookups", trace, len(lookups))
	}
	if stopped, history := strings.Index(method, "- Carried by a stopped run: "), strings.Index(method, "- Already resolved: its key"); stopped < 0 || stopped > history {
		t.Errorf("the history also holds the commit that added the question: it is read after the stopped run (%d, %d)", stopped, history)
	}
	dir := t.TempDir()
	run := func(script string) string {
		cmd := withoutMachineConfig(exec.Command(bash, "-c", script))
		cmd.Dir = dir
		out, _ := cmd.Output()
		return string(out)
	}
	register := "- D1 — atw OQ-SEARCH-3 — search.epic.md — decided: x. Why: OQ-SEARCH-4. Cost-if-wrong: reversible-in-story. Confidence: high.\n" +
		strings.Replace(trace[1], "<key>, <key>", "OQ-SEARCH-1, Gap-TAGS-12", 1) + "\n"
	run(`git init -q . && git config user.name t && git config user.email t@example.org
		mkdir -p vanadium/features/billing vanadium/features/search
		printf -- '- OQ-BILLING-1: q\n- OQ-BILLING-2 : q\n' > vanadium/features/billing/billing.epic.md
		mkdir vanadium/features/billing/invoices && echo '- OQ-INVOICES-1: q' > vanadium/features/billing/invoices/invoices.design.md
		echo '- OQ-BILLING-9: q' > vanadium/features/billing/billing.bulk.md
		git add . && git commit -qm init && echo carried > vanadium/features/billing/invoices/invoices.design.md && echo 'carried, Ref: OQ-BILLING-1' > vanadium/features/billing/billing.epic.md`)
	if err := os.WriteFile(filepath.Join(dir, "vanadium/features/search/decisions-and-questions.md"), []byte(register), 0o644); err != nil {
		t.Fatal(err)
	}
	expect := func(moment string, carried map[[2]string]bool) {
		for question, want := range carried {
			found := ""
			for _, lookup := range lookups {
				found += run(strings.NewReplacer("<epic folder>", "vanadium/features/"+question[0], "<epic>", question[0], "<key>", question[1]).Replace(lookup[1]))
			}
			if (found != "") != want {
				t.Errorf("%s, %s in %s: %q, want a line: %v", moment, question[1], question[0], found, want)
			}
		}
	}
	billing1, billing2, search1, tags12 := [2]string{"billing", "OQ-BILLING-1"}, [2]string{"billing", "OQ-BILLING-2"}, [2]string{"search", "OQ-SEARCH-1"}, [2]string{"search", "Gap-TAGS-12"}
	expect("before the relaunch", map[[2]string]bool{
		billing1: true, billing2: true, search1: true, tags12: true,
		{"billing", "OQ-INVOICES-1"}: true, {"billing", "OQ-BILLING-9"}: false,
		{"billing", "OQ-BILLING-3"}: false, {"search", "Gap-TAGS-1"}: false, {"search", "OQ-SEARCH-3"}: false, {"search", "OQ-SEARCH-4"}: false,
	})
	run("git add . && git commit -qm relaunch")
	expect("after its commit", map[[2]string]bool{billing1: false, billing2: false, search1: false, tags12: false})
	if problems := ReadRegister(register).Problems; len(problems) != 0 {
		t.Errorf("the register reader refuses the trace: %v", problems)
	}
}
