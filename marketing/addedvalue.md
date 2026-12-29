---
name: addedvalue
description: Sujets de Vanadium qui peuvent aider d'autres développeurs, pour les posts et la recherche de tweets
project: Vanadium
prefix: AV-VAN
lastUpdate: '2026-12-29'
---

# Vanadium : ce qui peut servir aux autres

Plugin Claude Code : agents, contrôles en Go, documents dans le dépôt. S'appelait RB Compound.

Ce dépôt est public. Une fois commité, ce fichier le sera aussi.

## Règles

- Un sujet entre ici s'il aide quelqu'un qui n'utilisera jamais Vanadium. Répondre seulement pour être vu ne sert à rien : dans ce cas, on ne répond pas.
- L'expérience passe avant le chiffre. Un chiffre réel est permis, il n'est jamais l'argument.
- Chaque expérience a une source dans le code, une epic, un défaut noté ou l'historique. Un défaut encore ouvert se raconte comme ouvert.
- Statut `vérifié` : les faits sont dans la source ; la phrase reste à relire avant publication. Statut `à confirmer` : une question attend Nicolas, ne pas publier ce sujet avant sa réponse.

## Ajouter un sujet

Copier le bloc, prendre le numéro suivant, ajouter la ligne au sommaire. Un numéro ne change jamais et ne resservira pas. « Recherche » contient des requêtes en anglais séparées par `;`, à combiner avec les filtres d'Imagine.

```markdown
### AV-VAN-24 : le sujet en une ligne

- Statut : vérifié | à confirmer
- Pourquoi c'est utile :
- Ce que j'ai vécu :
- Epics :
- Process de code :
- Source :
- Recherche :
- Question pour Nicolas : (seulement si à confirmer)
```

## Sommaire

| Id | Sujet | Statut |
|---|---|---|
| AV-VAN-01 | Les boucles d'attente d'un agent qui ne finissent jamais | vérifié |
| AV-VAN-02 | Des tests rouges parce que la machine est chargée, pas parce que le code est faux | vérifié |
| AV-VAN-03 | Un hook qui exige ce que l'agent n'a pas le droit de faire | vérifié |
| AV-VAN-04 | Un hook d'arrêt qui attrape toutes les sessions du dépôt | vérifié |
| AV-VAN-05 | Un sous-agent déclaré fini alors qu'il attend encore | vérifié |
| AV-VAN-06 | Mettre dans du code ce qui doit être exact, garder le prompt pour le jugement | vérifié |
| AV-VAN-07 | Un agent autonome qui s'arrête tout le temps pour demander | vérifié |
| AV-VAN-08 | Quelles questions méritent vraiment un humain | vérifié |
| AV-VAN-09 | Une même question rangée dans deux documents | vérifié |
| AV-VAN-10 | Mesurer le coût d'un agent par livrable, pas par session | vérifié |
| AV-VAN-11 | Tous les agents sur le gros modèle, par héritage | vérifié |
| AV-VAN-12 | Attendre coûte : le cache expire pendant la pause | vérifié |
| AV-VAN-13 | Quatre agents en parallèle qui relisent la même chose | à confirmer |
| AV-VAN-14 | Des agents ajoutés, puis supprimés | vérifié |
| AV-VAN-15 | La relecture par un agent qui n'a pas écrit le code | vérifié |
| AV-VAN-16 | Un défaut commence par un test rouge, même pour l'agent | vérifié |
| AV-VAN-17 | L'agent traduit un titre et le contrôle ne le trouve plus | vérifié |
| AV-VAN-18 | Un texte coupé en silence au-delà de la limite du hook | vérifié |
| AV-VAN-19 | Un plugin qui ne suppose ni Node ni Python | vérifié |
| AV-VAN-20 | Un test Windows vert qui ne vérifiait rien | vérifié |
| AV-VAN-21 | Renommer un contrôle pendant qu'un agent tourne encore | vérifié |
| AV-VAN-22 | Évaluer un agent en rejouant une vraie epic | vérifié |
| AV-VAN-23 | Renommer un produit partout sans perdre une protection | à confirmer |

## Sujets

### AV-VAN-01 : Les boucles d'attente d'un agent qui ne finissent jamais

- Statut : vérifié
- Pourquoi c'est utile : Beaucoup de gens laissent un agent « attendre la fin des tests » avec une boucle shell. Elle peut tourner pour rien pendant des heures.
- Ce que j'ai vécu : L'agent écrivait `until ! pgrep -f "npm test"`. Or `pgrep` voit la ligne de commande de la boucle elle-même, donc la condition ne devient jamais vraie. J'ai retrouvé plus de cent boucles de ce genre dans une seule session, dont des orphelines. La consigne qui en sort : pas de boucle d'attente, on attend la notification de fin de tâche.
- Epics : agent-iteration-3
- Process de code : Relevé dans les transcriptions de session, puis fiche de défaut avec la règle à poser dans les prompts des agents.
- Source : `vanadium/features/agent-iteration-3/agent-iteration-3.fix.md` (FIX-1, encore ouvert)
- Recherche : "claude code" stuck waiting; agent "pgrep" loop; "claude code" background task never finishes

### AV-VAN-02 : Des tests rouges parce que la machine est chargée, pas parce que le code est faux

- Statut : vérifié
- Pourquoi c'est utile : Quand un agent lance plusieurs suites en parallèle, les tests qui dépendent du temps cassent, et il part « corriger » un code sain.
- Ce que j'ai vécu : Les suites longues passaient en arrière-plan au bout de trois minutes, l'agent en relançait une autre, et les tests chronométrés tombaient sous la charge. Il faut une seule suite à la fois et une vraie fin de tâche avant de juger un rouge.
- Epics : agent-iteration-3
- Process de code : Comparer la même suite seule et sous charge avant d'ouvrir un défaut de code.
- Source : `vanadium/features/agent-iteration-3/agent-iteration-3.fix.md` (FIX-2, encore ouvert)
- Recherche : "flaky tests" AI agent; "claude code" tests timeout; agent keeps rerunning tests

### AV-VAN-03 : Un hook qui exige ce que l'agent n'a pas le droit de faire

- Statut : vérifié
- Pourquoi c'est utile : Ceux qui écrivent des hooks tombent vite sur un agent bloqué par une demande impossible à satisfaire.
- Ce que j'ai vécu : Mon hook de fin réclamait un compte rendu écrit, mais l'agent n'avait pas l'outil d'écriture. Il passait par le shell, parfois accepté, parfois refusé. Avant d'exiger une action dans un hook, vérifier que chaque agent visé possède l'outil.
- Epics : agent-iteration-3, harness-mechanics
- Process de code : Croiser la liste d'outils de chaque agent avec ce que chaque hook lui demande.
- Source : `vanadium/features/agent-iteration-3/agent-iteration-3.fix.md` (FIX-3, encore ouvert)
- Recherche : "claude code hooks" blocked; subagent stop hook; "claude code" hook permission denied

### AV-VAN-04 : Un hook d'arrêt qui attrape toutes les sessions du dépôt

- Statut : vérifié
- Pourquoi c'est utile : Un état stocké « par dossier » semble suffisant, jusqu'au jour où deux sessions tournent ensemble.
- Ce que j'ai vécu : Mon hook d'arrêt était lié au dossier de travail. Une deuxième session ouverte à côté se faisait relancer à la place de la première et mangeait son budget de relances. La correction : écrire l'identifiant de session dans l'état et ignorer les autres.
- Epics : harness-mechanics
- Process de code : Reproduction par un test à deux sessions, puis clé de session dans le fichier d'état.
- Source : `vanadium/features/harness-mechanics/harness-mechanics.fix.md` (FIX-1, corrigé le 2026-12-04)
- Recherche : "claude code" stop hook; multiple claude code sessions same repo; "session_id" claude hook

### AV-VAN-05 : Un sous-agent déclaré fini alors qu'il attend encore

- Statut : vérifié
- Pourquoi c'est utile : C'est une cause de travail interrompu sans aucun bug dans le code, donc difficile à voir.
- Ce que j'ai vécu : L'événement de fin de sous-agent arrivait pendant que celui-ci attendait une tâche en arrière-plan. Le harness le croyait fini, réclamait un rapport, et des stories s'arrêtaient pour rien. Un agent repris était aussi compté comme un rapport manquant.
- Epics : harness-mechanics
- Process de code : Relecture des traces d'exécution, tri entre vrais arrêts et faux arrêts.
- Source : `vanadium/features/harness-mechanics/harness-mechanics.fix.md` (FIX-2 et FIX-3, encore ouverts)
- Recherche : "subagent" stops early; claude code subagents background task; "SubagentStop"

### AV-VAN-06 : Mettre dans du code ce qui doit être exact, garder le prompt pour le jugement

- Statut : vérifié
- Pourquoi c'est utile : Les prompts grossissent à chaque incident. Une règle exacte écrite en prose finit par être oubliée.
- Ce que j'ai vécu : Le prompt de mon agent chef avait enflé. Je l'ai passé règle par règle : ce qui se calcule part dans un exécutable Go, ce qui demande du jugement reste en texte. Le prompt a perdu environ un quart de sa longueur, et les contrôles déplacés ne dépendent plus de l'humeur du modèle.
- Epics : agent-iteration, harness
- Process de code : Audit de chaque règle avec trois verdicts (code, en partie, prose), puis déplacement une par une avec un test.
- Source : `vanadium/features/__done/agent-iteration/audit-boss/audit-boss.report.md`, `vanadium/features/__done/agent-iteration/boss-reduction/boss-reduction.report.md`, `vanadium/features/harness/harness.epic.md`
- Recherche : "CLAUDE.md" too long; claude ignores instructions; agent prompt vs code guardrails; "context engineering" rules

### AV-VAN-07 : Un agent autonome qui s'arrête tout le temps pour demander

- Statut : vérifié
- Pourquoi c'est utile : « Autonome » ne veut rien dire tant qu'on n'a pas écrit quand il a le droit de s'arrêter.
- Ce que j'ai vécu : J'avais un mode autonome, et l'agent posait encore des dizaines de questions par epic. Une phrase ailleurs dans le prompt, « ces questions sont pour l'humain », pesait plus lourd que tout le paragraphe d'autonomie. Ce qui a changé la donne : une liste fermée de motifs d'arrêt, et un registre où l'agent note ce qu'il a décidé, pourquoi, et ce que ça coûte s'il a tort.
- Epics : harness, harness-mechanics
- Process de code : Mesure de référence sur une epic déjà faite, classement des arrêts, liste fermée, registre de décisions.
- Source : `vanadium/features/harness/harness.epic.md`, `vanadium/features/harness/__done/harness-baseline/harness-baseline.report.md`
- Recherche : "claude code" keeps asking; autonomous coding agent stops; "long running agents" permission; agent asks too many questions

### AV-VAN-08 : Quelles questions méritent vraiment un humain

- Statut : vérifié
- Pourquoi c'est utile : Tout le monde règle ça au feeling. Relire les questions passées donne un critère.
- Ce que j'ai vécu : J'ai repris plus de trois cents questions posées par mes agents. Une petite partie seulement a changé la direction du travail ; le reste, j'ai validé la proposition. Autre leçon : une question à laquelle on ne répond pas dans la foulée ne reçoit presque jamais de réponse.
- Epics : open-question-epic (story relevant-oq)
- Process de code : Relecture une par une, classement par effet de la réponse, puis règle de tri donnée à l'agent.
- Source : `vanadium/features/__done/open-question-epic/__done/relevant-oq/relevant-oq.analysis.md`
- Recherche : human in the loop AI agents; when should agents ask; "human in the loop" coding agent review fatigue

### AV-VAN-09 : Une même question rangée dans deux documents

- Statut : vérifié
- Pourquoi c'est utile : Dès qu'un agent copie une information, on a deux vérités, et il lit la mauvaise.
- Ce que j'ai vécu : Une question vivait dans l'epic et dans la story. Répondue d'un côté, vide de l'autre, elle rendait « pas prête » une story prête. La règle est devenue : on déplace, on ne copie jamais, et on laisse une ligne de trace à l'ancien endroit.
- Epics : agent-iteration-3, agent-iteration-4
- Process de code : Détection des clés en double, correction de l'agent, puis évaluation automatique qui rejoue le cas.
- Source : `vanadium/features/agent-iteration-3/agent-iteration-3.fix.md` (FIX-4, corrigé le 2026-12-12)
- Recherche : spec driven development markdown out of sync; AI agent docs drift; agent memory duplicates

### AV-VAN-10 : Mesurer le coût d'un agent par livrable, pas par session

- Statut : vérifié
- Pourquoi c'est utile : Le coût d'une session ne dit rien. Le coût d'une story livrée se compare d'une semaine à l'autre.
- Ce que j'ai vécu : Première surprise : la même réponse est écrite plusieurs fois dans les journaux, il faut dédoublonner par identifiant de message, sinon on se croit bien plus cher qu'on ne l'est. Deuxième surprise : deux changements faits le même jour, et je ne savais plus lequel avait joué.
- Epics : agent-cost
- Process de code : Script de lecture des journaux, unité fixe, journal des changements avec une seule modification à la fois.
- Source : `docs/optimization/README.md`, `docs/optimization/history.md`, `docs/optimization/method.md`
- Recherche : "claude code" cost; reduce token usage claude code; "claude code" usage limits; agent cost per task

### AV-VAN-11 : Tous les agents sur le gros modèle, par héritage

- Statut : vérifié
- Pourquoi c'est utile : Un réglage d'une ligne change la facture sans rien signaler.
- Ce que j'ai vécu : J'ai fait hériter à tous les agents le modèle de la session. C'était simple, et le coût par story a fait un bond. Chaque rôle n'a pas besoin du même modèle ; il vaut mieux l'écrire explicitement par agent.
- Epics : agent-cost
- Process de code : Comparaison avant et après dans l'historique de coût, en notant que d'autres changements étaient mêlés.
- Source : `docs/optimization/history.md`, `vanadium/features/agent-cost/agent-cost.epic.md`
- Recherche : which model for subagents; "claude code" opus vs sonnet cost; subagent model inherit

### AV-VAN-12 : Attendre coûte : le cache expire pendant la pause

- Statut : vérifié
- Pourquoi c'est utile : On pense au nombre de tokens, rarement au temps qui passe entre deux tours.
- Ce que j'ai vécu : Une bonne part du coût de mes agents venait de l'écriture du cache. L'agent chef attendait un sous-agent plus de cinq minutes, puis repayait tout son contexte. Et chaque nouvel agent paie son propre démarrage avant d'avoir rien fait.
- Epics : agent-cost
- Process de code : Découper le coût en lecture de cache, écriture de cache et sortie, par agent.
- Source : `docs/optimization/README.md`, `vanadium/features/agent-cost/agent-cost.epic.md`
- Recherche : "prompt caching" agent; "cache write" cost claude; prompt cache expired claude code

### AV-VAN-13 : Quatre agents en parallèle qui relisent la même chose

- Statut : à confirmer
- Pourquoi c'est utile : Le parallèle est vendu comme un gain évident. Sur un travail qui partage ses sources, il multiplie la lecture.
- Ce que j'ai vécu : Je lançais plusieurs rédacteurs de stories en même temps sur une même epic. Chacun relisait les mêmes fichiers pour écrire un texte court. J'ai décidé de repasser à un seul agent, qui écrit les stories l'une après l'autre avec ce qu'il a déjà lu.
- Epics : agent-iteration-4 (story linear-epicman)
- Process de code : Compter ce que chaque agent relit avant de choisir parallèle ou séquentiel.
- Source : `vanadium/features/agent-iteration-4/agent-iteration-4.epic.md`
- Recherche : parallel subagents token cost; "multi agent" overkill; claude code parallel agents worth it
- Question pour Nicolas : Le passage en séquentiel te paraît-il meilleur à l'usage, ou seulement moins cher ?

### AV-VAN-14 : Des agents ajoutés, puis supprimés

- Statut : vérifié
- Pourquoi c'est utile : On montre toujours l'architecture finale, jamais les agents qui n'ont servi à rien. C'est pourtant ça qui aide à ne pas en faire trop.
- Ce que j'ai vécu : J'ai eu un agent architecte, des lots, un contrôle de frontières, une feuille de route, une notion de spike. Livrés, puis retirés, parfois le lendemain. Le contrôle de frontières a tenu une journée. Chaque étape paraissait raisonnable seule ; ensemble, c'était de la cérémonie.
- Epics : agent-iteration, quality-gates-epic
- Process de code : Retrait par story, comme pour un ajout, avec la raison notée dans l'epic.
- Source : `vanadium/features/__done/agent-iteration/agent-iteration.epic.md`, `vanadium/features/__done/agent-iteration/remove-boundaries-gate`, `vanadium/features/__done/agent-iteration/drop-batches`
- Recherche : too many agents; "agentic workflow" overengineered; simple claude code setup; "subagents" useless

### AV-VAN-15 : La relecture par un agent qui n'a pas écrit le code

- Statut : vérifié
- Pourquoi c'est utile : Demander « relis ton travail » au même contexte donne presque toujours un oui.
- Ce que j'ai vécu : Ma relecture tourne dans un contexte neuf. L'agent reçoit la story, le diff et les tests, pas le récit de celui qui a codé. Il refuse souvent, et c'est le but. Placée dans la boucle de test, elle attrape les écarts avant que je lise quoi que ce soit.
- Epics : agent-iteration (story tdd-review-loop), agent-iteration-3 (review-security, grave-objections)
- Process de code : Test rouge, code, contrôle, relecture en contexte neuf, retour au code si refus.
- Source : `vanadium/features/__done/agent-iteration/tdd-review-loop`, `vanadium/features/agent-iteration-3/__done/review-security`, `vanadium/features/agent-iteration-3/__done/grave-objections`
- Recherche : AI code review agent; claude reviews its own code; "fresh context" review; agent self review

### AV-VAN-16 : Un défaut commence par un test rouge, même pour l'agent

- Statut : vérifié
- Pourquoi c'est utile : Un agent « corrige » volontiers un bug qu'il n'a pas reproduit.
- Ce que j'ai vécu : Chez moi une correction passe d'abord par un test qui échoue. S'il ne sait pas écrire ce test, l'agent s'arrête et le dit, au lieu de proposer un patch plausible.
- Epics : agent-iteration-3 (story fix-red-test), fixman
- Process de code : Fiche de défaut, test rouge, correction, date de clôture dans la fiche.
- Source : `vanadium/features/agent-iteration-3/__done/fix-red-test`
- Recherche : TDD with AI agents; claude code fix bug without reproducing; "test first" coding agent

### AV-VAN-17 : L'agent traduit un titre et le contrôle ne le trouve plus

- Statut : vérifié
- Pourquoi c'est utile : Quiconque fait travailler un agent en français avec des outils qui lisent des titres fixes connaîtra ça.
- Ce que j'ai vécu : Le contrôle cherchait « Acceptance Criteria ». L'agent, qui écrivait en français, l'a traduit. Plusieurs fois. La règle : les titres lus par une machine se copient à l'identique, et l'agent lance lui-même le contrôle avant de rendre.
- Epics : agent-iteration-2
- Process de code : Contrôle exécutable lancé par l'agent, pas seulement par le hook.
- Source : `vanadium/features/__done/agent-iteration-2/agent-iteration-2.fix.md` (corrigé le 2026-12-08)
- Recherche : LLM structured markdown output breaks; agent does not follow template; claude code non english

### AV-VAN-18 : Un texte coupé en silence au-delà de la limite du hook

- Statut : vérifié
- Pourquoi c'est utile : Une limite de taille qui ne dit rien fait croire que l'agent désobéit.
- Ce que j'ai vécu : Le texte injecté par mon hook de démarrage était juste sous la limite de 10 000 caractères. Un tableau en est tombé sans message. Depuis, la taille se surveille comme un budget, avec un test.
- Epics : agent-iteration-4, vanadium-rename
- Process de code : Mesurer la taille du texte injecté au build.
- Source : `vanadium/features/agent-iteration-4/agent-iteration-4.epic.md`, `vanadium/features/vanadium-rename/vanadium-rename.epic.md`
- Recherche : claude code hook output truncated; "SessionStart" hook; claude ignores part of context

### AV-VAN-19 : Un plugin qui ne suppose ni Node ni Python

- Statut : vérifié
- Pourquoi c'est utile : Un script de hook marche chez soi et casse chez le collègue qui n'a pas le bon runtime.
- Ce que j'ai vécu : Mes contrôles dépendaient d'outils absents de certaines machines. Je suis passé à un seul exécutable Go par plateforme. J'ai aussi remplacé des marqueurs en gras par du frontmatter YAML, avec une migration déterministe plutôt qu'un agent qui réécrit tout.
- Epics : frontmatter, compound-plugins-epic
- Process de code : Binaire unique, migration testée sur des projets d'exemple avant et après.
- Source : `vanadium/features/frontmatter/frontmatter.epic.md`
- Recherche : "claude code plugin" install; go binary cli hooks; claude code hooks node not found

### AV-VAN-20 : Un test Windows vert qui ne vérifiait rien

- Statut : vérifié
- Pourquoi c'est utile : Les fins de ligne et les `\` cassent les outils en ligne de commande, et les tests peuvent le cacher.
- Ce que j'ai vécu : Mon fichier de test contenait des fins de ligne Windows. Git les normalisait au moment du commit, donc le test passait sans jamais lire le cas qu'il prétendait couvrir. Et sous Windows, plusieurs tests échouaient à cause des chemins.
- Epics : frontmatter, compound-plugins-epic
- Process de code : Générer le cas dans le test au lieu de le lire depuis un fichier suivi par git.
- Source : `vanadium/features/frontmatter/frontmatter.fix.md` (FIX-1), `vanadium/features/__done/compound-plugins-epic/compound-plugins.fix.md` (FIX-2)
- Recherche : CRLF git autocrlf tests; "works on my machine" windows paths; claude code windows

### AV-VAN-21 : Renommer un contrôle pendant qu'un agent tourne encore

- Statut : vérifié
- Pourquoi c'est utile : Un agent lancé hier garde le prompt d'hier. C'est un problème de compatibilité comme avec une API.
- Ce que j'ai vécu : J'ai renommé un contrôle de mon exécutable. L'agent déjà lancé appelait l'ancien nom et recevait « unknown check » en boucle. On garde donc l'ancien nom pendant une version.
- Epics : harness-mechanics
- Process de code : Traiter les noms appelés par un prompt comme une interface publique.
- Source : `vanadium/features/harness-mechanics/harness-mechanics.fix.md` (FIX-5, encore ouvert)
- Recherche : agent tool versioning; breaking change MCP tool rename; prompt and tool out of sync

### AV-VAN-22 : Évaluer un agent en rejouant une vraie epic

- Statut : vérifié
- Pourquoi c'est utile : Comparer deux prompts sur une impression ne mène nulle part. Le rejeu a ses propres pièges.
- Ce que j'ai vécu : J'ai rejoué une epic entière en autonomie. L'arrêt venait de mon montage : le fichier de consignes manquait dans la copie et l'exécutable n'était pas dans le PATH. Un premier rejeu avait été coupé avant d'avoir un verdict. Avant d'accuser l'agent, vérifier le banc d'essai.
- Epics : harness (story goal-trial), harness-tuning
- Process de code : Copie propre du dépôt, critère d'arrêt écrit avant, rapport même quand l'essai rate.
- Source : `vanadium/features/harness/__done/goal-trial/goal-trial.report.md`, `vanadium/features/harness/__done/goal-trial/goal-trial.run1.report.md`
- Recherche : evaluate coding agents; "evals" claude code skills; benchmark my agent prompt

### AV-VAN-23 : Renommer un produit partout sans perdre une protection

- Statut : à confirmer
- Pourquoi c'est utile : Un renommage paraît mécanique. Le danger est dans ce qui reconnaît un nom par son préfixe.
- Ce que j'ai vécu : Il y avait plus de mille occurrences à changer. Le vrai risque était un hook qui reconnaît mes agents par leur préfixe : avec le nouveau nom, il aurait laissé passer sans erreur. Il faut chercher les endroits où un nom sert de condition, pas seulement les textes.
- Epics : vanadium-rename
- Process de code : Inventaire, tri entre texte et condition, purge des anciens noms dans une story à part.
- Source : `vanadium/features/vanadium-rename/vanadium-rename.epic.md`
- Recherche : rename project codebase AI; refactor rename broke silently; rebranding open source project
- Question pour Nicolas : Le renommage est-il terminé partout pour toi, et as-tu eu une mauvaise surprise après coup ?
