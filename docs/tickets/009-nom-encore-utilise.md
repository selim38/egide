# 009 · Colonne supprimée ou renommée alors que l'application s'en sert encore

- **Statut** : En cours

## Besoin
`DROP COLUMN` et `RENAME` sont presque instantanés pour PostgreSQL : aucun verrou long, rien à
relire. Le danger est ailleurs. Pendant un déploiement, la version précédente de l'application
tourne encore après la migration ; ses requêtes nomment une colonne ou une table qui n'existe
plus, et échouent. Aucune des six règles actuelles ne regarde ce risque, et la fiche
`changement-de-type` conseille même de finir par un renommage.

## Critères d'acceptation
- La règle `nom-encore-utilise` signale, sur une table existante, chaque `DROP COLUMN`,
  `RENAME COLUMN` et `RENAME TO`, avec un conseil propre à la suppression et au renommage.
- Elle ne signale ni une table créée plus haut dans le fichier, ni ce que les requêtes ne nomment
  pas : contrainte, index, attribut d'un type.
- La fiche et le conseil de `changement-de-type` ne recommandent plus de renommer la colonne.
- Fiche de la règle et README à jour.

## À savoir défendre en entretien
- Pourquoi une migration instantanée peut-elle quand même provoquer une panne ?
- Pourquoi signaler toutes les suppressions, alors que certaines sont bien préparées ?
- Comment renomme-t-on une colonne sans interruption ?
