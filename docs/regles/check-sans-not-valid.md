# check-sans-not-valid

```sql
ALTER TABLE posts ADD CONSTRAINT title_length CHECK (length(title) <= 200);
```

**Ce qui se passe.** Avant de rendre la main, PostgreSQL vérifie que chaque ligne existante de `posts` respecte la condition. Pendant tout ce parcours, il tient un verrou `ACCESS EXCLUSIVE` : ni `SELECT`, ni `INSERT`, `UPDATE` ou `DELETE` ne passe. C'est plus bloquant qu'une clé étrangère ([`cle-etrangere-sans-not-valid`](cle-etrangere-sans-not-valid.md)), qui laisse au moins passer les lectures.

**À la place.** En deux temps, chacun dans sa propre transaction :

```sql
ALTER TABLE posts ADD CONSTRAINT title_length CHECK (length(title) <= 200) NOT VALID;
```

```sql
ALTER TABLE posts VALIDATE CONSTRAINT title_length;
```

`NOT VALID` pose la contrainte sans parcourir la table : le verrou ne dure qu'un instant, et les lignes écrites à partir de là sont déjà contrôlées. `VALIDATE CONSTRAINT` ne vérifie plus que les lignes anciennes, avec un verrou `SHARE UPDATE EXCLUSIVE` qui laisse passer lectures et écritures. Si des lignes anciennes violent la condition, la validation échoue sans rien bloquer : on les corrige, puis on relance.

**Ce que la règle ne signale pas.** Une contrainte avec `NOT VALID`, une table créée plus haut dans le même fichier, une contrainte déclarée dans `CREATE TABLE`.

**Ce qu'elle ne voit pas.**
- Un `VALIDATE CONSTRAINT` dans la même transaction que l'ajout : Égide ne sait pas comment l'outil de migration découpe les transactions.
- Une contrainte déclarée avec la colonne (`ADD COLUMN word_count int CHECK (word_count >= 0)`).
