# changement-de-type

```sql
ALTER TABLE posts ALTER COLUMN view_count TYPE bigint;
```

**Ce qui se passe.** PostgreSQL prend un verrou `ACCESS EXCLUSIVE` : ni `SELECT`, ni `INSERT`, `UPDATE` ou `DELETE` ne passe. Sauf exception (plus bas), il réécrit ensuite toute la table, ligne par ligne, dans le nouveau type, puis reconstruit ses index. Sur une grosse table, le verrou dure le temps de cette copie : c'est une panne.

**À la place.** On change de colonne plutôt que de type, en plusieurs migrations :

```sql
ALTER TABLE posts ADD COLUMN view_total bigint;
```

1. Ajouter la colonne du nouveau type, nullable et sans `DEFAULT` : c'est instantané. Lui donner d'emblée son nom définitif : la renommer à la fin casserait l'application qui la lit.
2. Faire écrire les deux colonnes par l'application (ou par un trigger), puis recopier les lignes existantes par lots (`UPDATE … WHERE id BETWEEN …`), chaque lot dans sa propre transaction.
3. Faire lire la nouvelle colonne par l'application, puis supprimer l'ancienne dans une migration suivante ([`nom-encore-utilise`](nom-encore-utilise.md)).

C'est plus long à écrire, mais aucune étape ne garde la table fermée plus d'un instant.

**Quand la règle a tort.** PostgreSQL ne réécrit pas la table si l'ancien type se convertit sans calcul dans le nouveau et qu'aucun `USING` ne change les valeurs : `varchar(n)` agrandi, `varchar` vers `text`, `numeric(p, s)` dont seule la précision augmente, et depuis PostgreSQL 12 `timestamp` vers `timestamptz` quand le fuseau de la session est UTC. Le verrou exclusif reste pris, mais un instant. Égide lit la migration, pas la base : il ne connaît pas l'ancien type et signale aussi ces cas. On les déclare par une [exemption](../../README.md#accepter-un-risque), dont la raison dit au relecteur pourquoi c'est sûr :

```sql
-- egide:ignore changement-de-type varchar(200) agrandi en varchar(300), sans réécriture
ALTER TABLE posts ALTER COLUMN title TYPE varchar(300);
```

**Ce que la règle ne signale pas.** Une table créée plus haut dans le même fichier, et les autres `ALTER COLUMN` (`SET DEFAULT`, `DROP NOT NULL`…).

**Ce qu'elle ne voit pas.**
- Les index : même sans réécriture de la table, PostgreSQL reconstruit un index sur la colonne s'il ne peut pas prouver qu'il resterait identique.
- Un type changé indirectement, par exemple en modifiant un domaine (`ALTER DOMAIN`).
