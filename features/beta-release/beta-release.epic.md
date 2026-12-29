---
epic: beta-release
infix: BETA_RELEASE
version: MVP
module: plugin
---

# Epic : Version v0.2.0-beta, la licence commerciale s'achète

## Feature Statement

En tant que développeur qui utilise Vanadium en usage commercial, après un mois gratuit, je veux payer une fois 20 € par Stripe en ne donnant que mon email, recevoir mon numéro de licence `VAN-` par email et pouvoir le retrouver avec mon email, afin d'être en règle. En tant que Nicolas, je veux voir qui a acheté.

## Context

Itération qui mène à la version v0.2.0-beta, sur la branche `develop`. Dernier tag : v0.1.0-rc.4 (2026-12-28). La beta est la mise en prod, au sens de Nicolas : Stripe est branché, on paie une licence, on la distribue, et la base des acheteurs associe un email à un numéro.

Ce qui existe :

- README.md:169-174 annonce le prix : gratuit en usage non commercial, sans limite de temps ; 20 € par développeur en usage commercial, paiement unique, Checkout Stripe, facture par email, sur robusta.build/vanadium. Il n'annonce pas le mois gratuit décidé (OQ-BETA_RELEASE-4).
- Le plugin lit le numéro localement (`go/internal/hook/license.go`) : forme `VAN-XXXXX-XXXXX-XXXXX-C`, caractère de contrôle Luhn mod 36, aucun secret, jamais revérifié, rien n'est bloqué ; sans numéro valide, un rappel environ une session sur 40, à couper (OQ-BETA_RELEASE-3). Le rappel pointe vers https://robusta.build, le README vers robusta.build/vanadium. Le numéro se saisit par `/plugin configure vanadium@robusta-build` (champ `license_number`).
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
    description 'readme-pricing, release-tag'
  }
  go = module {
    #modified
    description 'license-contract, reminder-off'
  }
  buyer = external 'développeur acheteur'
  site = external 'robusta.build/vanadium'
  stripe = external 'Stripe Checkout'
  paymentService = external 'payment-service (epic payment d infra)'
  ses = external 'Amazon SES'
  qonto = external 'Qonto (factures électroniques)'
  keycloak = external 'Keycloak, realm commun Vanadium et Rooftop'
  vanadium -> go 'CLI'
  buyer -> go 'CLI'
  buyer -> site 'HTTP'
  site -> stripe 'HTTP'
  stripe -> paymentService 'HTTP'
  stripe -> qonto 'HTTP'
  paymentService -> qonto 'HTTP'
  paymentService -> keycloak 'HTTP'
  paymentService -> ses 'SMTP'
}
```

- CLI API of module `go` — modified (reminder-off)

Client code: le développeur, par le hook SessionStart.

```
vanadium hook   SessionStart : aucun rappel sans numéro valide, coupé pour l'instant (OQ-BETA_RELEASE-3)
```

- library API of package `hook` in module `go` — modified (license-contract)

Client code: l'émetteur de numéros de `payment-service`, en TypeScript, qui reproduit le contrat.

```
LICENSE-NUMBER.md   format VAN-XXXXX-XXXXX-XXXXX-C, alphabet 0-9A-Z, normalisation, contrôle Luhn mod 36, vecteurs de test
                    les mêmes vecteurs passent dans les tests Go de license.go
```

Attendu de l'epic `payment` d'infra, sans définition ici : un paiement Stripe confirmé du produit Vanadium écrit (email, numéro, date, client Stripe) et envoie le numéro par email ; une demande avec un email renvoie le numéro à cet email ; sauf case décochée, un compte Robusta Build est créé dans Keycloak ; la facture créée chez Qonto par la passerelle Stripe → Qonto est copiée dans `payment-service` ; apps/admin liste les acheteurs.

## Fait

## À faire

- license-contract — Le format du numéro VAN- et son contrôle publiés avec vecteurs de test, pour l'émetteur côté serveur — not-ready
- reminder-off — Le rappel de licence du hook SessionStart est coupé, pour que la marketplace Claude accepte le plugin — not-ready
- readme-pricing — Le README annonce : usage non commercial gratuit, usage commercial un mois gratuit puis 20 € à vie — not-ready
  - paiement unique ; le README mène à la page d'achat robusta.build/vanadium
- purchase-check — En recette : paiement Stripe test, email reçu, numéro saisi, acheteur visible — not-ready
- release-tag — Tag v0.2.0-beta, go/bin reconstruit, README pointé sur la nouvelle version — not-ready
  - attend la vente Stripe en marche, le site renommé Vanadium et l'indexation demandée à Google ; les deux derniers hors de ce repo

## Décisions structurantes

- 2026-12-28 — La beta v0.2.0-beta est la mise en prod : Stripe branché, une licence s'achète, se distribue par email et se retrouve par l'email de l'acheteur ; Nicolas voit la liste des acheteurs. Décidé par Nicolas.
- 2026-12-28 — L'itération part de v0.1.0-rc.4 et reste sur `develop`. Décidé par Nicolas.
- 2026-12-28 — L'émission, le stockage et l'envoi des numéros ne s'écrivent pas dans ce repo : ils dépendent de l'epic `payment` d'infra, dépendance externe hors `dependsOn`. Pourquoi : `payment-service` est le seul à parler à Stripe et le seul écrivain du store (décisions de l'epic `payment` du 2026-12-09 et du 2026-12-11).
- 2026-12-29 — L'émission du numéro, son écriture avec l'email dans le store, son envoi par SES et la page « retrouver ma licence » (numéro renvoyé à l'email saisi, jamais affiché) relèvent d'une story de l'epic `payment` d'infra, pas de Vanadium. Pourquoi : `payment-service` reçoit déjà les webhooks Stripe et envoie par SES. Décidé par Nicolas. Réf : Gap-BETA_RELEASE-1
- 2026-12-29 — À l'achat, l'acheteur ne donne que son email ; aucun mot de passe géré chez nous. Une case cochée par défaut, décochable, lui crée un compte Robusta Build pour retrouver ses factures ; c'est annoncé à l'achat et dans la politique de confidentialité. Ce compte est un compte Keycloak sur un realm unique commun à Vanadium et Rooftop, séparé de Chloé, avec connexion Google, GitHub ou magic link (extension Keycloak à vérifier). Le nombre de licences se règle par la quantité de la page Stripe, sans page en plus ; l'acheteur distribue ses licences. Le funnel sera retravaillé plus tard. Pourquoi : relier un même client entre les deux produits, sans inscription imposée. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-2
- 2026-12-29 — `payment-service` génère le numéro VAN- tiré au hasard, sans secret, contrôle Luhn mod 36. Le rappel du hook SessionStart sans licence valide (environ une session sur 40) est coupé pour l'instant, et pourra revenir plus tard. Pourquoi : le numéro n'est jamais revérifié ; le rappel risque un refus de la marketplace Claude. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-3
- 2026-12-29 — Usage non commercial gratuit ; usage commercial : un mois gratuit, puis 20 € à vie en paiement unique. Le README change en ce sens. Pourquoi : le mois gratuit de l'epic `payment` vaut aussi pour Vanadium. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-4
- 2026-12-29 — La vente de Vanadium n'attend pas la revue de sécurité Keycloak, même avec le compte Robusta Build créé à l'achat. Pourquoi : Keycloak marche bien en l'état. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-5
- 2026-12-29 — Stripe encaisse sans émettre de facture. La facture électronique est créée chez Qonto (plateforme agréée DGFiP) par une passerelle Stripe → Qonto ; `payment-service` en stocke une copie pour tous les clients, pour les retrouver et les renvoyer, l'original restant chez Qonto. Le numéro de licence part par email depuis `payment-service` (SES). Nicolas peut émettre une facture à la main. Pourquoi : facture électronique par une plateforme agréée. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-6
- 2026-12-29 — Prix : 20 € TTC en Europe, 20 $ hors taxes aux États-Unis ; le prix affiché dépend de la région de l'acheteur, comme pour les boutiques (Abi), par un service de prix par région qui pourrait être commun aux boutiques et à Vanadium. Pourquoi : prix affiché = prix payé, pas de TVA aux États-Unis. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-7
- 2026-12-29 — v0.2.0-beta sort quand la vente marche avec Stripe, que le site web est renommé Vanadium et que son indexation a été demandée à Google. Les stories d'agent-iteration-4 et l'epic harness-tuning restent dans leurs epics et ne la bloquent pas. Pourquoi : la beta est la mise en vente, pas une étape d'outillage. Décidé par Nicolas. Réf : OQ-BETA_RELEASE-8

## Hors scope

- Toute vérification en ligne du numéro, et tout blocage du plugin sans licence.
- Les abonnements de Rooftop et la connexion au relay : epic `payment` d'infra et epic `security` de Rooftop.
- Les licences d'entreprise par paquets de sièges.
