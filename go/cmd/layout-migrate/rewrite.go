package main

import (
	"bytes"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// finding is one rewrite, or one look-alike left, on a line of a file.
type finding struct {
	line     int
	old, new string
}

type fileResult struct {
	content        []byte
	rewrites, left []finding
}

type edit struct {
	start, end int
	repl       string
}

// binaryProbe is the size git reads to tell a binary file by a NUL byte.
const binaryProbe = 8000

func isBinary(content []byte) bool {
	return bytes.IndexByte(content[:min(len(content), binaryProbe)], 0) >= 0
}

func isPathByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("_.~/-", c) >= 0
}

func isDelimiter(c byte) bool {
	return strings.IndexByte(" \t\r\n'\"`)]><,;*", c) >= 0
}

func isMarkdown(p string) bool { return strings.ToLower(path.Ext(p)) == ".md" }

func isYAML(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return ext == ".yaml" || ext == ".yml"
}

// rewriteFile rewrites the root-anchored tokens of a file, and the relative link destinations of a Markdown file.
func rewriteFile(oldRel, newRel string, content []byte, m pathMap) fileResult {
	md := isMarkdown(newRel)
	code := !md && !isYAML(newRel)
	var res fileResult
	var out bytes.Buffer
	for i, line := range bytes.SplitAfter(content, []byte("\n")) {
		var edits []edit
		var skip [][2]int
		if md {
			for _, span := range linkDestinations(line) {
				skip = append(skip, span)
				dest := string(line[span[0]:span[1]])
				if nd, ok := relink(dest, oldRel, newRel, m); ok {
					edits = append(edits, edit{span[0], span[1], nd})
					res.rewrites = append(res.rewrites, finding{line: i + 1, old: dest, new: nd})
				}
			}
		}
		tokenEdits, rewrites, left := scanTokens(line, skip, m, i+1)
		edits = append(edits, tokenEdits...)
		res.rewrites = append(res.rewrites, rewrites...)
		res.left = append(res.left, left...)
		if code && m.featuresMoved {
			res.left = append(res.left, quotedLiterals(line, i+1)...)
		}
		out.Write(apply(line, edits))
	}
	sort.SliceStable(res.rewrites, func(a, b int) bool { return res.rewrites[a].line < res.rewrites[b].line })
	res.content = out.Bytes()
	return res
}

func apply(line []byte, edits []edit) []byte {
	if len(edits) == 0 {
		return line
	}
	sort.Slice(edits, func(a, b int) bool { return edits[a].start < edits[b].start })
	var b bytes.Buffer
	at := 0
	for _, e := range edits {
		b.Write(line[at:e.start])
		b.WriteString(e.repl)
		at = e.end
	}
	b.Write(line[at:])
	return b.Bytes()
}

func inside(i int, spans [][2]int) bool {
	for _, s := range spans {
		if i >= s[0] && i < s[1] {
			return true
		}
	}
	return false
}

// pathEnd is the end of the path-like word starting at k, for the report.
func pathEnd(line []byte, k int) int {
	for k < len(line) && (!isDelimiter(line[k]) || line[k] == '*') {
		k++
	}
	for k > 0 && strings.IndexByte(".:", line[k-1]) >= 0 {
		k--
	}
	return k
}

func firstSegment(line []byte, k int) string {
	e := k
	for e < len(line) && line[e] != '/' && !isDelimiter(line[e]) {
		e++
	}
	return string(line[k:e])
}

func fileTokenAt(line []byte, j int, token string) bool {
	if !bytes.HasPrefix(line[j:], []byte(token)) {
		return false
	}
	end := j + len(token)
	return end == len(line) || !isPathByte(line[end]) || line[end] == '.'
}

func scanTokens(line []byte, skip [][2]int, m pathMap, lineNo int) (edits []edit, rewrites, left []finding) {
	for i := 0; i < len(line); i++ {
		if inside(i, skip) || (i > 0 && isPathByte(line[i-1])) {
			continue
		}
		j := i
		if bytes.HasPrefix(line[i:], []byte("./")) {
			j = i + 2
		}
		var repl string
		var end int
		switch {
		case m.featuresMoved && bytes.HasPrefix(line[j:], []byte(featuresDir+"/")):
			end = j + len(featuresDir) + 1
			seg := firstSegment(line, end)
			if seg != "" && !m.entries[seg] {
				left = append(left, finding{line: lineNo, old: string(line[i:pathEnd(line, end)])})
				continue
			}
			repl = vanadiumDir + "/" + featuresDir + "/"
		case m.ulMoved && fileTokenAt(line, j, rootUL):
			end, repl = j+len(rootUL), m.ulPath()
		case m.yamlMoved && fileTokenAt(line, j, rootYAML):
			end, repl = j+len(rootYAML), movedYAML
		default:
			continue
		}
		word := string(line[i:pathEnd(line, end)])
		edits = append(edits, edit{j, end, repl})
		rewrites = append(rewrites, finding{line: lineNo, old: word, new: string(line[i:j]) + repl + string(line[end:pathEnd(line, end)])})
		i = end - 1
	}
	return edits, rewrites, left
}

func quotedLiterals(line []byte, lineNo int) []finding {
	var left []finding
	for i := 0; i < len(line); i++ {
		for _, lit := range []string{`"features"`, `'features'`} {
			if bytes.HasPrefix(line[i:], []byte(lit)) {
				left = append(left, finding{line: lineNo, old: lit})
			}
		}
	}
	return left
}

var referenceDefinition = regexp.MustCompile(`^ {0,3}\[[^\]]+\]:[ \t]*`)

// linkDestinations are the byte spans of the inline link, image and reference definition destinations of a Markdown line.
func linkDestinations(line []byte) [][2]int {
	var spans [][2]int
	if loc := referenceDefinition.FindIndex(line); loc != nil {
		if s, ok := destination(line, loc[1]); ok {
			spans = append(spans, s)
		}
	}
	for at := 0; ; {
		k := bytes.Index(line[at:], []byte("]("))
		if k < 0 {
			return spans
		}
		start := at + k + 2
		if s, ok := destination(line, start); ok {
			spans = append(spans, s)
			at = s[1]
		} else {
			at = start
		}
	}
}

func destination(line []byte, k int) ([2]int, bool) {
	if k < len(line) && line[k] == '<' {
		end := bytes.IndexByte(line[k+1:], '>')
		if end < 0 {
			return [2]int{}, false
		}
		return [2]int{k + 1, k + 1 + end}, true
	}
	depth, e := 0, k
	for ; e < len(line); e++ {
		c := line[e]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			break
		}
		if c == '(' {
			depth++
		}
		if c == ')' {
			if depth == 0 {
				break
			}
			depth--
		}
	}
	return [2]int{k, e}, e > k
}

var urlScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// relink recomputes a relative destination from the new folder of its file, when the file moved or its target did.
func relink(dest, oldRel, newRel string, m pathMap) (string, bool) {
	if dest == "" || dest[0] == '#' || dest[0] == '/' || urlScheme.MatchString(dest) {
		return "", false
	}
	p, suffix := dest, ""
	if k := strings.IndexAny(dest, "?#"); k >= 0 {
		p, suffix = dest[:k], dest[k:]
	}
	if p == "" {
		return "", false
	}
	resolved := path.Join(path.Dir(oldRel), p)
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		return "", false
	}
	target, mapped := m.mapPath(resolved)
	if !mapped && oldRel == newRel {
		return "", false
	}
	rel, err := filepath.Rel(filepath.FromSlash(path.Dir(newRel)), filepath.FromSlash(target))
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if strings.HasSuffix(p, "/") && rel != "." {
		rel += "/"
	}
	if strings.HasPrefix(p, "./") && !strings.HasPrefix(rel, "../") {
		rel = "./" + rel
	}
	if rel+suffix == dest {
		return "", false
	}
	return rel + suffix, true
}
