# ADR 001 : l'analyseur de PostgreSQL plutôt que des expressions régulières

**Statut** : accepté (décembre 2026)

## Contexte

Égide doit reconnaître des instructions comme `CREATE INDEX` sans `CONCURRENTLY`. Le SQL réel contient des commentaires, des chaînes, des identifiants entre guillemets, des instructions sur plusieurs lignes et plusieurs actions dans un même `ALTER TABLE`.

## Décision

Utiliser [`pg_query_go`](https://github.com/pganalyze/pg_query_go), qui embarque le code C de l'analyseur du serveur PostgreSQL et renvoie son arbre syntaxique.

Écartés :
- **Expressions régulières** : simples au début, fausses dès le premier `-- CREATE INDEX` en commentaire. Un outil qui crie à tort est désactivé en une semaine.
- **Analyseur SQL générique en Go pur** : ne suit pas la grammaire de PostgreSQL version après version.

## Conséquences

- Une règle interroge des champs typés (`index.GetConcurrent()`), pas du texte. Les faux positifs liés à la mise en forme disparaissent.
- Un SQL que PostgreSQL refuserait est refusé par Égide, avec le même message.
- **cgo est requis** : il faut un compilateur C pour construire, la première compilation prend plusieurs minutes et la compilation croisée se complique. La distribution de binaires précompilés est le ticket qui lève cette contrainte pour les utilisateurs.
- L'arbre est celui d'une version donnée de PostgreSQL (17 avec `pg_query_go` v6) : une syntaxe plus récente demandera de monter la dépendance.
