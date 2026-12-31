---
epic: agent-cost
infix: AGENT_COST
version: MVP
module: plugin
---
# Epic : Coût des agents par story soumise

## Feature Statement

En tant que Nicolas, je veux que les agents Vanadium travaillent en séquence dans leur propre contexte, sur un modèle et un effort à la mesure de leur rôle, afin de baisser de 30 % le coût par story soumise sans perdre en qualité.

## Context

Énoncé validé par Nicolas le 2026-12-17.

Mesures du 2026-12-17, du 17/11 au 17/12, tous projets :

- agents Vanadium ≈ 3 000 $ en équivalent prix API, sessions principales ≈ 1 100 $ (messages dédoublonnés par id) ;
- l'écriture de cache fait 33 à 63 % du coût d'un agent ;
- pour boss, 81 % des écritures de cache sont des réécritures complètes, la moitié après une attente de plus de 5 minutes.

Chaque agent lancé repaie 25 à 43k tokens de départ et relit l'epic, la routine et les skills ; le parallélisme ne fait pas gagner de temps qui compte. Trois leviers : moins de départs (linear-epicman, portée par l'epic agent-iteration-4), un modèle et un effort par rôle (agent-levels), un cache qui survit aux attentes de boss (cache-ttl). cost-baseline mesure avant et après.

Constat de Nicolas du 2026-12-29 : dans les statistiques d'usage, la skill `vanadium:relevant-oq` pèse 14 %, un usage qui paraît abusif.

## Boundaries

Les noms de commandes, de fichiers et de types sont des esquisses, fixés par designman.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  nicolas = external 'Nicolas (terminal)'
  claude = external 'Claude Code'
  vanadium = app {
    #modified
    description 'agent-levels, cache-ttl'
  }
  go = module 'go (vanadium)' {
    #modified
    description 'cost-baseline, agent-levels, start-reminders'
  }
  nicolas -> go 'CLI'
  claude -> go 'CLI'
  vanadium -> go 'CLI'
}
```

- CLI API of module `go` (`vanadium`) — modified

Client code : Nicolas au terminal, la session principale, les agents de l'app `vanadium` ; Claude Code au démarrage de session (`vanadium hook`).

```
vanadium cost --from <YYYY-MM-DD> --to <YYYY-MM-DD>   exit 0, stdout: cost per submitted story and quality guard over the period, fixman passes per submitted story first (cost-baseline)
    reads the Claude Code transcripts and the status of the stories
vanadium config show | init                           an agent without a line in vanadium.yaml shows its frontmatter level, no longer `session` (agent-levels)
vanadium hook                                    stdin: SessionStart event, exit 0; systemMessage gains the vanadium.yaml reminder, the Vanadium invitation (no vanadium/features/ at the git root) and the KPI week reminder, interactive start only (start-reminders)
```

cost-baseline ajoute un package au module `go` ; agent-levels touche `go/internal/config` (table `agents` des niveaux proposés, source `session`) ; start-reminders touche `go/internal/hook`.

- library API of package `agents` in app `vanadium` — modified

Client code : Claude Code, qui lit le frontmatter d'un agent au lancement ; boss et epicman, qui lancent les agents.

```
agents/<agent>.md frontmatter   model: opus | sonnet | haiku, effort: low | medium | high   (agent-levels; today model: inherit, no effort)
boss, tddman                    1-hour cache, kept only if the probe confirms it (cache-ttl)
```

- library API of package `routine` in app `vanadium` — modified

Client code : la session principale et les agents qui en lancent d'autres.

```
SKILL.md, launch rule                an agent absent from the vanadium.yaml table runs on its frontmatter model and effort (agent-levels)
references/ubiquitous-language.md    `vanadium.yaml` entry rewritten the same way (agent-levels)
```

## Fait

## À faire

- [cost-baseline](cost-baseline/cost-baseline.story.md) — commande `vanadium` qui calcule le coût par story soumise sur une période, depuis les transcripts et le statut des stories — ready
- [start-reminders](start-reminders/start-reminders.story.md) — rappels au démarrage de session : `vanadium.yaml` absent, KPI de la semaine, invitation d'un dépôt à devenir projet Vanadium — ready
- agent-levels — modèle et effort par défaut dans le frontmatter de chaque agent ; `vanadium.yaml` ne porte plus que les surcharges par projet — not-ready
  - Niveaux : boss et designman Opus medium ; reviewbot Opus high ; tddman et codebot Sonnet high ; storyman, epicman, bsman et fixman Sonnet medium ; docman et donebot Haiku medium ; checkbot, bulkman et wkbot Haiku low.
  - La règle « un agent absent de la table prend le modèle de la session » est réécrite : `skills/routine/SKILL.md`, entrée `vanadium.yaml` de `ubiquitous-language.md`, table `agents` de `go/internal/config`.
- cache-ttl — cache d'une heure pour boss puis tddman, pour ne plus le réécrire pendant les attentes de sous-agents — not-ready
  - D'abord une sonde sur un run ; retenu seulement si la mesure le confirme.
- relevant-oq-loads — réduire les chargements de `vanadium:relevant-oq`, qui pèse 14 % des statistiques d'usage — not-ready
  - D'abord mesurer qui la charge et combien de fois par run, puis la charger seulement quand un doute doit être trié.

## Décisions structurantes

- 2026-12-17 — Par défaut, un agent travaille en séquence dans son propre contexte, sans lancer d'agents en parallèle.
- 2026-12-17 — epicman écrit et résout lui-même les stories, l'une après l'autre, au lieu de lancer un storyman par story : même résultat, un seul départ, le cache se réutilise d'une story à l'autre. Lancer storyman reste un droit d'epicman, pas un passage obligé : commander n'oblige pas à déléguer. Hiérarchie : boss → epicman → storyman → bsman, tddman, docman, reviewbot.
- 2026-12-17 — Les règles d'écriture d'une story (frontmatter, OQ, clé `resolved`) ont une seule source : une référence que storyman et epicman chargent tous les deux.
- 2026-12-17 — Mesure : l'unité de travail est une story soumise. Indicateur : coût par story soumise, en équivalent prix API lu dans les transcripts, soit le coût des sessions qui ont lancé au moins un agent Vanadium divisé par le nombre de stories passées SUBMITTED sur la période. Comparaison 2 semaines avant / 2 semaines après ; le volume total ne compte pas. Garde-fou qualité : objections de reviewbot par story, tours de fix, stories rouvertes, fix ouverts dans les 2 semaines.
- 2026-12-17 — Base de référence : 2026-12-03 → 2026-12-17, calculée et sauvegardée le 2026-12-17 dans [docs/optimization](../../../docs/optimization/README.md) : 131 stories soumises, 23,84 $ par story ; méthode, historique et données y vivent.
- 2026-12-17 — Objectif : −30 % sur le coût par story soumise, garde-fou qualité stable. L'epic est finie quand la comparaison sur 2 semaines d'usage réel est écrite dans ces décisions ; ce n'est pas un test.
- 2026-12-17 — Ordre : cost-baseline d'abord, rien d'autre ne démarre avant ; puis agent-levels, cache-ttl. Les stories agent-levels et cache-ttl portent `dependsOn: cost-baseline`.
- 2026-12-17 — agent-levels remplace la décision OQ-PROJECTCONFIG-6 de l'epic agent-iteration-3 (`model: inherit` sans `effort` dans le frontmatter des agents) : chaque agent porte son niveau par défaut, `vanadium.yaml` ne porte que les surcharges par projet.
- 2026-12-21 — linear-epicman passe dans l'epic [agent-iteration-4](../agent-iteration-4/agent-iteration-4.epic.md), qui la porte seule. Les décisions du 2026-12-17 sur le travail en séquence et sur la source unique des règles d'écriture valent toujours pour elle ; son attente de cost-baseline se décide là-bas. Pourquoi : Nicolas a placé la demande dans cette epic.
- 2026-12-21 — La commande de cost-baseline recalcule 2026-12-03 → 2026-12-17 et ce chiffre sert de base ; le fichier sauvegardé sert de contrôle, un écart est noté ici. Réf : OQ-AGENT_COST-2
- 2026-12-21 — La fenêtre « après » s'ouvre le lendemain du jour où la dernière story de l'epic passe SUBMITTED ou `cancelled`, pour 14 jours. Réf : OQ-AGENT_COST-3
- 2026-12-22 — cost-baseline compte le garde-fou qualité de la décision « Mesure » sur la même période que le coût par story soumise, sans jugement manuel de Nicolas. Indicateur principal : passages de fixman par story soumise ; avant la soumission, un passage signale une question mal posée, donc une story mal réfléchie, après, une story rouverte. Objections de reviewbot et tours de fix baissent aussi quand le relecteur devient moins bon (modèle moins cher) : ils ne suffisent pas seuls. Réf : Gap-AGENT_COST-1
- 2026-12-22 — L'historique hebdomadaire de `vanadium cost` vit dans le dossier de données du plugin, hors de tout dépôt, jamais versionné : il porte des données tirées des logs. Remplace, pour l'historique, la décision « Base de référence » du 2026-12-17 ; docs/optimization garde la méthode et la base sauvegardée. Réf : OQ-COST_BASELINE-1
- 2026-12-22 — Le rappel `vanadium.yaml` de start-reminders ne s'affiche que dans un projet Vanadium, dont la racine du dépôt git a un dossier `vanadium/features/`. Un autre dépôt git reçoit à la place, à sa première session interactive sur la machine, une ligne qui l'invite à devenir un projet Vanadium. Réf : OQ-START_REMINDERS-2
- 2026-12-22 — boss lance un epicman par epic, pour les stories de cette epic ; plusieurs epics, ce sont plusieurs epicmen, l'un après l'autre. Remplace le « un seul epicman par lot (plusieurs stories, voire plusieurs epics) » de la décision du 2026-12-17. Pourquoi : le gain vient des sources que les stories partagent, et deux epics en partagent peu. Décidé dans l'epic [agent-iteration-4](../agent-iteration-4/agent-iteration-4.epic.md). Réf : Gap-LINEAR_EPICMAN-1
- 2026-12-22 — L'epicman qui crée une epic s'arrête à l'epic : ses stories s'écrivent à un passage suivant d'epicman, une fois que Nicolas a répondu aux questions de l'epic. Pourquoi : ses réponses guident les stories. Décidé dans l'epic agent-iteration-4. Réf : OQ-AGENT_ITER_FOUR-3
- 2026-12-29 — docs/optimization garde, figés et versionnés, `data/weekly/` et `data/by-change/` : agrégats de measure.py par semaine et par agent, sans nom de projet ni texte de log. Seul l'historique hebdomadaire de `vanadium cost` reste hors dépôt. Pourquoi : ces chiffres donnent une vue un peu publique des coûts. Décidé par Nicolas. Réf : Gap-AGENT_COST-4
- 2026-12-29 — Un projet Vanadium a son dossier `vanadium/features/` à la racine du dépôt git ; la configuration est `vanadium/vanadium.yaml`, et aucune clé `features:` ne règle le nom du dossier : la story features-key est abandonnée. Remplace, pour la détection d'un projet Vanadium, la décision du 2026-12-22 (Réf : OQ-START_REMINDERS-2) ; le reste de cette décision vaut toujours. start-reminders attend l'epic vanadium-folder, qui livre ce layout (décision du 2026-12-28, sur sa branche non mergée). Réf : Gap-START_REMINDERS-3
