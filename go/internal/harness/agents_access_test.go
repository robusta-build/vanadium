package harness

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	ownsLine  = regexp.MustCompile(`(?m)^- Owns: *(.*)$`)
	editsLine = regexp.MustCompile(`(?m)^- Edits:`)
	readsLine = regexp.MustCompile(`(?m)^- Reads:`)
	editGenre = regexp.MustCompile("(?m)^  - (story|epic|design doc|brainstorm|bulk|fix):")
)

func agentFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "agents", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no agent file: %v", err)
	}
	return files
}

func accessSections(text string) (access, policy string, titles int) {
	access, policy = sectionOf(text, "## Document access"), sectionOf(text, "## Resolve policy")
	return access, policy, strings.Count(text, "\n## Document access\n") + strings.Count(text, "\n## Resolve policy\n")
}

func sectionOf(text, title string) string {
	start := strings.Index(text, "\n"+title+"\n")
	if start < 0 {
		return ""
	}
	rest := text[start+1:]
	if end := strings.Index(rest[3:], "\n## "); end >= 0 {
		rest = rest[:end+3]
	}
	return rest
}

// TestEveryAgentDeclaresItsDocumentAccess checks the title pair, the labels and their order in the 14 agents.
func TestEveryAgentDeclaresItsDocumentAccess(t *testing.T) {
	for _, file := range agentFiles(t) {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		access, policy, titles := accessSections(text)
		name := filepath.Base(file)
		if access == "" || policy == "" || titles != 2 {
			t.Errorf("%s: want each of the two titles once, got access=%t policy=%t titles=%d", name, access != "", policy != "", titles)
			continue
		}
		if !strings.HasPrefix(text[strings.Index(text, "\n## Document access\n")+1+len(access):], "\n## Resolve policy\n") {
			t.Errorf("%s: Resolve policy must immediately follow Document access", name)
		}
		if !strings.HasSuffix(strings.TrimRight(access, "\n"), "document-access.md`.") {
			t.Errorf("%s: Document access must end with the pointer to document-access.md", name)
		}
		o, e, r := ownsLine.FindStringIndex(access), editsLine.FindStringIndex(access), readsLine.FindStringIndex(access)
		if o == nil || e == nil || r == nil || !(o[0] < e[0] && e[0] < r[0]) {
			t.Errorf("%s: want Owns:, Edits:, Reads: in that order", name)
		}
		if len(ownsLine.FindAllString(access, -1)) != 1 {
			t.Errorf("%s: want one Owns:", name)
		}
		if strings.Contains(access, "Answer:") {
			t.Errorf("%s: Edits: must not list the Answer: line", name)
		}
		seen := map[string]bool{}
		for _, m := range editGenre.FindAllStringSubmatch(access, -1) {
			if seen[m[1]] {
				t.Errorf("%s: Edits: names %s twice", name, m[1])
			}
			seen[m[1]] = true
		}
	}
}

// TestNoGenreIsOwnedTwice checks that each genre has at most one owner among the agents.
func TestNoGenreIsOwnedTwice(t *testing.T) {
	owner := map[string]string{}
	for _, file := range agentFiles(t) {
		raw, _ := os.ReadFile(file)
		m := ownsLine.FindStringSubmatch(sectionOf(string(raw), "## Document access"))
		if m == nil {
			continue
		}
		genre := strings.TrimSpace(m[1])
		if genre == "none" {
			continue
		}
		if prev, taken := owner[genre]; taken {
			t.Errorf("genre %q owned by %s and %s", genre, prev, filepath.Base(file))
		}
		owner[genre] = filepath.Base(file)
	}
	want := map[string]string{"story": "storyman.md", "epic": "epicman.md", "design doc": "designman.md", "fix": "fixman.md"}
	for genre, agent := range want {
		if owner[genre] != agent {
			t.Errorf("genre %q: want owner %s, got %q", genre, agent, owner[genre])
		}
	}
}

var pluginRoot = filepath.Join("..", "..", "..")

func methodText(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(pluginRoot, filepath.FromSlash(path)))
	if err != nil {
		t.Error(err)
	}
	return string(raw)
}

func methodFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, dir := range []string{"agents", "skills", "references"} {
		err := fs.WalkDir(os.DirFS(pluginRoot), dir, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// TestTheStoryRulesHaveOneSource checks that the writing rules of a story live in story-rules.md alone, cited by storyman and epicman.
func TestTheStoryRulesHaveOneSource(t *testing.T) {
	rules := methodText(t, "skills/routine/references/story-rules.md")
	for _, title := range []string{"Hierarchy", "Writing", "Open questions", "Brainstorm", "Resolve", "Resolved key", "Check"} {
		if strings.Count(rules, "\n## "+title+"\n") != 1 {
			t.Errorf("story-rules.md: want the section %q once", title)
		}
	}
	for _, agent := range []string{"agents/storyman.md", "agents/epicman.md"} {
		if !strings.Contains(methodText(t, agent), "story-rules.md") {
			t.Errorf("%s does not cite story-rules.md", agent)
		}
	}
	gone := map[string][]string{
		"agents/storyman.md": {
			"\n## Concision goal\n", "\n## Formatting\n", "\n## Discovery of the project context (before writing)\n",
			"\n## Acceptance Criteria\n", "\n## Open Questions\n", "\n## Boundaries\n", "\n## Ticket\n", "\n## Dependencies\n",
			"\n## Documentation updates\n", "\n### Template\n", "\n### Check before handing back\n", "\n#### resolve an epic\n",
			"corrects that AC", "contradicts an AC",
		},
		"skills/open-question/SKILL.md": {"contradicts an AC"},
	}
	for path, phrases := range gone {
		for _, phrase := range phrases {
			if strings.Contains(methodText(t, path), phrase) {
				t.Errorf("%s still holds %q", path, phrase)
			}
		}
	}
	for _, path := range methodFiles(t) {
		if path != "agents/storyman.md" && strings.Contains(methodText(t, path), "storyman resolve <epic>") {
			t.Errorf("%s still names storyman resolve <epic>", path)
		}
	}
}

// TestOneResolveWritesEveryConsequence checks that the method files state the resolve across epics, and that no sentence of the former one is left.
func TestOneResolveWritesEveryConsequence(t *testing.T) {
	stated := map[string][]string{
		"agents/boss.md": {
			"vanadium:epicman update <epic> : follow-ups",
			"vanadium:storyman update <story path> : follow-up <key>: <event>",
			"vanadium:designman update <story> : follow-up <key>: <event>",
			"git ls-files --others --exclude-standard -- ",
			"git add -- <untracked paths>",
			"boss refused: <name>: no answer placed; pass Epic: <epic> with the source.",
			"Stopped: run — unsafe <reason> before the commit of <epic>",
			"Resolve: nothing to resolve",
			"`Not carried: <key> — <document> — <status>`",
			"`Not written: <document> — <epic> stopped — <event or command>`",
			"`Stopped: <epic> — not run`",
			"when the run wrote a line there, or a stopped run whose answers the pass commits",
			"one whose answers are all already resolved or not carried gets none",
			"unless it is the same text in a document that differs from HEAD or is untracked, left by a run cut short",
			"`Not written: <document> — <epic> not run — <event>`",
			"or several with no base name to tell which",
			"those carried by a stopped run included",
			"\nResolved:\n", "\nAlready resolved: ", "\nNeeds you:\n",
			"- Pending: ", "- Not carried: ", "- Not written: ", "- Stopped: ", "- Not staged: ",
			"(modified before the run)",
		},
		"agents/epicman.md": {
			"vanadium:epicman update <epic> : follow-ups",
			"Replaces, for <scope>, the decision of <date>",
		},
		"skills/routine/references/story-rules.md": {"an entry, its `Answer:` included, that names the decision of another epic"},
		"skills/open-question/SKILL.md":            {"unless its entry, the `Answer:` included, names the decision of another epic"},
	}
	for path, phrases := range stated {
		for _, phrase := range phrases {
			if !strings.Contains(methodText(t, path), phrase) {
				t.Errorf("%s does not state %q", path, phrase)
			}
		}
	}
	gone := map[string][]string{
		"agents/boss.md": {
			"its commit and the report", "two epics in one run, but for `<epics>` of",
			"only the current epic is resolved", "no bulker, no epicman", "of another epic, or in several documents",
			"when a single story does and the epic none", "exit 0 required", "no commit, no relaunch",
			"Not resolved:", "Answers: integration", "Resolve: epicman", "Resolve stopped:", "§Resolve steps 1 and 3 to 7",
			"The `Resolve:` line is", "`Not carried:` and `untouched` lines go to the report", "keyless `atw` line",
		},
		"agents/epicman.md": {
			"and nothing else of that line", "by Modes 1 and 2", "nothing in Modes 1 and 2",
			"Modes 6 and 7, and Mode 3 once a story has an answer to carry",
			"its content in Modes 3, 6 and 7, its status keys", "the decision of another epic",
		},
		"agents/storyman.md":                       {"the decision of another epic"},
		"skills/routine/references/story-rules.md": {"or another decision, cannot be absorbed"},
		"skills/open-question/SKILL.md":            {"(it contradicts another decision,"},
	}
	for path, phrases := range gone {
		for _, phrase := range phrases {
			if strings.Contains(methodText(t, path), phrase) {
				t.Errorf("%s still holds %q", path, phrase)
			}
		}
	}
}

// TestNoReservationEndsAsASentence checks the hand-back lines of the agents boss launches, placed before the status block.
func TestNoReservationEndsAsASentence(t *testing.T) {
	const consequence = "Follow-up: <document path> : <key>: <event>"
	const reservations = "Reservations: <key | To do \"<line head>\">, …"
	lines := map[string][]string{
		"epicman":   {consequence, reservations},
		"storyman":  {consequence, reservations},
		"designman": {consequence, reservations},
		"bsman":     {reservations},
		"tddman":    {"Follow-up: <document path> : reservation of tddman: <what>"},
	}
	for agent, wanted := range lines {
		text := methodText(t, "agents/"+agent+".md")
		for _, line := range wanted {
			if !strings.Contains(text, line) {
				t.Errorf("%s does not hand back %q", agent, line)
			}
		}
		for _, phrase := range []string{"A reservation that is not an entry", "The final message starts with `Status:"} {
			if strings.Contains(text, phrase) {
				t.Errorf("%s still holds %q", agent, phrase)
			}
		}
		if !strings.Contains(text, "The final message ends with the status block") {
			t.Errorf("%s does not end its final message with the status block", agent)
		}
	}
}
