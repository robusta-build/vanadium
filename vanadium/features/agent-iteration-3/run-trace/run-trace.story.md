---
feature: run-trace
epic: agent-iteration-3
infix: RUNTRACE
status: SUBMITTED
statusDate: '2026-12-24'
commit: 'b085acb'
dependsOn: audit-journal
resolved: '2026-12-23'
---

# Story : la trace d'un run de `boss`, lisible sans relire les transcripts

## Story

En tant que Nicolas, je veux que le journal d'audit trace chaque sous-agent d'un run, les décisions des hooks et les sous-agents encore en cours, sous un identifiant de run commun, afin de débugger un run de `boss atw` sans relire 178 transcripts.

## Contexte & objectif

Le run `boss atw peluche` a lancé 178 sous-agents et bloqué deux stories sur des refus de hooks, lisibles seulement dans les transcripts. Le journal de `audit-journal` reçoit cinq `kind` de plus (agent, decision, running, shell, test), et `rbc run start` donne à chaque run de `boss` un identifiant repris par le journal et les rapports `.harness-reports/`, sans jamais garder prompt, texte de commande ni description de tâche (l'empreinte SHA-256 n'est pas le texte de la commande, AC-AUDITJOURNAL-5). Rouverte le 2026-12-23 par FIX-HARNESSMECH-6 et FIX-HARNESSMECH-7 : un run fini ferme sa clé, le `boss` d'une autre cible ferme un run resté ouvert mais fini, et l'état d'un run qui travaille n'est jamais remplacé par celui d'une autre cible.

## Livré

### Requirements

- R-RUNTRACE-01: With the audit on, each `SubagentStart` appends one `agent` line, verb `start`, with agent type, `agentId`, `parent`, `origin`, `toolUseId` and `launcher`, the type of the launcher; a resumed agent adds one more start line with the same `agentId`.
- R-RUNTRACE-02: `parent` is the launcher's `agentId` recorded at its `PreToolUse` on `Agent`, `""` for the main session, absent when no pending launch matches.
- R-RUNTRACE-03: Each `SubagentStop` that no guard blocks appends one `agent` line, verb `end`, with `status` and `seconds`; a blocked one appends its `decision` line only.
- R-RUNTRACE-04: No line states that an agent is running; a start without a later end is read as unknown end, and only the session's own live file feeds `active`.
- R-RUNTRACE-21: Each verdict that blocks or denies, each stub written for a missing report and each run stop on the relaunch budget appends one `decision` line with `event`, `guard`, `reason`, `blocked`, `agentId` and agent type.
- R-RUNTRACE-22: A report refused at the hand-back has reason `report-refused`, one refused at `SubagentStop` has `report-late`, and both carry the `agentId` of the reporting agent, even after its end.
- R-RUNTRACE-23: `Stop`, `SubagentStop` and `PreToolUse` on `SubagentHandback` each append one `running` line with `active` from the live file and `tasks` from `background_tasks`: `id`, `type`, `status`, `agentType`, nothing else; `[]` when the payload has none.
- R-RUNTRACE-41: `PreToolUse` on `Bash` or `PowerShell` records the start of the call by `toolUseId`, no line; `PostToolUse` and `PostToolUseFailure` append one line, verb `done` or `background`, with `category`, `sha256`, `seconds`, `exit` and, for a background call, `taskId`.
- R-RUNTRACE-42: The category comes from a fixed table over the simple commands of the shell reader of `internal/hook`: `tests` if one is a test command (`go test`, `npm test`, `npx vitest|jest`, `pytest`, `mvn test|verify`, `gradle test`, `cargo test`), else `build`, else `git` (`git`, `gh`, `glab`), else `other`.
- R-RUNTRACE-43: A background shell still listed running in `background_tasks` after its owner's end appends one `shell` line, verb `left`, once per task; without `background_tasks` nothing is inferred.
- R-RUNTRACE-44: A call of category `tests` writes kind `test` instead of `shell`, with `active`, the count of active agents of the session.
- R-RUNTRACE-45: Every line of the five kinds carries `load`, absent on Windows or when the read fails; the line is written either way.
- R-RUNTRACE-61: `rbc run start <target>` prints `resumed <id>` when the run key of the worktree has the same target, and writes a new key and prints `created <id>` when there is none. When the key has another target, it closes that run if it reads over (R-RUNTRACE-66), else exits 5 without writing, unless `--reset`, which closes it whatever its state. Without a state file it writes a run-only file.
- R-RUNTRACE-62: `harness write` never writes the run key. When the key names another target, it exits 5 and writes nothing, state file, rollback tag and git exclusion unchanged, unless `--reset`; it keeps the key as found in every outcome it writes. A run-only file reads as no state for `harness write`, `harness read` and the guards. `harness finish` removes the run key and deletes a run-only file.
- R-RUNTRACE-63: Every line `rbc hook` and `rbc hook --audit` append, audit-journal kinds included, carries `run`, the id of the run key of the worktree of `cwd`, else `null`; this replaces the `run` rule of R-AUDITJOURNAL-48, which set `run` to the `agent_id` of `rbc:boss`.
- R-RUNTRACE-64: `ReportStore.Begin` records the run with the start of a report run; `Complete` and `Missing` write it as `measured.run`, `""` without run key.
- R-RUNTRACE-65: `agents/boss.md` runs `rbc run start <target>` once per run in every mode, alone in its shell call, after `harness check clean`, and runs `harness write` only once it has read that exit; `--reset` on both when the user wrote it. A `closed <id> <target>` line of `run start` is named in the `boss` report, run id and target, and the run goes on. Exit 5 of either stops the run with nothing written to the state, `harness stop` included; another failure of `run start` is one report line and never stops it. `harness finish` closes a run whose every story is submitted, a run that ends with no story left to pick while every story not submitted waits, directly or through a story of the run, on a `dependsOn` outside the run, and in rloq every run.
- R-RUNTRACE-66: The open run of another target reads over when the state file holds a state of the key's target whose `RunOver` is true: a valid run stop, or at least one story and none `running`. A run-only file, an unreadable state or a state of another target than the key's is not over. Closing replaces the key with the new run's, leaves the rest of the file as found and prints `closed <id> <target>` of the replaced key before `created <new id>`, `--reset` included. No live session is read.
- R-RUNTRACE-81: No line and no live file holds a prompt, a commit message, a command text, a task description, a tool input or response, an error text or an agent message.
- R-RUNTRACE-82: A trace failure or panic changes neither the exit code nor the stdout of `rbc hook`, and writes nothing on stderr.
- R-RUNTRACE-83: With the audit off, no line, no live file, no load read and no state read beyond the guards'.
- R-RUNTRACE-84: `hooks/hooks.json` adds `Agent|SendMessage` to the synchronous `PreToolUse` matcher of `rbc hook`, and registers `rbc hook --audit` async, timeout 10, on `PostToolUseFailure` with matcher `Bash|PowerShell`; the `PostToolUse` entry of audit-journal already covers `Bash|PowerShell`.

### Acceptance Criteria

- AC-RUNTRACE-1 : Given l'audit activé et un run de sous-agents, When un sous-agent démarre puis se termine, Then le journal porte pour lui un début et une fin avec statut, durée, `agentId`, agent parent et appel d'origine.
- AC-RUNTRACE-2 : Given l'audit activé, When un hook bloque ou refuse (fin de tour, rapport, statut), Then une ligne donne l'événement, le nom du garde, la raison et l'`agentId` concerné, et un rapport refusé ou tardif s'y distingue par son code de raison.
- AC-RUNTRACE-3 : Given l'audit activé, When un rapport est exigé ou qu'un tour se termine, Then la ligne liste les sous-agents encore en cours, avec id, type et statut, et pour les tâches de fond leur type d'agent, sans commande ni description.
- AC-RUNTRACE-4 : Given l'audit activé, When une commande shell expire (143), passe en arrière-plan ou laisse un processus après la fin de son agent, Then une ligne le note (un processus laissé est un shell d'arrière-plan non terminé à la fin de son agent), avec sa catégorie, le SHA-256 de la commande, sa durée et son code de sortie, sans jamais le texte de la commande.
- AC-RUNTRACE-5 : Given l'audit activé, When une suite de tests tourne, Then le journal donne sa catégorie `tests`, sa durée, le nombre d'agents actifs et, sur Mac et Linux, la charge machine; sur Windows, la charge est absente.
- AC-RUNTRACE-6 : Given un run de `boss`, When le harness, dont `rbc run start` crée l'identifiant de run au démarrage de `boss`, écrit `.harness-state.json`, les rapports de ses agents et le journal, Then tous portent le même identifiant de run, et une ligne du journal se rapproche de son rapport par cet identifiant et l'`agentId` ; un run qui finit faute de story à prendre, le reste attendant une dépendance hors du run, ferme son identifiant, et le `boss` suivant d'une autre cible démarre sans reset ; le `boss` d'une autre cible ferme un run resté ouvert dont l'état se lit fini (arrêt de run valide, ou des stories et aucune en cours), puis ouvre le sien sans reset, et son rapport nomme le run fermé et sa cible ; un run ouvert d'une autre cible qui n'a encore aucune story (run rloq compris) ou qui a une story en cours sans arrêt de run arrête `boss` avant qu'il écrive l'état, celui du run ouvert intact, sauf `--reset`.
- AC-RUNTRACE-7 : Given les cas limites, When ils sont rejoués, Then audit inactif: aucune ligne ni fichier de plus ; agent repris: une ligne de début par reprise, même `agentId`; agent sans parent (lancé par la session principale): parent vide; charge de hook sans `background_tasks`: liste vide, aucun échec; échec d'écriture: la décision du hook et la session restent intactes; aucune ligne ne contient prompt, message de commit, texte de commande ni description de tâche; hors `boss`: identifiant de run vide ; session tuée: un début sans fin se lit "fin inconnue", jamais "en cours" ; deux `boss` simultanés dans un projet: chacun garde son identifiant, aucun n'écrase l'autre ; `boss` repris le lendemain: il garde l'identifiant du run repris, un nouveau `boss` en reçoit un nouveau ; sous-agent lancé par un sous-agent: son parent est le sous-agent lanceur ; rapport tardif refusé après la fin de son agent: la ligne porte l'`agentId` de cet agent ; test lancé par un agent repris: la durée couvre le test seul ; commande identique lancée deux fois: même SHA-256 ; charge illisible: champ absent, ligne écrite ; champ inconnu dans `background_tasks`: seuls les quatre champs gardés apparaissent.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  boss = external 'rbc:boss'
  go = module 'go (rbc)' {
    #modified
    description 'run-trace'
  }
  claudeCode -> go 'CLI'
  boss -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook`, et `rbc:boss`, qui lance `rbc run start` seul à son démarrage et lit sa sortie avant `harness write`, nomme dans son rapport le run d'une autre cible que `rbc run start` a fermé, puis ferme le run à sa fin, faute de story à prendre comprise.

```
rbc hook   +kinds in rbc-audit/<AAAA-MM>.jsonl: agent (start|end), decision, running, shell, test
           run and agentId filled; same activation key and journal as audit-journal
rbc run start <target> [--reset]   new: creates or resumes the run id, writes it into .harness-state.json,
           prints `created <id>` or `resumed <id>`; closes the open run of another target whose state
           reads over (valid run stop, or stories and none running), printing its id and target first;
           exit 5, nothing written, when that run has no story yet or a running story and no run stop,
           unless --reset
rbc harness write --preset <preset> --target <target> [--reset]   modified: exit 5, nothing written,
           when the run key names another target, unless --reset
```

Package `internal/trace` (new) construit les lignes; `.harness-state.json` reçoit la clé `run` et les rapports `measured.run`.

## Decisions

- 2026-12-12 — la règle `run` de R-RUNTRACE-63 remplace celle de R-AUDITJOURNAL-48 (`run` = `agent_id` de `rbc:boss`); les documents de `audit-journal` ne sont pas modifiés. Why: l'identifiant de run est créé par `rbc run start`, commun à tout le run.
- 2026-12-12 — les clés de charge de `taskIDOf`, `tasksOf` et `exitOf` sont devinées; code gardé, sonde en session réelle due (design, "Probe first"). Why: OQ-RUNTRACE-1, lgtm (boss atw), D45; une clé fausse retire son champ et ne fait jamais échouer un hook; AC-RUNTRACE-4 en dépend.
- 2026-12-12 — design aligné sur le code (D46). Why: le code a précisé les noms de champs et de codes.
- 2026-12-23 — reopened: un run de `boss` fini faute de story à prendre ferme sa clé de run, et l'état d'un run ouvert n'est jamais remplacé par celui d'une autre cible ; R-RUNTRACE-62 et R-RUNTRACE-65 changent, AC-RUNTRACE-6 s'étend, le design repasse par designman. Why: cycle de fix de FIX-HARNESSMECH-6 et FIX-HARNESSMECH-7 validé par Nicolas le 2026-12-23.
- 2026-12-23 — un run de `boss` qui finit sans story à prendre, le reste attendant une dépendance hors du run, ferme sa clé de run (`harness finish` ou un équivalent qui la retire) ; la cible suivante démarre sans reset. Why: FIX-HARNESSMECH-6 ; la clé du run 20261222T081846Z-d6a5 (improve-resolve) est restée ouverte, et `rbc run start agent-cost` est sorti en code 5 le 2026-12-23.
- 2026-12-23 — `harness write` sort en code 5 sans rien écrire quand la clé de run nomme une autre cible, sauf `--reset` ; `boss` lance `rbc run start` seul et lit sa sortie avant `harness write`. Why: FIX-HARNESSMECH-7 ; lancé dans la même ligne que le `run start` refusé, `harness write` a remplacé l'état d'improve-resolve sous sa clé.
- 2026-12-23 — `rbc run start` d'une autre cible ferme un run ouvert dont l'état se lit fini (`RunOver` : arrêt de run valide, ou des stories et aucune `running`), puis ouvre le sien, et le rapport de `boss` nomme le run fermé et sa cible ; un fichier run-only (rloq) ou un run avec une story `running` sans arrêt de run garde le refus et `--reset` ; aucun critère de session vivante. Why: OQ-RUNTRACE-4, lgtm (boss atw), D47 ; `boss` bloquait le worktree derrière un run arrêté jusqu'à un reset tapé à la main, le CLI ne lit aucune session vivante, et un run qui travaille garde une story `running`, ce qui tient AC-RUNTRACE-7 ; les compteurs et l'arrêt du run fermé sont perdus, comme avec `--reset`.

## Documentation updates

- changed les nouveaux `kind`, `run` et `agentId` dans la section de l'audit de `README.md`
- changed la liste des événements et ce qu'ils journalisent in `hooks/README.md`
- changed l'identifiant de run in `go/internal/harness/README.md` (`.harness-state.json`, rapports, `rbc run start`)
- changed la section Hooks de `docs/boss.md` (liste des événements d'audit)
- created le terme `run-trace` in `skills/compound-routine/references/ubiquitous-language.md`
- change la liste des sous-commandes (`rbc run start`) in `go/go.archi.md` — why: nouvelle sous-commande du CLI
- change `go/cmd/rbc/rbc.archi.md` (`rbc run`) et `go/internal/hook/hook.archi.md` (`hook.Deps.Trace`) — why: dépendances nouvelles
- create `go/internal/trace/trace.archi.md` — why: nouveau package `internal/trace`
- changed `harness write` (code 5 sur la clé de run d'une autre cible, sauf `--reset`) et `harness finish` in `go/internal/harness/README.md`
- changed `rbc run start` in `go/internal/harness/README.md` (ferme le run fini d'une autre cible, ligne `closed`, code 5 au run qui travaille encore ou n'a aucune story)

## Dependencies

- Dep 1: `audit-journal` — fournit le journal, sa clé d'activation, la règle de vie privée et les champs `run` et `agentId` — lifted
