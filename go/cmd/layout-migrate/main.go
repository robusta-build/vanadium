// Command layout-migrate moves one project into the vanadium/ layout and rewrites the paths the moves broke; it commits nothing.
//
// Design: features/vanadium-folder/layout-migrate/layout-migrate.design.md
// Requirements: R-LAYOUT_MIGRATE-01, R-LAYOUT_MIGRATE-02, R-LAYOUT_MIGRATE-03, R-LAYOUT_MIGRATE-04, R-LAYOUT_MIGRATE-21, R-LAYOUT_MIGRATE-22, R-LAYOUT_MIGRATE-23, R-LAYOUT_MIGRATE-24, R-LAYOUT_MIGRATE-25, R-LAYOUT_MIGRATE-41, R-LAYOUT_MIGRATE-42, R-LAYOUT_MIGRATE-43, R-LAYOUT_MIGRATE-44, R-LAYOUT_MIGRATE-45, R-LAYOUT_MIGRATE-46, R-LAYOUT_MIGRATE-47, R-LAYOUT_MIGRATE-48, R-LAYOUT_MIGRATE-61, R-LAYOUT_MIGRATE-62, R-LAYOUT_MIGRATE-81, R-LAYOUT_MIGRATE-82, R-LAYOUT_MIGRATE-83, R-LAYOUT_MIGRATE-101, R-LAYOUT_MIGRATE-102, R-LAYOUT_MIGRATE-103
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const usage = "usage: go run ./cmd/layout-migrate <project dir> <project name>"

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

const alreadyMigrated = "already migrated: nothing to move nor rewrite"

// run is the whole command: arguments, checks, moves, rewrites and report; it returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		return usageError(stderr, "two arguments expected")
	}
	if !validName.MatchString(args[1]) {
		return usageError(stderr, "invalid project name "+args[1])
	}
	root, ok := topLevel(args[0])
	if !ok {
		return usageError(stderr, args[0]+" is not the top level of a git working tree")
	}
	p := project{root: root, name: args[1]}
	if !p.hasSomethingToMove() {
		fmt.Fprintln(stdout, alreadyMigrated)
		return 0
	}
	causes, err := p.refusals()
	if err != nil {
		return failure(stderr, "check", err)
	}
	if len(causes) > 0 {
		for _, c := range causes {
			fmt.Fprintln(stderr, "layout-migrate: refused: "+c)
		}
		return 1
	}
	r, step, err := p.migrate()
	if err != nil {
		return failure(stderr, step, err)
	}
	io.WriteString(stdout, r.String())
	return 0
}

func usageError(stderr io.Writer, why string) int {
	fmt.Fprintf(stderr, "layout-migrate: %s\n%s\n", why, usage)
	return 2
}

func failure(stderr io.Writer, step string, err error) int {
	fmt.Fprintf(stderr, "layout-migrate: %s: %v\n", step, err)
	return 3
}

func topLevel(dir string) (string, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", false
	}
	out, err := exec.Command("git", "-C", real, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", false
	}
	top, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	return real, err == nil && top == real
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
