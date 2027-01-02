# verrou-sans-lock-timeout

```sql
ALTER TABLE posts ADD COLUMN note text;
```

**Ce qui se passe.** Ajouter une colonne nullable prend une milliseconde, une fois le verrou `ACCESS EXCLUSIVE` obtenu. Mais il faut d'abord attendre la fin des transactions qui utilisent la table, et PostgreSQL sert les demandes de verrou dans l'ordre : chaque requête arrivée pendant cette attente, même un `SELECT`, se range derrière l'`ALTER TABLE`. Un rapport qui tourne depuis dix minutes suffit à fermer la table jusqu'à ce qu'il finisse. Par défaut, PostgreSQL attend sans limite.

**À la place.**

```sql
SET lock_timeout = '5s';
ALTER TABLE posts ADD COLUMN note text;
```

Si le verrou n'est pas obtenu en cinq secondes, l'instruction échoue, la file repart, et on relance la migration à un moment plus calme. Un échec visible de cinq secondes vaut mieux qu'une panne de dix minutes. Le délai ne limite que l'attente : une fois le verrou obtenu, l'instruction va à son terme.

**Ce que la règle signale.** `ALTER TABLE`, le renommage d'une table, d'une colonne ou d'une contrainte, `DROP TABLE` et `TRUNCATE`. Une seule ligne en tête de fichier suffit pour tous. `ADD FOREIGN KEY` prend un verrou un peu plus faible (`SHARE ROW EXCLUSIVE`) : seules les écritures attendent, mais elles attendent autant.

**Ce qu'elle ne signale pas.**
- Une table créée plus haut dans le même fichier.
- Les formes d'`ALTER TABLE` qui laissent passer lectures et écritures : `VALIDATE CONSTRAINT`, `SET STATISTICS`, `SET (…)`, `CLUSTER ON`, `ATTACH PARTITION`, `DETACH PARTITION … CONCURRENTLY`.
- `CREATE INDEX` et `DROP INDEX` : leurs règles conseillent `CONCURRENTLY`. Attention, un `CREATE INDEX CONCURRENTLY` interrompu par `lock_timeout` laisse un index invalide à supprimer : le placer dans une autre migration, ou après `RESET lock_timeout`.
- Une instruction précédée de `SET statement_timeout`, qui borne aussi l'attente. Il coupe en revanche une instruction longue mais inoffensive.

**Ce qu'elle ne voit pas.**
- Un délai posé ailleurs : par l'outil de migration, par `ALTER ROLE … SET lock_timeout`, ou par `set_config()`. S'il vaut pour toutes les migrations, [désactiver la règle](../../README.md#désactiver-une-règle) pour le projet.
- Si le délai est raisonnable : `'1h'` la fait taire.
- D'autres verrous forts : `VACUUM FULL`, `CLUSTER`, `REINDEX`, `CREATE TRIGGER`, `LOCK TABLE`, la table attachée par `ATTACH PARTITION`.
