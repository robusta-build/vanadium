---
feature: third-party-keys
epic: frontmatter
infix: THIRD_PARTY_KEYS
status: ACTIVE
dependsOn: resolved-key
---
# Story : Vanadium, standard de base que les outils tiers étendent par leurs clés

## Story

En tant que Nicolas, je veux que Vanadium garantisse aux outils tiers (Rooftop, les autres IDE agentiques) que leurs clés de frontmatter ne sont jamais refusées, retirées ni réordonnées, afin que Vanadium soit un standard de base sur lequel on ajoute des choses sans jamais le modifier.

## Contexte & objectif

Vanadium devient le standard des IDE agentiques. Rooftop, payant, et d'autres outils lisent la structure Vanadium et posent leurs propres clés dans les frontmatters (`module` sur les epics; `projectInfix`, `moduleInfix`, `epicInfix`, `storyInfix` pour la story `structure` de Rooftop). Vanadium ne connaît aucun de ces outils, et aucun ne doit lui demander de changement.

Aujourd'hui la tolérance existe dans le code (`Raw` conserve la ligne d'une clé inconnue, `unknown-key` est un avertissement) mais elle n'est écrite nulle part comme un contrat, et rien ne prouve que chaque écrivain la tient. Réponse de Nicolas, OQ-STDCREATION-2 de l'epic `standard-creation` de Rooftop: la story vit ici, là où le schéma est défini.

Frontière avec `resolved-key` (epic `agent-iteration-2`, qui passe avant): elle retire `lastUpdate` du schéma, la transforme en clé inconnue, et énonce en une phrase que `check` avertit sans changer le code de sortie et que les écrivains gardent la clé. `third-party-keys` ne refait pas ce travail. Il reste à cette story: le contrat écrit pour les tiers, les écrivains autres que le package `frontmatter` (`bulker`, `harness`, agents), et les tests de non-régression qui tiennent la garantie sur chaque type de document.

## Acceptance Criteria

- AC-THIRD_PARTY_KEYS-1 : Given un document de chaque type (epic, story, design, brainstorm, fix) qui porte des clés inconnues, dont celles de Rooftop et une clé de Vanadium hors de sa place (`status` dans une epic), When `vanadium frontmatter check` tourne, Then chaque clé est un avertissement `unknown-key`, la sortie JSON aussi, et le code de sortie est 0; avec une vraie erreur dans le document il reste 3.
- AC-THIRD_PARTY_KEYS-2 : Given un document avec des clés inconnues, When `vanadium frontmatter migrate` l'écrit, y compris sur un changement de status, Then chaque ligne inconnue est conservée octet pour octet, après les clés connues et dans l'ordre de lecture, avec la fin de ligne et le BOM du fichier.
- AC-THIRD_PARTY_KEYS-3 : Given une story ou une epic avec clés inconnues, When `vanadium bulker resolve` copie une réponse dans le document ou que `harness` et `donebot` réécrivent le fichier, Then le bloc frontmatter ressort identique octet pour octet.
- AC-THIRD_PARTY_KEYS-4 : Given les agents qui écrivent un frontmatter (storyman, epicman, designman, bsman, fixman, boss, donebot) et les templates, When on les lit, Then chacun dit de ne jamais retirer, réordonner ni reformuler une clé inconnue, et les templates ne listent que les clés de Vanadium.
- AC-THIRD_PARTY_KEYS-5 : Given `skills/routine/references/frontmatter.md`, When on le lit, Then une section décrit le contrat pour les outils tiers: Vanadium ignore ce qu'il ne connaît pas, n'en fait jamais une erreur, ne le retire ni ne le réordonne; il ne connaît aucun outil; une clé tierce est une ligne `clé: valeur` à valeur simple; Vanadium ne préfixe pas ses clés et ne gère pas les collisions; un outil tiers qui veut éviter le risque préfixe les siennes.
- AC-THIRD_PARTY_KEYS-6 : Given les cas limites, When ils sont rejoués, Then une clé tierce à valeur structurée (liste, objet, `|`) reste refusée avec son numéro de ligne, c'est la limite du contrat; une ligne inconnue qui demande une réparation (espace manquant après `:`) est réparée et signalée comme aujourd'hui; un document sans clé inconnue ressort inchangé; une clé inconnue répétée garde la première valeur; un frontmatter de Rooftop complet (`module`, `projectInfix`, `moduleInfix`, `epicInfix`, `storyInfix`) passe les AC 1 à 3.
- AC-THIRD_PARTY_KEYS-7 : Given les tests Go, When ils tournent, Then une fixture par type de document avec clés tierces couvre `check`, `migrate`, `bulker` et `harness`, nommée comme un test de non-régression du contrat, et `go test ./...` est vert.

## Boundaries

```likec4
specification {
  element module
  element package
  element external
  tag modified
}
model {
  third = external 'outil tiers (Rooftop)'
  frontmattercmd = package {
    #modified
  }
  bulker = package {
    #modified
  }
  harness = package {
    #modified
  }
  frontmatter = package {
    #modified
  }
  third -> frontmattercmd 'CLI'
  frontmattercmd -> frontmatter 'library'
  bulker -> frontmatter 'library'
  harness -> frontmatter 'library'
}
```

### CLI API of module `go` (`vanadium`) — modified

Client code: outils tiers, `boss` et les agents.

- `vanadium frontmatter check` / `migrate`: une clé inconnue est un avertissement, sortie 0 sans autre erreur; migrate la conserve octet pour octet. Aucune signature ne change, la garantie est testée sur chaque type de document.
- `vanadium bulker resolve` et les commandes `harness` qui réécrivent un document gardent le bloc frontmatter inconnu octet pour octet.

### library API of package `frontmatter` in module `go` — modified

Le contrat de tolérance est celui que lisent `bulker` et `harness`; aucun type ni fonction ne change. La partie écrite par `resolved-key` (clé `lastUpdate` devenue inconnue) reste à elle.

## Décisions

- 2026-12-10 — Vanadium ne préfixe pas ses clés et ne gère pas les collisions; un outil tiers qui veut éviter le risque préfixe les siennes. Réf : OQ-THIRD_PARTY_KEYS-1

## Documentation updates

- change la section « contrat pour les outils tiers » in `skills/routine/references/frontmatter.md` — why: le contrat n'est écrit nulle part; la phrase de `resolved-key` y est reprise, pas dupliquée
- change la règle « une clé inconnue reste telle quelle » in `agents/storyman.md`, `agents/epicman.md`, `agents/designman.md`, `agents/bsman.md`, `agents/fixman.md`, `agents/boss.md`, `agents/donebot.md` — why: les agents réécrivent des frontmatters
- change les clés listées in `references/storyman/story.template.md` — why: dire que les templates ne portent que les clés de Vanadium
- change la garantie in `go/internal/frontmatter/frontmatter.archi.md`, `go/internal/bulker/` et `go/internal/harness/harness.archi.md` — why: les packages qui écrivent ou lisent un document tiennent le contrat
- change la phrase d'intention in `README.md` — why: Vanadium y est présenté comme un standard que des outils étendent

## Dependencies

- Dep 1: resolved-key (epic `agent-iteration-2`, ACTIVE): `lastUpdate` devient une clé inconnue et la phrase de garantie y est posée; `third-party-keys` s'appuie dessus et touche le même fichier `frontmatter.md`.
