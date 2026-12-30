// Fix entries of a run — the fix target, its entries as run units and their sync with the fix documents.
//
// Design: vanadium/features/agent-iteration-4/boss-fix/boss-fix.design.md
// Requirements: R-BOSS_FIX-61, R-BOSS_FIX-62, R-BOSS_FIX-63, R-BOSS_FIX-64, R-BOSS_FIX-65, R-BOSS_FIX-67
package harness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/robusta-build/vanadium/go/internal/config"
)

type FixStatus string

const (
	FixRunning FixStatus = "running"
	FixFixed   FixStatus = "fixed"
	FixStopped FixStatus = "stopped"
)

// FixRun is one fix entry of the run; Document is the fix document, a `/` path relative to the worktree root.
type FixRun struct {
	Key      string    `json:"key"`
	Document string    `json:"document"`
	Status   FixStatus `json:"status"`
	Stop     *Stop     `json:"stop,omitempty"`
}

var fixKey = regexp.MustCompile(`^FIX-[A-Z0-9]+(?:_[A-Z0-9]+)*-[0-9]+$`)

// IsFixTarget is true for fix keys joined by `,` without space, or a path ending in `.fix.md`.
func IsFixTarget(target string) bool {
	if strings.HasSuffix(target, fixSuffix) {
		return true
	}
	for _, key := range strings.Split(target, ",") {
		if !fixKey.MatchString(key) {
			return false
		}
	}
	return true
}

// fixDocuments lists the `*.fix.md` under vanadium/features/, __done read, the other excluded folders skipped.
func fixDocuments(root string) []string {
	var found []string
	top := config.FeaturesDir(root)
	_ = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && p != top && ((excluded(d.Name()) && d.Name() != "__done") || strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules"):
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(d.Name(), fixSuffix):
			found = append(found, p)
		}
		return nil
	})
	sort.Strings(found)
	return found
}

func relativeDocument(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

func readEntries(root, document string) ([]FixEntry, error) {
	text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(document)))
	if err != nil {
		return nil, err
	}
	return ReadFixDocument(string(text)), nil
}

// resolveFixTarget lists the entries of a fix target in run order, a key named twice listed once; a *FieldError target names a key in no fix document or in two, or a path that is no fix document.
func resolveFixTarget(root, target string) ([]FixRun, error) {
	if strings.HasSuffix(target, fixSuffix) {
		return documentTarget(root, target)
	}
	return keyTarget(root, strings.Split(target, ","))
}

func documentTarget(root, target string) ([]FixRun, error) {
	path := target
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, filepath.FromSlash(target))
	}
	document := relativeDocument(root, path)
	entries, err := readEntries(root, document)
	if err != nil {
		return nil, &FieldError{"target", target + " is not a fix document"}
	}
	var runs []FixRun
	for _, e := range byPriority(entries) {
		runs = append(runs, FixRun{Key: e.Key, Document: document, Status: entryStatus(e)})
	}
	return runs, nil
}

func keyTarget(root string, keys []string) ([]FixRun, error) {
	documents := map[string][]string{}
	entries := map[string]FixEntry{}
	for _, path := range fixDocuments(root) {
		document := relativeDocument(root, path)
		list, err := readEntries(root, document)
		if err != nil {
			continue
		}
		for _, e := range list {
			documents[e.Key] = append(documents[e.Key], document)
			entries[e.Key] = e
		}
	}
	var runs []FixRun
	named := map[string]bool{}
	for _, key := range keys {
		if named[key] {
			continue
		}
		named[key] = true
		switch found := documents[key]; len(found) {
		case 0:
			return nil, &FieldError{"target", key + " is in no fix document"}
		case 1:
			runs = append(runs, FixRun{Key: key, Document: found[0], Status: entryStatus(entries[key])})
		default:
			return nil, &FieldError{"target", key + " is in " + strings.Join(found, " and ")}
		}
	}
	return runs, nil
}

func entryStatus(e FixEntry) FixStatus {
	if e.Open {
		return FixRunning
	}
	return FixFixed
}

// byPriority sorts the entries P0 first, document order within a priority, entries without priority last.
func byPriority(entries []FixEntry) []FixEntry {
	out := append([]FixEntry(nil), entries...)
	rank := func(e FixEntry) int {
		if e.Priority < 0 {
			return 1 << 30
		}
		return e.Priority
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

// syncFixes lists the entries of a fix target on a state without any, then re-reads each entry from its document.
func syncFixes(root string, st *State) {
	if !IsFixTarget(st.Target) {
		return
	}
	if len(st.Fixes) == 0 {
		if runs, err := resolveFixTarget(root, st.Target); err == nil {
			st.Fixes = runs
		}
		return
	}
	read := map[string][]FixEntry{}
	for i := range st.Fixes {
		r := &st.Fixes[i]
		entries, ok := read[r.Document]
		if !ok {
			entries, _ = readEntries(root, r.Document)
			read[r.Document] = entries
		}
		e, found := entryOf(entries, r.Key)
		switch {
		case !found:
			r.Status, r.Stop = FixStopped, &Stop{Motive: BrokenPlan, Detail: r.Key + ": entry not found in " + r.Document}
		case !e.Open:
			r.Status, r.Stop = FixFixed, nil
		}
	}
	if strings.HasSuffix(st.Target, fixSuffix) && len(st.Fixes) > 0 {
		addWrittenEntries(st, read[st.Fixes[0].Document])
	}
}

func entryOf(entries []FixEntry, key string) (FixEntry, bool) {
	for _, e := range entries {
		if e.Key == key {
			return e, true
		}
	}
	return FixEntry{}, false
}

// addWrittenEntries adds the open entries of the document absent from the run, then orders the run as the document sorted by priority; lost entries keep the end.
func addWrittenEntries(st *State, entries []FixEntry) {
	document := st.Fixes[0].Document
	known := map[string]bool{}
	for _, r := range st.Fixes {
		known[r.Key] = true
	}
	for _, e := range entries {
		if e.Open && !known[e.Key] {
			st.Fixes = append(st.Fixes, FixRun{Key: e.Key, Document: document, Status: FixRunning})
		}
	}
	place := map[string]int{}
	for i, e := range byPriority(entries) {
		place[e.Key] = i
	}
	at := func(key string) int {
		if p, ok := place[key]; ok {
			return p
		}
		return len(place)
	}
	sort.SliceStable(st.Fixes, func(i, j int) bool { return at(st.Fixes[i].Key) < at(st.Fixes[j].Key) })
}

// stopFix records the stop of one entry on a synced state; a *FieldError leaves the state unchanged.
func stopFix(root string, st *State, key string, stop Stop) error {
	syncFixes(root, st)
	var target *FixRun
	for i := range st.Fixes {
		if st.Fixes[i].Key == key {
			target = &st.Fixes[i]
		}
	}
	switch {
	case target == nil:
		return &FieldError{"stop.fix", "not an entry of the run: " + key}
	case target.Status == FixFixed:
		return &FieldError{"stop.fix", key + " is fixed"}
	case stop.Motive != BrokenPlan && stop.Motive != EscalationBudgetExhausted:
		return &FieldError{"stop.motive", "a fix stop is motive 4 or 7"}
	case strings.TrimSpace(stop.Detail) == "":
		return &FieldError{"stop.detail", "must not be empty"}
	}
	target.Status, target.Stop = FixStopped, &Stop{Motive: stop.Motive, Detail: stop.Detail}
	return nil
}

func validateFixes(s State) error {
	for i, r := range s.Fixes {
		field := func(name string) string { return fmt.Sprintf("fixes[%d].%s", i, name) }
		switch {
		case r.Status != FixRunning && r.Status != FixFixed && r.Status != FixStopped:
			return &FieldError{field("status"), "must be running, fixed or stopped"}
		case strings.TrimSpace(r.Key) == "":
			return &FieldError{field("key"), "must not be empty"}
		case (r.Status == FixStopped) != (r.Stop != nil):
			return &FieldError{field("stop"), "set when stopped, and only then"}
		case r.Stop != nil && (!IsValid(r.Stop.Motive) || strings.TrimSpace(r.Stop.Detail) == ""):
			return &FieldError{field("stop"), "needs a motive from 1 to 7 and a detail"}
		}
	}
	return nil
}
