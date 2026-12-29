package config

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/vanadium/go/internal/formernames"
	"github.com/robusta-build/vanadium/go/internal/version"
)

func write(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if content != "\x00absent" {
		putFile(t, Path(dir), content)
	}
	return dir
}

func putFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadEmptyForms(t *testing.T) {
	for name, content := range map[string]string{"absent": "\x00absent", "empty": "", "comments": "# nothing\n\n# more\n", "null": "~\n"} {
		t.Run(name, func(t *testing.T) {
			c, err := Load(write(t, content))
			if err != nil || len(c.Agents) != 0 || c.Settings.RloqAnswer != nil || c.Replay.Budget != nil {
				t.Fatalf("got %+v, %v", c, err)
			}
		})
	}
}

func TestLoadValid(t *testing.T) {
	c, err := Load(write(t, `
agents:
  bsman: {model: fable, effort: max}
  storyman: {model: opus}
  docman: {effort: low}
settings: {rloqAnswer: human, stopRight: free, pullRequest: false}
delivery: {merge: auto-to-develop, tidy: false}
budgets: {fixRounds: 8, hookRelaunches: 0, minutes: 30}
replay: {budget: 12.5}
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Agents["bsman"] != (Level{"fable", "max"}) || c.Agents["storyman"].Effort != "" || c.Agents["docman"].Model != "" {
		t.Fatalf("agents %+v", c.Agents)
	}
	if *c.Settings.RloqAnswer != "human" || *c.Settings.PullRequest || *c.Delivery.Merge != "auto-to-develop" || *c.Delivery.Tidy {
		t.Fatalf("settings %+v %+v", c.Settings, c.Delivery)
	}
	if *c.Budgets.FixRounds != 8 || *c.Budgets.HookRelaunches != 0 || *c.Budgets.Minutes != 30 || *c.Replay.Budget != 12.5 {
		t.Fatalf("budgets %+v %+v", c.Budgets, c.Replay)
	}
}

func TestLoadSectionsNullReadEmpty(t *testing.T) {
	c, err := Load(write(t, "agents:\nsettings:\n"))
	if err != nil || len(c.Agents) != 0 {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestLoadKeyErrors(t *testing.T) {
	cases := map[string]string{
		"agents:\n  storymann: {model: opus}\n":          "agents.storymann: {…}: unknown agent",
		"agents:\n  bsman: {model: gpt-5}\n":             "agents.bsman.model: gpt-5: must be sonnet, opus, haiku or fable",
		"agents:\n  bsman: {effort: huge}\n":             "agents.bsman.effort: huge: must be low, medium, high, xhigh or max",
		"agents:\n  bsman: {}\n":                         "agents.bsman: {}: must set model or effort",
		"agents:\n  bsman: {speed: 1}\n":                 "agents.bsman.speed: 1: unknown key",
		"budgets: {fixRounds: -1}\n":                     "budgets.fixRounds: -1: must be an integer >= 0",
		"budgets: {minutes: 1.5}\n":                      "budgets.minutes: 1.5: must be an integer >= 0",
		"settings: {workBranch: current}\n":              "settings.workBranch: current: unknown key",
		"settings: {foo: true}\n":                        "settings.foo: true: unknown key",
		"settings: {rloqAnswer: maybe}\n":                "settings.rloqAnswer: maybe: must be human or boss",
		"settings: {pullRequest: yes please}\n":          "settings.pullRequest: yes please: must be true or false",
		"delivery: {merge: always}\n":                    "delivery.merge: always: must be none or auto-to-develop",
		"delivery: {branch: x}\n":                        "delivery.branch: x: unknown key",
		"replay: {budget: 0}\n":                          "replay.budget: 0: must be a decimal > 0",
		"replay: {budget: abc}\n":                        "replay.budget: abc: must be a decimal > 0",
		"colors: {}\n":                                   "colors: {}: unknown key",
		"settings: [1]\n":                                "settings: […]: must be a mapping",
		"settings: {stopRight: free, stopRight: free}\n": "settings.stopRight: free: duplicate key",
	}
	for content, want := range cases {
		_, err := Load(write(t, content))
		var ke *KeyError
		if !errors.As(err, &ke) || err.Error() != want {
			t.Errorf("%q: got %v, want %q", content, err, want)
		}
	}
}

func TestLoadBoolSpellings(t *testing.T) {
	c, err := Load(write(t, "settings: {pullRequest: True}\ndelivery: {tidy: FALSE}\n"))
	if err != nil || !*c.Settings.PullRequest || *c.Delivery.Tidy {
		t.Fatalf("%v", err)
	}
}

func TestLoadUnreadable(t *testing.T) {
	for _, content := range []string{"- a\n- b\n", "just text", "a: [unclosed\n", "\t\tbad: :\n"} {
		_, err := Load(write(t, content))
		if !errors.Is(err, ErrUnreadable) {
			t.Errorf("%q: got %v", content, err)
		}
	}
}

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	if Root(dir) != dir {
		t.Fatalf("outside a repository: %s", Root(dir))
	}
}

func TestAgentsTableEqualsAgentsFolder(t *testing.T) {
	files, err := filepath.Glob("../../../agents/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no agent files: %v", err)
	}
	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".md"))
	}
	var table []string
	for _, a := range Agents() {
		table = append(table, a.Name)
	}
	if strings.Join(names, ",") != strings.Join(table, ",") || len(table) != 14 {
		t.Fatalf("table %v, folder %v", table, names)
	}
}

func TestAgentValuesSourcePerField(t *testing.T) {
	c := Config{Agents: map[string]Level{"bsman": {Model: "fable"}}}
	var got []string
	for _, v := range AgentValues(c) {
		if strings.HasPrefix(v.Key, "agents.bsman.") {
			got = append(got, v.Key+" "+string(v.Source)+" "+v.Value)
		}
	}
	if strings.Join(got, "|") != "agents.bsman.model vanadium.yaml fable|agents.bsman.effort session " {
		t.Fatalf("%v", got)
	}
	if len(AgentValues(c)) != 28 || AgentValues(c)[0].Key != "agents.boss.model" {
		t.Fatalf("order or count: %v", AgentValues(c)[0])
	}
}

func harnessDefaults() []Value {
	return []Value{
		{"settings.rloqAnswer", Default, "boss"}, {"settings.stopRight", Default, "stop-list"},
		{"settings.pullRequest", Default, "true"},
		{"delivery.merge", Default, "none"}, {"delivery.tidy", Default, "true"},
		{"budgets.fixRounds", Default, "5"}, {"budgets.hookRelaunches", Default, "3"}, {"budgets.minutes", Default, "15"},
		{"replay.budget", Default, "25"},
	}
}

func TestTemplateUncommentedIsValid(t *testing.T) {
	tpl := Template(harnessDefaults())
	if !strings.Contains(tpl, "# opus/high") && !strings.Contains(tpl, "boss: {model: opus, effort: high}") {
		t.Fatalf("no proposed levels:\n%s", tpl)
	}
	if c, err := Load(write(t, tpl)); err != nil || len(c.Agents) != 0 {
		t.Fatalf("commented template: %v", err)
	}
	var lines []string
	for _, l := range strings.Split(tpl, "\n") {
		if strings.HasPrefix(l, "  # ") && strings.Contains(l, ":") {
			l = "  " + strings.TrimPrefix(l, "  # ")
		}
		lines = append(lines, l)
	}
	c, err := Load(write(t, strings.Join(lines, "\n")))
	if err != nil || len(c.Agents) != 14 || *c.Replay.Budget != 25 || *c.Budgets.Minutes != 15 {
		t.Fatalf("uncommented: %+v %v", c, err)
	}
}

func TestInitExclusive(t *testing.T) {
	dir := t.TempDir()
	path, err := Init(dir, "agents:\n")
	if err != nil || path != Path(dir) {
		t.Fatalf("%s %v", path, err)
	}
	if _, err := Init(dir, "other"); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "agents:\n" {
		t.Fatalf("file changed: %q", b)
	}
}

func TestStoriesTicketRequired(t *testing.T) {
	c, err := Load(write(t, "stories: {ticketRequired: true}\n"))
	if err != nil || c.Stories.TicketRequired == nil || !*c.Stories.TicketRequired {
		t.Fatalf("%+v %v", c, err)
	}
	if v := StoryValues(c); len(v) != 1 || v[0] != (Value{"stories.ticketRequired", FromFile, "true"}) {
		t.Fatalf("%v", v)
	}
	if v := StoryValues(Config{}); v[0] != (Value{"stories.ticketRequired", Default, "false"}) {
		t.Fatalf("%v", v)
	}
	for content, want := range map[string]string{
		"stories: {ticketRequired: yes}\n":      "stories.ticketRequired: yes: must be true or false",
		"stories: {ticketRequired: \"true\"}\n": "stories.ticketRequired: true: must be true or false",
		"stories: {ticketRequired: 1}\n":        "stories.ticketRequired: 1: must be true or false",
		"stories: {other: 1}\n":                 "stories.other: 1: unknown key",
	} {
		if _, err := Load(write(t, content)); err == nil || err.Error() != want {
			t.Errorf("%q: %v", content, err)
		}
	}
}

func TestTemplateCarriesTheStoriesSectionCommented(t *testing.T) {
	tpl := Template(harnessDefaults())
	if !strings.Contains(tpl, "# stories:\n#   ticketRequired: false") || !strings.Contains(tpl, "storyman submit refuses a story without ticket") {
		t.Fatalf("%s", tpl)
	}
}

func TestTemplateOpensWithTheVersionKey(t *testing.T) {
	tpl := Template(harnessDefaults())
	if !strings.HasPrefix(tpl, "vanadium: "+version.Current()+"\n") {
		t.Errorf("%q", tpl[:40])
	}
	if _, err := Load(write(t, tpl)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAcceptsAnyVersionKeyValueAndItsAbsence(t *testing.T) {
	for _, text := range []string{"vanadium: banana\n", "vanadium: 0.2.0\nsettings:\n", "settings:\n"} {
		if _, err := Load(write(t, text)); err != nil {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestAuditKey(t *testing.T) {
	c, err := Load(write(t, "audit: true\n"))
	if err != nil || c.Audit == nil || !*c.Audit {
		t.Fatalf("%+v %v", c, err)
	}
	if v := AuditValues(c); v != (Value{"audit", FromFile, "true"}) {
		t.Fatalf("%v", v)
	}
	if v := AuditValues(Config{}); v != (Value{"audit", Default, "false"}) {
		t.Fatalf("%v", v)
	}
	for content, want := range map[string]string{
		"audit: yes\n":      "audit: yes: must be true or false",
		"audit: \"true\"\n": "audit: true: must be true or false",
		"audit: 1\n":        "audit: 1: must be true or false",
		"audit:\n":          "audit: null: must be true or false",
	} {
		if _, err := Load(write(t, content)); err == nil || err.Error() != want {
			t.Errorf("%q: %v", content, err)
		}
	}
}

func TestTemplateCarriesTheAuditKeyCommented(t *testing.T) {
	tpl := Template(harnessDefaults())
	if !strings.Contains(tpl, "\n# audit: false") {
		t.Fatalf("%s", tpl)
	}
}

func TestFileNamesAndSource(t *testing.T) {
	if File != "vanadium.yaml" || FromFile != "vanadium.yaml" {
		t.Errorf("%q %q", File, FromFile)
	}
}

func formerFile() string { return formernames.Abbrev() + ".yaml" }

func putFormerFile(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, formerFile()), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadNeverReadsAFormerFileAlone(t *testing.T) {
	dir := t.TempDir()
	putFormerFile(t, dir, "audit: true\nagents:\n  bsman: {model: fable}\n")
	if c, err := Load(dir); err != nil || c.Audit != nil || len(c.Agents) != 0 {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestAFormerFileNextToTheFileChangesNothingToLoad(t *testing.T) {
	dir := write(t, "audit: true\n")
	putFormerFile(t, dir, "audit: false\nbad: 1\n")
	if c, err := Load(dir); err != nil || c.Audit == nil || !*c.Audit {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestInitWritesTheFileNextToAFormerFile(t *testing.T) {
	dir := t.TempDir()
	putFormerFile(t, dir, "audit: true\n")
	path, err := Init(dir, "audit: false\n")
	if err != nil || path != Path(dir) {
		t.Fatalf("%q %v", path, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "audit: false\n" {
		t.Errorf("%q %v", got, err)
	}
}

func TestTheFormerVersionKeyIsAnUnknownKey(t *testing.T) {
	text := formernames.Abbrev() + ": 0.1.0\naudit: true\n"
	_, err := Load(write(t, text))
	var keyErr *KeyError
	if !errors.As(err, &keyErr) || keyErr.Key != formernames.Abbrev() || keyErr.Reason != "unknown key" {
		t.Errorf("%v", err)
	}
}

func TestLinePrefixIsTheFile(t *testing.T) {
	if got := Line(errors.New("bad: 1: unknown key")); got != "vanadium.yaml: bad: 1: unknown key" {
		t.Errorf("%q", got)
	}
}

func TestPathIsUnderTheVanadiumFolder(t *testing.T) {
	root := filepath.Join("some", "root")
	if got := Path(root); got != filepath.Join(root, "vanadium", "vanadium.yaml") {
		t.Errorf("%q", got)
	}
}

func TestFeaturesDirIsUnderTheVanadiumFolder(t *testing.T) {
	root := filepath.Join("some", "root")
	if got := FeaturesDir(root); got != filepath.Join(root, "vanadium", "features") {
		t.Errorf("%q", got)
	}
}

func TestLoadIgnoresARootFileOfTheFormerLayout(t *testing.T) {
	dir := t.TempDir()
	putFile(t, filepath.Join(dir, File), "audit: true\nagents:\n  bsman: {model: fable}\n")
	if c, err := Load(dir); err != nil || c.Audit != nil || len(c.Agents) != 0 {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestLoadReportsAnInvalidFileBesideAValidRootFileOfTheFormerLayout(t *testing.T) {
	dir := write(t, "bad: 1\n")
	putFile(t, filepath.Join(dir, File), "audit: true\n")
	var keyErr *KeyError
	if _, err := Load(dir); !errors.As(err, &keyErr) || keyErr.Key != "bad" {
		t.Fatalf("%v", err)
	}
}

func TestInitCreatesTheVanadiumFolder(t *testing.T) {
	dir := t.TempDir()
	path, err := Init(dir, "audit: false\n")
	if err != nil || path != filepath.Join(dir, "vanadium", File) {
		t.Fatalf("%q %v", path, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "audit: false\n" {
		t.Errorf("%q %v", got, err)
	}
}

func TestInitLeavesAnExistingVanadiumFolderUntouched(t *testing.T) {
	dir := t.TempDir()
	story := filepath.Join(FeaturesDir(dir), "a", "a.story.md")
	putFile(t, story, "story\n")
	if _, err := Init(dir, "audit: false\n"); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(story); err != nil || string(got) != "story\n" {
		t.Errorf("%q %v", got, err)
	}
}

func TestInitFailsWhenTheVanadiumFolderIsAFile(t *testing.T) {
	dir := t.TempDir()
	putFile(t, filepath.Join(dir, "vanadium"), "not a folder\n")
	if _, err := Init(dir, "audit: false\n"); err == nil || errors.Is(err, ErrExists) {
		t.Fatalf("%v", err)
	}
}

func TestALinkedWorktreeInTheFormerLayoutReadsItsOwnRootFormerLayout(t *testing.T) {
	main, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitIn := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	gitIn(main, "init", "-q")
	putFile(t, filepath.Join(main, File), "audit: true\n")
	gitIn(main, "add", ".")
	gitIn(main, "commit", "-q", "-m", "former layout")
	other, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(other, "linked")
	gitIn(main, "worktree", "add", "-q", linked)
	putFile(t, Path(main), "audit: true\n")
	if Root(linked) != linked {
		t.Fatalf("root %q", Root(linked))
	}
	if c, err := Load(Root(linked)); err != nil || c.Audit != nil {
		t.Fatalf("%+v %v", c, err)
	}
}
