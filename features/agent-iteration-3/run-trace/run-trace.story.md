---
feature: run-trace
epic: agent-iteration-3
infix: RUNTRACE
status: ACTIVE
dependsOn: audit-journal
resolved: '2026-12-23'
---

# Story : la trace d'un run de `boss`, lisible sans relire les transcripts

## Story

En tant que Nicolas, je veux que le journal d'audit trace chaque sous-agent d'un run, les décisions des hooks et les sous-agents encore en cours, sous un identifiant de run commun, afin de débugger un run de `boss atw` sans relire 178 transcripts.

## Contexte & objectif

Le run `boss atw peluche` a lancé 178 sous-agents et bloqué deux stories sur des refus de hooks, lisibles seulement dans les transcripts. Le journal de `audit-journal` reçoit cinq `kind` de plus (agent, decision, running, shell, test), et `rbc run start` donne à chaque run de `boss` un identifiant repris par le journal et les rapports `.harness-reports/`. La trace ne garde jamais prompt, texte de commande ni description de tâche; AC-AUDITJOURNAL-5 reste telle quelle: l'empreinte SHA-256 n'est pas le texte de la commande.

Rouverte le 2026-12-23 par FIX-HARNESSMECH-6 et FIX-HARNESSMECH-7 (`features/harness-mechanics/harness-mechanics.fix.md`). Le run d'improve-resolve a fini faute de story à prendre, sa seule story attendant une dépendance hors du run, sans retirer sa clé de run : le lendemain, `rbc run start agent-cost` est sorti en code 5, et `harness write`, lancé dans la même ligne, a remplacé l'état d'improve-resolve sous sa clé. Un run fini faute de story à prendre ferme sa clé ; un run resté ouvert mais fini (arrêté, ou aucune story en cours) est fermé par le `boss` d'une autre cible, et l'état d'un run qui travaille encore n'est jamais remplacé par celui d'une autre cible.

## Acceptance Criteria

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
- change `harness write` et `harness finish` in `go/internal/harness/README.md` — why: `write` sort en code 5 quand la clé de run nomme une autre cible, sauf `--reset`, au lieu de garder la clé dans tout cas ; un run fini faute de story à prendre ferme aussi sa clé
- change `rbc run start` in `go/internal/harness/README.md` — why: il ferme le run fini d'une autre cible et l'affiche ; le code 5 ne reste qu'au run qui travaille encore ou n'a aucune story

## Dependencies

- Dep 1: `audit-journal` — fournit le journal, sa clé d'activation, la règle de vie privée et les champs `run` et `agentId` — lifted
