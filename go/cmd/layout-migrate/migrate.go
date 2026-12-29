package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type project struct {
	root, name string
}

func (p project) abs(rel string) string { return filepath.Join(p.root, filepath.FromSlash(rel)) }

func (p project) exists(rel string) bool {
	_, err := os.Lstat(p.abs(rel))
	return err == nil
}

func (p project) hasSomethingToMove() bool {
	return p.exists(featuresDir) || p.exists(rootUL) || p.exists(rootYAML)
}

func (p project) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", p.root}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func (p project) list(args ...string) ([]string, error) {
	out, err := p.git(args...)
	if err != nil {
		return nil, err
	}
	var items []string
	for _, item := range strings.Split(string(out), "\x00") {
		if item != "" {
			items = append(items, item)
		}
	}
	return items, nil
}

func (p project) refusals() ([]string, error) {
	entries, err := p.list("status", "--porcelain=v1", "-z", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	var causes []string
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		x, y, file := e[0], e[1], e[3:]
		if x == 'R' || x == 'C' {
			i++
		}
		if x != ' ' {
			causes = append(causes, "staged "+file)
		}
		if y != ' ' {
			causes = append(causes, "modified "+file)
		}
	}
	for src, dst := range map[string]string{featuresDir: vanadiumDir + "/" + featuresDir, rootYAML: movedYAML, rootUL: ulDir + "/" + p.name + ".ul.md"} {
		if p.exists(src) && p.exists(dst) {
			causes = append(causes, "destination exists "+dst)
		}
	}
	sort.Strings(causes)
	return causes, nil
}

// files lists the regular files under dir, by slash path from the project root.
func (p project) files(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(p.abs(dir), func(abs string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(p.root, abs)
		files = append(files, filepath.ToSlash(rel))
		return err
	})
	return files, err
}

// move moves src to dst with git mv when src holds a tracked file, with a plain rename otherwise.
func (p project) move(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(p.abs(dst)), 0o755); err != nil {
		return err
	}
	tracked, err := p.list("ls-files", "-z", "--", src)
	if err != nil {
		return err
	}
	if len(tracked) == 0 {
		return os.Rename(p.abs(src), p.abs(dst))
	}
	_, err = p.git("mv", "--", src, dst)
	return err
}

func (p project) migrate() (report, string, error) {
	var r report
	before, err := p.files(vanadiumDir)
	if err != nil {
		return r, "list vanadium", err
	}
	untouchable := map[string]bool{rooftopFile: true}
	for _, f := range before {
		untouchable[f] = true
		if f == domainsPath || (path.Dir(f) == ulDir && strings.HasSuffix(f, ".ul.md")) {
			r.kept = append(r.kept, f)
		}
	}
	var entries []string
	if p.exists(featuresDir) {
		dirEntries, err := os.ReadDir(p.abs(featuresDir))
		if err != nil {
			return r, "read features", err
		}
		for _, e := range dirEntries {
			entries = append(entries, e.Name())
		}
		untracked, err := p.list("ls-files", "--others", "--exclude-standard", "--directory", "-z", "--", featuresDir+"/")
		if err != nil {
			return r, "list untracked", err
		}
		for _, u := range untracked {
			r.untracked = append(r.untracked, vanadiumDir+"/"+u)
		}
	}
	m := newPathMap(p.name, entries, p.exists(featuresDir), p.exists(rootUL), p.exists(rootYAML))

	for _, mv := range []struct {
		moved    bool
		src, dst string
	}{
		{m.featuresMoved, featuresDir, vanadiumDir + "/" + featuresDir},
		{m.ulMoved, rootUL, m.ulPath()},
		{m.yamlMoved, rootYAML, movedYAML},
	} {
		if !mv.moved {
			continue
		}
		if err := p.move(mv.src, mv.dst); err != nil {
			return r, "move " + mv.src, err
		}
		r.moved = append(r.moved, mv.src+" -> "+mv.dst)
	}
	if m.ulMoved && !p.exists(domainsPath) {
		if err := p.writeDomains(); err != nil {
			return r, "write " + domainsPath, err
		}
		r.written = append(r.written, domainsPath)
	}

	files, err := p.rewriteSet(m, untouchable)
	if err != nil {
		return r, "list files", err
	}
	for _, f := range files {
		if err := p.rewrite(f, m, &r); err != nil {
			return r, "rewrite " + f, err
		}
	}
	if err := p.rewriteRooftop(m, &r); err != nil {
		return r, "rewrite " + rooftopFile, err
	}
	r.movedCount = m.moved()
	return r, "", nil
}

func (p project) writeDomains() error {
	if err := os.MkdirAll(filepath.Dir(p.abs(domainsPath)), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf("# Domains\n\n- %s — the whole project — [%s.ul.md](../ubiquitous-language/%s.ul.md)\n", p.name, p.name, p.name)
	return os.WriteFile(p.abs(domainsPath), []byte(content), 0o644)
}

// rewriteSet is the tracked files after the moves and the untracked files moved with features/, minus symlinks, submodules and the untouchable files.
func (p project) rewriteSet(m pathMap, untouchable map[string]bool) ([]string, error) {
	staged, err := p.list("ls-files", "-s", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, s := range staged {
		meta, file, ok := strings.Cut(s, "\t")
		if ok && !strings.HasPrefix(meta, "160000") && !strings.HasPrefix(meta, "120000") {
			files = append(files, file)
		}
	}
	if m.featuresMoved {
		untracked, err := p.list("ls-files", "--others", "--exclude-standard", "-z", "--", vanadiumDir+"/"+featuresDir+"/")
		if err != nil {
			return nil, err
		}
		files = append(files, untracked...)
	}
	sort.Strings(files)
	var set []string
	for i, f := range files {
		if !untouchable[f] && (i == 0 || files[i-1] != f) {
			set = append(set, f)
		}
	}
	return set, nil
}

func (p project) rewrite(file string, m pathMap, r *report) error {
	info, err := os.Lstat(p.abs(file))
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	content, err := os.ReadFile(p.abs(file))
	if err != nil {
		return err
	}
	if isBinary(content) {
		return nil
	}
	res := rewriteFile(m.oldPath(file), file, content, m)
	for _, l := range res.left {
		r.left = append(r.left, leftItem{file, l.line, fmt.Sprintf("%s:%d %s", file, l.line, l.old)})
	}
	if len(res.rewrites) == 0 {
		return nil
	}
	if isMarkdown(file) || isYAML(file) {
		r.rewritten = append(r.rewritten, fmt.Sprintf("%s %d", file, len(res.rewrites)))
	} else {
		for _, w := range res.rewrites {
			r.code = append(r.code, fmt.Sprintf("%s:%d %s -> %s", file, w.line, w.old, w.new))
		}
	}
	r.filesRewritten++
	return os.WriteFile(p.abs(file), res.content, info.Mode().Perm())
}

func (p project) rewriteRooftop(m pathMap, r *report) error {
	info, err := os.Lstat(p.abs(rooftopFile))
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	content, err := os.ReadFile(p.abs(rooftopFile))
	if err != nil {
		return err
	}
	res := rewriteRooftop(content, m)
	for _, l := range res.left {
		r.left = append(r.left, leftItem{rooftopFile, 0, fmt.Sprintf("%s %s: %s", rooftopFile, l.key, l.old)})
	}
	if len(res.changes) == 0 {
		return nil
	}
	for _, c := range res.changes {
		r.rooftop = append(r.rooftop, fmt.Sprintf("%s: %s -> %s", c.key, c.old, c.new))
	}
	r.filesRewritten++
	return os.WriteFile(p.abs(rooftopFile), res.content, info.Mode().Perm())
}
