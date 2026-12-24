# index-non-concurrent

```sql
CREATE INDEX posts_status_idx ON posts (status);
```

**Ce qui se passe.** `CREATE INDEX` prend un verrou `SHARE` sur la table pendant toute la construction. Les lectures passent, mais chaque `INSERT`, `UPDATE` et `DELETE` attend la fin. Sur une grande table, ce sont des minutes pendant lesquelles l'application n'écrit plus.

**À la place.**

```sql
CREATE INDEX CONCURRENTLY posts_status_idx ON posts (status);
```

La construction est plus lente mais ne bloque pas les écritures. Deux contraintes : l'instruction ne peut pas s'exécuter dans une transaction (il faut le dire à l'outil de migration), et si elle échoue elle laisse un index `INVALID` à supprimer avant de recommencer, avec [`DROP INDEX CONCURRENTLY`](suppression-index-non-concurrente.md).

**Ce que la règle ne signale pas.** Un index sur une table créée plus haut dans le même fichier : elle est vide et personne n'y écrit encore.

**Ce qu'elle ne voit pas.** Une table créée par un autre fichier du même déploiement est considérée comme existante.
