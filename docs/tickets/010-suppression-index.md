# 010 · Suppression d'index sans `CONCURRENTLY`

- **Statut** : En cours

## Besoin
Supprimer un index est presque instantané, donc personne ne s'en méfie. Mais `DROP INDEX` demande un
verrou exclusif sur la table : s'il attend derrière une transaction longue, toutes les requêtes
arrivées après lui attendent aussi, lectures comprises. Égide signale la création d'un index sans
`CONCURRENTLY`, pas sa suppression.

## Critères d'acceptation
- La règle `suppression-index-non-concurrente` signale chaque index supprimé sans `CONCURRENTLY`, un
  problème par index.
- Elle ne signale pas un index créé plus haut dans le fichier sur une table elle aussi créée dans le
  fichier. Un index posé dans le fichier sur une table existante reste signalé : c'est la table qu'on bloque.
- Le conseil et la fiche disent ce que `CONCURRENTLY` refuse : plusieurs index à la fois, une
  transaction, une table partitionnée.
- Fiche de la règle et README à jour.

## À savoir défendre en entretien
- Pourquoi une instruction qui dure une milliseconde peut-elle bloquer une table plusieurs minutes ?
- Comment `DROP INDEX CONCURRENTLY` évite-t-il cette attente ?
- Pourquoi l'instruction ne suffit-elle pas à savoir quelle table est touchée, et qu'en fait la règle ?
