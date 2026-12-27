package main

import (
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/robusta-build/vanadium/go/internal/audit"
	"github.com/robusta-build/vanadium/go/internal/cli"
	"github.com/robusta-build/vanadium/go/internal/config"
	"github.com/robusta-build/vanadium/go/internal/harness"
	"github.com/robusta-build/vanadium/go/internal/hook"
	"github.com/robusta-build/vanadium/go/internal/version"
)

type hookCommand struct{}

func loadConfig(cwd string) (config.Config, error) { return config.Load(config.Root(cwd)) }

func formerConfig(cwd string) (string, bool) { return config.Former(config.Root(cwd)) }

func (hookCommand) Name() string { return "hook" }

// Run is the hook command; with `--audit` it journals the event (RunAudit) and nothing else; else SessionStart, the ATW guards, the run report guards, the push guard and the refusal journal; arguments after `hook` are ignored.
func (hookCommand) Run(args []string, stdio cli.Stdio) int {
	if slices.Contains(args, "--audit") {
		deps := hook.Deps{Env: os.LookupEnv, Now: time.Now, Open: harness.Open, Audit: audit.Open, AuditConfig: config.Load, Version: version.Current()}
		deps.Trace = hook.NewTracer(deps)
		return hook.RunAudit(stdio, deps)
	}
	deps := hook.Deps{Env: os.LookupEnv, Executable: os.Executable, Draw: rand.Float64, Open: harness.Open, Reports: harness.OpenReports,
		Journal: harness.OpenJournal, Now: time.Now, Config: loadConfig, Former: formerConfig, Audit: audit.Open, AuditConfig: config.Load, Version: version.Current()}
	deps.Trace = hook.NewTracer(deps)
	return hook.Run(stdio, deps)
}
