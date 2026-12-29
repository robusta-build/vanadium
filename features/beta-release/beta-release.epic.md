---
epic: beta-release
infix: BETA_RELEASE
version: MVP
module: plugin
---

# Epic : Version v0.2.0-beta, la licence commerciale s'achète

## Feature Statement

En tant que développeur qui utilise Vanadium en usage commercial, je veux payer 20 € par Stripe, recevoir mon numéro de licence `VAN-` par email et pouvoir le retrouver avec mon email, afin d'être en règle sans compte à créer. En tant que Nicolas, je veux voir qui a acheté.

## Context

Itération qui mène à la version v0.2.0-beta, sur la branche `develop`. Dernier tag : v0.1.0-rc.4 (2026-12-28). La beta est la mise en prod, au sens de Nicolas : Stripe est branché, on paie une licence, on la distribue, et la base des acheteurs associe un email à un numéro.

Ce qui existe :

- README.md:169-174 annonce le prix : gratuit en usage non commercial, sans limite de temps ; 20 € par développeur en usage commercial, paiement unique, Checkout Stripe, facture par email, sur robusta.build/vanadium.
- Le plugin lit le numéro localement (`go/internal/hook/license.go`) : forme `VAN-XXXXX-XXXXX-XXXXX-C`, caractère de contrôle Luhn mod 36, aucun secret, jamais revérifié, rien n'est bloqué ; sans numéro valide, un rappel environ une session sur 40. Le rappel pointe vers https://robusta.build, le README vers robusta.build/vanadium. Le numéro se saisit par `/plugin configure vanadium@robusta-build` (champ `license_number`).
- Aucun émetteur de numéros n'existe, ni ici ni dans l'infra.

Dépendance externe, hors `dependsOn` : l'epic `payment` d'infra (`~/code/robusta/infra/features/payment/payment.epic.md`, infix BILLING, POC). Il prévoit `payment-service` (TypeScript, webhooks Stripe, virements Qonto, store PostgreSQL partagé, emails par SES), un store indexé par le `sub` Keycloak du realm `devtools` (plus l'organisation), et la partie commerciale d'apps/admin. Ses 4 stories (subscription-store, subscription-read, payment-integration, admin-commercial) sont ACTIVE : rien n'est développé. Il traite ce produit, sous son ancien nom, comme un abonnement payé une fois avec un mois gratuit, sans numéro de licence ni remise par email. L'encaissement en prod y attend la revue `keycloak-security-review` de l'epic `keycloak` (décision du 2026-12-17).

## Boundaries

Côté Vanadium, le plugin ne parle à aucun serveur : il lit le numéro saisi. L'émission, le stockage email → numéro, l'envoi et la recherche par email vivent dans `payment-service` d'infra (Gap-BETA_RELEASE-1). La page d'achat vit sur le site robusta.build, hors de ce repo. Noms au stade d'esquisse, fixés par designman.

```likec4
specification {
  element app
  element module
  element external
  tag new
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
    description 'purchase-link, release-tag'
  }
  go = module {
    #modified
    description 'license-contract, purchase-link'
  }
  buyer = external 'développeur acheteur'
  site = external 'robusta.build/vanadium'
  stripe = external 'Stripe Checkout'
  paymentService = external 'payment-service (epic payment d infra)'
  ses = external 'Amazon SES'
  vanadium -> go 'CLI'
  buyer -> go 'CLI'
  buyer -> site 'HTTP'
  site -> stripe 'HTTP'
  stripe -> paymentService 'HTTP'
  paymentService -> ses 'SMTP'
}
```

- CLI API of module `go` — modified (purchase-link)

Client code: le développeur, par le hook SessionStart.

```
vanadium hook   SessionStart : rappel sans numéro valide, lien vers https://www.robusta.build/vanadium
```

- library API of package `hook` in module `go` — modified (license-contract)

Client code: l'émetteur de numéros de `payment-service`, en TypeScript, qui reproduit le contrat.

```
LICENSE-NUMBER.md   format VAN-XXXXX-XXXXX-XXXXX-C, alphabet 0-9A-Z, normalisation, contrôle Luhn mod 36, vecteurs de test
                    les mêmes vecteurs passent dans les tests Go de license.go
```

Attendu de l'epic `payment` d'infra, sans définition ici : un paiement Stripe confirmé du produit Vanadium écrit (email, numéro, date, client Stripe) et envoie le numéro par email ; une demande avec un email renvoie le numéro à cet email ; apps/admin liste les acheteurs.

## Fait

## À faire

- license-contract — Le format du numéro VAN- et son contrôle publiés avec vecteurs de test, pour l'émetteur côté serveur — not-ready
- purchase-link — Le rappel du hook et le README mènent à la page d'achat robusta.build/vanadium — not-ready
- purchase-check — En recette : paiement Stripe test, email reçu, numéro saisi, rappel muet, acheteur visible — not-ready
- release-tag — Tag v0.2.0-beta, go/bin reconstruit, README pointé sur la nouvelle version — not-ready

## Décisions structurantes

- 2026-12-28 — La beta v0.2.0-beta est la mise en prod : Stripe branché, une licence s'achète, se distribue par email et se retrouve par l'email de l'acheteur ; Nicolas voit la liste des acheteurs. Décidé par Nicolas.
- 2026-12-28 — L'itération part de v0.1.0-rc.4 et reste sur `develop`. Décidé par Nicolas.
- 2026-12-28 — L'émission, le stockage et l'envoi des numéros ne s'écrivent pas dans ce repo : ils dépendent de l'epic `payment` d'infra, dépendance externe hors `dependsOn`. Pourquoi : `payment-service` est le seul à parler à Stripe et le seul écrivain du store (décisions de l'epic `payment` du 2026-12-09 et du 2026-12-11).

## Open Questions & Gaps

- Gap-BETA_RELEASE-1: L'epic `payment` d'infra n'émet aucun numéro de licence, ne l'envoie pas et ne le retrouve pas par email : quelle story l'ajoute ?
- Proposition: Une story `license-issue` dans l'epic `payment` d'infra, après payment-integration : sur un paiement Stripe confirmé du produit Vanadium (lien de paiement Stripe placé sur robusta.build/vanadium, 20 €), `payment-service` génère un numéro, l'écrit avec l'email dans le store, l'envoie par SES ; une page « retrouver ma licence » renvoie le numéro à l'email saisi, jamais à l'écran. Lancée par `vanadium:epicman update payment : <fait>` dans infra.
- Rationale: `payment-service` est déjà le seul à recevoir les webhooks Stripe et à envoyer par SES ; un second service pour 20 € dupliquerait tout.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-2: L'acheteur est-il connu par son seul email, sans compte, ou par un compte Keycloak dont l'infra garde le `sub` ?
- Proposition: Email seul. Le Checkout Stripe donne l'email ; la licence est une ligne (email, numéro, client Stripe, date) dans le store de `payment-service`, sans `sub`. Un acheteur qui veut 3 licences paie 3 fois, ou une quantité 3 au Checkout pour 60 €.
- Rationale: 20 € payés une fois et un numéro jamais revérifié ne justifient pas une inscription ; le `sub` reste la clé des abonnements de Rooftop, que rien ne change.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-3: Qui génère le numéro VAN-, et avec un secret qui empêche de le forger, ou sans secret comme aujourd'hui ?
- Proposition: `payment-service` le génère avec l'algorithme actuel, sans secret : 15 caractères tirés au hasard (36^15, environ 2,2 × 10^23 numéros), le contrôle Luhn mod 36, unicité vérifiée dans le store. Le plugin ne change pas.
- Rationale: le numéro n'est jamais revérifié et ne débloque rien que la version gratuite n'ait déjà : forger un numéro ne fait que taire le rappel, ce que la licence PolyForm interdit déjà ; un secret n'aurait de sens qu'avec une vérification en ligne.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-4: Le mois gratuit prévu par l'epic `payment` vaut-il pour Vanadium, alors que le README annonce l'usage non commercial gratuit et 20 € en commercial, sans essai ?
- Proposition: Pas de mois gratuit pour Vanadium : le README fait foi (gratuit sans limite en non commercial, 20 € dès l'usage commercial). La décision du 2026-12-09 de l'epic `payment` est corrigée pour ce produit par `vanadium:epicman update payment : <fait>` dans infra.
- Rationale: rien n'est bloqué sans licence, un essai ne change rien à l'usage ; il ajouterait une inscription au store sans paiement.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-5: La vente de Vanadium attend-elle la revue de sécurité Keycloak, que l'epic `payment` exige avant tout encaissement en prod ?
- Proposition: Non pour Vanadium si l'acheteur est connu par son seul email : son achat ne passe pas par Keycloak. La revue reste exigée pour Rooftop. La beta part dès que license-issue et le webhook Stripe en mode live sont livrés.
- Rationale: la revue protège les parcours de connexion Claude et ChatGPT et la fin d'abonnement, que l'achat d'une licence ne touche pas.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-6: La facture part-elle de Stripe, ou de `payment-service` par SES avec le numéro de licence ?
- Proposition: Deux emails : Stripe envoie la facture (facture activée au Checkout), `payment-service` envoie le numéro par SES. Aucune facture générée par nos soins.
- Rationale: Stripe numérote et archive les factures ; une facture maison obligerait à tenir la numérotation et les mentions légales.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-7: Les 20 € sont-ils TTC, TVA française de 20 % comprise, ou HT avec la TVA ajoutée au Checkout ?
- Proposition: 20 € TTC pour un particulier ou une entreprise française (16,67 € HT + 3,33 € de TVA) ; prix affiché = prix payé. Le calcul de taxe automatique de Stripe reste éteint pour la beta.
- Rationale: le README affiche 20 € ; un prix qui grossit au Checkout surprend l'acheteur. Le cas des entreprises de l'UE hors France reste à voir avec le comptable.
- Rloq: true
- Answer:

- OQ-BETA_RELEASE-8: Les stories ouvertes d'agent-iteration-4 et l'epic harness-tuning entrent-elles dans la beta, ou restent-elles dans leurs epics sans la retarder ?
- Proposition: Elles restent dans leurs epics, sans `dependsOn` avec la beta : review-rounds avant le 2026-12-31 comme prévu, linear-epicman, improve-resolve et boss-fix ensuite ; harness-tuning garde sa fenêtre jusqu'au 2027-01-03. Le tag v0.2.0-beta part quand l'achat marche en prod, quel que soit leur état.
- Rationale: la beta dépend surtout de l'infra ; lier sa date à 11 stories d'outillage la repousserait sans rien changer à ce que l'acheteur voit.
- Rloq: true
- Answer:

## Hors scope

- Toute vérification en ligne du numéro, et tout blocage du plugin sans licence.
- Les abonnements de Rooftop et la connexion au relay : epic `payment` d'infra et epic `security` de Rooftop.
- Les licences d'entreprise par paquets de sièges.
