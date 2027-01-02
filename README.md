# Égide

[![CI](https://github.com/selim38/egide/actions/workflows/ci.yml/badge.svg)](https://github.com/selim38/egide/actions/workflows/ci.yml)

**Égide relit vos migrations PostgreSQL avant la production** et signale celles qui bloqueraient une table ou feraient échouer le déploiement, avec la façon sûre d'obtenir le même résultat.

```console
$ egide migrations/0042_statut_articles.sql
migrations/0042_statut_articles.sql:8: colonne-not-null-sans-defaut
  ADD COLUMN "status" NOT NULL sans DEFAULT sur "posts" : la migration échoue dès que la table contient une ligne.
  → Donner un DEFAULT à la colonne, ou la créer nullable, la remplir par lots, puis poser NOT NULL en deux temps (règle set-not-null-sans-check).

migrations/0042_statut_articles.sql:8: verrou-sans-lock-timeout
  ALTER TABLE sur "posts" sans lock_timeout : tant qu'une transaction en cours le fait attendre, les requêtes qui arrivent sur la table attendent derrière lui, sans limite de durée.
  → Commencer la migration par SET lock_timeout = '5s' : si le verrou n'arrive pas à temps, elle échoue, les requêtes repartent, et on la relance.

migrations/0042_statut_articles.sql:10: index-non-concurrent
  CREATE INDEX sur "posts" sans CONCURRENTLY : les écritures sur la table sont bloquées pendant toute la construction de l'index.
  → Utiliser CREATE INDEX CONCURRENTLY, dans une migration sans transaction.

3 problèmes dans 1 fichier.
```

Une migration qui passe en une seconde sur un poste de développement peut figer une table de 50 millions de lignes. Le SQL est valide, les tests sont verts : seule une relecture par quelqu'un qui connaît les verrous de PostgreSQL l'arrête. Égide fait cette relecture à chaque *pull request*.

Projet personnel en construction, mené ticket par ticket. Il vérifie aujourd'hui neuf règles et sait qu'on peut avoir raison contre lui ([accepter un risque](#accepter-un-risque), [désactiver une règle](#désactiver-une-règle)) ; la suite est dans [docs/tickets](docs/tickets).

## Essayer

Prérequis : Go 1.27 et un compilateur C (l'analyseur de PostgreSQL est embarqué).

```bash
go install github.com/selim38/egide/cmd/egide@latest
egide migrations/
```

Un répertoire est lu dans l'ordre des migrations (`2_…` avant `10_…`), sous-répertoires compris, sans les fichiers d'annulation `.down.sql`. On peut aussi nommer des fichiers : ils sont lus dans l'ordre donné.

Le code de sortie est fait pour une CI : `0` rien à signaler, `1` au moins un problème, `2` fichier illisible, SQL ou fichier `.egide` invalide, ou répertoire sans migration.

Pour un script, `--format json`, placé avant les fichiers, écrit le même rapport en un seul document. Par exemple, le nombre de problèmes par règle :

```bash
egide --format json migrations/ | jq '.findings | group_by(.rule) | map({(.[0].rule): length}) | add'
```

Le document contient `files` (nombre de fichiers vérifiés) et `findings`, une liste d'objets `file`, `line`, `rule`, `message`, `advice`. Ces noms et les identifiants de règles sont stables ; le texte de `message` et de `advice` peut être reformulé.

## Dans une *pull request* GitHub

Avec `--format github`, chaque problème s'affiche aussi sur sa ligne, dans l'onglet des fichiers modifiés. Par exemple, dans `.github/workflows/migrations.yml` :

```yaml
name: Migrations
on:
  pull_request:
    paths: ["migrations/**", ".egide"]
permissions:
  contents: read
jobs:
  egide:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-go@v6
        with:
          go-version: "1.27"
          cache: false # le dépôt vérifié n'est pas forcément écrit en Go
      - run: go install github.com/selim38/egide/cmd/egide@latest
      - run: egide --format github migrations/ # depuis la racine du dépôt : GitHub y cherche les fichiers
```

GitHub n'affiche que 10 annotations d'erreur par étape. Le rapport complet reste dans le journal du job.

## Règles

| Règle | Ce qu'elle arrête |
|---|---|
| [`index-non-concurrent`](docs/regles/index-non-concurrent.md) | Un `CREATE INDEX` qui bloque les écritures pendant toute sa construction |
| [`colonne-not-null-sans-defaut`](docs/regles/colonne-not-null-sans-defaut.md) | Un `ADD COLUMN … NOT NULL` qui échoue sur une table non vide |
| [`cle-etrangere-sans-not-valid`](docs/regles/cle-etrangere-sans-not-valid.md) | Un `ADD FOREIGN KEY` qui bloque les écritures sur deux tables pendant qu'il vérifie toutes les lignes |
| [`check-sans-not-valid`](docs/regles/check-sans-not-valid.md) | Un `ADD CHECK` qui bloque lectures et écritures pendant qu'il vérifie toutes les lignes |
| [`set-not-null-sans-check`](docs/regles/set-not-null-sans-check.md) | Un `SET NOT NULL` qui bloque lectures et écritures pendant que PostgreSQL relit toute la table |
| [`changement-de-type`](docs/regles/changement-de-type.md) | Un `ALTER COLUMN … TYPE` qui bloque lectures et écritures pendant que PostgreSQL réécrit la table et ses index |
| [`nom-encore-utilise`](docs/regles/nom-encore-utilise.md) | Un `DROP COLUMN` ou un `RENAME` qui casse la version de l'application encore en service |
| [`suppression-index-non-concurrente`](docs/regles/suppression-index-non-concurrente.md) | Un `DROP INDEX` qui, en attendant son verrou, met en file toutes les requêtes sur la table |
| [`verrou-sans-lock-timeout`](docs/regles/verrou-sans-lock-timeout.md) | Un `ALTER TABLE`, un `DROP TABLE` ou un `TRUNCATE` qui attend son verrou sans limite, et toute l'application derrière lui |

Une table créée dans le même fichier est vide et inconnue de l'application : Égide ne signale rien sur elle. Les fiches montrent chacune un seul problème : `SET lock_timeout` y est sous-entendu.

D'une migration à la suivante, Égide retient ce qui est écrit dans la base : un `CHECK (colonne IS NOT NULL)` validé dans l'une rend sûr le `SET NOT NULL` d'une autre. Il ne retient pas qu'une table vient d'être créée : la migration suivante a pu être écrite un an plus tard, sur une table pleine.

## Accepter un risque

Une règle a parfois tort pour de bonnes raisons : la table fait deux cents lignes, la migration passe pendant une fenêtre de maintenance. L'exemption s'écrit dans la migration, au-dessus de l'instruction, là où le relecteur de la *pull request* la voit :

```sql
-- egide:ignore index-non-concurrent table de référence, 200 lignes
CREATE INDEX countries_code_idx ON countries (code);
```

Elle vaut pour une règle et pour l'instruction qui suit, rien de plus. Pour qu'elle ne devienne pas un interrupteur général, Égide signale sous `exemption-invalide` :

- une exemption **sans raison** ou qui nomme une **règle inconnue** (une faute de frappe ne fait rien taire) ;
- une exemption **sans objet**, que l'instruction ne déclenche pas ou plus : laissée là, elle ferait taire le prochain problème.

## Désactiver une règle

Une règle peut aussi avoir tort pour tout un projet : l'outil de migration pose déjà `lock_timeout` sur chaque connexion, par exemple. Cela s'écrit une fois, dans un fichier `.egide` placé là où la commande est lancée :

```
# Une règle par ligne, avec sa raison.
ignore verrou-sans-lock-timeout délai de 5 s posé par l'outil de migration
```

Égide rappelle à chaque exécution, sur la sortie d'erreur, ce qu'il tait et pourquoi :

```
egide : verrou-sans-lock-timeout désactivée par .egide (délai de 5 s posé par l'outil de migration), problèmes non signalés : 12
```

Une règle inconnue ou une raison absente arrête la vérification ([ADR 002](docs/adr/002-fichier-de-configuration.md)).

## Comment ça marche

```mermaid
flowchart LR
  F[fichier .sql] --> M["migration<br/>analyseur de PostgreSQL"]
  M -->|instructions + lignes| L["lint<br/>dans l'ordre du fichier"]
  R["rule<br/>une règle par fichier"] --> L
  L -->|problèmes| P["report<br/>fichier:ligne"]
```

| Paquet | Rôle |
|---|---|
| [`internal/migration`](internal/migration) | Trouve les migrations, dans l'ordre, et les découpe en instructions avec l'analyseur de PostgreSQL lui-même, pas avec des expressions régulières ([ADR 001](docs/adr/001-analyseur-postgresql.md)) |
| [`internal/rule`](internal/rule) | Les règles. Chacune est une fonction pure sur une instruction, donc testable en une ligne de SQL |
| [`internal/lint`](internal/lint) | Applique les règles en retenant ce que les instructions précédentes ont établi, et tient compte des exemptions |
| [`internal/config`](internal/config) | Lit le fichier `.egide` : les règles désactivées et leur raison |
| [`internal/report`](internal/report) | Met en forme le résultat : texte, JSON ou annotations GitHub |

## Développer

```bash
make check   # lint + tests, comme la CI
```

Les conventions du projet tiennent en une page : [CONTRIBUTING.md](CONTRIBUTING.md).

## Limites assumées

- **Tout le répertoire est signalé** : sur un projet ancien, `egide migrations/` relève aussi les migrations déjà passées en production. Ne signaler que les nouvelles est prévu (ticket 020) ; d'ici là, nommer les fichiers à vérifier.
- **Annulations dans le même fichier** : les sections `Down` de goose ou de dbmate sont lues comme la suite de la migration (ticket 021).
- **Numéros à plusieurs parties** : `V1_1__…` (Flyway) est lu avant `V1__…`. Il faut alors nommer les fichiers dans l'ordre.
- **Pas de connexion à la base** : Égide ignore la taille réelle des tables et le type actuel des colonnes. Il signale le risque, pas sa durée, et signale aussi un changement de type qui ne réécrirait pas la table (agrandir un `varchar`) : l'exemption sert à le déclarer.
- **Pas de lecture de la configuration de la base** : un `lock_timeout` posé par l'outil de migration ou sur le rôle PostgreSQL n'est pas vu. Il faut l'écrire dans le fichier, ou désactiver la règle.
- **Pas de lecture du code de l'application** : Égide signale toute colonne supprimée, même celle que plus personne ne lit. L'exemption, avec sa raison, dit au relecteur que l'ancienne version n'est plus en service.
- **Exemption par instruction seulement** : le commentaire doit être un `--` seul sur sa ligne (pas un bloc `/* */`), et il n'existe rien entre une instruction et tout le projet : pas d'exemption pour un fichier entier.
- **Schéma par défaut** : sans schéma explicite, une table est supposée dans `public`.
