---
owner: harness-mechanics.epic.md
infix: HARNESSMECH
status: OPEN
---

# Fix : La mécanique du harnais ATW

## FIX-HARNESSMECH-1 — Le hook Stop ATW lie toute session du worktree, pas la session du run (P1)

### Problem

Seule la session qui a lancé `rbc:boss` doit être liée par le hook d'arrêt ATW. Toute session principale du même worktree est bloquée et consomme le budget de relances partagé, jusqu'à arrêter le run d'une autre session.

### Context

Repro du 2026-12-02, autre dépôt, branche `epic/anvil` : la session A lance `boss atw anvil` (état : cible anvil, preset atw, 11 stories running). La session B, fork de A (`claude --resume <id> --fork-session`) dans le même dossier, travaille sur un autre epic.

    B fin de tour ─► atwTurnEnd ─► isBound(B) = true
                        │            (MainSession : AgentID == "")
                        ▼
                 Bump(HookRelaunches) ─► .harness-state.json (racine git, partagé avec A)
                        │ 4e blocage
                        ▼
                 ErrBudgetExhausted ─► Store.Stop {motive: 7, detail: "budget de relances épuisé"}

Vérifié dans le code :

- `Event` (`go/internal/hook/event.go`) ne lit pas `session_id`.
- `isBound` (`go/internal/hook/atw.go`) vaut `State.Enforced() && (Caller == MainSession || Caller == Boss)` ; `classify` donne MainSession dès que `AgentID` est vide.
- `harness.Open` résout la racine git du cwd ; `State` (`go/internal/harness/state.go`) n'a aucun champ session ni propriétaire.
- Les blocages de B incrémentent `HookRelaunches`, ses arrêts normaux (`!StopHookActive`) le remettent à zéro : le budget de A est faussé dans les deux sens.
- `atwQuestion` utilise le même `isBound` : `AskUserQuestion` est refusé dans toute session du worktree.

À propos du point de capture : `runReportStart` ne traite que `CompoundAgent` (Boss exclu) ; aucun garde ne reçoit aujourd'hui le SubagentStart de `rbc:boss`. Que ce payload porte `session_id` n'est pas vérifié dans le code.

L'état `.harness-state.json` de l'autre dépôt porte encore `stop` motif 7, intact. L'effacer pour reprendre le run est la décision de Nicolas.

### Intended fix

Le run enregistre la session qui l'a lancé, et seuls cette session et son Boss sont liés. Toute autre session, fork compris, passe sans blocage et sans toucher au compteur.

### Resolution proposal

- Retenu : enregistrer le `session_id` propriétaire dans l'état au démarrage du run (SubagentStart de `rbc:boss`), lire `session_id` dans `Event`, filtrer dans `isBound` ; coût : un champ d'état, donc une version de schéma.
- Un fork reçoit un nouveau `session_id`, donc n'est pas lié.
- Contrainte : test de non-régression, deux sessions sur le même worktree, une seule liée, le compteur de l'autre jamais touché.
- Contrainte : `atwQuestion` et la remise à zéro du compteur passent par le même filtre.
- Point ouvert : un ancien état sans propriétaire ne lie personne ou garde le comportement actuel, non tranché.

- Fixed: 2026-12-04

## FIX-HARNESSMECH-2 — SubagentStop juge fini un sous-agent qui attend son enfant (P1)

### Problem

Un sous-agent en attente de son enfant en arrière-plan ne doit être jugé qu'à sa vraie fin. Sa fin de tour est refusée comme un retour sans rapport ni statut, il rend BLOCKED, et son vrai retour est ensuite refusé par la plateforme.

### Context

Run boss atw peluche (session ee5f9d7f, 2026-12-11), 2 stories arrêtées motif 7 sans défaut de code.

    tddman ──► checkbot (enfant, toujours en arrière-plan)
      │ écrit « j'attends », son tour se termine
      ▼
    SubagentStop ──► runReportEnd / atwStatus : refus « no report » / « Status: » manquant
      │ tddman rend BLOCKED
      ▼
    boss relance (2 fois), puis stop motif 7
      │ l'enfant revient vert
      ▼
    2e retour de tddman refusé : « an earlier report of yours was already delivered »

Comptes : 33 blocages SubagentStop sur tddman (16 rapport, 17 statut) ; 5 des 6 retours BLOCKED disent l'enfant non rentré ; 6 retours tardifs refusés. Trace : agent-abe88faaab1d6e93e.jsonl, le rapport .4.json dit DONE, boss reçoit BLOCKED. AC-RUNREPORT-6 est contredit ; `background_tasks` n'est lu que pour la session principale ou boss. Aucun payload réel enregistré.

### Intended fix

Un sous-agent qui attend un enfant en arrière-plan n'est pas jugé fini : son tour passe sans refus. Les gardes de rapport et de statut ne s'appliquent qu'à sa vraie fin.

### Fix proposal

- Retenu en premier : une sonde, hook utilisateur temporaire qui vide stdin brut sur SubagentStop (main → A → B, dépôt jetable), ou trace stdin sous variable d'env dans `rbc hook` ; coût : un run jetable.
- Retenu ensuite : laisser passer le tour tant que l'enfant du sous-agent tourne, sans le compter au budget ni comme rapport livré.
- Risque, non vérifié : `background_tasks` de SubagentStop serait limité à la session parente (docs) ; « non vide, laisser passer » désactiverait alors les deux gardes pour tout sous-agent.
- Constaté dans la trace : SubagentStop part à chaque fin de tour d'un sous-agent en fond ; un sous-agent repris garde son agent_id et refait SubagentStart.
- Contrainte : test de non-régression, un sous-agent en attente de son enfant n'est pas refusé, un vrai retour sans rapport l'est toujours.

- Fixed:

## FIX-HARNESSMECH-3 — Un sous-agent repris reçoit un stub Missing hérité de son ancien retour (P2)

### Problem

Un sous-agent réveillé après son retour, pour un tour de quelques secondes, ne doit pas être compté comme rapport manquant. Le hook relit l'ancien retour dans la transcription et écrit un stub Missing, ce qui gonfle les comptes et masque les vrais rapports manquants.

### Context

Lecture seule, boss atw peluche (dépôt symetries), 2026-12-11. Voisin de FIX-HARNESSMECH-2 (même sous-agent repris, autre garde), sans fusion.

    notification de tâche ──► sous-agent repris (même agent_id, SubagentStart)
                                  │ tour de 1 à 6 s, aucun nouveau retour
                                  ▼
    SubagentStop ──► runReportEnd ──► transcription : ancien SubagentHandback (finalEnd)
                                  │ pas de blocage
                                  ▼
                       <id>.N.json (N ≥ 2) : stub Missing

Comptes : 214 fichiers dans `.harness-reports/`, 45 Missing (tddman 29, checkbot 12, storyman 4). 44 sur 45 sont des reprises `<id>.N.json`. Un seul vrai échec d'écriture : `abae1f7d504189859.1.json`, 587 s, le problème d'écriture de checkbot. L'attribution des 45 au Write manquant de checkbot est contredite. Trace : agent-abe88faaab1d6e93e.jsonl, reprises à 16:09:08, 16:10:28, 16:31:09, 16:40:23Z. Le code est `go/internal/hook/report.go` (`finalEnd`, lignes 51 et 69-70).

### Intended fix

Un tour de reprise sans nouveau retour n'est pas un rapport manquant : il n'écrit aucun stub Missing. Seul un vrai échec de rapport reste compté.

### Fix proposal

- Retenu : ne pas écrire de stub quand le dernier retour trouvé est antérieur au SubagentStart de la reprise ; coût : comparer deux positions de la transcription.
- Écarté : filtrer les stubs par durée, car un vrai échec peut être court et une reprise longue.
- Contrainte : un vrai échec d'écriture de rapport, comme `abae1f7d504189859.1.json`, produit toujours un stub Missing.
- Contrainte : un nouveau retour livré pendant une reprise est jugé normalement.

- Fixed:

## FIX-HARNESSMECH-4 — Une reprise garde stopped une story devenue SUBMITTED (P3)

### Problem

Après une reprise sans `--reset`, une story dont le fichier est SUBMITTED doit sortir de l'état arrêté. Elle reste `stopped` dans l'état du harnais, alors que ses voisines skipped passent à submitted.

### Context

Lecture seule, boss atw peluche (dépôt symetries), 2026-12-11. `.harness-state.json`, modifié à 17:59 : `lance-centre` et `accueil-start` sont `"status":"stopped"`, motif 7, `"finished": true`. Leurs fichiers sont SUBMITTED, aux commits ea76505 et 9d68365.

    fichier story SUBMITTED ──► resume (stories.go:318) ──► .harness-state.json
                                  │ `r.Status != StoryStopped && …`     │
                                  ▼                                     ▼
                        un stopped n'est jamais promu       boss Pick (boss.md:138)
                                                            ne prend que les running

`tuto-installation`, skipped, est passée à submitted : seul un stopped reste bloqué. Le comportement est voulu : `drop-batches.design.md:119` (« `stopped` stays stopped on a resume ; only `--reset` clears it ») et R-DROPBATCHES-04. Aucune sous-commande du harnais ne rouvre une seule story. La décision D29 du run (`features/peluche/decisions-and-questions.md`, symetries) a contourné la règle Pick.

### Intended fix

Question de spec d'abord : une story stopped dont le fichier est devenu SUBMITTED est promue à la reprise, ou une réouverture par story est offerte. À trancher par l'utilisateur.

### Fix proposal

- Voie A : promouvoir à la reprise un stopped dont le fichier est SUBMITTED ; coût : amender R-DROPBATCHES-04 et le design, `--reset` reste la seule sortie des autres stopped.
- Voie B : une sous-commande de réouverture par story, sans toucher la règle de reprise ; coût : une commande et son entrée dans la règle Pick de boss.
- Écarté pour l'instant : laisser D29 contourner Pick à chaque run, car le contournement n'est écrit nulle part dans les agents.
- Contrainte : un stopped dont le fichier n'est pas SUBMITTED reste stopped sur une reprise, sans `--reset`.

- Fixed:

## FIX-HARNESSMECH-5 — Le renommage d'un check du harnais casse un agent déjà lancé (P3)

### Problem

Un agent démarré avant un renommage de check doit encore être compris par le binaire mis à jour pendant son run. Le binaire répond « unknown check » et sort en code 5, sans alias de l'ancien nom.

### Context

Lecture seule, boss atw peluche (dépôt symetries, session ee5f9d7f), 2026-12-11. Le commit 8d9d17a (2026-12-10 17:19 +0100) renomme `reintegration` en `resolved` : `agents/boss.md:274` dit `harness check resolved`, `go/cmd/rbc/harness.go:354` ne connaît plus l'ancien nom.

    cache plugin b5097ce576ca/agents/boss.md:274 (ancien texte)
        │ prompt du boss ab531082f8e89a088, démarré 19:13:15Z
        ▼
    boss ──► `harness check reintegration` (19:19:25Z, 9 fois)
        │ go/bin/rbc du checkout rb-compound, déjà renommé
        ▼
    binaire : « unknown check », exit 5     (plugin mis à jour à 19:20:29Z)

Le run a continué par la décision D12 (`features/peluche/decisions-and-questions.md:14`, symetries). Le même ancien texte est dans d69c0929d719 et b69847082ab4 (`boss.md:188`). `hooks.json` appelle `${CLAUDE_PLUGIN_ROOT}/go/bin/rbc` : l'agent lu en session peut donc être plus ancien que le binaire appelé. Un seul cas observé.

### Intended fix

Un check renommé reste appelable sous son ancien nom pendant au moins une version, comme la clé de frontmatter `reintegration` qui se lit `resolved`.

### Fix proposal

- Retenu : garder `reintegration` comme alias de `resolved` dans le dispatch de `harness check` ; coût : une ligne, à retirer à la version suivante.
- Voie de fond : règle générale, une sous-commande renommée garde son ancien nom une version ; coût : une règle dans la routine, à tenir à chaque renommage.
- Écarté pour l'instant : faire vérifier par rbc que le texte de l'agent et le binaire correspondent, car il faut un marqueur de version dans chaque agent.
- Contrainte : restes de l'ancien nom à traiter avec le renommage, `harness-mechanics.epic.md` (lignes 21, 38, 73) et `vanadium/features/__future/boundaries-gate/*` (R-BOUNDARIESGATE-64).

- Fixed:

## FIX-HARNESSMECH-6 — Run fini sur Pick : sa clé de run reste ouverte (P1)

### Problem

Un run de boss qui finit faute de story à prendre doit libérer le worktree pour la cible suivante. Sa clé de run reste dans `.harness-state.json`, et `rbc run start` de toute autre cible sort en code 5 jusqu'à un `--reset` écrit par l'utilisateur.

### Context

    boss atw improve-resolve, run 20261222T081846Z-d6a5, 2026-12-22
        │ Pick: its only story waits on dependsOn linear-epicman
        ▼
    run ends, not a motive (boss.md:136); no harness finish (boss.md:94)
        │ .harness-state.json keeps run {target: improve-resolve}
        ▼
    2026-12-23: boss atw agent-cost ─► rbc run start agent-cost
        │ StartRun (store.go:326): RunOpenError, exit 5
        ▼
    boss stops (boss.md:86): --reset only when the user wrote it

La story d'improve-resolve est restée au design APPROVED. Hors `--reset`, seul `harness finish` retire la clé, et boss ne le lance que si toutes les stories du run sont soumises. Repro : `boss atw S1`, S1 dependsOn une story non soumise, jusqu'à la fin sur Pick, puis `boss atw <autre epic>`.

### Intended fix

Un run qui finit sans story à prendre, parce que le reste attend une dépendance hors du run, ferme sa clé de run. La cible suivante démarre alors sans reset.

### Fix proposal

- Retenu : boss lance `harness finish`, ou un équivalent qui retire la clé, quand le run finit sur Pick ; coût : amender boss.md:94 et R-RUNTRACE-65.
- Voie possible, non tranchée : `run start` d'une autre cible reprend un run sans story running ni session vivante, au lieu de refuser.

- Fixed: 2026-12-24

## FIX-HARNESSMECH-7 — `harness write` écrase l'état d'un run ouvert d'une autre cible (P1)

### Problem

L'état d'un run ouvert n'est jamais remplacé sous sa clé par celui d'une autre cible. `harness write` le remplace et garde la clé : le fichier finit avec `target` agent-cost et `run.target` improve-resolve.

### Context

    boss, one line: run start agent-cost, then harness write --target agent-cost
        │ run start exits 5 (improve-resolve open); harness write runs anyway
        ▼
    store.Launch ─► nextState: other target ─► Replaced (store.go:197)
        │ next.Run = runKey (store.go:161): key kept, its target unchecked
        ▼
    .harness-state.json: target agent-cost, run.target improve-resolve
        │ cost-baseline, start-reminders running; improve-resolve state lost
        ▼
    harness stop --motive 7 "run start exit 5 … agent-cost not started"

Suite de FIX-HARNESSMECH-6, sans fusion. Compteurs, stop et statuts des stories d'improve-resolve sont perdus. `harness write` garde la clé dans tout cas (R-RUNTRACE-62) sans comparer sa cible. boss n'a pas lu l'exit 5, qui arrête le run (boss.md:86). Aucun motif ne couvre un `run start` refusé. Repro : celle de FIX-HARNESSMECH-6, les deux commandes sur une ligne.

### Intended fix

L'écriture de l'état refuse, comme le démarrage du run, quand la clé de run nomme une autre cible, sauf reset demandé. Boss lit le résultat du démarrage avant d'écrire l'état.

### Fix proposal

- Retenu : `harness write` sort en code 5 quand la clé de run nomme une autre cible, sauf `--reset` ; coût : amender R-RUNTRACE-62.
- Retenu : boss lance `run start` seul et lit son exit avant `harness write` ; coût : une phrase de boss.md:86.

- Fixed: 2026-12-24
