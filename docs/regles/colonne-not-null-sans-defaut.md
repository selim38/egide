# colonne-not-null-sans-defaut

```sql
ALTER TABLE posts ADD COLUMN status text NOT NULL;
```

**Ce qui se passe.** Les lignes existantes n'ont pas de valeur pour la nouvelle colonne, donc PostgreSQL refuse : `column "status" of relation "posts" contains null values`. La migration passe sur une base de développement vide et échoue en production.

**À la place.** Si une valeur par défaut a du sens :

```sql
ALTER TABLE posts ADD COLUMN status text NOT NULL DEFAULT 'draft';
```

Depuis PostgreSQL 11, un `DEFAULT` constant ne réécrit pas la table. Sinon, en trois déploiements : ajouter la colonne nullable, la remplir par lots, puis poser `NOT NULL` — en deux temps, sans quoi PostgreSQL relit toute la table sous verrou exclusif ([`set-not-null-sans-check`](set-not-null-sans-check.md)).

**Ce que la règle ne signale pas.** Les colonnes que PostgreSQL remplit seul (`serial`, `GENERATED … AS IDENTITY`, colonnes calculées) et les tables créées plus haut dans le même fichier.

**Ce qu'elle ne voit pas.** Un `PRIMARY KEY` sur la nouvelle colonne, qui impose `NOT NULL` lui aussi.
