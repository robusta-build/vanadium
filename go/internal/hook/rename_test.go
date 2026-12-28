package hook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/robusta-build/vanadium/go/internal/config"
	"github.com/robusta-build/vanadium/go/internal/formernames"
)

const repoRoot = "../../.."

func formerAgent(e ev, agentType string) ev {
	e["agent_id"], e["agent_type"] = "f1", agentType
	return e
}

var (
	formerBoss   = formernames.Abbrev() + ":boss"
	formerTddman = formernames.Abbrev() + ":tddman"
)

func TestTheFormerPrefixIsClassifiedOther(t *testing.T) {
	cases := map[string]Caller{
		"vanadium:boss":                    Boss,
		"vanadium:tddman":                  PluginAgent,
		formerBoss:                         Other,
		formerTddman:                       Other,
		formernames.Repository() + ":boss": Other,
	}
	for agentType, want := range cases {
		if got := classify(Event{AgentID: "a", AgentType: agentType}); got != want {
			t.Errorf("%s: %v, want %v", agentType, got, want)
		}
	}
}

func TestTheTurnEndGuardLetsAFormerBossThrough(t *testing.T) {
	dir, store := enforcedRepo(t)
	assertSilent(t, dir, formerAgent(turnEnd(ev{"hook_event_name": "SubagentStop"}), formerBoss))
	assertSilent(t, dir, formerAgent(tool("SubagentHandback", ev{"message": "done"}), formerBoss))
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestTheQuestionGuardLetsAFormerBossThrough(t *testing.T) {
	dir, _ := enforcedRepo(t)
	assertSilent(t, dir, formerAgent(tool("AskUserQuestion", ev{}), formerBoss))
}

func TestTheStatusGuardLetsAFormerAgentThrough(t *testing.T) {
	dir, _ := enforcedRepo(t)
	assertSilent(t, dir, formerAgent(tool("SubagentHandback", ev{"message": "no status"}), formerTddman))
	assertSilent(t, dir, formerAgent(ev{"hook_event_name": "SubagentStop", "last_assistant_message": "no status"}, formerTddman))
}

func TestTheRunReportGuardsLetAFormerAgentThrough(t *testing.T) {
	dir, _ := enforcedRepo(t)
	for _, e := range []ev{
		formerAgent(ev{"hook_event_name": "SubagentStart"}, formerTddman),
		formerAgent(tool("SubagentHandback", ev{"message": "done\nStatus: DONE"}), formerTddman),
	} {
		code, out, errOut := runAt(t, dir, clock, e)
		silent(t, code, out, errOut)
	}
	assertNoReportsDir(t, dir)
}

// Scenario: session A, under the former plugin, claimed the run; session B of the renamed plugin runs vanadium:boss.
func TestARunOwnedByAnotherSessionDoesNotBindTheRenamedBoss(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, owned(turnEnd(nil), "A"))
	assertSilent(t, dir, owned(boss(turnEnd(ev{"hook_event_name": "SubagentStop"})), "B"))
	assertSilent(t, dir, owned(boss(tool("SubagentHandback", ev{"message": "done"})), "B"))
	assertSilent(t, dir, owned(boss(tool("AskUserQuestion", ev{})), "B"))
	if n := relaunches(t, store); n != 1 {
		t.Errorf("counter %d, want 1", n)
	}
}

func TestTheWelcomeNamesVanadiumAndNoFormerName(t *testing.T) {
	if !strings.HasPrefix(welcomeMessage, "Welcome to Vanadium: https://www.robusta.build/vanadium. ") {
		t.Errorf("%q", welcomeMessage)
	}
	if strings.Contains(strings.ToLower(welcomeMessage), formernames.Abbrev()) {
		t.Errorf("welcome names the former plugin: %q", welcomeMessage)
	}
	if welcomeMarker != "welcome-shown" {
		t.Errorf("marker %q", welcomeMarker)
	}
}

func TestTheFreeVersionReminderSaysVanadium(t *testing.T) {
	if got := reminderText(licenseState{kind: "absent"}); !strings.HasPrefix(got, "Vanadium is the free version") {
		t.Errorf("%q", got)
	}
}

// largestTable is the levels table with every agent overridden, each row at its longest model and effort wording.
func largestTable() string {
	longest := ""
	for _, model := range append([]string{""}, config.Models...) {
		for _, effort := range append([]string{""}, config.Efforts...) {
			cfg := config.Config{Agents: map[string]config.Level{}}
			for _, a := range config.Agents() {
				cfg.Agents[a.Name] = config.Level{Model: config.Model(model), Effort: config.Effort(effort)}
			}
			if table := levelsTable(cfg); utf8.RuneCountInString(table) > utf8.RuneCountInString(longest) {
				longest = table
			}
		}
	}
	return longest
}

// rootOfLength copies the real routine under a plugin folder whose path is n characters long.
func rootOfLength(t *testing.T, n int) string {
	t.Helper()
	base := t.TempDir()
	pad := n - utf8.RuneCountInString(base) - 1
	if pad < 1 {
		t.Skipf("temp dir %q longer than %d", base, n)
	}
	root := filepath.Join(base, strings.Repeat("v", pad))
	dir := filepath.Join(root, "skills", "routine")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), mustRead(t, filepath.Join(repoRoot, filepath.FromSlash(skillPath))), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := utf8.RuneCountInString(root); got != n {
		t.Fatalf("root of %d characters, want %d", got, n)
	}
	return root
}

func TestTheRoutineLeavesRoomForTheLargestLevelsTable(t *testing.T) {
	checkout, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	table := largestTable()
	for name, root := range map[string]string{"checkout": checkout, "installed plugin": rootOfLength(t, 120)} {
		context, err := sessionContext(root)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if n := utf8.RuneCountInString(context + "\n" + table); n > contextCap {
			t.Errorf("%s: routine %d + table %d = %d characters, over %d", name, utf8.RuneCountInString(context), utf8.RuneCountInString(table)+1, n, contextCap)
		}
	}
}

func TestTheStartCommandKnowsTheHeaderLine(t *testing.T) {
	start := string(mustRead(t, filepath.Join(repoRoot, "commands", "start.md")))
	if !strings.Contains(start, header) {
		t.Fatalf("commands/start.md lacks the header line %q", header)
	}
}

// section is the text of the `## <name>` section of a markdown file, empty when absent.
func section(text, name string) string {
	_, after, found := strings.Cut(text, "\n## "+name+"\n")
	if !found {
		return ""
	}
	body, _, _ := strings.Cut(after, "\n## ")
	return body
}

func TestTheRulesTakenOutOfTheRoutineLiveWhereItNamesThem(t *testing.T) {
	routine := string(mustRead(t, filepath.Join(repoRoot, filepath.FromSlash(skillPath))))
	references := filepath.Join(repoRoot, "skills", "routine", "references")
	cases := []struct {
		file, cited, section string
		rules                []string
	}{
		{"frontmatter.md", "references/frontmatter.md`; the rules to read and write it: its §Read and write", "Read and write", []string{"- Block:", "- Read:", "- Create:", "- Change:", "- Status change:", "- No block:"}},
		{"fix-loop.md", "references/fix-loop.md` §Rules", "Rules", []string{"Red test impossible", "Nicolas writes or names the test", "The fix stays captured and open", "Forced, without test", "Outside ATW", "the entry stays open"}},
	}
	for _, c := range cases {
		if !strings.Contains(routine, c.cited) {
			t.Errorf("the routine does not name %s", c.cited)
		}
		body := section(string(mustRead(t, filepath.Join(references, c.file))), c.section)
		for _, rule := range c.rules {
			if !strings.Contains(body, rule) {
				t.Errorf("%s §%s lacks %q", c.file, c.section, rule)
			}
		}
	}
}
