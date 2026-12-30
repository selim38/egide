# set-not-null-sans-check

```sql
ALTER TABLE posts ALTER COLUMN status SET NOT NULL;
```

**Ce qui se passe.** Pour garantir qu'aucune ligne n'a de valeur nulle, PostgreSQL relit toute la table. Pendant ce parcours il tient un verrou `ACCESS EXCLUSIVE` : ni `SELECT`, ni `INSERT`, `UPDATE` ou `DELETE` ne passe. Sur une grosse table, c'est une panne.

**À la place.** Depuis PostgreSQL 12, une contrainte `CHECK (colonne IS NOT NULL)` déjà validée dispense `SET NOT NULL` de relire la table. On la pose donc d'abord, en deux temps, chacun dans sa propre transaction :

```sql
ALTER TABLE posts ADD CONSTRAINT posts_status_not_null CHECK (status IS NOT NULL) NOT VALID;
```

```sql
ALTER TABLE posts VALIDATE CONSTRAINT posts_status_not_null;
```

`NOT VALID` ne parcourt rien (le verrou ne dure qu'un instant) et contrôle déjà les nouvelles lignes ; `VALIDATE CONSTRAINT` relit les anciennes avec un verrou `SHARE UPDATE EXCLUSIVE`, qui laisse passer lectures et écritures. Alors :

```sql
ALTER TABLE posts ALTER COLUMN status SET NOT NULL;
```

devient instantané, et la contrainte `CHECK`, devenue redondante, peut être supprimée (`DROP CONSTRAINT`). Si des lignes ont encore une valeur nulle, la validation échoue sans rien bloquer : on les remplit, puis on relance.

**Ce que la règle ne signale pas.** Une table créée plus haut dans le même fichier, et un `SET NOT NULL` précédé, dans le même fichier ou dans une migration lue avant lui, d'un `CHECK (colonne IS NOT NULL)` validé : ajouté sans `NOT VALID`, ou ajouté `NOT VALID` puis `VALIDATE CONSTRAINT`. Une contrainte jamais validée, portant sur une autre colonne, ou supprimée entre-temps, ne compte pas.

**Ce qu'elle ne voit pas.**
- Une contrainte posée dans une migration qu'on ne lui donne pas : vérifier le répertoire entier (`egide migrations/`) plutôt que le seul fichier du `SET NOT NULL`.
- Une condition équivalente mais écrite autrement (`CHECK (NOT (status IS NULL))`, ou `CHECK (status IS NOT NULL AND …)`) : seule la forme exacte `colonne IS NOT NULL` est reconnue.
- La version de PostgreSQL : avant la 12, la contrainte ne dispense de rien.
- Un `VALIDATE CONSTRAINT` placé dans la même transaction que l'ajout, comme pour les autres règles de contraintes.
