---
feature: start-reminders
infix: START_REMINDERS
status: ACTIVE
resolved: '2026-12-22'
dependsOn: cost-baseline
---

# Story : rappels au démarrage, rbc.yaml absent, invitation Compound et KPI de la semaine

## Story

En tant qu'utilisateur de Compound, je veux qu'un démarrage de session me rappelle de temps en temps que `rbc.yaml` existe et une fois par semaine de regarder mes KPI de coût, et m'invite à faire un projet Compound d'un dépôt qui n'en est pas un, afin de configurer mes projets et de suivre le coût par story soumise sans y penser.

## Contexte & objectif

Aucun projet Compound de la machine n'a de `rbc.yaml` : les agents tournent au niveau de la session et le journal d'audit ne s'écrit pas, faute de `audit: true`. Le message de bienvenue en parle une fois, à l'installation, puis plus rien.

Le plugin peut s'installer pour tous les projets : le hook tourne aussi dans des dépôts qui ne sont pas des projets Compound. Un projet Compound a son dossier de features à la racine du dépôt git ; sans ce dossier, Compound ne fonctionne pas vraiment, d'où l'invitation. Son nom se règle par une clé `features:` de `rbc.yaml` ; sans la clé ou sans `rbc.yaml`, c'est `features/`. Cette story ne cherche le dossier que sans `rbc.yaml` (AC-START_REMINDERS-2) : `features/` lui suffit. La clé n'existe pas encore, `features/` est écrit en dur dans le module `go` ; une story dédiée la livre (Gap-START_REMINDERS-3).

L'epic agent-cost vise −30 % sur le coût par story soumise. Nicolas veut regarder ses KPI chaque semaine KPI : du mercredi 07:00, heure locale, au mercredi suivant 07:00. La limite hebdomadaire de Claude se réinitialise le mercredi à 05:00.

Le hook `SessionStart` tire déjà un rappel au sort (licence, une fois sur 40) et montre un message une seule fois grâce à un marqueur dans le dossier de données du plugin (bienvenue). Les deux rappels et l'invitation reprennent ces mécanismes ; le rappel de licence et le message de bienvenue ne changent pas.

## Acceptance Criteria

- AC-START_REMINDERS-1 : Given un dépôt git sans `rbc.yaml` à sa racine, When une session interactive démarre, Then dans un projet Compound (dossier `features/` à la racine) environ une fois sur 10 un message d'une ligne rappelle que `rbc.yaml` existe, ce qu'il règle (niveaux d'agents, journal d'audit, défauts du harnais) et que `rbc config init` écrit son modèle ; dans un dépôt sans `features/`, la première session interactive ouverte dans ce dépôt sur la machine montre à la place une ligne qui invite à en faire un projet Compound en créant son dossier `features/`, et les suivantes aucune des deux.
- AC-START_REMINDERS-2 : Given un projet dont la racine porte un `rbc.yaml`, valide ou non, When une session démarre, Then ni le rappel `rbc.yaml` ni l'invitation ne s'affichent jamais ; un fichier invalide garde son avertissement actuel.
- AC-START_REMINDERS-3 : Given une semaine KPI terminée et pas encore rappelée sur la machine, When la première session interactive démarre après le mercredi 07:00, dans n'importe quel projet, Then un message d'une ligne rappelle de regarder les KPI de la semaine écoulée et donne la commande de cost-baseline avec les bornes de cette semaine.
- AC-START_REMINDERS-4 : Given la semaine écoulée déjà rappelée, When d'autres sessions démarrent avant le mercredi 07:00 suivant, dans ce projet ou un autre, Then aucun rappel hebdomadaire.
- AC-START_REMINDERS-5 : Given un démarrage non interactif (`claude -p`, SDK, CI), une reprise de session, un `/clear` ou une compaction, When la session démarre, Then ni les deux rappels ni l'invitation ne s'affichent, la semaine KPI reste à rappeler et le dépôt à inviter.
- AC-START_REMINDERS-6 : Given le démarrage qui montre le message de bienvenue, When il est rejoué, Then les deux rappels se taisent et la semaine KPI en cours compte comme rappelée, l'invitation d'un dépôt sans `features/` s'affiche sous le message de bienvenue ; à tout autre démarrage, les messages tombés ensemble (licence, `rbc.yaml`, invitation, KPI, avertissement) s'affichent tous, un par ligne.
- AC-START_REMINDERS-7 : Given les cas limites, When ils sont rejoués, Then une machine éteinte du mercredi au vendredi montre le rappel au premier démarrage du vendredi, une fois ; après plusieurs semaines sans démarrage, un seul rappel, pour la dernière semaine écoulée ; un démarrage le mercredi à 06:59 appartient encore à la semaine précédente ; deux sessions démarrées à la même seconde montrent un seul rappel hebdomadaire ; une session ouverte dans un sous-dossier cherche `rbc.yaml` et `features/` à la racine du dépôt git ; un dossier de données du plugin inaccessible supprime le rappel hebdomadaire et l'invitation sans faire échouer le démarrage.

## Boundaries

Les noms et l'ordre des lignes sont des esquisses, fixés par designman.

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claude = external 'Claude Code'
  go = module 'go (rbc)' {
    #modified
    description 'start-reminders'
  }
  claude -> go 'CLI'
}
```

- CLI API of module `go` (`rbc hook`, event `SessionStart`) — modified

Client code : Claude Code, qui affiche `systemMessage` au démarrage.

```
rbc hook   stdin: SessionStart event   exit 0
    stdout: {"systemMessage": "<lines>", "hookSpecificOutput": {…unchanged}}
    <lines>: welcome, license reminder, rbc.yaml reminder (new), Compound invitation (new), KPI week reminder (new), rbc.yaml warning; one per line, empty ones dropped
```

Le dossier de données du plugin (`CLAUDE_PLUGIN_DATA`) gagne, à côté de `welcome-shown`, un marqueur de la dernière semaine KPI rappelée et la liste des dépôts déjà invités ; leur format reste interne au package `hook`.

## Open Questions & Gaps

- Gap-START_REMINDERS-3 : `rbc.yaml` n'a pas de clé `features:` pour nommer le dossier de features : la livrer avec les rappels de démarrage, ou dans une story dédiée ?
- Proposition : une story dédiée, `features-key`, dans l'epic agent-iteration-4 : la clé dans `rbc.yaml` (défaut `features/`), lue par chaque lecteur du dossier de features, le Go (harnais, hook d'audit) comme les agents et les skills ; start-reminders garde `features/` et n'attend pas cette story.
- Rationale : la clé réécrit plusieurs modules, hors du sujet de l'epic agent-cost ; start-reminders n'en a pas besoin, puisqu'avec un `rbc.yaml` ni rappel `rbc.yaml` ni invitation ne s'affichent.
- Rloq : true
- Answer:

## Documentation updates

- create le terme « KPI week » dans `skills/compound-routine/references/ubiquitous-language.md` — why: cost-baseline et le rappel hebdomadaire partagent ses bornes, mercredi 07:00 heure locale.
- create le terme « Compound project » dans `skills/compound-routine/references/ubiquitous-language.md` — why: les rappels de démarrage le distinguent d'un autre dépôt par son dossier de features à la racine, `features/` sans `rbc.yaml`.
- change le paragraphe `rbc.yaml` de `README.md` §Six agents — why: le rappel d'un projet Compound sans `rbc.yaml` et l'invitation d'un dépôt sans `features/`.
- change la ligne `SessionStart` de `docs/boss.md` — why: deux rappels et une invitation de plus dans `systemMessage`, au démarrage interactif.
- change `go/internal/hook/hook.archi.md` — why: `SessionStart` tire aussi les deux rappels et l'invitation.

## Dependencies

- cost-baseline : le rappel hebdomadaire cite sa commande ; la forme des bornes (jours ou heures) suit son design. Décision « Ordre » de l'epic.
- Si cost-baseline lit le journal d'audit pour attribuer un agent à son lanceur, le rappel `rbc.yaml` le dit.
